package session

import (
	"errors"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/versioning"
)

const requestTimeout = time.Minute

var ErrNotPermitted = errors.New("session: the folder no longer takes changes")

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
	progress Progress
	allowed  func() bool
}

func (c *config) permitted() bool { return c.allowed == nil || c.allowed() }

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

func WithPermission(allowed func() bool) Option {
	return func(c *config) { c.allowed = allowed }
}

type Stats struct {
	FilesUpdated  int
	BlocksFetched int
	BlocksReused  int
	Conflicts     int
	Seen          map[string]hashing.Hash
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
