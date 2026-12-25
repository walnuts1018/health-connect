package main

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/provider/google"
)

func bindAccount(ctx context.Context, db bob.DB, r google.Reader, owner string) (int64, error) {
	if err := r.Read(ctx, google.Entry{Type: "identity", Version: "v4", Shape: "C"}, "resource", time.Time{}, func(raw json.RawMessage) error {
		var identity google.GoogleIdentity
		if json.Unmarshal(raw, &identity) != nil || identity.HealthUserId == nil || *identity.HealthUserId != owner {
			return errors.New("identity mismatch")
		}
		return nil
	}); err != nil {
		return 0, err
	}
	var id int64
	err := db.QueryRowContext(ctx, "INSERT INTO health.provider_accounts(provider,external_subject) VALUES('google_health',$1) ON CONFLICT(provider) DO UPDATE SET provider=excluded.provider WHERE health.provider_accounts.external_subject=excluded.external_subject RETURNING id", owner).Scan(&id)
	return id, err
}
