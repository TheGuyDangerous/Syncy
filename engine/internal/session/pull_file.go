package session

import (
	"errors"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

var errName = errors.New("this name is not allowed")

func (p *puller) decide(rf protocol.FileMeta) resolution {
	lf, hasLocal := p.local.Files[rf.Path]
	if hasLocal && lf.Hash == rf.Hash || p.local.Unknown(rf.Path) {
		return keepLocal
	}
	if !hasLocal || p.agreed == nil {
		return takeRemote
	}
	action := classify(lf, rf, p.agreed[rf.Path])
	if action == conflictCopy && (p.local.Gave(rf.Path, rf.Hash) || hasConflictCopy(p.local, rf)) {
		return keepLocal
	}
	return action
}

func (p *puller) pull(rf protocol.FileMeta) (core.Agreed, error) {
	agreed := core.Agreed{Hash: rf.Hash, TimeThere: rf.ModUnix}
	if !fsafe.Syncable(rf.Path) {
		return agreed, errName
	}
	lf, hasLocal := p.local.Files[rf.Path]
	target := rf.Path
	var known *scanner.FileInfo
	switch p.decide(rf) {
	case keepLocal:
		if lf.Hash == rf.Hash {
			p.stats.Same[rf.Path] = rf.Hash
			agreed.TimeHere = lf.ModTime.UnixNano()
		}
		return agreed, nil
	case conflictCopy:
		target = freeConflictName(p.root, rf.Path, p.localID)
	case takeRemote:
		if hasLocal {
			known = &lf
		}
	}
	modified, err := p.transfer(rf, target, known)
	if err != nil && !errors.Is(err, errSame) {
		return agreed, err
	}
	if err == nil {
		p.stats.FilesUpdated++
		p.progress.FileReceived(target)
	}
	if target != rf.Path {
		p.stats.Conflicts++
		p.progress.Conflict(target)
		return agreed, nil
	}
	p.stats.Same[rf.Path] = rf.Hash
	agreed.TimeHere = modified
	return agreed, nil
}
