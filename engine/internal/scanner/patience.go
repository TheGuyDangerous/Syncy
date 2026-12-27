package scanner

import "time"

const (
	busyTime    = time.Minute
	quickSaves  = 3
	savePace    = 30 * time.Second
	longestHold = 6 * time.Hour
	mebibyte    = 1 << 20
)

type Patience struct {
	Quiet time.Duration
	Rest  time.Duration
	Hold  time.Duration
	Open  time.Duration
}

func DefaultPatience() Patience {
	return Patience{
		Quiet: 2 * time.Second,
		Rest:  10 * time.Second,
		Hold:  10 * time.Minute,
		Open:  time.Minute,
	}
}

func (p Patience) holdFor(growth int64) time.Duration {
	return min(p.Hold+time.Duration(max(0, growth)/mebibyte)*time.Minute, longestHold)
}
