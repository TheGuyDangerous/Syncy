package daemon

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/protocol"
)

func TestFolderListComesWhileALargeFolderIsRead(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	large := filepath.Join(a.dir, "film.mov")
	a.write(t, "film.mov", "")
	if err := os.Truncate(large, 2<<30); err != nil {
		t.Skipf("no room for a large file: %v", err)
	}
	index := ask(t, ctx, b.connect(t, ctx, a), protocol.TypeFolderSummary, protocol.FolderSummary{FolderID: "f"})
	read := make(chan struct{})
	go func() {
		defer close(read)
		_, _ = protocol.ReadFrame(index)
	}()
	time.Sleep(200 * time.Millisecond)

	asked := time.Now()
	list := answer(t, ask(t, ctx, b.connect(t, ctx, a), protocol.TypeFolderListRequest, nil))
	if took := time.Since(asked); list.Type != protocol.TypeFolderListResponse || took > time.Second {
		t.Errorf("got %s after %s", list.Type, took)
	}
	select {
	case <-read:
		t.Error("the folder was read before the list was asked for")
	default:
	}
	if err := os.Truncate(large, 0); err != nil {
		t.Fatal(err)
	}
	<-read
}
