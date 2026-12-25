-- +goose Up
CREATE TABLE ops.resync_windows (
    provider_type text NOT NULL,
    representation text NOT NULL,
    day date NOT NULL,
    requested_at timestamptz NOT NULL DEFAULT now(),
    next_attempt timestamptz NOT NULL DEFAULT now(),
    attempts integer NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    PRIMARY KEY (provider_type, representation, day)
);
CREATE INDEX resync_windows_due_idx ON ops.resync_windows(next_attempt);

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'health_connect_runtime') THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON ops.resync_windows TO health_connect_runtime;
    END IF;
END $$;
-- +goose StatementEnd
