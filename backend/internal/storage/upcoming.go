package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

// ListUpcomingBookings returns meetings that have not ended, ordered by start and ID.
func (s *BookingStore) ListUpcomingBookings(ctx context.Context, now time.Time) ([]domain.Booking, error) {
	// SQL bounds the candidates at storage precision; the domain applies the strict cutoff.
	rows, err := s.db.QueryContext(ctx, `SELECT b.id, b.start_at, b.end_at, b.topic,
		t.id, t.name, t.description, t.duration_minutes, t.created_at
		FROM bookings b JOIN meeting_types t ON t.id = b.meeting_type_id
		WHERE b.end_at >= ? ORDER BY b.start_at ASC, b.id ASC`, formatStorageTime(now))
	if err != nil {
		return nil, fmt.Errorf("query upcoming bookings: %w", err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]domain.Booking, 0)
	for rows.Next() {
		var item domain.Booking
		var start, end, createdAt string
		if err := rows.Scan(&item.ID, &start, &end, &item.Topic, &item.MeetingType.ID, &item.MeetingType.Name,
			&item.MeetingType.Description, &item.MeetingType.DurationMinutes, &createdAt); err != nil {
			return nil, fmt.Errorf("scan upcoming booking: %w", err)
		}
		item.End, err = parseStorageTime(end)
		if err != nil {
			return nil, fmt.Errorf("parse booking end: %w", err)
		}
		if !item.IsUpcoming(now) {
			continue
		}
		item.Start, err = parseStorageTime(start)
		if err != nil {
			return nil, fmt.Errorf("parse booking start: %w", err)
		}
		item.MeetingType.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("parse meeting type creation time: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate upcoming bookings: %w", err)
	}
	return items, nil
}
