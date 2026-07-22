// Package store defines the persistence contract used by HTTP handlers.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

// EnrollmentResult is returned after a one-time invitation exchange.
type EnrollmentResult struct {
	Workspace model.Workspace
	Device    model.Device
}

// Store persists synchronization and authorization state.
type Store interface {
	Authenticate(ctx context.Context, tokenHash []byte) (model.Principal, error)
	ExchangeEnrollment(ctx context.Context, invitationHash, deviceTokenHash []byte, displayName string, tokenExpiresAt time.Time) (EnrollmentResult, error)
	CreateInvitation(ctx context.Context, principal model.Principal, secretHash []byte, role string, expiresAt time.Time) (string, error)
	ListDevices(ctx context.Context, workspaceID string) ([]model.Device, error)
	RevokeDevice(ctx context.Context, principal model.Principal, deviceID string) error
	Snapshot(ctx context.Context, workspaceID string) (model.Workspace, []model.Entity, int64, error)
	Changes(ctx context.Context, workspaceID string, after int64, limit int) ([]model.Change, int64, error)
	ApplyMutations(ctx context.Context, principal model.Principal, mutations []model.Mutation) ([]model.MutationResult, []model.Conflict, error)
}
