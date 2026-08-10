package web

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ankuramlabs/jobpilot/internal/config"
)

func TestHealthEndpoint(t *testing.T) {
	cfg := &config.Config{
		AppEnv:  "test",
		AppPort: "0",
	}

	logger := InitLogger("info")

	srv, err := New(cfg, logger, nopFS{}, nopFS{})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	srv.httpServer.Handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /health status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if body["status"] != "ok" {
		t.Errorf("status = %v, want %q", body["status"], "ok")
	}
	if _, ok := body["timestamp"]; !ok {
		t.Error("response missing timestamp field")
	}
}

// nopFS is a minimal fs.FS for testing when embed is unavailable.
type nopFS struct{}

func (nopFS) Open(name string) (http.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}
