package daemon

import (
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/scanner"
)

func noRounds(d *Daemon) { d.interval = time.Hour }

func asReleased(d *Daemon) {
	d.interval = contactInterval
	d.engine.SetPatience(scanner.DefaultPatience())
}

func startConnected(t *testing.T, setUp func(*Daemon)) (a, b *folderDevice, stopB func()) {
	t.Helper()
	a, b, stopB = (&localNetwork{here: map[string]string{}}).startPair(t, setUp)
	for _, d := range []*folderDevice{a, b} {
		eventually(t, "both devices listen", func() bool { return len(d.endpoints()) == 1 })
	}
	for d, other := range map[*folderDevice]*folderDevice{a: b, b: a} {
		dev := core.Device{ID: other.DeviceID(), Trusted: true, Endpoints: other.endpoints()}
		if err := d.store.PutDevice(dev); err != nil {
			t.Fatal(err)
		}
		d.set(t, true, false)
	}
	for _, d := range []*folderDevice{a, b} {
		eventually(t, "each device follows the other one", func() bool { return len(d.readers("f")) > 0 })
	}
	return a, b, stopB
}

func TestSavedFileArrivesWithinFiveSeconds(t *testing.T) {
	a, b, _ := startConnected(t, asReleased)
	for _, text := range []string{"saved", "saved again later"} {
		time.Sleep(scanner.DefaultPatience().Rest)
		saved := time.Now()
		a.write(t, "from a.txt", text)
		b.write(t, "from b.txt", text)
		eventually(t, text+" on a", b.has("from a.txt", text))
		eventually(t, text+" on b", a.has("from b.txt", text))
		if took := time.Since(saved); took > 5*time.Second {
			t.Errorf("%q took %s", text, took)
		}
	}
}

func TestChangesMadeWhileTheEngineWasOffAreFoundAtTheStart(t *testing.T) {
	a, b, stopB := startConnected(t, noRounds)
	stopB()
	a.write(t, "of a.txt", "while b was off")
	b.write(t, "of b.txt", "while b was off")
	time.Sleep(time.Second)

	again, _ := (&localNetwork{here: map[string]string{}}).start(t, b.cfg.DataDir, noRounds)
	again.dir = b.dir
	eventually(t, "the change of a", again.has("of a.txt", "while b was off"))
	eventually(t, "the change of b", a.has("of b.txt", "while b was off"))
}

func TestChangesFollowTheDirectionAndThePause(t *testing.T) {
	a, b, _ := startConnected(t, noRounds)
	a.share(t, core.ReceiveOnly, false)
	time.Sleep(time.Second)
	a.write(t, "own.txt", "only on a")
	b.write(t, "of b.txt", "for both")
	eventually(t, "receive only takes changes", a.has("of b.txt", "for both"))

	a.share(t, core.SendOnly, false)
	eventually(t, "send only sends", b.has("own.txt", "only on a"))
	b.write(t, "later.txt", "only on b")

	time.Sleep(3 * time.Second)
	a.share(t, core.SendReceive, true)
	a.write(t, "paused.txt", "not yet")
	time.Sleep(3 * time.Second)
	a.expect(t, map[string]string{"own.txt": "only on a", "of b.txt": "for both", "paused.txt": "not yet"})
	b.expect(t, map[string]string{"own.txt": "only on a", "of b.txt": "for both", "later.txt": "only on b"})
	a.share(t, core.SendReceive, false)
	eventually(t, "resume sends at once", b.has("paused.txt", "not yet"))
	eventually(t, "resume fetches at once", a.has("later.txt", "only on b"))
}

func TestOnlyDevicesThatMayReadTheFolderAreTold(t *testing.T) {
	a, b, _ := startConnected(t, noRounds)
	a.trust(t, b, false)
	if got := a.readers("f"); len(got) != 0 {
		t.Errorf("%d connections of a removed friend would be told", len(got))
	}
	a.trust(t, b, true)
	a.share(t, core.SendReceive, true)
	if got := a.readers("f"); len(got) != 0 {
		t.Errorf("%d connections would be told about a paused folder", len(got))
	}
}
