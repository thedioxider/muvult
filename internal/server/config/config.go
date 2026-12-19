package config

import (
	"fmt"
	"strings"

	"dev.diomentia.space/muvult/internal/database"
	"dev.diomentia.space/muvult/internal/util"
)

type Config struct {
	Database Database
	Server   Server
}

type Database struct {
	Kind database.Kind
	DSN  string
}

type Server struct {
	Addr           string
	TrustedProxies []string
}

func Load() (Config, error) {
	dbKind, err := database.ParseKind(util.EnvString("DATABASE_KIND", string(database.SQLite)))
	if err != nil {
		return Config{}, fmt.Errorf("database: %w", err)
	}

	db := Database{
		Kind: dbKind,
		DSN:  util.EnvString("DATABASE_DSN", ""),
	}

	if db.DSN == "" {
		switch db.Kind {
		case database.SQLite:
			db.DSN = "./data/muvult.sqlite"
		}
	}

	server := Server{
		Addr:           util.EnvString("SERVE_ADDR", "127.0.0.1:8080"),
		TrustedProxies: strings.Fields(util.EnvString("TRUSTED_PROXIES", "")),
	}

	cfg := Config{
		Database: db,
		Server:   server,
	}

	return cfg, nil
}
