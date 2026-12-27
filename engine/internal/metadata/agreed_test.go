package metadata

import (
	"maps"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

func agreedOn(content string) map[string]core.Agreed {
	return map[string]core.Agreed{"a.txt": {Hash: hashing.OfString(content), TimeHere: 1_700_000_000_123_456_789, TimeThere: 7}}
}

func storeWithAgreed(t *testing.T) (*Store, core.Folder) {
	t.Helper()
	s, folder := newTestStore(t), core.Folder{ID: "f", Path: "/photos"}
	if err := s.PutFolder(folder); err != nil {
		t.Fatal(err)
	}
	for _, id := range []core.DeviceID{"b", "c"} {
		if err := s.PutDevice(core.Device{ID: id}); err != nil {
			t.Fatal(err)
		}
		s.save(t, folder, id, agreedOn("old"))
	}
	return s, folder
}

func (s *Store) save(t *testing.T, folder core.Folder, device core.DeviceID, agreed map[string]core.Agreed) {
	t.Helper()
	if err := s.SaveAgreed(folder, device, agreed); err != nil {
		t.Fatal(err)
	}
}

func (s *Store) expect(t *testing.T, device core.DeviceID, want map[string]core.Agreed) {
	t.Helper()
	if got, err := s.Agreed("f", device); err != nil || !maps.Equal(got, want) {
		t.Errorf("agreed with %s = %v, %v, want %v", device, got, err, want)
	}
}

func TestAgreedIsKeptPerDeviceAndFile(t *testing.T) {
	s, folder := storeWithAgreed(t)
	s.save(t, folder, "b", agreedOn("new"))
	other := map[string]core.Agreed{"sub/b.txt": {Hash: hashing.OfString("b")}}
	s.save(t, folder, "b", other)

	want := agreedOn("new")
	maps.Copy(want, other)
	s.expect(t, "b", want)
	s.expect(t, "c", agreedOn("old"))
}

func TestAgreedIsForgottenWithItsDeviceOrFolder(t *testing.T) {
	t.Run("device removed", func(t *testing.T) {
		s, _ := storeWithAgreed(t)
		if err := s.RemoveDevice("b"); err != nil {
			t.Fatal(err)
		}
		s.expect(t, "b", nil)
		s.expect(t, "c", agreedOn("old"))
	})
	t.Run("folder removed", func(t *testing.T) {
		s, folder := storeWithAgreed(t)
		if err := s.RemoveFolder("f"); err != nil {
			t.Fatal(err)
		}
		s.save(t, folder, "b", agreedOn("late"))
		s.expect(t, "b", nil)
	})
	t.Run("folder moved", func(t *testing.T) {
		s, folder := storeWithAgreed(t)
		if err := s.PutFolder(core.Folder{ID: "f", Path: "/elsewhere"}); err != nil {
			t.Fatal(err)
		}
		s.save(t, folder, "b", agreedOn("late"))
		s.expect(t, "b", nil)
		s.expect(t, "c", nil)
	})
	t.Run("folder edited", func(t *testing.T) {
		s, folder := storeWithAgreed(t)
		folder.Paused, folder.Label = true, "Photos"
		if err := s.PutFolder(folder); err != nil {
			t.Fatal(err)
		}
		s.expect(t, "b", agreedOn("old"))
	})
}
