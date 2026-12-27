package scanner

import (
	"io/fs"
	"slices"
	"sync"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

type sighting struct {
	size     int64
	mod      time.Time
	since    time.Time
	ready    time.Time
	held     time.Time
	heldSize int64
	opened   time.Time
	given    []hashing.Hash
	saves    int
}

type Settling struct {
	patience Patience
	mu       sync.Mutex
	files    map[string]*sighting
}

func NewSettling(p Patience) *Settling {
	return &Settling{patience: p, files: map[string]*sighting{}}
}

func (s *Settling) look(path string, info fs.FileInfo, now time.Time, hold Hold) (ready time.Time, open bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.files[path]
	if f == nil {
		since := earlier(now, info.ModTime())
		f = &sighting{since: since, ready: since.Add(s.patience.Quiet)}
		s.files[path] = f
	} else if f.size != info.Size() || !f.mod.Equal(info.ModTime()) {
		f.ready = s.readyAfterChange(f, info.ModTime(), now)
		f.since = now
	}
	f.size, f.mod = info.Size(), info.ModTime()
	if !f.ready.After(now) {
		f.ready, f.held = time.Time{}, time.Time{}
		if hold == HoldRestless && f.saves > quickSaves {
			return f.since.Add(savePace), false
		}
		return f.ready, false
	}
	if f.held.IsZero() {
		f.held, f.heldSize = now, f.size
	}
	return f.ready, hold == HoldNothing && s.due(f, now)
}

func (s *Settling) readyAfterChange(f *sighting, mod, now time.Time) time.Time {
	quiet := now.Add(s.patience.Quiet)
	rested := now.Sub(f.since)
	if rested >= busyTime {
		f.saves = 0
	}
	if f.held.IsZero() {
		if f.saves++; rested >= min(s.patience.Rest, busyTime) && f.saves <= quickSaves {
			return quiet
		}
	}
	written := now
	if mod.After(f.since) && mod.Before(now) {
		written = mod
	}
	return later(quiet, written.Add(s.patience.Rest))
}

func (s *Settling) due(f *sighting, now time.Time) bool {
	if now.Sub(f.opened) < s.patience.Open {
		return true
	}
	if now.Sub(later(f.held, f.opened)) < s.patience.holdFor(f.size-f.heldSize) {
		return false
	}
	f.opened, f.heldSize, f.given = now, f.size, nil
	return true
}

func (s *Settling) give(path string, hash hashing.Hash) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if f := s.files[path]; f != nil && !slices.Contains(f.given, hash) {
		f.given = append(f.given, hash)
	}
}

func (s *Settling) gave(path string, hash hashing.Hash) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.files[path]
	return f != nil && slices.Contains(f.given, hash)
}

func (s *Settling) placed(path string, info fs.FileInfo) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[path] = &sighting{size: info.Size(), mod: info.ModTime(), since: time.Now().Add(-busyTime)}
}

func (s *Settling) forgetMissing(idx *Index) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for path := range s.files {
		if _, ok := idx.Files[path]; !ok && !idx.Unknown(path) {
			delete(s.files, path)
		}
	}
}

func earlier(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
