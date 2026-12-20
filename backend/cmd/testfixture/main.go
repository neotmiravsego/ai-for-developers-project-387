// Command testfixture resets an explicitly selected test database.
package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/storage"
)

const fixtureTimeLayout = "2006-01-02T15:04:05Z"

func main() {
	databasePath := flag.String("db", "", "path to the test SQLite database")
	fixture := flag.String("fixture", "empty", "fixture to load: empty, catalog, empty-window or past-bookings")
	bookingType := flag.String("booking-type", "", "meeting type id for an optional fixture booking")
	bookingStart := flag.String("booking-start", "", "RFC3339 start for an optional fixture booking")
	prepare := flag.Bool("prepare", false, "initialize a new E2E run database")
	flag.Parse()
	if *prepare {
		if err := prepareDatabase(*databasePath); err != nil {
			log.Fatalf("prepare test database: %v", err)
		}
		return
	}
	if err := run(*databasePath, *fixture, *bookingType, *bookingStart); err != nil {
		log.Fatalf("test fixture: %v", err)
	}
}

func run(databasePath string, fixture string, bookingType string, bookingStart string) error {
	path, token, err := testDatabase(databasePath)
	if err != nil {
		return err
	}
	if fixture != "empty" && fixture != "catalog" && fixture != "empty-window" && fixture != "past-bookings" {
		return fmt.Errorf("unknown fixture %q", fixture)
	}
	if (bookingType == "") != (bookingStart == "") {
		return fmt.Errorf("booking-type and booking-start must be provided together")
	}
	var parsedBookingStart time.Time
	if bookingStart != "" {
		parsed, err := time.Parse(time.RFC3339, bookingStart)
		if err != nil {
			return fmt.Errorf("parse booking-start: %w", err)
		}
		parsedBookingStart = parsed
	}

	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("E2E database must be an existing regular file, not a symlink")
	}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return fmt.Errorf("open test database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("close test database: %v", err)
		}
	}()

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin fixture transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()
	var owner string
	if err := tx.QueryRow(`SELECT token FROM e2e_run`).Scan(&owner); err != nil || owner != token {
		return fmt.Errorf("database does not belong to this E2E run")
	}
	if _, err := tx.Exec(`DELETE FROM bookings`); err != nil {
		return fmt.Errorf("reset bookings: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM meeting_types`); err != nil {
		return fmt.Errorf("reset meeting types: %w", err)
	}
	if fixture != "empty" {
		if _, err := tx.Exec(
			`INSERT INTO meeting_types (id, name, description, duration_minutes, created_at) VALUES ('intro', 'Знакомство', '', 30, '2026-01-01T10:00:00Z')`,
		); err != nil {
			return fmt.Errorf("insert catalog fixture: %w", err)
		}
	}
	if fixture == "past-bookings" {
		first := time.Date(2020, time.January, 1, 10, 0, 0, 0, time.UTC)
		for i := range 21 {
			start := first.AddDate(0, 0, i)
			if err := insertBooking(tx, fmt.Sprintf("fixture-past-%02d", i+1), "intro", start, start.Add(30*time.Minute)); err != nil {
				return err
			}
		}
	}
	if fixture == "empty-window" {
		schedule, err := domain.LoadSchedule(os.LookupEnv)
		if err != nil {
			return fmt.Errorf("load schedule for empty-window fixture: %w", err)
		}
		windowStart, windowEnd := domain.BookingWindowBounds(time.Now(), schedule)
		if err := insertBooking(tx, "fixture-window-booking", "intro", windowStart, windowEnd); err != nil {
			return err
		}
	}
	if bookingType != "" {
		duration, err := meetingTypeDuration(tx, bookingType)
		if err != nil {
			return err
		}
		end := parsedBookingStart.Add(time.Duration(duration) * time.Minute)
		if err := insertBooking(tx, "fixture-booking", bookingType, parsedBookingStart, end); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit fixture transaction: %w", err)
	}
	return nil
}

func meetingTypeDuration(tx *sql.Tx, meetingTypeID string) (int32, error) {
	var duration int32
	err := tx.QueryRow(`SELECT duration_minutes FROM meeting_types WHERE id = ?`, meetingTypeID).Scan(&duration)
	if err != nil {
		return 0, fmt.Errorf("load meeting type %q for fixture booking: %w", meetingTypeID, err)
	}
	return duration, nil
}

func insertBooking(tx *sql.Tx, id string, meetingTypeID string, start time.Time, end time.Time) error {
	if _, err := tx.Exec(
		`INSERT INTO bookings (id, meeting_type_id, start_at, end_at) VALUES (?, ?, ?, ?)`,
		id,
		meetingTypeID,
		start.UTC().Format(fixtureTimeLayout),
		end.UTC().Format(fixtureTimeLayout),
	); err != nil {
		return fmt.Errorf("insert fixture booking: %w", err)
	}
	return nil
}

// Only accept the fixed filename in a private, direct child of the system temp directory.
func testDatabase(path string) (string, string, error) {
	token := os.Getenv("E2E_RUN_TOKEN")
	if len(token) != 64 || !filepath.IsAbs(path) || filepath.Base(path) != "calendar.db" {
		return "", "", fmt.Errorf("expected an absolute E2E calendar.db path and E2E_RUN_TOKEN")
	}
	tmp, err := filepath.EvalSymlinks(os.TempDir())
	if err != nil {
		return "", "", err
	}
	dir := filepath.Dir(filepath.Clean(path))
	parent, err := filepath.EvalSymlinks(filepath.Dir(dir))
	if err != nil || parent != tmp || !strings.HasPrefix(filepath.Base(dir), "calendar-e2e-") {
		return "", "", fmt.Errorf("database must be in a calendar-e2e-* run directory under the system temp directory")
	}
	dir = filepath.Join(tmp, filepath.Base(dir))
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 {
		return "", "", fmt.Errorf("E2E run directory must be private and not a symlink")
	}
	return filepath.Join(dir, "calendar.db"), token, nil
}

func prepareDatabase(databasePath string) error {
	path, token, err := testDatabase(databasePath)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("create new test database: %w", err)
	}
	if err := file.Close(); err != nil {
		return err
	}
	db, err := storage.OpenSQLite(path)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(`CREATE TABLE e2e_run (token TEXT NOT NULL)`); err != nil {
		return err
	}
	_, err = db.Exec(`INSERT INTO e2e_run (token) VALUES (?)`, token)
	return err
}
