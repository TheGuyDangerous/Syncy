package syncengine

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
	"github.com/TheGuyDangerous/Syncy/engine/internal/transport"
)

type Engine struct {
	id       *identity.Identity
	store    *metadata.Store
	activity *activity.Tracker
	name     string

	epMu sync.RWMutex
	eps  func() []string

	syncer Syncer

	discoveryChanged chan struct{}

	patience    scanner.Patience
	directories sync.Map

	markMu sync.Mutex
}

func New(id *identity.Identity, store *metadata.Store) *Engine {
	return &Engine{
		id:               id,
		store:            store,
		activity:         activity.New(),
		discoveryChanged: make(chan struct{}, 1),
		patience:         scanner.DefaultPatience(),
	}
}

func (e *Engine) ID() core.DeviceID { return e.id.ID() }

func (e *Engine) AddFolder(f core.Folder) error {
	defer e.activity.ForgetFolder(f.ID)
	known, err := e.store.GetFolder(f.ID)
	if err := e.store.PutFolder(f); err != nil {
		return err
	}
	if err != nil || known.Path != f.Path {
		_ = e.ConfirmFolder(f.ID)
	}
	return nil
}

func (e *Engine) RemoveFolder(id string) error {
	defer e.activity.ForgetFolder(id)
	return e.store.RemoveFolder(id)
}

func (e *Engine) Folders() ([]core.Folder, error) { return e.store.ListFolders() }

func (e *Engine) GetFolder(id string) (core.Folder, error) { return e.store.GetFolder(id) }

func (e *Engine) AddDevice(d core.Device) error { return e.store.PutDevice(d) }

func (e *Engine) RemoveDevice(id core.DeviceID) error { return e.store.RemoveDevice(id) }

func (e *Engine) Devices() ([]core.Device, error) { return e.store.ListDevices() }

func Converge(ctx context.Context, conn *transport.Conn, folder session.Folder, opts ...session.Option) (session.Stats, error) {
	go func() { _ = session.Serve(ctx, conn, session.SingleFolder(folder)) }()
	return session.Pull(ctx, conn, folder.ID, folder.Dir, folder.Index, opts...)
}

func (e *Engine) Sync(ctx context.Context, conn *transport.Conn, folderID string) (session.Stats, error) {
	snapshot, err := e.FolderSnapshot()
	if err != nil {
		return session.Stats{}, err
	}
	go func() { _ = session.Serve(ctx, conn, session.Folders(snapshot)) }()
	return e.PullFolder(ctx, conn, folderID)
}

func (e *Engine) FolderSnapshot() (map[string]session.Folder, error) {
	folders, err := e.store.ListFolders()
	if err != nil {
		return nil, err
	}
	out := make(map[string]session.Folder, len(folders))
	for _, f := range folders {
		if !f.Sends() {
			continue
		}
		if folder, err := e.ScanFolder(f); err == nil {
			out[f.ID] = folder
		}
	}
	return out, nil
}

func (e *Engine) Activity() *activity.Tracker { return e.activity }

func (e *Engine) PullFolder(ctx context.Context, conn *transport.Conn, folderID string) (session.Stats, error) {
	return e.pullFolder(ctx, conn, folderID, false)
}

func (e *Engine) PullBetweenRounds(ctx context.Context, conn *transport.Conn, folderID string) (session.Stats, error) {
	return e.pullFolder(ctx, conn, folderID, true)
}

func (e *Engine) pullFolder(ctx context.Context, conn *transport.Conn, folderID string, between bool) (session.Stats, error) {
	folder, err := e.store.GetFolder(folderID)
	if err != nil {
		if !errors.Is(err, metadata.ErrNotFound) {
			e.activity.FolderRead(folderID, err)
		}
		return session.Stats{}, err
	}
	if !folder.Receives() {
		return session.Stats{}, ErrNotReceiving
	}
	run := e.activity.Start(folderID, conn.Peer())
	stats, err := e.pull(ctx, conn, folder, run, between)
	if errors.Is(err, session.ErrNotOffered) || errors.Is(err, session.ErrNotPermitted) {
		run.Skip(err)
	} else if err != nil {
		run.Finish(err)
	} else {
		run.WaitsFor(slices.Sorted(maps.Keys(stats.Waiting)))
		run.Finish(stats.LeftOut())
	}
	return stats, err
}

func (e *Engine) pull(ctx context.Context, conn *transport.Conn, folder core.Folder, run *activity.Run, between bool) (session.Stats, error) {
	var look []scanner.Option
	opts := []session.Option{session.WithProgress(run)}
	if between {
		look = append(look, scanner.HoldUnfinished())
		opts = append(opts, session.BetweenRounds())
	}
	local, err := e.ScanFolder(folder, look...)
	if err != nil {
		return session.Stats{}, err
	}
	agreed, err := e.store.Agreed(folder.ID, conn.Peer())
	if err != nil {
		return session.Stats{}, err
	}
	versions := versionsOf(folder)
	stats, err := session.Pull(ctx, conn, folder.ID, folder.Path, local.Index, append(opts,
		session.WithAgreed(agreed),
		session.WithConflictNaming(e.ID()),
		session.WithVersioning(versions),
		session.WithPermission(func() bool { return e.receives(folder.ID) }),
	)...)
	if err != nil && conn.Lost() {
		err = fmt.Errorf("lost the connection to the device: %w", err)
	}
	maps.DeleteFunc(stats.Agreed, func(path string, now core.Agreed) bool { return agreed[path] == now })
	return stats, errors.Join(err, e.store.SaveAgreed(folder, conn.Peer(), stats.Agreed))
}

type Conflict struct {
	FolderID string `json:"folder_id"`
	Path     string `json:"path"`
}

func (e *Engine) Conflicts() ([]Conflict, error) {
	folders, err := e.store.ListFolders()
	if err != nil {
		return nil, err
	}
	var out []Conflict
	for _, f := range folders {
		err := filepath.WalkDir(f.Path, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if strings.Contains(d.Name(), ".sync-conflict-") {
				rel, err := filepath.Rel(f.Path, path)
				if err != nil {
					return err
				}
				out = append(out, Conflict{FolderID: f.ID, Path: filepath.ToSlash(rel)})
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
