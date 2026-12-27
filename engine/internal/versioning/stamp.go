package versioning

import (
	"cmp"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	stampLayout = "20060102-150405"

	byFileTime = 0
	bySaveTime = 1
)

var stampPattern = regexp.MustCompile(`^(-?\d{8,})-(\d{6})(?:-(\d+))?$`)

type stamp struct {
	kind   int
	date   int
	clock  int
	number int
}

func parseStamp(text string) stamp {
	var s stamp
	parts := stampPattern.FindStringSubmatch(text)
	if parts == nil {
		return s
	}
	s.date, _ = strconv.Atoi(parts[1])
	s.clock, _ = strconv.Atoi(parts[2])
	s.number, _ = strconv.Atoi(parts[3])
	if strings.HasPrefix(parts[3], "0") {
		s.kind = bySaveTime
	}
	return s
}

func saveStamp(now time.Time, versions []Version) stamp {
	s := parseStamp(now.UTC().Format(stampLayout))
	s.kind, s.number = bySaveTime, 1
	if len(versions) == 0 {
		return s
	}
	if newest := parseStamp(versions[0].Stamp); newest.compare(s) >= 0 {
		newest.number++
		return newest
	}
	return s
}

func (s stamp) String() string {
	return fmt.Sprintf("%08d-%06d-0%d", s.date, s.clock, s.number)
}

func (s stamp) compare(other stamp) int {
	return cmp.Or(
		cmp.Compare(s.kind, other.kind),
		cmp.Compare(s.date, other.date),
		cmp.Compare(s.clock, other.clock),
		cmp.Compare(s.number, other.number),
	)
}

func (s stamp) cutOff(written time.Time) bool {
	if s.kind == bySaveTime {
		return false
	}
	s.number = 0
	return parseStamp(written.UTC().Format(stampLayout)).compare(s) > 0
}
