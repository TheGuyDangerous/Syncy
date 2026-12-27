package daemon

import (
	"context"
	"maps"
	"sync"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

const (
	newsReadTimeout = 10 * time.Second
	newsPause       = time.Second
)

type news struct {
	wanted  func(folderID string) bool
	mu      sync.Mutex
	folders map[string]bool
	arrived chan struct{}
	ended   chan struct{}
}

func readNews(ctx context.Context, conn *transport.Conn, wanted func(folderID string) bool) *news {
	n := &news{wanted: wanted, folders: map[string]bool{}, arrived: make(chan struct{}, 1), ended: make(chan struct{})}
	go func() {
		defer close(n.ended)
		for {
			s, err := conn.AcceptStream(ctx)
			if err != nil {
				return
			}
			setStreamDeadline(s, newsReadTimeout)
			n.read(s)
			_ = s.Close()
		}
	}()
	return n
}

func (n *news) read(s transport.Stream) {
	var msg protocol.FolderChanged
	frame, err := protocol.ReadFrame(s)
	if err != nil || frame.Type != protocol.TypeFolderChanged || protocol.Decode(frame, &msg) != nil || !n.wanted(msg.FolderID) {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.folders[msg.FolderID] = msg.Now || n.folders[msg.FolderID]
	select {
	case n.arrived <- struct{}{}:
	default:
	}
}

func (n *news) take() (now map[string]bool) {
	n.mu.Lock()
	defer n.mu.Unlock()
	now = maps.Clone(n.folders)
	clear(n.folders)
	return now
}
