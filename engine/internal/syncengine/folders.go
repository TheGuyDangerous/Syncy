package syncengine

import "github.com/TheGuyDangerous/Syncy/engine/internal/core"

type FolderEdit struct {
	Label     *string             `json:"label"`
	Direction *core.SyncDirection `json:"direction"`
	Paused    *bool               `json:"paused"`
}

func (e *Engine) AddFolder(f core.Folder) error {
	e.folderMu.Lock()
	defer e.folderMu.Unlock()
	folders, err := e.store.ListFolders()
	if err != nil {
		return err
	}
	if err := checkFolderPath(f, folders); err != nil {
		return err
	}
	defer e.activity.ForgetFolder(f.ID)
	return e.store.PutFolder(f)
}

func (e *Engine) EditFolder(id string, edit FolderEdit) (core.Folder, error) {
	e.folderMu.Lock()
	defer e.folderMu.Unlock()
	before, err := e.store.GetFolder(id)
	if err != nil {
		return core.Folder{}, err
	}
	after := before
	if edit.Label != nil {
		after.Label = *edit.Label
	}
	if edit.Direction != nil {
		after.Direction = *edit.Direction
	}
	if edit.Paused != nil {
		after.Paused = *edit.Paused
	}
	if err := e.store.PutFolder(after); err != nil {
		return core.Folder{}, err
	}
	if after.Paused != before.Paused || after.Direction != before.Direction {
		e.activity.ForgetFolder(id)
	}
	return after, nil
}

func (e *Engine) RemoveFolder(id string) error {
	e.folderMu.Lock()
	defer e.folderMu.Unlock()
	defer e.activity.ForgetFolder(id)
	return e.store.RemoveFolder(id)
}
