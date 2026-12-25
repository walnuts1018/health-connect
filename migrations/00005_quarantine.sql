-- +goose Up
CREATE TABLE ingest.quarantine (
    stream_id bigint NOT NULL REFERENCES ops.streams(id) ON DELETE CASCADE,
    window_key text NOT NULL,
    api_version text NOT NULL,
    payload bytea NOT NULL,
    payload_hash bytea NOT NULL CHECK (octet_length(payload_hash) = 32),
    first_seen_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (stream_id, window_key, payload_hash)
);

-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'health_connect_runtime') THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON ingest.quarantine TO health_connect_runtime;
    END IF;
END $$;
-- +goose StatementEnd
