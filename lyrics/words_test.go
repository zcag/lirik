package lyrics

import (
	"reflect"
	"strings"
	"testing"

	"github.com/zcag/lirik/now"
)

func TestFitWords(t *testing.T) {
	got, err := FitWords("Paper lanterns, on", []now.Word{{AtMs: 100, EndMs: 250, Text: "Paper"}, {AtMs: 300, Text: "lanterns,"}, {AtMs: 700, Text: "on"}}, 900)
	want := []now.Word{{AtMs: 100, EndMs: 250, Text: "Paper "}, {AtMs: 300, EndMs: 700, Text: "lanterns, "}, {AtMs: 700, EndMs: 900, Text: "on"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v %v", got, err)
	}
	if got, err := FitWords("紙の灯り", []now.Word{{AtMs: 1, Text: "紙"}, {AtMs: 2, Text: "の"}, {AtMs: 3, Text: "灯り"}}, 0); err != nil || got[2].Text != "灯り" || got[2].EndMs != 603 {
		t.Errorf("no spaces: got %+v %v", got, err)
	}
	for name, bad := range map[string][]now.Word{
		"another word": {{AtMs: 1, Text: "Paper"}, {AtMs: 2, Text: "moon"}},
		"one missing":  {{AtMs: 1, Text: "Paper"}},
		"out of order": {{AtMs: 5, Text: "Paper"}, {AtMs: 2, Text: "lanterns"}},
		"empty":        {{AtMs: 1, Text: "Paper"}, {AtMs: 1, Text: " "}, {AtMs: 2, Text: "lanterns"}},
		"ends early":   {{AtMs: 5, EndMs: 3, Text: "Paper"}, {AtMs: 6, Text: "lanterns"}},
	} {
		if got, err := FitWords("Paper lanterns", bad, 0); err == nil {
			t.Errorf("%s: got %+v", name, got)
		}
	}
}

func TestParseLRCWords(t *testing.T) {
	lines := ParseLRC("[00:01.00][00:11.00]<00:01.10>One <00:01.50><00:02.00>two<00:02.40>\n[00:05.00]plain")
	if len(lines) != 3 || lines[1].Words != nil {
		t.Fatalf("lines %+v", lines)
	}
	want := []now.Word{{AtMs: 11100, EndMs: 11500, Text: "One "}, {AtMs: 12000, EndMs: 12400, Text: "two"}}
	if !reflect.DeepEqual(lines[2].Words, want) {
		t.Errorf("the repeat's words %+v", lines[2].Words)
	}
	for _, l := range lines[:1] {
		s := ""
		for _, w := range l.Words {
			s += w.Text
		}
		if s != l.Text || strings.Contains(l.Text, "<") {
			t.Errorf("words %q of %q", s, l.Text)
		}
	}
}
