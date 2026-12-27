//go:build darwin || freebsd || netbsd

package scanner

import (
	"io/fs"
	"os"
	"syscall"
)

func changeTime(_ *os.File, info fs.FileInfo) int64 {
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		return stat.Ctimespec.Nano()
	}
	return 0
}
