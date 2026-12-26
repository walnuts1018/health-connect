package main

import (
	"context"

	"github.com/pressly/goose/v3"
	"github.com/stephenafamo/bob"
	"github.com/stephenafamo/bob/dialect/psql"
	"github.com/stephenafamo/bob/dialect/psql/sm"
)

const databaseLock int64 = 548392

func migrate(ctx context.Context, db bob.DB) error {
	lock, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer lock.Close()
	if _, err = execBobStatement(ctx, lock, psql.Select(
		sm.Columns(psql.F("pg_advisory_lock", psql.Arg(databaseLock))),
	)); err != nil {
		return err
	}
	return goose.UpContext(ctx, db.DB, "migrations")
}
