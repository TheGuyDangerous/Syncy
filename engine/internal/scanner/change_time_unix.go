//go:build linux || openbsd || dragonfly || solaris

package scanner

import (
	"io/fs"
	"os"
	"syscall"
)

func changeTime(_ *os.File, info fs.FileInfo) int64 {
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		return stat.Ctim.Nano()
	}
	return 0
}
