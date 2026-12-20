package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/api"
)

func withJSONObjectBody(next http.Handler) http.Handler {
	postFields := map[string]map[string]bool{
		"/api/meeting-types": jsonFields(api.CreateMeetingTypeRequest{}),
		"/api/bookings":      jsonFields(api.CreateBookingRequest{}),
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fields := postFields[r.URL.Path]
		if r.Method != http.MethodPost || fields == nil {
			next.ServeHTTP(w, r)
			return
		}
		body, valid := exactJSONObject(r.Body, fields)
		if !valid {
			writeAPIError(w, http.StatusBadRequest, api.InvalidJson, "Некорректный JSON")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(w, r)
	})
}

func jsonFields(dto any) map[string]bool {
	dtoType := reflect.TypeOf(dto)
	fields := make(map[string]bool, dtoType.NumField())
	for i := range dtoType.NumField() {
		name, _, _ := strings.Cut(dtoType.Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			fields[name] = true
		}
	}
	return fields
}

// Filter unknown keys before the generated decoder (which matches case-insensitively).
// Keep known values in wire order, including duplicates, so its type checks still apply.
func exactJSONObject(reader io.Reader, fields map[string]bool) ([]byte, bool) {
	decoder := json.NewDecoder(reader)
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, false
	}
	var body bytes.Buffer
	body.WriteByte('{')
	for decoder.More() {
		token, err := decoder.Token()
		key, ok := token.(string)
		if err != nil || !ok {
			return nil, false
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, false
		}
		if fields[key] {
			if body.Len() > 1 {
				body.WriteByte(',')
			}
			encoded, _ := json.Marshal(key)
			body.Write(encoded)
			body.WriteByte(':')
			body.Write(value)
		}
	}
	if token, err := decoder.Token(); err != nil || token != json.Delim('}') {
		return nil, false
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, false
	}
	body.WriteByte('}')
	return body.Bytes(), true
}
