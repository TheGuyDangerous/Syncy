package session

import (
	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

type blockLoc struct {
	path   string
	offset int64
	length int
}

func buildBlockIndex(idx *scanner.Index) map[hashing.Hash]blockLoc {
	m := make(map[hashing.Hash]blockLoc)
	for _, fi := range idx.Files {
		for _, b := range fi.Blocks {
			if _, ok := m[b.Hash]; !ok {
				m[b.Hash] = blockLoc{path: fi.Path, offset: b.Offset, length: b.Length}
			}
		}
	}
	return m
}

func (p *puller) localBlock(b chunker.Chunk) []byte {
	loc, ok := p.blocks[b.Hash]
	if !ok {
		return nil
	}
	f, err := openFile(p.root, loc.path)
	if err != nil {
		return nil
	}
	defer f.Close()
	data, _ := readBlock(f, chunker.Chunk{Offset: loc.offset, Length: loc.length, Hash: b.Hash})
	return data
}
