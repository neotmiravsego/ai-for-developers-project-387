package domain

import (
	"sort"
	"time"
)

// AvailabilitySlot is a bookable absolute interval.
type AvailabilitySlot struct {
	Start time.Time
	End   time.Time
}

// AvailabilityDay is one calendar date of the booking window in owner timezone.
type AvailabilityDay struct {
	Date  string
	Slots []AvailabilitySlot
}

// BookingInterval is a read-only occupied interval used by availability.
type BookingInterval struct {
	Start time.Time
	End   time.Time
}

type civilDate struct {
	Year  int
	Month time.Month
	Day   int
}

func dateFromTime(value time.Time) civilDate {
	return civilDate{Year: value.Year(), Month: value.Month(), Day: value.Day()}
}

func (d civilDate) String() string {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
}

func (d civilDate) AddDays(days int) civilDate {
	return dateFromTime(time.Date(d.Year, d.Month, d.Day+days, 0, 0, 0, 0, time.UTC))
}

func (d civilDate) Weekday() time.Weekday {
	return time.Date(d.Year, d.Month, d.Day, 12, 0, 0, 0, time.UTC).Weekday()
}

func (d civilDate) wallClock(minutes int) time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, minutes, 0, 0, time.UTC)
}

// BookingWindowBounds returns the absolute [windowStart, windowEnd) of the
// fourteen calendar dates D+1..D+14 in the schedule timezone.
func BookingWindowBounds(now time.Time, schedule Schedule) (time.Time, time.Time) {
	location := schedule.Timezone
	today := dateFromTime(now.In(location))
	windowStart := resolveBoundary(today.AddDays(1), 0, location)
	windowEnd := resolveBoundary(today.AddDays(15), 0, location)
	return windowStart, windowEnd
}

// BuildAvailability computes all fourteen days of the booking window in memory.
func BuildAvailability(now time.Time, schedule Schedule, durationMinutes int32, busy []BookingInterval) []AvailabilityDay {
	location := schedule.Timezone
	today := dateFromTime(now.In(location))
	days := make([]AvailabilityDay, 0, 14)
	for offset := 1; offset <= 14; offset++ {
		date := today.AddDays(offset)
		day := AvailabilityDay{Date: date.String(), Slots: make([]AvailabilitySlot, 0)}
		if schedule.WorkDays[date.Weekday()] {
			day.Slots = slotsForDate(now, date, schedule, durationMinutes, busy)
		}
		days = append(days, day)
	}
	return days
}

func slotsForDate(now time.Time, date civilDate, schedule Schedule, durationMinutes int32, busy []BookingInterval) []AvailabilitySlot {
	location := schedule.Timezone
	slots := make([]AvailabilitySlot, 0)
	seen := make(map[time.Time]bool)
	for minutes := schedule.WorkStartMinutes; minutes < schedule.WorkEndMinutes; minutes += 15 {
		candidate, exists := resolveExisting(date, minutes, location)
		if !exists {
			continue
		}
		end, allowed := SlotEndForStart(now, schedule, durationMinutes, candidate)
		if !allowed {
			continue
		}
		if overlapsAny(candidate, end, busy) {
			continue
		}
		if seen[candidate] {
			continue
		}
		seen[candidate] = true
		slots = append(slots, AvailabilitySlot{Start: candidate, End: end})
	}
	sort.SliceStable(slots, func(first, second int) bool {
		return slots[first].Start.Before(slots[second].Start)
	})
	return slots
}

func overlapsAny(start time.Time, end time.Time, busy []BookingInterval) bool {
	for _, interval := range busy {
		if IntervalsOverlap(start, end, interval.Start, interval.End) {
			return true
		}
	}
	return false
}

// SlotEndForStart validates working day, grid, start > now and working bounds
// for a start moment and returns its absolute end. Booking window membership is
// checked by callers.
func SlotEndForStart(now time.Time, schedule Schedule, durationMinutes int32, start time.Time) (time.Time, bool) {
	if !start.After(now) {
		return time.Time{}, false
	}
	location := schedule.Timezone
	localStart := start.In(location)
	if localStart.Second() != 0 || localStart.Nanosecond() != 0 {
		return time.Time{}, false
	}
	date := dateFromTime(localStart)
	if !schedule.WorkDays[date.Weekday()] {
		return time.Time{}, false
	}
	minutes := localStart.Hour()*60 + localStart.Minute()
	if minutes < schedule.WorkStartMinutes || minutes >= schedule.WorkEndMinutes {
		return time.Time{}, false
	}
	if (minutes-schedule.WorkStartMinutes)%15 != 0 {
		return time.Time{}, false
	}
	resolved, exists := resolveExisting(date, minutes, location)
	if !exists || !resolved.Equal(start) {
		return time.Time{}, false
	}
	workStart := resolveBoundary(date, schedule.WorkStartMinutes, location)
	workEnd := resolveBoundary(date, schedule.WorkEndMinutes, location)
	if start.Before(workStart) {
		return time.Time{}, false
	}
	end := start.Add(time.Duration(durationMinutes) * time.Minute)
	if end.After(workEnd) {
		return time.Time{}, false
	}
	return end, true
}

// IntervalsOverlap reports whether two half-open intervals intersect.
func IntervalsOverlap(firstStart time.Time, firstEnd time.Time, secondStart time.Time, secondEnd time.Time) bool {
	return firstStart.Before(secondEnd) && secondStart.Before(firstEnd)
}

func resolveExisting(date civilDate, minutes int, location *time.Location) (time.Time, bool) {
	desiredWall := date.wallClock(minutes)
	candidates := localCandidates(desiredWall, location)
	for _, candidate := range candidates {
		local := candidate.In(location)
		if sameWallClock(local, desiredWall) {
			return candidate, true
		}
	}
	return time.Time{}, false
}

func resolveBoundary(date civilDate, minutes int, location *time.Location) time.Time {
	desiredWall := date.wallClock(minutes)
	if moment, exists := resolveExisting(date, minutes, location); exists {
		return moment
	}
	candidates := localCandidates(desiredWall, location)
	for _, candidate := range candidates {
		local := candidate.In(location)
		if wallClockAsUTC(local).After(desiredWall) {
			start, _ := local.ZoneBounds()
			return start
		}
	}
	return time.Date(date.Year, date.Month, date.Day, 0, minutes, 0, 0, location)
}

func localCandidates(desiredWall time.Time, location *time.Location) []time.Time {
	seenOffsets := make(map[int]bool)
	candidates := make([]time.Time, 0, 2)
	for shift := -18 * time.Hour; shift <= 18*time.Hour; shift += 15 * time.Minute {
		_, offset := desiredWall.Add(shift).In(location).Zone()
		if seenOffsets[offset] {
			continue
		}
		seenOffsets[offset] = true
		candidates = append(candidates, desiredWall.Add(-time.Duration(offset)*time.Second))
	}
	sort.Slice(candidates, func(first, second int) bool {
		return candidates[first].Before(candidates[second])
	})
	return candidates
}

func sameWallClock(local time.Time, desiredWall time.Time) bool {
	return local.Year() == desiredWall.Year() &&
		local.Month() == desiredWall.Month() &&
		local.Day() == desiredWall.Day() &&
		local.Hour() == desiredWall.Hour() &&
		local.Minute() == desiredWall.Minute() &&
		local.Second() == 0 &&
		local.Nanosecond() == 0
}

func wallClockAsUTC(local time.Time) time.Time {
	return time.Date(local.Year(), local.Month(), local.Day(), local.Hour(), local.Minute(), local.Second(), 0, time.UTC)
}
