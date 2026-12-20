package domain_test

import (
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func TestBookingEndSharesAvailabilityRulesAndWindow(t *testing.T) {
	schedule := domain.Schedule{
		Timezone: time.UTC, WorkStartMinutes: 9*60 + 7, WorkEndMinutes: 17*60 + 52,
		WorkDays: map[time.Weekday]bool{time.Monday: true, time.Tuesday: true, time.Wednesday: true},
	}
	now := time.Date(2026, 12, 13, 23, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name              string
		day, hour, minute int
		valid             bool
	}{
		{"same day", 13, 23, 0, false},
		{"first day and non-quarter-hour work grid", 14, 9, 22, true},
		{"off grid", 14, 9, 15, false},
		{"exact end boundary", 14, 17, 22, true},
		{"too late to fit", 14, 17, 37, false},
		{"non-working day", 17, 9, 22, false},
		{"next fourteen-day window", 28, 9, 22, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := time.Date(2026, 12, tc.day, tc.hour, tc.minute, 0, 0, time.UTC)
			end, ok := domain.BookingEnd(now, schedule, 30, start)
			if ok != tc.valid || (ok && end.Sub(start) != 30*time.Minute) {
				t.Errorf("BookingEnd(%s) = %s, %v; want valid=%v with 30 minute duration", start, end, ok, tc.valid)
			}
		})
	}
}
