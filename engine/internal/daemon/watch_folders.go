package daemon

import (
	"context"
	"errors"
	"io/fs"
	"runtime"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fswatch"
	"github.com/TheGuyDangerous/Syncy/engine/internal/monitor"
	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

const changeTime = 200 * time.Millisecond

func (d *Daemon) watchFolders(ctx context.Context) {
	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()
	running := map[string]*folderWatch{}
	for {
		d.updateWatches(ctx, running)
		select {
		case <-ctx.Done():
			for _, w := range running {
				<-w.ended
			}
			return
		case <-d.store.FoldersChanged():
			time.Sleep(changeTime)
			d.peers.recallAll()
			d.arriveAll(ctx)
		case <-ticker.C:
		}
	}
}

func (d *Daemon) updateWatches(ctx context.Context, running map[string]*folderWatch) {
	folders, err := d.store.ListFolders()
	if err != nil {
		return
	}
	wanted := map[string]core.Folder{}
	for _, f := range folders {
		if f.Sends() && runtime.GOOS != "android" {
			wanted[f.ID] = f
		}
	}
	for id, w := range running {
		if f, ok := wanted[id]; !ok || !w.stillGood(f) {
			w.stop()
			d.engine.Activity().Watching(id, nil)
			delete(running, id)
		}
	}
	for id, f := range wanted {
		if running[id] == nil {
			running[id] = d.watch(ctx, f)
		}
	}
}

func (d *Daemon) watch(ctx context.Context, f core.Folder) *folderWatch {
	ctx, stop := context.WithCancel(ctx)
	w := newFolderWatch(f, stop)
	m := &monitor.Monitor{
		Watch:    func() (*fswatch.Watcher, error) { return d.openWatch(f.Path) },
		Watching: func() { d.engine.Activity().Watching(f.ID, nil) },
		Wanted:   func() bool { return len(d.readers(f.ID)) > 0 },
		Tell:     func() { d.tell(ctx, protocol.FolderChanged{FolderID: f.ID}) },
		Scan: func() (*scanner.Index, error) {
			folder, err := d.engine.ScanFolder(f, scanner.WithHold(scanner.HoldRestless))
			return folder.Index, err
		},
	}
	go func() {
		defer close(w.ended)
		w.err = m.Run(ctx)
		if ctx.Err() == nil && w.err != nil && !errors.Is(w.err, fs.ErrNotExist) {
			d.engine.Activity().Watching(f.ID, w.err)
		}
	}()
	return w
}
