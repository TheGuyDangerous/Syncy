package syncengine

import (
	"maps"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func agreedHashes(f core.Folder, idx *scanner.Index, before, seen map[string]hashing.Hash) map[string]hashing.Hash {
	agreed := indexHashes(idx)
	if !f.Sends() {
		agreed = maps.Clone(before)
	}
	maps.Copy(agreed, seen)
	return agreed
}
