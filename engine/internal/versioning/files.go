package versioning

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

var ErrNoVersion = errors.New("this earlier version does not exist")

type File struct {
	Path     string `json:"path"`
	Versions int    `json:"versions"`
	Missing  bool   `json:"missing"`
}

func (s *Store) Files() ([]File, error) {
	counts := map[string]int{}
	err := fs.WalkDir(os.DirFS(s.dir), ".", func(name string, e fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || e.IsDir() {
			return err
		}
		_, ok, err := readVersion(filepath.Join(s.dir, filepath.Dir(filepath.FromSlash(name))), e)
		if !ok || err != nil {
			return err
		}
		base, _, _ := splitCopy(e.Name())
		if rel := path.Join(path.Dir(name), base); fsafe.Syncable(rel) {
			counts[rel]++
		}
		return nil
	})
	files := make([]File, 0, len(counts))
	for _, rel := range slices.Sorted(maps.Keys(counts)) {
		files = append(files, File{Path: rel, Versions: counts[rel]})
	}
	return files, err
}

func (s *Store) Listed(relPath string) (string, error) {
	if !fsafe.Syncable(relPath) {
		return "", fsafe.ErrUnsafePath
	}
	files, err := s.Files()
	if err != nil {
		return "", err
	}
	at := slices.IndexFunc(files, func(f File) bool { return f.Path == relPath })
	if at < 0 {
		return "", ErrNoVersion
	}
	return files[at].Path, nil
}

func (s *Store) Open(relPath, stamp string) (*os.File, error) {
	versions, err := s.Versions(relPath)
	if err != nil {
		return nil, err
	}
	at := slices.IndexFunc(versions, func(v Version) bool { return v.Stamp == stamp })
	if at < 0 {
		return nil, ErrNoVersion
	}
	return os.Open(versions[at].Path)
}
