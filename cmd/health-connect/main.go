package main

import (
	"context"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stephenafamo/bob"
	"github.com/walnuts1018/health-connect/store/models"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	if err := execute(ctx); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal("command failed")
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
	case "status":
		rows, err := models.OpsCoverages.Query().All(ctx, db)
		if err != nil {
			return err
		}
		for _, v := range rows {
			fmt.Println(v.StreamID, v.WindowKey, v.Status)
		}
		return nil
	case "sync":
		return enqueueResync(ctx, db, os.Args[2:])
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
