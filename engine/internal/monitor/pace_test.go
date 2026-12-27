package monitor

import (
	"slices"
	"testing"
	"time"
)

func TestFileThatChangesAgainAndAgainIsToldAtTheOldPace(t *testing.T) {
	p, start := pace{}, time.Now()
	var told []int
	for second := 0; second < 90; second += 10 {
		if p.allows("export.mov", start.Add(time.Duration(second)*time.Second)) {
			told = append(told, second)
		}
	}
	if want := []int{0, 10, 20, 50, 80}; !slices.Equal(told, want) {
		t.Errorf("told after %v seconds, want %v", told, want)
	}
	now := start.Add(81 * time.Second)
	if !p.allows("notes.txt", now) {
		t.Error("another file should not have to wait")
	}
	p.forgetCalm(now.Add(2 * calmTime))
	if len(p) != 0 {
		t.Errorf("still remembers %v", p)
	}
}

func TestALargeFolderIsNotReadAllTheTime(t *testing.T) {
	for took, want := range map[time.Duration]time.Duration{
		10 * time.Millisecond:   shortestPause,
		2500 * time.Millisecond: 4500 * time.Millisecond,
		time.Hour:               longestPause,
	} {
		if got := pauseAfter(took); got != want {
			t.Errorf("after a look of %s it rests for %s, want %s", took, got, want)
		}
	}
}
