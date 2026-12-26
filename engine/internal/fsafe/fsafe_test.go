package fsafe

import "testing"

func TestLocal(t *testing.T) {
	safe := []string{"a.txt", "sub/dir/file.bin", "docs/report.txt", "a.b/c"}
	unsafe := []string{"../evil", "a/../../b", "/etc/passwd", "sub/../../out", ".."}

	for _, p := range safe {
		if !Local(p) {
			t.Errorf("Local(%q) = false, want true", p)
		}
	}
	for _, p := range unsafe {
		if Local(p) {
			t.Errorf("Local(%q) = true, want false", p)
		}
	}
}

func TestSyncable(t *testing.T) {
	for _, p := range []string{"a.txt", "sub/.syncy-versions/a", ".syncy-versions-notes.txt", "a/..b"} {
		if !Syncable(p) {
			t.Errorf("Syncable(%q) = false, want true", p)
		}
	}
	for _, p := range []string{
		"", ".", "../a", "/a", "a//b", "./a", "a/../.syncy-versions/x",
		".syncy-versions", ".syncy-versions/a", ".SYNCY-Versions/a", ".syncy-versions./a",
		"doc.txt.syncy-tmp", "sub/.syncy-1.Syncy-Tmp", "x.syncy-tmp/a",
	} {
		if Syncable(p) {
			t.Errorf("Syncable(%q) = true, want false", p)
		}
	}
}
