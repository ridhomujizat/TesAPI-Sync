package api

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/ridhomujizat/TesAPI-Sync/internal/cursor"
	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
	"github.com/ridhomujizat/TesAPI-Sync/internal/security"
)

var entityTypes = map[string]struct{}{
	"workspace":                       {},
	"collection":                      {},
	"folder":                          {},
	"request":                         {},
	"request_example":                 {},
	"saved_response_example":          {},
	"environment_definition":          {},
	"environment_variable_definition": {},
}

func (s *Server) snapshot(w http.ResponseWriter, r *http.Request) {
	workspaceID := r.PathValue("workspaceID")
	workspace, entities, sequence, err := s.store.Snapshot(r.Context(), workspaceID)
	if err != nil {
		s.logger.ErrorContext(r.Context(), "load snapshot", "error", err)
		writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"workspace": workspace,
		"entities":  entities,
		"cursor":    cursor.Encode(sequence),
	})
}

func (s *Server) changes(w http.ResponseWriter, r *http.Request) {
	after, err := cursor.Decode(r.URL.Query().Get("cursor"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_cursor", "The change cursor is invalid", w.Header().Get("X-Request-ID"))
		return
	}
	limit := 200
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 500 {
			writeError(w, http.StatusBadRequest, "invalid_limit", "Limit must be between 1 and 500", w.Header().Get("X-Request-ID"))
			return
		}
		limit = parsed
	}
	changes, next, err := s.store.Changes(r.Context(), r.PathValue("workspaceID"), after, limit)
	if err != nil {
		s.logger.ErrorContext(r.Context(), "load changes", "error", err)
		writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"changes": changes,
		"cursor":  cursor.Encode(next),
	})
}

type mutationRequest struct {
	Mutations []model.Mutation `json:"mutations"`
}

func (s *Server) mutations(w http.ResponseWriter, r *http.Request) {
	principal := principalFrom(r.Context())
	if principal.Role == model.RoleViewer {
		writeError(w, http.StatusForbidden, "workspace_read_only", "Viewer devices cannot modify this workspace", w.Header().Get("X-Request-ID"))
		return
	}
	var request mutationRequest
	if err := decodeJSON(r, &request); err != nil || len(request.Mutations) == 0 || len(request.Mutations) > 100 {
		writeError(w, http.StatusBadRequest, "invalid_mutations", "Provide between 1 and 100 valid mutations", w.Header().Get("X-Request-ID"))
		return
	}
	seen := make(map[string]struct{}, len(request.Mutations))
	for _, mutation := range request.Mutations {
		if err := validateMutation(mutation, seen); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "invalid_mutation", err.Error(), w.Header().Get("X-Request-ID"))
			return
		}
	}
	results, conflicts, err := s.store.ApplyMutations(r.Context(), principal, request.Mutations)
	if err != nil {
		s.logger.ErrorContext(r.Context(), "apply mutations", "error", err)
		writeStoreError(w, r, err)
		return
	}
	if len(conflicts) > 0 {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":     apiError{Code: "revision_conflict", Message: "One or more entities changed remotely", RequestID: w.Header().Get("X-Request-ID")},
			"conflicts": conflicts,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

func validateMutation(mutation model.Mutation, seen map[string]struct{}) error {
	if _, err := uuid.Parse(mutation.MutationID); err != nil {
		return &validationError{"mutationId must be a UUID"}
	}
	if _, duplicate := seen[mutation.MutationID]; duplicate {
		return &validationError{"mutationId must be unique within a batch"}
	}
	seen[mutation.MutationID] = struct{}{}
	if _, err := uuid.Parse(mutation.EntityID); err != nil {
		return &validationError{"entityId must be a UUID"}
	}
	if mutation.ParentID != nil {
		if _, err := uuid.Parse(*mutation.ParentID); err != nil {
			return &validationError{"parentId must be a UUID"}
		}
	}
	if _, ok := entityTypes[mutation.EntityType]; !ok {
		return &validationError{"entityType is not supported"}
	}
	if mutation.SchemaVersion != 1 {
		return &validationError{"schemaVersion is not supported"}
	}
	switch mutation.Operation {
	case "create":
		if mutation.BaseRevision != 0 {
			return &validationError{"create mutations require baseRevision 0"}
		}
	case "update", "delete":
		if mutation.BaseRevision < 1 {
			return &validationError{"update and delete mutations require a positive baseRevision"}
		}
	default:
		return &validationError{"operation must be create, update, or delete"}
	}
	if mutation.Operation != "delete" {
		if len(mutation.Payload) == 0 {
			return &validationError{"payload is required"}
		}
		if err := security.ValidatePayload(mutation.Payload); err != nil {
			return &validationError{err.Error()}
		}
	}
	return nil
}

type validationError struct{ message string }

func (e *validationError) Error() string { return e.message }
