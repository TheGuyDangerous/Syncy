package fswatch

import "golang.org/x/sys/unix"

const shareOfFiles = 3

func systemLimit() int64 {
	var files unix.Rlimit
	if err := unix.Getrlimit(unix.RLIMIT_NOFILE, &files); err != nil {
		return 0
	}
	return int64(min(files.Cur, 1<<62)) / shareOfFiles
}
