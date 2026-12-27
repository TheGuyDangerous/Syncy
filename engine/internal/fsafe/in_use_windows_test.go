package fsafe

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestInUseKnowsAFileThatAnotherProgramHolds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "held.txt")
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	held, err := syscall.CreateFile(name, syscall.GENERIC_WRITE, 0, nil, syscall.CREATE_NEW, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer syscall.CloseHandle(held)
	if _, err := os.Open(path); !InUse(err) {
		t.Errorf("err = %v, want it to count as in use", err)
	}
	if _, err := os.Open(path + "x"); InUse(err) {
		t.Errorf("err = %v, a missing file is not in use", err)
	}
}
