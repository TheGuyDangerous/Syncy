package session

import (
	"slices"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

type recorder struct {
	files     int
	bytes     int64
	received  int64
	arrived   []string
	conflicts []string
}

func (r *recorder) Planned(files int, bytes int64) { r.files, r.bytes = files, bytes }
func (r *recorder) Received(bytes int)             { r.received += int64(bytes) }
func (r *recorder) FileReceived(path string)       { r.arrived = append(r.arrived, path) }
func (r *recorder) Conflict(path string)           { r.conflicts = append(r.conflicts, path) }

func TestProgressMatchesWhatArrives(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeFile(t, src, "new.bin", deterministicBytes(200_000, 1))
	writeFile(t, src, "same.txt", []byte("same"))
	writeFile(t, dst, "same.txt", []byte("same"))
	writeFile(t, src, "both.txt", []byte("theirs"))
	writeFile(t, dst, "both.txt", []byte("ours"))

	rec := &recorder{}
	syncDirs(t, src, dst, WithBaseline(map[string]hashing.Hash{}), WithProgress(rec))

	want := int64(200_000 + len("theirs"))
	if rec.files != 2 || rec.bytes != want || rec.received != want {
		t.Errorf("planned %d files, %d bytes, received %d; want 2 files and %d bytes", rec.files, rec.bytes, rec.received, want)
	}
	if len(rec.arrived) != 2 || !slices.Contains(rec.arrived, "new.bin") {
		t.Errorf("arrived = %v, want new.bin and the conflict copy", rec.arrived)
	}
	if len(rec.conflicts) != 1 || !slices.Contains(rec.arrived, rec.conflicts[0]) {
		t.Errorf("conflicts = %v, want the name of the copy", rec.conflicts)
	}
}
