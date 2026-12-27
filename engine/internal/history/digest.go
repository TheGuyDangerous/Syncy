package history

import (
	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
)

type pair struct {
	folder string
	device core.DeviceID
}

type digest struct {
	store  *metadata.Store
	files  map[pair]int
	failed map[pair]string
	online map[core.DeviceID]bool
}

func newDigest(store *metadata.Store) digest {
	return digest{store, make(map[pair]int), make(map[pair]string), make(map[core.DeviceID]bool)}
}

func (d *digest) entries(events []activity.Event) []metadata.HistoryEntry {
	var entries []metadata.HistoryEntry
	for _, ev := range events {
		e := metadata.HistoryEntry{
			Time: ev.Time, FolderID: ev.FolderID, DeviceID: ev.DeviceID, Path: ev.Path, Error: ev.Error,
		}
		d.sort(ev, &e)
		if e.Kind == "" {
			continue
		}
		e.Folder, e.Device = d.names(ev)
		last := len(entries) - 1
		if e.Kind == metadata.HistoryConflict && last >= 0 && entries[last].Path == e.Path {
			entries = entries[:last]
		}
		entries = append(entries, e)
		logEntry(e)
	}
	return entries
}

func (d *digest) sort(ev activity.Event, e *metadata.HistoryEntry) {
	at := pair{ev.FolderID, ev.DeviceID}
	switch ev.Type {
	case activity.FileReceived:
		d.files[at]++
		e.Kind = metadata.HistoryReceived
	case activity.Conflict:
		e.Kind = metadata.HistoryConflict
	case activity.FileRestored:
		e.Kind = metadata.HistoryRestored
	case activity.Error:
		if ev.DeviceID == "" || d.failed[at] != ev.Error {
			e.Kind = metadata.HistoryError
		}
		d.failed[at] = ev.Error
	case activity.SyncFinished:
		e.Files = d.files[at]
		delete(d.files, at)
		if s := ev.Sync.State; s != activity.UpToDate && s != activity.Waiting {
			return
		}
		folder := pair{ev.FolderID, ""}
		if e.Files > 0 || d.failed[at] != "" || d.failed[folder] != "" {
			e.Kind = metadata.HistorySync
		}
		delete(d.failed, at)
		delete(d.failed, folder)
	case activity.DeviceSeen, activity.DeviceLost:
		if seen := ev.Type == activity.DeviceSeen; !seen || !d.online[ev.DeviceID] {
			d.online[ev.DeviceID] = seen
			_, name := d.names(ev)
			logDevice(name, ev)
		}
	}
}

func (d *digest) names(ev activity.Event) (folder, device string) {
	folder, device = ev.FolderID, string(ev.DeviceID)
	if f, err := d.store.GetFolder(ev.FolderID); err == nil && f.Label != "" {
		folder = f.Label
	}
	if dev, err := d.store.GetDevice(ev.DeviceID); err == nil && dev.Name != "" {
		device = dev.Name
	}
	return folder, device
}
