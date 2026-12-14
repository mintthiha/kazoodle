-- +goose Up
-- The character someone picked, by name. Empty means they have not picked one,
-- which is also what every account made before this has.
ALTER TABLE accounts ADD COLUMN avatar text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE accounts DROP COLUMN avatar;
