package scanner

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

func (s *Scanner) scanFile(root *os.Root, rel string) (fi FileInfo, ready time.Time, err error) {
	f, err := root.Open(rel)
	if err != nil {
		return fi, ready, err
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return fi, ready, err
	}
	if s.settling == nil {
		fi, err = s.readFile(f, rel, stat)
		return fi, ready, err
	}
	return s.readSettled(f, rel, stat)
}

func (s *Scanner) readFile(f *os.File, rel string, stat fs.FileInfo) (FileInfo, error) {
	changed := changeTime(f, stat)
	if fi, ok := s.recall(rel, stat, changed); ok {
		return fi, nil
	}
	started := time.Now()
	content, err := s.readContent(f)
	if err != nil {
		return FileInfo{}, err
	}
	content.Modified, content.Changed = stat.ModTime().UnixNano(), changed
	fi := describe(rel, stat, content)
	after, err := f.Stat()
	if err != nil {
		return fi, err
	}
	if !content.Matches(after.Size(), after.ModTime().UnixNano(), changeTime(f, after)) {
		return fi, errUnfinished
	}
	s.remember(rel, content, started)
	return fi, nil
}

func (s *Scanner) readContent(r io.Reader) (content core.KnownFile, err error) {
	hasher := hashing.NewHasher()
	err = s.chunker.Split(io.TeeReader(r, hasher), func(c chunker.Chunk) error {
		content.Size += int64(c.Length)
		content.Blocks = append(content.Blocks, c)
		return nil
	})
	content.Hash = hasher.Sum()
	return content, err
}

func (s *Scanner) readSettled(f *os.File, rel string, stat fs.FileInfo) (fi FileInfo, ready time.Time, err error) {
	now := time.Now()
	ready, open := s.settling.look(rel, stat, now, !s.holding)
	if !open && ready.After(now.Add(s.settling.patience.Quiet)) {
		return fi, ready, errUnfinished
	}
	fi, err = s.readFile(f, rel, stat)
	if errors.Is(err, errUnfinished) {
		if open && isPrefix(fi, f) {
			err = nil
		} else if after, statErr := f.Stat(); statErr == nil {
			s.settling.look(rel, after, time.Now(), !s.holding)
		}
	}
	if err != nil {
		return fi, ready, err
	}
	if open {
		s.settling.give(rel, fi.Hash)
		return fi, time.Time{}, nil
	}
	if !ready.After(now) {
		ready = time.Time{}
	}
	return fi, ready, nil
}

func isPrefix(fi FileInfo, f *os.File) bool {
	again, err := hashing.OfReader(io.NewSectionReader(f, 0, fi.Size))
	return err == nil && again == fi.Hash
}
