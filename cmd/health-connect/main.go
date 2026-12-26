package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stephenafamo/bob"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := execute(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatalf("command failed: %v", err)
	}
}
func execute(ctx context.Context) error {
	env := os.Getenv
	if len(os.Args) < 2 || env("DATABASE_URL") == "" {
		return errors.New("configuration")
	}
	db, err := bob.Open("pgx", env("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	switch os.Args[1] {
	case "migrate":
		if len(os.Args) != 3 || os.Args[2] != "up" {
			return errors.New("usage")
		}
		return migrate(ctx, db)
	case "collect":
		return collect(ctx, db)
	case "run":
	default:
		return errors.New("command")
	}
	srv, err := serve(ctx, db)
	if err != nil {
		return err
	}
	defer srv.Close()
	<-ctx.Done()
	return ctx.Err()
}
