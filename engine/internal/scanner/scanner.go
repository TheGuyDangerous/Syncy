package scanner

import (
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
	chunker  *chunker.Chunker
	skip     func(relPath string, d fs.DirEntry) bool
	settling *Settling
	hold     Hold
	memory   Memory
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
	started := time.Now()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	idx := &Index{
		Files:    map[string]FileInfo{},
		Failed:   map[string]string{},
		Skipped:  map[string]string{},
		Waiting:  map[string]bool{},
		settling: s.settling,
		memory:   s.memory,
	}
	fresh := map[string]time.Time{}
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
		fi, ready, err := s.scanFile(root, rel)
		if err != nil {
			idx.fail(rel, err)
			return nil
		}
		idx.Files[rel] = fi
		if !ready.IsZero() {
			fresh[rel] = ready
		}
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	if len(fresh) > 0 {
		s.watch(root, idx, fresh)
	}
	if s.settling != nil {
		s.settling.forgetMissing(idx)
	}
	idx.Worked += time.Since(started)
	return idx, nil
}
