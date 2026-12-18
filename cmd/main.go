package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"dev.diomentia.space/muvult/internal/database"
	"dev.diomentia.space/muvult/internal/util"
)

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	appCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	dbKind, err := database.ParseKind(util.EnvString("DATABASE_KIND", string(database.SQLite)))
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}

	cfg := config{
		addr:           util.EnvString("SERVE_ADDR", "127.0.0.1:8080"),
		trustedProxies: strings.Fields(util.EnvString("TRUSTED_PROXIES", "")),
		database: databaseConfig{
			kind: dbKind,
			dsn:  util.EnvString("DATABASE_DSN", ""),
		},
	}

	if cfg.database.dsn == "" {
		switch cfg.database.kind {
		case database.SQLite:
			cfg.database.dsn = "./data/muvult.sqlite"
		}
	}

	db, err := database.Open(
		appCtx,
		cfg.database.kind,
		cfg.database.dsn,
	)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer func() {
		err = errors.Join(err, db.Close())
	}()

	app := application{
		config: cfg,
		db:     db,
	}

	handler, err := app.mount()
	if err != nil {
		return err
	}

	return app.serve(handler)
}
