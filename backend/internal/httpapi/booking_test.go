package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

func TestCreateBookingReturnsCommittedBooking(t *testing.T) {
	_, srv := openAvailabilityServer(t, weekdaySchedule(t, "UTC"), time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC))
	resp := postJSON(t, srv.URL+"/api/bookings", `{"meetingTypeId":"intro","start":"2026-12-14T13:00:00+03:00","end":false,"id":"client-id","createdAt":true}`)
	assertJSONResponse(t, resp, http.StatusCreated)
	id, _ := resp.body["id"].(string)
	meetingType, _ := resp.body["meetingType"].(map[string]any)
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(id) || len(resp.body) != 4 ||
		resp.body["start"] != "2026-12-14T10:00:00+00:00" || resp.body["end"] != "2026-12-14T10:30:00+00:00" ||
		len(meetingType) != 4 || meetingType["id"] != "intro" || meetingType["name"] != "Знакомство" ||
		meetingType["description"] != "" || meetingType["durationMinutes"] != float64(30) || resp.header.Get("Location") != "" {
		t.Fatalf("unexpected booking response: %#v", resp.body)
	}
	availability := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")
	assertJSONResponse(t, availability, http.StatusOK)
	for _, slot := range slotsOfDay(t, dayByDate(t, decodeDays(t, availability.body), "2026-12-14")) {
		if slot["start"] == resp.body["start"] {
			t.Fatal("created booking still offered by availability")
		}
	}
}

func TestCreateBookingReturnsSlotTaken(t *testing.T) {
	db, srv := openAvailabilityServer(t, weekdaySchedule(t, "UTC"), time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC))
	if _, err := db.Exec(`INSERT INTO meeting_types VALUES ('long', 'Long', '', 60, '2026-01-01T10:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	url := srv.URL + "/api/bookings"
	assertJSONResponse(t, postJSON(t, url, `{"meetingTypeId":"long","start":"2026-12-14T10:00:00Z"}`), http.StatusCreated)
	resp := postJSON(t, url, `{"meetingTypeId":"intro","start":"2026-12-14T05:30:00-05:00"}`)
	assertJSONResponse(t, resp, http.StatusConflict)
	if resp.body["code"] != "slot_taken" || len(resp.body) != 2 || resp.body["message"] == "" {
		t.Errorf("want slot_taken without fields, got %#v", resp.body)
	}
}

func TestCreateBookingRequestValidation(t *testing.T) {
	_, srv := openAvailabilityServer(t, weekdaySchedule(t, "UTC"), time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC))
	for _, tc := range []struct {
		name, body string
		status     int
		code       string
		fields     []string
	}{
		{"empty", ``, 400, "invalid_json", nil},
		{"bad syntax", `{"start":`, 400, "invalid_json", nil},
		{"array", `[]`, 400, "invalid_json", nil},
		{"null body", `null`, 400, "invalid_json", nil},
		{"extra tokens", `{} null`, 400, "invalid_json", nil},
		{"wrong start JSON type", `{"meetingTypeId":"intro","start":1}`, 400, "invalid_json", nil},
		{"wrong ID JSON type", `{"meetingTypeId":true,"start":"2026-12-14T10:00:00Z"}`, 400, "invalid_json", nil},
		{"case variants are unknown", `{"MeetingTypeId":"intro","Start":"2026-12-14T10:00:00Z"}`, 422, "validation_failed", []string{"meetingTypeId", "start"}},
		{"missing", `{}`, 422, "validation_failed", []string{"start", "meetingTypeId"}},
		{"null fields", `{"meetingTypeId":null,"start":null}`, 422, "validation_failed", []string{"start", "meetingTypeId"}},
		{"empty fields", `{"meetingTypeId":"","start":""}`, 422, "validation_failed", []string{"start", "meetingTypeId"}},
		{"invalid slug", `{"meetingTypeId":"Intro ","start":"2026-12-14T10:00:00Z"}`, 422, "validation_failed", []string{"meetingTypeId"}},
		{"invalid date", `{"meetingTypeId":"intro","start":"2026-02-31T10:00:00Z"}`, 422, "validation_failed", []string{"start"}},
		{"missing offset", `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00"}`, 422, "validation_failed", []string{"start"}},
		{"bad offset", `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00+24:00"}`, 422, "validation_failed", []string{"start"}},
		{"outside window", `{"meetingTypeId":"intro","start":"2026-12-28T10:00:00Z"}`, 422, "validation_failed", []string{"start"}},
		{"non-working day", `{"meetingTypeId":"intro","start":"2026-12-19T10:00:00Z"}`, 422, "validation_failed", []string{"start"}},
		{"sub-nanosecond off grid", `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00.0000000001Z"}`, 422, "validation_failed", []string{"start"}},
		{"off grid", `{"meetingTypeId":"intro","start":"2026-12-14T10:10:00Z"}`, 422, "validation_failed", []string{"start"}},
		{"after work end", `{"meetingTypeId":"intro","start":"2026-12-14T17:45:00Z"}`, 422, "validation_failed", []string{"start"}},
		{"unknown before structural check", `{"meetingTypeId":"missing","start":"2026-12-14T08:13:00Z"}`, 404, "meeting_type_not_found", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := postJSON(t, srv.URL+"/api/bookings", tc.body)
			assertBookingError(t, resp, tc.status, tc.code, tc.fields...)
		})
	}
}

func assertBookingError(t *testing.T, resp apiResponse, status int, code string, expectedFields ...string) {
	t.Helper()
	assertJSONResponse(t, resp, status)
	message, _ := resp.body["message"].(string)
	if resp.body["code"] != code || message == "" {
		t.Errorf("want %s with message, got %#v", code, resp.body)
	}
	if len(expectedFields) == 0 {
		if len(resp.body) != 2 {
			t.Errorf("unexpected error keys: %#v", resp.body)
		}
		return
	}
	fields, _ := resp.body["fields"].(map[string]any)
	if len(resp.body) != 3 || len(fields) != len(expectedFields) {
		t.Errorf("want fields %v, got %#v", expectedFields, resp.body)
	}
	for _, field := range expectedFields {
		value, _ := fields[field].(string)
		if value == "" {
			t.Errorf("missing error message for %s: %#v", field, resp.body)
		}
	}
}

func TestCreateBookingRetryBecomesStaleBeforeOverlap(t *testing.T) {
	before := time.Date(2026, 12, 13, 23, 59, 59, 0, time.UTC)
	db, _ := openAvailabilityServer(t, weekdaySchedule(t, "UTC"), before)
	var seconds atomic.Int64
	clock := func() time.Time { return before.Add(time.Duration(seconds.Load()) * time.Second) }
	srv := httptest.NewServer(NewRouter(storage.NewMeetingTypeStore(db), storage.NewBookingStore(db), weekdaySchedule(t, "UTC"), clock))
	t.Cleanup(srv.Close)
	url := srv.URL + "/api/bookings"
	body := `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00Z"}`
	assertJSONResponse(t, postJSON(t, url, body), 201)
	assertBookingError(t, postJSON(t, url, body), 409, "slot_taken")
	seconds.Store(1)
	assertBookingError(t, postJSON(t, url, body), 422, "validation_failed", "start")
}

func TestCreateBookingStorageFailureIsPrivate(t *testing.T) {
	srv := httptest.NewServer(NewRouter(nil, failingBookingRepository{}, weekdaySchedule(t, "UTC"), nil))
	t.Cleanup(srv.Close)
	resp := postJSON(t, srv.URL+"/api/bookings", `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00Z"}`)
	assertBookingError(t, resp, 500, "internal_error")
	message, _ := resp.body["message"].(string)
	if strings.Contains(message, "SQL") || strings.Contains(message, "secret") {
		t.Errorf("storage details leaked: %s", message)
	}
}

func TestCreateBookingConcurrentHTTPReturnsOneConflict(t *testing.T) {
	_, srv := openAvailabilityServer(t, weekdaySchedule(t, "UTC"), time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := srv.Client()
	const body = `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00Z"}`
	type result struct {
		status int
		code   any
		err    error
	}
	results := make(chan result, 2)
	start := make(chan struct{})
	for range 2 {
		go func() {
			<-start
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/api/bookings", strings.NewReader(body))
			if err != nil {
				results <- result{err: err}
				return
			}
			req.Header.Set("Content-Type", "application/json")
			response, err := client.Do(req)
			if err != nil {
				results <- result{err: err}
				return
			}
			defer func() { _ = response.Body.Close() }()
			var decoded map[string]any
			err = json.NewDecoder(response.Body).Decode(&decoded)
			results <- result{status: response.StatusCode, code: decoded["code"], err: err}
		}()
	}
	close(start)
	counts := make(map[int]int)
	for range 2 {
		select {
		case got := <-results:
			if got.err != nil {
				t.Fatal(got.err)
			}
			if got.status == http.StatusConflict && got.code != "slot_taken" {
				t.Errorf("wrong conflict code: %v", got.code)
			}
			counts[got.status]++
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if counts[http.StatusCreated] != 1 || counts[http.StatusConflict] != 1 {
		t.Fatalf("statuses: %v; want one 201 and one 409", counts)
	}
}
