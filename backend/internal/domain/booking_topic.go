package domain

import (
	"strings"
	"unicode/utf8"
)

// NormalizeBookingTopic trims edge whitespace from the optional guest topic.
// An omitted, null, empty or whitespace-only topic means no topic.
// The second result is a field error message: it is empty when the trimmed
// topic fits within 200 Unicode code points and non-empty when the booking
// must be rejected with a topic validation error.
func NormalizeBookingTopic(topic *string) (string, string) {
	if topic == nil {
		return "", ""
	}
	normalized := strings.TrimSpace(*topic)
	if utf8.RuneCountInString(normalized) > 200 {
		return normalized, "Тема должна содержать не более 200 символов"
	}
	return normalized, ""
}
