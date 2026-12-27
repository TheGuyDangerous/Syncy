package daemon

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/logfile"
)

func TestLogHasTheReasonOfAFailedSyncAndNothingSecret(t *testing.T) {
	dir := t.TempDir()
	log, err := logfile.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := slog.Default()
	defer slog.SetDefault(before)
	slog.SetDefault(slog.New(slog.NewTextHandler(log, nil)))

	devices := startDevices(t, 2)
	a, b := devices[0], devices[1]
	a.write(t, "notes.txt", "private words here")
	b.write(t, "notes.txt", "private words there")
	a.pull(t, b)
	a.dir = filepath.Join(t.TempDir(), "gone")
	a.setFolder(t, core.SendReceive, false)
	a.pull(t, b)
	a.record.Flush()

	raw, err := os.ReadFile(filepath.Join(dir, logfile.Name))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{"device connected", "both versions of a file were kept", "sync finished", "folder cannot be synced", "cannot read the folder", "gone"} {
		if !strings.Contains(text, want) {
			t.Errorf("log has no %q:\n%s", want, text)
		}
	}
	key, err := os.ReadFile(filepath.Join(a.cfg.DataDir, "device.key"))
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"private words", a.token, b.token, strings.Split(string(key), "\n")[1]} {
		if strings.Contains(text, secret) {
			t.Errorf("log has %q:\n%s", secret, text)
		}
	}
}
