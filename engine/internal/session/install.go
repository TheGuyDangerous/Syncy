package session

import (
	"errors"
	"io/fs"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

const leftoverAge = time.Hour

var (
	errSame    = errors.New("the file is already here")
	errChanged = errors.New("a newer or different file is already here and was kept")

	installing sync.Mutex
)

func (p *puller) install(tmpName, target string, want hashing.Hash, known *scanner.FileInfo) error {
	installing.Lock()
	defer installing.Unlock()
	if !p.permitted() {
		return ErrNotPermitted
	}
	if err := p.check(target, want, known); err != nil {
		return err
	}
	if known != nil {
		if err := p.unchanged(target, known.Hash); err != nil {
			return err
		}
	}
	if p.versions != nil && known != nil {
		if err := p.versions.Archive(p.root.Name(), target); err != nil {
			return err
		}
		if err := p.check(target, want, known); err != nil {
			return err
		}
	}
	return p.root.Rename(tmpName, target)
}

func (p *puller) check(target string, want hashing.Hash, known *scanner.FileInfo) error {
	info, err := fsafe.Lstat(p.root, target)
	if errors.Is(err, fs.ErrNotExist) {
		if known == nil {
			return nil
		}
		return errChanged
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errNotFile
	}
	if known != nil && info.Size() == known.Size && info.ModTime().Equal(known.ModTime) {
		return nil
	}
	if p.holds(target, want) {
		return errSame
	}
	return errChanged
}

func (p *puller) unchanged(target string, known hashing.Hash) error {
	sum, err := p.contentOf(target)
	if err == nil && sum != known {
		p.local.Outdated(target)
		return errChanged
	}
	return err
}

func (p *puller) holds(target string, want hashing.Hash) bool {
	sum, err := p.contentOf(target)
	return err == nil && sum == want
}

func (p *puller) contentOf(target string) (sum hashing.Hash, err error) {
	f, err := openFile(p.root, target)
	if err != nil {
		return sum, err
	}
	defer f.Close()
	return hashing.OfReader(f)
}

func (p *puller) sweep(dir string) {
	if p.swept[dir] {
		return
	}
	p.swept[dir] = true
	entries, _ := fs.ReadDir(p.root.FS(), dir)
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), fsafe.TempPrefix) || !strings.HasSuffix(e.Name(), fsafe.TempSuffix) {
			continue
		}
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > leftoverAge {
			_ = p.root.Remove(path.Join(dir, e.Name()))
		}
	}
}
