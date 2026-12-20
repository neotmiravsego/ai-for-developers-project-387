package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

// BookingStore persists bookings and reads occupied intervals from SQLite.
type BookingStore struct {
	db *sql.DB
}

// NewBookingStore creates a SQLite booking repository.
func NewBookingStore(db *sql.DB) *BookingStore {
	return &BookingStore{db: db}
}

// ListBookingsInWindow returns every booking intersecting the half-open window.
func (s *BookingStore) ListBookingsInWindow(ctx context.Context, windowStart time.Time, windowEnd time.Time) ([]domain.BookingInterval, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT start_at, end_at
		FROM bookings
		WHERE start_at < ? AND end_at > ?
		ORDER BY start_at ASC, id ASC`,
		formatStorageTime(windowEnd), formatStorageTime(windowStart))
	if err != nil {
		return nil, fmt.Errorf("query bookings in window: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	intervals := make([]domain.BookingInterval, 0)
	for rows.Next() {
		var startValue string
		var endValue string
		if err := rows.Scan(&startValue, &endValue); err != nil {
			return nil, fmt.Errorf("scan booking interval: %w", err)
		}
		start, err := parseStorageTime(startValue)
		if err != nil {
			return nil, fmt.Errorf("parse booking start: %w", err)
		}
		end, err := parseStorageTime(endValue)
		if err != nil {
			return nil, fmt.Errorf("parse booking end: %w", err)
		}
		intervals = append(intervals, domain.BookingInterval{Start: start, End: end})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate booking intervals: %w", err)
	}
	return intervals, nil
}

func formatStorageTime(value time.Time) string {
	return value.UTC().Format(storageTimeLayout)
}

func parseStorageTime(value string) (time.Time, error) {
	return time.Parse(storageTimeLayout, value)
}
