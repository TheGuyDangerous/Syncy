package daemon

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

const patience = 20 * time.Second

func eventually(t *testing.T, what string, true func() bool) {
	t.Helper()
	for deadline := time.Now().Add(patience); time.Now().Before(deadline); time.Sleep(testInterval / 10) {
		if true() {
			return
		}
	}
	t.Fatalf("still waiting after %s: %s", patience, what)
}

func (d *folderDevice) has(name, content string) func() bool {
	return func() bool {
		data, err := os.ReadFile(filepath.Join(d.dir, name))
		return err == nil && string(data) == content
	}
}

func (d *folderDevice) set(t *testing.T, local, internet bool) {
	t.Helper()
	if err := d.engine.SetDiscoverySettings(core.DiscoverySettings{Local: local, Internet: internet}); err != nil {
		t.Fatalf("SetDiscoverySettings: %v", err)
	}
}

func TestLaterEditsArriveOnTheLocalNetwork(t *testing.T) {
	a, b, _ := (&localNetwork{here: map[string]string{}}).startPair(t)
	for i := range 4 {
		edit := fmt.Sprintf("edit %d", i)
		a.write(t, "notes.txt", edit)
		eventually(t, edit, b.has("notes.txt", edit))
		time.Sleep(5 * testInterval)
	}
}

func TestDeviceIsFoundAtItsNewAddress(t *testing.T) {
	network := &localNetwork{here: map[string]string{}}
	a, b, stopB := network.startPair(t)
	a.write(t, "notes.txt", "before the move")
	eventually(t, "first sync", b.has("notes.txt", "before the move"))
	old := b.endpoints()[0]
	stopB()

	moved, _ := network.start(t, b.cfg.DataDir)
	moved.dir = b.dir
	eventually(t, "a new address", func() bool { return len(moved.endpoints()) == 1 && moved.endpoints()[0] != old })
	moved.write(t, "from b.txt", "after the move")
	eventually(t, "sync after the move", a.has("from b.txt", "after the move"))
}

func TestLocalNetworkSwitchWorksWhileRunning(t *testing.T) {
	a, b, _ := (&localNetwork{here: map[string]string{}}).startPair(t)
	a.write(t, "notes.txt", "first")
	eventually(t, "first sync", b.has("notes.txt", "first"))
	time.Sleep(5 * testInterval)

	a.set(t, false, false)
	b.set(t, false, false)
	time.Sleep(2 * testInterval)
	a.write(t, "notes.txt", "while off")
	time.Sleep(5 * testInterval)
	b.expect(t, map[string]string{"notes.txt": "first"})

	a.set(t, true, false)
	b.set(t, true, false)
	eventually(t, "sync after switching on", b.has("notes.txt", "while off"))
}
