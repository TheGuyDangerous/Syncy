//go:build !windows

package fswatch

import (
	"errors"
	"sync/atomic"
	"syscall"
)

var (
	inUse atomic.Int64
	limit = systemLimit
)

func take(n int64) error {
	if inUse.Add(n) > limit() && n > 0 {
		return ErrTooMany
	}
	return nil
}

func tooMany(err error) error {
	for _, full := range []error{syscall.ENOSPC, syscall.EMFILE, syscall.ENFILE} {
		if errors.Is(err, full) {
			return ErrTooMany
		}
	}
	return err
}
