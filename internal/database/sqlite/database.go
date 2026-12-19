package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"io/fs"

	"dev.diomentia.space/muvult/internal/database"
	"dev.diomentia.space/muvult/internal/database/sqlite/generated"
	"dev.diomentia.space/muvult/internal/defaults"
	"dev.diomentia.space/muvult/internal/users/subscriptions"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Database struct {
	conn          *sql.DB
	subscriptions *subscriptionsRepository
}

func (db *Database) Subscriptions() (subscriptions.Repository, error) {
	if db.subscriptions == nil {
		return nil, database.ErrNotOpen
	}

	return db.subscriptions, nil
}

func (db *Database) Open(ctx context.Context, dsn string) error {
	if db.conn != nil {
		return database.ErrAlreadyOpen
	}

	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return err
	}

	conn.SetMaxOpenConns(1)

	pingCtx, cancel := context.WithTimeout(ctx, defaults.DBPingTimeout)
	defer cancel()
	if err := conn.PingContext(pingCtx); err != nil {
		return errors.Join(err, conn.Close())
	}

	err = migrate(ctx, conn)
	if err != nil {
		return errors.Join(err, db.Close())
	}

	queries := generated.New(conn)

	db.conn = conn
	db.subscriptions = &subscriptionsRepository{queries}

	return nil
}

func migrate(ctx context.Context, conn *sql.DB) error {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}

	provider, err := goose.NewProvider(
		goose.DialectSQLite3,
		conn,
		files,
	)
	if err != nil {
		return err
	}

	_, err = provider.Up(ctx)
	return err
}

func (db *Database) Close() error {
	if db.conn == nil {
		return nil
	}

	err := db.conn.Close()
	db.conn = nil
	db.subscriptions = nil
	return err
}

func init() {
	database.DatabaseRegistry[database.SQLite] = func() database.Database {
		return &Database{}
	}
}
