package metadata

import (
	"database/sql"
	"errors"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

func (s *Store) Agreed(folderID string, device core.DeviceID) (map[string]core.Agreed, error) {
	rows, err := s.db.Query(
		`SELECT path, hash, time_here, time_there FROM agreed WHERE folder_id = ? AND device_id = ?`,
		folderID, string(device),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]core.Agreed)
	for rows.Next() {
		var path, hash string
		var a core.Agreed
		if err := rows.Scan(&path, &hash, &a.TimeHere, &a.TimeThere); err != nil {
			return nil, err
		}
		if a.Hash, err = hashing.Parse(hash); err != nil {
			return nil, err
		}
		out[path] = a
	}
	return out, rows.Err()
}

func (s *Store) SaveAgreed(folder core.Folder, device core.DeviceID, agreed map[string]core.Agreed) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var path string
	err = tx.QueryRow(`SELECT path FROM folders WHERE id = ?`, folder.ID).Scan(&path)
	if errors.Is(err, sql.ErrNoRows) || err == nil && path != folder.Path {
		return nil
	}
	if err != nil {
		return err
	}
	stmt, err := tx.Prepare(
		`INSERT OR REPLACE INTO agreed (folder_id, device_id, path, hash, time_here, time_there)
		 VALUES (?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for path, a := range agreed {
		if _, err := stmt.Exec(folder.ID, string(device), path, a.Hash.String(), a.TimeHere, a.TimeThere); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) ForgetAgreed(folderID string) error {
	_, err := s.db.Exec(`DELETE FROM agreed WHERE folder_id = ?`, folderID)
	return err
}
