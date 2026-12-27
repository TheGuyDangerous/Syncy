package fsafe

import (
	"os"
	"testing"
)

func TestEmptyLooksPastTheFilesOfTheSystem(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	for _, step := range []struct {
		name string
		want bool
	}{{".DS_Store", true}, {"desktop.ini", true}, {VersionsDir, true}, {"photo.jpg", false}} {
		if err := root.WriteFile(step.name, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if got := Empty(root); got != step.want {
			t.Errorf("Empty with %s = %v, want %v", step.name, got, step.want)
		}
	}
}
