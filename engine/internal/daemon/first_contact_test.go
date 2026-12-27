package daemon

import (
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func startStrangers(t *testing.T) (a, b *folderDevice) {
	t.Helper()
	nobody := &localNetwork{here: map[string]string{}}
	a, _ = nobody.start(t, t.TempDir(), noRounds)
	b, _ = nobody.start(t, t.TempDir(), noRounds)
	for _, d := range []*folderDevice{a, b} {
		eventually(t, "both devices listen", func() bool { return len(d.endpoints()) == 1 })
	}
	return a, b
}

func befriend(t *testing.T, a, b *folderDevice) {
	t.Helper()
	if _, _, err := a.engine.AddFriendByCode(t.Context(), b.engine.InviteCode()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.engine.AcceptFriendRequest(t.Context(), a.DeviceID()); err != nil {
		t.Fatal(err)
	}
}

func TestNewFriendsSyncAtOnce(t *testing.T) {
	a, b := startStrangers(t)
	for _, d := range []*folderDevice{a, b} {
		d.share(t, core.SendReceive, false)
	}
	a.write(t, "of a.txt", "for b")
	b.write(t, "of b.txt", "for a")
	time.Sleep(time.Second)
	befriend(t, a, b)
	eventually(t, "the file of a", b.has("of a.txt", "for b"))
	eventually(t, "the file of b", a.has("of b.txt", "for a"))
}

func TestAChangedFolderReachesADeviceThatIsNotConnected(t *testing.T) {
	a, b := startStrangers(t)
	b.share(t, core.SendReceive, false)
	b.write(t, "of b.txt", "for a")
	for d, other := range map[*folderDevice]*folderDevice{a: b, b: a} {
		if err := d.store.PutDevice(core.Device{ID: other.DeviceID(), Trusted: true, Endpoints: other.endpoints()}); err != nil {
			t.Fatal(err)
		}
	}
	a.share(t, core.ReceiveOnly, false)
	eventually(t, "the file of b", a.has("of b.txt", "for a"))
}
