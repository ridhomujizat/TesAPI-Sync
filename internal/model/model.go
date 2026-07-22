// Package model defines the versioned HTTP and persistence domain types.
package model

import (
	"encoding/json"
	"time"
)

const (
	RoleOwner  = "owner"
	RoleEditor = "editor"
	RoleViewer = "viewer"
)

// Principal is an authenticated workspace device.
type Principal struct {
	DeviceID    string `json:"deviceId"`
	WorkspaceID string `json:"workspaceId"`
	Role        string `json:"role"`
}

// Workspace describes a synchronized workspace.
type Workspace struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	SchemaVersion int       `json:"schemaVersion"`
	CreatedAt     time.Time `json:"createdAt"`
}

// Entity is the current server snapshot of a synchronized entity.
type Entity struct {
	ID            string          `json:"entityId"`
	WorkspaceID   string          `json:"workspaceId"`
	Type          string          `json:"entityType"`
	SchemaVersion int             `json:"schemaVersion"`
	Revision      int64           `json:"revision"`
	ParentID      *string         `json:"parentId,omitempty"`
	Deleted       bool            `json:"deleted"`
	Payload       json.RawMessage `json:"payload,omitempty"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

// Change is one ordered workspace change.
type Change struct {
	Sequence int64 `json:"sequence"`
	Entity
	Operation string `json:"operation"`
}

// Mutation is an idempotent requested entity change.
type Mutation struct {
	MutationID    string          `json:"mutationId"`
	EntityID      string          `json:"entityId"`
	EntityType    string          `json:"entityType"`
	Operation     string          `json:"operation"`
	BaseRevision  int64           `json:"baseRevision"`
	SchemaVersion int             `json:"schemaVersion"`
	ParentID      *string         `json:"parentId,omitempty"`
	Payload       json.RawMessage `json:"payload,omitempty"`
}

// MutationResult reports an accepted or previously accepted mutation.
type MutationResult struct {
	MutationID string `json:"mutationId"`
	EntityID   string `json:"entityId"`
	Revision   int64  `json:"revision"`
	Operation  string `json:"operation"`
}

// Conflict describes a stale entity mutation.
type Conflict struct {
	MutationID     string          `json:"mutationId"`
	EntityID       string          `json:"entityId"`
	BaseRevision   int64           `json:"baseRevision"`
	RemoteRevision int64           `json:"remoteRevision"`
	RemoteDeleted  bool            `json:"remoteDeleted"`
	RemotePayload  json.RawMessage `json:"remotePayload,omitempty"`
}

// Device is a workspace-authorized device.
type Device struct {
	ID          string     `json:"id"`
	DisplayName string     `json:"displayName"`
	Role        string     `json:"role"`
	CreatedAt   time.Time  `json:"createdAt"`
	LastSeenAt  *time.Time `json:"lastSeenAt,omitempty"`
	RevokedAt   *time.Time `json:"revokedAt,omitempty"`
}

// Enrollment is a generated one-time workspace invitation.
type Enrollment struct {
	ID        string
	Workspace Workspace
	Role      string
	ExpiresAt time.Time
}
