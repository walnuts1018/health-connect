package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/aarondl/opt/omit"
	"github.com/aarondl/opt/omitnull"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/dm"
	"github.com/stephenafamo/bob/dialect/psql/im"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/stephenafamo/bob/dialect/psql/um"
	"github.com/stephenafamo/bob/types"
	"github.com/walnuts1018/health-connect/domain"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store"
	"github.com/walnuts1018/health-connect/store/models"
)

func snapshot(ctx context.Context, c bob.DB, r google.Reader, e google.Entry, rep string, start time.Time, account int64, subject string) (err error) {
	var sid int64
	window := start.Format(time.DateOnly)
	if e.Shape == "C" || e.Type == "irregular-rhythm-notification" {
		window = "all"
	}
	stream, err := models.OpsStreams.Insert(
		&models.OpsStreamSetter{
			ProviderAccountID: omit.From(account),
			ProviderType:      omit.From(e.Type),
			Representation:    omit.From(rep),
		},
		im.OnConflict(
			models.OpsStreams.Columns.ProviderAccountID,
			models.OpsStreams.Columns.ProviderType,
			models.OpsStreams.Columns.Representation,
			models.OpsStreams.Columns.SourceFamily,
			models.OpsStreams.Columns.Resolution,
		).DoUpdate(
			im.SetExpr(models.OpsStreams.Columns.ProviderType).To(im.Excluded("provider_type")),
		),
	).One(ctx, c)
	if err != nil {
		return err
	}
	sid = stream.ID
	_, err = models.OpsCoverages.Insert(
		&models.OpsCoverageSetter{
			StreamID:  omit.From(sid),
			WindowKey: omit.From(window),
			Status:    omit.From("running"),
		},
		im.OnConflict(models.OpsCoverages.Columns.StreamID, models.OpsCoverages.Columns.WindowKey).DoUpdate(
			im.SetExpr(models.OpsCoverages.Columns.Attempted).To(psql.F("now")),
			im.SetExpr(models.OpsCoverages.Columns.Status).To(psql.S("running")),
		),
	).One(ctx, c)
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
			legacyRecord, legacyErr := findLegacyRecord(ctx, tx, sid, window, n, key[:], raw)
			if legacyErr != nil && !errors.Is(legacyErr, sql.ErrNoRows) {
				return legacyErr
			}
			if errors.Is(legacyErr, sql.ErrNoRows) {
				legacyKey, err := legacyAnonymousKey(raw)
				if err != nil {
					return err
				}
				legacyRecord, legacyErr = findLegacyRecord(ctx, tx, sid, window, n, legacyKey[:], raw)
				if legacyErr != nil && !errors.Is(legacyErr, sql.ErrNoRows) {
					return legacyErr
				}
				if legacyErr == nil {
					copy(key[:], legacyRecord.RecordKey)
				}
			}
		}
		existing, existingErr := models.IngestRecords.Query(
			sm.Where(models.IngestRecords.Columns.StreamID.EQ(psql.Arg(sid))),
			sm.Where(models.IngestRecords.Columns.RecordKey.EQ(psql.Arg(key[:]))),
			sm.Where(models.IngestRecords.Columns.Occurrence.EQ(psql.Arg(int32(n)))),
		).One(ctx, tx)
		if existingErr != nil && !errors.Is(existingErr, sql.ErrNoRows) {
			return existingErr
		}
		unchanged := existingErr == nil && bytes.Equal(existing.PayloadHash, hash[:])
		var externalID *string
		if name != "" {
			externalID = &name
		}
		record, err := models.IngestRecords.Insert(
			&models.IngestRecordSetter{
				StreamID:    omit.From(sid),
				ExternalID:  omitnull.FromPtr(externalID),
				RecordKey:   omit.From(key[:]),
				PayloadHash: omit.From(hash[:]),
				Occurrence:  omit.From(int32(n)),
				APIVersion:  omit.From(e.Version),
				Payload:     omit.From(types.NewJSON(raw)),
				WindowKey:   omit.From(window),
			},
			im.OnConflict(
				models.IngestRecords.Columns.StreamID,
				models.IngestRecords.Columns.RecordKey,
				models.IngestRecords.Columns.Occurrence,
			).DoUpdate(
				im.SetExpr(models.IngestRecords.Columns.Payload).To(im.Excluded("payload")),
				im.SetExpr(models.IngestRecords.Columns.PayloadHash).To(im.Excluded("payload_hash")),
				im.SetExpr(models.IngestRecords.Columns.LastSeenAt).To(psql.F("now")),
				im.SetExpr(models.IngestRecords.Columns.AbsentSince).To(psql.Arg(nil)),
				im.SetExpr(models.IngestRecords.Columns.WindowKey).To(im.Excluded("window_key")),
			),
		).One(ctx, tx)
		if err != nil {
			return err
		}
		if unchanged {
			return nil
		}
		id := record.ID
		if _, err = models.HealthRecords.Delete(
			dm.Where(models.HealthRecords.Columns.ID.EQ(psql.Arg(id))),
		).Exec(ctx, tx); err != nil {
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
			originRecord, err := models.HealthOrigins.Insert(
				&models.HealthOriginSetter{
					ProviderAccountID:  omit.From(account),
					Fingerprint:        omit.From(fingerprint[:]),
					Platform:           omitnull.FromPtr(source.Platform),
					RecordingMethod:    omitnull.FromPtr(source.RecordingMethod),
					AppIdentifier:      omitnull.FromPtr(source.Application.PackageName),
					LegacyClientID:     omitnull.FromPtr(source.Application.WebClientId),
					OauthClientID:      omitnull.FromPtr(source.Application.GoogleWebClientId),
					DeviceManufacturer: omitnull.FromPtr(source.Device.Manufacturer),
					DeviceDisplayName:  omitnull.FromPtr(source.Device.DisplayName),
					DeviceFormFactor:   omitnull.FromPtr(source.Device.FormFactor),
				},
				im.OnConflict(models.HealthOrigins.Columns.ProviderAccountID, models.HealthOrigins.Columns.Fingerprint).DoUpdate(
					im.SetExpr(models.HealthOrigins.Columns.Fingerprint).To(im.Excluded("fingerprint")),
				),
			).One(ctx, tx)
			if err != nil {
				return err
			}
			origin = &originRecord.ID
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
		if table == "weight_measurements" {
			if err = store.InsertGoogleProjection(ctx, tx, table, id, value); err != nil {
				return err
			}
		} else {
			for _, q := range queries {
				if _, err = tx.ExecContext(ctx, q, id, value); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	_, err = models.IngestRecords.Update(
		um.SetExpr(models.IngestRecords.Columns.AbsentSince).To(
			psql.F("coalesce", models.IngestRecords.Columns.AbsentSince, psql.F("now")),
		),
		um.Where(psql.And(
			models.IngestRecords.Columns.StreamID.EQ(psql.Arg(sid)),
			models.IngestRecords.Columns.WindowKey.EQ(psql.Arg(window)),
			models.IngestRecords.Columns.LastSeenAt.LT(psql.F("now")),
		)),
	).Exec(ctx, tx)
	if err != nil {
		return err
	}
	_, err = models.IngestRecords.Delete(
		dm.Where(psql.And(
			models.IngestRecords.Columns.StreamID.EQ(psql.Arg(sid)),
			models.IngestRecords.Columns.WindowKey.EQ(psql.Arg(window)),
			models.IngestRecords.Columns.AbsentSince.LTE(psql.Arg(time.Now().Add(-24*time.Hour))),
		)),
	).Exec(ctx, tx)
	if err != nil {
		return err
	}
	_, err = models.OpsCoverages.Update(
		(&models.OpsCoverageSetter{
			Succeeded: omitnull.From(time.Now()),
			Status:    omit.From("succeeded"),
			Records:   omitnull.From(int64(count)),
		}).UpdateMod(),
		um.Where(psql.And(
			models.OpsCoverages.Columns.StreamID.EQ(psql.Arg(sid)),
			models.OpsCoverages.Columns.WindowKey.EQ(psql.Arg(window)),
		)),
	).Exec(ctx, tx)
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

func findLegacyRecord(ctx context.Context, exec bob.Executor, stream int64, window string, occurrence int, key, payload []byte) (*models.IngestRecord, error) {
	return models.IngestRecords.Query(
		sm.Where(models.IngestRecords.Columns.StreamID.EQ(psql.Arg(stream))),
		sm.Where(models.IngestRecords.Columns.WindowKey.EQ(psql.Arg(window))),
		sm.Where(models.IngestRecords.Columns.Occurrence.EQ(psql.Arg(int32(occurrence)))),
		sm.Where(models.IngestRecords.Columns.ExternalID.IsNull()),
		sm.Where(models.IngestRecords.Columns.RecordKey.EQ(psql.Arg(key))),
		sm.Where(models.IngestRecords.Columns.Payload.EQ(psql.Arg(types.NewJSON(json.RawMessage(payload))))),
	).One(ctx, exec)
}
