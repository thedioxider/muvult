package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"io/fs"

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
	subscriptions subscriptionsRepository
}

func (db *Database) Subscriptions() subscriptions.Repository {
	return &db.subscriptions
}

func Open(ctx context.Context, dsn string) (*Database, error) {
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	conn.SetMaxOpenConns(1)

	pingCtx, cancel := context.WithTimeout(ctx, defaults.DBPingTimeout)
	defer cancel()
	if err := conn.PingContext(pingCtx); err != nil {
		return nil, errors.Join(err, conn.Close())
	}

	queries := generated.New(conn)

	db := Database{
		conn,
		subscriptionsRepository{queries},
	}

	err = db.migrate(ctx)
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}

	return &db, nil
}

func (db *Database) migrate(ctx context.Context) error {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return err
	}

	provider, err := goose.NewProvider(
		goose.DialectSQLite3,
		db.conn,
		files,
	)
	if err != nil {
		return err
	}

	_, err = provider.Up(ctx)
	return err
}

func (db *Database) Close() error {
	return db.conn.Close()
}
