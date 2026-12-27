package daemon

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

type files map[string]string

func longText(lines int) string {
	var text strings.Builder
	for i := range lines {
		fmt.Fprintf(&text, "line %d of a long text\n", i)
	}
	return text.String()
}

func (d *device) path(name string) string {
	return filepath.Join(d.dir, filepath.FromSlash(name))
}

func (d *device) write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(d.path(name)), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(d.path(name), []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func (d *device) read(t *testing.T) files {
	t.Helper()
	got := files{}
	err := filepath.WalkDir(d.dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".syncy-versions" {
				return fs.SkipDir
			}
			return nil
		}
		name, err := filepath.Rel(d.dir, path)
		if err != nil || name == fsafe.MarkFile {
			return err
		}
		content, err := os.ReadFile(path)
		got[filepath.ToSlash(name)] = string(content)
		return err
	})
	if err != nil {
		t.Fatalf("reading the folder: %v", err)
	}
	return got
}

func (d *device) wantFiles(t *testing.T, want files) {
	t.Helper()
	got := d.read(t)
	for name, content := range want {
		if found, ok := got[name]; !ok {
			t.Errorf("device %s: %s is missing", d.name, name)
		} else if found != content {
			t.Errorf("device %s: %s has %d bytes of other content, want %d bytes", d.name, name, len(found), len(content))
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("device %s: %s should not be there", d.name, name)
		}
	}
}

func wantEverywhere(t *testing.T, devices []*device, want files) {
	t.Helper()
	for _, d := range devices {
		d.wantFiles(t, want)
	}
}
