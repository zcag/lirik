package hub

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zcag/lirik/extras"
	"github.com/zcag/lirik/lyrics"
	"github.com/zcag/lirik/now"
)

const (
	extrasInMemory = 256
	extrasRetry    = 10 * time.Minute
	extrasTimeout  = 5 * time.Minute
	extrasAtOnce   = 2
)

// extrasState holds extras read or made lately, by extras.Key: a nil entry
// is one looked for and not there, so it is made only when asked.
type extrasState struct {
	made    recent[*extras.Made]
	loading map[string]bool
	making  map[string]bool
	failed  map[string]failure
	slots   chan struct{}
}

type failure struct {
	at  time.Time
	err string
}

func (h *Hub) startExtras() {
	h.ext = extrasState{made: newRecent[*extras.Made](extrasInMemory), loading: map[string]bool{}, making: map[string]bool{}, failed: map[string]failure{},
		slots: make(chan struct{}, extrasAtOnce)}
}

// ExtrasOn says whether lirik can make extras: a provider is set up.
func (h *Hub) ExtrasOn() bool { return h.Extras != nil }

func (h *Hub) extrasLang() string {
	if h.Extras != nil && h.Extras.Lang != "" {
		return h.Extras.Lang
	}
	return "en"
}

// extrasKey names the extras of l, split or not: how long lines are cut
// can change, when their words get times, and the song keeps its extras.
func (h *Hub) extrasKey(l *now.Lyrics) string {
	return extras.Key(lyrics.Whole(l.Lines), h.extrasLang())
}

// withExtras is l, as split, with the extras of its words, when there are
// any or they are being made; the caller holds h.mu. Extras not in memory
// are read from the store, and shown once read; ones made before a line
// was cut as it is now get its parts added.
func (h *Hub) withExtras(l *now.Lyrics, t now.Track) *now.Lyrics {
	if l == nil || len(l.Lines) == 0 {
		return l
	}
	k := h.extrasKey(l)
	if m, ok := h.ext.made.get(k); ok && m != nil {
		h.makeExtras(l, t)
		s := m.Song
		s.State = "ready"
		return h.markMain(extras.Apply(l, m, s))
	}
	if h.ext.making[k] {
		return extras.Apply(l, nil, now.Extras{State: "making", Lang: h.extrasLang()})
	}
	if f, ok := h.ext.failed[k]; ok && time.Since(f.at) < extrasRetry {
		return extras.Apply(l, nil, now.Extras{State: "failed", Lang: h.extrasLang(), Error: f.err})
	}
	if _, ok := h.ext.made.get(k); !ok && !h.ext.loading[k] {
		h.ext.loading[k] = true
		go h.loadExtras(k)
	}
	return l
}

func (h *Hub) loadExtras(k string) {
	m, _, err := h.Store.Extras(h.ctx, k)
	h.mu.Lock()
	delete(h.ext.loading, k)
	_, decided := h.ext.made.get(k)
	if err == nil && !decided {
		h.ext.made.put(k, m)
	}
	h.mu.Unlock()
	if err != nil {
		h.Log.Warn("read extras", "err", err)
	}
	if m != nil {
		h.changed()
	}
}

// makeExtras makes the extras of l's words, once: kept ones are read,
// others made by the provider, in the background. The caller holds h.mu.
func (h *Hub) makeExtras(l *now.Lyrics, t now.Track) {
	if h.Extras == nil || l == nil || len(l.Lines) == 0 {
		return
	}
	k, lines := h.extrasKey(l), extras.Distinct(l.Lines)
	if m, _ := h.ext.made.get(k); m != nil && m.Has(lines) || h.ext.making[k] {
		return
	}
	if f, ok := h.ext.failed[k]; ok && time.Since(f.at) < extrasRetry {
		return
	}
	h.ext.making[k] = true
	go h.changed()
	title, artist := t.Title, strings.Join(t.Artists, ", ")
	go func() {
		m, err := h.made(k, title, artist, lines)
		h.mu.Lock()
		delete(h.ext.making, k)
		if err != nil {
			h.ext.failed[k] = failure{time.Now(), err.Error()}
		} else {
			delete(h.ext.failed, k)
			h.ext.made.put(k, m)
		}
		h.mu.Unlock()
		if err != nil {
			h.Log.Warn("make extras", "song", title, "err", err)
		}
		h.changed()
	}()
}

func (h *Hub) made(k, title, artist string, lines []string) (*extras.Made, error) {
	had, _, err := h.Store.Extras(h.ctx, k)
	if err != nil || had != nil && had.Has(lines) {
		return had, err
	}
	h.ext.slots <- struct{}{}
	defer func() { <-h.ext.slots }()
	ctx, cancel := context.WithTimeout(h.ctx, extrasTimeout)
	defer cancel()
	t0 := time.Now()
	m, err := h.Extras.Make(ctx, title, artist, lines)
	if err != nil {
		return nil, err
	}
	m.Song.At = t0.UTC().Truncate(time.Second)
	h.Log.Info("extras made", "song", title, "lines", len(lines), "took", time.Since(t0).Round(time.Second))
	if had != nil {
		m = had.With(m)
	}
	return m, h.Store.PutExtras(h.ctx, k, title, artist, m, m.Song.Own, t0)
}

// MakeExtras makes the extras of what shows for the song s names, and
// answers with the lyrics as they show now: "making" until they are made.
func (h *Hub) MakeExtras(ctx context.Context, s Song) (*now.Lyrics, error) {
	if h.Extras == nil {
		return nil, fmt.Errorf("%w: no extras provider is set up (--extras-url)", ErrInvalid)
	}
	t, l, err := h.shownFor(ctx, s)
	if err != nil {
		return nil, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	l = h.split(l)
	h.makeExtras(l, t)
	return h.withExtras(l, t), nil
}

// shownFor is the song s names and the lyrics it shows, looked up when
// lirik has not yet.
func (h *Hub) shownFor(ctx context.Context, s Song) (now.Track, *now.Lyrics, error) {
	t, _, err := h.track(s)
	if err != nil {
		return t, nil, err
	}
	h.mu.Lock()
	l, _ := h.lyricsOf(t)
	h.mu.Unlock()
	if l == nil {
		if l, _, err = h.LyricsFor(ctx, t); err != nil {
			return t, nil, err
		}
	}
	if l == nil || len(l.Lines) == 0 {
		return t, nil, fmt.Errorf("%w: no lyrics for %q", ErrInvalid, t.Title)
	}
	return t, l, nil
}

// makeSessionExtras makes the extras of what a session of source id
// shows, while it still plays title: a report naming a new song comes
// before lirik holds it.
func (h *Hub) makeSessionExtras(id int64, session, title string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, s := range h.held[id] {
		if s.ID == session && s.Track.Title == title {
			l, _ := h.lyricsOf(s.Track)
			h.makeExtras(h.split(l), s.Track)
		}
	}
}

// GivenExtras are extras given for the song s names: Song about the song,
// Lines one per line of the lyrics it shows, in order.
type GivenExtras struct {
	Song
	About now.Extras       `json:"song"`
	Lines []now.LineExtras `json:"lines"`
}

// SetExtras keeps extras given for the words the song shows; they win
// over made ones. With no lines it drops the kept ones, given or made, so
// they are made again when asked.
func (h *Hub) SetExtras(ctx context.Context, g GivenExtras, by string) (*now.Lyrics, error) {
	t, l, err := h.shownFor(ctx, g.Song)
	if err != nil {
		return nil, err
	}
	h.mu.Lock()
	l = h.split(l)
	h.mu.Unlock()
	k := h.extrasKey(l)
	if g.Lines == nil {
		if err := h.DropExtrasKey(ctx, k); err != nil {
			return nil, err
		}
		c := *l
		c.Extras, c.Lines = nil, slices.Clone(l.Lines)
		for i := range c.Lines {
			c.Lines[i].LineExtras = now.LineExtras{}
		}
		return &c, nil
	}
	if len(g.Lines) != len(l.Lines) {
		return nil, fmt.Errorf("%w: %d lines for lyrics of %d", ErrInvalid, len(g.Lines), len(l.Lines))
	}
	m := &extras.Made{Song: g.About, Lines: map[string]now.LineExtras{}, Order: extras.Distinct(l.Lines)}
	for i, line := range l.Lines {
		if text := strings.TrimSpace(line.Text); text != "" {
			m.Lines[text] = g.Lines[i]
		}
	}
	at := time.Now()
	m.Song.State, m.Song.Error = "", ""
	m.Song.Lang, m.Song.By, m.Song.Own, m.Song.At = h.extrasLang(), cmp.Or(by, "owner"), true, at.UTC().Truncate(time.Second)
	if err := h.Store.PutExtras(ctx, k, t.Title, strings.Join(t.Artists, ", "), m, true, at); err != nil {
		return nil, err
	}
	h.mu.Lock()
	h.ext.made.put(k, m)
	delete(h.ext.failed, k)
	l = h.withExtras(l, t)
	h.mu.Unlock()
	h.changed()
	return l, nil
}

// DropExtrasKey drops the extras kept under key, given or made, so they
// are made again when asked.
func (h *Hub) DropExtrasKey(ctx context.Context, k string) error {
	if err := h.Store.DropExtras(ctx, k); err != nil {
		return err
	}
	h.mu.Lock()
	h.ext.made.put(k, nil)
	delete(h.ext.failed, k)
	h.mu.Unlock()
	h.changed()
	return nil
}
