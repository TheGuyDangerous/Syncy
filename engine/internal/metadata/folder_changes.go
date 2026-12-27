package metadata

func (s *Store) FoldersChanged() <-chan struct{} { return s.foldersChanged }

func (s *Store) folderChanged(err error) error {
	if err == nil {
		select {
		case s.foldersChanged <- struct{}{}:
		default:
		}
	}
	return err
}
