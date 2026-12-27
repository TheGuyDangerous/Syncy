package syncengine

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/fsafe"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
	"github.com/TheGuyDangerous/Syncy/engine/internal/versioning"
)

const maxVersions = 10

func versionsOf(folder core.Folder) *versioning.Store {
	return versioning.New(filepath.Join(folder.Path, fsafe.VersionsDir), maxVersions)
}

func (e *Engine) FolderVersions(folderID, relPath string) ([]versioning.Version, error) {
	folder, err := e.store.GetFolder(folderID)
	if err != nil {
		return nil, err
	}
	store := versionsOf(folder)
	listed, err := store.Listed(relPath)
	if errors.Is(err, versioning.ErrNoVersion) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return store.Versions(listed)
}

func (e *Engine) presentFolder(id string) (core.Folder, error) {
	folder, err := e.store.GetFolder(id)
	if err != nil {
		return folder, err
	}
	if err := e.checkMark(folder); err != nil {
		return folder, fmt.Errorf("cannot read the folder: %s", fsafe.Reason(err))
	}
	return folder, nil
}

func (e *Engine) FilesWithVersions(folderID string) ([]versioning.File, error) {
	folder, err := e.presentFolder(folderID)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(folder.Path)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	files, err := versionsOf(folder).Files()
	for i, f := range files {
		_, err := fsafe.Lstat(root, f.Path)
		files[i].Missing = errors.Is(err, fs.ErrNotExist)
	}
	return files, err
}

func (e *Engine) RestoreVersion(folderID, relPath, stamp string) (kept string, err error) {
	folder, err := e.presentFolder(folderID)
	if err != nil {
		return "", err
	}
	if kept, err = session.Restore(folder.Path, versionsOf(folder), relPath, stamp); err == nil {
		e.activity.FileRestored(folderID, relPath)
	}
	return kept, err
}
