package activity

type Unwatched struct {
	FolderID string `json:"folder_id"`
	Reason   string `json:"reason"`
}

func (t *Tracker) Watching(folder string, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err == nil {
		delete(t.unwatched, folder)
	} else {
		t.unwatched[folder] = err.Error()
	}
}
