// Package ythistory reads a Google Takeout YouTube watch history
// (watch-history.json) and is the source kind its plays are kept under.
package ythistory

import (
	"cmp"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zcag/lirik/source"
)

const Kind = "youtube-history"

func init() {
	source.Register(source.Kind{Name: Kind, Label: "YouTube history", Description: "Plays imported from a Google Takeout watch history", Import: true})
}

// Watch is one video watched: when, which, and on YouTube or YouTube Music.
// Next is when the next video started, zero for the last.
type Watch struct {
	At      time.Time
	Next    time.Time
	VideoID string
	Title   string
	Channel string
	Player  string
}

var videoID = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// Parse reads watch-history.json, oldest first, leaving out what is not a
// video watched (removed videos, entries without a time).
func Parse(r io.Reader) ([]Watch, error) {
	dec := json.NewDecoder(r)
	if t, err := dec.Token(); err != nil || t != json.Delim('[') {
		return nil, errors.Join(errors.New("not a watch history: it is a JSON list"), err)
	}
	var out []Watch
	var starts []time.Time
	for dec.More() {
		var e struct {
			Header, Title, TitleURL, Time string
			Subtitles                     []struct{ Name string }
		}
		if err := dec.Decode(&e); err != nil {
			return nil, err
		}
		at, err := time.Parse(time.RFC3339, e.Time)
		if err != nil {
			continue
		}
		starts = append(starts, at)
		u, err := url.Parse(e.TitleURL)
		if err != nil || !videoID.MatchString(u.Query().Get("v")) {
			continue
		}
		id := u.Query().Get("v")
		w := Watch{At: at, VideoID: id, Title: strings.TrimPrefix(e.Title, "Watched "), Player: "YouTube"}
		if e.Header == "YouTube Music" {
			w.Player = "YouTube Music"
		}
		if len(e.Subtitles) > 0 {
			w.Channel = e.Subtitles[0].Name
		}
		out = append(out, w)
	}
	slices.SortStableFunc(out, func(a, b Watch) int { return a.At.Compare(b.At) })
	slices.SortFunc(starts, time.Time.Compare)
	for i, w := range out {
		if j, _ := slices.BinarySearchFunc(starts, w.At, func(a, b time.Time) int { return cmp.Or(a.Compare(b), -1) }); j < len(starts) {
			out[i].Next = starts[j]
		}
	}
	return out, nil
}

// Link is the watch address of a video.
func Link(id string) string { return "https://www.youtube.com/watch?v=" + id }
