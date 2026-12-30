package hub

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zcag/lirik/lyrics"
	"github.com/zcag/lirik/now"
	"github.com/zcag/lirik/song"
)

func TestLookupAsksYouTubeAfterLRCLIB(t *testing.T) {
	const plainRecord, syncedRecord = `{"id":1,"trackName":"A Song","artistName":"One","duration":200,"plainLyrics":"plain words"}`,
		`{"id":1,"trackName":"A Song","artistName":"One","duration":200,"syncedLyrics":"[00:01.00]timed words"}`
	const captions = `{"timedLyricsModel":{"lyricsData":{"timedLyricsData":[{"lyricLine":"from YouTube","cueRange":{"startTimeMilliseconds":"1000"}}]}}}`
	const next = `{"contents":{"singleColumnMusicWatchNextResultsRenderer":{"tabbedRenderer":{"watchNextTabbedResultsRenderer":{"tabs":[
		{"tabRenderer":{"content":{"musicQueueRenderer":{"content":{"playlistPanelRenderer":{"contents":[{"playlistPanelVideoRenderer":{"videoId":"abcdefghijk","title":{"runs":[{"text":"A Song"}]}}}]}}}}}},
		{"tabRenderer":{"endpoint":{"browseEndpoint":{"browseId":"MPLYx","browseEndpointContextSupportedConfigs":{"browseEndpointContextMusicConfig":{"pageType":"MUSIC_PAGE_TYPE_TRACK_LYRICS"}}}}}}]}}}}}`
	for _, c := range []struct{ name, record, browse, source, text string }{
		{"LRCLIB's timed ones win", syncedRecord, captions, lyrics.Source, "timed words"},
		{"timed ones on YouTube before untimed ones", plainRecord, captions, song.MusicSource, "from YouTube"},
		{"untimed ones when YouTube has none", plainRecord, `{}`, lyrics.Source, "plain words"},
		{"YouTube alone", "", captions, song.MusicSource, "from YouTube"},
		{"YouTube failing keeps what LRCLIB has", plainRecord, "", lyrics.Source, "plain words"},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case strings.HasSuffix(r.URL.Path, "/api/search"):
				io.WriteString(w, `[]`)
			case strings.HasSuffix(r.URL.Path, "/next"):
				io.WriteString(w, next)
			case strings.HasSuffix(r.URL.Path, "/browse") && c.browse != "":
				io.WriteString(w, c.browse)
			case strings.HasSuffix(r.URL.Path, "/api/get") && c.record != "":
				io.WriteString(w, c.record)
			case strings.HasSuffix(r.URL.Path, "/search"), strings.HasSuffix(r.URL.Path, "/player"):
				io.WriteString(w, `{}`)
			default:
				http.NotFound(w, r)
			}
		}))
		h := &Hub{Lyrics: lyrics.Client{Base: srv.URL}, YouTube: &song.Client{HTTP: srv.Client(), Web: srv.URL, Music: srv.URL}}
		l, err := h.find(context.Background(), now.Track{Title: "A Song", Artists: []string{"One"}, DurationMs: 200000, Link: "https://youtu.be/abcdefghijk"})
		if (c.browse == "") != errors.Is(err, errUnsure) || l == nil || l.Source != c.source || l.Lines[0].Text != c.text {
			t.Errorf("%s: %+v %v", c.name, l, err)
		}
		srv.Close()
	}
}

func TestTimedLookupWinsOverUntimedPlayerLyrics(t *testing.T) {
	h := start(t)
	track := now.Track{Title: "A Song", Artists: []string{"One"}, DurationMs: 200000, Lyrics: &now.Lyrics{Lines: []now.Line{{Text: "plain"}}}}
	shown := func() string {
		h.mu.Lock()
		defer h.mu.Unlock()
		l, _ := h.lyricsOf(track)
		return l.Lines[0].Text
	}
	if got := shown(); got != "plain" {
		t.Fatal(got)
	}
	h.lyr.found.put(lyricsKey(track), &now.Lyrics{Lines: []now.Line{{Text: "other plain"}}})
	if got := shown(); got != "plain" {
		t.Fatal(got)
	}
	h.lyr.found.put(lyricsKey(track), &now.Lyrics{Synced: true, Lines: []now.Line{{AtMs: 1, Text: "timed"}}})
	if got := shown(); got != "timed" {
		t.Fatal(got)
	}
}
