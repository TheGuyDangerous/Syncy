package syncengine

import "github.com/TheGuyDangerous/Syncy/engine/internal/metadata"

func (e *Engine) History(kind metadata.HistoryKind, before int64, limit int) ([]metadata.HistoryEntry, error) {
	return e.store.History(kind, before, limit)
}
