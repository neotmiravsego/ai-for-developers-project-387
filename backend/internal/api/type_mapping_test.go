package api_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/api"
)

func TestAvailabilityTimeTransportFieldsAreStrings(t *testing.T) {
	for _, test := range []struct {
		name  string
		value any
		field string
	}{
		{name: "slot start", value: api.Slot{}, field: "Start"},
		{name: "slot end", value: api.Slot{}, field: "End"},
		{name: "availability day date", value: api.AvailabilityDay{}, field: "Date"},
	} {
		t.Run(test.name, func(t *testing.T) {
			field, ok := reflect.TypeOf(test.value).FieldByName(test.field)
			if !ok {
				t.Fatalf("field %s not found", test.field)
			}
			if field.Type.Kind() != reflect.String {
				t.Errorf("field %s type = %s, want string via type-mapping", test.field, field.Type)
			}
		})
	}
}

func TestAvailabilityTimeTransportPreservesOffsetsAndCalendarDates(t *testing.T) {
	payload := `{
		"days": [{
			"date": "2026-12-13",
			"slots": [
				{"start": "2026-12-13T10:00:00+03:00", "end": "2026-12-13T10:30:00+03:00"},
				{"start": "2026-12-13T09:00:00+00:00", "end": "2026-12-13T09:30:00+00:00"}
			]
		}]
	}`
	var response api.AvailabilityResponse
	if err := json.Unmarshal([]byte(payload), &response); err != nil {
		t.Fatalf("unmarshal transport response: %v", err)
	}
	if len(response.Days) != 1 || len(response.Days[0].Slots) != 2 {
		t.Fatalf("decoded response = %#v, want one day with two slots", response)
	}
	if response.Days[0].Date != "2026-12-13" {
		t.Errorf("date = %q, want exact calendar date", response.Days[0].Date)
	}
	if response.Days[0].Slots[0].Start != "2026-12-13T10:00:00+03:00" || response.Days[0].Slots[0].End != "2026-12-13T10:30:00+03:00" {
		t.Errorf("slot 0 = %#v, want original +03:00 strings", response.Days[0].Slots[0])
	}
	if response.Days[0].Slots[1].Start != "2026-12-13T09:00:00+00:00" || response.Days[0].Slots[1].End != "2026-12-13T09:30:00+00:00" {
		t.Errorf("slot 1 = %#v, want original +00:00 strings", response.Days[0].Slots[1])
	}

	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal transport response: %v", err)
	}
	var roundTripped map[string]any
	if err := json.Unmarshal(encoded, &roundTripped); err != nil {
		t.Fatalf("decode round-tripped response: %v", err)
	}
	days := roundTripped["days"].([]any)
	slot := days[0].(map[string]any)["slots"].([]any)[0].(map[string]any)
	if slot["start"] != "2026-12-13T10:00:00+03:00" {
		t.Errorf("round-tripped start = %#v, want original numeric offset string", slot["start"])
	}
}
