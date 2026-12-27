package syncengine

import (
	"crypto/rand"
	"fmt"
	"os"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
)

func (e *Engine) MarkFolders() {
	folders, _ := e.store.ListFolders()
	for _, f := range folders {
		_ = e.checkMark(f)
	}
}

func (e *Engine) ConfirmFolder(id string) error {
	f, err := e.store.GetFolder(id)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(f.Path)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := e.keepMark(f, root); err != nil {
		return err
	}
	e.activity.ForgetFolder(id)
	return nil
}

func (e *Engine) checkMark(f core.Folder) error {
	root, err := os.OpenRoot(f.Path)
	if err != nil {
		return err
	}
	defer root.Close()
	known, err := e.store.FolderMark(f.ID)
	if err != nil {
		return err
	}
	found, err := fsafe.ReadMark(root)
	if err != nil {
		return err
	}
	if known != "" && found == known {
		return nil
	}
	if known != "" || found == "" && fsafe.Empty(root) {
		return fmt.Errorf("%s is not the folder that was added, it is empty or was replaced", f.Path)
	}
	_ = e.keepMark(f, root)
	return nil
}

func (e *Engine) keepMark(f core.Folder, root *os.Root) error {
	e.markMu.Lock()
	defer e.markMu.Unlock()
	mark, err := fsafe.ReadMark(root)
	if err != nil {
		return err
	}
	if mark == "" {
		mark = rand.Text()
		if err := fsafe.WriteMark(root, mark); err != nil {
			return err
		}
	}
	return e.store.SetFolderMark(f, mark)
}
