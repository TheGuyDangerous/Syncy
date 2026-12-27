//go:build !windows && !darwin && !dragonfly && !freebsd && !netbsd && !openbsd

package fswatch

import "math"

const perEntry = 0

func systemLimit() int64 { return math.MaxInt64 }

func cost(string) int64 { return 1 }
