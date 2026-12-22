package domain

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrMeetingTypeNotFound means the requested meeting type does not exist.
	ErrMeetingTypeNotFound = errors.New("meeting type not found")
	// ErrInvalidBookingStart means the start is not structurally bookable.
	ErrInvalidBookingStart = errors.New("invalid booking start")
	// ErrSlotTaken means the requested interval overlaps a committed booking.
	ErrSlotTaken = errors.New("slot taken")
)

// Booking is a committed meeting with its absolute start, end and guest topic.
type Booking struct {
	ID          string
	Start       time.Time
	End         time.Time
	MeetingType MeetingType
	// Topic is the trimmed guest topic; empty means no topic.
	Topic string
}

// IsUpcoming includes meetings in progress but excludes those ending at now.
func (b Booking) IsUpcoming(now time.Time) bool {
	return !b.IsPast(now)
}

// BookingRepository reads occupancy, upcoming meetings and history and atomically creates bookings.
type BookingRepository interface {
	ListBookingsInWindow(ctx context.Context, windowStart, windowEnd time.Time) ([]BookingInterval, error)
	ListUpcomingBookings(ctx context.Context, now time.Time) ([]Booking, error)
	// ListPastBookings takes a positive page size and returns an optional continuation key.
	ListPastBookings(ctx context.Context, now time.Time, limit int, cursor *BookingCursor) ([]Booking, *BookingCursor, error)
	// CreateBooking evaluates now only after acquiring the write lock.
	// The topic is the already-normalized guest topic; empty means no topic.
	CreateBooking(ctx context.Context, meetingTypeID string, start time.Time, topic string, schedule Schedule, now func() time.Time) (Booking, error)
}

// BookingEnd validates the calendar window and the same slot rules as availability.
func BookingEnd(now time.Time, schedule Schedule, durationMinutes int32, start time.Time) (time.Time, bool) {
	windowStart, windowEnd := BookingWindowBounds(now, schedule)
	if start.Before(windowStart) || !start.Before(windowEnd) {
		return time.Time{}, false
	}
	return SlotEndForStart(now, schedule, durationMinutes, start)
}
