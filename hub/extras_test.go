package hub

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zcag/lirik/extras"
	"github.com/zcag/lirik/now"
	"github.com/zcag/lirik/store"
)

// model answers every line with "<text> in English".
func model(t *testing.T, calls *atomic.Int32) *extras.Maker {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var req struct {
			Messages []struct{ Content string } `json:"messages"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		var ask struct {
			Lines []struct {
				I    int    `json:"i"`
				Text string `json:"text"`
			} `json:"lines"`
		}
		json.Unmarshal([]byte(req.Messages[1].Content), &ask)
		var lines []string
		for _, l := range ask.Lines {
			lines = append(lines, fmt.Sprintf(`{"i": %d, "lang": "fr", "translation": %q, "ipa": "x", "respell": "y", "note": null, "section": "verse"}`, l.I, l.Text+" in English"))
		}
		answer := `{"song": {"language": "en", "about": "A fair."}, "lines": [` + strings.Join(lines, ",") + `]}`
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": answer}}}})
	}))
	t.Cleanup(srv.Close)
	return &extras.Maker{URL: srv.URL, Model: "fake", Lang: "en"}
}

func startWith(t *testing.T, ex *extras.Maker) *Hub {
	d := t.TempDir()
	st, err := store.Open(filepath.Join(d, "lirik.db"), filepath.Join(d, "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() { cancel(); st.Close() })
	h := &Hub{Store: st, Extras: ex}
	if err := h.Start(ctx); err != nil {
		t.Fatal(err)
	}
	return h
}

func stateOfExtras(v View) string {
	if len(v.Sessions) == 0 || v.Sessions[0].Lyrics == nil || v.Sessions[0].Lyrics.Extras == nil {
		return ""
	}
	return v.Sessions[0].Lyrics.Extras.State
}

func TestExtrasAreMadeOnceDroppedAndGiven(t *testing.T) {
	var calls atomic.Int32
	h := startWith(t, model(t, &calls))
	ctx := context.Background()
	if _, err := h.AddSource(ctx, "demo", ""); err != nil {
		t.Fatal(err)
	}
	v := wait(t, h, func(v View) bool { return len(v.Sessions) == 1 })
	if !v.Extras || stateOfExtras(v) != "" {
		t.Fatalf("extras before asked: %v %q", v.Extras, stateOfExtras(v))
	}
	key := v.Sessions[0].Key
	if _, err := h.MakeExtras(ctx, Song{Session: key}); err != nil {
		t.Fatal(err)
	}
	v = wait(t, h, func(v View) bool { return stateOfExtras(v) == "ready" })
	l := v.Sessions[0].Lyrics
	if l.Lines[0].Translation != l.Lines[0].Text+" in English" || l.Extras.About != "A fair." || l.Extras.By != "fake" {
		t.Fatalf("made %+v %+v", l.Lines[0], l.Extras)
	}
	if _, err := h.MakeExtras(ctx, Song{Session: key}); err != nil || calls.Load() != 1 {
		t.Fatalf("made again: %v, %d calls", err, calls.Load())
	}

	if _, err := h.SetExtras(ctx, GivenExtras{Song: Song{Session: key, Title: v.Sessions[0].Track.Title}}, "test"); err != nil {
		t.Fatal(err)
	}
	wait(t, h, func(v View) bool { return stateOfExtras(v) == "" })

	lines := make([]now.LineExtras, len(l.Lines))
	lines[0].Translation = "given"
	if _, err := h.SetExtras(ctx, GivenExtras{Song: Song{Session: key, Title: v.Sessions[0].Track.Title}, Lines: lines}, "test"); err != nil {
		t.Fatal(err)
	}
	v = wait(t, h, func(v View) bool { return stateOfExtras(v) == "ready" })
	if g := v.Sessions[0].Lyrics; g.Lines[0].Translation != "given" || !g.Extras.Own || g.Extras.By != "test" {
		t.Fatalf("given %+v %+v", g.Lines[0], g.Extras)
	}
	if _, err := h.MakeExtras(ctx, Song{Session: key}); err != nil || calls.Load() != 1 {
		t.Fatalf("made over given ones: %v, %d calls", err, calls.Load())
	}
	songs, err := h.Store.ExtrasSongs(ctx)
	if err != nil || len(songs) != 1 || !songs[0].Song.Own || songs[0].Title != v.Sessions[0].Track.Title {
		t.Fatalf("listed %+v %v", songs, err)
	}
	m, _, err := h.Store.Extras(ctx, songs[0].Key)
	if err != nil || len(m.Order) == 0 || m.Lines[m.Order[0]].Translation != "given" {
		t.Fatalf("kept %+v %v", m, err)
	}
	if err := h.DropExtrasKey(ctx, songs[0].Key); err != nil {
		t.Fatal(err)
	}
	wait(t, h, func(v View) bool { return stateOfExtras(v) == "" })
}

func TestNoProviderMakesNothing(t *testing.T) {
	h := startWith(t, nil)
	ctx := context.Background()
	if _, err := h.AddSource(ctx, "demo", ""); err != nil {
		t.Fatal(err)
	}
	v := wait(t, h, func(v View) bool { return len(v.Sessions) == 1 })
	if v.Extras {
		t.Fatal("extras offered without a provider")
	}
	if _, err := h.MakeExtras(ctx, Song{Session: v.Sessions[0].Key}); err == nil {
		t.Fatal("made extras without a provider")
	}
}

func TestPartsOfLongLinesAreAddedToExtrasKept(t *testing.T) {
	var calls atomic.Int32
	h := startWith(t, model(t, &calls))
	ctx := context.Background()
	track := now.Track{Title: "Paper Lanterns", Artists: []string{"The Night Shift"}, DurationMs: 48000}
	const long = "I left the window open for the morning, and the morning never came"
	l, err := h.SetLyrics(ctx, Given{Song: Song{Title: track.Title, Artist: track.Artists[0], DurationMs: track.DurationMs}, Text: "[00:02.00]" + long + "\n[00:09.00]Drifting"}, "me")
	if err != nil {
		t.Fatal(err)
	}
	k := extras.Key(l.Lines, "en")
	had := &extras.Made{Song: now.Extras{Lang: "en", About: "Kept."}, Order: []string{long, "Drifting"}, Lines: map[string]now.LineExtras{long: {Lang: "fr", Translation: "whole"}, "Drifting": {Lang: "fr", Translation: "kept"}}}
	if err := h.Store.PutExtras(ctx, k, track.Title, track.Artists[0], had, false, time.Now()); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		if l, _, err = h.LyricsFor(ctx, track); err != nil {
			t.Fatal(err)
		}
		if len(l.Lines) == 3 && l.Lines[1].Translation != "" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if l.Lines[1].Translation != "and the morning never came in English" || l.Lines[2].Translation != "kept" || l.Extras.About != "Kept." || calls.Load() != 1 {
		t.Fatalf("%+v %+v, %d calls", l.Lines, l.Extras, calls.Load())
	}
	if songs, err := h.Store.ExtrasSongs(ctx); err != nil || len(songs) != 1 || songs[0].Key != k {
		t.Fatalf("listed %+v %v", songs, err)
	}
}
