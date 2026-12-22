package domain_test

import (
	"strings"
	"testing"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func TestNormalizeBookingTopicTreatsAbsenceVariantsAsNoTopic(t *testing.T) {
	for _, test := range []struct {
		name  string
		topic *string
	}{
		{name: "omitted or null", topic: nil},
		{name: "empty", topic: stringPointer("")},
		{name: "whitespace only", topic: stringPointer(" \t\r\n")},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, fieldError := domain.NormalizeBookingTopic(test.topic)
			if got != "" || fieldError != "" {
				t.Errorf("topic = %q, field error = %q, want no topic without errors", got, fieldError)
			}
		})
	}
}

func TestNormalizeBookingTopicTrimsEdgesAndKeepsMarkupAsText(t *testing.T) {
	got, fieldError := domain.NormalizeBookingTopic(stringPointer(" \t<b>Обсуждение стратегии</b>\r\n "))
	if fieldError != "" {
		t.Fatalf("field error = %q, want none", fieldError)
	}
	if want := "<b>Обсуждение стратегии</b>"; got != want {
		t.Errorf("topic = %q, want %q", got, want)
	}
}

func TestNormalizeBookingTopicCountsUnicodeCodePointsAfterTrim(t *testing.T) {
	// The agreed limit is 200 Unicode code points: "ё" takes two UTF-8 bytes
	// and "😀" takes four, so byte-based counting would reject both cases.
	for _, test := range []struct {
		name      string
		topic     string
		want      string
		wantError bool
	}{
		{name: "two hundred multibyte runes", topic: strings.Repeat("ё", 200), want: strings.Repeat("ё", 200)},
		{name: "two hundred after trim", topic: " " + strings.Repeat("ё", 200) + " ", want: strings.Repeat("ё", 200)},
		{name: "two hundred astral runes", topic: strings.Repeat("😀", 200), want: strings.Repeat("😀", 200)},
		{name: "two hundred one multibyte runes", topic: strings.Repeat("ё", 201), wantError: true},
		{name: "two hundred one after trim", topic: "  " + strings.Repeat("ё", 201) + "  ", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, fieldError := domain.NormalizeBookingTopic(stringPointer(test.topic))
			if (fieldError != "") != test.wantError {
				t.Fatalf("field error = %q, want error %v", fieldError, test.wantError)
			}
			if test.wantError {
				return
			}
			if got != test.want {
				t.Errorf("topic = %q, want %q", got, test.want)
			}
		})
	}
}
