package httpx

import (
	"encoding/json"
	"errors"
	"github.com/prathibha97/go-ecommerce-api-practice/internal/apperror"
	"io"
	"log/slog"
	"net/http"
)

// Error writes a consistent error envelope. Internal details belong in logs.
func Error(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func InternalError(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	Error(w, http.StatusInternalServerError, "internal server error")
}

// Decode accepts exactly one JSON object and limits request bodies to 1 MiB.
func Decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	var raw json.RawMessage
	err := dec.Decode(&raw)
	if err == nil && (len(raw) == 0 || raw[0] != '{') {
		Error(w, http.StatusBadRequest, "request body must be a JSON object")
		return false
	}
	if err == nil {
		err = json.Unmarshal(raw, dst)
	}
	if err == nil {
		var extra any
		err = dec.Decode(&extra)
		if errors.Is(err, io.EOF) {
			return true
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		Error(w, http.StatusRequestEntityTooLarge, "request body too large")
	} else {
		Error(w, http.StatusBadRequest, "request body must contain one valid JSON object")
	}
	return false
}

// WriteError classifies wrapped domain errors and returns only their public message.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *apperror.Error
	if !errors.As(err, &appErr) {
		InternalError(w, r, err)
		return
	}
	var status int
	switch appErr.Kind {
	case apperror.Invalid:
		status = http.StatusBadRequest
	case apperror.NotFound:
		status = http.StatusNotFound
	case apperror.Conflict:
		status = http.StatusConflict
	default:
		InternalError(w, r, err)
		return
	}
	Error(w, status, appErr.Message)
}
