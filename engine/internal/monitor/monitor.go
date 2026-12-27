package monitor

import (
	"context"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fswatch"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

const (
	collectTime   = 200 * time.Millisecond
	waitingTime   = 5 * time.Second
	shortestPause = time.Second
	longestPause  = 30 * time.Second
	pauseShare    = 9
)

type Monitor struct {
	Watch    func() (*fswatch.Watcher, error)
	Watching func()
	Wanted   func() bool
	Scan     func() (*scanner.Index, error)
	Tell     func()

	last map[string]scanner.FileInfo
}

func (m *Monitor) Run(ctx context.Context) error {
	w, err := m.Watch()
	if err != nil {
		return err
	}
	defer w.Close()
	m.Watching()
	m.Tell()
	var again <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return nil
		case _, ok := <-w.Changed():
			if !ok {
				return w.Close()
			}
		case <-again:
		}
		rest(ctx, collectTime)
		select {
		case <-w.Changed():
		default:
		}
		waiting, worked := m.look()
		again = nil
		if waiting {
			again = time.After(waitingTime)
		}
		rest(ctx, pauseAfter(worked))
	}
}

func (m *Monitor) look() (waiting bool, worked time.Duration) {
	if !m.Wanted() {
		m.last = nil
		return false, 0
	}
	idx, err := m.Scan()
	if err != nil {
		return false, 0
	}
	if m.news(idx) {
		m.Tell()
	}
	return len(idx.Waiting) > 0, idx.Worked
}

func (m *Monitor) news(idx *scanner.Index) bool {
	first := m.last == nil
	changes := scanner.Diff(&scanner.Index{Files: m.last}, idx)
	m.last = make(map[string]scanner.FileInfo, len(idx.Files))
	for path, file := range idx.Files {
		file.Blocks = nil
		m.last[path] = file
	}
	return first || len(changes) > 0
}

func pauseAfter(worked time.Duration) time.Duration {
	return min(max(shortestPause, pauseShare*worked), longestPause)
}

func rest(ctx context.Context, pause time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(pause):
	}
}
