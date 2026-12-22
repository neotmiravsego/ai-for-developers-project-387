// Package storage provides SQLite persistence for the calendar domain.
package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

// Triggers also protect existing catalogs whose original CHECK did not test the stored type.
const meetingTypeSchema = `CREATE TABLE IF NOT EXISTS meeting_types (
	id TEXT PRIMARY KEY NOT NULL,
	name TEXT NOT NULL,
	description TEXT NOT NULL,
	duration_minutes INTEGER NOT NULL CHECK (
		typeof(duration_minutes) = 'integer'
		AND duration_minutes >= 15
		AND duration_minutes <= 480
		AND duration_minutes % 15 = 0
	),
	created_at TEXT NOT NULL
);
CREATE TRIGGER IF NOT EXISTS meeting_types_integer_duration_on_insert
AFTER INSERT ON meeting_types WHEN typeof(NEW.duration_minutes) != 'integer'
BEGIN
	SELECT RAISE(ABORT, 'duration_minutes must be an integer');
END;
CREATE TRIGGER IF NOT EXISTS meeting_types_integer_duration_on_update
AFTER UPDATE OF duration_minutes ON meeting_types WHEN typeof(NEW.duration_minutes) != 'integer'
BEGIN
	SELECT RAISE(ABORT, 'duration_minutes must be an integer');
END;
CREATE TABLE IF NOT EXISTS bookings (
	id TEXT PRIMARY KEY NOT NULL,
	meeting_type_id TEXT NOT NULL REFERENCES meeting_types(id),
	start_at TEXT NOT NULL,
	end_at TEXT NOT NULL,
	topic TEXT NOT NULL DEFAULT '',
	CHECK (end_at > start_at)
);
CREATE INDEX IF NOT EXISTS idx_bookings_start_end ON bookings(start_at, end_at);
CREATE INDEX IF NOT EXISTS idx_bookings_end_start ON bookings(end_at, start_at);`

const storageTimeLayout = "2006-01-02T15:04:05Z"
const catalogTimeLayout = "2006-01-02T15:04:05.000000000Z"

// OpenSQLite opens an isolated SQLite file and applies the current schema.
func OpenSQLite(path string) (*sql.DB, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve SQLite path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o750); err != nil {
		return nil, fmt.Errorf("create SQLite directory: %w", err)
	}

	dsn := &url.URL{Scheme: "file", Path: absolutePath}
	query := dsn.Query()
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", "journal_mode(DELETE)")
	dsn.RawQuery = query.Encode()

	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, fmt.Errorf("open SQLite: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("connect SQLite: %w", err)
	}
	if _, err := db.Exec(meetingTypeSchema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply SQLite schema: %w", err)
	}
	if err := ensureBookingTopicColumn(db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate SQLite bookings: %w", err)
	}
	return db, nil
}

// ensureBookingTopicColumn adds the topic column to databases created before
// the topic existed. CREATE TABLE IF NOT EXISTS cannot extend an existing
// table, so the migration runs as a separate step guarded against re-application.
func ensureBookingTopicColumn(db *sql.DB) error {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('bookings') WHERE name = 'topic'`).Scan(&count); err != nil {
		return fmt.Errorf("inspect bookings columns: %w", err)
	}
	if count != 0 {
		return nil
	}
	if _, err := db.Exec(`ALTER TABLE bookings ADD COLUMN topic TEXT NOT NULL DEFAULT ''`); err != nil {
		return fmt.Errorf("add booking topic column: %w", err)
	}
	return nil
}

// MeetingTypeStore reads meeting types from SQLite.
type MeetingTypeStore struct {
	db *sql.DB
}

// NewMeetingTypeStore creates a SQLite meeting type repository.
func NewMeetingTypeStore(db *sql.DB) *MeetingTypeStore {
	return &MeetingTypeStore{db: db}
}

// CreateMeetingType inserts a new meeting type and preserves primary-key conflicts.
func (s *MeetingTypeStore) CreateMeetingType(ctx context.Context, item domain.MeetingType) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO meeting_types
		(id, name, description, duration_minutes, created_at) VALUES (?, ?, ?, ?, ?)`,
		item.ID, item.Name, item.Description, item.DurationMinutes, item.CreatedAt.UTC().Format(catalogTimeLayout))
	if isMeetingTypePrimaryKeyConflict(err) {
		return domain.ErrMeetingTypeExists
	}
	if err != nil {
		return fmt.Errorf("insert meeting type: %w", err)
	}
	return nil
}

func isMeetingTypePrimaryKeyConflict(err error) bool {
	var sqliteError *sqlite.Error
	if !errors.As(err, &sqliteError) {
		return false
	}
	switch sqliteError.Code() {
	case sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY, sqlite3.SQLITE_CONSTRAINT_UNIQUE:
		return true
	default:
		return false
	}
}

// GetMeetingType returns one meeting type by id.
func (s *MeetingTypeStore) GetMeetingType(ctx context.Context, id string) (domain.MeetingType, bool, error) {
	return getMeetingType(ctx, s.db, id)
}

type rowQuerier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func getMeetingType(ctx context.Context, q rowQuerier, id string) (domain.MeetingType, bool, error) {
	var item domain.MeetingType
	var createdAt string
	err := q.QueryRowContext(ctx, `SELECT id, name, description, duration_minutes, created_at
		FROM meeting_types WHERE id = ?`, id).Scan(
		&item.ID, &item.Name, &item.Description, &item.DurationMinutes, &createdAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.MeetingType{}, false, nil
	}
	if err != nil {
		return domain.MeetingType{}, false, fmt.Errorf("query meeting type: %w", err)
	}
	item.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return domain.MeetingType{}, false, fmt.Errorf("parse meeting type creation time: %w", err)
	}
	return item, true, nil
}

// ListMeetingTypes returns the catalog in stable creation order.
func (s *MeetingTypeStore) ListMeetingTypes(ctx context.Context) ([]domain.MeetingType, error) {
	// Compare seconds and fractional digits separately so older UTC rows
	// written with variable precision sort alongside fixed-width rows.
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, description, duration_minutes, created_at
		FROM meeting_types ORDER BY substr(created_at, 1, 19), rtrim(substr(created_at, 21), 'Z0'), id`)
	if err != nil {
		return nil, fmt.Errorf("query meeting types: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	items := make([]domain.MeetingType, 0)
	for rows.Next() {
		var item domain.MeetingType
		var createdAt string
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.DurationMinutes, &createdAt); err != nil {
			return nil, fmt.Errorf("scan meeting type: %w", err)
		}
		item.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("parse meeting type creation time: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate meeting types: %w", err)
	}
	return items, nil
}
