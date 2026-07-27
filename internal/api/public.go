package api

import (
	"net/http"
	"strings"
	"time"

	"github.com/ridhomujizat/TesAPI-Sync/internal/security"
	"github.com/ridhomujizat/TesAPI-Sync/internal/version"
)

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) capabilities(w http.ResponseWriter, _ *http.Request) {
	features := []string{"enrollment", "snapshot", "changes", "mutations", "devices", "dashboard", "named-invitations", "viewer-read-only"}
	if s.operatorToken != "" {
		features = append(features, "operator-provisioning", "tesapi-enrollment-key-v1")
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"service":              "tesapi-sync",
		"version":              version.Version,
		"commit":               version.Commit,
		"apiVersions":          []string{"v1"},
		"entitySchemaVersions": []int{1},
		"authentication":       []string{"device-bearer-v1"},
		"features":             features,
	})
}

type exchangeEnrollmentRequest struct {
	EnrollmentToken string `json:"enrollmentToken"`
	DeviceName      string `json:"deviceName"`
}

func (s *Server) exchangeEnrollment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var request exchangeEnrollmentRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "A valid enrollment token and device name are required", w.Header().Get("X-Request-ID"))
		return
	}
	request.EnrollmentToken = strings.TrimSpace(request.EnrollmentToken)
	request.DeviceName = strings.TrimSpace(request.DeviceName)
	if request.EnrollmentToken == "" || len(request.DeviceName) < 1 || len(request.DeviceName) > 120 {
		writeError(w, http.StatusBadRequest, "invalid_request", "A valid enrollment token and device name are required", w.Header().Get("X-Request-ID"))
		return
	}

	deviceToken, err := security.NewToken()
	if err != nil {
		s.logger.ErrorContext(r.Context(), "create device token", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "The server could not complete enrollment", w.Header().Get("X-Request-ID"))
		return
	}
	invitationHash := security.TokenHash(request.EnrollmentToken)
	deviceHash := security.TokenHash(deviceToken)
	result, err := s.store.ExchangeEnrollment(r.Context(), invitationHash[:], deviceHash[:], request.DeviceName, time.Now().Add(90*24*time.Hour))
	if err != nil {
		s.logger.WarnContext(r.Context(), "enrollment exchange failed", "error", err)
		writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"deviceToken": deviceToken,
		"device":      result.Device,
		"workspace":   result.Workspace,
	})
}
