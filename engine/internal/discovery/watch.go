package discovery

import (
	"context"
	"time"
)

func Watch(ctx context.Context, deviceID string, port int, every time.Duration) <-chan Peer {
	found := make(chan Peer)
	go func() {
		defer close(found)
		own := announcement{deviceID: deviceID, port: port}
		defer own.withdraw()
		for ctx.Err() == nil {
			own.renew()
			look(ctx, every, found)
		}
	}()
	return found
}

func look(ctx context.Context, period time.Duration, found chan<- Peer) {
	ctx, cancel := context.WithTimeout(ctx, period)
	defer cancel()
	if peers, err := Browse(ctx); err == nil {
		for peer := range peers {
			select {
			case found <- peer:
			case <-ctx.Done():
			}
		}
	}
	<-ctx.Done()
}
