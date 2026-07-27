package api

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
	"github.com/ridhomujizat/TesAPI-Sync/internal/security"
)

type operatorWorkspaceRequest struct {
	Name             string `json:"name"`
	EnrollmentKey    string `json:"enrollmentKey"`
	ExpiresInMinutes int    `json:"expiresInMinutes"`
}

func operatorTokenMatches(header, expected string) bool {
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || strings.TrimSpace(token) == "" || expected == "" {
		return false
	}
	actualHash := sha256.Sum256([]byte(strings.TrimSpace(token)))
	expectedHash := sha256.Sum256([]byte(expected))
	return subtle.ConstantTimeCompare(actualHash[:], expectedHash[:]) == 1
}

func (s *Server) createOperatorWorkspace(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.operatorToken == "" {
		writeError(w, http.StatusNotFound, "not_found", "Operator provisioning is not configured", w.Header().Get("X-Request-ID"))
		return
	}
	if !operatorTokenMatches(r.Header.Get("Authorization"), s.operatorToken) {
		writeError(w, http.StatusUnauthorized, "authentication_required", "Operator authentication is required", w.Header().Get("X-Request-ID"))
		return
	}
	var request operatorWorkspaceRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "A workspace name and expiry are required", w.Header().Get("X-Request-ID"))
		return
	}
	request.Name = strings.TrimSpace(request.Name)
	request.EnrollmentKey = strings.TrimSpace(request.EnrollmentKey)
	if request.ExpiresInMinutes == 0 {
		request.ExpiresInMinutes = 60
	}
	if request.ExpiresInMinutes < 5 || request.ExpiresInMinutes > 1440 {
		writeError(w, http.StatusBadRequest, "invalid_expiry", "Workspace expiry must be between 5 and 1440 minutes", w.Header().Get("X-Request-ID"))
		return
	}
	token, err := security.NewToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "The server could not create the workspace", w.Header().Get("X-Request-ID"))
		return
	}
	expiresAt := time.Now().Add(time.Duration(request.ExpiresInMinutes) * time.Minute)
	hash := security.TokenHash(token)
	var enrollment model.Enrollment
	if request.EnrollmentKey != "" {
		key, parseErr := security.ParseEnrollmentKey(request.EnrollmentKey, time.Now())
		if parseErr != nil {
			writeError(w, http.StatusBadRequest, "invalid_enrollment_key", parseErr.Error(), w.Header().Get("X-Request-ID"))
			return
		}
		request.Name = key.WorkspaceName
		enrollment, err = s.store.CreateWorkspaceFromBootstrap(r.Context(), key.BootstrapID, key.SecretHash[:], request.Name, key.ExpiresAt, hash[:], expiresAt)
	} else {
		if len(request.Name) < 1 || len(request.Name) > 120 {
			writeError(w, http.StatusBadRequest, "invalid_name", "Workspace name must contain 1 to 120 characters", w.Header().Get("X-Request-ID"))
			return
		}
		enrollment, err = s.store.CreateWorkspace(r.Context(), request.Name, hash[:], expiresAt)
	}
	if err != nil {
		s.logger.ErrorContext(r.Context(), "operator workspace creation failed", "error", err)
		writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"workspace":     enrollment.Workspace,
		"role":          enrollment.Role,
		"expiresAt":     enrollment.ExpiresAt,
		"connectionUrl": s.publicURL + "/connect#enrollment=" + token,
	})
}
