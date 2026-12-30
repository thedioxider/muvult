package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"dev.diomentia.space/muvult/internal/components"
	"dev.diomentia.space/muvult/internal/database"
	"dev.diomentia.space/muvult/internal/music/downloader/streamrip"
	"dev.diomentia.space/muvult/internal/server"
	"dev.diomentia.space/muvult/internal/server/config"
)

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	defer components.Cleanup()

	streamripWorker := streamrip.Worker{}
	if err := streamripWorker.Create(); err != nil {
		return err
	}

	text, err := streamripWorker.Call("streamrip mUvU!!")
	if err != nil {
		return err
	}
	fmt.Println(text)

	appCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	// second interruption signal terminates the process immediately
	context.AfterFunc(appCtx, stop)

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Open(
		appCtx,
		cfg.Database.Kind,
		cfg.Database.DSN,
	)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer func() {
		err = errors.Join(err, db.Close())
	}()

	srv := server.Server{
		Config: cfg.Server,
		DB:     db,
	}

	err = srv.Mount()
	if err != nil {
		return err
	}

	return srv.Serve(appCtx)
}
