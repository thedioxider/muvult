package database

import (
	"context"
	"fmt"

	"dev.diomentia.space/muvult/internal/database/sqlite"
	"dev.diomentia.space/muvult/internal/users/subscriptions"
)

//go:generate go tool sqlc generate

type Database interface {
	Close() error
	Subscriptions() subscriptions.Repository
}

func Open(ctx context.Context, kind Kind, dsn string) (Database, error) {
	switch kind {
	case SQLite:
		return sqlite.Open(ctx, dsn)
	default:
		return nil, fmt.Errorf("couldn't open database of kind %s", kind)
	}
}
