package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
	"github.com/ridhomujizat/TesAPI-Sync/internal/security"
)

type principalKey struct{}

func (s *Server) authenticated(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok || strings.TrimSpace(token) == "" {
			writeError(w, http.StatusUnauthorized, "authentication_required", "Valid device authentication is required", w.Header().Get("X-Request-ID"))
			return
		}
		hash := security.TokenHash(strings.TrimSpace(token))
		principal, err := s.store.Authenticate(r.Context(), hash[:])
		if err != nil {
			writeStoreError(w, r, err)
			return
		}
		if workspaceID := r.PathValue("workspaceID"); workspaceID != "" && workspaceID != principal.WorkspaceID {
			writeError(w, http.StatusNotFound, "not_found", "The requested resource was not found", w.Header().Get("X-Request-ID"))
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), principalKey{}, principal)))
	})
}

func principalFrom(ctx context.Context) model.Principal {
	principal, _ := ctx.Value(principalKey{}).(model.Principal)
	return principal
}
