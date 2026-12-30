-- +goose Up
-- Who has a listed song now: the queue that tries by itself, or a session after it. Songs lirik listed go the same way.
ALTER TABLE lyrics_list ADD COLUMN fix_step TEXT NOT NULL DEFAULT '';
UPDATE lyrics_list SET fix_state = 'waiting', fix_at = at WHERE resolved_at IS NULL AND fix_state = '';
UPDATE lyrics_list SET fix_step = 'queue' WHERE resolved_at IS NULL;

-- +goose Down
ALTER TABLE lyrics_list DROP COLUMN fix_step;
