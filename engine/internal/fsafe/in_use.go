package fsafe

import (
	"errors"
	"runtime"
	"syscall"
)

const (
	windowsSharingViolation = syscall.Errno(32)
	windowsLockViolation    = syscall.Errno(33)
)

func InUse(err error) bool {
	return runtime.GOOS == "windows" &&
		(errors.Is(err, windowsSharingViolation) || errors.Is(err, windowsLockViolation))
}
