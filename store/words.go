package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/zcag/lirik/now"
)

// Words are when the words of a song's lines are sung, one entry per line,
// nil for a line without; By is what timed them.
type Words struct {
	By    string       `json:"by,omitempty"`
	Lines [][]now.Word `json:"lines"`
}

// Words are the word times kept under key, nil when there are none.
func (s *Store) Words(ctx context.Context, key string) (*Words, error) {
	var body string
	err := s.r.QueryRowContext(ctx, `SELECT words FROM lyrics_words WHERE key = ?`, key).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	w := &Words{}
	return w, json.Unmarshal([]byte(body), w)
}

func (s *Store) PutWords(ctx context.Context, key string, w *Words, at time.Time) error {
	b, err := json.Marshal(w)
	if err != nil {
		return err
	}
	_, err = s.w.ExecContext(ctx, `INSERT INTO lyrics_words (key, words, at) VALUES (?, ?, ?)
		ON CONFLICT DO UPDATE SET words = excluded.words, at = excluded.at`, key, string(b), ms(at))
	return err
}

func (s *Store) DropWords(ctx context.Context, key string) error {
	_, err := s.w.ExecContext(ctx, `DELETE FROM lyrics_words WHERE key = ?`, key)
	return err
}
