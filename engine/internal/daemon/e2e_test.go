package daemon

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestTwoDevicesExchangeFilesAndEdits(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	long := longText(40_000)

	a.write(t, "from a.txt", "first text of a")
	a.write(t, "deep/er/long.txt", long)
	a.write(t, "empty.txt", "")
	b.write(t, "from b.txt", "first text of b")
	b.write(t, "deep/größe.txt", "a name with other letters")
	exchange(t, a, b)
	exchange(t, a, b)
	want := files{
		"from a.txt":       "first text of a",
		"deep/er/long.txt": long,
		"empty.txt":        "",
		"from b.txt":       "first text of b",
		"deep/größe.txt":   "a name with other letters",
	}
	wantEverywhere(t, devices, want)

	want["from b.txt"] = "a changed the text of b"
	want["deep/er/long.txt"] = strings.Replace(long, "line 20000 ", "changed line ", 1)
	a.write(t, "from b.txt", want["from b.txt"])
	b.write(t, "deep/er/long.txt", want["deep/er/long.txt"])
	exchange(t, a, b)
	wantEverywhere(t, devices, want)

	want["from b.txt"] = "and b changed it once more"
	b.write(t, "from b.txt", want["from b.txt"])
	exchange(t, b, a)
	wantEverywhere(t, devices, want)
}

func TestThreeDevicesPassChangesOn(t *testing.T) {
	devices := startDevices(t, 3)
	a, b, c := devices[0], devices[1], devices[2]

	a.write(t, "notes.txt", "written on a")
	exchange(t, a, b)
	exchange(t, b, c)
	wantEverywhere(t, devices, files{"notes.txt": "written on a"})

	c.write(t, "notes.txt", "written on a, changed on c")
	c.write(t, "new.txt", "from c")
	exchange(t, c, b)
	exchange(t, b, a)
	wantEverywhere(t, devices, files{
		"notes.txt": "written on a, changed on c",
		"new.txt":   "from c",
	})
}

func TestEditsOnBothDevicesAreBothKept(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "plan.txt", "plan")
	exchange(t, a, b)

	a.write(t, "plan.txt", "plan with an idea of a")
	b.write(t, "plan.txt", "plan with another idea of b")
	for range 3 {
		exchange(t, a, b)
	}

	for _, d := range devices {
		var contents []string
		for _, content := range d.read(t) {
			contents = append(contents, content)
		}
		for _, edit := range []string{"plan with an idea of a", "plan with another idea of b"} {
			if !slices.Contains(contents, edit) {
				t.Errorf("device %s: %q is lost, the folder has %q", d.name, edit, contents)
			}
		}
	}
}

func TestReplacedFileLeavesItsEarlierVersion(t *testing.T) {
	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "letter.txt", "draft")
	exchange(t, a, b)
	a.write(t, "letter.txt", "final letter")
	exchange(t, a, b)

	versions, err := b.engine.FolderVersions(sharedFolder, "letter.txt")
	if err != nil {
		t.Fatalf("FolderVersions: %v", err)
	}
	if len(versions) != 1 {
		t.Fatalf("got %d earlier versions, want 1", len(versions))
	}
	content, err := os.ReadFile(versions[0].Path)
	if err != nil || string(content) != "draft" {
		t.Errorf("earlier version = %q, %v, want the draft", content, err)
	}
}
