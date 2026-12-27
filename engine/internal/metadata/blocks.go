package metadata

import (
	"encoding/binary"
	"errors"

	"github.com/TheGuyDangerous/Syncy/engine/internal/chunker"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

const packedBlock = 4 + hashing.Size

var errBlocks = errors.New("metadata: the stored parts do not fit the file")

func packBlocks(blocks []chunker.Chunk) []byte {
	out := make([]byte, 0, len(blocks)*packedBlock)
	for _, b := range blocks {
		out = binary.BigEndian.AppendUint32(out, uint32(b.Length))
		out = append(out, b.Hash[:]...)
	}
	return out
}

func unpackBlocks(packed []byte, size int64) ([]chunker.Chunk, error) {
	if len(packed)%packedBlock != 0 {
		return nil, errBlocks
	}
	blocks := make([]chunker.Chunk, 0, len(packed)/packedBlock)
	var end int64
	for ; len(packed) > 0; packed = packed[packedBlock:] {
		b := chunker.Chunk{
			Offset: end,
			Length: int(binary.BigEndian.Uint32(packed)),
			Hash:   hashing.Hash(packed[4:packedBlock]),
		}
		blocks = append(blocks, b)
		end += int64(b.Length)
	}
	if end != size {
		return nil, errBlocks
	}
	return blocks, nil
}
