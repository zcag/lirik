package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/zcag/lirik/now"
)

func open(t *testing.T) *Store {
	d := t.TempDir()
	s, err := Open(filepath.Join(d, "lirik.db"), filepath.Join(d, "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestSourcesAreSealed(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	id, err := s.AddSource(ctx, "spotify", "Spotify", `{"secret":"x"}`)
	if err != nil {
		t.Fatal(err)
	}
	var raw string
	s.r.QueryRow(`SELECT config FROM sources WHERE id = ?`, id).Scan(&raw)
	if raw == `{"secret":"x"}` {
		t.Fatal("config stored in the clear")
	}
	src, err := s.Source(ctx, id)
	if err != nil || src.Config != `{"secret":"x"}` {
		t.Fatalf("source %+v %v", src, err)
	}
	kv := s.KV(id)
	kv.Set(ctx, "token", "abc")
	if v, ok, _ := kv.Get(ctx, "token"); !ok || v != "abc" {
		t.Fatalf("kv %q %v", v, ok)
	}
}

func TestListAndPlays(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	id, err := s.PutFlag(ctx, now.Flag{Title: "Song", Artist: "Band", Problem: now.Missing, By: "lirik", At: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	if l, _ := s.List(ctx, false); len(l) != 1 {
		t.Fatalf("list %v", l)
	}
	s.ResolveFlags(ctx, "agent", "fixed", time.Now(), id)
	if l, _ := s.List(ctx, false); len(l) != 0 {
		t.Fatalf("open after resolve %v", l)
	}
	p := &Play{SourceID: 1, SourceKind: "demo", Session: "a", Player: "Demo", Kind: "track", Title: "Song", Artists: []string{"Band"}, StartedAt: time.Now(), LastSeenAt: time.Now(), ListenedMs: 60000}
	if err := s.SavePlay(ctx, p); err != nil {
		t.Fatal(err)
	}
	top, err := s.TopSongs(ctx, time.Now().Add(-time.Hour), time.Now().Add(time.Hour), 10, false)
	if err != nil || len(top) != 1 || top[0].Plays != 1 {
		t.Fatalf("top %v %v", top, err)
	}
}

func TestAddPlaysKeepsOneOfEach(t *testing.T) {
	ctx := context.Background()
	s := open(t)
	src, err := s.SourceOfKind(ctx, "youtube-history", "YouTube history")
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := s.SourceOfKind(ctx, "youtube-history", "YouTube history"); again != src {
		t.Fatalf("made a second source %d, had %d", again, src)
	}
	at := time.Date(2024, 3, 1, 20, 15, 2, 0, time.UTC)
	end := at.Add(3 * time.Minute)
	play := func(track string, start time.Time) Play {
		return Play{SourceID: src, SourceKind: "youtube-history", Session: track + start.String(), Player: "YouTube", TrackID: track, Kind: "track",
			Title: "Paper Lanterns", Artists: []string{"The Night Shift"}, DurationMs: 180000, StartedAt: start, LastSeenAt: end, EndedAt: &end, ListenedMs: 180000}
	}
	batch := []Play{play("AAAAAAAAAA1", at), play("AAAAAAAAAA1", at.Add(time.Hour)), play("BBBBBBBBBB2", at)}
	if n, err := s.AddPlays(ctx, batch, time.Minute); err != nil || n != 3 {
		t.Fatalf("first import saved %d, %v", n, err)
	}
	if n, err := s.AddPlays(ctx, []Play{play("AAAAAAAAAA1", at), play("CCCCCCCCCC3", at)}, time.Minute); err != nil || n != 1 {
		t.Fatalf("second import saved %d, %v", n, err)
	}
	live := play("DDDDDDDDDD4", at.Add(30*time.Second))
	live.SourceID, live.SourceKind = src+1, "player"
	if err := s.SavePlay(ctx, &live); err != nil {
		t.Fatal(err)
	}
	if n, _ := s.AddPlays(ctx, []Play{play("DDDDDDDDDD4", at), play("DDDDDDDDDD4", at.Add(-time.Hour))}, time.Minute); n != 1 {
		t.Fatalf("saved %d next to a live play", n)
	}
	ps, _ := s.Plays(ctx, at.Add(-time.Hour), at.Add(2*time.Hour))
	if len(ps) != 6 {
		t.Fatalf("%d plays kept", len(ps))
	}
	top, _ := s.TopSongs(ctx, at.Add(-time.Hour), at.Add(2*time.Hour), 5, true)
	if len(top) != 1 || top[0].Plays != 6 {
		t.Fatalf("top %+v", top)
	}
}
