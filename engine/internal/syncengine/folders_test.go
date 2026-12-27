package syncengine

import (
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/identity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
)

func pointer[T any](v T) *T { return &v }

func TestEditedFolderStaysAfterARestart(t *testing.T) {
	id, err := identity.Generate()
	if err != nil {
		t.Fatalf("identity: %v", err)
	}
	database := filepath.Join(t.TempDir(), "syncy.db")
	folder := core.Folder{ID: "docs", Label: "Docs", Path: t.TempDir()}

	store, err := metadata.Open(database)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	e := New(id, store)
	if err := e.AddFolder(folder); err != nil {
		t.Fatalf("AddFolder: %v", err)
	}
	edit := FolderEdit{Label: pointer("Papers"), Direction: pointer(core.SendOnly), Paused: pointer(true)}
	if _, err := e.EditFolder("docs", edit); err != nil {
		t.Fatalf("EditFolder: %v", err)
	}
	_ = store.Close()

	store, err = metadata.Open(database)
	if err != nil {
		t.Fatalf("Open again: %v", err)
	}
	defer store.Close()
	folder.Label, folder.Direction, folder.Paused = "Papers", core.SendOnly, true
	if got, err := New(id, store).GetFolder("docs"); err != nil || got != folder {
		t.Errorf("GetFolder = %+v, %v, want %+v", got, err, folder)
	}
}

func TestEditsAtTheSameTimeAllCount(t *testing.T) {
	e := newEngine(t)
	if err := e.AddFolder(core.Folder{ID: "docs", Path: t.TempDir()}); err != nil {
		t.Fatalf("AddFolder: %v", err)
	}
	for range 50 {
		if _, err := e.EditFolder("docs", FolderEdit{Label: pointer(""), Paused: pointer(false)}); err != nil {
			t.Fatalf("EditFolder: %v", err)
		}
		var wg sync.WaitGroup
		wg.Go(func() { _, _ = e.EditFolder("docs", FolderEdit{Label: pointer("Papers")}) })
		wg.Go(func() { _, _ = e.EditFolder("docs", FolderEdit{Paused: pointer(true)}) })
		wg.Wait()
		if f, _ := e.GetFolder("docs"); f.Label != "Papers" || !f.Paused {
			t.Fatalf("folder = %+v, want the new name and paused", f)
		}
	}
}

func TestOnlyAChangeOfSyncingForgetsTheState(t *testing.T) {
	e := newEngine(t)
	if err := e.AddFolder(core.Folder{ID: "docs", Path: t.TempDir()}); err != nil {
		t.Fatalf("AddFolder: %v", err)
	}
	for _, tc := range []struct {
		edit FolderEdit
		want activity.State
	}{
		{FolderEdit{Label: pointer("Papers")}, activity.Failed},
		{FolderEdit{Paused: pointer(false)}, activity.Failed},
		{FolderEdit{Paused: pointer(true)}, activity.Idle},
		{FolderEdit{Direction: pointer(core.ReceiveOnly)}, activity.Idle},
	} {
		e.Activity().Start("docs", "laptop").Finish(errors.New("disk full"))
		if _, err := e.EditFolder("docs", tc.edit); err != nil {
			t.Fatalf("EditFolder: %v", err)
		}
		folders, _ := e.Folders()
		status := e.Activity().Status(folders, []core.Device{{ID: "laptop", Trusted: true}})
		if got := status.Syncs[0].State; got != tc.want {
			t.Errorf("state after %+v = %s, want %s", tc.edit, got, tc.want)
		}
	}
}
