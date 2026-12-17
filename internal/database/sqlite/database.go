package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"

	"dev.diomentia.space/muvult/internal/database"
	"dev.diomentia.space/muvult/internal/database/sqlite/generated"
	"dev.diomentia.space/muvult/internal/users/subscriptions"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Database struct {
	conn          *sql.DB
	subscriptions subscriptionsRepo
}

func (db *Database) Subscriptions() subscriptions.Repo {
	return &db.subscriptions
}

func Open(ctx context.Context, dsn string) (*Database, error) {
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	conn.SetMaxOpenConns(1)

	if err := conn.PingContext(ctx); err != nil {
		conn.Close()
		return nil, err
	}

	queries := generated.New(conn)

	db := Database{
		conn,
		subscriptionsRepo{queries},
	}

	db.migrate(ctx)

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

var _ database.Database = (*Database)(nil)
