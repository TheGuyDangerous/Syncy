package syncengine

import (
	"errors"
	"fmt"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
)

var ErrNotReceiving = errors.New("syncengine: this folder does not take changes from other devices")

func (e *Engine) ScanFolder(f core.Folder, opts ...scanner.Option) (session.Folder, error) {
	idx, err := e.scan(f, opts...)
	if err != nil {
		err = fmt.Errorf("cannot read the folder: %w", err)
	}
	e.activity.FolderRead(f.ID, err)
	if err != nil {
		return session.Folder{}, err
	}
	return session.Folder{ID: f.ID, Dir: f.Path, Index: idx}, nil
}

func (e *Engine) receives(folderID string) bool {
	f, err := e.store.GetFolder(folderID)
	return err == nil && f.Receives() && e.checkMark(f) == nil
}
