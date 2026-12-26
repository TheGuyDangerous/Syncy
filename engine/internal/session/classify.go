package session

import (
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

type resolution int

const (
	takeRemote resolution = iota
	keepLocal
	conflictCopy
)

func classify(local scanner.FileInfo, remote protocol.FileMeta, last core.Agreed) resolution {
	switch {
	case remote.Hash == last.Hash && remote.ModUnix == last.TimeThere:
		return keepLocal
	case local.Hash == last.Hash && local.ModTime.UnixNano() == last.TimeHere:
		return takeRemote
	}
	return conflictCopy
}
