-- +goose Up
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
CREATE SCHEMA ingest;
CREATE SCHEMA health;
CREATE SCHEMA ops;
CREATE SCHEMA analytics;

CREATE TABLE health.person (
    id smallint PRIMARY KEY CHECK (id = 1)
);
INSERT INTO health.person VALUES (1);

CREATE TABLE health.provider_accounts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    person_id smallint NOT NULL DEFAULT 1 REFERENCES health.person(id),
    provider text NOT NULL,
    external_subject text NOT NULL CHECK (external_subject <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider),
    UNIQUE (provider, external_subject)
);

CREATE TABLE health.origins (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    provider_account_id bigint NOT NULL REFERENCES health.provider_accounts(id),
    fingerprint bytea NOT NULL CHECK (octet_length(fingerprint) = 32),
    platform text,
    recording_method text,
    app_identifier text,
    legacy_client_id text,
    oauth_client_id text,
    device_manufacturer text,
    device_display_name text,
    device_form_factor text,
    UNIQUE (provider_account_id, fingerprint)
);

CREATE TABLE ops.streams (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    provider_account_id bigint NOT NULL REFERENCES health.provider_accounts(id),
    provider_type text NOT NULL,
    representation text NOT NULL CHECK (representation IN
      ('raw','reconciled','physical_rollup','civil_rollup','resource','export')),
    source_family text NOT NULL DEFAULT 'all',
    resolution text NOT NULL DEFAULT '',
    UNIQUE (provider_account_id, provider_type, representation, source_family, resolution)
);

CREATE TABLE ingest.records (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    stream_id bigint NOT NULL REFERENCES ops.streams(id),
    external_id text,
    record_key bytea NOT NULL CHECK (octet_length(record_key) = 32),
    payload_hash bytea NOT NULL CHECK (octet_length(payload_hash) = 32),
    occurrence integer NOT NULL DEFAULT 0 CHECK (occurrence >= 0),
    api_version text NOT NULL,
    payload jsonb NOT NULL,
    fetched_at timestamptz NOT NULL DEFAULT now(),
    first_seen_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (stream_id, record_key, occurrence)
);
CREATE UNIQUE INDEX records_named_unique
    ON ingest.records(stream_id, external_id) WHERE external_id IS NOT NULL;

CREATE TABLE health.records (
    id bigint PRIMARY KEY REFERENCES ingest.records(id) ON DELETE CASCADE,
    kind text NOT NULL,
    origin_id bigint REFERENCES health.origins(id),
    temporal_kind text NOT NULL CHECK (temporal_kind IN ('sample','interval','daily','session','catalog')),
    start_at timestamptz,
    end_at timestamptz,
    start_submicrosecond_ns smallint CHECK (start_submicrosecond_ns BETWEEN 0 AND 999),
    end_submicrosecond_ns smallint CHECK (end_submicrosecond_ns BETWEEN 0 AND 999),
    start_offset_ns bigint,
    end_offset_ns bigint,
    civil_start_at timestamp,
    civil_end_at timestamp,
    civil_start_submicrosecond_ns smallint CHECK (civil_start_submicrosecond_ns BETWEEN 0 AND 999),
    civil_end_submicrosecond_ns smallint CHECK (civil_end_submicrosecond_ns BETWEEN 0 AND 999),
    observed_date date,
    CHECK (end_at IS NULL OR start_at IS NULL OR end_at >= start_at),
    CHECK (temporal_kind <> 'daily' OR observed_date IS NOT NULL),
    CHECK (temporal_kind <> 'sample' OR start_at IS NOT NULL OR civil_start_at IS NOT NULL),
    CHECK (temporal_kind NOT IN ('interval','session') OR
      (start_at IS NOT NULL AND end_at IS NOT NULL) OR
      (civil_start_at IS NOT NULL AND civil_end_at IS NOT NULL)),
    UNIQUE (id, kind)
);
CREATE INDEX health_records_kind_time_idx ON health.records(kind, start_at DESC);
CREATE INDEX health_records_kind_date_idx ON health.records(kind, observed_date DESC);

ALTER TABLE ingest.records ADD COLUMN window_key text NOT NULL, ADD COLUMN absent_since timestamptz;
CREATE TABLE ops.coverage(stream_id bigint REFERENCES ops.streams,window_key text,status text NOT NULL,attempted timestamptz DEFAULT now(),succeeded timestamptz,records bigint,PRIMARY KEY(stream_id,window_key));
CREATE VIEW analytics.sync_status AS SELECT provider_type,representation,window_key,status,attempted,succeeded,records FROM ops.streams s LEFT JOIN ops.coverage c ON c.stream_id=s.id;
