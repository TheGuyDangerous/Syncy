package history

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/activity"
	"github.com/TheGuyDangerous/Syncy/engine/internal/metadata"
)

const writeDelay = 500 * time.Millisecond

var limit = metadata.HistoryLimit{Entries: 20_000, Age: 90 * 24 * time.Hour}

type Recorder struct {
	store *metadata.Store
	news  chan struct{}

	mu      sync.Mutex
	pending []activity.Event

	writing sync.Mutex
	digest  digest
}

func New(store *metadata.Store) *Recorder {
	return &Recorder{store: store, news: make(chan struct{}, 1), digest: newDigest(store)}
}

func (r *Recorder) Record(ev activity.Event) {
	if ev.Type == activity.SyncStarted || ev.Type == activity.Progress {
		return
	}
	r.mu.Lock()
	r.pending = append(r.pending, ev)
	r.mu.Unlock()
	select {
	case r.news <- struct{}{}:
	default:
	}
}

func (r *Recorder) Run(ctx context.Context) {
	r.save(nil)
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.news:
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(writeDelay):
		}
		r.Flush()
	}
}

func (r *Recorder) Flush() {
	r.writing.Lock()
	defer r.writing.Unlock()
	r.mu.Lock()
	events := r.pending
	r.pending = nil
	r.mu.Unlock()
	if entries := r.digest.entries(events); len(entries) > 0 {
		r.save(entries)
	}
}

func (r *Recorder) save(entries []metadata.HistoryEntry) {
	if err := r.store.AddHistory(entries, limit); err != nil {
		slog.Error("cannot save the history", "error", err)
	}
}
