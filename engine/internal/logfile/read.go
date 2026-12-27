package logfile

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"slices"
	"strings"
)

func (f *File) Lines(from slog.Level, before int64, limit int) ([]Line, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	all, err := f.read()
	if err != nil {
		return nil, err
	}
	lines := []Line{}
	for _, line := range slices.Backward(all) {
		if len(lines) == limit {
			break
		}
		if line.Level >= from && (before == 0 || line.ID < before) {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

func (f *File) read() ([]Line, error) {
	var lines []Line
	for _, path := range []string{f.path + oldSuffix, f.path} {
		text, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for raw := range strings.Lines(string(text)) {
			if line, ok := parse(strings.TrimSpace(raw)); ok {
				lines = append(lines, line)
			}
		}
	}
	return lines, nil
}
