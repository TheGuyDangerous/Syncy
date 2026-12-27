package session

import (
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/versioning"
)

func Restore(dir string, versions *versioning.Store, rel, stamp string) (kept string, err error) {
	rel, err = versions.Listed(rel)
	if err != nil {
		return "", err
	}
	saved, err := versions.Open(rel, stamp)
	if err != nil {
		return "", err
	}
	defer saved.Close()
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()

	p := &puller{config: config{versions: versions}, root: root, swept: map[string]bool{}}
	known, err := p.current(rel)
	if err != nil {
		return "", err
	}
	tmpName, sum, err := p.copyBeside(rel, saved, known)
	_ = saved.Close()
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Remove(tmpName) }()
	if known != nil && p.holds(rel, sum) {
		return "", nil
	}
	if err := p.install(tmpName, rel, sum, known); err != nil || known == nil {
		return "", err
	}
	if now, err := versions.Versions(rel); err == nil && len(now) > 0 {
		kept = now[0].Stamp
	}
	return kept, nil
}

func (p *puller) current(rel string) (*scanner.FileInfo, error) {
	info, err := fsafe.Lstat(p.root, rel)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errNotFile
	}
	return &scanner.FileInfo{Size: info.Size(), ModTime: info.ModTime(), Mode: info.Mode().Perm()}, nil
}

func (p *puller) copyBeside(rel string, src io.Reader, known *scanner.FileInfo) (tmpName string, sum hashing.Hash, err error) {
	dir := path.Dir(rel)
	if err := p.root.MkdirAll(dir, 0o755); err != nil {
		return "", sum, err
	}
	p.sweep(dir)
	tmpName = path.Join(dir, fsafe.TempPrefix+rand.Text()+fsafe.TempSuffix)
	tmp, err := p.root.OpenFile(tmpName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return "", sum, err
	}
	hasher := hashing.NewHasher()
	_, err = io.Copy(io.MultiWriter(tmp, hasher), src)
	if err == nil && known != nil {
		err = tmp.Chmod(known.Mode)
	}
	if err = errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		_ = p.root.Remove(tmpName)
	}
	return tmpName, hasher.Sum(), err
}
