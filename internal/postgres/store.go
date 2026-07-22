// Package postgres implements TesAPI Sync persistence with PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
	"github.com/ridhomujizat/TesAPI-Sync/internal/store"
)

// Store is the PostgreSQL implementation of store.Store.
type Store struct {
	pool *pgxpool.Pool
}

// New creates a PostgreSQL store.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Authenticate resolves a bearer credential to an active workspace device.
func (s *Store) Authenticate(ctx context.Context, tokenHash []byte) (model.Principal, error) {
	var principal model.Principal
	err := s.pool.QueryRow(ctx, `
		SELECT dt.device_id, dt.workspace_id, wd.role
		FROM device_tokens dt
		JOIN workspace_devices wd ON wd.workspace_id = dt.workspace_id AND wd.device_id = dt.device_id
		JOIN devices d ON d.id = dt.device_id
		JOIN workspaces w ON w.id = dt.workspace_id
		WHERE dt.token_hash = $1
		  AND dt.revoked_at IS NULL
		  AND dt.expires_at > now()
		  AND wd.revoked_at IS NULL
		  AND d.status = 'active'
		  AND w.status = 'active'`, tokenHash,
	).Scan(&principal.DeviceID, &principal.WorkspaceID, &principal.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Principal{}, store.ErrUnauthorized
	}
	if err != nil {
		return model.Principal{}, fmt.Errorf("authenticate device: %w", err)
	}
	if _, err := s.pool.Exec(ctx, `
		WITH updated_token AS (
			UPDATE device_tokens SET last_used_at = now() WHERE token_hash = $1
		)
		UPDATE devices SET last_seen_at = now() WHERE id = $2`, tokenHash, principal.DeviceID); err != nil {
		return model.Principal{}, fmt.Errorf("update device activity: %w", err)
	}
	return principal, nil
}

// CreateWorkspace creates a workspace and its first owner invitation.
func (s *Store) CreateWorkspace(ctx context.Context, name string, secretHash []byte, expiresAt time.Time) (model.Enrollment, error) {
	workspaceID := uuid.NewString()
	invitationID := uuid.NewString()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return model.Enrollment{}, fmt.Errorf("begin create workspace: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var workspace model.Workspace
	if err := tx.QueryRow(ctx, `
		INSERT INTO workspaces (id, name) VALUES ($1, $2)
		RETURNING id, name, schema_version, created_at`, workspaceID, name,
	).Scan(&workspace.ID, &workspace.Name, &workspace.SchemaVersion, &workspace.CreatedAt); err != nil {
		return model.Enrollment{}, fmt.Errorf("insert workspace: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO enrollment_invitations (id, workspace_id, secret_hash, role, expires_at)
		VALUES ($1, $2, $3, $4, $5)`, invitationID, workspaceID, secretHash, model.RoleOwner, expiresAt,
	); err != nil {
		return model.Enrollment{}, fmt.Errorf("insert owner invitation: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_events (id, workspace_id, action, result)
		VALUES ($1, $2, 'workspace.created', 'success')`, uuid.NewString(), workspaceID,
	); err != nil {
		return model.Enrollment{}, fmt.Errorf("audit workspace creation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return model.Enrollment{}, fmt.Errorf("commit workspace creation: %w", err)
	}
	return model.Enrollment{ID: invitationID, Workspace: workspace, Role: model.RoleOwner, ExpiresAt: expiresAt}, nil
}
