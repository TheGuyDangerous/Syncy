package syncengine

import (
	"log/slog"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

const (
	saveInterval = 5 * time.Second
	saveAtMost   = 500
)

type knownFiles struct {
	store   *metadata.Store
	folder  core.Folder
	files   map[string]core.KnownFile
	unsaved map[string]core.KnownFile
	saved   time.Time
}

func (e *Engine) knownFiles(f core.Folder) *knownFiles {
	files, err := e.store.Files(f)
	if err != nil {
		slog.Warn("the list of known files cannot be read, so the folder is read again", "folder", f.ID, "error", err)
	}
	return &knownFiles{store: e.store, folder: f, files: files, unsaved: map[string]core.KnownFile{}, saved: time.Now()}
}

func (k *knownFiles) Recall(path string) (core.KnownFile, bool) {
	file, ok := k.files[path]
	return file, ok
}

func (k *knownFiles) Remember(path string, file core.KnownFile) {
	k.unsaved[path] = file
	if len(k.unsaved) == saveAtMost || time.Since(k.saved) > saveInterval {
		k.save()
	}
}

func (k *knownFiles) Forget(path string) {
	k.warn(k.store.ForgetFiles(k.folder, []string{path}))
}

func (k *knownFiles) save() {
	if len(k.unsaved) > 0 {
		k.warn(k.store.SaveFiles(k.folder, k.unsaved))
		clear(k.unsaved)
	}
	k.saved = time.Now()
}

func (k *knownFiles) forgetMissing(idx *scanner.Index) {
	var missing []string
	for path := range k.files {
		if _, ok := idx.Files[path]; !ok && !idx.Unknown(path) {
			missing = append(missing, path)
		}
	}
	if len(missing) > 0 {
		k.warn(k.store.ForgetFiles(k.folder, missing))
	}
}

func (k *knownFiles) warn(err error) {
	if err != nil {
		slog.Warn("the list of known files cannot be saved", "folder", k.folder.ID, "error", err)
	}
}
