package httpapi

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/neotmiravsego/ai-for-developers-project-386/backend/internal/api"
)

const jsonContentType = "application/json; charset=utf-8"

func handleRequestError(w http.ResponseWriter, _ *http.Request, _ error) {
	writeAPIError(w, http.StatusBadRequest, api.InvalidJson, "Некорректный JSON")
}

func invalidJSONError() api.ApiError {
	return api.ApiError{Code: api.InvalidJson, Message: "Некорректный JSON"}
}

func handleResponseError(w http.ResponseWriter, _ *http.Request, _ error) {
	writeAPIError(w, http.StatusInternalServerError, api.InternalError, "Внутренняя ошибка сервера")
}

func writeAPIError(w http.ResponseWriter, status int, code api.ApiErrorCode, message string) {
	body, err := json.Marshal(api.ApiError{Code: code, Message: message})
	if err != nil {
		log.Printf("marshal API error: %v", err)
		return
	}
	w.Header().Set("Content-Type", jsonContentType)
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		log.Printf("write API error: %v", err)
	}
}
