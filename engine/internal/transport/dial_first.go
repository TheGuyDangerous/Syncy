package transport

import (
	"context"
	"errors"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
)

const headStart = 250 * time.Millisecond

type attempt struct {
	conn *Conn
	addr string
	err  error
}

func DialFirst(ctx context.Context, id *identity.Identity, addrs []string, auth identity.PeerAuthenticator) (*Conn, string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	attempts := make(chan attempt)
	next := time.NewTimer(0)
	defer next.Stop()

	err := errors.New("transport: no address to dial")
	for started, ended := 0, 0; ended < len(addrs); {
		due := next.C
		if started == len(addrs) {
			due = nil
		}
		select {
		case <-due:
			go func(addr string) {
				conn, err := Dial(ctx, id, addr, auth)
				attempts <- attempt{conn, addr, err}
			}(addrs[started])
			started++
			next.Reset(headStart)
		case a := <-attempts:
			ended++
			if a.err == nil {
				go closeLate(attempts, started-ended)
				return a.conn, a.addr, nil
			}
			err = a.err
			next.Reset(0)
		}
	}
	return nil, "", err
}

func closeLate(attempts <-chan attempt, running int) {
	for range running {
		if a := <-attempts; a.conn != nil {
			_ = a.conn.Close()
		}
	}
}
