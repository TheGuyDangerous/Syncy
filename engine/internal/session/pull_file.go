package session

import (
	"errors"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/conflict"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

var errName = errors.New("this name is not allowed")

func (p *puller) pull(rf protocol.FileMeta) error {
	if !fsafe.Syncable(rf.Path) {
		return errName
	}
	lf, hasLocal := p.local.Files[rf.Path]
	if hasLocal && lf.Hash == rf.Hash {
		p.stats.Same[rf.Path] = rf.Hash
		return nil
	}
	if hasLocal && p.baseline != nil {
		switch classify(lf.Hash, rf.Hash, p.baseline[rf.Path]) {
		case keepLocal:
			p.stats.Kept[rf.Path] = rf.Hash
			return nil
		case conflictCopy:
			name := conflict.ConflictName(rf.Path, p.localID, time.Now())
			if err := p.transfer(rf, name, nil); err != nil {
				return err
			}
			p.stats.Kept[rf.Path] = rf.Hash
			p.stats.Conflicts++
			p.stats.FilesUpdated++
			return nil
		}
	}
	var known *scanner.FileInfo
	if hasLocal {
		known = &lf
	}
	err := p.transfer(rf, rf.Path, known)
	if err != nil && !errors.Is(err, errSame) {
		return err
	}
	if err == nil {
		p.stats.FilesUpdated++
	}
	p.stats.Same[rf.Path] = rf.Hash
	return nil
}
