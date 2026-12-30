package hub

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zcag/lirik/now"
)

func TestAFlagSaysHowItsFixingStands(t *testing.T) {
	h := start(t)
	ctx := context.Background()
	h.AddSource(ctx, "demo", "")
	p := wait(t, h, func(v View) bool { return len(v.Sessions) == 1 }).Sessions[0]
	song := Song{Session: p.Key}
	shown := func() (*now.Flag, *now.Fix) {
		s := h.View().Sessions[0]
		return s.LyricsFlag, s.LyricsFix
	}
	is := func(when, state string, flagged bool) {
		t.Helper()
		flag, fix := shown()
		if (flag != nil) != flagged || (fix == nil) != (state == "") || fix != nil && fix.State != state {
			t.Fatalf("%s: flag %+v fix %+v", when, flag, fix)
		}
	}
	is("never flagged", "", false)
	if _, err := h.flag(ctx, p.Track, p.Player, now.Missing, "", nil, "lirik"); err != nil {
		t.Fatal(err)
	}
	is("listed by lirik", "", false)
	f, err := h.Flag(ctx, FlagRequest{Song: song, Problem: now.Words}, "me")
	if err != nil {
		t.Fatal(err)
	}
	is("flagged", now.Waiting, true)
	set := func(fix now.Fix) {
		t.Helper()
		if err := h.SetFix(ctx, f.ID, fix, "queue"); err != nil {
			t.Fatal(err)
		}
	}
	set(now.Fix{State: now.Working})
	is("taken up", now.Working, true)
	set(now.Fix{State: now.Waiting, Step: now.BySession, Why: "the words found are of another song"})
	is("left to a session", now.Waiting, true)
	set(now.Fix{State: now.Working})
	if _, fix := shown(); fix.Step != now.BySession {
		t.Fatalf("worked on by a session: %+v", fix)
	}
	if err := h.SetFix(ctx, f.ID, now.Fix{State: now.Waiting, Step: "someone"}, "queue"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unknown step: %v", err)
	}
	if err := h.SetFix(ctx, f.ID, now.Fix{State: now.Failed}, "queue"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("failed without why: %v", err)
	}
	again := time.Now().Add(time.Hour)
	set(now.Fix{State: now.Failed, Why: "no source has the words", RetryAt: &again})
	is("given up", now.Failed, false)
	if err := h.startLyrics(ctx); err != nil {
		t.Fatal(err)
	}
	is("given up, read back", now.Failed, false)
	if _, fix := shown(); fix.Why == "" || fix.RetryAt == nil {
		t.Fatalf("read back %+v", fix)
	}
	g, err := h.Flag(ctx, FlagRequest{Song: song, Problem: now.Words}, "me")
	if err != nil || g.ID != f.ID {
		t.Fatalf("flagged again: %+v %v", g, err)
	}
	is("flagged again", now.Waiting, true)
	if _, fix := shown(); fix.Why != "" || fix.RetryAt != nil || fix.Step != now.ByQueue {
		t.Fatalf("flagged again: %+v", fix)
	}
	if _, err := h.SetLyrics(ctx, Given{Song: Song{Session: p.Key, Title: p.Track.Title}, Text: "[00:01.00]Mine"}, "queue"); err != nil {
		t.Fatal(err)
	}
	is("given lyrics", now.Fixed, false)
	if err := h.startLyrics(ctx); err != nil {
		t.Fatal(err)
	}
	is("given lyrics, read back", now.Fixed, false)
	if _, err := h.Flag(ctx, FlagRequest{Song: song, Problem: now.Timing}, "me"); err != nil {
		t.Fatal(err)
	}
	is("flagged after a fix", now.Waiting, true)
	if err := h.Unflag(ctx, song, "", "me"); err != nil {
		t.Fatal(err)
	}
	is("flag taken off a fixed song", now.Fixed, false)
}
