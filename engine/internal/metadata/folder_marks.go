package metadata

import "github.com/TheGuyDangerous/Syncy/engine/internal/core"

func (s *Store) FolderMark(id string) (mark string, err error) {
	err = s.db.QueryRow(`SELECT mark FROM folders WHERE id = ?`, id).Scan(&mark)
	return mark, err
}

func (s *Store) SetFolderMark(f core.Folder, mark string) error {
	_, err := s.db.Exec(`UPDATE folders SET mark = ? WHERE id = ? AND path = ?`, mark, f.ID, f.Path)
	return err
}
