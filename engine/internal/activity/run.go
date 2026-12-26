package activity

import (
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

const progressInterval = 500 * time.Millisecond

type Run struct {
	t        *Tracker
	sync     *Sync
	planned  time.Time
	reported time.Time
	received int64
}

func (t *Tracker) Start(folder string, device core.DeviceID) *Run {
	t.mu.Lock()
	defer t.mu.Unlock()
	key := pair{folder, device}
	s, ok := t.syncs[key]
	if !ok {
		s = &Sync{FolderID: folder, DeviceID: device}
		t.syncs[key] = s
	}
	s.State, s.FilesLeft, s.BytesLeft, s.BytesPerSecond = Syncing, 0, 0, 0
	r := &Run{t: t, sync: s}
	r.emit(Event{Type: SyncStarted})
	return r
}

func (r *Run) Planned(files int, bytes int64) {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	r.sync.FilesLeft, r.sync.BytesLeft = files, max(0, bytes)
	r.planned = time.Now()
}

func (r *Run) Received(bytes int) {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	r.received += int64(bytes)
	r.sync.BytesLeft = max(0, r.sync.BytesLeft-int64(bytes))
	elapsed := max(time.Since(r.planned), time.Millisecond)
	r.sync.BytesPerSecond = int64(float64(r.received) / elapsed.Seconds())
	if time.Since(r.reported) >= progressInterval {
		r.reported = time.Now()
		r.emit(Event{Type: Progress})
	}
}

func (r *Run) FileReceived(path string) {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	r.sync.FilesLeft = max(0, r.sync.FilesLeft-1)
	r.emit(Event{Type: FileReceived, Path: path})
}

func (r *Run) Conflict(path string) {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	r.emit(Event{Type: Conflict, Path: path})
}

func (r *Run) WaitsFor(paths []string) {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	r.sync.FilesWaiting, r.sync.WaitingFor = len(paths), ""
	if len(paths) > 0 {
		r.sync.WaitingFor = paths[0]
	}
}

func (r *Run) Finish(err error) {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	r.sync.BytesPerSecond, r.sync.LastError = 0, text(err)
	if err != nil {
		r.sync.State = Failed
		if r.t.faults[r.sync.FolderID] != err.Error() {
			r.emit(Event{Type: Error, Error: err.Error()})
		}
	} else {
		r.sync.State, r.sync.LastSuccess = UpToDate, time.Now().UTC()
		r.sync.FilesLeft, r.sync.BytesLeft = 0, 0
		if r.sync.FilesWaiting > 0 {
			r.sync.State = Waiting
		}
	}
	r.emit(Event{Type: SyncFinished})
}

func (r *Run) Skip(reason error) {
	r.t.mu.Lock()
	defer r.t.mu.Unlock()
	r.sync.State, r.sync.LastError = Idle, reason.Error()
	r.emit(Event{Type: SyncFinished})
}

func (r *Run) emit(ev Event) {
	s := *r.sync
	ev.FolderID, ev.DeviceID, ev.Sync = s.FolderID, s.DeviceID, &s
	r.t.emit(ev)
}
