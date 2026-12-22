package storage

import (
	"context"
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

// CreateBooking atomically checks and reserves an interval across all meeting types.
func (s *BookingStore) CreateBooking(ctx context.Context, meetingTypeID string, start time.Time, topic string, schedule domain.Schedule, now func() time.Time) (domain.Booking, error) {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return domain.Booking{}, fmt.Errorf("reserve booking connection: %w", err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		// Cancellation can race with the driver's successful execution of BEGIN.
		if ctx.Err() != nil {
			discardBookingConnection(conn)
		}
		return domain.Booking{}, fmt.Errorf("begin booking: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			// A failed COMMIT can leave SQLite's transaction open. Roll it back on
			// the same connection, even if the request context has been canceled.
			if _, err := conn.ExecContext(context.Background(), "ROLLBACK"); err != nil {
				discardBookingConnection(conn)
			}
		}
	}()

	requestTime := now()
	meetingType, found, err := getMeetingType(ctx, conn, meetingTypeID)
	if err != nil {
		return domain.Booking{}, err
	}
	if !found {
		return domain.Booking{}, domain.ErrMeetingTypeNotFound
	}
	end, valid := domain.BookingEnd(requestTime, schedule, meetingType.DurationMinutes, start)
	if !valid {
		return domain.Booking{}, domain.ErrInvalidBookingStart
	}
	startValue, endValue := formatStorageTime(start), formatStorageTime(end)
	var occupied bool
	if err := conn.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM bookings WHERE start_at < ? AND end_at > ?
	)`, endValue, startValue).Scan(&occupied); err != nil {
		return domain.Booking{}, fmt.Errorf("check booking overlap: %w", err)
	}
	if occupied {
		return domain.Booking{}, domain.ErrSlotTaken
	}
	var idBytes [16]byte
	if _, err := rand.Read(idBytes[:]); err != nil {
		return domain.Booking{}, fmt.Errorf("generate booking id: %w", err)
	}
	id := hex.EncodeToString(idBytes[:])
	if _, err := conn.ExecContext(ctx, `INSERT INTO bookings (id, meeting_type_id, start_at, end_at, topic) VALUES (?, ?, ?, ?, ?)`, id, meetingTypeID, startValue, endValue, topic); err != nil {
		return domain.Booking{}, fmt.Errorf("insert booking: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return domain.Booking{}, err
	}
	// Let a started COMMIT finish so cancellation cannot obscure its result.
	if _, err := conn.ExecContext(context.Background(), "COMMIT"); err != nil {
		return domain.Booking{}, fmt.Errorf("commit booking: %w", err)
	}
	committed = true
	return domain.Booking{ID: id, Start: start, End: end, MeetingType: meetingType, Topic: topic}, nil
}

func discardBookingConnection(conn *sql.Conn) {
	_ = conn.Raw(func(_ any) error { return driver.ErrBadConn })
}
