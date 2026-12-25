package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/internal/provider/google"
	"strings"
	"time"
)

func snapshot(ctx context.Context, c bob.DB, r google.Reader, e google.Entry, rep string, start time.Time, account int64, subject string) (err error) {
	var sid int64
	window := start.Format(time.DateOnly)
	if e.Shape == "C" || e.Type == "irregular-rhythm-notification" {
		window = "all"
	}
	err = c.QueryRowContext(ctx, "INSERT INTO ops.streams(provider_account_id,provider_type,representation) VALUES($1,$2,$3) ON CONFLICT(provider_account_id,provider_type,representation,source_family,resolution) DO UPDATE SET provider_type=excluded.provider_type RETURNING id", account, e.Type, rep).Scan(&sid)
	if err != nil {
		return
	}
	_, err = c.ExecContext(ctx, "INSERT INTO ops.coverage(stream_id,window_key,status) VALUES($1,$2,'running') ON CONFLICT(stream_id,window_key) DO UPDATE SET attempted=now(),status='running'", sid, window)
	if err != nil {
		return
	}
	tx, err := c.Begin(ctx)
	if err != nil {
		return
	}
	defer func() {
		tx.Rollback(ctx)
		if err != nil {
			c.ExecContext(ctx, "UPDATE ops.coverage SET status='failed' WHERE stream_id=$1 AND window_key=$2", sid, window)
		}
	}()
	seen := map[[32]byte]int{}
	count := 0
	err = r.Read(ctx, e, rep, start, func(raw json.RawMessage) error {
		var p google.Point
		var m map[string]json.RawMessage
		if json.Unmarshal(raw, &p) != nil || json.Unmarshal(raw, &m) != nil {
			return errors.New("schema")
		}
		agg := strings.HasSuffix(rep, "rollup")
		for k := range m {
			if k != e.Field && k != "name" && k != "dataPointName" && k != "dataSource" && !(agg && (k == "startTime" || k == "endTime" || k == "civilStartTime" || k == "civilEndTime")) {
				return errors.New("unknown field")
			}
		}
		value := m[e.Field]
		if value == nil && agg {
			return nil
		}
		if value == nil || string(value) == "null" {
			return errors.New("missing union")
		}
		table := e.Table
		shape := map[string]string{"I": "interval", "S": "sample", "D": "daily", "E": "session", "C": "catalog"}[e.Shape]
		t := p.Times
		if agg {
			table = e.Aggregate
			shape = "interval"
			delete(m, e.Field)
		} else {
			if err := json.Unmarshal(value, &p); err != nil {
				return err
			}
			t = p.Interval
			if shape == "sample" {
				t.StartTime = p.SampleTime.PhysicalTime
				t.CivilStartTime = p.SampleTime.CivilTime
			}
		}
		queries, err := google.Projection(table, value)
		if err != nil {
			return err
		}
		name := p.Name
		if name == "" {
			name = p.DataPointName
		}
		if name != "" && !strings.HasPrefix(name, "users/"+subject+"/dataTypes/"+e.Type+"/dataPoints/") {
			return errors.New("identity mismatch")
		}
		var normalized any
		dec := json.NewDecoder(strings.NewReader(string(raw)))
		dec.UseNumber()
		if err = dec.Decode(&normalized); err != nil {
			return err
		}
		canon, _ := json.Marshal(normalized)
		hash := sha256.Sum256(canon)
		key := hash
		if name != "" {
			key = sha256.Sum256([]byte(name))
		}
		if agg {
			b, _ := json.Marshal(m)
			key = sha256.Sum256(b)
		}
		n := seen[key]
		if n > 0 && (name != "" || agg) {
			return errors.New("conflict")
		}
		seen[key]++
		count++
		var id int64
		err = tx.QueryRowContext(ctx, `INSERT INTO ingest.records(stream_id,external_id,record_key,payload_hash,occurrence,api_version,payload,window_key) VALUES($1,nullif($2,''),$3,$4,$5,$6,$7,$8) ON CONFLICT(stream_id,record_key,occurrence) DO UPDATE SET payload=excluded.payload,payload_hash=excluded.payload_hash,last_seen_at=now(),absent_since=null,window_key=excluded.window_key RETURNING id`, sid, name, key[:], hash[:], n, e.Version, raw, window).Scan(&id)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM health.records WHERE id=$1", id); err != nil {
			return err
		}
		ns := func(v *time.Time) any {
			if v == nil {
				return nil
			}
			return v.Nanosecond() % 1000
		}
		cs, ce := t.CivilStartTime.Value(), t.CivilEndTime.Value()
		_, err = tx.ExecContext(ctx, `INSERT INTO health.records(id,kind,temporal_kind,start_at,end_at,civil_start_at,civil_end_at,observed_date,start_submicrosecond_ns,end_submicrosecond_ns,civil_start_submicrosecond_ns,civil_end_submicrosecond_ns) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, id, table, shape, t.StartTime, t.EndTime, cs, ce, (google.Civil{Date: p.Date}).Value(), ns(t.StartTime), ns(t.EndTime), ns(cs), ns(ce))
		if err != nil {
			return err
		}
		for _, q := range queries {
			if _, err = tx.ExecContext(ctx, q, id, value); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return
	}
	_, err = tx.ExecContext(ctx, "UPDATE ingest.records SET absent_since=coalesce(absent_since,now()) WHERE stream_id=$1 AND window_key=$2 AND last_seen_at<now()", sid, window)
	if err != nil {
		return
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM ingest.records WHERE stream_id=$1 AND window_key=$2 AND absent_since<=now()-interval '24 hours'", sid, window)
	if err != nil {
		return
	}
	_, err = tx.ExecContext(ctx, "UPDATE ops.coverage SET succeeded=now(),status='succeeded',records=$3 WHERE stream_id=$1 AND window_key=$2", sid, window, count)
	if err != nil {
		return
	}
	return tx.Commit(ctx)
}
