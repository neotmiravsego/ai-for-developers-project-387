// Package httpapi contains the HTTP routes of the backend.
package httpapi

import (
	"net/http"
	"os"
	"time"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/api"
	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/domain"
)

// NewRouter builds the generated operation router and its HTTP contract wrapper.
func NewRouter(
	meetingTypes domain.MeetingTypeRepository,
	bookings domain.BookingRepository,
	schedule domain.Schedule,
	now func() time.Time,
	frontend ...*os.Root,
) http.Handler {
	if now == nil {
		now = time.Now
	}
	operations := &operationHandler{
		meetingTypes: meetingTypes,
		bookings:     bookings,
		schedule:     schedule,
		now:          now,
	}
	strict := api.NewStrictHandlerWithOptions(operations, []api.StrictMiddlewareFunc{rejectMalformedPastQuery}, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  handleRequestError,
		ResponseErrorHandlerFunc: handleResponseError,
	})
	mux := http.NewServeMux()
	generated := api.HandlerWithOptions(strict, api.StdHTTPServerOptions{
		BaseRouter:       mux,
		ErrorHandlerFunc: handleQueryBindingError,
	})
	handler := withHTTPContract(withJSONObjectBody(generated))
	if len(frontend) > 0 && frontend[0] != nil {
		return withFrontend(handler, frontend[0])
	}
	return handler
}
