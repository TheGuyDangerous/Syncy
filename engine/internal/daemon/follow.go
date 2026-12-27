package daemon

import (
	"context"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func (d *Daemon) follow(ctx context.Context, conn *transport.Conn, recalled <-chan struct{}) {
	reading, stop := context.WithCancel(ctx)
	defer stop()
	news := readNews(reading, conn, d.takes)
	arrived := news.arrived
	var pause <-chan time.Time
	for {
		select {
		case <-recalled:
			return
		case <-news.ended:
			return
		case <-pause:
			arrived, pause = news.arrived, nil
		case <-arrived:
			for folderID, now := range news.take() {
				pull := d.engine.PullBetweenRounds
				if now {
					pull = d.engine.PullFolder
				}
				d.pull(ctx, conn, folderID, pull)
			}
			arrived, pause = nil, time.After(newsPause)
		}
	}
}
