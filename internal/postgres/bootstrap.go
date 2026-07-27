package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
	"github.com/ridhomujizat/TesAPI-Sync/internal/store"
)

// CreateWorkspaceFromBootstrap atomically consumes a TesAPI key and creates its owner enrollment.
func (s *Store) CreateWorkspaceFromBootstrap(ctx context.Context, bootstrapID string, bootstrapHash []byte, name string, bootstrapExpiresAt time.Time, invitationHash []byte, invitationExpiresAt time.Time) (model.Enrollment, error) {
	workspaceID := uuid.NewString()
	invitationID := uuid.NewString()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.Enrollment{}, fmt.Errorf("begin bootstrap workspace: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var workspace model.Workspace
	if err := tx.QueryRow(ctx, `
		INSERT INTO workspaces (id, name) VALUES ($1, $2)
		RETURNING id, name, schema_version, created_at`, workspaceID, name,
	).Scan(&workspace.ID, &workspace.Name, &workspace.SchemaVersion, &workspace.CreatedAt); err != nil {
		return model.Enrollment{}, fmt.Errorf("insert bootstrap workspace: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO workspace_bootstraps (id, bootstrap_id, secret_hash, workspace_id, requested_workspace_name, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)`, uuid.NewString(), bootstrapID, bootstrapHash, workspaceID, name, bootstrapExpiresAt,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return model.Enrollment{}, store.ErrConflict
		}
		return model.Enrollment{}, fmt.Errorf("consume workspace bootstrap: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO enrollment_invitations (id, workspace_id, secret_hash, role, expires_at)
		VALUES ($1, $2, $3, $4, $5)`, invitationID, workspaceID, invitationHash, model.RoleOwner, invitationExpiresAt,
	); err != nil {
		return model.Enrollment{}, fmt.Errorf("insert bootstrap owner invitation: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_events (id, workspace_id, action, result, metadata)
		VALUES ($1, $2, 'workspace.bootstrap_consumed', 'success', jsonb_build_object('bootstrapId', $3::text))`, uuid.NewString(), workspaceID, bootstrapID,
	); err != nil {
		return model.Enrollment{}, fmt.Errorf("audit bootstrap workspace: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return model.Enrollment{}, fmt.Errorf("commit bootstrap workspace: %w", err)
	}
	return model.Enrollment{ID: invitationID, Workspace: workspace, Role: model.RoleOwner, ExpiresAt: invitationExpiresAt}, nil
}
