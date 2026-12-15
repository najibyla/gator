-- +goose Up
-- Nullable a dessein : NULL signifie "jamais recupere", ce qui
-- distingue un flux neuf d'un flux recupere il y a longtemps.
ALTER TABLE feeds ADD COLUMN last_fetched_at TIMESTAMP;

-- +goose Down
ALTER TABLE feeds DROP COLUMN last_fetched_at;
