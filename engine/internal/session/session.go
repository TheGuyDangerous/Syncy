package session

import (
	"log/slog"
	"sync"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/versioning"
)

const requestTimeout = time.Minute

type Folder struct {
	ID    string
	Dir   string
	Index *scanner.Index
}

type config struct {
	versions *versioning.Store
	baseline map[string]hashing.Hash
	localID  core.DeviceID
	timeout  time.Duration
}

type Option func(*config)

func WithVersioning(store *versioning.Store) Option {
	return func(c *config) { c.versions = store }
}

func WithBaseline(baseline map[string]hashing.Hash) Option {
	return func(c *config) { c.baseline = baseline }
}

func WithConflictNaming(localID core.DeviceID) Option {
	return func(c *config) { c.localID = localID }
}

func WithTimeout(limit time.Duration) Option {
	return func(c *config) { c.timeout = limit }
}

type Stats struct {
	FilesUpdated  int
	BlocksFetched int
	BlocksReused  int
	Conflicts     int
	Same          map[string]hashing.Hash
	Failed        map[string]string
	Skipped       map[string]string
}

type FolderSource func(folderID string) (Folder, bool)

func SingleFolder(f Folder) FolderSource {
	return Folders(map[string]Folder{f.ID: f})
}

func Folders(folders map[string]Folder) FolderSource {
	return func(id string) (Folder, bool) {
		f, ok := folders[id]
		return f, ok
	}
}

func Lazy(load func() (map[string]Folder, error)) FolderSource {
	folders := sync.OnceValue(func() map[string]Folder {
		loaded, err := load()
		if err != nil {
			slog.Warn("the shared folders could not be read", "error", err)
		}
		return loaded
	})
	return func(id string) (Folder, bool) {
		f, ok := folders()[id]
		return f, ok
	}
}
