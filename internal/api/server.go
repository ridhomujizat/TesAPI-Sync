// Package api implements the versioned TesAPI Sync HTTP API.
package api

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/ridhomujizat/TesAPI-Sync/internal/dashboard"
	"github.com/ridhomujizat/TesAPI-Sync/internal/store"
)

const maxBodyBytes = 2 << 20

// Server serves the sync API and embedded dashboard.
type Server struct {
	store         store.Store
	publicURL     string
	operatorToken string
	logger        *slog.Logger
}

// New creates a sync API server.
func New(data store.Store, publicURL, operatorToken string, logger *slog.Logger) *Server {
	return &Server{store: data, publicURL: strings.TrimRight(publicURL, "/"), operatorToken: operatorToken, logger: logger}
}

// Handler builds the complete HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /v1/capabilities", s.capabilities)
	mux.Handle("POST /v1/operator/workspaces", http.HandlerFunc(s.createOperatorWorkspace))
	mux.HandleFunc("POST /v1/enrollments/exchange", s.exchangeEnrollment)
	mux.Handle("GET /v1/workspaces/{workspaceID}/snapshot", s.authenticated(http.HandlerFunc(s.snapshot)))
	mux.Handle("GET /v1/workspaces/{workspaceID}/changes", s.authenticated(http.HandlerFunc(s.changes)))
	mux.Handle("POST /v1/workspaces/{workspaceID}/mutations", s.authenticated(http.HandlerFunc(s.mutations)))
	mux.Handle("POST /v1/workspaces/{workspaceID}/invitations", s.authenticated(http.HandlerFunc(s.createInvitation)))
	mux.Handle("GET /v1/workspaces/{workspaceID}/devices", s.authenticated(http.HandlerFunc(s.listDevices)))
	mux.Handle("DELETE /v1/workspaces/{workspaceID}/devices/{deviceID}", s.authenticated(http.HandlerFunc(s.revokeDevice)))
	mux.Handle("/", dashboard.Handler())
	return s.middleware(mux)
}

func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		requestID, err := newRequestID()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "internal_error", "Unable to create request identifier", "")
			return
		}
		w.Header().Set("X-Request-ID", requestID)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self' data:; connect-src 'self'")
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		next.ServeHTTP(w, r)
		s.logger.InfoContext(r.Context(), "http request",
			"request_id", requestID,
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(started).Milliseconds(),
		)
	})
}
