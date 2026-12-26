package response

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type ctxKey string

const requestIDKey ctxKey = "requestid"

type Meta struct {
	RequestID string `json:"request_id"`
	Timestamp string `json:"timestamp"`
}

type Success[T any] struct {
	Success bool   `json:"success" default:"true"`
	Message string `json:"message"`
	Data    T      `json:"data"`
	Meta    Meta   `json:"meta"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type Error struct {
	Success bool              `json:"success" default:"false"`
	Message string            `json:"message"`
	Code    string            `json:"code,omitempty"`
	Errors  []ValidationError `json:"errors,omitempty"`
	Meta    Meta              `json:"meta"`
}

func buildMeta(r *http.Request) Meta {
	reqID := r.Header.Get("X-Request-Id")
	if reqID == "" {
		if id, ok := r.Context().Value(requestIDKey).(string); ok {
			reqID = id
		} else {
			reqID = uuid.NewString()
		}
	}

	return Meta{
		RequestID: reqID,
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

func JSONSuccess[T any](w http.ResponseWriter, r *http.Request, status int, message string, data T) {
	payload := Success[T]{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    buildMeta(r),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func JSONError(w http.ResponseWriter, r *http.Request, status int, message string, code string) {
	payload := Error{
		Success: false,
		Message: message,
		Code:    code,
		Meta:    buildMeta(r),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
