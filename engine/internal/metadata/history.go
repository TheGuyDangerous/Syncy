package metadata

import (
	"time"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

type HistoryKind string

const (
	HistorySync     HistoryKind = "sync"
	HistoryReceived HistoryKind = "received"
	HistoryConflict HistoryKind = "conflict"
	HistoryRestored HistoryKind = "restored"
	HistoryError    HistoryKind = "error"
)

type HistoryEntry struct {
	ID       int64         `json:"id"`
	Time     time.Time     `json:"time"`
	Kind     HistoryKind   `json:"kind"`
	FolderID string        `json:"folder_id,omitempty"`
	Folder   string        `json:"folder,omitempty"`
	DeviceID core.DeviceID `json:"device_id,omitempty"`
	Device   string        `json:"device,omitempty"`
	Path     string        `json:"path,omitempty"`
	Files    int           `json:"files,omitempty"`
	Error    string        `json:"error,omitempty"`
}

type HistoryLimit struct {
	Entries int
	Age     time.Duration
}

func (s *Store) AddHistory(entries []HistoryEntry, limit HistoryLimit) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare(
		`INSERT INTO history (time, kind, folder_id, folder, device_id, device, path, files, error)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, e := range entries {
		if _, err := stmt.Exec(
			unixOrZero(e.Time), e.Kind, e.FolderID, e.Folder, string(e.DeviceID), e.Device, e.Path, e.Files, e.Error,
		); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(
		`DELETE FROM history WHERE time < ? OR id <= (SELECT MAX(id) FROM history) - ?`,
		time.Now().Add(-limit.Age).Unix(), limit.Entries,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) History(kind HistoryKind, before int64, limit int) ([]HistoryEntry, error) {
	rows, err := s.db.Query(
		`SELECT id, time, kind, folder_id, folder, device_id, device, path, files, error FROM history
		 WHERE (?1 = '' OR kind = ?1) AND (?2 = 0 OR id < ?2) ORDER BY id DESC LIMIT ?3`,
		kind, before, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := []HistoryEntry{}
	for rows.Next() {
		var e HistoryEntry
		var at int64
		if err := rows.Scan(
			&e.ID, &at, &e.Kind, &e.FolderID, &e.Folder, &e.DeviceID, &e.Device, &e.Path, &e.Files, &e.Error,
		); err != nil {
			return nil, err
		}
		e.Time = timeFromUnix(at)
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
