package versioning

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

const (
	largeSize = 512 << 20
	rootKey   = "SYNCY_TEST_ARCHIVE_ROOT"
)

func TestArchiveUntilKilled(t *testing.T) {
	root := os.Getenv(rootKey)
	if root == "" {
		t.Skip("only runs as a process of TestKilledWhileSavingLeavesNoVersion")
	}
	_ = New(filepath.Join(root, fsafe.VersionsDir), 10).Archive(root, "film.bin")
}

func TestKilledWhileSavingLeavesNoVersion(t *testing.T) {
	s, root := newStore(t, 10)
	writeAt(t, root, "film.bin", nil, firstEdit)
	if err := os.Truncate(filepath.Join(root, "film.bin"), largeSize); err != nil {
		t.Fatalf("Truncate: %v", err)
	}
	saving := exec.Command(os.Args[0], "-test.run=^TestArchiveUntilKilled$")
	saving.Env = append(os.Environ(), rootKey+"="+root)
	if err := saving.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(time.Millisecond) {
		if entries, _ := os.ReadDir(s.dir); len(entries) > 0 {
			break
		}
	}
	_ = saving.Process.Kill()
	_ = saving.Wait()

	if len(names(t, s.dir)) == 0 {
		t.Fatal("saving did not start")
	}
	versions, err := s.Versions("film.bin")
	if err != nil {
		t.Fatalf("Versions: %v", err)
	}
	for _, v := range versions {
		if v.Size != largeSize {
			t.Errorf("a copy with %d of %d bytes is listed", v.Size, int64(largeSize))
		}
	}
}
