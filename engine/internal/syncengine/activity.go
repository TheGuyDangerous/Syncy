package syncengine

import (
	"fmt"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func (e *Engine) Activity() *activity.Tracker { return e.activity }

func (e *Engine) scanFolder(f core.Folder) (*scanner.Index, error) {
	idx, err := e.scan(f.Path)
	if err != nil {
		err = fmt.Errorf("cannot read the folder: %w", err)
	}
	e.activity.FolderRead(f.ID, err)
	return idx, err
}
