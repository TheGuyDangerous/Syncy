//go:build unix

package session

import (
	"strings"
	"syscall"
	"testing"
)

func limitFileSize(t *testing.T, size uint64) (end func()) {
	t.Helper()
	var before syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
		t.Fatal(err)
	}
	limited := before
	limited.Cur = size
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limited); err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFullDiskLeavesTheCurrentFile(t *testing.T) {
	large := strings.Repeat("large", 1<<19)
	for name, c := range map[string]struct{ saved, current string }{
		"no room for the restored file": {saved: large, current: "current"},
		"no room for the current file":  {saved: "first", current: large},
	} {
		t.Run(name, func(t *testing.T) {
			dir, versions := newVersions(t, "a.bin", c.saved)
			writeFile(t, dir, "a.bin", []byte(c.current))
			stamp := stampOf(t, versions, "a.bin", c.saved)

			end := limitFileSize(t, 1<<20)
			_, err := Restore(dir, versions, "a.bin", stamp)
			end()
			if err == nil {
				t.Error("a file that does not fit gives no error")
			}
			wantOneFile(t, dir, "a.bin", c.current)
			if stampOf(t, versions, "a.bin", c.saved) != stamp {
				t.Error("the version moved")
			}
			if _, err := Restore(dir, versions, "a.bin", stamp); err != nil {
				t.Fatal(err)
			}
			wantOneFile(t, dir, "a.bin", c.saved)
		})
	}
}
