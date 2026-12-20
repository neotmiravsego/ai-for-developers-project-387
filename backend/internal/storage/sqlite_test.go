package storage_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

func openCatalog(t *testing.T) (*sql.DB, *storage.MeetingTypeStore) {
	t.Helper()
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatalf("open SQLite: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close SQLite: %v", err)
		}
	})
	return db, storage.NewMeetingTypeStore(db)
}

func TestMeetingTypeStoreEmptyAndOrderedCatalog(t *testing.T) {
	db, store := openCatalog(t)

	items, err := store.ListMeetingTypes(context.Background())
	if err != nil {
		t.Fatalf("list empty catalog: %v", err)
	}
	if items == nil || len(items) != 0 {
		t.Fatalf("empty items = %#v, want non-nil empty slice", items)
	}

	inserts := []struct {
		id        string
		name      string
		createdAt string
	}{
		{id: "z-last", name: "Поздняя", createdAt: "2026-01-02T10:00:00Z"},
		{id: "b-second", name: "Вторая", createdAt: "2026-01-01T10:00:00Z"},
		{id: "a-first", name: "Первая", createdAt: "2026-01-01T10:00:00Z"},
	}
	for _, item := range inserts {
		if _, err := db.Exec(
			`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES (?, ?, '', 30, ?)`,
			item.id,
			item.name,
			item.createdAt,
		); err != nil {
			t.Fatalf("insert %s: %v", item.id, err)
		}
	}

	items, err = store.ListMeetingTypes(context.Background())
	if err != nil {
		t.Fatalf("list filled catalog: %v", err)
	}
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	if want := []string{"a-first", "b-second", "z-last"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	if items[0].Name != "Первая" || items[0].Description != "" || items[0].DurationMinutes != 30 {
		t.Errorf("first item = %#v, want stored public fields", items[0])
	}
}

func TestMeetingTypeSchemaConstraintsAndConnectionPragmas(t *testing.T) {
	db, _ := openCatalog(t)

	for _, query := range []string{
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('fractional', 'Fractional', '', 30.5, '2026-01-01T10:00:00Z')`,
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('short', 'Short', '', 14, '2026-01-01T10:00:00Z')`,
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('null-description', 'Null', NULL, 30, '2026-01-01T10:00:00Z')`,
	} {
		if _, err := db.Exec(query); err == nil {
			t.Errorf("query unexpectedly succeeded: %s", query)
		}
	}

	for name, want := range map[string]int{"foreign_keys": 1, "busy_timeout": 5000} {
		var got int
		if err := db.QueryRow("PRAGMA " + name).Scan(&got); err != nil {
			t.Fatalf("read PRAGMA %s: %v", name, err)
		}
		if got != want {
			t.Errorf("PRAGMA %s = %d, want %d", name, got, want)
		}
	}

	var journalMode string
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatalf("read journal_mode: %v", err)
	}
	if journalMode != "delete" {
		t.Errorf("journal_mode = %q, want delete", journalMode)
	}
}

func TestReopenProtectsLegacyCatalogFromFractionalDurations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "calendar.db")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = legacy.Close() }()
	if _, err := legacy.Exec(`CREATE TABLE meeting_types (
		id TEXT PRIMARY KEY NOT NULL, name TEXT NOT NULL, description TEXT NOT NULL,
		duration_minutes INTEGER NOT NULL CHECK (duration_minutes BETWEEN 15 AND 480 AND duration_minutes % 15 = 0),
		created_at TEXT NOT NULL
	);
	INSERT INTO meeting_types VALUES ('keep','Keep','',30,'2026-01-01T10:00:00Z');`); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	db := openBookingDB(t, path)
	for _, query := range []string{
		`INSERT INTO meeting_types VALUES ('new','New','',30.5,'2026-01-01T10:00:00Z')`,
		`UPDATE meeting_types SET duration_minutes = 30.5 WHERE id = 'keep'`,
	} {
		if _, err := db.Exec(query); err == nil {
			t.Errorf("legacy catalog accepted a fractional duration: %s", query)
		}
	}
}
