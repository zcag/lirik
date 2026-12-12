package ythistory

import (
	"strings"
	"testing"
	"time"
)

const fixture = `[
 {"header": "YouTube Music", "title": "Watched Kite Season", "titleUrl": "https://music.youtube.com/watch?v=BBBBBBBBB-2", "time": "2024-03-02T08:00:00Z"},
 {"header": "YouTube", "title": "Watched Paper Lanterns (Official Video)", "titleUrl": "https://www.youtube.com/watch?v=AAAAAAAAAA1",
  "subtitles": [{"name": "The Night Shift", "url": "https://www.youtube.com/channel/x"}], "time": "2024-03-01T20:15:02.123Z", "products": ["YouTube"]},
 {"header": "YouTube", "title": "Watched a video that has been removed", "time": "2024-03-03T08:00:00Z"},
 {"header": "YouTube", "title": "Watched odd", "titleUrl": "https://www.youtube.com/watch?v=short", "time": "2024-03-03T08:00:00Z"},
 {"header": "YouTube", "title": "Watched no time", "titleUrl": "https://www.youtube.com/watch?v=CCCCCCCCCC3"}
]`

func TestParse(t *testing.T) {
	ws, err := Parse(strings.NewReader(fixture))
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 2 {
		t.Fatalf("got %d watches: %+v", len(ws), ws)
	}
	a, b := ws[0], ws[1]
	if a.VideoID != "AAAAAAAAAA1" || a.Title != "Paper Lanterns (Official Video)" || a.Channel != "The Night Shift" || a.Player != "YouTube" ||
		!a.At.Equal(time.Date(2024, 3, 1, 20, 15, 2, 123e6, time.UTC)) {
		t.Fatalf("first %+v", a)
	}
	if !a.Next.Equal(b.At) || !b.Next.Equal(time.Date(2024, 3, 3, 8, 0, 0, 0, time.UTC)) {
		t.Fatalf("next %v %v", a.Next, b.Next)
	}
	if b.VideoID != "BBBBBBBBB-2" || b.Player != "YouTube Music" || b.Channel != "" {
		t.Fatalf("second %+v", b)
	}
}

func TestParseRejectsOtherFiles(t *testing.T) {
	if _, err := Parse(strings.NewReader(`{"not": "a list"}`)); err == nil {
		t.Fatal("parsed an object")
	}
}
