package database

import "dev.diomentia.space/muvult/internal/users/subscriptions"

//go:generate go tool sqlc generate

type Database interface {
	Subscriptions() subscriptions.Repo
}
