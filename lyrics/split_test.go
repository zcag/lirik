package lyrics

import (
	"reflect"
	"strings"
	"testing"

	"github.com/zcag/lirik/now"
)

func parts(text string) string {
	l := Split(&now.Lyrics{Synced: true, Lines: []now.Line{{AtMs: 1000, Text: text}, {AtMs: 9000}}})
	var out []string
	for _, x := range l.Lines[:len(l.Lines)-1] {
		out = append(out, x.Text)
	}
	return strings.Join(out, " / ")
}

func TestLongLinesAreCutWhereAPhraseEnds(t *testing.T) {
	for _, want := range []string{
		"A short line, with a comma",
		"I left the window open for the morning, / and the morning never came",
		"The harbour lights are calling out my name / (calling out my name)",
		"Take the slow road over the mountain / but never tell them where you go",
		"Walking on the frozen river / And the ice begins to sing below",
		"The lanterns and the paper boats / and the river running down to the sea",
		"The letter came addressed to Mr. Someone of Nowhere",
		"One for the road, two for the sea, / three for the ones who wait for me, / and four for the fire",
		"(Take the slow road over the mountain, / but never tell them where you go)",
		"(all the bells, all the bells, / all the bells are ringing now)",
	} {
		if got := parts(strings.ReplaceAll(want, " / ", " ")); got != want {
			t.Errorf("got  %s\nwant %s", got, want)
		}
	}
}

func TestPartsAreTimed(t *testing.T) {
	const text = "I left the window open for the morning, and the morning never came"
	line := now.Line{AtMs: 1000, Text: text}
	next := now.Line{AtMs: 8000, Text: "Again"}
	l := Split(&now.Lyrics{Synced: true, Lines: []now.Line{line, next}})
	if len(l.Lines) != 3 || l.Lines[0].AtMs != 1000 || l.Lines[1].AtMs < 4000 || l.Lines[1].AtMs > 6000 || l.Lines[0].Cont || !l.Lines[1].Cont || l.Lines[2].Cont {
		t.Fatalf("by letters: %+v", l.Lines)
	}
	for i, w := range strings.SplitAfter(text, " ") {
		at := 1000 + int64(i)*300
		line.Words = append(line.Words, now.Word{AtMs: at, EndMs: at + 250, Text: w})
	}
	before := []now.Line{line, next}
	l = Split(&now.Lyrics{Synced: true, Lines: before})
	p := l.Lines[1]
	if p.AtMs != 1000+8*300 || p.Words[0].AtMs != p.AtMs || p.Words[0].Text != "and " || l.Lines[0].Words[7].Text != "morning," {
		t.Fatalf("by words: %+v", l.Lines)
	}
	if got := Whole(l.Lines); !reflect.DeepEqual(got, before) {
		t.Fatalf("put back: %+v", got)
	}
}

func TestLinesWithNoRoomOrNoTimesStayWhole(t *testing.T) {
	const text = "I left the window open for the morning, and the morning never came"
	quick := []now.Line{{AtMs: 1000, Text: text}, {AtMs: 2200, Text: "Again"}}
	if l := Split(&now.Lyrics{Synced: true, Lines: quick}); len(l.Lines) != 2 {
		t.Errorf("too quick to read in parts: %+v", l.Lines)
	}
	if l := Split(&now.Lyrics{Lines: []now.Line{{Text: text}}}); len(l.Lines) != 1 {
		t.Errorf("untimed: %+v", l.Lines)
	}
}
