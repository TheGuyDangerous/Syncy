package syncengine

import (
	"maps"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
)

func agreedHashes(f core.Folder, idx *scanner.Index, before map[string]hashing.Hash, stats session.Stats) map[string]hashing.Hash {
	agreed := indexHashes(idx)
	if !f.Sends() {
		agreed = maps.Clone(before)
	}
	maps.Copy(agreed, stats.Seen)
	maps.DeleteFunc(agreed, func(path string, _ hashing.Hash) bool { _, ok := stats.Failed[path]; return ok })
	for path, old := range before {
		if _, ok := stats.Failed[path]; ok {
			agreed[path] = old
		}
	}
	return agreed
}
