package syncengine

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAJunctionIsCalledALink(t *testing.T) {
	root := t.TempDir()
	docs, junction := filepath.Join(root, "docs"), filepath.Join(root, "junction")
	makeFolders(t, docs)
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", junction, docs).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v %s", err, out)
	}
	expectRefused(t, newEngine(t), junction, "this path is a link, choose the folder that it leads to")
}
