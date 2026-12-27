package daemon

import (
	"maps"
	"slices"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/syncengine"
)

func (d *folderDevice) turn(t *testing.T, direction core.SyncDirection) {
	t.Helper()
	if _, err := d.engine.EditFolder("f", syncengine.FolderEdit{Direction: &direction}); err != nil {
		t.Fatalf("EditFolder: %v", err)
	}
}

func (d *folderDevice) expectBoth(t *testing.T, name, own, theirs string) {
	t.Helper()
	files := d.files(t)
	contents := slices.Sorted(maps.Values(files))
	if files[name] != own || !slices.Equal(contents, slices.Sorted(slices.Values([]string{own, theirs}))) {
		t.Errorf("files = %v, want %s with %q and a copy with %q", files, name, own, theirs)
	}
}

func TestLeavingSendOnlyKeepsTheLatestOwnFile(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	a.write(t, "doc.txt", "one")
	rounds(t, ctx, 2, a, b)
	a.turn(t, core.SendOnly)
	a.write(t, "doc.txt", "two")
	rounds(t, ctx, 1, a, b)
	b.expect(t, map[string]string{"doc.txt": "two"})

	a.write(t, "doc.txt", "one")
	a.turn(t, core.SendReceive)
	a.syncWithAddr(ctx, b.DeviceID(), b.addr)
	a.expectBoth(t, "doc.txt", "one", "two")
}

func TestLeavingSendOnlyKeepsAnUnchangedOwnFile(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	a.write(t, "doc.txt", "one")
	rounds(t, ctx, 2, a, b)
	a.turn(t, core.SendOnly)
	b.write(t, "doc.txt", "two")
	rounds(t, ctx, 1, a, b)
	a.expect(t, map[string]string{"doc.txt": "one"})

	a.turn(t, core.SendReceive)
	a.syncWithAddr(ctx, b.DeviceID(), b.addr)
	a.expectBoth(t, "doc.txt", "one", "two")
}

func TestLeavingReceiveOnlyStillTakesPlainUpdates(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	a.turn(t, core.ReceiveOnly)
	b.write(t, "doc.txt", "one")
	rounds(t, ctx, 1, a, b)
	b.write(t, "doc.txt", "two")
	a.turn(t, core.SendReceive)
	rounds(t, ctx, 1, a, b)
	a.expect(t, map[string]string{"doc.txt": "two"})
}
