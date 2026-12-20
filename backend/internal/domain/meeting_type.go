// Package domain contains the calendar domain model.
package domain

import (
	"context"
	"errors"
	"time"
)

// MeetingType is a public booking option owned by the calendar owner.
type MeetingType struct {
	ID              string
	Name            string
	Description     string
	DurationMinutes int32
	CreatedAt       time.Time
}

// ErrMeetingTypeExists reports a primary-key conflict for an owner-provided id.
var ErrMeetingTypeExists = errors.New("meeting type already exists")

// MeetingTypeRepository reads and creates meeting types.
type MeetingTypeRepository interface {
	ListMeetingTypes(ctx context.Context) ([]MeetingType, error)
	GetMeetingType(ctx context.Context, id string) (MeetingType, bool, error)
	CreateMeetingType(ctx context.Context, item MeetingType) error
}
