package scanner

import (
	"io/fs"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

const clockStep = 2 * time.Second

type Memory interface {
	Recall(path string) (core.KnownFile, bool)
	Remember(path string, file core.KnownFile)
	Forget(path string)
}

func WithMemory(memory Memory) Option {
	return func(s *Scanner) { s.memory = memory }
}

func (s *Scanner) recall(rel string, stat fs.FileInfo, changed int64) (fi FileInfo, ok bool) {
	if s.memory == nil {
		return fi, false
	}
	known, ok := s.memory.Recall(rel)
	if !ok || !known.Matches(stat.Size(), stat.ModTime().UnixNano(), changed) {
		return fi, false
	}
	return describe(rel, stat, known), true
}

func (s *Scanner) remember(rel string, known core.KnownFile, started time.Time) {
	if s.memory != nil && started.Sub(time.Unix(0, known.Modified)).Abs() > clockStep {
		s.memory.Remember(rel, known)
	}
}

func describe(rel string, stat fs.FileInfo, known core.KnownFile) FileInfo {
	return FileInfo{
		Path:    rel,
		Size:    known.Size,
		ModTime: stat.ModTime().UTC(),
		Mode:    stat.Mode().Perm(),
		Hash:    known.Hash,
		Blocks:  known.Blocks,
	}
}
