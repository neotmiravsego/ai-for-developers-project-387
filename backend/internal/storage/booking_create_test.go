package storage_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

var bookingSchedule = domain.Schedule{
	Timezone: time.UTC, WorkStartMinutes: 9 * 60, WorkEndMinutes: 18 * 60,
	WorkDays: map[time.Weekday]bool{time.Monday: true},
}

func bookingTime(hour, minute int) time.Time {
	return time.Date(2026, 12, 14, hour, minute, 0, 0, time.UTC)
}

func bookingClock() time.Time { return bookingTime(0, 0).Add(-time.Hour) }

func seedBookingTypes(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, item := range []domain.MeetingType{
		{ID: "long", Name: "Long", DurationMinutes: 60, CreatedAt: bookingClock()},
		{ID: "short", Name: "Short", DurationMinutes: 30, CreatedAt: bookingClock()},
		{ID: "other", Name: "Other", DurationMinutes: 30, CreatedAt: bookingClock()},
	} {
		if err := storage.NewMeetingTypeStore(db).CreateMeetingType(context.Background(), item); err != nil {
			t.Fatal(err)
		}
	}
}

func assertBookingCount(t *testing.T, bookings *storage.BookingStore, want int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	intervals, err := bookings.ListBookingsInWindow(ctx, bookingTime(9, 0), bookingTime(18, 0))
	if err != nil || len(intervals) != want {
		t.Fatalf("stored intervals = %v, %v; want %d bookings", intervals, err, want)
	}
}

func TestCreateBookingRejectsCrossTypeOverlap(t *testing.T) {
	db, _, bookings := openBookingStore(t)
	seedBookingTypes(t, db)
	ctx := context.Background()
	if _, err := bookings.CreateBooking(ctx, "long", bookingTime(10, 0), "", bookingSchedule, bookingClock); err != nil {
		t.Fatal(err)
	}
	if booking, err := bookings.CreateBooking(ctx, "short", bookingTime(10, 30), "", bookingSchedule, bookingClock); !errors.Is(err, domain.ErrSlotTaken) {
		t.Errorf("10:30–11:00 of another type vs 10:00–11:00: booking id=%q, err=%v; want SlotTaken", booking.ID, err)
	}
	assertBookingCount(t, bookings, 1)
}

func TestCreateBookingConcurrentSameSlot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "concurrent.db")
	first := openBookingDB(t, path)
	second := openBookingDB(t, path)
	seedBookingTypes(t, first)
	stores := []*storage.BookingStore{storage.NewBookingStore(first), storage.NewBookingStore(second)}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	const workers = 12
	var ready sync.WaitGroup
	ready.Add(workers)
	start := make(chan struct{})
	results := make(chan error, workers)
	for i := range workers {
		go func() {
			ready.Done()
			<-start
			_, err := stores[i%len(stores)].CreateBooking(ctx, "short", bookingTime(10, 0), "", bookingSchedule, bookingClock)
			results <- err
		}()
	}
	ready.Wait()
	close(start)
	successes, conflicts := 0, 0
	for range workers {
		select {
		case err := <-results:
			switch {
			case err == nil:
				successes++
			case errors.Is(err, domain.ErrSlotTaken):
				conflicts++
			default:
				t.Errorf("unexpected booking error: %v", err)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if successes != 1 || conflicts != workers-1 {
		t.Errorf("accepted %d same-slot bookings, %d SlotTaken; want 1 and %d", successes, conflicts, workers-1)
	}
	assertBookingCount(t, stores[0], 1)
}

func openBookingDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	return db
}

func TestCreateBookingCrossTypeIntervalBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, first, second       string
		firstMinute, secondMinute int
		conflict                  bool
	}{
		{"existing overlaps left", "long", "short", 0, 45, true},
		{"existing overlaps right", "short", "long", 45, 0, true},
		{"candidate overlaps left", "long", "short", 15, 0, true},
		{"candidate overlaps right", "short", "long", 0, 15, true},
		{"strictly inside", "long", "short", 0, 15, true},
		{"strictly contains", "short", "long", 15, 0, true},
		{"identical interval", "short", "other", 0, 0, true},
		{"adjacent", "short", "other", 0, 30, false},
		{"adjacent reversed", "short", "other", 30, 0, false},
		{"separated", "short", "other", 0, 45, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, _, store := openBookingStore(t)
			seedBookingTypes(t, db)
			ctx := context.Background()
			if _, err := store.CreateBooking(ctx, tc.first, bookingTime(9, tc.firstMinute), "", bookingSchedule, bookingClock); err != nil {
				t.Fatal(err)
			}
			_, err := store.CreateBooking(ctx, tc.second, bookingTime(9, tc.secondMinute), "", bookingSchedule, bookingClock)
			if tc.conflict {
				if !errors.Is(err, domain.ErrSlotTaken) {
					t.Fatalf("got %v, want SlotTaken", err)
				}
				assertBookingCount(t, store, 1)
			} else {
				if err != nil {
					t.Fatal(err)
				}
				assertBookingCount(t, store, 2)
			}
		})
	}
}

func TestCreateBookingConcurrentDisjointIntervals(t *testing.T) {
	path := filepath.Join(t.TempDir(), "disjoint.db")
	first, second := openBookingDB(t, path), openBookingDB(t, path)
	seedBookingTypes(t, first)
	stores := []*storage.BookingStore{storage.NewBookingStore(first), storage.NewBookingStore(second)}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	results := make(chan error, len(stores))
	start := make(chan struct{})
	for index, store := range stores {
		go func() {
			<-start
			_, err := store.CreateBooking(ctx, "short", bookingTime(9, index*30), "", bookingSchedule, bookingClock)
			results <- err
		}()
	}
	close(start)
	for range stores {
		select {
		case err := <-results:
			if err != nil {
				t.Error(err)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	assertBookingCount(t, stores[0], 2)
}

func TestBookingPragmasApplyOnNewConnection(t *testing.T) {
	db, _, _ := openBookingStore(t)
	ctx := context.Background()
	db.SetMaxIdleConns(0) // The next checkout cannot reuse the previous connection.
	for range 2 {
		conn, err := db.Conn(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var fk, timeout int
		errFK := conn.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&fk)
		errTimeout := conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&timeout)
		if err := conn.Close(); err != nil {
			t.Fatal(err)
		}
		if errFK != nil || fk != 1 || errTimeout != nil || timeout != 5000 {
			t.Fatalf("PRAGMAs on new connection: foreign_keys=%d (%v), busy_timeout=%d (%v)", fk, errFK, timeout, errTimeout)
		}
	}
}

func TestCreateBookingBusyTimeoutIsTechnicalError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "busy.db")
	first, second := openBookingDB(t, path), openBookingDB(t, path)
	seedBookingTypes(t, first)
	execBookingSQL(t, second, "PRAGMA busy_timeout = 25")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := holdBookingLock(ctx, t, first, "BEGIN IMMEDIATE")
	store := storage.NewBookingStore(second)
	_, err := store.CreateBooking(ctx, "short", bookingTime(10, 0), "", bookingSchedule, func() time.Time {
		t.Error("clock read before obtaining the SQLite write lock")
		return bookingClock()
	})
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) || sqliteErr.Code() != sqlite3.SQLITE_BUSY || errors.Is(err, domain.ErrSlotTaken) {
		t.Fatalf("want SQLITE_BUSY, not SlotTaken; got %v", err)
	}
	assertBookingCount(t, store, 0)
	unlockBooking(ctx, t, lock)
}

func TestCreateBookingUsesClockAfterWaitingForIndependentWriter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "midnight.db")
	first, second := openBookingDB(t, path), openBookingDB(t, path)
	seedBookingTypes(t, first)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	lock := holdBookingLock(ctx, t, first, "BEGIN IMMEDIATE")
	store := storage.NewBookingStore(second)
	var afterMidnight atomic.Bool
	var clockCalls atomic.Int32
	result := make(chan error, 1)
	go func() {
		_, err := store.CreateBooking(ctx, "short", bookingTime(10, 0), "", bookingSchedule, func() time.Time {
			clockCalls.Add(1)
			if afterMidnight.Load() {
				return bookingTime(0, 0)
			}
			return bookingClock()
		})
		result <- err
	}()
	// The second DB has picked up its connection but cannot take the write lock.
	// Observe the checkout while the first DB still holds that lock.
	for second.Stats().InUse == 0 {
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case err := <-result:
			t.Fatalf("booking completed while writer held lock: %v", err)
		default:
			runtime.Gosched()
		}
	}
	afterMidnight.Store(true)
	unlockBooking(ctx, t, lock)
	select {
	case err := <-result:
		if !errors.Is(err, domain.ErrInvalidBookingStart) || clockCalls.Load() != 1 {
			t.Fatalf("want stale start with one clock read after lock, got %v (clock reads: %d)", err, clockCalls.Load())
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	assertBookingCount(t, store, 0)
}

func TestCreateBookingRollsBackOnInsertAndCommitFailure(t *testing.T) {
	t.Run("insert", func(t *testing.T) {
		db, _, store := openBookingStore(t)
		seedBookingTypes(t, db)
		execBookingSQL(t, db, `CREATE TRIGGER reject_insert BEFORE INSERT ON bookings BEGIN SELECT RAISE(ABORT, 'test insert failure'); END`)
		assertFailedBooking(t, store, "test insert failure")
		execBookingSQL(t, db, "DROP TRIGGER reject_insert")
		assertCanBookAfterFailure(t, store)
	})
	t.Run("commit", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "commit.db")
		reader, writer := openBookingDB(t, path), openBookingDB(t, path)
		seedBookingTypes(t, writer)
		execBookingSQL(t, writer, "PRAGMA busy_timeout = 25")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		lock := holdBookingLock(ctx, t, reader, "BEGIN")
		var count int
		if err := lock.QueryRowContext(ctx, "SELECT count(*) FROM bookings").Scan(&count); err != nil || count != 0 {
			t.Fatalf("reader sees %d, %v", count, err)
		}
		store := storage.NewBookingStore(writer)
		assertFailedBooking(t, store, "commit booking")
		unlockBooking(ctx, t, lock)
		assertCanBookAfterFailure(t, store)
	})
}

func TestCreateBookingCancellationRollsBackAndReleasesConnection(t *testing.T) {
	db, _, store := openBookingStore(t)
	seedBookingTypes(t, db)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := store.CreateBooking(ctx, "short", bookingTime(10, 0), "", bookingSchedule, func() time.Time {
		cancel() // This clock is called inside the active writer transaction.
		return bookingClock()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("want context canceled, got %v", err)
	}
	assertBookingCount(t, store, 0)
	assertCanBookAfterFailure(t, store)
}

func assertFailedBooking(t *testing.T, store *storage.BookingStore, failure string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	booking, err := store.CreateBooking(ctx, "short", bookingTime(10, 0), "", bookingSchedule, bookingClock)
	if err == nil || !strings.Contains(err.Error(), failure) || booking.ID != "" {
		t.Fatalf("want no booking after %s; got %+v, %v", failure, booking, err)
	}
	assertBookingCount(t, store, 0)
}

func assertCanBookAfterFailure(t *testing.T, store *storage.BookingStore) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := store.CreateBooking(ctx, "short", bookingTime(10, 0), "", bookingSchedule, bookingClock); err != nil {
		t.Fatal(err)
	}
	assertBookingCount(t, store, 1)
}

func execBookingSQL(t *testing.T, db *sql.DB, query string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, query); err != nil {
		t.Fatal(err)
	}
}

func holdBookingLock(ctx context.Context, t *testing.T, db *sql.DB, begin string) *sql.Conn {
	t.Helper()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); errors.Is(err, sql.ErrConnDone) {
			return
		}
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	if _, err := conn.ExecContext(ctx, begin); err != nil {
		t.Fatal(err)
	}
	return conn
}

func unlockBooking(ctx context.Context, t *testing.T, conn *sql.Conn) {
	t.Helper()
	if _, err := conn.ExecContext(ctx, "ROLLBACK"); err != nil {
		t.Fatal(err)
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestBookingsRetainInstantsAfterReopenWithNewSchedule(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "calendar.db")
	db, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	seedBookingTypes(t, db)
	created, err := storage.NewBookingStore(db).CreateBooking(ctx, "short", bookingTime(10, 0), "", bookingSchedule, bookingClock)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	reopened := storage.NewBookingStore(openBookingDB(t, path))
	newSchedule := domain.Schedule{
		Timezone:         time.FixedZone("new owner timezone", 3*3600),
		WorkStartMinutes: 15 * 60, WorkEndMinutes: 18 * 60,
		WorkDays: map[time.Weekday]bool{time.Tuesday: true},
	}
	newStart := bookingTime(12, 0).AddDate(0, 0, 1)
	if _, err := reopened.CreateBooking(ctx, "short", newStart, "", newSchedule, bookingClock); err != nil {
		t.Fatalf("book using changed schedule: %v", err)
	}
	items, err := reopened.ListUpcomingBookings(ctx, bookingClock())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].ID != created.ID || !items[0].Start.Equal(bookingTime(10, 0)) || !items[0].End.Equal(bookingTime(10, 30)) {
		t.Fatalf("bookings after restart = %+v, want the original booking at 10:00–10:30 UTC and the new booking", items)
	}
}
