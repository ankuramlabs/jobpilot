package web

import (
        "encoding/json"
        "log/slog"
        "net/http"
)

// HTTPError is a structured error that carries an HTTP status code.
type HTTPError struct {
        Status  int    `json:"status"`
        Message string `json:"message"`
}

func (e *HTTPError) Error() string {
        return e.Message
}

// NewHTTPError creates an HTTPError with the given status and message.
func NewHTTPError(status int, message string) *HTTPError {
        return &HTTPError{Status: status, Message: message}
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(status)
        if err := json.NewEncoder(w).Encode(v); err != nil {
                slog.Error("failed to write JSON response", "error", err)
        }
}

// writeError writes a structured JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
        writeJSON(w, status, &HTTPError{Status: status, Message: message})
}
