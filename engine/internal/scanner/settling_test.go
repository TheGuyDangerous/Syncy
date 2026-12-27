package scanner

import (
	"io/fs"
	"testing"
	"time"
)

type seen struct {
	fs.FileInfo
	size int64
	mod  time.Time
}

func (s seen) Size() int64        { return s.size }
func (s seen) ModTime() time.Time { return s.mod }

type watched struct {
	t *testing.T
	*Settling
	start time.Time
}

func watchOne(t *testing.T) watched {
	return watched{t, NewSettling(DefaultPatience()), time.Now()}
}

func (w watched) want(verdict string, after time.Duration, size int64, mod time.Duration) {
	w.t.Helper()
	now := w.start.Add(after)
	ready, open := w.look("f", seen{size: size, mod: w.start.Add(mod)}, now, HoldNothing)
	got := "held"
	switch {
	case open:
		got = "open"
	case !ready.After(now):
		got = "ready"
	case !ready.After(now.Add(w.patience.Quiet)):
		got = "watched"
	}
	if got != verdict {
		w.t.Errorf("after %s: %s, want %s", after, got, verdict)
	}
}

func TestFileThatRestsIsReadyAtOnce(t *testing.T) {
	watchOne(t).want("ready", 0, 5, -3*time.Second)
}

func TestSavedFileIsReadyAfterAShortWatch(t *testing.T) {
	w := watchOne(t)
	w.want("watched", 0, 5, -time.Second)
	w.want("ready", time.Second, 5, -time.Second)
	w.want("watched", 5*time.Minute, 9, 5*time.Minute-10*time.Second)
	w.want("ready", 5*time.Minute+2*time.Second, 9, 5*time.Minute-10*time.Second)
}

func TestDateInTheFutureDoesNotHoldAFileForEver(t *testing.T) {
	w := watchOne(t)
	w.want("watched", 0, 5, 8000*time.Hour)
	w.want("ready", 2*time.Second, 5, 8000*time.Hour)
}

func TestCompleteFileStaysReadyWhenTheClockIsSetBack(t *testing.T) {
	w := watchOne(t)
	w.want("ready", 0, 5, -3*time.Second)
	w.want("ready", -time.Hour, 5, -3*time.Second)
	w.want("ready", -time.Hour+30*time.Second, 5, -3*time.Second)
}

func TestFileThatKeepsChangingIsHeldUntilItRests(t *testing.T) {
	w := watchOne(t)
	w.want("watched", 0, 5, 0)
	w.want("held", 2*time.Second, 6, 2*time.Second)
	w.want("held", 32*time.Second, 7, 29*time.Second)
	w.want("watched", 62*time.Second, 8, 40*time.Second)
	w.want("ready", 64*time.Second, 8, 40*time.Second)
}

func TestFileSavedAFewTimesInAMinuteIsNotHeld(t *testing.T) {
	w := watchOne(t)
	w.want("ready", 0, 5, -time.Hour)
	for i, verdict := range []string{"watched", "watched", "watched", "held"} {
		saved := time.Duration(i+1) * 15 * time.Second
		w.want(verdict, saved, 6+int64(i), saved)
		w.want("ready", saved+11*time.Second, 6+int64(i), saved)
	}
	w.want("watched", 5*time.Minute, 20, 5*time.Minute)
	w.want("ready", 5*time.Minute+3*time.Second, 20, 5*time.Minute)
	w.want("held", 5*time.Minute+6*time.Second, 21, 5*time.Minute+6*time.Second)
}

func TestSlowWriterWithAnOldDateIsHeld(t *testing.T) {
	w := watchOne(t)
	w.want("ready", 0, 5, -time.Hour)
	w.want("watched", 30*time.Second, 6, -time.Hour)
	for i := range int64(5) {
		w.want("held", time.Duration(i+2)*30*time.Second, 7+i, -time.Hour)
	}
	w.want("ready", 4*time.Minute, 11, -time.Hour)
}
