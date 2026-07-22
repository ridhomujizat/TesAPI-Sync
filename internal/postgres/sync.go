package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
	"github.com/ridhomujizat/TesAPI-Sync/internal/store"
)

// Snapshot returns the workspace, current entities, and latest change sequence.
func (s *Store) Snapshot(ctx context.Context, workspaceID string) (model.Workspace, []model.Entity, int64, error) {
	var workspace model.Workspace
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, schema_version, created_at
		FROM workspaces WHERE id = $1 AND status = 'active'`, workspaceID,
	).Scan(&workspace.ID, &workspace.Name, &workspace.SchemaVersion, &workspace.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Workspace{}, nil, 0, store.ErrNotFound
	}
	if err != nil {
		return model.Workspace{}, nil, 0, fmt.Errorf("load workspace: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
		SELECT entity_id, workspace_id, entity_type, schema_version, revision,
		       parent_id, deleted, COALESCE(payload, 'null'::jsonb), updated_at
		FROM entities WHERE workspace_id = $1
		ORDER BY entity_type, entity_id`, workspaceID)
	if err != nil {
		return model.Workspace{}, nil, 0, fmt.Errorf("load snapshot entities: %w", err)
	}
	defer rows.Close()

	entities := make([]model.Entity, 0)
	for rows.Next() {
		var entity model.Entity
		if err := rows.Scan(&entity.ID, &entity.WorkspaceID, &entity.Type, &entity.SchemaVersion, &entity.Revision,
			&entity.ParentID, &entity.Deleted, &entity.Payload, &entity.UpdatedAt); err != nil {
			return model.Workspace{}, nil, 0, fmt.Errorf("scan snapshot entity: %w", err)
		}
		entities = append(entities, entity)
	}
	if err := rows.Err(); err != nil {
		return model.Workspace{}, nil, 0, fmt.Errorf("iterate snapshot entities: %w", err)
	}

	var sequence int64
	if err := s.pool.QueryRow(ctx,
		"SELECT COALESCE(max(sequence), 0) FROM change_events WHERE workspace_id = $1", workspaceID,
	).Scan(&sequence); err != nil {
		return model.Workspace{}, nil, 0, fmt.Errorf("load snapshot cursor: %w", err)
	}
	return workspace, entities, sequence, nil
}

// Changes returns ordered workspace changes after a sequence.
func (s *Store) Changes(ctx context.Context, workspaceID string, after int64, limit int) ([]model.Change, int64, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT sequence, entity_id, workspace_id, entity_type, schema_version,
		       entity_revision, parent_id, deleted, COALESCE(payload, 'null'::jsonb),
		       created_at, operation
		FROM change_events
		WHERE workspace_id = $1 AND sequence > $2
		ORDER BY sequence
		LIMIT $3`, workspaceID, after, limit)
	if err != nil {
		return nil, after, fmt.Errorf("load changes: %w", err)
	}
	defer rows.Close()

	changes := make([]model.Change, 0)
	next := after
	for rows.Next() {
		var change model.Change
		if err := rows.Scan(&change.Sequence, &change.ID, &change.WorkspaceID, &change.Type,
			&change.SchemaVersion, &change.Revision, &change.ParentID, &change.Deleted,
			&change.Payload, &change.UpdatedAt, &change.Operation); err != nil {
			return nil, after, fmt.Errorf("scan change: %w", err)
		}
		changes = append(changes, change)
		next = change.Sequence
	}
	if err := rows.Err(); err != nil {
		return nil, after, fmt.Errorf("iterate changes: %w", err)
	}
	return changes, next, nil
}

// ApplyMutations applies a batch atomically with optimistic concurrency.
func (s *Store) ApplyMutations(ctx context.Context, principal model.Principal, mutations []model.Mutation) ([]model.MutationResult, []model.Conflict, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
	if err != nil {
		return nil, nil, fmt.Errorf("begin mutation batch: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	results := make([]model.MutationResult, 0, len(mutations))
	for _, mutation := range mutations {
		result, found, err := existingReceipt(ctx, tx, principal, mutation.MutationID)
		if err != nil {
			return nil, nil, err
		}
		if found {
			results = append(results, result)
			continue
		}

		current, exists, err := lockEntity(ctx, tx, principal.WorkspaceID, mutation.EntityID)
		if err != nil {
			return nil, nil, err
		}
		conflicted := (!exists && (mutation.Operation != "create" || mutation.BaseRevision != 0)) ||
			(exists && (current.Revision != mutation.BaseRevision || mutation.Operation == "create"))
		if conflicted {
			conflict := model.Conflict{
				MutationID:   mutation.MutationID,
				EntityID:     mutation.EntityID,
				BaseRevision: mutation.BaseRevision,
			}
			if exists {
				conflict.RemoteRevision = current.Revision
				conflict.RemoteDeleted = current.Deleted
				conflict.RemotePayload = current.Payload
			}
			return nil, []model.Conflict{conflict}, nil
		}

		revision := int64(1)
		if exists {
			revision = current.Revision + 1
		}
		deleted := mutation.Operation == "delete"
		payload := mutation.Payload
		if deleted {
			payload = nil
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO entities
				(workspace_id, entity_id, entity_type, schema_version, revision, parent_id, deleted, payload, updated_by_device_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (workspace_id, entity_id) DO UPDATE SET
				entity_type = EXCLUDED.entity_type,
				schema_version = EXCLUDED.schema_version,
				revision = EXCLUDED.revision,
				parent_id = EXCLUDED.parent_id,
				deleted = EXCLUDED.deleted,
				payload = EXCLUDED.payload,
				updated_at = now(),
				updated_by_device_id = EXCLUDED.updated_by_device_id`,
			principal.WorkspaceID, mutation.EntityID, mutation.EntityType, mutation.SchemaVersion,
			revision, mutation.ParentID, deleted, payload, principal.DeviceID,
		); err != nil {
			return nil, nil, fmt.Errorf("write entity %s: %w", mutation.EntityID, err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO change_events
				(workspace_id, entity_id, entity_type, schema_version, entity_revision, parent_id, operation, deleted, payload, device_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			principal.WorkspaceID, mutation.EntityID, mutation.EntityType, mutation.SchemaVersion,
			revision, mutation.ParentID, mutation.Operation, deleted, payload, principal.DeviceID,
		); err != nil {
			return nil, nil, fmt.Errorf("write change event: %w", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO mutation_receipts
				(workspace_id, device_id, mutation_id, entity_id, entity_revision, operation)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			principal.WorkspaceID, principal.DeviceID, mutation.MutationID,
			mutation.EntityID, revision, mutation.Operation,
		); err != nil {
			return nil, nil, fmt.Errorf("write mutation receipt: %w", err)
		}
		results = append(results, model.MutationResult{
			MutationID: mutation.MutationID,
			EntityID:   mutation.EntityID,
			Revision:   revision,
			Operation:  mutation.Operation,
		})
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, nil, fmt.Errorf("commit mutation batch: %w", err)
	}
	return results, nil, nil
}

func existingReceipt(ctx context.Context, tx pgx.Tx, principal model.Principal, mutationID string) (model.MutationResult, bool, error) {
	var result model.MutationResult
	err := tx.QueryRow(ctx, `
		SELECT mutation_id, entity_id, entity_revision, operation
		FROM mutation_receipts
		WHERE workspace_id = $1 AND device_id = $2 AND mutation_id = $3`,
		principal.WorkspaceID, principal.DeviceID, mutationID,
	).Scan(&result.MutationID, &result.EntityID, &result.Revision, &result.Operation)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.MutationResult{}, false, nil
	}
	if err != nil {
		return model.MutationResult{}, false, fmt.Errorf("load mutation receipt: %w", err)
	}
	return result, true, nil
}

func lockEntity(ctx context.Context, tx pgx.Tx, workspaceID, entityID string) (model.Entity, bool, error) {
	var entity model.Entity
	err := tx.QueryRow(ctx, `
		SELECT entity_id, workspace_id, entity_type, schema_version, revision,
		       parent_id, deleted, COALESCE(payload, 'null'::jsonb), updated_at
		FROM entities
		WHERE workspace_id = $1 AND entity_id = $2
		FOR UPDATE`, workspaceID, entityID,
	).Scan(&entity.ID, &entity.WorkspaceID, &entity.Type, &entity.SchemaVersion, &entity.Revision,
		&entity.ParentID, &entity.Deleted, &entity.Payload, &entity.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Entity{}, false, nil
	}
	if err != nil {
		return model.Entity{}, false, fmt.Errorf("lock entity: %w", err)
	}
	return entity, true, nil
}
