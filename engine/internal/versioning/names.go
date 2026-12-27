package versioning

import (
	"path/filepath"
	"strings"
)

func splitCopy(copyName string) (base, stamp string, ok bool) {
	rest, ext := splitName(copyName)
	at := strings.LastIndexByte(rest, '~')
	if at < 0 || !stampPattern.MatchString(rest[at+1:]) {
		return "", "", false
	}
	return rest[:at] + ext, rest[at+1:], true
}

func splitName(base string) (prefix, ext string) {
	ext = filepath.Ext(base)
	return base[:len(base)-len(ext)], ext
}
