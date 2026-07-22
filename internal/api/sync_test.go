package api

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/ridhomujizat/TesAPI-Sync/internal/model"
)

func TestValidateMutation(t *testing.T) {
	t.Parallel()
	mutationID := uuid.NewString()
	entityID := uuid.NewString()
	tests := []struct {
		name     string
		mutation model.Mutation
		wantErr  bool
	}{
		{
			name:     "create request",
			mutation: model.Mutation{MutationID: mutationID, EntityID: entityID, EntityType: "request", Operation: "create", SchemaVersion: 1, Payload: json.RawMessage(`{"method":"GET"}`)},
		},
		{
			name:     "update requires revision",
			mutation: model.Mutation{MutationID: uuid.NewString(), EntityID: entityID, EntityType: "request", Operation: "update", SchemaVersion: 1, Payload: json.RawMessage(`{}`)},
			wantErr:  true,
		},
		{
			name:     "reject secret",
			mutation: model.Mutation{MutationID: uuid.NewString(), EntityID: entityID, EntityType: "request", Operation: "create", SchemaVersion: 1, Payload: json.RawMessage(`{"authorization":"Bearer abc"}`)},
			wantErr:  true,
		},
		{
			name:     "delete without payload",
			mutation: model.Mutation{MutationID: uuid.NewString(), EntityID: entityID, EntityType: "request", Operation: "delete", BaseRevision: 1, SchemaVersion: 1},
		},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := validateMutation(test.mutation, map[string]struct{}{})
			if (err != nil) != test.wantErr {
				t.Fatalf("validateMutation() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}

func TestValidateMutationRejectsDuplicate(t *testing.T) {
	t.Parallel()
	id := uuid.NewString()
	seen := map[string]struct{}{id: {}}
	err := validateMutation(model.Mutation{
		MutationID: id, EntityID: uuid.NewString(), EntityType: "request",
		Operation: "create", SchemaVersion: 1, Payload: json.RawMessage(`{}`),
	}, seen)
	if err == nil {
		t.Fatal("validateMutation() accepted duplicate mutation ID")
	}
}
