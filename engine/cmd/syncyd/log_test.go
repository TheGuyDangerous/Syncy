package main

import (
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/logfile"
)

func TestLogFileHasOnlyTheLinesOfTheEngine(t *testing.T) {
	defer slog.SetDefault(slog.Default())
	dir := filepath.Join(t.TempDir(), "new")
	if _, file := openLog(dir); file == nil {
		t.Fatal("no log file")
	}
	slog.Info("from the engine")
	log.SetOutput(io.Discard)
	log.Print("from a library")
	raw, err := os.ReadFile(filepath.Join(dir, logfile.Name))
	if text := string(raw); err != nil || !strings.Contains(text, "from the engine") || strings.Contains(text, "library") {
		t.Errorf("log = %q, %v", raw, err)
	}
}
