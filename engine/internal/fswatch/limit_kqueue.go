//go:build darwin || dragonfly || freebsd || netbsd || openbsd

package fswatch

import (
	"os"
	"syscall"
)

const (
	perEntry     = 1
	shareOfFiles = 3
)

func systemLimit() int64 {
	var files syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &files); err != nil {
		return 0
	}
	return int64(files.Cur) / shareOfFiles
}

func cost(dir string) int64 {
	entries, _ := os.ReadDir(dir)
	return int64(len(entries))
}
