package domain

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

var meetingTypeIDPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// ValidMeetingTypeID reports whether id is an unmodified meeting type slug.
func ValidMeetingTypeID(id string) bool {
	return len(id) >= 1 && len(id) <= 64 && meetingTypeIDPattern.MatchString(id)
}

// MeetingTypeInput contains owner-provided values before normalization.
type MeetingTypeInput struct {
	ID              string
	Name            string
	Description     *string
	DurationMinutes int32
}

// NormalizeMeetingType validates owner input and returns its normalized domain form.
func NormalizeMeetingType(input MeetingTypeInput, workingDayMinutes int) (MeetingType, map[string]string) {
	normalized := MeetingType{
		ID:              input.ID,
		Name:            strings.TrimSpace(input.Name),
		DurationMinutes: input.DurationMinutes,
	}
	if input.Description != nil {
		normalized.Description = strings.TrimSpace(*input.Description)
	}

	fields := make(map[string]string)
	if !ValidMeetingTypeID(normalized.ID) {
		fields["id"] = "Используйте от 1 до 64 строчных латинских букв, цифр и одиночных дефисов"
	}
	nameLength := utf8.RuneCountInString(normalized.Name)
	if nameLength < 1 || nameLength > 80 {
		fields["name"] = "Название должно содержать от 1 до 80 символов"
	}
	if utf8.RuneCountInString(normalized.Description) > 500 {
		fields["description"] = "Описание должно содержать не более 500 символов"
	}
	if normalized.DurationMinutes < 15 || normalized.DurationMinutes > 480 || normalized.DurationMinutes%15 != 0 || int(normalized.DurationMinutes) > workingDayMinutes {
		fields["durationMinutes"] = "Длительность должна быть от 15 до 480 минут, кратна 15 и помещаться в рабочий день"
	}
	return normalized, fields
}
