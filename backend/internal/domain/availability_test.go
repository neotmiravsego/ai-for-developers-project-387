package domain_test

import (
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func loadLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("load location %s: %v", name, err)
	}
	return location
}

func workdaySchedule(t *testing.T, timezone string, startMinutes int, endMinutes int, days ...time.Weekday) domain.Schedule {
	t.Helper()
	workDays := make(map[time.Weekday]bool, len(days))
	for _, day := range days {
		workDays[day] = true
	}
	return domain.Schedule{
		Timezone:         loadLocation(t, timezone),
		WorkStartMinutes: startMinutes,
		WorkEndMinutes:   endMinutes,
		WorkDays:         workDays,
	}
}

func defaultWorkweekSchedule(t *testing.T) domain.Schedule {
	t.Helper()
	return workdaySchedule(t, "Europe/Moscow", 9*60, 18*60,
		time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday)
}

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse time %s: %v", value, err)
	}
	return parsed
}

func dayDates(days []domain.AvailabilityDay) []string {
	dates := make([]string, 0, len(days))
	for _, day := range days {
		dates = append(dates, day.Date)
	}
	return dates
}

func findDay(t *testing.T, days []domain.AvailabilityDay, date string) domain.AvailabilityDay {
	t.Helper()
	for _, day := range days {
		if day.Date == date {
			return day
		}
	}
	t.Fatalf("date %s not found in availability", date)
	return domain.AvailabilityDay{}
}

func TestAvailabilityWindowCalendarDates(t *testing.T) {
	schedule := defaultWorkweekSchedule(t)
	meetingType := domain.MeetingType{DurationMinutes: 30}

	for _, test := range []struct {
		name      string
		now       string
		timezone  string
		wantFirst string
		wantLast  string
	}{
		{name: "month boundary", now: "2026-01-31T10:00:00Z", timezone: "Europe/Moscow", wantFirst: "2026-02-01", wantLast: "2026-02-14"},
		{name: "year boundary", now: "2026-12-20T10:00:00Z", timezone: "Europe/Moscow", wantFirst: "2026-12-21", wantLast: "2027-01-03"},
		{name: "one second before local midnight", now: "2026-12-15T20:59:59Z", timezone: "Europe/Moscow", wantFirst: "2026-12-16", wantLast: "2026-12-29"},
		{name: "local midnight shifts window", now: "2026-12-15T21:00:00Z", timezone: "Europe/Moscow", wantFirst: "2026-12-17", wantLast: "2026-12-30"},
		{name: "owner date differs from UTC date", now: "2026-12-31T22:00:00Z", timezone: "Europe/Moscow", wantFirst: "2027-01-02", wantLast: "2027-01-15"},
	} {
		t.Run(test.name, func(t *testing.T) {
			activeSchedule := schedule
			if test.timezone != "" {
				activeSchedule = workdaySchedule(t, test.timezone, 9*60, 18*60,
					time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday, time.Sunday)
			}
			days := domain.BuildAvailability(mustTime(t, test.now), activeSchedule, meetingType.DurationMinutes, nil)
			dates := dayDates(days)
			if len(dates) != 14 {
				t.Fatalf("dates count = %d, want 14: %v", len(dates), dates)
			}
			if dates[0] != test.wantFirst || dates[13] != test.wantLast {
				t.Errorf("dates = %v, want first %s and last %s", dates, test.wantFirst, test.wantLast)
			}
			for index := 1; index < len(dates); index++ {
				if dates[index] <= dates[index-1] {
					t.Errorf("dates not strictly ascending: %v", dates)
				}
			}
			for _, day := range days {
				if day.Slots == nil {
					t.Errorf("day %s slots = nil, want non-nil slice", day.Date)
				}
			}
		})
	}
}

func TestBookingWindowBoundsRespectLocalDayAndMidnight(t *testing.T) {
	schedule := defaultWorkweekSchedule(t)

	beforeMidnightStart, beforeMidnightEnd := domain.BookingWindowBounds(mustTime(t, "2026-12-15T20:59:59Z"), schedule)
	if !beforeMidnightStart.Equal(mustTime(t, "2026-12-15T21:00:00Z")) {
		t.Errorf("window start before midnight = %s, want 2026-12-15T21:00:00Z", beforeMidnightStart)
	}
	if !beforeMidnightEnd.Equal(mustTime(t, "2026-12-29T21:00:00Z")) {
		t.Errorf("window end before midnight = %s, want 2026-12-29T21:00:00Z", beforeMidnightEnd)
	}

	atMidnightStart, atMidnightEnd := domain.BookingWindowBounds(mustTime(t, "2026-12-15T21:00:00Z"), schedule)
	if !atMidnightStart.Equal(mustTime(t, "2026-12-16T21:00:00Z")) {
		t.Errorf("window start at midnight = %s, want 2026-12-16T21:00:00Z", atMidnightStart)
	}
	if !atMidnightEnd.Equal(mustTime(t, "2026-12-30T21:00:00Z")) {
		t.Errorf("window end at midnight = %s, want 2026-12-30T21:00:00Z", atMidnightEnd)
	}
}

func TestAvailabilityIncludesAllDaysIncludingNonWorkingDays(t *testing.T) {
	schedule := defaultWorkweekSchedule(t)
	now := mustTime(t, "2026-12-13T10:00:00Z")
	days := domain.BuildAvailability(now, schedule, 30, nil)

	working := findDay(t, days, "2026-12-14")
	if len(working.Slots) == 0 {
		t.Fatal("Monday 2026-12-14 has no slots")
	}
	saturday := findDay(t, days, "2026-12-19")
	if len(saturday.Slots) != 0 {
		t.Errorf("Saturday slots = %v, want empty", saturday.Slots)
	}
	sunday := findDay(t, days, "2026-12-20")
	if len(sunday.Slots) != 0 {
		t.Errorf("Sunday slots = %v, want empty", sunday.Slots)
	}
}

func TestAvailabilityGridStartsAtUnroundedWorkStart(t *testing.T) {
	schedule := workdaySchedule(t, "Europe/Moscow", 9*60+7, 18*60,
		time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday)
	now := mustTime(t, "2026-12-13T10:00:00Z")
	days := domain.BuildAvailability(now, schedule, 15, nil)
	day := findDay(t, days, "2026-12-14")

	if len(day.Slots) != 35 {
		t.Fatalf("slot count = %d, want 35", len(day.Slots))
	}
	wantStarts := []string{"09:07", "09:22", "09:37", "17:37"}
	for index, want := range wantStarts {
		slotIndex := index
		if index == len(wantStarts)-1 {
			slotIndex = len(day.Slots) - 1
		}
		got := day.Slots[slotIndex].Start.In(schedule.Timezone).Format("15:04")
		if got != want {
			t.Errorf("slot %d start = %s, want %s", slotIndex, got, want)
		}
	}
	for _, slot := range day.Slots {
		if slot.Start.In(schedule.Timezone).Format("15:04") == "09:15" {
			t.Errorf("slot at 09:15 must not exist when WORK_START is 09:07")
		}
	}
}

func TestAvailabilityStartCountsForDurations(t *testing.T) {
	schedule := defaultWorkweekSchedule(t)
	now := mustTime(t, "2026-12-13T10:00:00Z")

	for _, test := range []struct {
		durationMinutes int32
		wantStarts      int
	}{
		{durationMinutes: 15, wantStarts: 36},
		{durationMinutes: 30, wantStarts: 35},
		{durationMinutes: 45, wantStarts: 34},
		{durationMinutes: 60, wantStarts: 33},
		{durationMinutes: 90, wantStarts: 31},
		{durationMinutes: 480, wantStarts: 5},
	} {
		t.Run(time.Duration(test.durationMinutes).String(), func(t *testing.T) {
			days := domain.BuildAvailability(now, schedule, test.durationMinutes, nil)
			day := findDay(t, days, "2026-12-14")
			if len(day.Slots) != test.wantStarts {
				t.Fatalf("slot count for %d minutes = %d, want %d", test.durationMinutes, len(day.Slots), test.wantStarts)
			}
			for _, slot := range day.Slots {
				if !slot.End.Equal(slot.Start.Add(time.Duration(test.durationMinutes) * time.Minute)) {
					t.Errorf("slot %s duration differs from %d absolute minutes", slot.Start, test.durationMinutes)
				}
			}
			last := day.Slots[len(day.Slots)-1]
			if got, want := last.End.In(schedule.Timezone).Format("15:04"), "18:00"; got != want {
				t.Errorf("last slot end = %s, want %s", got, want)
			}
			for _, slot := range day.Slots {
				startLocal := slot.Start.In(schedule.Timezone)
				if startLocal.Format("15:04") < "09:00" {
					t.Errorf("slot starts before WORK_START: %s", startLocal)
				}
				if slot.End.After(last.End) {
					t.Errorf("slot ends after working day: %s", slot.End)
				}
			}
		})
	}
}

func TestAvailabilityExcludesRemainderShorterThanDurationAndBoundaries(t *testing.T) {
	schedule := defaultWorkweekSchedule(t)
	now := mustTime(t, "2026-12-13T10:00:00Z")

	days := domain.BuildAvailability(now, schedule, 60, nil)
	day := findDay(t, days, "2026-12-14")
	last := day.Slots[len(day.Slots)-1]
	if got := last.Start.In(schedule.Timezone).Format("15:04"); got != "17:00" {
		t.Errorf("last 60-minute slot start = %s, want 17:00", got)
	}
	if got := last.End.In(schedule.Timezone).Format("15:04"); got != "18:00" {
		t.Errorf("last 60-minute slot end = %s, want 18:00", got)
	}
	if len(day.Slots) > 0 && day.Slots[0].Start.In(schedule.Timezone).Format("15:04") != "09:00" {
		t.Errorf("first 60-minute slot start = %s, want 09:00", day.Slots[0].Start.In(schedule.Timezone).Format("15:04"))
	}

	shortDay := workdaySchedule(t, "Europe/Moscow", 9*60, 9*60+45,
		time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday)
	shortDays := domain.BuildAvailability(now, shortDay, 30, nil)
	shortFirst := findDay(t, shortDays, "2026-12-14")
	wantStarts := []string{"09:00", "09:15"}
	if len(shortFirst.Slots) != len(wantStarts) {
		t.Fatalf("short day starts = %v, want 09:00 and 09:15", shortFirst.Slots)
	}
	for index, want := range wantStarts {
		if got := shortFirst.Slots[index].Start.In(shortDay.Timezone).Format("15:04"); got != want {
			t.Errorf("short day slot %d = %s, want %s", index, got, want)
		}
	}
	fits90 := domain.BuildAvailability(now, shortDay, 90, nil)
	if len(findDay(t, fits90, "2026-12-14").Slots) != 0 {
		t.Errorf("90-minute slots in 45-minute day must be empty")
	}
}

func TestSlotStartMustBeStrictlyAfterNow(t *testing.T) {
	schedule := defaultWorkweekSchedule(t)
	start := mustTime(t, "2026-12-14T09:00:00+03:00")

	if _, ok := domain.SlotEndForStart(start, schedule, 30, start); ok {
		t.Errorf("start equal to now must be rejected")
	}
	justBefore := start.Add(-time.Second)
	if _, ok := domain.SlotEndForStart(justBefore, schedule, 30, start); !ok {
		t.Errorf("start one second after now must be accepted")
	}
	after := start.Add(time.Second)
	if _, ok := domain.SlotEndForStart(after, schedule, 30, start); ok {
		t.Errorf("start before now must be rejected")
	}
	earlier := start.Add(-time.Hour)
	if _, ok := domain.SlotEndForStart(earlier, schedule, 30, start); !ok {
		t.Errorf("future start must be accepted")
	}
}

func TestIntervalsOverlapUsesHalfOpenSemantics(t *testing.T) {
	base := mustTime(t, "2026-12-14T10:00:00Z")
	for _, test := range []struct {
		name        string
		firstStart  time.Time
		firstEnd    time.Time
		secondStart time.Time
		secondEnd   time.Time
		want        bool
	}{
		{name: "disjoint", firstStart: base, firstEnd: base.Add(time.Hour), secondStart: base.Add(2 * time.Hour), secondEnd: base.Add(3 * time.Hour), want: false},
		{name: "adjacent left", firstStart: base.Add(-time.Hour), firstEnd: base, secondStart: base, secondEnd: base.Add(time.Hour), want: false},
		{name: "adjacent right", firstStart: base, firstEnd: base.Add(time.Hour), secondStart: base.Add(time.Hour), secondEnd: base.Add(2 * time.Hour), want: false},
		{name: "identical", firstStart: base, firstEnd: base.Add(time.Hour), secondStart: base, secondEnd: base.Add(time.Hour), want: true},
		{name: "contained", firstStart: base.Add(10 * time.Minute), firstEnd: base.Add(20 * time.Minute), secondStart: base, secondEnd: base.Add(time.Hour), want: true},
		{name: "containing", firstStart: base, firstEnd: base.Add(time.Hour), secondStart: base.Add(10 * time.Minute), secondEnd: base.Add(20 * time.Minute), want: true},
		{name: "partial left", firstStart: base.Add(-30 * time.Minute), firstEnd: base.Add(30 * time.Minute), secondStart: base, secondEnd: base.Add(time.Hour), want: true},
		{name: "partial right", firstStart: base.Add(30 * time.Minute), firstEnd: base.Add(90 * time.Minute), secondStart: base, secondEnd: base.Add(time.Hour), want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := domain.IntervalsOverlap(test.firstStart, test.firstEnd, test.secondStart, test.secondEnd)
			if got != test.want {
				t.Errorf("overlap = %v, want %v", got, test.want)
			}
		})
	}
}

func TestAvailabilityHidesOverlapsWithSharedBookingsForAnyDuration(t *testing.T) {
	schedule := defaultWorkweekSchedule(t)
	now := mustTime(t, "2026-12-13T10:00:00Z")
	booking := domain.BookingInterval{
		Start: mustTime(t, "2026-12-14T10:00:00+03:00"),
		End:   mustTime(t, "2026-12-14T10:30:00+03:00"),
	}

	days30 := domain.BuildAvailability(now, schedule, 30, []domain.BookingInterval{booking})
	starts30 := map[string]bool{}
	for _, slot := range findDay(t, days30, "2026-12-14").Slots {
		starts30[slot.Start.In(schedule.Timezone).Format("15:04")] = true
	}
	for _, blocked := range []string{"09:45", "10:00", "10:15"} {
		if starts30[blocked] {
			t.Errorf("30-minute slot %s must be hidden by booking 10:00-10:30", blocked)
		}
	}
	for _, free := range []string{"09:30", "10:30", "10:45"} {
		if !starts30[free] {
			t.Errorf("30-minute slot %s must remain available", free)
		}
	}

	days60 := domain.BuildAvailability(now, schedule, 60, []domain.BookingInterval{booking})
	starts60 := map[string]bool{}
	for _, slot := range findDay(t, days60, "2026-12-14").Slots {
		starts60[slot.Start.In(schedule.Timezone).Format("15:04")] = true
	}
	if !starts60["09:00"] {
		t.Errorf("60-minute slot 09:00-10:00 is adjacent and must remain available")
	}
	if starts60["09:15"] || starts60["10:00"] {
		t.Errorf("overlapping 60-minute slots must be hidden: %v", starts60)
	}

	days15 := domain.BuildAvailability(now, schedule, 15, []domain.BookingInterval{booking})
	starts15 := map[string]bool{}
	for _, slot := range findDay(t, days15, "2026-12-14").Slots {
		starts15[slot.Start.In(schedule.Timezone).Format("15:04")] = true
	}
	if starts15["10:15"] {
		t.Errorf("15-minute slot 10:15-10:30 overlaps at its end and must be hidden")
	}
	if !starts15["10:30"] {
		t.Errorf("15-minute slot at 10:30 is adjacent and must remain available")
	}

	differentType := domain.BuildAvailability(now, schedule, 45, []domain.BookingInterval{booking})
	if len(findDay(t, differentType, "2026-12-14").Slots) == 0 {
		t.Errorf("availability for another duration must be computed against the same occupancy")
	}
}

func TestAvailabilityDSTSpringForwardSkipsNonexistentAndUsesAbsoluteDuration(t *testing.T) {
	schedule := workdaySchedule(t, "Europe/Berlin", 1*60, 4*60, time.Sunday)
	now := mustTime(t, "2026-03-28T12:00:00+01:00")
	days := domain.BuildAvailability(now, schedule, 30, nil)
	day := findDay(t, days, "2026-03-29")

	var starts []string
	for _, slot := range day.Slots {
		starts = append(starts, slot.Start.In(schedule.Timezone).Format("15:04-07:00"))
	}
	want := []string{
		"01:00+01:00",
		"01:15+01:00",
		"01:30+01:00",
		"01:45+01:00",
		"03:00+02:00",
		"03:15+02:00",
		"03:30+02:00",
	}
	if len(starts) != len(want) {
		t.Fatalf("DST spring starts = %v, want %v", starts, want)
	}
	for index := range want {
		if starts[index] != want[index] {
			t.Errorf("spring start %d = %s, want %s", index, starts[index], want[index])
		}
	}
	crossing := day.Slots[3]
	if got := crossing.Start.In(schedule.Timezone).Format("15:04-07:00"); got != "01:45+01:00" {
		t.Errorf("crossing slot start = %s, want 01:45+01:00", got)
	}
	if got := crossing.End.In(schedule.Timezone).Format("15:04-07:00"); got != "03:15+02:00" {
		t.Errorf("crossing slot end = %s, want 03:15+02:00", got)
	}
	if crossing.End.Sub(crossing.Start) != 30*time.Minute {
		t.Errorf("crossing slot absolute duration = %s, want 30m", crossing.End.Sub(crossing.Start))
	}
}

func TestAvailabilityDSTSpringForwardNonexistentBoundaryResolvesToGapEnd(t *testing.T) {
	schedule := workdaySchedule(t, "Europe/Berlin", 2*60, 4*60, time.Sunday)
	now := mustTime(t, "2026-03-28T12:00:00+01:00")
	day := findDay(t, domain.BuildAvailability(now, schedule, 60, nil), "2026-03-29")
	if len(day.Slots) != 1 {
		t.Fatalf("slots = %v, want exactly 03:00-04:00", day.Slots)
	}
	if got := day.Slots[0].Start.In(schedule.Timezone).Format("15:04-07:00"); got != "03:00+02:00" {
		t.Errorf("slot start = %s, want 03:00+02:00", got)
	}
	if got := day.Slots[0].End.In(schedule.Timezone).Format("15:04-07:00"); got != "04:00+02:00" {
		t.Errorf("slot end = %s, want 04:00+02:00", got)
	}
}

func TestAvailabilityDSTFallBackUsesFirstAmbiguousOccurrence(t *testing.T) {
	schedule := workdaySchedule(t, "Europe/Berlin", 1*60, 3*60+30, time.Sunday)
	now := mustTime(t, "2026-10-24T12:00:00+02:00")
	day := findDay(t, domain.BuildAvailability(now, schedule, 30, nil), "2026-10-25")

	starts := map[string]string{}
	for _, slot := range day.Slots {
		starts[slot.Start.In(schedule.Timezone).Format("15:04")] = slot.Start.In(schedule.Timezone).Format("15:04-07:00")
	}
	if got := starts["02:00"]; got != "02:00+02:00" {
		t.Errorf("ambiguous 02:00 start = %s, want first occurrence 02:00+02:00", got)
	}
	if got := starts["02:45"]; got != "02:45+02:00" {
		t.Errorf("ambiguous 02:45 start = %s, want first occurrence 02:45+02:00", got)
	}
	if got := starts["03:00"]; got != "03:00+01:00" {
		t.Errorf("unambiguous 03:00 start = %s, want 03:00+01:00", got)
	}
	for index := 1; index < len(day.Slots); index++ {
		if !day.Slots[index].Start.After(day.Slots[index-1].Start) {
			t.Errorf("slots are not ascending by instant: %v", day.Slots)
		}
	}
	ambiguousSlot := day.Slots[0]
	for _, slot := range day.Slots {
		if slot.Start.In(schedule.Timezone).Format("15:04") == "02:45" {
			ambiguousSlot = slot
		}
	}
	if ambiguousSlot.End.Sub(ambiguousSlot.Start) != 30*time.Minute {
		t.Errorf("ambiguous slot duration = %s, want 30m", ambiguousSlot.End.Sub(ambiguousSlot.Start))
	}
	if got := ambiguousSlot.End.In(schedule.Timezone).Format("15:04-07:00"); got != "02:15+01:00" {
		t.Errorf("ambiguous slot end = %s, want 02:15+01:00", got)
	}
}

func TestAvailabilityDSTMidnightBoundaryResolvesToFirstExistingMoment(t *testing.T) {
	location := loadLocation(t, "America/Sao_Paulo")
	schedule := domain.Schedule{
		Timezone:         location,
		WorkStartMinutes: 0,
		WorkEndMinutes:   2 * 60,
		WorkDays:         map[time.Weekday]bool{time.Sunday: true},
	}
	now := mustTime(t, "2018-11-03T12:00:00-03:00")
	windowStart, windowEnd := domain.BookingWindowBounds(now, schedule)
	if !windowStart.Equal(mustTime(t, "2018-11-04T01:00:00-02:00")) {
		t.Errorf("window start on midnight gap = %s, want 2018-11-04T01:00:00-02:00", windowStart)
	}
	if !windowEnd.Equal(mustTime(t, "2018-11-18T00:00:00-02:00")) {
		t.Errorf("window end = %s, want 2018-11-18T00:00:00-02:00", windowEnd)
	}

	day := findDay(t, domain.BuildAvailability(now, schedule, 60, nil), "2018-11-04")
	if len(day.Slots) != 1 {
		t.Fatalf("slots on midnight gap day = %v, want exactly one 01:00-02:00", day.Slots)
	}
	if got := day.Slots[0].Start.In(location).Format("15:04-07:00"); got != "01:00-02:00" {
		t.Errorf("slot start = %s, want 01:00-02:00", got)
	}
}

func TestAvailabilityIndependentOfNowRepresentation(t *testing.T) {
	schedule := defaultWorkweekSchedule(t)
	instant := mustTime(t, "2026-12-15T10:00:00Z")

	first := domain.BuildAvailability(instant, schedule, 30, nil)
	second := domain.BuildAvailability(instant.In(loadLocation(t, "America/New_York")), schedule, 30, nil)
	if len(first) != len(second) {
		t.Fatalf("day counts differ: %d vs %d", len(first), len(second))
	}
	for dayIndex := range first {
		if first[dayIndex].Date != second[dayIndex].Date || len(first[dayIndex].Slots) != len(second[dayIndex].Slots) {
			t.Fatalf("day %d differs between now representations", dayIndex)
		}
		for slotIndex := range first[dayIndex].Slots {
			if !first[dayIndex].Slots[slotIndex].Start.Equal(second[dayIndex].Slots[slotIndex].Start) {
				t.Errorf("slot %d/%d differs between now representations", dayIndex, slotIndex)
			}
		}
	}
}
