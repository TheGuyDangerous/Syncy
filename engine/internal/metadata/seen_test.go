package metadata

import (
	"errors"
	"testing"
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestOnlyAFriendIsUpdated(t *testing.T) {
	s := newTestStore(t)
	seen := time.Unix(1_700_000_000, 0)
	for id, trusted := range map[core.DeviceID]bool{"friend": true, "stranger": false} {
		if err := s.PutDevice(core.Device{ID: id, Name: "before", Trusted: trusted}); err != nil {
			t.Fatalf("PutDevice: %v", err)
		}
	}
	for _, id := range []core.DeviceID{"friend", "stranger", "removed"} {
		if err := s.UpdateFriend(core.Device{ID: id, Name: "after", Trusted: true, LastSeen: seen}); err != nil {
			t.Fatalf("UpdateFriend: %v", err)
		}
		if err := s.MarkFriendSeen(id, seen.Add(time.Minute)); err != nil {
			t.Fatalf("MarkFriendSeen: %v", err)
		}
	}
	friend, err := s.GetDevice("friend")
	if err != nil || friend.Name != "after" || !friend.LastSeen.Equal(seen.Add(time.Minute)) {
		t.Errorf("friend = %+v, %v", friend, err)
	}
	stranger, err := s.GetDevice("stranger")
	if err != nil || stranger.Name != "before" || stranger.Trusted || !stranger.LastSeen.IsZero() {
		t.Errorf("stranger = %+v, %v, want no change", stranger, err)
	}
	if _, err := s.GetDevice("removed"); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetDevice(removed) = %v, want ErrNotFound", err)
	}
}
