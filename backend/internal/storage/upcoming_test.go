package storage_test

import (
	"context"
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
