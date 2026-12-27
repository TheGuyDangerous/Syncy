package session

import (
	"fmt"
	"maps"
	"slices"
)

func (s Stats) LeftOut() error {
	if len(s.Failed) == 0 {
		return nil
	}
	first := slices.Min(slices.Collect(maps.Keys(s.Failed)))
	return fmt.Errorf("files left out: %d, such as %s: %s", len(s.Failed), first, s.Failed[first])
}
