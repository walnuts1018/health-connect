package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/domain"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store"
)

func snapshot(ctx context.Context, c bob.DB, r google.Reader, e google.Entry, rep string, start time.Time, account int64, subject string) (err error) {
	var sid int64
	window := start.Format(time.DateOnly)
	if e.Shape == "C" || e.Type == "irregular-rhythm-notification" {
		window = "all"
	}
	err = c.QueryRowContext(ctx, "INSERT INTO ops.streams(provider_account_id,provider_type,representation) VALUES($1,$2,$3) ON CONFLICT(provider_account_id,provider_type,representation,source_family,resolution) DO UPDATE SET provider_type=excluded.provider_type RETURNING id", account, e.Type, rep).Scan(&sid)
	if err != nil {
		return err
	}
	_, err = c.ExecContext(ctx, "INSERT INTO ops.coverage(stream_id,window_key,status) VALUES($1,$2,'running') ON CONFLICT(stream_id,window_key) DO UPDATE SET attempted=now(),status='running'", sid, window)
	if err != nil {
		return err
	}
	tx, err := c.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		tx.Rollback(context.WithoutCancel(ctx))
		if err != nil {
			recordSnapshotFailure(ctx, c, sid, window, e.Version, err)
		}
	}()
	seen := map[[32]byte]int{}
	count := 0
	err = r.Read(ctx, e, rep, start, func(raw json.RawMessage) error {
		var p google.Point
		var m map[string]json.RawMessage
		if json.Unmarshal(raw, &p) != nil || json.Unmarshal(raw, &m) != nil {
			return &google.SchemaError{Payload: raw}
		}
		if rep == "resource" {
			if e.Type == "identity" {
				var identity google.GoogleIdentity
				if json.Unmarshal(raw, &identity) != nil || identity.HealthUserId == nil || *identity.HealthUserId != subject {
					return errors.New("identity mismatch")
				}
			}
			if e.Type != "pairedDevices" {
				p.Name = e.Type
			} else if !strings.HasPrefix(p.Name, "users/"+subject+"/pairedDevices/") {
				return errors.New("device mismatch")
			}
			m = map[string]json.RawMessage{e.Field: raw}
		}
		agg := strings.HasSuffix(rep, "rollup")
		for k := range m {
			if k != e.Field && k != "name" && k != "dataPointName" && k != "dataSource" && !(agg && (k == "startTime" || k == "endTime" || k == "civilStartTime" || k == "civilEndTime")) {
				return &google.SchemaError{Payload: raw}
			}
		}
		value := m[e.Field]
		if value == nil && agg {
			return nil
		}
		if value == nil || string(value) == "null" {
			return &google.SchemaError{Payload: raw}
		}
		table := e.Table
		shape := map[string]string{"I": "interval", "S": "sample", "D": "daily", "E": "session", "C": "catalog"}[e.Shape]
		t := p.Times
		if agg {
			table = e.Aggregate
			shape = "interval"
			delete(m, e.Field)
		} else {
			if rep != "resource" {
				if err := json.Unmarshal(value, &p); err != nil {
					return &google.SchemaError{Payload: raw}
				}
			}
			t = p.Interval
			if shape == "sample" {
				t.StartTime = p.SampleTime.PhysicalTime
				t.StartUtcOffset = p.SampleTime.UtcOffset
				t.CivilStartTime = p.SampleTime.CivilTime
			}
		}
		queries, err := google.Projection(table, value)
		if err != nil {
			return &google.SchemaError{Payload: raw}
		}
		name := p.Name
		if rep == "resource" && e.Type != "pairedDevices" {
			name = e.Type
		}
		if name == "" {
			name = p.DataPointName
		}
		if rep != "resource" && name != "" && !strings.HasPrefix(name, "users/"+subject+"/dataTypes/"+e.Type+"/dataPoints/") {
			return errors.New("identity mismatch")
		}
		canon, err := google.CanonicalRecord(raw)
		if err != nil {
			return &google.SchemaError{Payload: raw}
		}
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
		if name == "" && !agg {
			var previous []byte
			legacyErr := tx.QueryRowContext(ctx, `SELECT record_key FROM ingest.records
                WHERE stream_id=$1 AND window_key=$2 AND occurrence=$3 AND external_id IS NULL
                AND record_key=$4 AND payload=$5::jsonb`, sid, window, n, key[:], raw).Scan(&previous)
			if legacyErr != nil && !errors.Is(legacyErr, sql.ErrNoRows) {
				return legacyErr
			}
			if errors.Is(legacyErr, sql.ErrNoRows) {
				legacyKey, err := legacyAnonymousKey(raw)
				if err != nil {
					return err
				}
				legacyErr = tx.QueryRowContext(ctx, `SELECT record_key FROM ingest.records
                    WHERE stream_id=$1 AND window_key=$2 AND occurrence=$3 AND external_id IS NULL
                    AND record_key=$4 AND payload=$5::jsonb`, sid, window, n, legacyKey[:], raw).Scan(&previous)
				if legacyErr != nil && !errors.Is(legacyErr, sql.ErrNoRows) {
					return legacyErr
				}
				if legacyErr == nil {
					copy(key[:], previous)
				}
			}
		}
		var id int64
		var unchanged bool
		err = tx.QueryRowContext(ctx, `INSERT INTO ingest.records(stream_id,external_id,record_key,payload_hash,occurrence,api_version,payload,window_key) VALUES($1,nullif($2,''),$3,$4,$5,$6,$7,$8) ON CONFLICT(stream_id,record_key,occurrence) DO UPDATE SET payload=excluded.payload,payload_hash=excluded.payload_hash,last_seen_at=now(),absent_since=null,window_key=excluded.window_key RETURNING id,coalesce(old.payload=new.payload,false)`, sid, name, key[:], hash[:], n, e.Version, raw, window).Scan(&id, &unchanged)
		if err != nil {
			return err
		}
		if unchanged {
			return nil
		}
		if _, err = tx.ExecContext(ctx, "DELETE FROM health.records WHERE id=$1", id); err != nil {
			return err
		}
		var origin *int64
		if len(p.DataSource) > 0 && string(p.DataSource) != "null" {
			var source google.GoogleDataSource
			d := json.NewDecoder(strings.NewReader(string(p.DataSource)))
			d.DisallowUnknownFields()
			if err := d.Decode(&source); err != nil {
				return &google.SchemaError{Payload: raw}
			}
			b, _ := json.Marshal(source)
			fingerprint := sha256.Sum256(b)
			var oid int64
			err = tx.QueryRowContext(ctx, `INSERT INTO health.origins(provider_account_id,fingerprint,platform,recording_method,app_identifier,legacy_client_id,oauth_client_id,device_manufacturer,device_display_name,device_form_factor) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT(provider_account_id,fingerprint) DO UPDATE SET fingerprint=excluded.fingerprint RETURNING id`, account, fingerprint[:], source.Platform, source.RecordingMethod, source.Application.PackageName, source.Application.WebClientId, source.Application.GoogleWebClientId, source.Device.Manufacturer, source.Device.DisplayName, source.Device.FormFactor).Scan(&oid)
			if err != nil {
				return err
			}
			origin = &oid
		}
		startOffset, err := offset(t.StartUtcOffset)
		if err != nil {
			return err
		}
		endOffset, err := offset(t.EndUtcOffset)
		if err != nil {
			return err
		}
		err = store.InsertRecord(ctx, tx, domain.Record{ID: id, OriginID: origin, Kind: table, TemporalKind: shape, Start: domain.Instant{OffsetNS: startOffset, Physical: t.StartTime, Civil: t.CivilStartTime.Value()}, End: domain.Instant{OffsetNS: endOffset, Physical: t.EndTime, Civil: t.CivilEndTime.Value()}, ObservedDate: (google.Civil{Date: p.Date}).Value()})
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
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE ingest.records SET absent_since=coalesce(absent_since,now()) WHERE stream_id=$1 AND window_key=$2 AND last_seen_at<now()", sid, window)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM ingest.records WHERE stream_id=$1 AND window_key=$2 AND absent_since<=now()-interval '24 hours'", sid, window)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE ops.coverage SET succeeded=now(),status='succeeded',records=$3 WHERE stream_id=$1 AND window_key=$2", sid, window, count)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func offset(s *string) (*int64, error) {
	if s == nil {
		return nil, nil
	}
	d, err := time.ParseDuration(*s)
	if err != nil {
		return nil, err
	}
	ns := d.Nanoseconds()
	return &ns, nil
}

func legacyAnonymousKey(raw []byte) ([32]byte, error) {
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return [32]byte{}, err
	}
	encoded, err := json.Marshal(value)
	return sha256.Sum256(encoded), err
}
