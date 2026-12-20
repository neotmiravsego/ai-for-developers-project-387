package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

func TestResetCannotWipeAnUnmarkedDatabase(t *testing.T) {
	dir, err := os.MkdirTemp("", "calendar-e2e-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "calendar.db")
	t.Setenv("E2E_RUN_TOKEN", strings.Repeat("a", 64))
	db, err := storage.OpenSQLite(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := storage.NewMeetingTypeStore(db)
	ctx := context.Background()
	if err := store.CreateMeetingType(ctx, domain.MeetingType{ID: "keep", Name: "Keep", DurationMinutes: 30, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if err := run(path, "empty", "", ""); err == nil {
		t.Error("reset accepted an unmarked database even in a correctly named temporary directory")
	}
	if _, found, err := store.GetMeetingType(ctx, "keep"); err != nil || !found {
		t.Fatalf("original meeting type disappeared: found = %v, error = %v", found, err)
	}
}
