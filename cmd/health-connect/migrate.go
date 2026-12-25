package main

import (
	"context"

	"github.com/pressly/goose/v3"
	"github.com/stephenafamo/bob"
)

const databaseLock int64 = 548392

func migrate(ctx context.Context, db bob.DB) error {
	lock, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer lock.Close()
	if _, err = lock.ExecContext(ctx, "SELECT pg_advisory_lock($1)", databaseLock); err != nil {
		return err
	}
	return goose.UpContext(ctx, db.DB, "migrations")
}
