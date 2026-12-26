package metadata

import (
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func (s *Store) MarkFriendSeen(id core.DeviceID, at time.Time) error {
	_, err := s.db.Exec(
		`UPDATE devices SET last_seen = ? WHERE id = ? AND trusted = 1`,
		unixOrZero(at), string(id),
	)
	return err
}

func (s *Store) UpdateFriend(d core.Device) error {
	_, err := s.db.Exec(
		`UPDATE devices SET name = ?, endpoints = ?, last_seen = ? WHERE id = ? AND trusted = 1`,
		d.Name, listToJSON(d.Endpoints), unixOrZero(d.LastSeen), string(d.ID),
	)
	return err
}
