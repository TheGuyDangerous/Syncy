package core

import "github.com/TheGuyDangerous/Syncy/engine/internal/hashing"

type Agreed struct {
	Hash      hashing.Hash
	TimeHere  int64
	TimeThere int64
}
