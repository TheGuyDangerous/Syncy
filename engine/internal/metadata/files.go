package metadata

import (
	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
	"github.com/TheGuyDangerous/Syncy/engine/internal/hashing"
)

func (s *Store) Files(folder core.Folder) (map[string]core.KnownFile, error) {
	rows, err := s.db.Query(
		`SELECT f.path, f.size, f.modified, f.changed, f.hash, f.blocks
		 FROM files f JOIN folders ON folders.id = f.folder_id
		 WHERE folders.id = ? AND folders.path = ?`,
		folder.ID, folder.Path,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]core.KnownFile)
	for rows.Next() {
		var path, hash string
		var blocks []byte
		var f core.KnownFile
		if err := rows.Scan(&path, &f.Size, &f.Modified, &f.Changed, &hash, &blocks); err != nil {
			return nil, err
		}
		if f.Hash, err = hashing.Parse(hash); err != nil {
			continue
		}
		if f.Blocks, err = unpackBlocks(blocks, f.Size); err != nil {
			continue
		}
		out[path] = f
	}
	return out, rows.Err()
}

func (s *Store) SaveFiles(folder core.Folder, read map[string]core.KnownFile) error {
	return s.changeFiles(folder,
		`INSERT OR REPLACE INTO files (folder_id, path, size, modified, changed, hash, blocks)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		func(change func(...any) error) error {
			for path, f := range read {
				err := change(folder.ID, path, f.Size, f.Modified, f.Changed, f.Hash.String(), packBlocks(f.Blocks))
				if err != nil {
					return err
				}
			}
			return nil
		})
}

func (s *Store) ForgetFiles(folder core.Folder, paths []string) error {
	return s.changeFiles(folder, `DELETE FROM files WHERE folder_id = ? AND path = ?`,
		func(change func(...any) error) error {
			for _, path := range paths {
				if err := change(folder.ID, path); err != nil {
					return err
				}
			}
			return nil
		})
}

func (s *Store) changeFiles(folder core.Folder, statement string, all func(change func(...any) error) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if known, err := knows(tx, folder); err != nil || !known {
		return err
	}
	stmt, err := tx.Prepare(statement)
	if err != nil {
		return err
	}
	defer stmt.Close()
	err = all(func(args ...any) error {
		_, err := stmt.Exec(args...)
		return err
	})
	if err != nil {
		return err
	}
	return tx.Commit()
}
