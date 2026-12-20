package httpapi

import (
	"context"
	"errors"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/api"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

var errRepositoryUnavailable = errors.New("required calendar repository unavailable")

type operationHandler struct {
	meetingTypes domain.MeetingTypeRepository
	bookings     domain.BookingRepository
	schedule     domain.Schedule
	now          func() time.Time
}

func (h *operationHandler) GetHealth(_ context.Context, _ api.GetHealthRequestObject) (api.GetHealthResponseObject, error) {
	return api.GetHealth200JSONResponse{Status: api.Ok}, nil
}

func (h *operationHandler) ListMeetingTypes(ctx context.Context, _ api.ListMeetingTypesRequestObject) (api.ListMeetingTypesResponseObject, error) {
	if h.meetingTypes == nil {
		return nil, errRepositoryUnavailable
	}
	items, err := h.meetingTypes.ListMeetingTypes(ctx)
	if err != nil {
		return nil, err
	}
	responseItems := make([]api.MeetingType, 0, len(items))
	for _, item := range items {
		responseItems = append(responseItems, transportMeetingType(item))
	}
	return api.ListMeetingTypes200JSONResponse{Items: responseItems}, nil
}

func (h *operationHandler) CreateMeetingType(ctx context.Context, request api.CreateMeetingTypeRequestObject) (api.CreateMeetingTypeResponseObject, error) {
	if h.meetingTypes == nil {
		return nil, errRepositoryUnavailable
	}
	if request.Body == nil {
		return api.CreateMeetingType400JSONResponse(invalidJSONError()), nil
	}
	normalized, fields := domain.NormalizeMeetingType(domain.MeetingTypeInput{
		ID:              request.Body.Id,
		Name:            request.Body.Name,
		Description:     request.Body.Description,
		DurationMinutes: request.Body.DurationMinutes,
	}, h.schedule.WorkingDayMinutes())
	if len(fields) > 0 {
		return api.CreateMeetingType422JSONResponse(api.ApiError{
			Code:    api.ValidationFailed,
			Message: "Проверьте поля формы",
			Fields:  &fields,
		}), nil
	}

	normalized.CreatedAt = time.Now().UTC()
	if err := h.meetingTypes.CreateMeetingType(ctx, normalized); err != nil {
		if errors.Is(err, domain.ErrMeetingTypeExists) {
			return api.CreateMeetingType409JSONResponse(api.ApiError{
				Code:    api.MeetingTypeExists,
				Message: "Тип встречи с таким идентификатором уже существует",
			}), nil
		}
		return nil, err
	}
	return api.CreateMeetingType201JSONResponse(transportMeetingType(normalized)), nil
}

func (h *operationHandler) GetAvailability(ctx context.Context, request api.GetAvailabilityRequestObject) (api.GetAvailabilityResponseObject, error) {
	if h.meetingTypes == nil || h.bookings == nil {
		return nil, errRepositoryUnavailable
	}
	meetingType, found, err := h.meetingTypes.GetMeetingType(ctx, request.Id)
	if err != nil {
		return nil, err
	}
	if !found {
		return api.GetAvailability404JSONResponse(api.ApiError{
			Code:    api.MeetingTypeNotFound,
			Message: "Тип встречи не найден",
		}), nil
	}

	now := h.now()
	windowStart, windowEnd := domain.BookingWindowBounds(now, h.schedule)
	busy, err := h.bookings.ListBookingsInWindow(ctx, windowStart, windowEnd)
	if err != nil {
		return nil, err
	}
	days := domain.BuildAvailability(now, h.schedule, meetingType.DurationMinutes, busy)
	responseDays := make([]api.AvailabilityDay, 0, len(days))
	for _, day := range days {
		slots := make([]api.Slot, 0, len(day.Slots))
		for _, slot := range day.Slots {
			slots = append(slots, api.Slot{
				Start: formatOwnerTime(slot.Start, h.schedule.Timezone),
				End:   formatOwnerTime(slot.End, h.schedule.Timezone),
			})
		}
		responseDays = append(responseDays, api.AvailabilityDay{
			Date:  day.Date,
			Slots: slots,
		})
	}
	return api.GetAvailability200JSONResponse{Days: responseDays}, nil
}

func formatOwnerTime(value time.Time, location *time.Location) string {
	return value.In(location).Format("2006-01-02T15:04:05-07:00")
}

func transportMeetingType(item domain.MeetingType) api.MeetingType {
	return api.MeetingType{
		Id:              item.ID,
		Name:            item.Name,
		Description:     item.Description,
		DurationMinutes: item.DurationMinutes,
	}
}

var _ api.StrictServerInterface = (*operationHandler)(nil)
