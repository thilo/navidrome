-- +goose Up
ALTER TABLE annotation ADD COLUMN hidden BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE annotation DROP COLUMN hidden;
