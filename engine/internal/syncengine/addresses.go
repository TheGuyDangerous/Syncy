package syncengine

import (
	"context"
	"slices"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

func (e *Engine) MarkSeen(id core.DeviceID) {
	_ = e.store.MarkFriendSeen(id, time.Now())
	e.activity.DeviceSeen(id)
}

func (e *Engine) RefreshFriend(from core.DeviceID, name string, endpoints []string) {
	dev, err := e.store.GetDevice(from)
	if err != nil || !dev.Trusted {
		return
	}
	if name != "" {
		dev.Name = clampName(name)
	}
	dev.Endpoints = clampEndpoints(slices.Concat(endpoints, dev.Endpoints))
	dev.LastSeen = time.Now()
	_ = e.store.UpdateFriend(dev)
}

func (e *Engine) ExchangeAddresses(ctx context.Context, conn *transport.Conn, dialed string) {
	ctx, cancel := context.WithTimeout(ctx, friendDialTimeout)
	defer cancel()
	addrs := []string{dialed}
	frame := askFriend(ctx, conn, protocol.TypeFriendResponse, e.Greeting())
	var resp protocol.FriendResponse
	if frame != nil && frame.Type == protocol.TypeFriendResponse && protocol.Decode(*frame, &resp) == nil {
		addrs = append(addrs, resp.Endpoints...)
	}
	e.RefreshFriend(conn.Peer(), "", addrs)
}

func (e *Engine) Greeting() protocol.FriendResponse {
	return protocol.FriendResponse{
		Accepted:  true,
		Name:      e.DeviceName(),
		Endpoints: e.LocalEndpoints(),
	}
}
