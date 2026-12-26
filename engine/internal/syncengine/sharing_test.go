package syncengine

import (
	"context"
	"errors"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestOnlyTheRightFoldersTakePart(t *testing.T) {
	e := newEngine(t)
	for _, f := range []core.Folder{
		{ID: "both"},
		{ID: "send", Direction: core.SendOnly},
		{ID: "receive", Direction: core.ReceiveOnly},
		{ID: "paused", Paused: true},
	} {
		f.Path = t.TempDir()
		if err := e.AddFolder(f); err != nil {
			t.Fatalf("AddFolder: %v", err)
		}
	}
	for _, id := range []string{"send", "paused"} {
		if _, err := e.PullFolder(context.Background(), nil, id); !errors.Is(err, ErrNotReceiving) {
			t.Errorf("PullFolder(%s) = %v, want ErrNotReceiving", id, err)
		}
	}
	snapshot, err := e.FolderSnapshot()
	if err != nil {
		t.Fatalf("FolderSnapshot: %v", err)
	}
	_, both := snapshot["both"]
	_, send := snapshot["send"]
	if len(snapshot) != 2 || !both || !send {
		t.Errorf("snapshot = %v, want both and send", snapshot)
	}
}
