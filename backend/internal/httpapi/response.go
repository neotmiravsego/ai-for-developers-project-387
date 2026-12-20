package httpapi

import (
	"bytes"
	"net/http"
	"strings"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/api"
)

type bufferedResponse struct {
	header      http.Header
	body        bytes.Buffer
	status      int
	wroteHeader bool
}

func newBufferedResponse() *bufferedResponse {
	return &bufferedResponse{header: make(http.Header)}
}

func (w *bufferedResponse) Header() http.Header {
	return w.header
}

func (w *bufferedResponse) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.status = status
	w.wroteHeader = true
}

func (w *bufferedResponse) Write(body []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.body.Write(body)
}

func (w *bufferedResponse) reset(status int) {
	w.header = make(http.Header)
	w.body.Reset()
	w.status = status
	w.wroteHeader = true
}

func withHTTPContract(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buffered := newBufferedResponse()
		defer func() {
			if recover() != nil {
				buffered.reset(http.StatusInternalServerError)
				writeAPIError(buffered, http.StatusInternalServerError, api.InternalError, "Внутренняя ошибка сервера")
			}
			flushResponse(w, buffered)
		}()
		next.ServeHTTP(buffered, r)
	})
}

func flushResponse(destination http.ResponseWriter, source *bufferedResponse) {
	status := source.status
	if status == http.StatusNotFound && !isJSON(source.header) {
		source.reset(status)
		writeAPIError(source, status, api.NotFound, "Маршрут не найден")
	}
	if status == http.StatusMethodNotAllowed && !isJSON(source.header) {
		allow := source.header.Get("Allow")
		source.reset(status)
		source.header.Set("Allow", allow)
		writeAPIError(source, status, api.MethodNotAllowed, "Метод не поддерживается")
	}
	if status == http.StatusInternalServerError && !isJSON(source.header) {
		source.reset(status)
		writeAPIError(source, status, api.InternalError, "Внутренняя ошибка сервера")
	}
	if !source.wroteHeader {
		source.reset(http.StatusInternalServerError)
		writeAPIError(source, http.StatusInternalServerError, api.InternalError, "Внутренняя ошибка сервера")
	}
	for name, values := range source.header {
		for _, value := range values {
			destination.Header().Add(name, value)
		}
	}
	destination.Header().Set("Content-Type", jsonContentType)
	destination.WriteHeader(source.status)
	if _, err := destination.Write(source.body.Bytes()); err != nil {
		return
	}
}

func isJSON(header http.Header) bool {
	return strings.HasPrefix(header.Get("Content-Type"), "application/json")
}
