package httpx

import (
	"encoding/json"
	"net/http"
)

type Code string

const (
	InternalServerError Code = "internal_server"
	UnAuthenticated     Code = "unauthenticated"
)

type ErrorPayload struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
}

type ErrorEnvelop struct {
	Error ErrorPayload `json:"error"`
}

func Error(w http.ResponseWriter, message string, status int, code Code) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(ErrorEnvelop{ErrorPayload{
		Code:    code,
		Message: message,
	}})
}
