package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunRejectsUnreadableIndexBeforeOpeningDatabase(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(t.TempDir(), "calendar.db")
	t.Setenv("STATIC_DIR", dir)
	t.Setenv("DB_PATH", db)
	t.Setenv("PORT", "invalid")
	if err := run(); err == nil || !strings.Contains(err.Error(), "index.html") {
		t.Fatalf("missing index: %v", err)
	}
	if os.Geteuid() == 0 {
		t.Skip("root bypasses file permissions")
	}
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("SPA"), 0); err != nil {
		t.Fatal(err)
	}
	if err := run(); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("unreadable index: %v", err)
	}
	if _, err := os.Stat(db); !os.IsNotExist(err) {
		t.Fatalf("expected no database, stat: %v", err)
	}
}

func TestRunRejectsInvalidScheduleBeforeOpeningDatabase(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "calendar.db")
	t.Setenv("SCHEDULE_TZ", "Europe/Moscow")
	t.Setenv("WORK_START", "9:00")
	t.Setenv("WORK_END", "18:00")
	t.Setenv("WORK_DAYS", "mon,tue,wed,thu,fri")
	t.Setenv("DB_PATH", databasePath)

	err := run()
	if err == nil || !strings.Contains(err.Error(), "WORK_START") {
		t.Fatalf("run error = %v, want named WORK_START configuration error", err)
	}
	if _, statErr := os.Stat(databasePath); !os.IsNotExist(statErr) {
		t.Errorf("database path %q exists after invalid configuration; database must not be opened", databasePath)
	}
}

func TestRunRejectsEmptyDBPathWithoutOpeningDefaultDatabase(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("SCHEDULE_TZ", "Europe/Moscow")
	t.Setenv("WORK_START", "09:00")
	t.Setenv("WORK_END", "18:00")
	t.Setenv("WORK_DAYS", "mon,tue,wed,thu,fri")
	t.Setenv("DB_PATH", "")
	t.Setenv("PORT", "bogus port")
	if err := run(); err == nil || !strings.Contains(err.Error(), "DB_PATH") || !strings.Contains(err.Error(), "empty") {
		t.Errorf("run error = %v, want DB_PATH and empty reason", err)
	}
	if _, err := os.Stat("data"); !os.IsNotExist(err) {
		t.Fatalf("default database directory must not be created: %v", err)
	}
}
