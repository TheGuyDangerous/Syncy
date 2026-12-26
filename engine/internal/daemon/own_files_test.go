package daemon

import (
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestFriendsFileOfTheSameNameLeavesAReceiveOnlyFileInPlace(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	a.share(t, core.ReceiveOnly, false)
	a.write(t, "notes.txt", "only here")
	rounds(t, ctx, 2, a, b)

	b.write(t, "notes.txt", "of the friend")
	rounds(t, ctx, 3, a, b)
	files := a.files(t)
	if files["notes.txt"] != "only here" {
		t.Errorf("notes.txt = %q, want the file made on this device", files["notes.txt"])
	}
	if len(files) != 2 {
		t.Errorf("files = %q, want both contents once", files)
	}
	b.expect(t, map[string]string{"notes.txt": "of the friend"})
}
