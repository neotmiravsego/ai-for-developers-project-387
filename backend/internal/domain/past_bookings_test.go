package domain_test

import (
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func TestBookingIsPastAtItsEnd(t *testing.T) {
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		endOffset time.Duration
		past      bool
	}{
		{-time.Nanosecond, true},
		{0, true},
		{time.Nanosecond, false},
	} {
		booking := domain.Booking{Start: now.Add(-time.Hour), End: now.Add(tc.endOffset)}
		if got := booking.IsPast(now); got != tc.past {
			t.Errorf("end offset %s: IsPast = %v, want %v", tc.endOffset, got, tc.past)
		}
	}
}
