package daemon

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func (d *device) loseFolder(t *testing.T) {
	t.Helper()
	d.dir = filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(d.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	d.setFolder(t, core.SendReceive, false)
	if err := os.RemoveAll(d.dir); err != nil {
		t.Fatal(err)
	}
}
