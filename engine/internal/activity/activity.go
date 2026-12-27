package activity

import (
	"sync"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

type State string

const (
	Idle     State = "idle"
	Syncing  State = "syncing"
	UpToDate State = "up_to_date"
	Waiting  State = "waiting"
	Failed   State = "failed"
)

type Sync struct {
	FolderID       string        `json:"folder_id"`
	DeviceID       core.DeviceID `json:"device_id,omitempty"`
	State          State         `json:"state"`
	LastSuccess    time.Time     `json:"last_success,omitzero"`
	FilesLeft      int           `json:"files_left"`
	BytesLeft      int64         `json:"bytes_left"`
	BytesPerSecond int64         `json:"bytes_per_second"`
	FilesWaiting   int           `json:"files_waiting,omitempty"`
	WaitingFor     string        `json:"waiting_for,omitempty"`
	LastError      string        `json:"last_error,omitempty"`
}

type Peer struct {
	DeviceID  core.DeviceID `json:"device_id"`
	LastSeen  time.Time     `json:"last_seen,omitzero"`
	LastError string        `json:"last_error,omitempty"`
}

type Port struct {
	Open    bool   `json:"open"`
	Address string `json:"address,omitempty"`
	Error   string `json:"error,omitempty"`
}

type pair struct {
	folder string
	device core.DeviceID
}

type Tracker struct {
	mu        sync.Mutex
	syncs     map[pair]*Sync
	faults    map[string]string
	unwatched map[string]string
	peers     map[core.DeviceID]Peer
	port      Port
	subs      map[chan Event]struct{}
	record    func(Event)
}

func New() *Tracker {
	return &Tracker{
		syncs:     make(map[pair]*Sync),
		faults:    make(map[string]string),
		unwatched: make(map[string]string),
		peers:     make(map[core.DeviceID]Peer),
		subs:      make(map[chan Event]struct{}),
		record:    func(Event) {},
	}
}

func text(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
