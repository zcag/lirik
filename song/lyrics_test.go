package song

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zcag/lirik/lyrics"
)

const (
	captionsOf = `{"playabilityStatus":{"status":"OK"},"videoDetails":{"title":"A Video"},"captions":{"playerCaptionsTracklistRenderer":{"captionTracks":[TRACKS]}}}`
	sungFr     = `{"events":[
		{"tStartMs":0,"dDurationMs":2000,"segs":[{"utf8":"[Musique]"}]},
		{"tStartMs":2000,"dDurationMs":2000,"segs":[{"utf8":"♪ Le chat dort\nsur le toit ♪"}]},
		{"tStartMs":4000,"dDurationMs":2000,"segs":[{"utf8":"et la lune (la lune)"}]},
		{"tStartMs":15000,"dDurationMs":2000,"segs":[{"utf8":"le regarde encore"}]},
		{"tStartMs":17000,"dDurationMs":2000,"segs":[{"utf8":"le chat dort"}]}]}`
	sungEn = `{"events":[
		{"tStartMs":2000,"dDurationMs":2000,"segs":[{"utf8":"The cat sleeps"}]},
		{"tStartMs":4000,"dDurationMs":2000,"segs":[{"utf8":"on the roof"}]},
		{"tStartMs":6000,"dDurationMs":2000,"segs":[{"utf8":"and the moon"}]},
		{"tStartMs":8000,"dDurationMs":2000,"segs":[{"utf8":"still looks at it"}]}]}`
	heardFr = `{"events":[{"tStartMs":2100,"segs":[{"utf8":"le"},{"utf8":" chat"},{"utf8":" sur"}]},{"tStartMs":4000,"segs":[{"utf8":"toit et lune"}]},
		{"tStartMs":5000,"segs":[{"utf8":"regarde"}]},{"tStartMs":6000,"segs":[{"utf8":"encore dort"}]}]}`
)

func timed(cues ...string) string {
	var rows []string
	for _, c := range cues {
		at, text, _ := strings.Cut(c, " ")
		b, _ := json.Marshal(text)
		cue := ""
		if at != "-" {
			cue = `,"cueRange":{"startTimeMilliseconds":"` + at + `"}`
		}
		rows = append(rows, `{"lyricLine":`+string(b)+cue+`}`)
	}
	return `{"timedLyricsModel":{"lyricsData":{"timedLyricsData":[` + strings.Join(rows, ",") + `],"sourceMessage":"Source: Somewhere"}}}`
}

// youtube answers as YouTube does, with these answers by client and
// endpoint, and captions by the path of their address.
func youtube(t *testing.T, answers map[string]string) *Client {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			io.WriteString(w, answers[r.URL.Path])
			return
		}
		var body struct {
			Context struct{ Client struct{ ClientName string } }
		}
		json.NewDecoder(r.Body).Decode(&body)
		a, ok := answers[body.Context.Client.ClientName+" "+strings.TrimPrefix(r.URL.Path, "/youtubei/v1/")]
		if !ok {
			a = `{}`
		}
		io.WriteString(w, strings.ReplaceAll(a, "HOST", srv.URL))
	}))
	t.Cleanup(srv.Close)
	return &Client{HTTP: srv.Client(), Web: srv.URL, Music: srv.URL}
}

func TestVideoID(t *testing.T) {
	for link, want := range map[string]string{
		"https://www.youtube.com/watch?v=abcdefghijk&t=3": "abcdefghijk", "https://youtu.be/abcdefghijk": "abcdefghijk",
		"https://music.youtube.com/watch?v=abcdefghijk": "abcdefghijk", "https://open.spotify.com/track/abcdefghijk": "", "https://www.youtube.com/watch?v=x": "", "": "",
	} {
		if got := VideoID(link); got != want {
			t.Errorf("%s: %q", link, got)
		}
	}
}

func TestMusicLyricsAreTimedOnlyWhereYouTubeSaysSo(t *testing.T) {
	l := parseMusicLyrics(decode(t, timed("0 ♪", "1500 First line", "4000 Second")))
	if l == nil || !l.Synced || len(l.Lines) != 3 || l.Lines[0].Text != "" || l.Lines[1].AtMs != 1500 || l.Record != "Somewhere" {
		t.Fatalf("timed: %+v", l)
	}
	if l = parseMusicLyrics(decode(t, timed("- First line", "- Second"))); l == nil || l.Synced || len(l.Lines) != 2 {
		t.Fatalf("untimed: %+v", l)
	}
	if l = parseMusicLyrics(decode(t, `{}`)); l != nil {
		t.Fatalf("none: %+v", l)
	}
}

func TestCaptionsAPersonMade(t *testing.T) {
	const human, asr = `{"languageCode":"LANG","baseUrl":"HOST/LANG?fmt=srv3","name":{"runs":[{"text":"LANG"}]}}`, `{"languageCode":"LANG","kind":"asr","baseUrl":"HOST/heard"}`
	in := func(track, lang string) string { return strings.ReplaceAll(track, "LANG", lang) }
	player := func(tracks ...string) map[string]string {
		return map[string]string{
			"ANDROID player": strings.Replace(captionsOf, "TRACKS", strings.Join(tracks, ","), 1),
			"WEB player":     `{"videoDetails":{"title":"A Video"},"microformat":{"playerMicroformatRenderer":{"category":"Music"}}}`,
			"/fr":            sungFr, "/en": sungEn, "/heard": heardFr,
		}
	}
	find := func(a map[string]string) error {
		_, err := youtube(t, a).Lyrics(context.Background(), lyrics.Query{Title: "Song", DurationMs: 20000}, "https://youtu.be/abcdefghijk")
		return err
	}

	l, err := youtube(t, player(in(human, "en"), in(human, "fr"), in(asr, "fr"))).Lyrics(context.Background(), lyrics.Query{Title: "Song"}, "https://youtu.be/abcdefghijk")
	if err != nil || l.Source != CaptionsSource || !l.Synced {
		t.Fatalf("%+v %v", l, err)
	}
	var got []string
	for _, x := range l.Lines {
		got = append(got, x.Text)
	}
	if want := "Le chat dort sur le toit|et la lune (la lune)||le regarde encore|le chat dort"; strings.Join(got, "|") != want || l.Lines[2].AtMs != 6000 {
		t.Fatalf("lines %q", got)
	}

	for name, a := range map[string]map[string]string{
		"only speech recognition":          player(in(asr, "fr")),
		"only a translation":               player(in(human, "en"), in(asr, "fr")),
		"a translation, language misheard": player(in(human, "en"), in(asr, "en")),
		"no language heard":                player(in(human, "fr")),
		"dubbed":                           player(in(human, "fr"), in(asr, "fr"), in(asr, "en")),
	} {
		if err := find(a); !errors.Is(err, lyrics.ErrNotFound) {
			t.Errorf("%s: %v", name, err)
		}
	}
	talk := player(in(human, "fr"), in(asr, "fr"))
	talk["WEB player"] = `{"videoDetails":{"title":"A Video"},"microformat":{"playerMicroformatRenderer":{"category":"Education"}}}`
	if err := find(talk); !errors.Is(err, lyrics.ErrNotFound) {
		t.Errorf("not music: %v", err)
	}
	if err := find(map[string]string{"ANDROID player": `{"playabilityStatus":{"status":"LOGIN_REQUIRED","reason":"no"}}`}); err == nil || errors.Is(err, lyrics.ErrNotFound) {
		t.Errorf("refused: %v", err)
	}
}

func TestSameSong(t *testing.T) {
	a := Audio{Title: "The Song (feat. Two)", Artists: []string{"One"}}
	for _, c := range []struct {
		q    lyrics.Query
		want bool
	}{
		{lyrics.Query{Title: "The Song", Artist: "One, Two"}, true},
		{lyrics.Query{Title: "The Song", Artist: "Three"}, false},
		{lyrics.Query{Title: "THE SONG (FIRST LINE OF IT)", Artist: "One"}, true},
		{lyrics.Query{Title: "One - The Song"}, true},
		{lyrics.Query{Title: "The Song"}, false},
	} {
		if got := sameSong(a, c.q); got != c.want {
			t.Errorf("%+v: %v", c.q, got)
		}
	}
}

func TestYouTubeMusicComesBeforeCaptionsWhenTimed(t *testing.T) {
	q := lyrics.Query{Title: "A Song", Artist: "One", DurationMs: 229000}
	a := map[string]string{
		"WEB_REMIX next": musicNextJSON("MUSIC_VIDEO_TYPE_ATV", run(artistRun, "One")), "WEB_REMIX search": searchFixture(),
		"ANDROID_MUSIC browse": timed("1500 First line", "4000 Second"),
	}
	l, err := youtube(t, a).Lyrics(context.Background(), q, "")
	if err != nil || l.Source != MusicSource || !l.Synced || l.URL != "https://music.youtube.com/watch?v=aud1" || l.Record != "One · A Song · Somewhere" {
		t.Fatalf("by title: %+v %v", l, err)
	}
	q.DurationMs = 240000
	if l, err := youtube(t, a).Lyrics(context.Background(), q, ""); !errors.Is(err, lyrics.ErrNotFound) {
		t.Fatalf("another length: %+v %v", l, err)
	}
	q.DurationMs = 20 * 60000
	if l, err := youtube(t, a).Lyrics(context.Background(), q, "https://youtu.be/abcdefghijk"); !errors.Is(err, lyrics.ErrNotFound) {
		t.Fatalf("a concert's first song: %+v %v", l, err)
	}
	q.DurationMs = 282000
	a["ANDROID_MUSIC browse"] = timed("- First line", "- Second")
	if l, err := youtube(t, a).Lyrics(context.Background(), q, "https://youtu.be/abcdefghijk"); err != nil || l.Synced || l.Source != MusicSource {
		t.Fatalf("untimed: %+v %v", l, err)
	}
}
