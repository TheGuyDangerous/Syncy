package session

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemovedFileComesBackInARoundAndNotBetween(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	writeFile(t, src, "old.txt", []byte("removed here"))
	first, err := Pull(testContext(t), connectTo(t, share(t, src)), "f", dst, scanDir(t, dst))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dst, "old.txt")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, src, "new.txt", []byte("new there"))
	between, err := Pull(testContext(t), connectTo(t, share(t, src)), "f", dst, scanDir(t, dst), WithAgreed(first.Agreed), BetweenRounds())
	if err != nil {
		t.Fatal(err)
	}
	if _, touched := between.Agreed["old.txt"]; touched || between.FilesUpdated != 1 {
		t.Errorf("between the rounds: %+v, want only the new file", between)
	}
	round, err := Pull(testContext(t), connectTo(t, share(t, src)), "f", dst, scanDir(t, dst), WithAgreed(first.Agreed))
	if err != nil {
		t.Fatal(err)
	}
	if round.FilesUpdated != 1 || readFileAt(t, filepath.Join(dst, "old.txt")) != "removed here" {
		t.Errorf("in the round: %+v, want the removed file", round)
	}
}
