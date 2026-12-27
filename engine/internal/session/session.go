package session

import (
	"errors"
	"maps"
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
	agreed   map[string]core.Agreed
	localID  core.DeviceID
	timeout  time.Duration
	progress Progress
	allowed  func() bool
	between  bool
}

func (c *config) permitted() bool { return c.allowed == nil || c.allowed() }

type Option func(*config)

func WithVersioning(store *versioning.Store) Option {
	return func(c *config) { c.versions = store }
}

func WithAgreed(agreed map[string]core.Agreed) Option {
	return func(c *config) { c.agreed = agreed }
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

func BetweenRounds() Option {
	return func(c *config) { c.between = true }
}

type Stats struct {
	FilesUpdated  int
	BlocksFetched int
	BlocksReused  int
	Conflicts     int
	Agreed        map[string]core.Agreed
	Same          map[string]hashing.Hash
	Failed        map[string]string
	Skipped       map[string]string
	Waiting       map[string]bool
}

func newStats(local *scanner.Index) Stats {
	stats := Stats{
		Same:    map[string]hashing.Hash{},
		Agreed:  map[string]core.Agreed{},
		Failed:  map[string]string{},
		Skipped: local.Skipped,
		Waiting: map[string]bool{},
	}
	maps.Copy(stats.Failed, local.Failed)
	maps.Copy(stats.Waiting, local.Waiting)
	return stats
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
