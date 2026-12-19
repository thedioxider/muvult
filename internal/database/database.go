package database

import (
	"context"

	"dev.diomentia.space/muvult/internal/users/subscriptions"
)

//go:generate go tool sqlc generate

type Database interface {
	Open(ctx context.Context, dsn string) error
	Close() error
	Subscriptions() (subscriptions.Repository, error)
}

type DatabaseFactory func() Database

var DatabaseRegistry = make(map[Kind]DatabaseFactory)

func Open(ctx context.Context, kind Kind, dsn string) (Database, error) {
	factory, ok := DatabaseRegistry[kind]
	if !ok {
		return nil, NewErrFactoryMissing(kind)
	}

	db := factory()

	if err := db.Open(ctx, dsn); err != nil {
		return nil, err
	}

	return db, nil
}
