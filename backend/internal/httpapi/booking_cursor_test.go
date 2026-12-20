package httpapi

import (
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func TestBookingCursorUsesCanonicalUTCKey(t *testing.T) {
	start := time.Date(2026, 12, 14, 13, 0, 0, 0, time.FixedZone("owner", 3*3600))
	const token = "MjAyNi0xMi0xNFQxMDowMDowMFp8Yi0y"
	key := domain.BookingCursor{Start: start, ID: "b-2"}
	if got := encodeBookingCursor(key); got != token {
		t.Fatalf("encoded cursor = %q, want %q", got, token)
	}
	got, err := decodeBookingCursor(token)
	if err != nil || got.ID != "b-2" || !got.Start.Equal(start) || got.Start.Location() != time.UTC {
		t.Fatalf("decoded cursor = %+v, %v", got, err)
	}
}

func TestDecodeBookingCursorRejectsMalformedKeys(t *testing.T) {
	for _, value := range []string{"", "!", "YQ==", "MjAyNi0xMi0xNFQxMDowMDowMFp8\nYi0y", "YR"} {
		if _, err := decodeBookingCursor(value); !errors.Is(err, errInvalidBookingCursor) {
			t.Errorf("cursor %q: %v", value, err)
		}
	}
	for _, payload := range []string{
		"2026-12-14T10:00:00Z", "2026-12-14T10:00:00Z|", "2026-12-14T10:00:00Z| ", "2026-12-14T10:00:00Z|id|extra",
		"2026-02-31T10:00:00Z|id", "2026-12-14T10:00:00.1Z|id", "2026-12-14T10:00:00+00:00|id",
	} {
		value := base64.RawURLEncoding.EncodeToString([]byte(payload))
		if _, err := decodeBookingCursor(value); !errors.Is(err, errInvalidBookingCursor) {
			t.Errorf("cursor payload %q: %v", payload, err)
		}
	}
}
