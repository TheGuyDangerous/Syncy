package syncengine

import (
	"io/fs"

	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func (e *Engine) SetPatience(p scanner.Patience) { e.patience = p }

func (e *Engine) scan(dir string) (*scanner.Index, error) {
	settling, _ := e.settling.LoadOrStore(dir, scanner.NewSettling(e.patience))
	sc, err := scanner.New(nil,
		scanner.WithSettling(settling.(*scanner.Settling)),
		scanner.WithSkip(func(rel string, _ fs.DirEntry) bool { return fsafe.Reserved(rel) }),
	)
	if err != nil {
		return nil, err
	}
	return sc.Scan(dir)
}
