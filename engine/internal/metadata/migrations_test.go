package metadata

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TheGuyDangerous/Syncy/engine/internal/core"
)

func TestMigrationsAreNumberedWithoutGaps(t *testing.T) {
	names, err := migrationNames()
	if err != nil || len(names) == 0 {
		t.Fatalf("migrations = %v, %v", names, err)
	}
	for i, name := range names {
		if want := fmt.Sprintf("migrations/%03d_", i+1); !strings.HasPrefix(name, want) {
			t.Errorf("%s should start with %s", name, want)
		}
	}
}

func TestOldDatabaseKeepsItsFoldersAndDevices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "meta.db")
	names, _ := migrationNames()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s.exec(t, `DROP TABLE agreed; DROP TABLE devices; DROP TABLE folders; DROP TABLE queue;
		DROP TABLE friend_requests; DROP TABLE settings; DROP TABLE history; PRAGMA user_version = 0`)
	if err := s.migrateWith(names[:4]); err != nil {
		t.Fatal(err)
	}
	s.exec(t, `INSERT INTO devices (id, name, trusted, endpoints) VALUES ('d', 'laptop', 1, '["1.2.3.4:5"]');
		INSERT INTO folders (id, label, path, direction) VALUES ('f', 'Photos', '/photos', 'sendonly');
		INSERT INTO synced (folder_id, path, hash) VALUES ('f', 'a.txt', 'aa')`)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		s, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if v, err := s.schemaVersion(); err != nil || v != len(names) {
			t.Errorf("version = %d, %v, want %d", v, err, len(names))
		}
		f, err := s.GetFolder("f")
		if err != nil || f.Label != "Photos" || f.Path != "/photos" || f.Direction != core.SendOnly {
			t.Errorf("folder = %+v, %v", f, err)
		}
		d, err := s.GetDevice("d")
		if err != nil || d.Name != "laptop" || !d.Trusted || len(d.Endpoints) != 1 {
			t.Errorf("device = %+v, %v", d, err)
		}
		if agreed, err := s.Agreed("f", "d"); err != nil || len(agreed) != 0 {
			t.Errorf("agreed = %v, %v, want nothing", agreed, err)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func (s *Store) exec(t *testing.T, statements string) {
	t.Helper()
	if _, err := s.db.Exec(statements); err != nil {
		t.Fatal(err)
	}
}
