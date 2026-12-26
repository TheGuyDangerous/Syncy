package session

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
	"github.com/TheGuyDangerous/Syncy/engine/internal/versioning"
)

const (
	tmpSuffix      = ".syncy-tmp"
	codeNotOffered = "not-offered"
)

var (
	ErrNotPermitted = errors.New("session: the folder no longer takes changes")
	ErrNotOffered   = errors.New("the device does not offer this folder")
	errNoFileList   = errors.New("the device did not send the file list of this folder")
)

type Folder struct {
	ID    string
	Dir   string
	Index *scanner.Index
}

type config struct {
	versions *versioning.Store
	baseline map[string]hashing.Hash
	localID  core.DeviceID
	progress Progress
	allowed  func() bool
}

func (c *config) permitted() bool { return c.allowed == nil || c.allowed() }

type Option func(*config)

func WithVersioning(store *versioning.Store) Option {
	return func(c *config) { c.versions = store }
}

func WithBaseline(baseline map[string]hashing.Hash) Option {
	return func(c *config) { c.baseline = baseline }
}

func WithConflictNaming(localID core.DeviceID) Option {
	return func(c *config) { c.localID = localID }
}

func WithPermission(allowed func() bool) Option {
	return func(c *config) { c.allowed = allowed }
}

type Stats struct {
	FilesUpdated  int
	BlocksFetched int
	BlocksReused  int
	Conflicts     int
	Seen          map[string]hashing.Hash
}

type FolderSource func(folderID string) (Folder, bool)

func SingleFolder(f Folder) FolderSource {
	return func(id string) (Folder, bool) {
		if id == f.ID {
			return f, true
		}
		return Folder{}, false
	}
}

func Folders(folders map[string]Folder) FolderSource {
	return func(id string) (Folder, bool) {
		f, ok := folders[id]
		return f, ok
	}
}

func Serve(ctx context.Context, conn *transport.Conn, source FolderSource) error {
	for {
		s, err := conn.AcceptStream(ctx)
		if err != nil {
			return err
		}
		go serveStream(s, source)
	}
}

func serveStream(s transport.Stream, source FolderSource) {
	defer s.Close()
	frame, err := protocol.ReadFrame(s)
	if err != nil {
		return
	}
	ServeFrame(s, frame, source)
}

func ServeFrame(s transport.Stream, frame protocol.Frame, source FolderSource) {
	switch frame.Type {
	case protocol.TypeFolderSummary:
		var req protocol.FolderSummary
		if err := protocol.Decode(frame, &req); err != nil {
			return
		}
		folder, ok := source(req.FolderID)
		if !ok {
			RefuseFolder(s)
			return
		}
		_ = protocol.WriteMessage(s, protocol.TypeIndexUpdate, protocol.IndexUpdate{
			FolderID: folder.ID,
			Files:    indexToFileMeta(folder.Index),
			Final:    true,
		})
	case protocol.TypeBlockRequest:
		var req protocol.BlockRequest
		if err := protocol.Decode(frame, &req); err != nil {
			return
		}
		folder, ok := source(req.FolderID)
		if !ok {
			RefuseFolder(s)
			return
		}
		serveBlocks(s, folder.Dir, req)
	}
}

func RefuseFolder(s transport.Stream) {
	_ = protocol.WriteMessage(s, protocol.TypeError, protocol.ErrorMsg{Code: codeNotOffered})
}

func serveBlocks(s transport.Stream, dir string, req protocol.BlockRequest) {
	full, err := fsafe.Join(dir, req.Path)
	if err != nil {
		return
	}
	f, err := os.Open(full)
	if err != nil {
		return
	}
	defer f.Close()
	for _, ref := range req.Blocks {
		buf := make([]byte, ref.Length)
		if _, err := f.ReadAt(buf, ref.Offset); err != nil {
			return
		}
		if err := protocol.WriteBlockData(s, ref.Hash, buf); err != nil {
			return
		}
	}
}

func RequestFolderList(ctx context.Context, conn *transport.Conn) ([]protocol.SharedFolder, error) {
	s, err := conn.OpenStream(ctx)
	if err != nil {
		return nil, err
	}
	defer s.Close()
	if err := protocol.WriteFrame(s, protocol.TypeFolderListRequest, nil); err != nil {
		return nil, err
	}
	if dl, ok := ctx.Deadline(); ok {
		if rd, ok := s.(interface{ SetReadDeadline(time.Time) error }); ok {
			_ = rd.SetReadDeadline(dl)
		}
	}
	frame, err := protocol.ReadFrame(s)
	if err != nil {
		return nil, err
	}
	if frame.Type != protocol.TypeFolderListResponse {
		return nil, fmt.Errorf("session: unexpected %s while reading folder list", frame.Type)
	}
	var resp protocol.FolderListResponse
	if err := protocol.Decode(frame, &resp); err != nil {
		return nil, err
	}
	return resp.Folders, nil
}

func Pull(ctx context.Context, conn *transport.Conn, folderID, destDir string, local *scanner.Index, opts ...Option) (Stats, error) {
	cfg := config{progress: silent{}}
	for _, opt := range opts {
		opt(&cfg)
	}

	stats := Stats{Seen: make(map[string]hashing.Hash)}
	remote, err := requestIndex(ctx, conn, folderID)
	if err != nil {
		return stats, err
	}
	localBlocks := buildBlockIndex(local)
	cfg.progress.Planned(outstanding(remote, local, localBlocks, &cfg))
	for _, rf := range remote {
		if !usable(rf) {
			continue
		}
		stats.Seen[rf.Path] = rf.Hash
		action := decide(rf, local, &cfg)
		if action == keepLocal {
			continue
		}
		target := rf.Path
		if action == conflictCopy {
			target = freeConflictName(destDir, rf.Path, cfg.localID)
			stats.Conflicts++
		}

		if !cfg.permitted() {
			return stats, ErrNotPermitted
		}
		if err := pullFile(ctx, conn, folderID, destDir, rf, target, localBlocks, &cfg, &stats); err != nil {
			return stats, err
		}
		stats.FilesUpdated++
		cfg.progress.FileReceived(target)
		if action == conflictCopy {
			cfg.progress.Conflict(target)
		}
	}
	return stats, nil
}

type resolution int

const (
	takeRemote resolution = iota
	keepLocal
	conflictCopy
)

func usable(rf protocol.FileMeta) bool { return !rf.Deleted && fsafe.Local(rf.Path) }

func decide(rf protocol.FileMeta, local *scanner.Index, cfg *config) resolution {
	lf, hasLocal := local.Files[rf.Path]
	if hasLocal && lf.Hash == rf.Hash {
		return keepLocal
	}
	if !hasLocal || cfg.baseline == nil {
		return takeRemote
	}
	action := classify(lf.Hash, rf.Hash, cfg.baseline[rf.Path])
	if action == conflictCopy && hasConflictCopy(local, rf) {
		return keepLocal
	}
	return action
}

func classify(local, remote, baseline hashing.Hash) resolution {
	if !baseline.IsZero() {
		if local == baseline {
			return takeRemote
		}
		if remote == baseline {
			return keepLocal
		}
	}
	return conflictCopy
}

type blockLoc struct {
	path   string
	offset int64
	length int
}

func buildBlockIndex(idx *scanner.Index) map[hashing.Hash]blockLoc {
	m := make(map[hashing.Hash]blockLoc)
	for _, fi := range idx.Files {
		for _, b := range fi.Blocks {
			if _, ok := m[b.Hash]; !ok {
				m[b.Hash] = blockLoc{path: fi.Path, offset: b.Offset, length: b.Length}
			}
		}
	}
	return m
}

func requestIndex(ctx context.Context, conn *transport.Conn, folderID string) ([]protocol.FileMeta, error) {
	s, err := conn.OpenStream(ctx)
	if err != nil {
		return nil, err
	}
	defer s.Close()
	if err := protocol.WriteMessage(s, protocol.TypeFolderSummary, protocol.FolderSummary{FolderID: folderID}); err != nil {
		return nil, err
	}

	var files []protocol.FileMeta
	for {
		frame, err := protocol.ReadFrame(s)
		if errors.Is(err, io.EOF) {
			return nil, errNoFileList
		}
		if err != nil {
			return nil, err
		}
		if frame.Type == protocol.TypeError {
			return nil, ErrNotOffered
		}
		if frame.Type != protocol.TypeIndexUpdate {
			return nil, fmt.Errorf("session: unexpected %s while reading index", frame.Type)
		}
		var iu protocol.IndexUpdate
		if err := protocol.Decode(frame, &iu); err != nil {
			return nil, err
		}
		files = append(files, iu.Files...)
		if iu.Final {
			break
		}
	}
	return files, nil
}

func requestBlocks(ctx context.Context, conn *transport.Conn, folderID, path string, refs []protocol.BlockRef, received func(int)) (map[hashing.Hash][]byte, error) {
	s, err := conn.OpenStream(ctx)
	if err != nil {
		return nil, err
	}
	defer s.Close()
	if err := protocol.WriteMessage(s, protocol.TypeBlockRequest, protocol.BlockRequest{
		FolderID: folderID,
		Path:     path,
		Blocks:   refs,
	}); err != nil {
		return nil, err
	}

	out := make(map[hashing.Hash][]byte, len(refs))
	for {
		frame, err := protocol.ReadFrame(s)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if frame.Type == protocol.TypeError {
			return nil, ErrNotOffered
		}
		if frame.Type != protocol.TypeBlockData {
			return nil, fmt.Errorf("session: unexpected %s while reading blocks", frame.Type)
		}
		h, data, err := protocol.ParseBlockData(frame.Payload)
		if err != nil {
			return nil, err
		}
		out[h] = data
		received(len(data))
		if len(out) == len(refs) {
			break
		}
	}
	return out, nil
}

func missingBlocks(rf protocol.FileMeta, localBlocks map[hashing.Hash]blockLoc) []protocol.BlockRef {
	var need []protocol.BlockRef
	for _, b := range rf.Blocks {
		if _, ok := localBlocks[b.Hash]; !ok {
			need = append(need, protocol.BlockRef{Offset: b.Offset, Length: b.Length, Hash: b.Hash})
		}
	}
	return need
}

func pullFile(ctx context.Context, conn *transport.Conn, folderID, destDir string, rf protocol.FileMeta, targetRel string, localBlocks map[hashing.Hash]blockLoc, cfg *config, stats *Stats) error {
	need := missingBlocks(rf, localBlocks)
	fetched := map[hashing.Hash][]byte{}
	if len(need) > 0 {
		var err error
		fetched, err = requestBlocks(ctx, conn, folderID, rf.Path, need, cfg.progress.Received)
		if err != nil {
			return err
		}
	}

	destPath, err := fsafe.Join(destDir, targetRel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	tmpPath := destPath + tmpSuffix
	out, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	hasher := hashing.NewHasher()
	writer := io.MultiWriter(out, hasher)

	fail := func(err error) error {
		out.Close()
		os.Remove(tmpPath)
		return err
	}

	for _, b := range rf.Blocks {
		var data []byte
		if loc, ok := localBlocks[b.Hash]; ok {
			data, err = readLocalBlock(destDir, loc)
			if err != nil {
				return fail(err)
			}
			stats.BlocksReused++
		} else {
			data = fetched[b.Hash]
			if data == nil {
				return fail(fmt.Errorf("session: peer did not deliver block %s", b.Hash.Short()))
			}
			stats.BlocksFetched++
		}
		if hashing.OfBytes(data) != b.Hash {
			return fail(fmt.Errorf("session: block hash mismatch in %s", rf.Path))
		}
		if _, err := writer.Write(data); err != nil {
			return fail(err)
		}
	}

	if err := out.Close(); err != nil {
		os.Remove(tmpPath)
		return err
	}
	if hasher.Sum() != rf.Hash {
		os.Remove(tmpPath)
		return fmt.Errorf("session: file hash mismatch for %s", rf.Path)
	}

	if !cfg.permitted() {
		os.Remove(tmpPath)
		return ErrNotPermitted
	}
	if cfg.versions != nil {
		if _, err := os.Stat(destPath); err == nil {
			if err := cfg.versions.Archive(destDir, targetRel); err != nil {
				os.Remove(tmpPath)
				return err
			}
		}
	}
	return os.Rename(tmpPath, destPath)
}

func readLocalBlock(destDir string, loc blockLoc) ([]byte, error) {
	full, err := fsafe.Join(destDir, loc.path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(full)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, loc.length)
	if _, err := f.ReadAt(buf, loc.offset); err != nil {
		return nil, err
	}
	return buf, nil
}

func indexToFileMeta(idx *scanner.Index) []protocol.FileMeta {
	files := make([]protocol.FileMeta, 0, len(idx.Files))
	for _, fi := range idx.Files {
		files = append(files, protocol.FileMeta{
			Path:    fi.Path,
			Size:    fi.Size,
			ModUnix: fi.ModTime.Unix(),
			Mode:    uint32(fi.Mode),
			Hash:    fi.Hash,
			Blocks:  fi.Blocks,
		})
	}
	return files
}
