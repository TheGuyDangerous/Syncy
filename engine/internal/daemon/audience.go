package daemon

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

const tellTimeout = 10 * time.Second

type audience struct {
	mu    sync.Mutex
	conns []*transport.Conn
}

func (a *audience) join(conn *transport.Conn) (leave func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.conns = append(a.conns, conn)
	return func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.conns = slices.DeleteFunc(a.conns, func(c *transport.Conn) bool { return c == conn })
	}
}

func (d *Daemon) readers(folderID string) []*transport.Conn {
	d.audience.mu.Lock()
	conns := slices.Clone(d.audience.conns)
	d.audience.mu.Unlock()
	return slices.DeleteFunc(conns, func(c *transport.Conn) bool { return !d.mayRead(c.Peer(), folderID) })
}

func (d *Daemon) tell(ctx context.Context, folderID string) {
	for _, conn := range d.readers(folderID) {
		go func() {
			ctx, cancel := context.WithTimeout(ctx, tellTimeout)
			defer cancel()
			s, err := conn.OpenStream(ctx)
			if err != nil {
				return
			}
			defer s.Close()
			_ = s.SetWriteDeadline(time.Now().Add(tellTimeout))
			_ = protocol.WriteMessage(s, protocol.TypeFolderChanged, protocol.FolderChanged{FolderID: folderID})
		}()
	}
}
