package session

import (
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

type Progress interface {
	Planned(files int, bytes int64)
	Received(bytes int)
	FileReceived(path string)
	Conflict(path string)
}

type silent struct{}

func (silent) Planned(int, int64)  {}
func (silent) Received(int)        {}
func (silent) FileReceived(string) {}
func (silent) Conflict(string)     {}

func WithProgress(p Progress) Option {
	return func(c *config) { c.progress = p }
}

func outstanding(remote []protocol.FileMeta, local *scanner.Index, blocks map[hashing.Hash]blockLoc, cfg *config) (int, int64) {
	var files int
	var bytes int64
	for _, rf := range remote {
		if action := decide(rf, local, cfg); action == nothing || action == keepLocal {
			continue
		}
		files++
		for _, b := range missingBlocks(rf, blocks) {
			bytes += int64(b.Length)
		}
	}
	return files, bytes
}
