package session

import "github.com/TheGuyDangerous/Syncy/engine/internal/protocol"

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

func (p *puller) outstanding(files []protocol.FileMeta) (count int, bytes int64) {
	for _, rf := range files {
		if !p.usable(rf) || p.decide(rf) == keepLocal {
			continue
		}
		count++
		for _, b := range rf.Blocks {
			if _, ok := p.blocks[b.Hash]; !ok {
				bytes += int64(b.Length)
			}
		}
	}
	return count, bytes
}
