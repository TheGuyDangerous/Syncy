package syncengine

import (
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

const friendRequestLifetime = 14 * 24 * time.Hour

func (e *Engine) FriendRequests() ([]core.FriendRequest, error) {
	if err := e.dropOldRequests(); err != nil {
		return nil, err
	}
	return e.store.ListFriendRequests()
}

func (e *Engine) waitingRequest(from core.DeviceID) (core.FriendRequest, error) {
	if err := e.dropOldRequests(); err != nil {
		return core.FriendRequest{}, err
	}
	return e.store.GetFriendRequest(from)
}

func (e *Engine) dropOldRequests() error {
	return e.store.RemoveFriendRequestsBefore(time.Now().Add(-friendRequestLifetime))
}
