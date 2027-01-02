-- +goose NO TRANSACTION
-- +goose Up
-- 既存テーブル(約1,248万行)への書き込みをブロックせずに作成するためCONCURRENTLYを使用する。
-- sync.goの不在レコード更新(WHERE stream_id = $1 AND window_key = $2 AND last_seen_at < now())と
-- レガシー匿名レコード検索(WHERE stream_id = $1 AND window_key = $2 ...)で全stream_id走査を避けるために必要。
CREATE INDEX CONCURRENTLY IF NOT EXISTS ingest_records_stream_window_last_seen_idx
    ON ingest.records (stream_id, window_key, last_seen_at);

-- sync.goの期限切れ不在レコード削除(WHERE stream_id = $1 AND window_key = $2 AND absent_since <= $3)で
-- absent_sinceが設定済みの行だけを対象に絞り込むために部分インデックスを作成する。
CREATE INDEX CONCURRENTLY IF NOT EXISTS ingest_records_stream_window_absent_idx
    ON ingest.records (stream_id, window_key, absent_since)
    WHERE absent_since IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS ingest.ingest_records_stream_window_absent_idx;
DROP INDEX CONCURRENTLY IF EXISTS ingest.ingest_records_stream_window_last_seen_idx;
