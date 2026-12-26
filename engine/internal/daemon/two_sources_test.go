package daemon

import (
	"maps"
	"slices"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestTwoDifferentSourcesGiveOneCopyEach(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	c := newFolderDevice(t, ctx)
	a.trust(t, c, true)
	c.trust(t, a, true)
	b.share(t, core.SendOnly, false)
	c.share(t, core.SendOnly, false)
	a.write(t, "doc.txt", "of a")
	b.write(t, "doc.txt", "of b")
	c.write(t, "doc.txt", "of c")

	for range 4 {
		a.syncFrom(t, ctx, b)
		a.syncFrom(t, ctx, c)
	}
	files := a.files(t)
	if files["doc.txt"] != "of a" {
		t.Errorf("doc.txt = %q, want the file made on this device", files["doc.txt"])
	}
	contents := slices.Sorted(maps.Values(files))
	if want := []string{"of a", "of b", "of c"}; !slices.Equal(contents, want) {
		t.Errorf("contents = %q, want %q", contents, want)
	}
}
