-- +goose Up
CREATE TABLE accounts (
    id            text PRIMARY KEY,
    -- Already normalized by the server, so a plain UNIQUE is enough.
    email         text NOT NULL CONSTRAINT accounts_email_unique UNIQUE,
    display_name  text NOT NULL,
    password_hash bytea NOT NULL,
    created_at    timestamptz NOT NULL
);

CREATE TABLE sessions (
    -- SHA-256 of the token. The token itself is never stored.
    token_hash bytea PRIMARY KEY,
    account_id text NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);

CREATE INDEX sessions_account_id ON sessions (account_id);

-- +goose Down
DROP TABLE sessions;
DROP TABLE accounts;
