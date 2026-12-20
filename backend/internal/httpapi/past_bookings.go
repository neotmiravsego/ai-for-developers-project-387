package httpapi

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/api"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

func (h *operationHandler) ListPastBookings(ctx context.Context, request api.ListPastBookingsRequestObject) (api.ListPastBookingsResponseObject, error) {
	limit, valid := pastPageSize(request.Params.Limit)
	if !valid {
		return api.ListPastBookings400JSONResponse(pastQueryError("limit")), nil
	}
	var cursor *domain.BookingCursor
	if request.Params.Cursor != nil {
		key, err := decodeBookingCursor(*request.Params.Cursor)
		switch {
		case errors.Is(err, errInvalidBookingCursor):
			return api.ListPastBookings400JSONResponse(pastQueryError("cursor")), nil
		case err != nil:
			return nil, err
		}
		cursor = &key
	}
	if h.bookings == nil {
		return nil, errRepositoryUnavailable
	}
	items, next, err := h.bookings.ListPastBookings(ctx, h.now(), limit, cursor)
	if err != nil {
		return nil, err
	}
	response := api.ListPastBookings200JSONResponse{Items: make([]api.Booking, 0, len(items))}
	for _, item := range items {
		response.Items = append(response.Items, transportBooking(item, h.schedule.Timezone))
	}
	if next != nil {
		encoded := encodeBookingCursor(*next)
		response.NextCursor = &encoded
	}
	return response, nil
}

func pastPageSize(raw *string) (int, bool) {
	const maxLimit = 100
	if raw == nil {
		return 20, true
	}
	limit := 0
	for _, digit := range strings.TrimPrefix(*raw, "+") {
		if digit < '0' || digit > '9' {
			return 0, false
		}
		// Saturate without overflow, but still validate every digit.
		limit = min(limit*10+int(digit-'0'), maxLimit)
	}
	return limit, limit > 0
}

func pastQueryError(param string) api.ApiError {
	if param == "cursor" {
		return api.ApiError{Code: api.InvalidCursor, Message: "Некорректный курсор"}
	}
	return api.ApiError{Code: api.InvalidQuery, Message: "Параметр limit должен быть положительным целым числом"}
}

func handleQueryBindingError(w http.ResponseWriter, _ *http.Request, err error) {
	param := "limit"
	var invalid *api.InvalidParamFormatError
	if errors.As(err, &invalid) {
		param = invalid.ParamName
	}
	problem := pastQueryError(param)
	writeAPIError(w, http.StatusBadRequest, problem.Code, problem.Message)
}

func rejectMalformedPastQuery(next api.StrictHandlerFunc, operation string) api.StrictHandlerFunc {
	if operation != "ListPastBookings" {
		return next
	}
	return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
		// URL.Query() used by the binder silently drops malformed pairs. Only
		// reject malformed fields this operation actually defines.
		for pair := range strings.SplitSeq(r.URL.RawQuery, "&") {
			rawKey, _, _ := strings.Cut(pair, "=")
			key, err := url.QueryUnescape(rawKey)
			if err != nil || (key != "limit" && key != "cursor") {
				continue
			}
			if _, err := url.ParseQuery(pair); err != nil {
				return api.ListPastBookings400JSONResponse(pastQueryError(key)), nil
			}
		}
		return next(ctx, w, r, request)
	}
}
