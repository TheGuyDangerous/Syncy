package daemon

import (
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestTwoSourcesAtTheSameMomentGiveOneCopyEach(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	c := newFolderDevice(t, ctx)
	a.trust(t, c, true)
	c.trust(t, a, true)
	b.share(t, core.SendOnly, false)
	c.share(t, core.SendOnly, false)
	want := map[string]string{"doc.txt": strings.Repeat("a", 100_000)}
	for d, letter := range map[*folderDevice]string{a: "a", b: "b", c: "c"} {
		d.write(t, "doc.txt", strings.Repeat(letter, 100_000))
	}

	var both sync.WaitGroup
	for _, source := range []*folderDevice{b, c} {
		both.Go(func() { a.syncWithAddr(ctx, source.DeviceID(), source.addr) })
	}
	both.Wait()

	files := a.files(t)
	if files["doc.txt"] != want["doc.txt"] {
		t.Error("doc.txt changed, want the file made on this device")
	}
	var letters []string
	for content := range maps.Values(files) {
		letters = append(letters, content[:1])
	}
	slices.Sort(letters)
	if got := strings.Join(letters, " "); got != "a b c" {
		t.Errorf("contents of %q, want a b c", got)
	}
}
