package main

import (
	"context"
	"database/sql"
	"strings"

	"github.com/stephenafamo/bob"
)

func execBobStatement(ctx context.Context, conn *sql.Conn, query bob.Query) (sql.Result, error) {
	var statement strings.Builder
	args, err := query.WriteQuery(ctx, &statement, 1)
	if err != nil {
		return nil, err
	}
	return conn.ExecContext(ctx, statement.String(), args...)
}

func queryBobRow(ctx context.Context, conn *sql.Conn, query bob.Query, dest ...any) error {
	var statement strings.Builder
	args, err := query.WriteQuery(ctx, &statement, 1)
	if err != nil {
		return err
	}
	return conn.QueryRowContext(ctx, statement.String(), args...).Scan(dest...)
}
