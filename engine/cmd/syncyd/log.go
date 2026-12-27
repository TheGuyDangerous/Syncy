package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/TheGuyDangerous/Syncy/engine/internal/daemon"
	"github.com/TheGuyDangerous/Syncy/engine/internal/logfile"
)

func openLog(dataDir string) (*slog.Logger, *logfile.File) {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	defer func() {
		slog.SetDefault(logger)
		log.SetOutput(os.Stderr)
		log.SetFlags(log.LstdFlags)
	}()
	if dataDir == "" {
		dataDir, _ = daemon.DefaultDataDir()
	}
	file, err := logfile.Open(dataDir)
	if err != nil {
		logger.Warn("cannot keep a log file", "error", err)
		return logger, nil
	}
	logger = slog.New(slog.NewMultiHandler(logger.Handler(), slog.NewTextHandler(file, nil)))
	return logger, file
}
