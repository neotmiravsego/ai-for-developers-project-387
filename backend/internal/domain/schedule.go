package domain

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	_ "time/tzdata" // Embed IANA timezone data so SCHEDULE_TZ is independent of the host.
)

var clockPattern = regexp.MustCompile(`^(?:[01][0-9]|2[0-3]):[0-5][0-9]$`)

var workDayTokens = map[string]time.Weekday{
	"mon": time.Monday,
	"tue": time.Tuesday,
	"wed": time.Wednesday,
	"thu": time.Thursday,
	"fri": time.Friday,
	"sat": time.Saturday,
	"sun": time.Sunday,
}

// Schedule contains the owner timezone and nominal recurring working hours.
type Schedule struct {
	Timezone         *time.Location
	WorkStartMinutes int
	WorkEndMinutes   int
	WorkDays         map[time.Weekday]bool
}

// WorkingDayMinutes returns the nominal working day length without DST adjustments.
func (s Schedule) WorkingDayMinutes() int {
	return s.WorkEndMinutes - s.WorkStartMinutes
}

// LoadSchedule reads and validates schedule configuration using defaults only for missing variables.
func LoadSchedule(lookup func(string) (string, bool)) (Schedule, error) {
	timezoneName, err := scheduleValue(lookup, "SCHEDULE_TZ", "Europe/Moscow")
	if err != nil {
		return Schedule{}, err
	}
	if timezoneName == "Local" {
		return Schedule{}, fmt.Errorf("SCHEDULE_TZ: Local is not supported; use an IANA timezone")
	}
	if _, err := time.Parse("-07:00", timezoneName); err == nil {
		return Schedule{}, fmt.Errorf("SCHEDULE_TZ: numeric offsets are not supported; use an IANA timezone")
	}
	timezone, err := time.LoadLocation(timezoneName)
	if err != nil {
		return Schedule{}, fmt.Errorf("SCHEDULE_TZ: invalid IANA timezone %q: %w", timezoneName, err)
	}

	startValue, err := scheduleValue(lookup, "WORK_START", "09:00")
	if err != nil {
		return Schedule{}, err
	}
	start, err := parseClock("WORK_START", startValue)
	if err != nil {
		return Schedule{}, err
	}
	endValue, err := scheduleValue(lookup, "WORK_END", "18:00")
	if err != nil {
		return Schedule{}, err
	}
	end, err := parseClock("WORK_END", endValue)
	if err != nil {
		return Schedule{}, err
	}
	if start >= end {
		return Schedule{}, fmt.Errorf("WORK_START: must be earlier than WORK_END within one day")
	}
	if end-start < 15 {
		return Schedule{}, fmt.Errorf("WORK_END: working day must be at least 15 minutes")
	}

	daysValue, err := scheduleValue(lookup, "WORK_DAYS", "mon,tue,wed,thu,fri")
	if err != nil {
		return Schedule{}, err
	}
	days, err := parseWorkDays(daysValue)
	if err != nil {
		return Schedule{}, err
	}
	return Schedule{
		Timezone:         timezone,
		WorkStartMinutes: start,
		WorkEndMinutes:   end,
		WorkDays:         days,
	}, nil
}

func scheduleValue(lookup func(string) (string, bool), name string, defaultValue string) (string, error) {
	value, present := lookup(name)
	if !present {
		return defaultValue, nil
	}
	if value == "" {
		return "", fmt.Errorf("%s: value must not be empty", name)
	}
	return value, nil
}

func parseClock(name string, value string) (int, error) {
	if !clockPattern.MatchString(value) {
		return 0, fmt.Errorf("%s: must use strict 24-hour HH:MM format", name)
	}
	hours := int(value[0]-'0')*10 + int(value[1]-'0')
	minutes := int(value[3]-'0')*10 + int(value[4]-'0')
	return hours*60 + minutes, nil
}

func parseWorkDays(value string) (map[time.Weekday]bool, error) {
	days := make(map[time.Weekday]bool)
	for _, token := range strings.Split(value, ",") {
		day, valid := workDayTokens[token]
		if !valid {
			return nil, fmt.Errorf("WORK_DAYS: invalid token %q; want unique mon..sun tokens separated by commas", token)
		}
		if days[day] {
			return nil, fmt.Errorf("WORK_DAYS: duplicate token %q", token)
		}
		days[day] = true
	}
	if len(days) == 0 {
		return nil, fmt.Errorf("WORK_DAYS: at least one working day is required")
	}
	return days, nil
}
