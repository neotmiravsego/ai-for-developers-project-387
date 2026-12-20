package httpapi

import (
	"context"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/api"
)

func (h *operationHandler) ListUpcomingBookings(ctx context.Context, _ api.ListUpcomingBookingsRequestObject) (api.ListUpcomingBookingsResponseObject, error) {
	if h.bookings == nil {
		return nil, errRepositoryUnavailable
	}
	items, err := h.bookings.ListUpcomingBookings(ctx, h.now())
	if err != nil {
		return nil, err
	}
	response := make([]api.Booking, 0, len(items))
	for _, item := range items {
		response = append(response, transportBooking(item, h.schedule.Timezone))
	}
	return api.ListUpcomingBookings200JSONResponse{Items: response}, nil
}
