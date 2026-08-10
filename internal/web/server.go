package web

import (
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/ankuramlabs/jobpilot/internal/config"
)

// Server wraps an http.Server with application dependencies.
type Server struct {
	httpServer *http.Server
	logger     *slog.Logger
	config     *config.Config
	templates  fs.FS
	static     fs.FS
}

// New creates a new Server with routes, template loading, and static assets.
// It accepts template and static filesystems as dependencies.
func New(cfg *config.Config, logger *slog.Logger, templates, static fs.FS) (*Server, error) {
	s := &Server{
		logger:    logger,
		config:    cfg,
		templates: templates,
		static:    static,
	}

	mux := http.NewServeMux()

	// Health endpoint.
	mux.HandleFunc("GET /health", s.handleHealth)

	// Static assets.
	sub, err := fs.Sub(static, "static")
	if err != nil {
		return nil, err
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))

	// Root — serve base template (placeholder for dashboard).
	mux.HandleFunc("GET /", s.handleIndex)

	s.httpServer = &http.Server{
		Addr:         cfg.Addr(),
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return s, nil
}

// Start begins listening and serving HTTP requests.
func (s *Server) Start() error {
	s.logger.Info("starting server", "addr", s.httpServer.Addr, "env", s.config.AppEnv)
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// Addr returns the listen address (useful for testing).
func (s *Server) Addr() string {
	return s.httpServer.Addr
}

// handleHealth returns a JSON health check response.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// handleIndex renders the base HTML page.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFS(s.templates, "templates/layouts/base.html")
	if err != nil {
		s.logger.Error("failed to parse template", "error", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "base", map[string]string{
		"Title":   "JobPilot",
		"Content": "",
	}); err != nil {
		s.logger.Error("failed to execute template", "error", err)
	}
}
