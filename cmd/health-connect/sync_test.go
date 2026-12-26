package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/aarondl/opt/omit"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/im"
	"github.com/stephenafamo/bob/dialect/psql/sm"
	"github.com/walnuts1018/health-connect/provider/google"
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
	var id int64
	account, err := models.HealthProviderAccounts.Insert(
		&models.HealthProviderAccountSetter{
			Provider:        omit.From("test"),
			ExternalSubject: omit.From("synthetic"),
		},
		im.OnConflict(models.HealthProviderAccounts.Columns.Provider).DoUpdate(
			im.SetExpr(models.HealthProviderAccounts.Columns.Provider).To(im.Excluded("provider")),
		),
	).One(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	id = account.ID
	body := `{"dataPoints":[{"weight":{"sampleTime":{"physicalTime":"2026-01-01T02:00:00.123456789Z"},"weightGrams":61321}}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) }))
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
}
