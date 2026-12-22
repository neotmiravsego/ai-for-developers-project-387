package storage_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

func TestListUpcomingBookingsSelectsAndOrdersFixtures(t *testing.T) {
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "upcoming.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	seedBookingTypes(t, db)
	// Equal starts are permitted by SQLite; use fixtures to exercise the ID tie-breaker.
	if _, err := db.Exec(`INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES
		('first-by-id-only', 'short', '2026-12-14T11:00:00Z', '2026-12-14T11:30:00Z'),
		('z-tie', 'short', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z'),
		('b-tie', 'other', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z'),
		('ended-at-cutoff', 'short', '2026-12-14T09:30:00Z', '2026-12-14T10:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	store := storage.NewBookingStore(db)
	items, err := store.ListUpcomingBookings(context.Background(), bookingTime(10, 0).Add(time.Nanosecond))
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	if want := []string{"b-tie", "z-tie", "first-by-id-only"}; !slices.Equal(ids, want) {
		t.Fatalf("got IDs %v, want %v", ids, want)
	}
}

func TestListUpcomingBookingsReturnsTopicOfTheBookedRecord(t *testing.T) {
	db, _, store := openBookingStore(t)
	seedBookingTypes(t, db)
	ctx := context.Background()
	const topic = "Обсуждение стратегии тестирования нового API"
	withTopic, err := store.CreateBooking(ctx, "short", bookingTime(10, 0), topic, bookingSchedule, bookingClock)
	if err != nil {
		t.Fatal(err)
	}
	withoutTopic, err := store.CreateBooking(ctx, "short", bookingTime(11, 0), "", bookingSchedule, bookingClock)
	if err != nil {
		t.Fatal(err)
	}
	items, err := store.ListUpcomingBookings(ctx, bookingTime(9, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("upcoming bookings = %d, want 2", len(items))
	}
	if items[0].ID != withTopic.ID || items[1].ID != withoutTopic.ID {
		t.Fatalf("upcoming order = %q, %q; want %q then %q", items[0].ID, items[1].ID, withTopic.ID, withoutTopic.ID)
	}
	if items[0].Topic != topic {
		t.Errorf("topic of booking %q = %q, want %q", items[0].ID, items[0].Topic, topic)
	}
	if items[1].Topic != "" {
		t.Errorf("topic of booking %q = %q, want none", items[1].ID, items[1].Topic)
	}
}

func TestListUpcomingBookingsReadsLegacyRowWithoutTopicAfterMigration(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy-upcoming.db")
	legacy, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	// A database written before the topic existed: no topic column at all.
	if _, err := legacy.Exec(`CREATE TABLE meeting_types (
		id TEXT PRIMARY KEY NOT NULL, name TEXT NOT NULL, description TEXT NOT NULL,
		duration_minutes INTEGER NOT NULL, created_at TEXT NOT NULL
	);
	INSERT INTO meeting_types VALUES ('short', 'Short', '', 30, '2026-12-13T00:00:00Z');
	CREATE TABLE bookings (
		id TEXT PRIMARY KEY NOT NULL, meeting_type_id TEXT NOT NULL REFERENCES meeting_types(id),
		start_at TEXT NOT NULL, end_at TEXT NOT NULL, CHECK (end_at > start_at)
	);
	INSERT INTO bookings VALUES ('legacy', 'short', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z');`); err != nil {
		t.Fatal(err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}

	migrated, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = migrated.Close() })
	store := storage.NewBookingStore(migrated)
	created, err := store.CreateBooking(ctx, "short", bookingTime(11, 0), "Новая тема", bookingSchedule, bookingClock)
	if err != nil {
		t.Fatalf("book on migrated database: %v", err)
	}
	items, err := store.ListUpcomingBookings(ctx, bookingTime(9, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("upcoming bookings = %d, want legacy and new", len(items))
	}
	if items[0].ID != "legacy" || items[0].Topic != "" {
		t.Errorf("legacy booking = id %q topic %q; want the unchanged row without topic", items[0].ID, items[0].Topic)
	}
	if items[1].ID != created.ID || items[1].Topic != "Новая тема" {
		t.Errorf("new booking = id %q topic %q; want %q with the saved topic", items[1].ID, items[1].Topic, "Новая тема")
	}
}

func TestListUpcomingBookingsKeepsTopicAfterReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "reopen-upcoming.db")
	first, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	seedBookingTypes(t, first)
	const topic = "Обсуждение стратегии тестирования нового API"
	created, err := storage.NewBookingStore(first).CreateBooking(ctx, "short", bookingTime(10, 0), topic, bookingSchedule, bookingClock)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	items, err := storage.NewBookingStore(reopened).ListUpcomingBookings(ctx, bookingTime(9, 0))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != created.ID {
		t.Fatalf("upcoming bookings after reopen = %v, want the saved booking %q", items, created.ID)
	}
	if items[0].Topic != topic {
		t.Errorf("topic after reopen = %q, want %q", items[0].Topic, topic)
	}
}
