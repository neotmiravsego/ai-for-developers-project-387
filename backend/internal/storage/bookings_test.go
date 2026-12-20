package storage_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

func openBookingStore(t *testing.T) (*sql.DB, *storage.MeetingTypeStore, *storage.BookingStore) {
	t.Helper()
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "bookings.db"))
	if err != nil {
		t.Fatalf("open SQLite: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close SQLite: %v", err)
		}
	})
	return db, storage.NewMeetingTypeStore(db), storage.NewBookingStore(db)
}

func insertMeetingType(t *testing.T, store *storage.MeetingTypeStore, id string) {
	t.Helper()
	err := store.CreateMeetingType(context.Background(), domain.MeetingType{
		ID:              id,
		Name:            "Тип " + id,
		Description:     "",
		DurationMinutes: 30,
		CreatedAt:       time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create meeting type %s: %v", id, err)
	}
}

func TestBookingStoreSchemaConstraintsIndexesAndForeignKeys(t *testing.T) {
	db, _, _ := openBookingStore(t)
	insertMeetingType(t, storage.NewMeetingTypeStore(db), "intro")

	for _, test := range []struct {
		name  string
		query string
	}{
		{name: "null id", query: `INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES (NULL, 'intro', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z')`},
		{name: "null meeting type", query: `INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES ('b1', NULL, '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z')`},
		{name: "null start", query: `INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES ('b1', 'intro', NULL, '2026-12-14T10:30:00Z')`},
		{name: "null end", query: `INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES ('b1', 'intro', '2026-12-14T10:00:00Z', NULL)`},
		{name: "equal boundaries", query: `INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES ('b1', 'intro', '2026-12-14T10:00:00Z', '2026-12-14T10:00:00Z')`},
		{name: "end before start", query: `INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES ('b1', 'intro', '2026-12-14T10:30:00Z', '2026-12-14T10:00:00Z')`},
		{name: "unknown meeting type", query: `INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES ('b1', 'missing', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z')`},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := db.Exec(test.query); err == nil {
				t.Errorf("query unexpectedly succeeded: %s", test.query)
			}
		})
	}

	var foreignKeys int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
		t.Fatalf("read foreign_keys pragma: %v", err)
	}
	if foreignKeys != 1 {
		t.Errorf("PRAGMA foreign_keys = %d, want 1", foreignKeys)
	}

	indexes := map[string][]string{}
	rows, err := db.Query("PRAGMA index_list(bookings)")
	if err != nil {
		t.Fatalf("list booking indexes: %v", err)
	}
	var indexNames []string
	for rows.Next() {
		var seq, unique, partial int
		var name, origin string
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			t.Fatalf("scan index list: %v", err)
		}
		if strings.HasPrefix(name, "sqlite_autoindex") {
			continue
		}
		indexNames = append(indexNames, name)
	}
	if err := rows.Close(); err != nil {
		t.Fatalf("close index list: %v", err)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate index list: %v", err)
	}
	for _, name := range indexNames {
		infoRows, err := db.Query("PRAGMA index_info('" + name + "')")
		if err != nil {
			t.Fatalf("index info %s: %v", name, err)
		}
		var columns []string
		for infoRows.Next() {
			var seqno, cid int
			var column string
			if err := infoRows.Scan(&seqno, &cid, &column); err != nil {
				t.Fatalf("scan index info %s: %v", name, err)
			}
			columns = append(columns, column)
		}
		if err := infoRows.Close(); err != nil {
			t.Fatalf("close index info %s: %v", name, err)
		}
		indexes[name] = columns
	}
	wantIndexes := [][]string{{"start_at", "end_at"}, {"end_at", "start_at"}}
	for _, want := range wantIndexes {
		found := false
		for _, columns := range indexes {
			if reflect.DeepEqual(columns, want) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing composite booking index on %v; got %v", want, indexes)
		}
	}
}

func TestBookingStoreReadsOccupancyInOneWindowQueryWithHalfOpenBoundaries(t *testing.T) {
	db, meetingTypes, bookingStore := openBookingStore(t)
	insertMeetingType(t, meetingTypes, "intro")
	insertMeetingType(t, meetingTypes, "deep-dive")

	insertBooking := func(id string, meetingTypeID string, start string, end string) {
		t.Helper()
		if _, err := db.Exec(
			`INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES (?, ?, ?, ?)`,
			id, meetingTypeID, start, end,
		); err != nil {
			t.Fatalf("insert booking %s: %v", id, err)
		}
	}
	insertBooking("before", "intro", "2026-12-14T08:00:00Z", "2026-12-14T09:00:00Z")
	insertBooking("touch-start", "intro", "2026-12-14T09:00:00Z", "2026-12-14T10:00:00Z")
	insertBooking("inside", "intro", "2026-12-14T11:00:00Z", "2026-12-14T12:00:00Z")
	insertBooking("spanning", "deep-dive", "2026-12-14T09:30:00Z", "2026-12-14T10:30:00Z")
	insertBooking("touch-end", "intro", "2026-12-14T14:00:00Z", "2026-12-14T15:00:00Z")
	insertBooking("after", "intro", "2026-12-14T15:00:00Z", "2026-12-14T16:00:00Z")

	windowStart := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	windowEnd := time.Date(2026, 12, 14, 14, 0, 0, 0, time.UTC)
	intervals, err := bookingStore.ListBookingsInWindow(context.Background(), windowStart, windowEnd)
	if err != nil {
		t.Fatalf("list bookings: %v", err)
	}
	if intervals == nil {
		t.Fatalf("intervals = nil, want non-nil slice")
	}
	if len(intervals) != 2 {
		t.Fatalf("intervals = %v, want spanning and inside only", intervals)
	}
	if assertInterval(t, intervals[0], "2026-12-14T09:30:00Z", "2026-12-14T10:30:00Z") == false {
		t.Errorf("first interval = %v", intervals[0])
	}
	if assertInterval(t, intervals[1], "2026-12-14T11:00:00Z", "2026-12-14T12:00:00Z") == false {
		t.Errorf("second interval = %v", intervals[1])
	}
	starts := []time.Time{intervals[0].Start, intervals[1].Start}
	if !sort.SliceIsSorted(starts, func(first, second int) bool { return starts[first].Before(starts[second]) }) {
		t.Errorf("intervals are not sorted by start: %v", intervals)
	}
}

func assertInterval(t *testing.T, interval domain.BookingInterval, wantStart string, wantEnd string) bool {
	t.Helper()
	start, err := time.Parse(time.RFC3339, wantStart)
	if err != nil {
		t.Fatalf("parse start: %v", err)
	}
	end, err := time.Parse(time.RFC3339, wantEnd)
	if err != nil {
		t.Fatalf("parse end: %v", err)
	}
	if !interval.Start.Equal(start) || !interval.End.Equal(end) {
		t.Errorf("interval = %s..%s, want %s..%s", interval.Start, interval.End, wantStart, wantEnd)
		return false
	}
	return true
}

func TestBookingStoreReturnsEmptySliceForNoOccupancy(t *testing.T) {
	_, _, bookingStore := openBookingStore(t)
	intervals, err := bookingStore.ListBookingsInWindow(
		context.Background(),
		time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 14, 14, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("list bookings: %v", err)
	}
	if intervals == nil || len(intervals) != 0 {
		t.Errorf("intervals = %#v, want non-nil empty slice", intervals)
	}
}

func TestMeetingTypeStoreGetMeetingType(t *testing.T) {
	_, store := openCatalog(t)
	created := meetingTypeForCreate("intro")
	if err := store.CreateMeetingType(context.Background(), created); err != nil {
		t.Fatalf("create meeting type: %v", err)
	}

	found, ok, err := store.GetMeetingType(context.Background(), "intro")
	if err != nil || !ok {
		t.Fatalf("get meeting type = ok %v err %v, want found", ok, err)
	}
	if found.ID != created.ID || found.Name != created.Name || found.Description != created.Description || found.DurationMinutes != created.DurationMinutes || !found.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("found = %#v, want %#v", found, created)
	}

	_, ok, err = store.GetMeetingType(context.Background(), "missing")
	if err != nil || ok {
		t.Errorf("missing meeting type = ok %v err %v, want not found without error", ok, err)
	}
}
