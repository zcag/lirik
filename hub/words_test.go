package hub

import (
	"context"
	"errors"
	"testing"

	"github.com/zcag/lirik/now"
	"github.com/zcag/lirik/store"
)

func TestWordsGoWithTheirLines(t *testing.T) {
	h := start(t)
	ctx := context.Background()
	song := Song{Title: "Paper Lanterns", Artist: "The Night Shift", DurationMs: 48000}
	set := func(text string) {
		if _, err := h.SetLyrics(ctx, Given{Song: song, Text: text}, "me"); err != nil {
			t.Fatal(err)
		}
	}
	shown := func() *now.Lyrics {
		l, _, err := h.LyricsFor(ctx, now.Track{Title: song.Title, Artists: []string{song.Artist}, DurationMs: song.DurationMs})
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	const lrc = "[00:02.00]Paper lanterns\n[00:07.00]Drifting"
	set(lrc)
	good := GivenWords{Song: song, By: "test", Lines: []WordLine{
		{AtMs: 2000, Words: []now.Word{{AtMs: 2100, EndMs: 2500, Text: "Paper"}, {AtMs: 2600, EndMs: 3000, Text: "lanterns"}}}, {AtMs: 7000}}}
	if _, err := h.SetWords(ctx, good); err != nil {
		t.Fatal(err)
	}
	l := shown()
	if l.WordsBy != "test" || len(l.Lines[0].Words) != 2 || l.Lines[0].Words[0].Text != "Paper " || l.Lines[1].Words != nil {
		t.Fatalf("shown %+v", l)
	}
	h.words = newRecent[*store.Words](wordsInMemory)
	if len(shown().Lines[0].Words) != 2 {
		t.Error("not read back from the store")
	}
	late := good
	late.Lines = []WordLine{{AtMs: 2500, Words: good.Lines[0].Words}, {AtMs: 7000}}
	if _, err := h.SetWords(ctx, late); !errors.Is(err, ErrConflict) {
		t.Errorf("words for lines at other times: %v", err)
	}
	set("[00:02.40]Paper lanterns\n[00:07.00]Drifting")
	if shown().Lines[0].Words != nil {
		t.Error("a re-timed line kept its words")
	}
	set(lrc)
	if shown().Lines[0].Words == nil {
		t.Error("the same lines again lost their words")
	}
	if _, err := h.SetWords(ctx, GivenWords{Song: song}); err != nil || shown().Lines[0].Words != nil {
		t.Errorf("not dropped: %v", err)
	}
}
