package domain_test

import (
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func TestBookingIsUpcoming(t *testing.T) {
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name       string
		start, end time.Duration
		want       bool
	}{
		{"finished", -time.Hour, -time.Nanosecond, false},
		{"ends now", -time.Hour, 0, false},
		{"in progress", -time.Hour, time.Nanosecond, true},
		{"future", time.Hour, 2 * time.Hour, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			booking := domain.Booking{Start: now.Add(tc.start), End: now.Add(tc.end)}
			if got := booking.IsUpcoming(now); got != tc.want {
				t.Errorf("IsUpcoming = %t, want %t", got, tc.want)
			}
		})
	}
}
