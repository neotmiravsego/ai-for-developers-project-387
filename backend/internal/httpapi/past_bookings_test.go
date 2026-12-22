package httpapi

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

func TestListPastBookingsHTTPPages(t *testing.T) {
	now := time.Date(2026, 12, 14, 10, 30, 0, 0, time.UTC)
	schedule := weekdaySchedule(t, "Europe/Moscow")
	db, _ := openAvailabilityServer(t, schedule, now)
	var calls atomic.Int32
	srv := httptest.NewServer(NewRouter(storage.NewMeetingTypeStore(db), storage.NewBookingStore(db), schedule, func() time.Time {
		calls.Add(1)
		return now
	}))
	t.Cleanup(srv.Close)
	url := srv.URL + "/api/bookings/past"
	checkPage := func(query string, wantCount int, wantCursor any) []any {
		t.Helper()
		body := requestAPI(t, http.MethodGet, url+query)
		assertJSONResponse(t, body, http.StatusOK)
		items, array := body.body["items"].([]any)
		cursor, present := body.body["nextCursor"]
		if !array || len(items) != wantCount || !present || cursor != wantCursor || len(body.body) != 2 {
			t.Fatalf("%s: unexpected page %+v", query, body.body)
		}
		return items
	}
	checkPage("", 0, nil)
	if _, err := db.Exec(`INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES
		('c', 'intro', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z'),
		('b', 'intro', '2026-12-14T10:00:00Z', '2026-12-14T10:30:00Z'),
		('a', 'intro', '2026-12-14T09:00:00Z', '2026-12-14T09:30:00Z'),
		('ongoing', 'intro', '2026-12-14T10:15:00Z', '2026-12-14T10:45:00Z')`); err != nil {
		t.Fatal(err)
	}
	cursor := base64.RawURLEncoding.EncodeToString([]byte("2026-12-14T10:00:00Z|b"))
	items := checkPage("?limit=2&ignored=true", 2, cursor)
	want := map[string]any{
		"id": "c", "start": "2026-12-14T13:00:00+03:00", "end": "2026-12-14T13:30:00+03:00", "topic": nil,
		"meetingType": map[string]any{"id": "intro", "name": "Знакомство", "description": "", "durationMinutes": float64(30)},
	}
	if !reflect.DeepEqual(items[0], want) || items[1].(map[string]any)["id"] != "b" {
		t.Fatalf("unexpected first page: %v", items)
	}
	if last := checkPage("?limit=2&cursor="+cursor, 1, nil); last[0].(map[string]any)["id"] != "a" {
		t.Fatalf("unexpected last page: %v", last)
	}
	checkPage("?cursor="+base64.RawURLEncoding.EncodeToString([]byte("2026-01-01T10:00:00Z|not-in-database")), 0, nil)
	if calls.Load() != 4 {
		t.Errorf("clock called %d times for 4 pages", calls.Load())
	}
}

func TestListPastBookingsHTTPLimitsAndInvalidQueries(t *testing.T) {
	now := time.Date(2026, 12, 14, 10, 30, 0, 0, time.UTC)
	db, srv := openAvailabilityServer(t, weekdaySchedule(t, "UTC"), now)
	for i := range 101 {
		start := now.Add(-time.Duration(i+1) * time.Hour)
		if _, err := db.Exec(`INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES (?, 'intro', ?, ?)`, fmt.Sprint(i), start.Format(time.RFC3339), start.Add(30*time.Minute).Format(time.RFC3339)); err != nil {
			t.Fatal(err)
		}
	}
	url := srv.URL + "/api/bookings/past"
	for _, tc := range []struct {
		query string
		count int
	}{
		{"", 20}, {"?limit=1", 1}, {"?limit=100", 100}, {"?limit=101", 100}, {"?limit=9999999999999999999999999", 100},
	} {
		response := requestAPI(t, http.MethodGet, url+tc.query)
		assertJSONResponse(t, response, http.StatusOK)
		items, ok := response.body["items"].([]any)
		cursor, token := response.body["nextCursor"].(string)
		if !ok || len(items) != tc.count || !token || cursor == "" {
			t.Errorf("%q: want %d items and a continuation, got %d and %q", tc.query, tc.count, len(items), cursor)
		}
	}
	for _, tc := range []struct{ query, code string }{
		{"limit=", "invalid_query"}, {"limit=abc", "invalid_query"}, {"limit=1.5", "invalid_query"},
		{"limit=0", "invalid_query"}, {"limit=-1", "invalid_query"}, {"limit=2&limit=3", "invalid_query"},
		{"cursor=", "invalid_cursor"}, {"cursor=%21", "invalid_cursor"}, {"cursor=YQ%3D%3D", "invalid_cursor"},
		{"cursor=a&cursor=b", "invalid_cursor"}, {"cursor=%ZZ", "invalid_cursor"}, {"limit=%ZZ", "invalid_query"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			assertBookingError(t, requestAPI(t, http.MethodGet, url+"?"+tc.query), http.StatusBadRequest, tc.code)
		})
	}
	// Unrecognized parameters are ignored, even when their value is malformed.
	assertJSONResponse(t, requestAPI(t, http.MethodGet, url+"?ignored=%ZZ"), http.StatusOK)
}

func TestListPastBookingsHTTPStorageFailure(t *testing.T) {
	srv := httptest.NewServer(NewRouter(nil, failingBookingRepository{}, weekdaySchedule(t, "UTC"), nil))
	t.Cleanup(srv.Close)
	assertBookingError(t, requestAPI(t, http.MethodGet, srv.URL+"/api/bookings/past"), http.StatusInternalServerError, "internal_error")
}
