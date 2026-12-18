package database

import (
	"fmt"
	"strings"
)

type Kind string

const (
	SQLite Kind = "sqlite"
)

func ParseKind(s string) (Kind, error) {
	s = strings.ToLower(strings.TrimSpace(s))

	switch kind := Kind(s); kind {
	case SQLite:
		return kind, nil
	default:
		return "", fmt.Errorf("unsupported database kind %s", kind)
	}
}
