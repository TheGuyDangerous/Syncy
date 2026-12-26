package scanner

import (
	"io/fs"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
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
	ready, open := w.look("f", seen{size: size, mod: w.start.Add(mod)}, now)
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

func TestFileThatKeepsChangingIsHeldUntilItRests(t *testing.T) {
	w := watchOne(t)
	w.want("watched", 0, 5, 0)
	w.want("held", 2*time.Second, 6, 2*time.Second)
	w.want("held", 32*time.Second, 7, 29*time.Second)
	w.want("watched", 62*time.Second, 8, 40*time.Second)
	w.want("ready", 64*time.Second, 8, 40*time.Second)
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

func TestFileThatNeverRestsIsOpenFromTimeToTime(t *testing.T) {
	w := watchOne(t)
	opened := 0
	for at := time.Duration(0); at < time.Hour; at += 30 * time.Second {
		now := w.start.Add(at)
		if _, open := w.look("f", seen{size: int64(at.Seconds()) * 100, mod: now}, now); open {
			opened++
		}
	}
	if opened < 6 || opened > 12 {
		t.Errorf("open in %d of 120 rounds, want two rounds every eleven minutes", opened)
	}
}

func TestLargeFileIsHeldAsLongAsItGrowsFast(t *testing.T) {
	w := watchOne(t)
	for at := time.Duration(0); at < 5*time.Hour; at += 30 * time.Second {
		now := w.start.Add(at)
		if _, open := w.look("f", seen{size: int64(at.Seconds()) * 100_000, mod: now}, now); open {
			t.Fatalf("a growing recording was open after %s", at)
		}
	}
}

func TestReceivedFileIsReadyAtOnce(t *testing.T) {
	w := watchOne(t)
	w.want("watched", 0, 5, 0)
	w.placed("f", seen{size: 9, mod: w.start.Add(time.Second)})
	w.want("ready", time.Second, 9, time.Second)
}

func TestOnlyHandedOutStatesOfTheLastTimeAreKnown(t *testing.T) {
	w := watchOne(t)
	first, second := hashing.OfString("1"), hashing.OfString("2")
	w.want("watched", 0, 1, 0)
	w.want("open", 11*time.Minute, 2, 11*time.Minute)
	w.give("f", first)
	w.want("open", 23*time.Minute, 3, 23*time.Minute)
	w.give("f", second)
	if w.gave("f", first) || !w.gave("f", second) {
		t.Error("want only the second state")
	}
}
