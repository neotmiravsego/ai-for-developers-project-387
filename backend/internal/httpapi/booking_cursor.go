package httpapi

import (
	"encoding/base64"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

// errInvalidBookingCursor means a continuation token is not a valid booking key.
var errInvalidBookingCursor = errors.New("invalid booking cursor")

// encodeBookingCursor serializes the key as an opaque, unpadded base64url token.
func encodeBookingCursor(c domain.BookingCursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.Start.UTC().Format(time.RFC3339) + "|" + c.ID))
}

// decodeBookingCursor validates the wire format without requiring the key to exist.
func decodeBookingCursor(token string) (domain.BookingCursor, error) {
	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || base64.RawURLEncoding.EncodeToString(data) != token {
		return domain.BookingCursor{}, errInvalidBookingCursor
	}
	stamp, id, found := strings.Cut(string(data), "|")
	if !found || id == "" || !utf8.ValidString(id) || strings.ContainsRune(id, '|') || strings.IndexFunc(id, unicode.IsSpace) >= 0 || strings.IndexFunc(id, unicode.IsControl) >= 0 {
		return domain.BookingCursor{}, errInvalidBookingCursor
	}
	start, err := time.Parse(time.RFC3339, stamp)
	if err != nil || start.UTC().Format(time.RFC3339) != stamp {
		return domain.BookingCursor{}, errInvalidBookingCursor
	}
	return domain.BookingCursor{Start: start.UTC(), ID: id}, nil
}
