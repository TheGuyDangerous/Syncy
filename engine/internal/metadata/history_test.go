package metadata

import (
	"fmt"
	"testing"
	"time"
)

func received(path string, at time.Time) HistoryEntry {
	return HistoryEntry{Time: at, Kind: HistoryReceived, FolderID: "docs", Path: path}
}

func paths(t *testing.T, s *Store, kind HistoryKind, before int64, limit int) (out []string) {
	t.Helper()
	entries, err := s.History(kind, before, limit)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		out = append(out, e.Path)
	}
	return out
}

func TestHistoryKeepsToItsLimits(t *testing.T) {
	s := newTestStore(t)
	limit := HistoryLimit{Entries: 5, Age: 24 * time.Hour}
	now := time.Now()
	old := []HistoryEntry{received("old", now.Add(-25*time.Hour)), received("young", now.Add(-23*time.Hour))}
	if err := s.AddHistory(old, limit); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(paths(t, s, "", 0, 100)); got != "[young]" {
		t.Errorf("after a day = %s, want only the young entry", got)
	}
	for i := range 8 {
		if err := s.AddHistory([]HistoryEntry{received(fmt.Sprint(i), now)}, limit); err != nil {
			t.Fatal(err)
		}
	}
	if got := fmt.Sprint(paths(t, s, "", 0, 100)); got != "[7 6 5 4 3]" {
		t.Errorf("history = %s, want the last 5", got)
	}
}

func TestHistoryInPagesAndByKind(t *testing.T) {
	s := newTestStore(t)
	now := time.Now()
	var entries []HistoryEntry
	for i := range 6 {
		e := received(fmt.Sprint(i), now)
		if i%2 == 0 {
			e.Kind = HistoryConflict
		}
		entries = append(entries, e)
	}
	if err := s.AddHistory(entries, HistoryLimit{Entries: 100, Age: time.Hour}); err != nil {
		t.Fatal(err)
	}
	first, err := s.History("", 0, 2)
	if err != nil || len(first) != 2 || first[0].Path != "5" || !first[0].Time.Equal(now.Truncate(time.Second)) {
		t.Fatalf("first page = %+v, %v", first, err)
	}
	if got := fmt.Sprint(paths(t, s, "", first[1].ID, 3)); got != "[3 2 1]" {
		t.Errorf("second page = %s", got)
	}
	if got := fmt.Sprint(paths(t, s, HistoryConflict, first[1].ID, 3)); got != "[2 0]" {
		t.Errorf("conflicts before the first page = %s", got)
	}
}
