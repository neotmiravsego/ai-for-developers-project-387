package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

func TestListUpcomingBookingsContract(t *testing.T) {
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "upcoming.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`INSERT INTO meeting_types VALUES
		('intro', 'Знакомство', '', 30, '2026-01-01T10:00:00Z'),
		('review', 'Разбор', 'Детали', 60, '2026-01-01T10:00:00Z');
		INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES
		('a-future', 'review', '2026-12-14T11:00:00Z', '2026-12-14T12:00:00Z'),
		('z-ongoing', 'intro', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z'),
		('ended-now', 'intro', '2026-12-14T09:30:00Z', '2026-12-14T10:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int32
	cutoff := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(NewRouter(storage.NewMeetingTypeStore(db), storage.NewBookingStore(db),
		weekdaySchedule(t, "Europe/Moscow"), func() time.Time {
			if calls.Add(1) >= 4 {
				return cutoff.Add(2 * time.Hour)
			}
			return cutoff
		}))
	t.Cleanup(srv.Close)
	const expected = `{"items":[
		{"id":"z-ongoing","start":"2026-12-14T13:00:00+03:00","end":"2026-12-14T13:30:00+03:00",
		"meetingType":{"id":"intro","name":"Знакомство","description":"","durationMinutes":30},"topic":null},
		{"id":"a-future","start":"2026-12-14T14:00:00+03:00","end":"2026-12-14T15:00:00+03:00",
		"meetingType":{"id":"review","name":"Разбор","description":"Детали","durationMinutes":60},"topic":null}]}`
	for i, tc := range []struct{ query, body string }{
		{"", expected},
		{"?limit=1&cursor=not-a-cursor&unknown=1", expected},
		{"?limit=invalid&cursor=%25&sort=desc", expected},
		{"", `{"items":[]}`},
	} {
		resp := requestAPI(t, http.MethodGet, srv.URL+"/api/bookings"+tc.query)
		assertJSONResponse(t, resp, http.StatusOK)
		var want map[string]any
		if err := json.Unmarshal([]byte(tc.body), &want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(resp.body, want) {
			t.Errorf("request %d: body = %#v, want %#v", i+1, resp.body, want)
		}
		if got := int(calls.Load()); got != i+1 {
			t.Fatalf("after request %d: clock called %d times", i+1, got)
		}
	}
}

func TestListUpcomingBookingsReturnsSavedTopic(t *testing.T) {
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "upcoming-topic.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`INSERT INTO meeting_types VALUES
		('intro', 'Знакомство', '', 30, '2026-01-01T10:00:00Z'),
		('review', 'Разбор', 'Детали', 60, '2026-01-01T10:00:00Z');
		INSERT INTO bookings (id, meeting_type_id, start_at, end_at, topic) VALUES
		('with-topic', 'review', '2026-12-14T11:00:00Z', '2026-12-14T12:00:00Z', 'Обсуждение стратегии тестирования нового API'),
		('no-topic', 'intro', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z', '')`); err != nil {
		t.Fatal(err)
	}
	cutoff := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(NewRouter(storage.NewMeetingTypeStore(db), storage.NewBookingStore(db),
		weekdaySchedule(t, "Europe/Moscow"), func() time.Time { return cutoff }))
	t.Cleanup(srv.Close)
	const expected = `{"items":[
		{"id":"no-topic","start":"2026-12-14T13:00:00+03:00","end":"2026-12-14T13:30:00+03:00",
		"meetingType":{"id":"intro","name":"Знакомство","description":"","durationMinutes":30},"topic":null},
		{"id":"with-topic","start":"2026-12-14T14:00:00+03:00","end":"2026-12-14T15:00:00+03:00",
		"meetingType":{"id":"review","name":"Разбор","description":"Детали","durationMinutes":60},
		"topic":"Обсуждение стратегии тестирования нового API"}]}`
	resp := requestAPI(t, http.MethodGet, srv.URL+"/api/bookings")
	assertJSONResponse(t, resp, http.StatusOK)
	var want map[string]any
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(resp.body, want) {
		t.Errorf("body = %#v, want %#v", resp.body, want)
	}
}

func (failingBookingRepository) ListUpcomingBookings(context.Context, time.Time) ([]domain.Booking, error) {
	return nil, errors.New("secret database failure")
}

func TestListUpcomingBookingsHidesRepositoryError(t *testing.T) {
	srv := httptest.NewServer(NewRouter(nil, failingBookingRepository{}, weekdaySchedule(t, "UTC"), nil))
	t.Cleanup(srv.Close)
	resp := requestAPI(t, http.MethodGet, srv.URL+"/api/bookings")
	assertBookingError(t, resp, http.StatusInternalServerError, "internal_error")
	if message, _ := resp.body["message"].(string); strings.Contains(message, "secret") {
		t.Errorf("leaked repository error: %#v", resp.body)
	}
}
