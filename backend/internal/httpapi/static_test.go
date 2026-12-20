package httpapi

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func TestStaticRouter(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0o750); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{"index.html": "<html>SPA</html>", "assets/app.js": "app()"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(t.TempDir(), "calendar.db")
	if err := os.WriteFile(outside, []byte("private"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "assets/leak.js")); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	h := NewRouter(nil, nil, domain.Schedule{}, nil, root)
	for _, tc := range []struct {
		method, url string
		status      int
		body        string
	}{
		{"GET", "/", 200, "SPA"},
		{"GET", "/book/intro", 200, "SPA"},
		{"GET", "/owner", 200, "SPA"},
		{"GET", "/assets/app.js", 200, "app()"},
		{"GET", "/assets/missing", 404, ""},
		{"GET", "/missing.css", 404, ""},
		{"GET", "/assets/leak.js", 404, ""},
		{"GET", "/%2e%2e/data/calendar.db", 404, ""},
		{"GET", "/api", 404, "not_found"},
		{"GET", "/api/missing", 404, "not_found"},
		{"GET", "/api/health", 200, `"ok"`},
		{"POST", "/api/health", 405, "method_not_allowed"},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, tc.url, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) {
			t.Errorf("%s %s: %d %s", tc.method, tc.url, w.Code, w.Body)
		}
		if strings.HasPrefix(tc.url, "/api") && !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			t.Errorf("%s: expected JSON", tc.url)
		}
		if tc.status == 405 && !strings.Contains(w.Header().Get("Allow"), "GET") {
			t.Error("missing Allow: GET")
		}
	}
}
