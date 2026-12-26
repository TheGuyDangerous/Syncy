package activity

import "github.com/TheGuyDangerous/Syncy/engine/internal/core"

type Status struct {
	SyncPort Port   `json:"sync_port"`
	Syncs    []Sync `json:"syncs"`
	Peers    []Peer `json:"peers"`
}

func (t *Tracker) Status(folders []core.Folder, devices []core.Device) Status {
	t.mu.Lock()
	defer t.mu.Unlock()
	status := Status{SyncPort: t.port, Syncs: []Sync{}, Peers: []Peer{}}
	for _, d := range devices {
		if d.Trusted {
			peer := t.peers[d.ID]
			peer.DeviceID = d.ID
			status.Peers = append(status.Peers, peer)
		}
	}
	for _, f := range folders {
		if len(status.Peers) == 0 {
			status.Syncs = append(status.Syncs, t.sync(f.ID, ""))
		}
		for _, p := range status.Peers {
			status.Syncs = append(status.Syncs, t.sync(f.ID, p.DeviceID))
		}
	}
	return status
}

func (t *Tracker) sync(folder string, device core.DeviceID) Sync {
	s := Sync{FolderID: folder, DeviceID: device, State: Idle}
	if known, ok := t.syncs[pair{folder, device}]; ok {
		s = *known
	}
	if fault := t.faults[folder]; fault != "" {
		s.State, s.LastError = Failed, fault
	}
	return s
}
