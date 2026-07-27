CREATE TABLE workspace_bootstraps (
    id UUID PRIMARY KEY,
    bootstrap_id UUID NOT NULL UNIQUE,
    secret_hash BYTEA NOT NULL UNIQUE,
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    requested_workspace_name TEXT NOT NULL CHECK (char_length(requested_workspace_name) BETWEEN 1 AND 120),
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE enrollment_invitations
    ADD COLUMN invitee_name TEXT CHECK (invitee_name IS NULL OR char_length(invitee_name) BETWEEN 1 AND 80);
