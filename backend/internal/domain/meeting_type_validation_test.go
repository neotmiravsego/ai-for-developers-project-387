package domain_test

import (
	"strings"
	"testing"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func stringPointer(value string) *string {
	return &value
}

func TestNormalizeMeetingTypeAcceptsBoundariesAndTrimsText(t *testing.T) {
	description := strings.Repeat("ё", 500)
	input := domain.MeetingTypeInput{
		ID:              strings.Repeat("a", 64),
		Name:            "\t" + strings.Repeat("ё", 80) + "\n",
		Description:     &description,
		DurationMinutes: 480,
	}

	got, fields := domain.NormalizeMeetingType(input, 480)

	if len(fields) != 0 {
		t.Fatalf("validation fields = %v, want none", fields)
	}
	if got.ID != input.ID {
		t.Errorf("id = %q, want unchanged %q", got.ID, input.ID)
	}
	if got.Name != strings.Repeat("ё", 80) {
		t.Errorf("name length or contents changed: %q", got.Name)
	}
	if got.Description != description {
		t.Errorf("description was not preserved")
	}
	if got.DurationMinutes != 480 {
		t.Errorf("duration = %d, want 480", got.DurationMinutes)
	}
}

func TestNormalizeMeetingTypeValidatesSlugWithoutNormalizingID(t *testing.T) {
	valid := []string{"a", "0", "intro", "a-b", "a-0-b", strings.Repeat("a", 64)}
	for _, id := range valid {
		t.Run("valid "+id, func(t *testing.T) {
			got, fields := domain.NormalizeMeetingType(domain.MeetingTypeInput{
				ID:              id,
				Name:            "Знакомство",
				DurationMinutes: 30,
			}, 540)
			if len(fields) != 0 {
				t.Fatalf("validation fields = %v, want none", fields)
			}
			if got.ID != id {
				t.Errorf("id = %q, want unchanged %q", got.ID, id)
			}
		})
	}

	invalid := []string{"", strings.Repeat("a", 65), "Intro", " intro", "intro ", "-intro", "intro-", "intro--call", "intro_call", "знакомство", "intro/call"}
	for _, id := range invalid {
		t.Run("invalid "+id, func(t *testing.T) {
			got, fields := domain.NormalizeMeetingType(domain.MeetingTypeInput{
				ID:              id,
				Name:            "Знакомство",
				DurationMinutes: 30,
			}, 540)
			if fields["id"] == "" {
				t.Fatalf("validation fields = %v, want id error", fields)
			}
			if got.ID != id {
				t.Errorf("id = %q, want unnormalized %q", got.ID, id)
			}
		})
	}
}

func TestNormalizeMeetingTypeUsesUnicodeCodePointsAfterTrim(t *testing.T) {
	tests := []struct {
		name          string
		meetingName   string
		description   *string
		wantNameError bool
		wantDescError bool
	}{
		{name: "blank name", meetingName: " \t\n", wantNameError: true},
		{name: "name too long", meetingName: strings.Repeat("ё", 81), wantNameError: true},
		{name: "description too long", meetingName: "Знакомство", description: stringPointer(strings.Repeat("ё", 501)), wantDescError: true},
		{name: "name fits after trim", meetingName: " " + strings.Repeat("ё", 80) + " ", wantNameError: false},
		{name: "description fits after trim", meetingName: "Знакомство", description: stringPointer(" " + strings.Repeat("ё", 500) + " "), wantDescError: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, fields := domain.NormalizeMeetingType(domain.MeetingTypeInput{
				ID:              "intro",
				Name:            test.meetingName,
				Description:     test.description,
				DurationMinutes: 30,
			}, 540)
			if (fields["name"] != "") != test.wantNameError {
				t.Errorf("name error = %q, want error %v", fields["name"], test.wantNameError)
			}
			if (fields["description"] != "") != test.wantDescError {
				t.Errorf("description error = %q, want error %v", fields["description"], test.wantDescError)
			}
		})
	}
}

func TestNormalizeMeetingTypeNormalizesEmptyDescription(t *testing.T) {
	for _, test := range []struct {
		name        string
		description *string
	}{
		{name: "absent"},
		{name: "empty", description: stringPointer("")},
		{name: "whitespace", description: stringPointer(" \t\n")},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, fields := domain.NormalizeMeetingType(domain.MeetingTypeInput{
				ID:              "intro",
				Name:            "Знакомство",
				Description:     test.description,
				DurationMinutes: 30,
			}, 540)
			if len(fields) != 0 {
				t.Fatalf("validation fields = %v, want none", fields)
			}
			if got.Description != "" {
				t.Errorf("description = %q, want empty string", got.Description)
			}
		})
	}
}

func TestNormalizeMeetingTypeValidatesDuration(t *testing.T) {
	for _, test := range []struct {
		name           string
		duration       int32
		workingDay     int
		wantFieldError bool
	}{
		{name: "minimum", duration: 15, workingDay: 540},
		{name: "maximum", duration: 480, workingDay: 540},
		{name: "zero", duration: 0, workingDay: 540, wantFieldError: true},
		{name: "below minimum", duration: 14, workingDay: 540, wantFieldError: true},
		{name: "above maximum", duration: 481, workingDay: 540, wantFieldError: true},
		{name: "not multiple", duration: 16, workingDay: 540, wantFieldError: true},
		{name: "working day boundary", duration: 45, workingDay: 45},
		{name: "longer than working day", duration: 60, workingDay: 45, wantFieldError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, fields := domain.NormalizeMeetingType(domain.MeetingTypeInput{
				ID:              "intro",
				Name:            "Знакомство",
				DurationMinutes: test.duration,
			}, test.workingDay)
			if (fields["durationMinutes"] != "") != test.wantFieldError {
				t.Errorf("duration error = %q, want error %v", fields["durationMinutes"], test.wantFieldError)
			}
		})
	}
}

func TestNormalizeMeetingTypeReturnsAllFieldErrors(t *testing.T) {
	description := strings.Repeat("d", 501)
	_, fields := domain.NormalizeMeetingType(domain.MeetingTypeInput{
		ID:              "INVALID",
		Name:            " ",
		Description:     &description,
		DurationMinutes: 16,
	}, 540)

	for _, field := range []string{"id", "name", "description", "durationMinutes"} {
		if fields[field] == "" {
			t.Errorf("validation fields = %v, want %s error", fields, field)
		}
	}
	if len(fields) != 4 {
		t.Errorf("validation fields = %v, want exactly four errors", fields)
	}
}
