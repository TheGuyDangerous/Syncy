package daemon

import (
	"sync"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
	"github.com/TheGuyDangerous/Syncy/engine/internal/session"
	"github.com/TheGuyDangerous/Syncy/engine/internal/syncengine"
)

type sharedFiles struct {
	engine  *syncengine.Engine
	mu      sync.Mutex
	scanned map[string]session.Folder
}

func newSharedFiles(engine *syncengine.Engine) *sharedFiles {
	return &sharedFiles{engine: engine, scanned: make(map[string]session.Folder)}
}

func (s *sharedFiles) folder(id string, fresh bool, opts ...scanner.Option) (session.Folder, error) {
	f, err := s.engine.GetFolder(id)
	if err != nil {
		return session.Folder{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if last, ok := s.scanned[id]; ok && !fresh && last.Dir == f.Path {
		return last, nil
	}
	folder, err := s.engine.ScanFolder(f, opts...)
	if err == nil {
		s.scanned[id] = folder
	}
	return folder, err
}

func (s *sharedFiles) list() ([]protocol.SharedFolder, error) {
	folders, err := s.engine.Folders()
	if err != nil {
		return nil, err
	}
	shared := make([]protocol.SharedFolder, 0, len(folders))
	for _, f := range folders {
		if f.Sends() {
			shared = append(shared, protocol.SharedFolder{ID: f.ID, Label: f.Label})
		}
	}
	return shared, nil
}
