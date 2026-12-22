package storage_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

func TestCreateBookingPersistsTopic(t *testing.T) {
	db, _, store := openBookingStore(t)
	seedBookingTypes(t, db)
	const topic = "Обсуждение стратегии тестирования нового API"
	booking, err := store.CreateBooking(context.Background(), "short", bookingTime(10, 0), topic, bookingSchedule, bookingClock)
	if err != nil {
		t.Fatal(err)
	}
	if booking.Topic != topic {
		t.Errorf("returned topic = %q, want %q", booking.Topic, topic)
	}
	// The owner-facing read that returns the topic is covered by the
	// upcoming-booking tests; this guard keeps the stored row itself in check.
	var stored string
	if err := db.QueryRow("SELECT topic FROM bookings WHERE id = ?", booking.ID).Scan(&stored); err != nil {
		t.Fatalf("read stored topic: %v", err)
	}
	if stored != topic {
		t.Errorf("stored topic = %q, want %q", stored, topic)
	}
}

func TestCreateBookingWithoutTopicWorksAsBefore(t *testing.T) {
	db, _, store := openBookingStore(t)
	seedBookingTypes(t, db)
	booking, err := store.CreateBooking(context.Background(), "short", bookingTime(10, 0), "", bookingSchedule, bookingClock)
	if err != nil {
		t.Fatal(err)
	}
	if booking.Topic != "" {
		t.Errorf("returned topic = %q, want none", booking.Topic)
	}
	var stored string
	if err := db.QueryRow("SELECT topic FROM bookings WHERE id = ?", booking.ID).Scan(&stored); err != nil {
		t.Fatalf("read stored topic: %v", err)
	}
	if stored != "" {
		t.Errorf("stored topic = %q, want none", stored)
	}
}

func TestCreateBookingSlotTakenSavesNoSecondTopic(t *testing.T) {
	db, _, store := openBookingStore(t)
	seedBookingTypes(t, db)
	ctx := context.Background()
	const firstTopic = "Обсуждение бюджета"
	first, err := store.CreateBooking(ctx, "long", bookingTime(10, 0), firstTopic, bookingSchedule, bookingClock)
	if err != nil {
		t.Fatal(err)
	}
	const rejectedTopic = "Опоздавший вопрос"
	second, err := store.CreateBooking(ctx, "short", bookingTime(10, 30), rejectedTopic, bookingSchedule, bookingClock)
	if !errors.Is(err, domain.ErrSlotTaken) {
		t.Fatalf("want SlotTaken, got %v", err)
	}
	if second.ID != "" || second.Topic != "" {
		t.Errorf("conflicted booking = %+v, want zero value", second)
	}
	assertBookingCount(t, store, 1)
	var stored string
	if err := db.QueryRow("SELECT topic FROM bookings WHERE id = ?", first.ID).Scan(&stored); err != nil {
		t.Fatalf("read stored topic: %v", err)
	}
	if stored != firstTopic {
		t.Errorf("first booking topic = %q, want %q", stored, firstTopic)
	}
	var rejectedRows int
	if err := db.QueryRow("SELECT COUNT(*) FROM bookings WHERE topic = ?", rejectedTopic).Scan(&rejectedRows); err != nil {
		t.Fatalf("count rejected topics: %v", err)
	}
	if rejectedRows != 0 {
		t.Errorf("rejected topic saved in %d rows, want none", rejectedRows)
	}
}

func TestOpenSQLiteMigratesLegacyBookingsAndReopensSafely(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "calendar.db")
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
	var id, start, end, legacyTopic string
	if err := migrated.QueryRow(`SELECT id, start_at, end_at, topic FROM bookings WHERE id = 'legacy'`).Scan(&id, &start, &end, &legacyTopic); err != nil {
		t.Fatalf("read legacy booking after migration: %v", err)
	}
	if id != "legacy" || start != "2026-12-14T10:00:00Z" || end != "2026-12-14T10:30:00Z" || legacyTopic != "" {
		t.Fatalf("legacy row = %q, %q, %q, topic %q; want the unchanged booking without topic", id, start, end, legacyTopic)
	}

	store := storage.NewBookingStore(migrated)
	created, err := store.CreateBooking(ctx, "short", bookingTime(11, 0), "Новая тема", bookingSchedule, bookingClock)
	if err != nil {
		t.Fatalf("book on migrated database: %v", err)
	}
	var createdTopic string
	if err := migrated.QueryRow("SELECT topic FROM bookings WHERE id = ?", created.ID).Scan(&createdTopic); err != nil {
		t.Fatalf("read new booking topic: %v", err)
	}
	if createdTopic != "Новая тема" {
		t.Errorf("new booking topic = %q, want %q", createdTopic, "Новая тема")
	}

	if err := migrated.Close(); err != nil {
		t.Fatal(err)
	}
	reopened := openBookingDB(t, path)
	var legacyAfterReopen, createdAfterReopen string
	if err := reopened.QueryRow(`SELECT topic FROM bookings WHERE id = 'legacy'`).Scan(&legacyAfterReopen); err != nil {
		t.Fatalf("read legacy topic after reopen: %v", err)
	}
	if err := reopened.QueryRow("SELECT topic FROM bookings WHERE id = ?", created.ID).Scan(&createdAfterReopen); err != nil {
		t.Fatalf("read new topic after reopen: %v", err)
	}
	if legacyAfterReopen != "" || createdAfterReopen != "Новая тема" {
		t.Errorf("topics after reopen = %q and %q, want no topic and the saved one", legacyAfterReopen, createdAfterReopen)
	}
}
