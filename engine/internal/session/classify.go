package session

import "github.com/TheGuyDangerous/Syncy/engine/internal/hashing"

type resolution int

const (
	takeRemote resolution = iota
	keepLocal
	conflictCopy
)

func classify(local, remote, baseline hashing.Hash) resolution {
	if !baseline.IsZero() {
		if local == baseline {
			return takeRemote
		}
		if remote == baseline {
			return keepLocal
		}
	}
	return conflictCopy
}
