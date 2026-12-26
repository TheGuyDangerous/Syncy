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
	maps.DeleteFunc(agreed, func(path string, _ hashing.Hash) bool { return scanner.Covers(stats.Failed, path) })
	for path, old := range before {
		if scanner.Covers(stats.Failed, path) {
			agreed[path] = old
		}
	}
	return agreed
}
