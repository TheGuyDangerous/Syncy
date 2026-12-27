package history

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
)

func TestEntriesAreKeptWhileTheDatabaseCannotBeWritten(t *testing.T) {
	path := filepath.Join(t.TempDir(), "syncy.db")
	store, err := metadata.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rename := func(from, to string) {
		t.Helper()
		if _, err := db.Exec("ALTER TABLE " + from + " RENAME TO " + to); err != nil {
			t.Fatal(err)
		}
	}
	r, tracker := New(store), activity.New()
	tracker.SetRecorder(r.Record)

	rename("history", "away")
	tracker.Start("docs", "L").Finish(errors.New("disk full"))
	r.Flush()
	rename("away", "history")
	tracker.DeviceSeen("L")
	r.Flush()
	r.Flush()

	entries, err := store.History("", 0, 10)
	if err != nil || len(entries) != 1 || entries[0].Error != "disk full" {
		t.Errorf("history = %+v, %v, want the error once", entries, err)
	}
}
