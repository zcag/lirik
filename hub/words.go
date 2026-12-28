package hub

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zcag/lirik/lyrics"
	"github.com/zcag/lirik/now"
	"github.com/zcag/lirik/store"
)

const wordsInMemory = 256

// GivenWords are when the words of the lyrics a song shows are sung, one
// entry per line in order, each with its line's own time; a line without
// Words is left as it is. By says what timed them. No Lines drops the ones
// given before.
type GivenWords struct {
	Song
	By    string     `json:"by"`
	Lines []WordLine `json:"lines"`
}

type WordLine struct {
	AtMs  int64      `json:"at"`
	Words []now.Word `json:"words"`
}

// SetWords keeps word times for the lines the song shows now. They go with
// those lines: other words or other times, and they no longer show.
func (h *Hub) SetWords(ctx context.Context, g GivenWords) (*now.Lyrics, error) {
	_, l, err := h.shownFor(ctx, g.Song)
	if err != nil {
		return nil, err
	}
	if !l.Synced {
		return nil, fmt.Errorf("%w: these lyrics are not synced", ErrInvalid)
	}
	w, err := fitLines(l.Lines, g)
	if err != nil {
		return nil, err
	}
	k := lyrics.WordsKey(l.Lines)
	if w == nil {
		err = h.Store.DropWords(ctx, k)
	} else {
		err = h.Store.PutWords(ctx, k, w, time.Now())
	}
	if err != nil {
		return nil, err
	}
	h.mu.Lock()
	h.words.put(k, w)
	l = h.dressed(l)
	h.mu.Unlock()
	h.changed()
	return l, nil
}

func fitLines(lines []now.Line, g GivenWords) (*store.Words, error) {
	if len(g.Lines) == 0 {
		return nil, nil
	}
	if len(g.Lines) != len(lines) {
		return nil, fmt.Errorf("%w: %d lines for lyrics of %d", ErrInvalid, len(g.Lines), len(lines))
	}
	w := &store.Words{By: strings.TrimSpace(g.By), Lines: make([][]now.Word, len(lines))}
	some := false
	for i, line := range lines {
		if g.Lines[i].AtMs != line.AtMs {
			return nil, fmt.Errorf("%w: line %d is sung at %d, not %d", ErrConflict, i+1, line.AtMs, g.Lines[i].AtMs)
		}
		fit, err := lyrics.FitWords(line.Text, g.Lines[i].Words, lyrics.NextAt(lines, i))
		if err != nil {
			return nil, fmt.Errorf("%w: line %d: %v", ErrInvalid, i+1, err)
		}
		w.Lines[i], some = fit, some || fit != nil
	}
	if !some {
		return nil, fmt.Errorf("%w: no line has words", ErrInvalid)
	}
	return w, nil
}

// dressed is l as it shows: with its words' times and its extras. The
// caller holds h.mu.
func (h *Hub) dressed(l *now.Lyrics) *now.Lyrics { return h.withExtras(h.withWords(l)) }

// withWords is l with the word times kept for its lines, on a copy: the
// lyrics are shared. Lyrics that came with word times keep their own.
func (h *Hub) withWords(l *now.Lyrics) *now.Lyrics {
	if l == nil || !l.Synced || slices.ContainsFunc(l.Lines, func(x now.Line) bool { return x.Words != nil }) {
		return l
	}
	k := lyrics.WordsKey(l.Lines)
	w, ok := h.words.get(k)
	if !ok {
		var err error
		if w, err = h.Store.Words(h.ctx, k); err != nil {
			h.Log.Warn("read word times", "err", err)
			return l
		}
		h.words.put(k, w)
	}
	if w == nil || len(w.Lines) != len(l.Lines) {
		return l
	}
	c := *l
	c.WordsBy, c.Lines = w.By, slices.Clone(l.Lines)
	for i := range c.Lines {
		c.Lines[i].Words = w.Lines[i]
	}
	return &c
}
