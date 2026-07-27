package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
	"github.com/ridhomujizat/TesAPI-Sync/internal/store"
)

// ExchangeEnrollment consumes a one-time invitation and creates a device credential.
func (s *Store) ExchangeEnrollment(ctx context.Context, invitationHash, deviceTokenHash []byte, displayName string, tokenExpiresAt time.Time) (store.EnrollmentResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return store.EnrollmentResult{}, fmt.Errorf("begin enrollment exchange: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var invitationID, role, assignedName string
	var workspace model.Workspace
	err = tx.QueryRow(ctx, `
		SELECT i.id, i.role, COALESCE(NULLIF(i.invitee_name, ''), $2), w.id, w.name, w.schema_version, w.created_at
		FROM enrollment_invitations i
		JOIN workspaces w ON w.id = i.workspace_id
		WHERE i.secret_hash = $1
		  AND i.used_at IS NULL
		  AND i.expires_at > now()
		  AND w.status = 'active'
		FOR UPDATE`, invitationHash, displayName,
	).Scan(&invitationID, &role, &assignedName, &workspace.ID, &workspace.Name, &workspace.SchemaVersion, &workspace.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.EnrollmentResult{}, store.ErrUnauthorized
	}
	if err != nil {
		return store.EnrollmentResult{}, fmt.Errorf("load enrollment invitation: %w", err)
	}

	device := model.Device{ID: uuid.NewString(), DisplayName: assignedName, Role: role}
	if err := tx.QueryRow(ctx, `
		INSERT INTO devices (id, display_name) VALUES ($1, $2)
		RETURNING created_at`, device.ID, device.DisplayName,
	).Scan(&device.CreatedAt); err != nil {
		return store.EnrollmentResult{}, fmt.Errorf("insert device: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO workspace_devices (workspace_id, device_id, role)
		VALUES ($1, $2, $3)`, workspace.ID, device.ID, role,
	); err != nil {
		return store.EnrollmentResult{}, fmt.Errorf("insert workspace device: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO device_tokens (id, workspace_id, device_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4, $5)`, uuid.NewString(), workspace.ID, device.ID, deviceTokenHash, tokenExpiresAt,
	); err != nil {
		return store.EnrollmentResult{}, fmt.Errorf("insert device token: %w", err)
	}
	if _, err := tx.Exec(ctx, "UPDATE enrollment_invitations SET used_at = now() WHERE id = $1", invitationID); err != nil {
		return store.EnrollmentResult{}, fmt.Errorf("consume invitation: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_events (id, workspace_id, device_id, action, result, metadata)
		VALUES ($1, $2, $3, 'device.enrolled', 'success', jsonb_build_object('role', $4::text))`,
		uuid.NewString(), workspace.ID, device.ID, role,
	); err != nil {
		return store.EnrollmentResult{}, fmt.Errorf("audit enrollment: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return store.EnrollmentResult{}, fmt.Errorf("commit enrollment exchange: %w", err)
	}
	return store.EnrollmentResult{Workspace: workspace, Device: device}, nil
}

// CreateInvitation creates an expiring one-time invitation for a workspace.
func (s *Store) CreateInvitation(ctx context.Context, principal model.Principal, secretHash []byte, inviteeName, role string, expiresAt time.Time) (string, error) {
	if principal.Role != model.RoleOwner {
		return "", store.ErrForbidden
	}
	id := uuid.NewString()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("begin create invitation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `
		INSERT INTO enrollment_invitations
			(id, workspace_id, secret_hash, invitee_name, role, expires_at, created_by_device_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`, id, principal.WorkspaceID, secretHash, inviteeName, role, expiresAt, principal.DeviceID,
	); err != nil {
		return "", fmt.Errorf("create invitation: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_events (id, workspace_id, device_id, action, result, metadata)
		VALUES ($1, $2, $3, 'invitation.created', 'success', jsonb_build_object('role', $4::text, 'inviteeName', $5::text))`,
		uuid.NewString(), principal.WorkspaceID, principal.DeviceID, role, inviteeName,
	); err != nil {
		return "", fmt.Errorf("audit invitation creation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("commit invitation creation: %w", err)
	}
	return id, nil
}
