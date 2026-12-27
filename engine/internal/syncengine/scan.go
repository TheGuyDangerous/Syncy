package syncengine

import (
	"io/fs"
	"sync"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

type directory struct {
	reading  sync.Mutex
	settling *scanner.Settling
}

func (e *Engine) SetPatience(p scanner.Patience) { e.patience = p }

func (e *Engine) scan(f core.Folder, opts ...scanner.Option) (*scanner.Index, error) {
	entry, _ := e.directories.LoadOrStore(f.Path, &directory{settling: scanner.NewSettling(e.patience)})
	dir := entry.(*directory)
	dir.reading.Lock()
	defer dir.reading.Unlock()
	if err := e.checkMark(f); err != nil {
		return nil, err
	}
	files := e.knownFiles(f)
	defer files.save()
	sc, err := scanner.New(nil, append(opts,
		scanner.WithSettling(dir.settling),
		scanner.WithMemory(files),
		scanner.WithSkip(func(rel string, _ fs.DirEntry) bool { return fsafe.Reserved(rel) }),
	)...)
	if err != nil {
		return nil, err
	}
	idx, err := sc.Scan(f.Path)
	if err == nil {
		err = e.checkMark(f)
	}
	if err != nil {
		return nil, err
	}
	files.forgetMissing(idx)
	return idx, nil
}
