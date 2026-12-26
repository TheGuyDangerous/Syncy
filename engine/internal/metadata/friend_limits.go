package metadata

import (
	"errors"
	"time"
)

const MaxFriendRequests = 50

var ErrTooManyRequests = errors.New("metadata: too many friend requests are waiting")

func (s *Store) RemoveFriendRequestsBefore(t time.Time) error {
	_, err := s.db.Exec(`DELETE FROM friend_requests WHERE created_at < ?`, t.Unix())
	return err
}
