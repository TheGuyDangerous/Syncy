package logfile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	Name        = "syncy.log"
	maxSize     = 1 << 20
	maxLineSize = 4 << 10
	oldSuffix   = ".1"
)

type File struct {
	mu    sync.Mutex
	path  string
	limit int64
	last  int64
	torn  bool
}

func Open(dir string) (*File, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f := &File{path: filepath.Join(dir, Name), limit: maxSize, torn: true}
	lines, err := f.read()
	if len(lines) > 0 {
		f.last = lines[len(lines)-1].ID
	}
	return f, err
}

func (f *File) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	text := strings.TrimRight(string(p), "\n")
	if len(text) > maxLineSize {
		text = strings.ToValidUTF8(text[:maxLineSize], "")
	}
	f.last++
	line := fmt.Sprintf("%d %s\n", f.last, text)
	if f.torn {
		line = "\n" + line
	}
	f.torn = true
	if err := f.add(line); err != nil {
		return 0, err
	}
	f.torn = false
	return len(p), nil
}

func (f *File) add(line string) error {
	if info, err := os.Stat(f.path); err == nil && info.Size()+int64(len(line)) > f.limit {
		if os.Rename(f.path, f.path+oldSuffix) != nil {
			_ = os.Truncate(f.path, 0)
		}
	}
	file, err := os.OpenFile(f.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = file.WriteString(line)
	if closed := file.Close(); err == nil {
		err = closed
	}
	return err
}
