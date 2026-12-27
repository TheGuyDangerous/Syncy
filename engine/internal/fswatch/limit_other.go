//go:build !windows && !darwin

package fswatch

import "math"

func systemLimit() int64 { return math.MaxInt64 }
