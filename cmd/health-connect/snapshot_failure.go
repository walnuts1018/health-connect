package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/provider/google"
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
				_, err := tx.ExecContext(ctx, `INSERT INTO ingest.quarantine(stream_id,window_key,api_version,payload,payload_hash)
 VALUES($1,$2,$3,$4,$5)
 ON CONFLICT(stream_id,window_key,payload_hash) DO UPDATE SET last_seen_at=now()`, stream, window, version, schema.Payload, hash[:])
				if err != nil {
					return err
				}
			}
		case errors.As(failure, &request):
			switch {
			case request.Status == http.StatusForbidden:
				status = "permission_denied"
			case request.Status == http.StatusUnauthorized:
				status = "reauthorization_required"
			case request.Temporary:
				status = "retry_wait"
			}
		}
		_, err := tx.ExecContext(ctx, "UPDATE ops.coverage SET status=$1 WHERE stream_id=$2 AND window_key=$3", status, stream, window)
		return err
	})
	if err != nil {
		log.Print("could not record snapshot failure")
	}
}
