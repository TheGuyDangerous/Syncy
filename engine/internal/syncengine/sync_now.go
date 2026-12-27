package syncengine

import (
	"context"
	"errors"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

var (
	ErrPaused  = errors.New("this folder is paused")
	ErrStopped = errors.New("sync is stopped, because the sync port could not be opened")
)

type Syncer func(folderID string) (unreachable []core.DeviceID)

type SyncResult struct {
	Finished    bool            `json:"finished"`
	Unreachable []core.DeviceID `json:"unreachable"`
}

func (e *Engine) SetSyncer(sync Syncer) {
	e.epMu.Lock()
	defer e.epMu.Unlock()
	e.syncer = sync
}

func (e *Engine) SyncNow(ctx context.Context, folderID string, wait time.Duration) (SyncResult, error) {
	if folderID != "" {
		f, err := e.store.GetFolder(folderID)
		if err != nil {
			return SyncResult{}, err
		}
		if f.Paused {
			return SyncResult{}, ErrPaused
		}
	}
	e.epMu.RLock()
	sync := e.syncer
	e.epMu.RUnlock()
	if sync == nil {
		return SyncResult{}, ErrStopped
	}
	done := make(chan []core.DeviceID, 1)
	go func() { done <- sync(folderID) }()
	select {
	case unreachable := <-done:
		return SyncResult{Finished: true, Unreachable: unreachable}, nil
	case <-time.After(wait):
	case <-ctx.Done():
	}
	return SyncResult{Unreachable: []core.DeviceID{}}, nil
}
