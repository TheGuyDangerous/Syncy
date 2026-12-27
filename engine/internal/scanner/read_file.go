package scanner

import (
	"io"
	"io/fs"
	"os"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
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
	hasher := hashing.NewHasher()
	tee := io.TeeReader(f, hasher)

	var size int64
	var blocks []chunker.Chunk
	if err := s.chunker.Split(tee, func(c chunker.Chunk) error {
		size += int64(c.Length)
		blocks = append(blocks, c)
		return nil
	}); err != nil {
		return FileInfo{}, err
	}

	return FileInfo{
		Path:    rel,
		Size:    size,
		ModTime: stat.ModTime().UTC(),
		Mode:    stat.Mode().Perm(),
		Hash:    hasher.Sum(),
		Blocks:  blocks,
	}, nil
}

func (s *Scanner) readSettled(f *os.File, rel string, stat fs.FileInfo) (fi FileInfo, ready time.Time, err error) {
	now := time.Now()
	ready, open := s.settling.look(rel, stat, now)
	if !open && ready.After(now.Add(s.settling.patience.Quiet)) {
		return fi, ready, errUnfinished
	}
	fi, err = s.readFile(f, rel, stat)
	if err != nil {
		return fi, ready, err
	}
	if open {
		s.settling.give(rel, fi.Hash)
		return fi, time.Time{}, nil
	}
	after, err := f.Stat()
	if err != nil {
		return fi, ready, err
	}
	if fi.Size != after.Size() || !after.ModTime().Equal(fi.ModTime) {
		s.settling.look(rel, after, time.Now())
		return fi, ready, errUnfinished
	}
	if !ready.After(now) {
		ready = time.Time{}
	}
	return fi, ready, nil
}
