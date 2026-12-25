-- +goose Up
CREATE TABLE health.workout_exports (
 record_id bigint REFERENCES health.workouts(record_id) ON DELETE CASCADE,
 partial_data boolean NOT NULL, mime_type text NOT NULL, raw_tcx bytea NOT NULL,
 sha256 bytea NOT NULL CHECK(octet_length(sha256)=32), fetched_at timestamptz NOT NULL DEFAULT now(),
 parser_version integer NOT NULL, PRIMARY KEY(record_id,partial_data)
);
CREATE TABLE health.workout_activities (
 record_id bigint, partial_data boolean, ord0 integer, sport text, activity_id text, notes text,
 PRIMARY KEY(record_id,partial_data,ord0),
 FOREIGN KEY(record_id,partial_data) REFERENCES health.workout_exports ON DELETE CASCADE
);
CREATE TABLE health.workout_laps (
 record_id bigint,partial_data boolean,ord0 integer,ord1 integer,start_at timestamptz,
 total_seconds numeric,distance_meters numeric,calories integer,intensity text,trigger_method text,
 PRIMARY KEY(record_id,partial_data,ord0,ord1),
 FOREIGN KEY(record_id,partial_data,ord0) REFERENCES health.workout_activities ON DELETE CASCADE
);
CREATE TABLE health.workout_tracks (
 record_id bigint,partial_data boolean,ord0 integer,ord1 integer,ord2 integer,
 PRIMARY KEY(record_id,partial_data,ord0,ord1,ord2),
 FOREIGN KEY(record_id,partial_data,ord0,ord1) REFERENCES health.workout_laps ON DELETE CASCADE
);
CREATE TABLE health.workout_route_points (
 record_id bigint,partial_data boolean,ord0 integer,ord1 integer,ord2 integer,ord3 integer,
 observed_at timestamptz,submicrosecond_ns smallint,latitude numeric,longitude numeric,altitude_meters numeric,
 distance_meters numeric,heart_rate_bpm integer,cadence integer,speed_mps numeric,watts numeric,run_cadence integer,
 PRIMARY KEY(record_id,partial_data,ord0,ord1,ord2,ord3),
 FOREIGN KEY(record_id,partial_data,ord0,ord1,ord2) REFERENCES health.workout_tracks ON DELETE CASCADE
);
CREATE VIEW analytics.workout_route_points AS SELECT p.* FROM health.workout_route_points p JOIN ingest.records i ON i.id=p.record_id WHERE i.absent_since IS NULL;
CREATE TABLE ingest.failed_exports(record_id bigint REFERENCES health.workouts(record_id) ON DELETE CASCADE,partial_data boolean,raw_tcx bytea NOT NULL,failed_at timestamptz DEFAULT now(),PRIMARY KEY(record_id,partial_data));
CREATE INDEX coverage_schedule ON ops.coverage(stream_id,attempted,window_key);
