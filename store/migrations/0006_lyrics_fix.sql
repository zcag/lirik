-- +goose Up
-- How the fixing of a flagged song stands: waiting, working, failed or fixed.
ALTER TABLE lyrics_list ADD COLUMN fix_state TEXT NOT NULL DEFAULT '';
ALTER TABLE lyrics_list ADD COLUMN fix_why TEXT NOT NULL DEFAULT '';
ALTER TABLE lyrics_list ADD COLUMN fix_at INTEGER;
ALTER TABLE lyrics_list ADD COLUMN retry_at INTEGER;
UPDATE lyrics_list SET fix_state = 'waiting', fix_at = at WHERE resolved_at IS NULL AND by != 'lirik';
UPDATE lyrics_list SET fix_state = 'fixed', fix_at = resolved_at WHERE resolution LIKE 'lyrics given%' AND by != 'lirik';

-- +goose Down
ALTER TABLE lyrics_list DROP COLUMN retry_at;
ALTER TABLE lyrics_list DROP COLUMN fix_at;
ALTER TABLE lyrics_list DROP COLUMN fix_why;
ALTER TABLE lyrics_list DROP COLUMN fix_state;
