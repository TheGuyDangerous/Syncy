package daemon

import (
	"context"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestSendOnlyFolderNeverTakesChanges(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	a.share(t, core.SendOnly, false)
	a.write(t, "doc.txt", "original")
	rounds(t, ctx, 1, a, b)
	b.expect(t, map[string]string{"doc.txt": "original"})

	b.write(t, "doc.txt", "changed by the friend")
	b.write(t, "extra.txt", "added by the friend")
	rounds(t, ctx, 3, a, b)
	a.expect(t, map[string]string{"doc.txt": "original"})
	b.expect(t, map[string]string{"doc.txt": "changed by the friend", "extra.txt": "added by the friend"})

	a.write(t, "news.txt", "sent later")
	rounds(t, ctx, 1, a, b)
	if b.files(t)["news.txt"] != "sent later" {
		t.Error("a send only folder should still send")
	}
}

func TestReceiveOnlyFolderKeepsItsChangesToItself(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	a.share(t, core.ReceiveOnly, false)
	b.write(t, "doc.txt", "original")
	rounds(t, ctx, 1, a, b)
	a.expect(t, map[string]string{"doc.txt": "original"})

	a.write(t, "doc.txt", "my own edit")
	a.write(t, "private.txt", "only here")
	rounds(t, ctx, 3, a, b)
	b.expect(t, map[string]string{"doc.txt": "original"})
	a.expect(t, map[string]string{"doc.txt": "my own edit", "private.txt": "only here"})

	b.write(t, "news.txt", "sent later")
	rounds(t, ctx, 1, a, b)
	if a.files(t)["news.txt"] != "sent later" {
		t.Error("a receive only folder should still receive")
	}
}

func TestPausedFolderRestsAndGoesOnAfterResume(t *testing.T) {
	ctx := testContext(t)
	a, b := newFolderPair(t, ctx)
	a.write(t, "doc.txt", "original")
	rounds(t, ctx, 1, b, a)

	a.share(t, core.SendReceive, true)
	a.write(t, "from-a.txt", "made while paused")
	b.write(t, "doc.txt", "edited while paused")
	b.write(t, "from-b.txt", "made while paused")
	rounds(t, ctx, 3, a, b)
	a.expect(t, map[string]string{"doc.txt": "original", "from-a.txt": "made while paused"})
	b.expect(t, map[string]string{"doc.txt": "edited while paused", "from-b.txt": "made while paused"})

	a.share(t, core.SendReceive, false)
	rounds(t, ctx, 1, b, a)
	both := map[string]string{
		"doc.txt": "edited while paused", "from-a.txt": "made while paused", "from-b.txt": "made while paused",
	}
	a.expect(t, both)
	b.expect(t, both)
}
