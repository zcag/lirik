package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zcag/lirik/source/ythistory"
	"github.com/zcag/lirik/store"
)

const history = `[
 {"header": "YouTube Music", "title": "Watched Paper Lanterns", "titleUrl": "https://music.youtube.com/watch?v=AAAAAAAAAA1", "time": "2025-12-31T23:30:00Z"},
 {"header": "YouTube", "title": "Watched a removed video", "time": "2025-12-31T23:31:00Z"},
 {"header": "YouTube", "title": "Watched Paper Lanterns (Official Video)", "titleUrl": "https://www.youtube.com/watch?v=AAAAAAAAAA1", "subtitles": [{"name": "The Night Shift"}], "time": "2026-01-02T10:00:00Z"},
 {"header": "YouTube", "title": "Watched How to fold a kite", "titleUrl": "https://www.youtube.com/watch?v=BBBBBBBBBB2", "time": "2026-01-02T10:05:00Z"},
 {"header": "YouTube", "title": "Watched something never looked up", "titleUrl": "https://www.youtube.com/watch?v=CCCCCCCCCC3", "time": "2026-01-03T10:05:00Z"}
]`

const songs = `{"ID":"AAAAAAAAAA1","Title":"Paper Lanterns (Official Video)","Channel":"The Night Shift","Category":"Music","DurationMs":200000,"Song":{"Title":"Paper Lanterns","Artists":["The Night Shift"],"Album":"Lanterns","Art":"https://example.com/a.jpg","AudioMs":190000,"Via":"YouTube Music"},"Retry":false}
{"ID":"BBBBBBBBBB2","Title":"How to fold a kite","Channel":"Kites","Category":"Howto & Style","DurationMs":600000,"Song":null,"Retry":false}
{"ID":"CCCCCCCCCC3","Title":"","Channel":"","Category":"","DurationMs":0,"Song":null,"Retry":true,"Err":"LOGIN_REQUIRED"}
`

func TestImportYouTube(t *testing.T) {
	d := t.TempDir()
	hist, cache := filepath.Join(d, "watch-history.json"), filepath.Join(d, "songs.jsonl")
	os.WriteFile(hist, []byte(history), 0o600)
	os.WriteFile(cache, []byte(songs), 0o600)
	st, err := store.Open(filepath.Join(d, "lirik.db"), filepath.Join(d, "secret.key"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	o := &ytImport{history: hist, songs: cache, offline: true}
	for range 2 {
		if err := importYouTube(ctx, st, o); err != nil {
			t.Fatal(err)
		}
	}
	ps, err := st.Plays(ctx, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || len(ps) != 2 {
		t.Fatalf("%d plays, %v", len(ps), err)
	}
	p := ps[1]
	if p.Title != "Paper Lanterns" || p.Player != "YouTube" || p.SourceKind != ythistory.Kind || p.Kind != "track" || p.TrackID != "AAAAAAAAAA1" ||
		p.Link != "https://www.youtube.com/watch?v=AAAAAAAAAA1" || p.Album != "Lanterns" || p.DurationMs != 200000 || p.AudioMs != 190000 ||
		p.ListenedMs != 200000 || p.EndedAt == nil || p.EndedAt.Sub(p.StartedAt) != 200*time.Second {
		t.Fatalf("play %+v", p)
	}
	if ps[0].Player != "YouTube Music" || ps[0].ListenedMs != 60000 {
		t.Fatalf("first play on %q", ps[0].Player)
	}
	srcs, _ := st.Sources(ctx)
	if len(srcs) != 1 || srcs[0].Kind != ythistory.Kind {
		t.Fatalf("sources %+v", srcs)
	}

	o.since = "2026-01-01"
	o.dryRun = true
	if err := importYouTube(ctx, st, o); err != nil {
		t.Fatal(err)
	}
}
