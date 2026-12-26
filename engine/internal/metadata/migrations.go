package metadata

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func migrationNames() ([]string, error) {
	return fs.Glob(migrationFiles, "migrations/*.sql")
}

func (s *Store) migrate() error {
	names, err := migrationNames()
	if err != nil {
		return err
	}
	return s.migrateWith(names)
}

func (s *Store) migrateWith(names []string) error {
	version, err := s.schemaVersion()
	if err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	for i := version; i < len(names); i++ {
		if err := s.applyMigration(names[i], i+1); err != nil {
			return fmt.Errorf("apply %s: %w", names[i], err)
		}
	}
	return nil
}

func (s *Store) applyMigration(name string, version int) error {
	statements, err := migrationFiles.ReadFile(name)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(string(statements)); err != nil {
		return err
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
		return err
	}
	return tx.Commit()
}
