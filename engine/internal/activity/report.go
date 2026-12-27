package activity

import (
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func (t *Tracker) SyncPort(addr string, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.port = Port{Open: err == nil, Address: addr, Error: text(err)}
	if err != nil {
		t.emit(Event{Type: Error, Error: err.Error()})
	}
}

func (t *Tracker) FolderRead(folder string, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err == nil {
		delete(t.faults, folder)
		return
	}
	if t.faults[folder] != err.Error() {
		t.faults[folder] = err.Error()
		t.emit(Event{Type: Error, FolderID: folder, Error: err.Error()})
	}
}

func (t *Tracker) ForgetFolder(folder string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.faults, folder)
	for key := range t.syncs {
		if key.folder == folder {
			delete(t.syncs, key)
		}
	}
}

func (t *Tracker) DeviceSeen(device core.DeviceID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.peers[device] = Peer{DeviceID: device, LastSeen: time.Now().UTC()}
	t.emit(Event{Type: DeviceSeen, DeviceID: device})
}

func (t *Tracker) DeviceFailed(device core.DeviceID, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	peer := t.peers[device]
	if peer.LastError == "" {
		t.emit(Event{Type: DeviceLost, DeviceID: device, Error: err.Error()})
	}
	peer.LastError = err.Error()
	t.peers[device] = peer
}

func (t *Tracker) FileRestored(folder, path string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.emit(Event{Type: FileRestored, FolderID: folder, Path: path})
}
