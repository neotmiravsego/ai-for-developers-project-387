package httpapi

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/api"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

// time.Parse alone also accepts malformed RFC 3339 forms such as a comma
// fraction or an out-of-range UTC offset. Check the syntax before parsing.
var bookingStartPattern = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}[Tt][0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]+)?([Zz]|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

func (h *operationHandler) CreateBooking(ctx context.Context, request api.CreateBookingRequestObject) (api.CreateBookingResponseObject, error) {
	if request.Body == nil {
		return api.CreateBooking400JSONResponse(invalidJSONError()), nil
	}
	body := request.Body
	fields := make(map[string]string)
	if !domain.ValidMeetingTypeID(body.MeetingTypeId) {
		fields["meetingTypeId"] = "Некорректный идентификатор типа встречи"
	}
	start, err := time.Parse(time.RFC3339, strings.ToUpper(body.Start))
	parts := bookingStartPattern.FindStringSubmatch(body.Start)
	if err != nil || parts == nil {
		fields["start"] = "Укажите время в формате RFC 3339 со смещением"
	}
	topic, topicError := domain.NormalizeBookingTopic(body.Topic)
	if topicError != "" {
		fields["topic"] = topicError
	}
	if len(fields) > 0 {
		return bookingValidationError(fields), nil
	}
	if h.bookings == nil {
		return nil, errRepositoryUnavailable
	}
	// Do not let a nonzero fraction truncated by time.Parse land on the grid.
	if start.Nanosecond() == 0 && strings.Trim(parts[1], ".0") != "" {
		start = start.Add(time.Nanosecond)
	}
	booking, err := h.bookings.CreateBooking(ctx, body.MeetingTypeId, start, topic, h.schedule, h.now)
	switch {
	case errors.Is(err, domain.ErrMeetingTypeNotFound):
		return api.CreateBooking404JSONResponse(api.ApiError{Code: api.MeetingTypeNotFound, Message: "Тип встречи не найден"}), nil
	case errors.Is(err, domain.ErrInvalidBookingStart):
		return bookingValidationError(map[string]string{"start": "Выбранное время больше недоступно"}), nil
	case errors.Is(err, domain.ErrSlotTaken):
		return api.CreateBooking409JSONResponse(api.ApiError{Code: api.SlotTaken, Message: "Это время уже занято"}), nil
	case err != nil:
		return nil, err
	}
	return api.CreateBooking201JSONResponse(transportBooking(booking, h.schedule.Timezone)), nil
}

func transportBooking(booking domain.Booking, location *time.Location) api.Booking {
	// An empty domain topic means no topic; the API represents that as null.
	var topic *string
	if booking.Topic != "" {
		topic = &booking.Topic
	}
	return api.Booking{
		Id:          booking.ID,
		Start:       formatOwnerTime(booking.Start, location),
		End:         formatOwnerTime(booking.End, location),
		MeetingType: transportMeetingType(booking.MeetingType),
		Topic:       topic,
	}
}

func bookingValidationError(fields map[string]string) api.CreateBooking422JSONResponse {
	return api.CreateBooking422JSONResponse(api.ApiError{Code: api.ValidationFailed, Message: "Проверьте поля формы", Fields: &fields})
}
