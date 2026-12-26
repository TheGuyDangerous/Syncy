package scanner

import (
	"io"
	"io/fs"
	"os"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

type FileInfo struct {
	Path    string
	Size    int64
	ModTime time.Time
	Mode    fs.FileMode
	Hash    hashing.Hash
	Blocks  []chunker.Chunk
}

type Scanner struct {
	chunker *chunker.Chunker
	skip    func(relPath string, d fs.DirEntry) bool
}

type Option func(*Scanner)

func WithSkip(skip func(relPath string, d fs.DirEntry) bool) Option {
	return func(s *Scanner) { s.skip = skip }
}

func New(ch *chunker.Chunker, opts ...Option) (*Scanner, error) {
	if ch == nil {
		var err error
		if ch, err = chunker.New(chunker.DefaultConfig()); err != nil {
			return nil, err
		}
	}
	s := &Scanner{chunker: ch}
	for _, opt := range opts {
		opt(s)
	}
	return s, nil
}

func (s *Scanner) Scan(dir string) (*Index, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	idx := &Index{Files: map[string]FileInfo{}, Failed: map[string]string{}, Skipped: map[string]string{}}
	walkErr := fs.WalkDir(root.FS(), ".", func(rel string, d fs.DirEntry, err error) error {
		if rel == "." {
			return err
		}
		if s.skip != nil && s.skip(rel, d) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if err != nil {
			idx.fail(rel, err)
			return fs.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			idx.Skipped[rel] = skipReason(d.Type())
			return nil
		}
		fi, err := s.scanFile(root, rel)
		if err != nil {
			idx.fail(rel, err)
			return nil
		}
		idx.Files[rel] = fi
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	return idx, nil
}

func (s *Scanner) scanFile(root *os.Root, rel string) (FileInfo, error) {
	f, err := root.Open(rel)
	if err != nil {
		return FileInfo{}, err
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return FileInfo{}, err
	}

	hasher := hashing.NewHasher()
	tee := io.TeeReader(f, hasher)

	var size int64
	var blocks []chunker.Chunk
	if err := s.chunker.Split(tee, func(c chunker.Chunk) error {
		size += int64(c.Length)
		blocks = append(blocks, c)
		return nil
	}); err != nil {
		return FileInfo{}, err
	}

	return FileInfo{
		Path:    rel,
		Size:    size,
		ModTime: stat.ModTime().UTC(),
		Mode:    stat.Mode().Perm(),
		Hash:    hasher.Sum(),
		Blocks:  blocks,
	}, nil
}
