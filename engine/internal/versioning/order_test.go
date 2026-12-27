package versioning

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func archiveText(t *testing.T, s *Store, root, rel, text string, mod time.Time) {
	t.Helper()
	writeAt(t, root, rel, []byte(text), mod)
	if err := s.Archive(root, rel); err != nil {
		t.Fatalf("Archive %s: %v", text, err)
	}
}

func wantTexts(t *testing.T, s *Store, rel string, want ...string) {
	t.Helper()
	versions, err := s.Versions(rel)
	if err != nil {
		t.Fatalf("Versions: %v", err)
	}
	var got []string
	for _, v := range versions {
		got = append(got, string(readFile(t, v.Path)))
	}
	if !slices.Equal(got, want) {
		t.Errorf("kept %.40q, want %.40q", got, want)
	}
}

func texts(from, to int) []string {
	var out []string
	for i := from; i >= to; i-- {
		out = append(out, fmt.Sprintf("edit %d", i))
	}
	return out
}

func TestFileWithOldDateIsKept(t *testing.T) {
	s, root := newStore(t, 10)
	for i := range 10 {
		archiveText(t, s, root, "a.txt", fmt.Sprintf("edit %d", i), firstEdit.Add(time.Duration(i)*time.Hour))
	}
	archiveText(t, s, root, "a.txt", "unpacked", firstEdit.AddDate(-20, 0, 0))
	wantTexts(t, s, "a.txt", append([]string{"unpacked"}, texts(9, 1)...)...)
}

func TestNewestOfManyChangesInOneSecondAreKept(t *testing.T) {
	s, root := newStore(t, 10)
	for i := range 14 {
		archiveText(t, s, root, "a.txt", fmt.Sprintf("edit %d", i), firstEdit)
	}
	wantTexts(t, s, "a.txt", texts(13, 4)...)
}

func TestCopiesOfEarlierReleasesGoFirst(t *testing.T) {
	s, root := newStore(t, 4)
	later := time.Now().AddDate(3, 0, 0).UTC().Truncate(time.Second)
	for i, name := range []string{"a~%s.txt", "a~%s-2.txt", "a~%s-10.txt"} {
		writeAt(t, s.dir, fmt.Sprintf(name, later.Format(stampLayout)), fmt.Appendf(nil, "edit %d", i), later)
	}
	wantTexts(t, s, "a.txt", texts(2, 0)...)
	archiveText(t, s, root, "a.txt", "edit 3", firstEdit)
	archiveText(t, s, root, "a.txt", "edit 4", firstEdit)
	wantTexts(t, s, "a.txt", texts(4, 1)...)
}

func TestClockSetBackKeepsTheOrder(t *testing.T) {
	ahead := Version{Stamp: "20300101-000000-09"}
	next := saveStamp(firstEdit, []Version{ahead})
	if got := next.String(); got != "20300101-000000-010" {
		t.Errorf("got %s", got)
	}
	if next.compare(parseStamp(ahead.Stamp)) <= 0 {
		t.Error("the new copy is not the newest one")
	}
}
