package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
	"github.com/ridhomujizat/TesAPI-Sync/internal/security"
)

type invitationRequest struct {
	InviteeName      string `json:"inviteeName"`
	Role             string `json:"role"`
	ExpiresInMinutes int    `json:"expiresInMinutes"`
}

func (s *Server) createInvitation(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal := principalFrom(r.Context())
	if principal.Role != model.RoleOwner {
		writeError(w, http.StatusForbidden, "owner_required", "Only workspace owners can create invitations", w.Header().Get("X-Request-ID"))
		return
	}
	var request invitationRequest
	if err := decodeJSON(r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "A valid role and expiry are required", w.Header().Get("X-Request-ID"))
		return
	}
	request.Role = strings.ToLower(strings.TrimSpace(request.Role))
	request.InviteeName = strings.TrimSpace(request.InviteeName)
	if request.InviteeName == "" {
		request.InviteeName = "Teammate"
	}
	if len(request.InviteeName) > 80 {
		writeError(w, http.StatusBadRequest, "invalid_invitee_name", "Invitee name must contain 1 to 80 characters", w.Header().Get("X-Request-ID"))
		return
	}
	if request.Role != model.RoleOwner && request.Role != model.RoleEditor && request.Role != model.RoleViewer {
		writeError(w, http.StatusBadRequest, "invalid_role", "Role must be owner, editor, or viewer", w.Header().Get("X-Request-ID"))
		return
	}
	if request.ExpiresInMinutes == 0 {
		request.ExpiresInMinutes = 60
	}
	if request.ExpiresInMinutes < 5 || request.ExpiresInMinutes > 1440 {
		writeError(w, http.StatusBadRequest, "invalid_expiry", "Invitation expiry must be between 5 and 1440 minutes", w.Header().Get("X-Request-ID"))
		return
	}
	token, err := security.NewToken()
	if err != nil {
		s.logger.ErrorContext(r.Context(), "create invitation token", "error", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "The server could not create an invitation", w.Header().Get("X-Request-ID"))
		return
	}
	hash := security.TokenHash(token)
	expiresAt := time.Now().Add(time.Duration(request.ExpiresInMinutes) * time.Minute)
	id, err := s.store.CreateInvitation(r.Context(), principal, hash[:], request.InviteeName, request.Role, expiresAt)
	if err != nil {
		s.logger.ErrorContext(r.Context(), "create invitation", "error", err)
		writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"id":            id,
		"inviteeName":   request.InviteeName,
		"role":          request.Role,
		"expiresAt":     expiresAt,
		"connectionUrl": fmt.Sprintf("%s/connect#enrollment=%s", s.publicURL, token),
	})
}

func (s *Server) listDevices(w http.ResponseWriter, r *http.Request) {
	principal := principalFrom(r.Context())
	if principal.Role != model.RoleOwner {
		writeError(w, http.StatusForbidden, "owner_required", "Only workspace owners can manage devices", w.Header().Get("X-Request-ID"))
		return
	}
	devices, err := s.store.ListDevices(r.Context(), principal.WorkspaceID)
	if err != nil {
		s.logger.ErrorContext(r.Context(), "list devices", "error", err)
		writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": devices})
}

func (s *Server) revokeDevice(w http.ResponseWriter, r *http.Request) {
	principal := principalFrom(r.Context())
	deviceID := r.PathValue("deviceID")
	if _, err := uuid.Parse(deviceID); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_device", "Device ID must be a UUID", w.Header().Get("X-Request-ID"))
		return
	}
	if err := s.store.RevokeDevice(r.Context(), principal, deviceID); err != nil {
		s.logger.WarnContext(r.Context(), "revoke device failed", "error", err)
		writeStoreError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
