-- +goose Up
SELECT 'up SQL query';
ALTER TABLE users ADD COLUMN username TEXT;
-- +goose Down
SELECT 'down SQL query';
