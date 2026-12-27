package fswatch

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFilesBesideALinkToNowhereAreNoticed(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "a link")
	if err := os.Symlink(filepath.Join(dir, "nowhere"), link); err != nil {
		t.Skipf("no links here: %v", err)
	}
	w := watch(t, dir)
	for _, text := range []string{"new", "edited"} {
		write(t, filepath.Join(dir, "new.txt"), text)
		w.expect(t, "a file beside the link")
	}
	if err := os.Rename(filepath.Join(dir, "new.txt"), link); err != nil {
		t.Fatal(err)
	}
	w.expect(t, "a file in the place of the link")
	write(t, link, "edited there")
	w.expect(t, "an edit of that file")
}
