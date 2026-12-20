package domain

import "time"

// BookingCursor is the exclusive sort key for the next page of past bookings.
type BookingCursor struct {
	Start time.Time
	ID    string
}

// IsPast reports whether the booking has ended at the given instant.
func (b Booking) IsPast(now time.Time) bool {
	return !b.End.After(now)
}
