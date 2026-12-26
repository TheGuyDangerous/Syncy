package session

import (
	"errors"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

var errName = errors.New("this name is not allowed")

func (p *puller) decide(rf protocol.FileMeta) resolution {
	lf, hasLocal := p.local.Files[rf.Path]
	if hasLocal && lf.Hash == rf.Hash {
		return keepLocal
	}
	if !hasLocal || p.baseline == nil {
		return takeRemote
	}
	action := classify(lf.Hash, rf.Hash, p.baseline[rf.Path])
	if action == conflictCopy && hasConflictCopy(p.local, rf) {
		return keepLocal
	}
	return action
}

func (p *puller) pull(rf protocol.FileMeta) error {
	if !fsafe.Syncable(rf.Path) {
		return errName
	}
	lf, hasLocal := p.local.Files[rf.Path]
	target := rf.Path
	var known *scanner.FileInfo
	switch p.decide(rf) {
	case keepLocal:
		if lf.Hash == rf.Hash {
			p.stats.Same[rf.Path] = rf.Hash
		}
		return nil
	case conflictCopy:
		target = freeConflictName(p.root, rf.Path, p.localID)
	case takeRemote:
		if hasLocal {
			known = &lf
		}
	}
	err := p.transfer(rf, target, known)
	if err != nil && !errors.Is(err, errSame) {
		return err
	}
	if err == nil {
		p.stats.FilesUpdated++
		p.progress.FileReceived(target)
	}
	if target != rf.Path {
		p.stats.Conflicts++
		p.progress.Conflict(target)
		return nil
	}
	p.stats.Same[rf.Path] = rf.Hash
	return nil
}
