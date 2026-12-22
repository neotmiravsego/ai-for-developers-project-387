package storage_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func TestListPastBookingsPagesAcrossEqualStarts(t *testing.T) {
	db, types, bookings := openBookingStore(t)
	insertMeetingType(t, types, "intro")
	// Equal starts are legal in SQLite and exercise the cursor tie-breaker.
	if _, err := db.Exec(`INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES
		('a', 'intro', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z'),
		('c', 'intro', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z'),
		('b', 'intro', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z'),
		('z', 'intro', '2026-12-14T08:00:00Z', '2026-12-14T08:30:00Z'),
		('ongoing', 'intro', '2026-12-14T10:15:00Z', '2026-12-14T10:45:00Z'),
		('future', 'intro', '2026-12-14T11:00:00Z', '2026-12-14T11:30:00Z')`); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	now := time.Date(2026, 12, 14, 10, 30, 0, 0, time.UTC)
	var cursor *domain.BookingCursor
	for i, want := range [][]string{{"c", "b"}, {"a", "z"}, {}} {
		items, next, err := bookings.ListPastBookings(ctx, now, 2, cursor)
		if err != nil {
			t.Fatalf("page %d: %v", i, err)
		}
		ids := make([]string, 0, len(items))
		for _, item := range items {
			ids = append(ids, item.ID)
			if item.MeetingType.Name != "Тип intro" || !item.IsPast(now) {
				t.Errorf("unexpected booking: %+v", item)
			}
		}
		if !reflect.DeepEqual(ids, want) {
			t.Fatalf("page %d: IDs %v, want %v", i, ids, want)
		}
		switch {
		case i == 0:
			if next == nil || next.ID != "b" || !next.Start.Equal(time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)) {
				t.Fatalf("first page continuation = %+v, want key of b", next)
			}
			cursor = next
		case next != nil:
			t.Fatalf("page %d: unexpected continuation %+v", i, next)
		case i == 1:
			cursor = &domain.BookingCursor{Start: items[1].Start, ID: "z"}
		}
	}
}
