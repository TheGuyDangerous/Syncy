package versioning

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

type Store struct {
	dir  string
	keep int
}

type Version struct {
	Stamp   string
	Path    string
	ModTime time.Time
	Size    int64
}

func New(dir string, keep int) *Store {
	return &Store{dir: dir, keep: keep}
}

func (s *Store) Archive(root, relPath string) error {
	if !fsafe.Local(relPath) {
		return fsafe.ErrUnsafePath
	}
	src := filepath.Join(root, filepath.FromSlash(relPath))
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return errors.New("versioning: cannot archive a directory")
	}

	versions, err := s.Versions(relPath)
	if err != nil {
		return err
	}
	if alreadySaved(versions, src, info) {
		return nil
	}
	dst := s.freePath(relPath, saveStamp(time.Now(), versions))
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	sweep(dir)
	if err := saveCopy(src, dst, info.ModTime()); err != nil {
		return err
	}
	return s.prune(relPath)
}

func (s *Store) Versions(relPath string) ([]Version, error) {
	if !fsafe.Local(relPath) {
		return nil, fsafe.ErrUnsafePath
	}
	rel := filepath.FromSlash(relPath)
	dir := filepath.Join(s.dir, filepath.Dir(rel))
	base := filepath.Base(rel)

	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var versions []Version
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		stamp, ok := stampOf(name, base)
		if !ok {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		if parseStamp(stamp).cutOff(info.ModTime()) {
			continue
		}
		versions = append(versions, Version{
			Stamp:   stamp,
			Path:    filepath.Join(dir, name),
			ModTime: info.ModTime(),
			Size:    info.Size(),
		})
	}
	slices.SortFunc(versions, func(a, b Version) int {
		return parseStamp(b.Stamp).compare(parseStamp(a.Stamp))
	})
	return versions, nil
}

func (s *Store) Restore(root, relPath, stamp string) error {
	if !fsafe.Local(relPath) {
		return fsafe.ErrUnsafePath
	}
	rel := filepath.FromSlash(relPath)
	prefix, ext := splitName(filepath.Base(rel))
	archived := filepath.Join(s.dir, filepath.Dir(rel), prefix+"~"+stamp+ext)
	if _, err := os.Stat(archived); err != nil {
		return err
	}
	dst := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return copyFile(archived, dst)
}

func (s *Store) prune(relPath string) error {
	if s.keep <= 0 {
		return nil
	}
	versions, err := s.Versions(relPath)
	if err != nil {
		return err
	}
	for _, v := range versions[min(s.keep, len(versions)):] {
		if err := os.Remove(v.Path); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) freePath(relPath string, next stamp) string {
	rel := filepath.FromSlash(relPath)
	dir := filepath.Join(s.dir, filepath.Dir(rel))
	prefix, ext := splitName(filepath.Base(rel))
	for {
		candidate := filepath.Join(dir, prefix+"~"+next.String()+ext)
		if _, err := os.Lstat(candidate); err != nil {
			return candidate
		}
		next.number++
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
