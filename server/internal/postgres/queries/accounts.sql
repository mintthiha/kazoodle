-- name: CreateAccount :exec
INSERT INTO accounts (id, email, display_name, password_hash, created_at)
VALUES ($1, $2, $3, $4, $5);

-- name: AccountByEmail :one
SELECT * FROM accounts WHERE email = $1;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, account_id, expires_at)
VALUES ($1, $2, $3);

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE account_id = $1 AND expires_at <= now();

-- name: AccountBySession :one
SELECT accounts.*
FROM accounts
JOIN sessions ON sessions.account_id = accounts.id
WHERE sessions.token_hash = $1 AND sessions.expires_at > sqlc.arg(now);

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;
