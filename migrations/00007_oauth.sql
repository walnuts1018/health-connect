-- +goose Up
CREATE TABLE ops.google_credentials (
    account_id bigint PRIMARY KEY REFERENCES health.provider_accounts(id) ON DELETE CASCADE,
    refresh_token bytea NOT NULL CHECK (octet_length(refresh_token) > 28),
    status text NOT NULL DEFAULT 'authorized' CHECK (status IN ('authorized', 'reauthorization_required')),
    granted_scopes text,
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE ops.google_oauth_state (
    state_hash bytea PRIMARY KEY CHECK (octet_length(state_hash) = 32),
    browser_hash bytea NOT NULL CHECK (octet_length(browser_hash) = 32),
    verifier bytea NOT NULL,
    expires_at timestamptz NOT NULL
);

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'health_connect_runtime') THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON ops.google_credentials, ops.google_oauth_state TO health_connect_runtime;
    END IF;
END $$;
-- +goose StatementEnd
