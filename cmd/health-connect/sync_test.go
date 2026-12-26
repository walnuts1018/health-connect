package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aarondl/opt/omit"
	"github.com/aarondl/opt/omitnull"
	"github.com/shopspring/decimal"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/im"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/stephenafamo/bob/types"
	"github.com/walnuts1018/health-connect/domain"
	"github.com/walnuts1018/health-connect/graph"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store"
	"github.com/walnuts1018/health-connect/store/models"
	"golang.org/x/time/rate"
)

func TestWeightSnapshot(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires isolated PostgreSQL")
	}
	ctx := t.Context()
	db, err := bob.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	account, err := models.HealthProviderAccounts.Insert(
		&models.HealthProviderAccountSetter{
			Provider:        omit.From("test"),
			ExternalSubject: omit.From("synthetic"),
		},
		im.OnConflict(psql.Quote("provider")).DoUpdate(
			im.SetCol("provider").To(im.Excluded("provider")),
		),
	).One(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	id := account.ID
	body := `{"dataPoints":[{"weight":{"sampleTime":{"physicalTime":"2026-01-01T02:00:00.123456789Z"},"weightGrams":61321}}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(body)) }))
	defer srv.Close()
	read := google.Reader{HTTP: srv.Client(), Base: srv.URL, Limit: rate.NewLimiter(rate.Inf, 1)}
	e := google.Entry{Type: "weight", Field: "weight", Shape: "S", Version: "v4", Table: "weight_measurements"}
	run := func() error {
		return snapshot(ctx, db, read, e, "raw", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), id, "synthetic")
	}
	for range 2 {
		if err := run(); err != nil {
			t.Fatal(err)
		}
	}
	body = `{"dataPoints":[{"weight":{"unknown":1}}]}`
	if run() == nil {
		t.Fatal("schema error accepted")
	}
	measurements, err := models.AnalyticsWeightMeasurements.Query(
		sm.Where(models.AnalyticsWeightMeasurements.Columns.Provider.EQ(psql.S("test"))),
		sm.Where(models.AnalyticsWeightMeasurements.Columns.Kilograms.EQ(psql.Arg("61.321"))),
	).All(ctx, db)
	if err != nil || len(measurements) != 1 {
		t.Fatalf("rows %d: %v", len(measurements), err)
	}
	recordID, ok := measurements[0].RecordID.Get()
	if !ok {
		t.Fatal("measurement has no record ID")
	}
	record, err := models.FindHealthRecord(ctx, db, recordID)
	if err != nil {
		t.Fatal(err)
	}
	submicrosecond, ok := record.StartSubmicrosecondNS.Get()
	if !ok || submicrosecond != 789 {
		t.Fatalf("start submicrosecond nanoseconds %d, present %t", submicrosecond, ok)
	}

	gqlReq := httptest.NewRequestWithContext(ctx, http.MethodPost, "/graphql", bytes.NewBufferString(`{"query":"{ weight_measurements(limit: 10) { record_id kilograms } }"}`))
	gqlReq.Header.Set("Content-Type", "application/json")
	gqlRes := httptest.NewRecorder()
	graph.Handler(db).ServeHTTP(gqlRes, gqlReq)
	if gqlRes.Code != http.StatusOK || !strings.Contains(gqlRes.Body.String(), `"kilograms":"61.321"`) {
		t.Fatalf("unexpected graphql response (%d): %s", gqlRes.Code, gqlRes.Body.String())
	}

	skinBody := `{"dataPoints":[{"skinTemperatureSensors":{"sampleTime":{"physicalTime":"2026-01-01T03:00:00Z"},"sensorData":[{"temperatureCelsius":33.4,"metadata":{"measurementLocation":"WRIST","sensorType":"NTC"}}]}}],"nextPageToken":""}`
	skinSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(skinBody)) }))
	defer skinSrv.Close()
	skinRead := google.Reader{HTTP: skinSrv.Client(), Base: skinSrv.URL, Limit: rate.NewLimiter(rate.Inf, 1)}
	skinEntry := google.Entry{Type: "skin-temperature-sensors", Field: "skinTemperatureSensors", Shape: "S", Version: "v4beta", Table: "skin_temperature_samples"}
	if err := snapshot(ctx, db, skinRead, skinEntry, "raw", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), id, "synthetic"); err != nil {
		t.Fatal(err)
	}
	sensorRows, err := models.HealthSkinTemperatureSamplesSensorData.Query().All(ctx, db)
	if err != nil || len(sensorRows) != 1 {
		t.Fatalf("sensor child rows %d: %v", len(sensorRows), err)
	}

	err = db.RunInTx(ctx, nil, func(ctx context.Context, tx bob.Transaction) error {
		stream, err := models.OpsStreams.Insert(
			&models.OpsStreamSetter{
				ProviderAccountID: omit.From(id),
				ProviderType:      omit.From("apple_body_mass"),
				Representation:    omit.From("raw"),
			},
			im.OnConflict(
				psql.Quote("provider_account_id"),
				psql.Quote("provider_type"),
				psql.Quote("representation"),
				psql.Quote("source_family"),
				psql.Quote("resolution"),
			).DoUpdate(im.SetCol("provider_type").To(im.Excluded("provider_type"))),
		).One(ctx, tx)
		if err != nil {
			return err
		}
		rawRec, err := models.IngestRecords.Insert(
			&models.IngestRecordSetter{
				StreamID:    omit.From(stream.ID),
				RecordKey:   omit.From(make([]byte, 32)),
				PayloadHash: omit.From(make([]byte, 32)),
				Occurrence:  omit.From(int32(0)),
				APIVersion:  omit.From("healthkit-v1"),
				Payload:     omit.From(types.NewJSON(json.RawMessage(`{}`))),
				WindowKey:   omit.From("2026-01-01"),
			},
		).One(ctx, tx)
		if err != nil {
			return err
		}
		ts := time.Date(2026, 1, 1, 4, 0, 0, 0, time.UTC)
		if err := store.InsertRecord(ctx, tx, domain.Record{
			ID:           rawRec.ID,
			Kind:         "weight_measurements",
			TemporalKind: "sample",
			Start:        domain.Instant{Physical: &ts},
		}); err != nil {
			return err
		}
		_, err = models.HealthWeightMeasurements.Insert(&models.HealthWeightMeasurementSetter{
			RecordID:  omit.From(rawRec.ID),
			Kilograms: omitnull.From(decimal.RequireFromString("62.5")),
		}).One(ctx, tx)
		return err
	})
	if err != nil {
		t.Fatalf("apple extension boundary insert failed: %v", err)
	}
}
