package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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

type failingMeetingTypeRepository struct{}

func (failingMeetingTypeRepository) ListMeetingTypes(context.Context) ([]domain.MeetingType, error) {
	return nil, errors.New("secret SQL failure")
}

func (failingMeetingTypeRepository) GetMeetingType(context.Context, string) (domain.MeetingType, bool, error) {
	return domain.MeetingType{}, false, errors.New("secret SQL failure")
}

func (failingMeetingTypeRepository) CreateMeetingType(context.Context, domain.MeetingType) error {
	return errors.New("secret SQL failure")
}

func testSchedule(t *testing.T) domain.Schedule {
	t.Helper()
	schedule, err := domain.LoadSchedule(func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatalf("load default schedule: %v", err)
	}
	return schedule
}

type apiResponse struct {
	status int
	header http.Header
	body   map[string]any
}

func openCatalogServer(t *testing.T) (*sql.DB, *httptest.Server) {
	t.Helper()
	db, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatalf("open SQLite: %v", err)
	}
	srv := httptest.NewServer(NewRouter(storage.NewMeetingTypeStore(db), storage.NewBookingStore(db), testSchedule(t), time.Now))
	t.Cleanup(func() {
		srv.Close()
		if err := db.Close(); err != nil {
			t.Errorf("close SQLite: %v", err)
		}
	})
	return db, srv
}

func requestAPI(t *testing.T, method string, url string) apiResponse {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("perform request: %v", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close response body: %v", err)
		}
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatalf("decode response body %q: %v", body, err)
	}
	return apiResponse{status: resp.StatusCode, header: resp.Header, body: decoded}
}

func assertJSONResponse(t *testing.T, resp apiResponse, status int) {
	t.Helper()
	if resp.status != status {
		t.Errorf("status code = %d, want %d", resp.status, status)
	}
	if got := resp.header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json; charset=utf-8", got)
	}
}

func TestListMeetingTypesEmpty(t *testing.T) {
	_, srv := openCatalogServer(t)

	resp := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types")

	assertJSONResponse(t, resp, http.StatusOK)
	items, ok := resp.body["items"].([]any)
	if !ok || items == nil || len(items) != 0 || len(resp.body) != 1 {
		t.Errorf("body = %#v, want exactly a non-null empty items array", resp.body)
	}
}

func TestListMeetingTypesFilled(t *testing.T) {
	db, srv := openCatalogServer(t)
	if _, err := db.Exec(
		`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('intro', 'Знакомство', '', 30, '2026-01-01T10:00:00Z')`,
	); err != nil {
		t.Fatalf("insert meeting type: %v", err)
	}

	resp := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types")

	assertJSONResponse(t, resp, http.StatusOK)
	want := map[string]any{
		"items": []any{
			map[string]any{
				"id":              "intro",
				"name":            "Знакомство",
				"description":     "",
				"durationMinutes": float64(30),
			},
		},
	}
	if !reflect.DeepEqual(resp.body, want) {
		t.Errorf("body = %#v, want %#v", resp.body, want)
	}
}

func TestListMeetingTypesStorageFailure(t *testing.T) {
	srv := httptest.NewServer(NewRouter(failingMeetingTypeRepository{}, storage.NewBookingStore(nil), testSchedule(t), time.Now))
	t.Cleanup(srv.Close)

	resp := requestAPI(t, http.MethodGet, srv.URL+"/api/meeting-types")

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

func TestRoutingErrors(t *testing.T) {
	_, srv := openCatalogServer(t)

	for _, test := range []struct {
		name   string
		method string
		path   string
		status int
		code   string
		allow  string
	}{
		{name: "unknown route", method: http.MethodGet, path: "/api/unknown", status: http.StatusNotFound, code: "not_found"},
		{name: "wrong method", method: http.MethodPut, path: "/api/meeting-types", status: http.StatusMethodNotAllowed, code: "method_not_allowed", allow: "GET, HEAD, POST"},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := requestAPI(t, test.method, srv.URL+test.path)

			assertJSONResponse(t, resp, test.status)
			if got := resp.header.Get("Allow"); got != test.allow {
				t.Errorf("Allow = %q, want %q", got, test.allow)
			}
			if resp.body["code"] != test.code || resp.body["message"] == "" || len(resp.body) != 2 {
				t.Errorf("body = %#v, want public %s error", resp.body, test.code)
			}
		})
	}
}
