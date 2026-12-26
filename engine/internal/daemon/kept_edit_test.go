package daemon

import (
	"slices"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestBothVersionsStayWhenOneSideOnlyReceives(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	a.share(t, core.ReceiveOnly, false)
	b.write(t, "doc.txt", "original")
	rounds(t, ctx, 1, a, b)

	a.write(t, "doc.txt", "my own edit")
	b.write(t, "doc.txt", "edit of the friend")
	rounds(t, ctx, 3, a, b)

	files := a.files(t)
	var contents []string
	for _, content := range files {
		contents = append(contents, content)
	}
	slices.Sort(contents)
	if want := []string{"edit of the friend", "my own edit"}; !slices.Equal(contents, want) {
		t.Errorf("contents = %q, want %q", contents, want)
	}
	if files["doc.txt"] != "my own edit" {
		t.Errorf("doc.txt = %q, want the edit made on this device", files["doc.txt"])
	}
	b.expect(t, map[string]string{"doc.txt": "edit of the friend"})
}
