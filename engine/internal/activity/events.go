package activity

import (
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

type EventType string

const (
	SyncStarted  EventType = "sync_started"
	Progress     EventType = "progress"
	FileReceived EventType = "file_received"
	Conflict     EventType = "conflict"
	Error        EventType = "error"
	SyncFinished EventType = "sync_finished"
	DeviceSeen   EventType = "device_seen"
	DeviceLost   EventType = "device_lost"
	FileRestored EventType = "file_restored"
)

const eventBuffer = 1024

type Event struct {
	Type     EventType     `json:"type"`
	Time     time.Time     `json:"time"`
	FolderID string        `json:"folder_id,omitempty"`
	DeviceID core.DeviceID `json:"device_id,omitempty"`
	Path     string        `json:"path,omitempty"`
	Error    string        `json:"error,omitempty"`
	Sync     *Sync         `json:"sync,omitempty"`
}

func (t *Tracker) SetRecorder(record func(Event)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.record = record
}

func (t *Tracker) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, eventBuffer)
	t.mu.Lock()
	defer t.mu.Unlock()
	t.subs[ch] = struct{}{}
	return ch, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		t.drop(ch)
	}
}

func (t *Tracker) emit(ev Event) {
	ev.Time = time.Now().UTC()
	t.record(ev)
	for ch := range t.subs {
		select {
		case ch <- ev:
		default:
			t.drop(ch)
		}
	}
}

func (t *Tracker) drop(ch chan Event) {
	if _, ok := t.subs[ch]; ok {
		delete(t.subs, ch)
		close(ch)
	}
}
