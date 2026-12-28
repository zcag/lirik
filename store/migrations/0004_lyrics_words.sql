-- +goose Up
CREATE TABLE lyrics_words (
	key TEXT PRIMARY KEY,
	words TEXT NOT NULL,
	at INTEGER NOT NULL
);

-- +goose Down
DROP TABLE lyrics_words;
