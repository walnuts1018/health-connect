-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'health_connect_runtime') THEN
  GRANT USAGE ON SCHEMA ingest, health, ops, analytics TO health_connect_runtime;
  GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA ingest, health, ops TO health_connect_runtime;
  GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA ingest, health, ops TO health_connect_runtime;
  GRANT SELECT ON ALL TABLES IN SCHEMA analytics TO health_connect_runtime;
  GRANT SELECT ON public.goose_db_version TO health_connect_runtime;
 END IF;
 IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'health_connect_grafana') THEN
  GRANT USAGE ON SCHEMA analytics TO health_connect_grafana;
  GRANT SELECT ON ALL TABLES IN SCHEMA analytics TO health_connect_grafana;
 END IF;
END $$;
-- +goose StatementEnd
