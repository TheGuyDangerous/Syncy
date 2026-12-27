package session

import (
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path"

	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

var errBlockList = errors.New("the list of its parts is wrong")

func (p *puller) transfer(rf protocol.FileMeta, target string, known *scanner.FileInfo) (modified int64, err error) {
	if !p.permitted() {
		return 0, ErrNotPermitted
	}
	if !validBlocks(rf) {
		return 0, errBlockList
	}
	if err := p.check(target, rf.Hash, known); err != nil {
		return 0, err
	}
	dir := path.Dir(target)
	if err := p.root.MkdirAll(dir, 0o755); err != nil {
		return 0, err
	}
	p.sweep(dir)

	tmpName := path.Join(dir, fsafe.TempPrefix+rand.Text()+fsafe.TempSuffix)
	tmp, err := p.root.OpenFile(tmpName, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return 0, err
	}
	defer func() {
		_ = tmp.Close()
		_ = p.root.Remove(tmpName)
	}()

	if err := p.fill(tmp, rf); err != nil {
		return 0, err
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}
	if sum, err := hashing.OfReader(tmp); err != nil || sum != rf.Hash {
		return 0, errors.Join(err, errDamaged)
	}
	if err := tmp.Sync(); err != nil {
		return 0, err
	}
	if err := tmp.Close(); err != nil {
		return 0, err
	}
	info, err := p.root.Lstat(tmpName)
	if err != nil {
		return 0, err
	}
	if err := p.unchanged(target, known); err != nil {
		return 0, err
	}
	err = p.install(tmpName, target, rf.Hash, known)
	if err == nil {
		p.local.Placed(target, info)
	}
	return info.ModTime().UnixNano(), err
}

func (p *puller) fill(tmp *os.File, rf protocol.FileMeta) error {
	req := protocol.BlockRequest{FolderID: p.folderID, Path: rf.Path}
	for _, b := range rf.Blocks {
		data := p.localBlock(b)
		if data == nil {
			req.Blocks = append(req.Blocks, protocol.BlockRef(b))
			continue
		}
		if _, err := tmp.WriteAt(data, b.Offset); err != nil {
			return err
		}
		p.stats.BlocksReused++
	}
	if len(req.Blocks) == 0 {
		return nil
	}
	return requestBlocks(p.ctx, p.conn, p.timeout, req, func(ref protocol.BlockRef, data []byte) error {
		p.stats.BlocksFetched++
		p.progress.Received(len(data))
		_, err := tmp.WriteAt(data, ref.Offset)
		return err
	})
}

func validBlocks(rf protocol.FileMeta) bool {
	var end int64
	for _, b := range rf.Blocks {
		if b.Offset != end || !validLength(b) {
			return false
		}
		end += int64(b.Length)
	}
	return end == rf.Size
}

func validLength(b chunker.Chunk) bool {
	return b.Length > 0 && b.Length <= protocol.MaxFrameSize-hashing.Size
}
