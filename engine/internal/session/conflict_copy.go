package session

import (
	"os"
	"path/filepath"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/conflict"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func hasConflictCopy(local *scanner.Index, rf protocol.FileMeta) bool {
	for name, file := range local.Files {
		if file.Hash == rf.Hash && conflict.IsCopyOf(name, rf.Path) {
			return true
		}
	}
	return false
}

func freeConflictName(dir, relPath string, id core.DeviceID) string {
	for when := time.Now(); ; when = when.Add(time.Second) {
		name := conflict.ConflictName(relPath, id, when)
		if _, err := os.Lstat(filepath.Join(dir, filepath.FromSlash(name))); err != nil {
			return name
		}
	}
}
