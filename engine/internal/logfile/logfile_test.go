package logfile

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func openTest(t *testing.T, dir string, limit int64) (*File, *slog.Logger) {
	t.Helper()
	f, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	f.limit = limit
	return f, slog.New(slog.NewTextHandler(f, nil))
}

func lines(t *testing.T, f *File, from slog.Level, before int64, limit int) []Line {
	t.Helper()
	all, err := f.Lines(from, before, limit)
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func TestSizeLimitHoldsAndTheNewestLinesStay(t *testing.T) {
	dir := t.TempDir()
	f, log := openTest(t, dir, 2000)
	for i := range 500 {
		log.Info("round finished", "number", i)
	}
	log.Error(strings.Repeat("long ", 10_000))
	files, _ := os.ReadDir(dir)
	for _, file := range files {
		info, err := file.Info()
		if err != nil || info.Size() > max(f.limit, maxLineSize+64) {
			t.Errorf("%s has %d bytes, %v", file.Name(), info.Size(), err)
		}
	}
	if len(files) != 2 {
		t.Errorf("%d files, want 2", len(files))
	}
	if all := lines(t, f, slog.LevelInfo, 0, 1000); all[0].ID != 501 || all[1].Detail != "number=499" {
		t.Errorf("newest lines = %+v", all[:2])
	}
}

func TestLinesInPagesAndByLevel(t *testing.T) {
	f, log := openTest(t, t.TempDir(), maxSize)
	log.Info("started")
	log.Error("sync failed", "folder", "My Docs", "error", "disk \"full\"\nreally")
	log.Info("two words", "a", 1)
	log.Warn("odd")

	all := lines(t, f, slog.LevelDebug, 0, 2)
	if len(all) != 2 || all[0].Message != "odd" || all[1].Message != "two words" || all[1].Detail != "a=1" {
		t.Fatalf("first page = %+v", all)
	}
	if all = lines(t, f, slog.LevelDebug, all[1].ID, 2); len(all) != 2 || all[1].Message != "started" {
		t.Errorf("second page = %+v", all)
	}
	bad := lines(t, f, slog.LevelError, 0, 10)
	if len(bad) != 1 || bad[0].Time.IsZero() || bad[0].Detail != `folder="My Docs" error="disk \"full\"\nreally"` {
		t.Errorf("errors = %+v", bad)
	}
}

func TestNumbersGoOnAfterARestartAndABrokenLine(t *testing.T) {
	dir := t.TempDir()
	_, log := openTest(t, dir, maxSize)
	log.Info("one")
	file, err := os.OpenFile(filepath.Join(dir, Name), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.WriteString("2 time=2026-01-0")
	_ = file.Close()

	f, log := openTest(t, dir, maxSize)
	log.Info("two")
	if all := lines(t, f, slog.LevelInfo, 0, 10); len(all) != 2 || all[0].Message != "two" || all[0].ID != 2 {
		t.Errorf("lines = %+v", all)
	}
}
