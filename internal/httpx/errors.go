package httpx

import (
	"encoding/json"
	"net/http"
)

type Code string

const (
	InternalServerError  Code = "internal_server"
	UnAuthenticated      Code = "unauthenticated"
	CodeValidationFailed Code = "code_validation"
)

type ErrorPayload struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

type ErrorEnvelop struct {
	Error ErrorPayload `json:"error"`
}

func Error(w http.ResponseWriter, message string, status int, code Code, field string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(ErrorEnvelop{ErrorPayload{
		Code:    code,
		Message: message,
		Field:   field,
	}})
}
