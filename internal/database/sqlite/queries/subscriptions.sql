-- name: CreateSubscription :exec
INSERT INTO subscriptions (
    id, name, provider, credentials
) VALUES (?, ?, ?, ?);

-- name: GetSubscription :one
SELECT * FROM subscriptions
WHERE id = ? LIMIT 1;

-- name: ListSubscriptions :many
SELECT * FROM subscriptions;

-- name: UpdateSubscription :execrows
UPDATE subscriptions
SET name = ?, credentials = ?
WHERE id = ?;

-- name: DeleteSubscription :execrows
DELETE FROM subscriptions
WHERE id = ?;
