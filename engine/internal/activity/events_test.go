package activity

import (
	"errors"
	"slices"
	"testing"
)

func types(events <-chan Event) []EventType {
	var out []EventType
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return out
			}
			out = append(out, ev.Type)
		default:
			return out
		}
	}
}

func TestEventsOfOneRound(t *testing.T) {
	tr := New()
	events, cancel := tr.Subscribe()
	defer cancel()

	run := tr.Start("docs", "laptop")
	run.Planned(1, 10)
	run.Received(5)
	run.Received(5)
	run.FileReceived("a.txt")
	run.Conflict("a.txt")
	run.Finish(errors.New("disk full"))

	want := []EventType{SyncStarted, Progress, FileReceived, Conflict, Error, SyncFinished}
	if got := types(events); !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestUnreadableFolderIsReportedOnce(t *testing.T) {
	tr := New()
	events, cancel := tr.Subscribe()
	defer cancel()
	err := errors.New("cannot read")
	for range 2 {
		run := tr.Start("docs", "laptop")
		tr.FolderRead("docs", err)
		run.Finish(err)
	}
	want := []EventType{SyncStarted, Error, SyncFinished, SyncStarted, SyncFinished}
	if got := types(events); !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestSlowSubscriberIsClosed(t *testing.T) {
	tr := New()
	events, cancel := tr.Subscribe()
	defer cancel()
	for range eventBuffer + 1 {
		tr.DeviceSeen("laptop")
	}
	count := 0
	for range events {
		count++
	}
	if count != eventBuffer {
		t.Fatalf("got %d events before the close, want %d", count, eventBuffer)
	}
}
