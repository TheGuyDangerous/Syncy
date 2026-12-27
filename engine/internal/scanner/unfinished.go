package scanner

import (
	"errors"
	"os"
	"time"
)

const watchMargin = 20 * time.Millisecond

var errUnfinished = errors.New("the file is still being written")

func WithSettling(settling *Settling) Option {
	return func(s *Scanner) { s.settling = settling }
}

func HoldUnfinished() Option {
	return func(s *Scanner) { s.holding = true }
}

func (s *Scanner) watch(root *os.Root, idx *Index, fresh map[string]time.Time) {
	var until time.Time
	for _, ready := range fresh {
		until = later(until, ready)
	}
	time.Sleep(time.Until(until) + watchMargin)
	for path := range fresh {
		fi := idx.Files[path]
		info, err := root.Lstat(path)
		if err != nil {
			delete(idx.Files, path)
			idx.fail(path, err)
			continue
		}
		now := time.Now()
		ready, _ := s.settling.look(path, info, now, !s.holding)
		if ready.After(now) || info.Size() != fi.Size || !info.ModTime().Equal(fi.ModTime) {
			delete(idx.Files, path)
			idx.Waiting[path] = true
		}
	}
}
