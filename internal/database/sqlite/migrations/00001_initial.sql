-- +goose Up
CREATE TABLE subscriptions (
    id TEXT NOT NULL PRIMARY KEY CHECK (length(id) = 36),  -- UUID
    name TEXT NOT NULL DEFAULT '' CHECK (length(name) <= 64),
    provider TEXT NOT NULL CHECK (
        provider IN ('deezer')
    ),
    credentials BLOB NOT NULL
) STRICT;

-- +goose Down
DROP TABLE subscriptions;
