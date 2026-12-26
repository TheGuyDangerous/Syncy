package conflict

import (
	"path"
	"strings"
)

const marker = ".sync-conflict-"

func IsCopyOf(copyPath, relPath string) bool {
	stem, ext := split(relPath)
	return strings.HasPrefix(copyPath, stem+marker) && strings.HasSuffix(copyPath, ext)
}

func split(relPath string) (stem, ext string) {
	ext = path.Ext(relPath)
	return relPath[:len(relPath)-len(ext)], ext
}
