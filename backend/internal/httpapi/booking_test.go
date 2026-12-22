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
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(id) || len(resp.body) != 5 ||
		resp.body["start"] != "2026-12-14T10:00:00+00:00" || resp.body["end"] != "2026-12-14T10:30:00+00:00" ||
		resp.body["topic"] != nil ||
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
	resp := postJSON(t, url, `{"meetingTypeId":"intro","start":"2026-12-14T05:30:00-05:00","topic":"Повторная тема"}`)
	assertJSONResponse(t, resp, http.StatusConflict)
	if resp.body["code"] != "slot_taken" || len(resp.body) != 2 || resp.body["message"] == "" {
		t.Errorf("want slot_taken without fields, got %#v", resp.body)
	}
	upcoming := requestAPI(t, http.MethodGet, srv.URL+"/api/bookings")
	assertJSONResponse(t, upcoming, http.StatusOK)
	if items, ok := upcoming.body["items"].([]any); !ok || len(items) != 1 {
		t.Errorf("upcoming items = %#v, want only the first booking after slot_taken", upcoming.body["items"])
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
		{"wrong topic JSON type", `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00Z","topic":false}`, 400, "invalid_json", nil},
		{"topic over limit", `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00Z","topic":"` + strings.Repeat("x", 201) + `"}`, 422, "validation_failed", []string{"topic"}},
		{"missing start offset and topic over limit", `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00","topic":"` + strings.Repeat("x", 201) + `"}`, 422, "validation_failed", []string{"start", "topic"}},
		{"topic validated before unknown type", `{"meetingTypeId":"missing","start":"2026-12-14T10:00:00Z","topic":"` + strings.Repeat("x", 201) + `"}`, 422, "validation_failed", []string{"topic"}},
		{"unknown type with valid topic", `{"meetingTypeId":"missing","start":"2026-12-14T10:00:00Z","topic":"Тема"}`, 404, "meeting_type_not_found", nil},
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

func TestCreateBookingWithTopicReturnsTrimmedTopic(t *testing.T) {
	_, srv := openAvailabilityServer(t, weekdaySchedule(t, "UTC"), time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC))
	url := srv.URL + "/api/bookings"

	resp := postJSON(t, url, `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00Z","topic":"  Обсуждение стратегии тестирования нового API  "}`)

	assertJSONResponse(t, resp, http.StatusCreated)
	if resp.body["topic"] != "Обсуждение стратегии тестирования нового API" {
		t.Errorf("topic = %#v, want the trimmed topic", resp.body["topic"])
	}
	if len(resp.body) != 5 {
		t.Errorf("booking keys = %#v, want id, start, end, meetingType and topic", resp.body)
	}

	markup := postJSON(t, url, `{"meetingTypeId":"intro","start":"2026-12-14T11:00:00Z","topic":"<b>Тема</b> разговора"}`)
	assertJSONResponse(t, markup, http.StatusCreated)
	if markup.body["topic"] != "<b>Тема</b> разговора" {
		t.Errorf("topic = %#v, want markup kept as plain text", markup.body["topic"])
	}

	availability := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")
	assertJSONResponse(t, availability, http.StatusOK)
	for _, slot := range slotsOfDay(t, dayByDate(t, decodeDays(t, availability.body), "2026-12-14")) {
		if slot["start"] == "2026-12-14T10:00:00+00:00" || slot["start"] == "2026-12-14T11:00:00+00:00" {
			t.Fatal("booking with topic still offered by availability")
		}
	}
}

func TestCreateBookingTopicAbsentVariantsCreateBookings(t *testing.T) {
	_, srv := openAvailabilityServer(t, weekdaySchedule(t, "UTC"), time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC))
	url := srv.URL + "/api/bookings"
	bodies := []string{
		`{"meetingTypeId":"intro","start":"2026-12-14T10:00:00Z"}`,
		`{"meetingTypeId":"intro","start":"2026-12-14T10:30:00Z","topic":null}`,
		`{"meetingTypeId":"intro","start":"2026-12-14T11:00:00Z","topic":""}`,
		`{"meetingTypeId":"intro","start":"2026-12-14T11:30:00Z","topic":" \t\n "}`,
	}
	for _, body := range bodies {
		resp := postJSON(t, url, body)
		assertJSONResponse(t, resp, http.StatusCreated)
		if len(resp.body) != 5 || resp.body["topic"] != nil {
			t.Errorf("body %s: response = %#v, want a created booking without topic", body, resp.body)
		}
	}
	availability := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")
	assertJSONResponse(t, availability, http.StatusOK)
	starts := make(map[string]bool)
	for _, slot := range slotsOfDay(t, dayByDate(t, decodeDays(t, availability.body), "2026-12-14")) {
		start, _ := slot["start"].(string)
		starts[start] = true
	}
	for _, booked := range []string{
		"2026-12-14T10:00:00+00:00",
		"2026-12-14T10:30:00+00:00",
		"2026-12-14T11:00:00+00:00",
		"2026-12-14T11:30:00+00:00",
	} {
		if starts[booked] {
			t.Errorf("slot %s still offered, want the booking without topic created", booked)
		}
	}
}

func TestCreateBookingTopicUnicodeLimits(t *testing.T) {
	_, srv := openAvailabilityServer(t, weekdaySchedule(t, "UTC"), time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC))
	url := srv.URL + "/api/bookings"
	exact := strings.Repeat("題", 200)

	accepted := postJSON(t, url, `{"meetingTypeId":"intro","start":"2026-12-14T10:00:00Z","topic":"`+exact+`"}`)
	assertJSONResponse(t, accepted, http.StatusCreated)
	if accepted.body["topic"] != exact {
		t.Errorf("topic of 200 code points = %#v, want the exact topic", accepted.body["topic"])
	}

	padded := postJSON(t, url, `{"meetingTypeId":"intro","start":"2026-12-14T10:30:00Z","topic":"  `+exact+`  "}`)
	assertJSONResponse(t, padded, http.StatusCreated)
	if padded.body["topic"] != exact {
		t.Errorf("padded topic of 200 code points = %#v, want the trimmed topic", padded.body["topic"])
	}

	for _, tc := range []struct{ name, topic string }{
		{"201 code points", strings.Repeat("題", 201)},
		{"201 emoji code points", strings.Repeat("🚀", 201)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := postJSON(t, url, `{"meetingTypeId":"intro","start":"2026-12-14T11:00:00Z","topic":"`+tc.topic+`"}`)
			assertBookingError(t, resp, http.StatusUnprocessableEntity, "validation_failed", "topic")
		})
	}

	availability := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types/intro/availability")
	assertJSONResponse(t, availability, http.StatusOK)
	starts := make(map[string]bool)
	for _, slot := range slotsOfDay(t, dayByDate(t, decodeDays(t, availability.body), "2026-12-14")) {
		start, _ := slot["start"].(string)
		starts[start] = true
	}
	if !starts["2026-12-14T11:00:00+00:00"] {
		t.Error("slot rejected by topic validation is no longer offered")
	}
	for _, booked := range []string{"2026-12-14T10:00:00+00:00", "2026-12-14T10:30:00+00:00"} {
		if starts[booked] {
			t.Errorf("slot %s still offered, want the accepted booking created", booked)
		}
	}
}
