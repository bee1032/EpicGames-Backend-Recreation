package errors

import (
	"encoding/json"
	"net/http"
)

// This is ai but I don't really care enough to do it myself - bee 9:09 PM 12/9/2026

type ErrorResponse struct {
	ErrorCode          string   `json:"errorCode"`
	ErrorMessage       string   `json:"errorMessage"`
	MessageVars        []string `json:"messageVars"`
	NumericErrorCode   int      `json:"numericErrorCode"`
	OriginatingService string   `json:"originatingService"`
	Intent             string   `json:"intent"`
}

func SendError(w http.ResponseWriter, status int, code string, message string, messageVars []string, numericCode int, service string, intent string) {
	response := ErrorResponse{
		ErrorCode:          code,
		ErrorMessage:       message,
		MessageVars:        messageVars,
		NumericErrorCode:   numericCode,
		OriginatingService: service,
		Intent:             intent,
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(response)
}
