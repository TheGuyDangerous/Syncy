package core

import (
	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

type KnownFile struct {
	Size     int64
	Modified int64
	Changed  int64
	Hash     hashing.Hash
	Blocks   []chunker.Chunk
}

func (k KnownFile) Matches(size, modified, changed int64) bool {
	return k.Size == size && k.Modified == modified && k.Changed == changed
}
