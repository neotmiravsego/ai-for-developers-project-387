package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

// ListPastBookings returns a descending page and an exclusive continuation key if more rows exist.
func (s *BookingStore) ListPastBookings(ctx context.Context, now time.Time, limit int, cursor *domain.BookingCursor) ([]domain.Booking, *domain.BookingCursor, error) {
	query := `SELECT b.id, b.start_at, b.end_at, m.id, m.name, m.description, m.duration_minutes
		FROM bookings b JOIN meeting_types m ON m.id = b.meeting_type_id
		WHERE b.end_at <= ?`
	args := []any{formatStorageTime(now)}
	if cursor != nil {
		query += ` AND (b.start_at, b.id) < (?, ?)`
		args = append(args, formatStorageTime(cursor.Start), cursor.ID)
	}
	query += ` ORDER BY b.start_at DESC, b.id DESC LIMIT ?`
	rows, err := s.db.QueryContext(ctx, query, append(args, limit+1)...)
	if err != nil {
		return nil, nil, fmt.Errorf("query past bookings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]domain.Booking, 0, limit+1)
	for rows.Next() {
		var booking domain.Booking
		var start, end string
		m := &booking.MeetingType
		if err := rows.Scan(&booking.ID, &start, &end, &m.ID, &m.Name, &m.Description, &m.DurationMinutes); err != nil {
			return nil, nil, fmt.Errorf("scan past booking: %w", err)
		}
		booking.Start, err = parseStorageTime(start)
		if err != nil {
			return nil, nil, fmt.Errorf("parse past booking start: %w", err)
		}
		booking.End, err = parseStorageTime(end)
		if err != nil {
			return nil, nil, fmt.Errorf("parse past booking end: %w", err)
		}
		items = append(items, booking)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate past bookings: %w", err)
	}
	if len(items) <= limit {
		return items, nil, nil
	}
	last := items[limit-1]
	return items[:limit], &domain.BookingCursor{Start: last.Start, ID: last.ID}, nil
}
