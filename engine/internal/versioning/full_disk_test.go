//go:build unix

package versioning

import (
	"fmt"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func limitFileSize(t *testing.T, size uint64) (restore func()) {
	t.Helper()
	var before syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
		t.Fatalf("Getrlimit: %v", err)
	}
	limited := before
	limited.Cur = size
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &limited); err != nil {
		t.Fatalf("Setrlimit: %v", err)
	}
	return func() {
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &before); err != nil {
			t.Fatalf("Setrlimit: %v", err)
		}
	}
}

func TestNoRoomForACopyKeepsAllEarlierOnes(t *testing.T) {
	s, root := newStore(t, 10)
	for i := range 3 {
		archiveText(t, s, root, "a.bin", fmt.Sprintf("edit %d", i), firstEdit.Add(time.Duration(i)*time.Second))
	}
	before := names(t, s.dir)
	large := strings.Repeat("large", 1<<20)
	writeAt(t, root, "a.bin", []byte(large), firstEdit.Add(time.Hour))

	restore := limitFileSize(t, 1<<20)
	for range 12 {
		if err := s.Archive(root, "a.bin"); err == nil {
			t.Error("a copy that does not fit gives no error")
		}
	}
	restore()

	if got := names(t, s.dir); !slices.Equal(got, before) {
		t.Errorf("files in the versions folder: %v, want %v", got, before)
	}
	if err := s.Archive(root, "a.bin"); err != nil {
		t.Fatalf("Archive: %v", err)
	}
	wantTexts(t, s, "a.bin", append([]string{large}, texts(2, 0)...)...)
}
