package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
	"github.com/ridhomujizat/TesAPI-Sync/internal/store"
)

// ListDevices returns all current and revoked workspace devices.
func (s *Store) ListDevices(ctx context.Context, workspaceID string) ([]model.Device, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.display_name, wd.role, d.created_at, d.last_seen_at, wd.revoked_at
		FROM workspace_devices wd
		JOIN devices d ON d.id = wd.device_id
		WHERE wd.workspace_id = $1
		ORDER BY d.created_at`, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()

	devices := make([]model.Device, 0)
	for rows.Next() {
		var device model.Device
		if err := rows.Scan(&device.ID, &device.DisplayName, &device.Role, &device.CreatedAt, &device.LastSeenAt, &device.RevokedAt); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		devices = append(devices, device)
	}
	return devices, rows.Err()
}

// RevokeDevice revokes a workspace membership and its credentials.
func (s *Store) RevokeDevice(ctx context.Context, principal model.Principal, deviceID string) error {
	if principal.Role != model.RoleOwner {
		return store.ErrForbidden
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin revoke device: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var role string
	err = tx.QueryRow(ctx, `
		SELECT role FROM workspace_devices
		WHERE workspace_id = $1 AND device_id = $2 AND revoked_at IS NULL
		FOR UPDATE`, principal.WorkspaceID, deviceID,
	).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("load device membership: %w", err)
	}
	if role == model.RoleOwner {
		var owners int
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM workspace_devices
			WHERE workspace_id = $1 AND role = 'owner' AND revoked_at IS NULL`, principal.WorkspaceID,
		).Scan(&owners); err != nil {
			return fmt.Errorf("count owners: %w", err)
		}
		if owners <= 1 {
			return fmt.Errorf("%w: last owner cannot be revoked", store.ErrForbidden)
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE workspace_devices SET revoked_at = now()
		WHERE workspace_id = $1 AND device_id = $2`, principal.WorkspaceID, deviceID,
	); err != nil {
		return fmt.Errorf("revoke membership: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE device_tokens SET revoked_at = now()
		WHERE workspace_id = $1 AND device_id = $2 AND revoked_at IS NULL`, principal.WorkspaceID, deviceID,
	); err != nil {
		return fmt.Errorf("revoke device tokens: %w", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_events (id, workspace_id, device_id, action, result, metadata)
		VALUES ($1, $2, $3, 'device.revoked', 'success', jsonb_build_object('revokedDeviceId', $4::text))`, uuid.NewString(), principal.WorkspaceID, principal.DeviceID, deviceID,
	); err != nil {
		return fmt.Errorf("audit device revocation: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit device revocation: %w", err)
	}
	return nil
}
