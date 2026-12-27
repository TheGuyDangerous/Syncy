package versioning

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var (
	firstEdit = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	lastYear  = time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC)
)

func archiveEdits(t *testing.T, s *Store, root, rel string, count int) {
	t.Helper()
	for i := range count {
		writeAt(t, root, rel, fmt.Appendf(nil, "%s %d", rel, i), firstEdit.Add(time.Duration(i)*time.Minute))
		if err := s.Archive(root, rel); err != nil {
			t.Fatalf("Archive %s: %v", rel, err)
		}
	}
}

func wantOwnVersions(t *testing.T, s *Store, rel string, count int) {
	t.Helper()
	versions, err := s.Versions(rel)
	if err != nil {
		t.Fatalf("Versions %s: %v", rel, err)
	}
	if len(versions) != count {
		t.Errorf("%s has %d versions, want %d", rel, len(versions), count)
	}
	for _, v := range versions {
		if got := string(readFile(t, v.Path)); !strings.HasPrefix(got, rel+" ") {
			t.Errorf("versions of %s list a copy of %s", rel, got)
		}
	}
}

func TestManyEditsKeepVersionsOfSimilarNames(t *testing.T) {
	names := []string{
		"notes", "notes.txt", "notes.tar.gz",
		"notes~", "notes~old", "notes~old.txt", "notes.txt~", "notes~20260101-120000",
		"notes~20260101-120000.txt", "notes.txt~20260101-120000",
		".notes", ".notes.txt", ".notes~old", "~notes",
	}
	for _, busy := range names {
		t.Run(busy, func(t *testing.T) {
			s, root := newStore(t, 3)
			for _, name := range names {
				if name != busy {
					archiveEdits(t, s, root, name, 3)
				}
			}
			archiveEdits(t, s, root, busy, 20)
			for _, name := range names {
				wantOwnVersions(t, s, name, 3)
			}
		})
	}
}

func TestVersionsReadsExistingCopies(t *testing.T) {
	copies := map[string]string{
		"notes~20251231-235959":        "notes",
		"notes~20251231-235959-12":     "notes",
		"notes~20251231-235959.txt":    "notes.txt",
		"notes~20251231-235959-1.txt":  "notes.txt",
		"notes~300000101-000000.txt":   "notes.txt",
		"notes.tar~20251231-235959.gz": "notes.tar.gz",
		"~20251231-235959.notes":       ".notes",
		"notes~old~20251231-235959":    "notes~old",
	}
	s, _ := newStore(t, 0)
	counts := map[string]int{}
	for file, owner := range copies {
		writeAt(t, s.dir, file, []byte(owner+" copy"), lastYear)
		counts[owner]++
	}
	for owner, count := range counts {
		wantOwnVersions(t, s, owner, count)
	}
}

func TestPruneLeavesUnknownFiles(t *testing.T) {
	s, root := newStore(t, 1)
	unknown := []string{"notes~", "notes~mine", "notes~20260101", "notes~20260101-120000-", "notes~20260101-120000 copy"}
	for _, name := range unknown {
		writeAt(t, s.dir, name, []byte("mine"), firstEdit)
	}
	archiveEdits(t, s, root, "notes", 5)
	for _, name := range unknown {
		if _, err := os.Stat(filepath.Join(s.dir, name)); err != nil {
			t.Errorf("%s was removed: %v", name, err)
		}
	}
}
