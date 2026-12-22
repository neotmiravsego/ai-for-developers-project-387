package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

type failingBookingRepository struct{}

func (failingBookingRepository) ListPastBookings(context.Context, time.Time, int, *domain.BookingCursor) ([]domain.Booking, *domain.BookingCursor, error) {
	return nil, nil, errors.New("secret database error")
}

func (failingBookingRepository) CreateBooking(context.Context, string, time.Time, string, domain.Schedule, func() time.Time) (domain.Booking, error) {
	return domain.Booking{}, errors.New("secret SQL failure: SQLITE_BUSY")
}

func (failingBookingRepository) ListBookingsInWindow(context.Context, time.Time, time.Time) ([]domain.BookingInterval, error) {
	return nil, errors.New("secret booking query failure")
}

type stubMeetingTypeRepository struct {
	item domain.MeetingType
}

func (s stubMeetingTypeRepository) ListMeetingTypes(context.Context) ([]domain.MeetingType, error) {
	return []domain.MeetingType{s.item}, nil
}

func (s stubMeetingTypeRepository) GetMeetingType(context.Context, string) (domain.MeetingType, bool, error) {
	return s.item, true, nil
}

func (s stubMeetingTypeRepository) CreateMeetingType(context.Context, domain.MeetingType) error {
	return nil
}

func scheduleWithTimezone(t *testing.T, timezone string, startMinutes int, endMinutes int, days ...time.Weekday) domain.Schedule {
	t.Helper()
	location, err := time.LoadLocation(timezone)
	if err != nil {
		t.Fatalf("load location %s: %v", timezone, err)
	}
	workDays := make(map[time.Weekday]bool, len(days))
	for _, day := range days {
		workDays[day] = true
	}
	return domain.Schedule{
		Timezone:         location,
		WorkStartMinutes: startMinutes,
		WorkEndMinutes:   endMinutes,
		WorkDays:         workDays,
	}
}

func weekdaySchedule(t *testing.T, timezone string) domain.Schedule {
	t.Helper()
	return scheduleWithTimezone(t, timezone, 9*60, 18*60,
		time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday)
}

func openAvailabilityServer(t *testing.T, schedule domain.Schedule, now time.Time) (*sql.DB, *httptest.Server) {
	t.Helper()
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "availability.db"))
	if err != nil {
		t.Fatalf("open SQLite: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('intro', 'Знакомство', '', 30, '2026-01-01T10:00:00Z')`,
	); err != nil {
		t.Fatalf("insert meeting type: %v", err)
	}
	srv := httptest.NewServer(NewRouter(
		storage.NewMeetingTypeStore(db),
		storage.NewBookingStore(db),
		schedule,
		func() time.Time { return now },
	))
	t.Cleanup(func() {
		srv.Close()
		if err := db.Close(); err != nil {
			t.Errorf("close SQLite: %v", err)
		}
	})
	return db, srv
}

func decodeDays(t *testing.T, body map[string]any) []any {
	t.Helper()
	days, ok := body["days"].([]any)
	if !ok {
		t.Fatalf("body days = %#v, want array", body["days"])
	}
	return days
}

func dayByDate(t *testing.T, days []any, date string) map[string]any {
	t.Helper()
	for _, raw := range days {
		day, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("day = %#v, want object", raw)
		}
		if day["date"] == date {
			if len(day) != 2 {
				t.Errorf("day %s keys = %#v, want only date and slots", date, day)
			}
			return day
		}
	}
	t.Fatalf("date %s not found", date)
	return nil
}

func slotsOfDay(t *testing.T, day map[string]any) []map[string]any {
	t.Helper()
	rawSlots, ok := day["slots"].([]any)
	if !ok || rawSlots == nil {
		t.Fatalf("slots = %#v, want non-null array", day["slots"])
	}
	slots := make([]map[string]any, 0, len(rawSlots))
	for _, raw := range rawSlots {
		slot, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("slot = %#v, want object", raw)
		}
		if len(slot) != 2 {
			t.Errorf("slot keys = %#v, want only start and end", slot)
		}
		slots = append(slots, slot)
	}
	return slots
}

func TestGetAvailabilityReturnsAllFourteenDaysAndRFC3339Times(t *testing.T) {
	schedule := weekdaySchedule(t, "Europe/Moscow")
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	_, srv := openAvailabilityServer(t, schedule, now)

	resp := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability?limit=bad&unexpected=value")

	assertJSONResponse(t, resp, http.StatusOK)
	if len(resp.body) != 1 {
		t.Errorf("body keys = %#v, want exactly days", resp.body)
	}
	days := decodeDays(t, resp.body)
	if len(days) != 14 {
		t.Fatalf("days count = %d, want 14", len(days))
	}
	datePattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	timePattern := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}[+-]\d{2}:\d{2}$`)
	wantDates := []string{
		"2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17", "2026-12-18", "2026-12-19", "2026-12-20",
		"2026-12-21", "2026-12-22", "2026-12-23", "2026-12-24", "2026-12-25", "2026-12-26", "2026-12-27",
	}
	for index, raw := range days {
		day, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("day %d = %#v, want object", index, raw)
		}
		date, ok := day["date"].(string)
		if !ok || !datePattern.MatchString(date) {
			t.Errorf("day %d date = %#v, want YYYY-MM-DD", index, day["date"])
		}
		if date != wantDates[index] {
			t.Errorf("day %d date = %s, want %s", index, date, wantDates[index])
		}
		slots := slotsOfDay(t, day)
		if len(slots) == 0 {
			continue
		}
		for slotIndex, slot := range slots {
			start, startOK := slot["start"].(string)
			end, endOK := slot["end"].(string)
			if !startOK || !endOK || !timePattern.MatchString(start) || !timePattern.MatchString(end) {
				t.Errorf("slot %d/%d = %#v, want RFC3339 seconds with numeric offset", index, slotIndex, slot)
			}
			if strings.HasSuffix(start, "Z") || strings.HasSuffix(end, "Z") || !strings.HasSuffix(start, "+03:00") || !strings.HasSuffix(end, "+03:00") {
				t.Errorf("slot %d/%d offsets = %s..%s, want +03:00 numeric offset", index, slotIndex, start, end)
			}
			if slotIndex > 0 {
				previous, _ := slots[slotIndex-1]["start"].(string)
				if start <= previous {
					t.Errorf("day %s slots not strictly ascending or duplicated: %v", date, slots)
				}
			}
		}
	}

	mondaySlots := slotsOfDay(t, dayByDate(t, days, "2026-12-14"))
	if len(mondaySlots) != 35 {
		t.Errorf("Monday 30-minute slot count = %d, want 35", len(mondaySlots))
	}
	if mondaySlots[0]["start"] != "2026-12-14T09:00:00+03:00" || mondaySlots[0]["end"] != "2026-12-14T09:30:00+03:00" {
		t.Errorf("first Monday slot = %#v, want 09:00+03:00..09:30+03:00", mondaySlots[0])
	}
	lastMonday := mondaySlots[len(mondaySlots)-1]
	if lastMonday["start"] != "2026-12-14T17:30:00+03:00" || lastMonday["end"] != "2026-12-14T18:00:00+03:00" {
		t.Errorf("last Monday slot = %#v, want 17:30+03:00..18:00+03:00", lastMonday)
	}
	if !reflect.DeepEqual(slotsOfDay(t, dayByDate(t, days, "2026-12-19")), []map[string]any{}) {
		t.Errorf("Saturday slots must be an empty array")
	}
	if !reflect.DeepEqual(slotsOfDay(t, dayByDate(t, days, "2026-12-20")), []map[string]any{}) {
		t.Errorf("Sunday slots must be an empty array")
	}
}

func TestGetAvailabilityUTCUsesPlusZeroOffsetInsteadOfZ(t *testing.T) {
	schedule := weekdaySchedule(t, "UTC")
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	_, srv := openAvailabilityServer(t, schedule, now)

	resp := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")

	assertJSONResponse(t, resp, http.StatusOK)
	days := decodeDays(t, resp.body)
	day := dayByDate(t, days, "2026-12-14")
	slots := slotsOfDay(t, day)
	if len(slots) == 0 {
		t.Fatal("UTC working day has no slots")
	}
	if slots[0]["start"] != "2026-12-14T09:00:00+00:00" || slots[0]["end"] != "2026-12-14T09:30:00+00:00" {
		t.Errorf("UTC slot = %#v, want +00:00 offsets, never Z", slots[0])
	}
	if got := day["date"]; got != "2026-12-14" {
		t.Errorf("date = %#v, want calendar date 2026-12-14", got)
	}
}

func TestGetAvailabilityDSTKeepsActualOffsets(t *testing.T) {
	schedule := scheduleWithTimezone(t, "Europe/Berlin", 1*60, 4*60, time.Sunday)
	now := time.Date(2026, 3, 28, 12, 0, 0, 0, time.FixedZone("CET", 3600))
	_, srv := openAvailabilityServer(t, schedule, now)

	resp := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")

	assertJSONResponse(t, resp, http.StatusOK)
	day := dayByDate(t, decodeDays(t, resp.body), "2026-03-29")
	slots := slotsOfDay(t, day)
	foundCrossing := false
	for _, slot := range slots {
		start, _ := slot["start"].(string)
		end, _ := slot["end"].(string)
		if strings.Contains(start, "T02:") {
			t.Errorf("nonexistent DST wall time offered as start: %#v", slot)
		}
		if start == "2026-03-29T01:45:00+01:00" && end == "2026-03-29T03:15:00+02:00" {
			foundCrossing = true
		}
	}
	if !foundCrossing {
		t.Errorf("crossing DST slot 01:45+01:00..03:15+02:00 not found in %v", slots)
	}
}

func TestGetAvailabilityUnknownTypeAndRoutingErrors(t *testing.T) {
	schedule := weekdaySchedule(t, "Europe/Moscow")
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	_, srv := openAvailabilityServer(t, schedule, now)

	missing := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/missing/availability")
	assertJSONResponse(t, missing, http.StatusNotFound)
	if missing.body["code"] != "meeting_type_not_found" || missing.body["message"] == "" || len(missing.body) != 2 {
		t.Errorf("missing type body = %#v, want meeting_type_not_found without fields", missing.body)
	}

	unknownRoute := requestAPI(t, http.MethodGet, srv.URL+"/api/unknown")
	assertJSONResponse(t, unknownRoute, http.StatusNotFound)
	if unknownRoute.body["code"] != "not_found" {
		t.Errorf("unknown route body = %#v, want not_found", unknownRoute.body)
	}

	wrongMethod := requestAPI(t, http.MethodPut, srv.URL+"/api/meeting-types/intro/availability")
	assertJSONResponse(t, wrongMethod, http.StatusMethodNotAllowed)
	if wrongMethod.body["code"] != "method_not_allowed" || !strings.Contains(wrongMethod.header.Get("Allow"), http.MethodGet) {
		t.Errorf("wrong method = status %d header %q body %#v, want 405 with Allow including GET", wrongMethod.status, wrongMethod.header.Get("Allow"), wrongMethod.body)
	}
}

func TestGetAvailabilityReadsOccupancyForAllMeetingTypes(t *testing.T) {
	schedule := weekdaySchedule(t, "Europe/Moscow")
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	db, srv := openAvailabilityServer(t, schedule, now)
	if _, err := db.Exec(
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('deep', 'Глубокий', '', 60, '2026-01-01T11:00:00Z')`,
	); err != nil {
		t.Fatalf("insert second type: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES ('fixture-booking', 'deep', '2026-12-14T07:00:00Z', '2026-12-14T07:30:00Z')`,
	); err != nil {
		t.Fatalf("insert booking: %v", err)
	}

	resp := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")

	assertJSONResponse(t, resp, http.StatusOK)
	day := dayByDate(t, decodeDays(t, resp.body), "2026-12-14")
	slots := slotsOfDay(t, day)
	starts := make(map[string]bool)
	for _, slot := range slots {
		start, _ := slot["start"].(string)
		starts[start] = true
	}
	for _, blocked := range []string{
		"2026-12-14T10:00:00+03:00",
		"2026-12-14T09:45:00+03:00",
		"2026-12-14T10:15:00+03:00",
	} {
		if starts[blocked] {
			t.Errorf("slot %s overlaps a booking of another type and must be hidden", blocked)
		}
	}
	for _, free := range []string{"2026-12-14T09:30:00+03:00", "2026-12-14T10:30:00+03:00"} {
		if !starts[free] {
			t.Errorf("adjacent slot %s must remain available", free)
		}
	}
}

func TestGetAvailabilityStorageFailuresStayPrivate(t *testing.T) {
	schedule := weekdaySchedule(t, "Europe/Moscow")
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

	for _, test := range []struct {
		name       string
		meeting    domain.MeetingTypeRepository
		bookings   domain.BookingRepository
		secretText string
	}{
		{
			name:       "meeting type lookup failure",
			meeting:    failingMeetingTypeRepository{},
			bookings:   storage.NewBookingStore(nil),
			secretText: "secret SQL failure",
		},
		{
			name: "booking listing failure",
			meeting: stubMeetingTypeRepository{item: domain.MeetingType{
				ID: "intro", Name: "Знакомство", DurationMinutes: 30,
			}},
			bookings:   failingBookingRepository{},
			secretText: "secret booking query failure",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			srv := httptest.NewServer(NewRouter(test.meeting, test.bookings, schedule, func() time.Time { return now }))
			t.Cleanup(srv.Close)

			resp := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")

			assertJSONResponse(t, resp, http.StatusInternalServerError)
			if resp.body["code"] != "internal_error" || resp.body["message"] == "" || len(resp.body) != 2 {
				t.Errorf("body = %#v, want public internal_error", resp.body)
			}
			encoded, err := json.Marshal(resp.body)
			if err != nil {
				t.Fatalf("marshal inspected body: %v", err)
			}
			if strings.Contains(string(encoded), test.secretText) {
				t.Errorf("response leaks storage error: %s", encoded)
			}
		})
	}
}

func TestGetAvailabilityUsesOneNowPerRequestAndRecomputesOnNextRequest(t *testing.T) {
	schedule := weekdaySchedule(t, "Europe/Moscow")
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "clock.db"))
	if err != nil {
		t.Fatalf("open SQLite: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close SQLite: %v", err)
		}
	})
	if _, err := db.Exec(
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('intro', 'Знакомство', '', 30, '2026-01-01T10:00:00Z')`,
	); err != nil {
		t.Fatalf("insert meeting type: %v", err)
	}

	calls := 0
	nowValues := []time.Time{
		time.Date(2026, 12, 15, 20, 59, 59, 0, time.UTC),
		time.Date(2026, 12, 15, 21, 0, 0, 0, time.UTC),
	}
	srv := httptest.NewServer(NewRouter(
		storage.NewMeetingTypeStore(db),
		storage.NewBookingStore(db),
		schedule,
		func() time.Time {
			index := calls
			if index >= len(nowValues) {
				index = len(nowValues) - 1
			}
			calls++
			return nowValues[index]
		},
	))
	t.Cleanup(srv.Close)

	first := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")
	assertJSONResponse(t, first, http.StatusOK)
	if calls != 1 {
		t.Errorf("clock calls after first request = %d, want exactly 1", calls)
	}
	firstDays := decodeDays(t, first.body)
	if firstDays[0].(map[string]any)["date"] != "2026-12-16" {
		t.Errorf("first request window dates = %#v, want start 2026-12-16 from a single now", firstDays[0])
	}

	second := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")
	assertJSONResponse(t, second, http.StatusOK)
	if calls != 2 {
		t.Errorf("clock calls after second request = %d, want 2", calls)
	}
	secondDays := decodeDays(t, second.body)
	if secondDays[0].(map[string]any)["date"] != "2026-12-17" {
		t.Errorf("second request window dates = %#v, want shifted start 2026-12-17 after midnight", secondDays[0])
	}
}

func TestGetAvailabilityDoesNotMutateState(t *testing.T) {
	schedule := weekdaySchedule(t, "Europe/Moscow")
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	db, srv := openAvailabilityServer(t, schedule, now)
	if _, err := db.Exec(
		`INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES ('existing', 'intro', '2026-12-14T07:00:00Z', '2026-12-14T07:30:00Z')`,
	); err != nil {
		t.Fatalf("insert booking: %v", err)
	}
	counts := func() (int, int) {
		t.Helper()
		var typesCount int
		var bookingsCount int
		if err := db.QueryRow(`SELECT COUNT(*) FROM meeting_types`).Scan(&typesCount); err != nil {
			t.Fatalf("count types: %v", err)
		}
		if err := db.QueryRow(`SELECT COUNT(*) FROM bookings`).Scan(&bookingsCount); err != nil {
			t.Fatalf("count bookings: %v", err)
		}
		return typesCount, bookingsCount
	}
	typesBefore, bookingsBefore := counts()

	resp := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")
	assertJSONResponse(t, resp, http.StatusOK)

	typesAfter, bookingsAfter := counts()
	if typesBefore != typesAfter || bookingsBefore != bookingsAfter {
		t.Errorf("availability changed state: types %d->%d bookings %d->%d", typesBefore, typesAfter, bookingsBefore, bookingsAfter)
	}
}
