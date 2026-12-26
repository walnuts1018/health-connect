package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/aarondl/opt/omit"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/im"
	"github.com/stephenafamo/bob/dialect/psql/um"
	"github.com/walnuts1018/health-connect/provider/google"
	"github.com/walnuts1018/health-connect/store/models"
)

func recordSnapshotFailure(ctx context.Context, db bob.DB, stream int64, window, version string, failure error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	err := db.RunInTx(ctx, nil, func(ctx context.Context, tx bob.Transaction) error {
		status := "failed"
		var schema *google.SchemaError
		var request *google.RequestError
		switch {
		case errors.As(failure, &schema):
			status = "schema_error"
			if len(schema.Payload) > 0 {
				hash := sha256.Sum256(schema.Payload)
				_, err := models.IngestQuarantines.Insert(
					&models.IngestQuarantineSetter{
						StreamID:    omit.From(stream),
						WindowKey:   omit.From(window),
						APIVersion:  omit.From(version),
						Payload:     omit.From(schema.Payload),
						PayloadHash: omit.From(hash[:]),
					},
					im.OnConflict(
						psql.Quote("stream_id"),
						psql.Quote("window_key"),
						psql.Quote("payload_hash"),
					).DoUpdate(
						im.SetCol("last_seen_at").To(psql.F("now")),
					),
				).One(ctx, tx)
				if err != nil {
					return err
				}
			}
		case errors.As(failure, &request):
			switch {
			case request.Status == http.StatusBadRequest || request.Status == http.StatusNotFound:
				status = "unsupported"
			case request.Status == http.StatusForbidden:
				status = "permission_denied"
			case request.Status == http.StatusUnauthorized:
				status = "reauthorization_required"
			case request.Temporary:
				status = "retry_wait"
			}
		}
		_, err := models.OpsCoverages.Update(
			(&models.OpsCoverageSetter{Status: omit.From(status)}).UpdateMod(),
			um.Where(psql.And(
				models.OpsCoverages.Columns.StreamID.EQ(psql.Arg(stream)),
				models.OpsCoverages.Columns.WindowKey.EQ(psql.Arg(window)),
			)),
		).All(ctx, tx)
		return err
	})
	if err != nil {
		log.Print("could not record snapshot failure")
	}
}
