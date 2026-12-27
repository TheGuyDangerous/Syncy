package monitor

import "time"

const (
	calmTime  = time.Minute
	quickNews = 3
	slowPace  = 30 * time.Second
)

type told struct {
	times int
	last  time.Time
}

type pace map[string]told

func (p pace) allows(path string, now time.Time) bool {
	t := p[path]
	if t.times >= quickNews && now.Sub(t.last) < slowPace {
		return false
	}
	p[path] = told{times: t.times + 1, last: now}
	return true
}

func (p pace) forgetCalm(now time.Time) {
	for path, t := range p {
		if now.Sub(t.last) > calmTime {
			delete(p, path)
		}
	}
}
