package versioning

import (
	"path/filepath"
	"regexp"
	"strings"
)

var stampPattern = regexp.MustCompile(`^-?\d{8,}-\d{6}(-\d+)?$`)

func stampOf(copyName, base string) (string, bool) {
	prefix, ext := splitName(base)
	rest, hasPrefix := strings.CutPrefix(copyName, prefix+"~")
	stamp, hasExt := strings.CutSuffix(rest, ext)
	return stamp, hasPrefix && hasExt && stampPattern.MatchString(stamp)
}

func splitName(base string) (prefix, ext string) {
	ext = filepath.Ext(base)
	return base[:len(base)-len(ext)], ext
}
