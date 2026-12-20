package domain_test

import (
	"strings"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func environment(values map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		value, ok := values[name]
		return value, ok
	}
}

func TestLoadScheduleUsesDefaultsOnlyForMissingVariables(t *testing.T) {
	schedule, err := domain.LoadSchedule(environment(map[string]string{}))
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if schedule.Timezone.String() != "Europe/Moscow" {
		t.Errorf("timezone = %q, want Europe/Moscow", schedule.Timezone)
	}
	if schedule.WorkStartMinutes != 9*60 || schedule.WorkEndMinutes != 18*60 {
		t.Errorf("working hours = %d-%d, want 540-1080", schedule.WorkStartMinutes, schedule.WorkEndMinutes)
	}
	if schedule.WorkingDayMinutes() != 540 {
		t.Errorf("working day = %d, want 540", schedule.WorkingDayMinutes())
	}
	wantDays := map[time.Weekday]bool{
		time.Monday:    true,
		time.Tuesday:   true,
		time.Wednesday: true,
		time.Thursday:  true,
		time.Friday:    true,
	}
	if len(schedule.WorkDays) != len(wantDays) {
		t.Fatalf("work days = %v, want Monday through Friday", schedule.WorkDays)
	}
	for day, want := range wantDays {
		if schedule.WorkDays[day] != want {
			t.Errorf("work day %s = %v, want %v", day, schedule.WorkDays[day], want)
		}
	}
	if schedule.WorkDays[time.Saturday] || schedule.WorkDays[time.Sunday] {
		t.Errorf("weekend unexpectedly enabled: %v", schedule.WorkDays)
	}
}

func TestLoadScheduleAcceptsExplicitValidValues(t *testing.T) {
	schedule, err := domain.LoadSchedule(environment(map[string]string{
		"SCHEDULE_TZ": "America/New_York",
		"WORK_START":  "09:07",
		"WORK_END":    "18:22",
		"WORK_DAYS":   "sun,mon,sat",
	}))
	if err != nil {
		t.Fatalf("load explicit schedule: %v", err)
	}
	if schedule.Timezone.String() != "America/New_York" {
		t.Errorf("timezone = %q, want America/New_York", schedule.Timezone)
	}
	if schedule.WorkingDayMinutes() != 555 {
		t.Errorf("working day = %d, want 555 without rounding", schedule.WorkingDayMinutes())
	}
	if len(schedule.WorkDays) != 3 || !schedule.WorkDays[time.Sunday] || !schedule.WorkDays[time.Monday] || !schedule.WorkDays[time.Saturday] {
		t.Errorf("work days = %v, want Sunday, Monday and Saturday", schedule.WorkDays)
	}
}

func TestLoadScheduleRejectsEmptyVariables(t *testing.T) {
	for _, name := range []string{"SCHEDULE_TZ", "WORK_START", "WORK_END", "WORK_DAYS"} {
		t.Run(name, func(t *testing.T) {
			_, err := domain.LoadSchedule(environment(map[string]string{name: ""}))
			if err == nil || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), "empty") {
				t.Errorf("error = %v, want %s and empty-value reason", err, name)
			}
		})
	}
}

func TestLoadScheduleRejectsInvalidTimezones(t *testing.T) {
	for _, value := range []string{"Local", "+03:00", "-05:30", "UTC+03:00", "Mars/Olympus"} {
		t.Run(value, func(t *testing.T) {
			_, err := domain.LoadSchedule(environment(map[string]string{"SCHEDULE_TZ": value}))
			if err == nil || !strings.Contains(err.Error(), "SCHEDULE_TZ") {
				t.Errorf("error = %v, want named SCHEDULE_TZ error", err)
			}
		})
	}
}

func TestLoadScheduleRequiresStrictClockValues(t *testing.T) {
	for _, name := range []string{"WORK_START", "WORK_END"} {
		for _, value := range []string{"9:00", "09:0", "24:00", "23:60", " 09:00", "09:00 ", "09-00", "09:00:00"} {
			t.Run(name+" "+value, func(t *testing.T) {
				_, err := domain.LoadSchedule(environment(map[string]string{name: value}))
				if err == nil || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), "HH:MM") {
					t.Errorf("error = %v, want %s strict HH:MM error", err, name)
				}
			})
		}
	}
}

func TestLoadScheduleValidatesNominalWorkingDay(t *testing.T) {
	for _, test := range []struct {
		name      string
		start     string
		end       string
		wantError string
	}{
		{name: "minimum day", start: "09:00", end: "09:15"},
		{name: "fourteen minute day", start: "09:00", end: "09:14", wantError: "WORK_END"},
		{name: "equal boundaries", start: "09:00", end: "09:00", wantError: "WORK_START"},
		{name: "overnight", start: "18:00", end: "09:00", wantError: "WORK_START"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := domain.LoadSchedule(environment(map[string]string{"WORK_START": test.start, "WORK_END": test.end}))
			if test.wantError == "" {
				if err != nil {
					t.Fatalf("load valid working day: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Errorf("error = %v, want named %s error", err, test.wantError)
			}
		})
	}
}

func TestLoadScheduleValidatesWorkDays(t *testing.T) {
	for _, value := range []string{"mon,", ",mon", "mon,,tue", "mon,mon", "mon,tue,mon", "mon,tue,Mon", "mon, tue", "monday", "mon;tue"} {
		t.Run(value, func(t *testing.T) {
			_, err := domain.LoadSchedule(environment(map[string]string{"WORK_DAYS": value}))
			if err == nil || !strings.Contains(err.Error(), "WORK_DAYS") {
				t.Errorf("error = %v, want named WORK_DAYS error", err)
			}
		})
	}
}
