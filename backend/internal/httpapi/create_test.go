package httpapi

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

func postJSON(t *testing.T, url string, body string) apiResponse {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("perform request: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("decode response body %q: %v", raw, err)
	}
	return apiResponse{status: resp.StatusCode, header: resp.Header, body: decoded}
}

func postMeetingType(t *testing.T, url string, body string) apiResponse {
	t.Helper()
	return postJSON(t, url+"/api/meeting-types", body)
}

func openCatalogServerWithSchedule(t *testing.T, schedule domain.Schedule) (*sql.DB, *httptest.Server) {
	t.Helper()
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatalf("open SQLite: %v", err)
	}
	srv := httptest.NewServer(NewRouter(storage.NewMeetingTypeStore(db), storage.NewBookingStore(db), schedule, time.Now))
	t.Cleanup(func() {
		srv.Close()
		if err := db.Close(); err != nil {
			t.Errorf("close SQLite: %v", err)
		}
	})
	return db, srv
}

func TestCreateMeetingTypeNormalizesAndPersists(t *testing.T) {
	_, srv := openCatalogServer(t)

	resp := postMeetingType(t, srv.URL, `{"id":"intro","name":"  Знакомство  ","description":"  Короткий звонок  ","durationMinutes":30}`)

	assertJSONResponse(t, resp, http.StatusCreated)
	want := map[string]any{
		"id":              "intro",
		"name":            "Знакомство",
		"description":     "Короткий звонок",
		"durationMinutes": float64(30),
	}
	if !reflect.DeepEqual(resp.body, want) {
		t.Errorf("body = %#v, want %#v", resp.body, want)
	}

	catalog := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types")
	assertJSONResponse(t, catalog, http.StatusOK)
	if !reflect.DeepEqual(catalog.body, map[string]any{"items": []any{want}}) {
		t.Errorf("catalog = %#v, want created type", catalog.body)
	}
}

func TestCreateMeetingTypeNormalizesEmptyDescription(t *testing.T) {
	_, srv := openCatalogServer(t)

	for _, body := range []string{
		`{"id":"absent","name":"Без описания","durationMinutes":30}`,
		`{"id":"null","name":"Null","description":null,"durationMinutes":30}`,
		`{"id":"empty","name":"Empty","description":"","durationMinutes":30}`,
		`{"id":"blank","name":"Blank","description":" \t\n ","durationMinutes":30}`,
	} {
		resp := postMeetingType(t, srv.URL, body)
		assertJSONResponse(t, resp, http.StatusCreated)
		if resp.body["description"] != "" {
			t.Errorf("description = %#v, want empty string for body %s", resp.body["description"], body)
		}
	}
}

func TestCreateMeetingTypeReturnsAllFieldErrors(t *testing.T) {
	_, srv := openCatalogServer(t)

	resp := postMeetingType(t, srv.URL, `{"id":"INVALID","name":" ","description":"`+strings.Repeat("d", 501)+`","durationMinutes":16}`)

	assertJSONResponse(t, resp, http.StatusUnprocessableEntity)
	if resp.body["code"] != "validation_failed" || resp.body["message"] == "" {
		t.Errorf("body = %#v, want public validation_failed", resp.body)
	}
	fields, ok := resp.body["fields"].(map[string]any)
	if !ok {
		t.Fatalf("fields = %#v, want object", resp.body["fields"])
	}
	for _, field := range []string{"id", "name", "description", "durationMinutes"} {
		message, ok := fields[field].(string)
		if !ok || message == "" {
			t.Errorf("fields[%s] = %#v, want non-empty message", field, fields[field])
		}
	}
	if len(fields) != 4 {
		t.Errorf("fields = %#v, want exactly four errors", fields)
	}

	catalog := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types")
	assertJSONResponse(t, catalog, http.StatusOK)
	if !reflect.DeepEqual(catalog.body, map[string]any{"items": []any{}}) {
		t.Errorf("catalog = %#v, want no stored type", catalog.body)
	}
}

func TestCreateMeetingTypeDuplicateConflict(t *testing.T) {
	_, srv := openCatalogServer(t)

	first := postMeetingType(t, srv.URL, `{"id":"intro","name":"Знакомство","durationMinutes":30}`)
	assertJSONResponse(t, first, http.StatusCreated)

	duplicate := postMeetingType(t, srv.URL, `{"id":"intro","name":"Другое имя","durationMinutes":60}`)
	assertJSONResponse(t, duplicate, http.StatusConflict)
	if duplicate.body["code"] != "meeting_type_exists" || duplicate.body["message"] == "" || len(duplicate.body) != 2 {
		t.Errorf("body = %#v, want public meeting_type_exists without fields", duplicate.body)
	}

	invalidDuplicate := postMeetingType(t, srv.URL, `{"id":"intro","name":"Знакомство","durationMinutes":16}`)
	assertJSONResponse(t, invalidDuplicate, http.StatusUnprocessableEntity)
	if invalidDuplicate.body["code"] != "validation_failed" {
		t.Errorf("body = %#v, want validation before uniqueness", invalidDuplicate.body)
	}
}

func TestCreateMeetingTypeRejectsInvalidJSON(t *testing.T) {
	_, srv := openCatalogServer(t)

	bodies := []string{
		"",
		"   \n\t ",
		"{",
		"[]",
		`"string"`,
		"null",
		`{"id":`,
		`{"id":"intro","name":"Знакомство","durationMinutes":"30"}`,
		`{"id":"intro","name":"Знакомство","durationMinutes":30.5}`,
		`{"id":"intro","name":"Знакомство","durationMinutes":30} {"extra":true}`,
		`{"id":"intro","name":"Знакомство","durationMinutes":30} trailing`,
		`{"id":"intro","name":"Знакомство","durationMinutes":30,}`,
	}
	for _, body := range bodies {
		t.Run(body, func(t *testing.T) {
			resp := postMeetingType(t, srv.URL, body)

			assertJSONResponse(t, resp, http.StatusBadRequest)
			if resp.body["code"] != "invalid_json" || resp.body["message"] == "" || len(resp.body) != 2 {
				t.Errorf("body = %#v, want public invalid_json", resp.body)
			}
		})
	}
}

func TestCreateMeetingTypeIgnoresUnknownFields(t *testing.T) {
	_, srv := openCatalogServer(t)

	resp := postMeetingType(t, srv.URL, `{"id":"intro","name":"Знакомство","durationMinutes":30,"ID":"overridden","Name":false,"DurationMinutes":{},"createdAt":"2020-01-01T00:00:00Z","end":"2020-01-01T00:30:00Z","unknown":{"nested":true}}`)

	assertJSONResponse(t, resp, http.StatusCreated)
	want := map[string]any{
		"id":              "intro",
		"name":            "Знакомство",
		"description":     "",
		"durationMinutes": float64(30),
	}
	if !reflect.DeepEqual(resp.body, want) {
		t.Errorf("body = %#v, want %#v", resp.body, want)
	}
}

func TestCreateMeetingTypeUsesNominalWorkingDay(t *testing.T) {
	shortDay := domain.Schedule{
		Timezone:         time.UTC,
		WorkStartMinutes: 9 * 60,
		WorkEndMinutes:   9*60 + 15,
		WorkDays:         map[time.Weekday]bool{time.Monday: true},
	}
	_, srv := openCatalogServerWithSchedule(t, shortDay)

	tooLong := postMeetingType(t, srv.URL, `{"id":"long","name":"Долгая","durationMinutes":30}`)
	assertJSONResponse(t, tooLong, http.StatusUnprocessableEntity)
	if fields, ok := tooLong.body["fields"].(map[string]any); !ok || fields["durationMinutes"] == nil {
		t.Errorf("body = %#v, want durationMinutes error", tooLong.body)
	}

	fits := postMeetingType(t, srv.URL, `{"id":"short","name":"Короткая","durationMinutes":15}`)
	assertJSONResponse(t, fits, http.StatusCreated)
}

func TestCreateMeetingTypeStorageFailure(t *testing.T) {
	srv := httptest.NewServer(NewRouter(failingMeetingTypeRepository{}, storage.NewBookingStore(nil), testSchedule(t), time.Now))
	t.Cleanup(srv.Close)

	resp := postMeetingType(t, srv.URL, `{"id":"intro","name":"Знакомство","durationMinutes":30}`)

	assertJSONResponse(t, resp, http.StatusInternalServerError)
	if resp.body["code"] != "internal_error" || resp.body["message"] == "" || len(resp.body) != 2 {
		t.Errorf("body = %#v, want public internal_error", resp.body)
	}
	encoded, err := json.Marshal(resp.body)
	if err != nil {
		t.Fatalf("marshal inspected body: %v", err)
	}
	if strings.Contains(string(encoded), "secret SQL failure") {
		t.Errorf("response leaks storage error: %s", encoded)
	}
}
