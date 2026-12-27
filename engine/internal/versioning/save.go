package versioning

import (
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

const leftoverAge = time.Hour

var errChanged = errors.New("the file changed while its earlier version was saved")

func saveCopy(src, dst string, before os.FileInfo) (err error) {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmpName := filepath.Join(filepath.Dir(dst), fsafe.TempPrefix+rand.Text()+fsafe.TempSuffix)
	tmp, err := os.OpenFile(tmpName, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := io.Copy(tmp, in); err != nil {
		return err
	}
	after, err := in.Stat()
	if err != nil {
		return err
	}
	if after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
		return errChanged
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Chtimes(tmpName, before.ModTime(), before.ModTime())
	return os.Rename(tmpName, dst)
}

func sweep(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), fsafe.TempPrefix) || !strings.HasSuffix(e.Name(), fsafe.TempSuffix) {
			continue
		}
		if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > leftoverAge {
			_ = os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

func sameContent(versions []Version, src string, size int64) int {
	var current hashing.Hash
	return slices.IndexFunc(versions, func(v Version) bool {
		if v.Size != size {
			return false
		}
		if current.IsZero() {
			var err error
			if current, err = hashing.OfFile(src); err != nil {
				return false
			}
		}
		saved, err := hashing.OfFile(v.Path)
		return err == nil && saved == current
	})
}
