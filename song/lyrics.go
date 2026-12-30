package song

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/zcag/lirik/lyrics"
	"github.com/zcag/lirik/now"
)

const (
	MusicSource    = "YouTube Music"
	CaptionsSource = "YouTube captions"

	songsTried      = 3
	timesAsked      = 3
	captionLinesMin = 4
	captionRestMs   = 5000
	heardShareMin   = 0.3
	// A concert's lyrics are of its first song only: they end long before it.
	unsungMaxMs = 5 * 60 * 1000
)

// Lyrics are a song's lyrics on YouTube: YouTube Music's own where they are
// timed, then the captions a person made for the video, then YouTube Music's
// untimed ones. link is the video that plays, when it is one; without it the
// song's recording is looked for by title, artist and length. Captions made
// by speech recognition are never the lyrics, since they mishear sung words;
// they only tell which language is sung. Answers lyrics.ErrNotFound when
// YouTube has none.
func (c *Client) Lyrics(ctx context.Context, q lyrics.Query, link string) (*now.Lyrics, error) {
	id := VideoID(link)
	plain, m, err := c.videoLyrics(ctx, id, q, "the video that plays")
	if err != nil || plain != nil && plain.Synced {
		return plain, err
	}
	if !m.IsMusic() {
		l, err := c.recordingLyrics(ctx, q)
		if err != nil || l != nil && l.Synced {
			return l, err
		}
		if plain == nil {
			plain = l
		}
	}
	if id == "" && q.Artist != "" && q.DurationMs > 0 {
		if id, err = c.Find(ctx, lyrics.Clean(q.Title), q.Artist, q.DurationMs); err != nil {
			return nil, err
		}
	}
	if id != "" {
		l, err := c.captionLyrics(ctx, id, m.IsMusic())
		if l != nil || err != nil && plain == nil {
			return l, err
		}
	}
	if plain == nil {
		return nil, lyrics.ErrNotFound
	}
	return plain, nil
}

var videoID = regexp.MustCompile(`^[\w-]{11}$`)

// VideoID is the id of the video a YouTube link opens, empty for any other
// link.
func VideoID(link string) string {
	u, err := url.Parse(link)
	if err != nil {
		return ""
	}
	id := ""
	switch strings.TrimPrefix(strings.TrimPrefix(u.Hostname(), "www."), "m.") {
	case "youtube.com", "music.youtube.com":
		id = u.Query().Get("v")
	case "youtu.be":
		id = strings.Trim(u.Path, "/")
	}
	if !videoID.MatchString(id) {
		return ""
	}
	return id
}

// videoLyrics are the lyrics YouTube Music keeps for a video, with its entry
// for it; none without an id or when it has none. It answers for an official
// video now with the lines' times and now without, so untimed lines are asked
// for again.
func (c *Client) videoLyrics(ctx context.Context, id string, q lyrics.Query, match string) (*now.Lyrics, *Music, error) {
	if id == "" {
		return nil, nil, nil
	}
	m, err := c.MusicNext(ctx, id)
	if err != nil || m == nil || m.LyricsID == "" {
		return nil, m, err
	}
	var l *now.Lyrics
	for range timesAsked {
		j, err := c.call(ctx, c.Music, androidMusic, "browse", map[string]any{"browseId": m.LyricsID})
		if err != nil {
			return nil, m, err
		}
		if l = parseMusicLyrics(j); l == nil || l.Synced {
			break
		}
	}
	if l == nil || l.Synced && max(m.DurationMs, q.DurationMs)-l.Lines[len(l.Lines)-1].AtMs > unsungMaxMs {
		return nil, m, nil
	}
	l.URL, l.Match = "https://music.youtube.com/watch?v="+id, match
	l.Record = strings.Join(slices.DeleteFunc([]string{strings.Join(m.Artists, ", "), m.Title, l.Record}, func(s string) bool { return s == "" }), " · ")
	return l, m, nil
}

// recordingLyrics are the lyrics of the song's own recording among YouTube
// Music's songs: the same title, artist and length.
func (c *Client) recordingLyrics(ctx context.Context, q lyrics.Query) (*now.Lyrics, error) {
	songs, err := c.Songs(ctx, strings.TrimSpace(q.Artist+" "+lyrics.Clean(q.Title)))
	if err != nil {
		return nil, err
	}
	var plain *now.Lyrics
	tried := 0
	for _, a := range songs {
		if a.VideoID == "" || !sameSong(a, q) || !lyrics.SameRecording(a.DurationMs, q.DurationMs) && !lyrics.SameRecording(a.DurationMs, q.AudioMs) {
			continue
		}
		if tried++; tried > songsTried {
			break
		}
		l, _, err := c.videoLyrics(ctx, a.VideoID, q, "the song at its length")
		if err != nil || l != nil && l.Synced {
			return l, err
		}
		if plain == nil {
			plain = l
		}
	}
	return plain, nil
}

// sameSong tells whether a, of q's length, is the song q names, whose title
// may hold more in brackets; a title no artist was read from has to name both.
func sameSong(a Audio, q lyrics.Query) bool {
	if q.Artist != "" {
		return (SameTitle(a.Title, q.Title) || SameTitle(a.Title, aside.ReplaceAllString(q.Title, ""))) && slices.ContainsFunc(a.Artists, func(x string) bool { return SameArtist([]string{q.Artist}, x) })
	}
	t := fold(q.Title)
	return within(fold(lyrics.Clean(a.Title)), t) && slices.ContainsFunc(a.Artists, func(x string) bool { return within(fold(x), t) })
}

// parseMusicLyrics reads YouTube Music's lyrics page as its Android app gets
// it.
func parseMusicLyrics(j any) *now.Lyrics {
	l := &now.Lyrics{Source: MusicSource, Origin: "lookup", Synced: true}
	for _, v := range collect(j, "timedLyricsModel") {
		rows, _ := dig(v, "lyricsData", "timedLyricsData").([]any)
		for _, r := range rows {
			at, err := strconv.ParseInt(str(dig(r, "cueRange", "startTimeMilliseconds")), 10, 64)
			l.Synced = l.Synced && err == nil
			l.Lines = append(l.Lines, now.Line{AtMs: at, Text: sungText(str(dig(r, "lyricLine")))})
		}
		l.Record = strings.TrimPrefix(str(dig(v, "lyricsData", "sourceMessage")), "Source: ")
	}
	if len(l.Lines) == 0 {
		for _, v := range collect(j, "musicDescriptionShelfRenderer") {
			l.Synced, l.Lines = false, lyrics.Plain(runsText(dig(v, "description")))
			l.Record = strings.TrimPrefix(runsText(dig(v, "footer")), "Source: ")
		}
	}
	if !l.Synced {
		for i := range l.Lines {
			l.Lines[i].AtMs = 0
		}
	}
	if !slices.ContainsFunc(l.Lines, func(x now.Line) bool { return x.Text != "" }) {
		return nil
	}
	return l
}

// caption is one of a video's caption tracks.
type caption struct {
	lang, name, url string
	heard           bool
}

// captionLyrics are the captions a person made for a music video of what is
// sung, nil when there are none.
func (c *Client) captionLyrics(ctx context.Context, id string, isMusic bool) (*now.Lyrics, error) {
	j, err := c.call(ctx, c.Web, android, "player", map[string]any{"videoId": id})
	if err != nil {
		return nil, err
	}
	if st := str(dig(j, "playabilityStatus", "status")); st == "LOGIN_REQUIRED" {
		return nil, fmt.Errorf("youtube refuses video %s: %s", id, str(dig(j, "playabilityStatus", "reason")))
	}
	made, heard, ok := sungCaptions(parseCaptions(j))
	if !ok {
		return nil, nil
	}
	if !isMusic {
		if v, err := c.Video(ctx, id); err != nil || v.Category != "Music" {
			return nil, err
		}
	}
	lines, err := c.captionLines(ctx, made)
	if err != nil || len(lines) == 0 {
		return nil, err
	}
	ears, err := c.captionLines(ctx, heard)
	if err != nil || heardShare(lines, ears) < heardShareMin {
		return nil, err
	}
	return &now.Lyrics{Synced: true, Lines: lines, Source: CaptionsSource, Origin: "lookup", URL: "https://www.youtube.com/watch?v=" + id,
		Record: fmt.Sprintf("%s · %s", str(dig(j, "videoDetails", "title")), made.name), Match: "captions a person made for the video"}, nil
}

func (c *Client) captionLines(ctx context.Context, t caption) ([]now.Line, error) {
	u, err := url.Parse(t.url)
	if err != nil {
		return nil, err
	}
	p := u.Query()
	p.Set("fmt", "json3")
	u.RawQuery = p.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	events, err := c.read(req, android, "captions")
	if err != nil {
		return nil, err
	}
	return captionLines(events), nil
}

// heardShare is how much of the lines' words speech recognition heard too.
// It mishears many sung words, but a translation shares next to none, even
// where it took the song for one in the translation's language.
func heardShare(lines, ears []now.Line) float64 {
	heard := map[string]bool{}
	for _, l := range ears {
		for _, w := range words(l.Text) {
			heard[w] = true
		}
	}
	n, hit := 0, 0
	for _, l := range lines {
		for _, w := range words(l.Text) {
			n++
			if heard[w] {
				hit++
			}
		}
	}
	return float64(hit) / float64(max(n, 1))
}

// words are a line's words, folded; a script written without spaces gives
// its letters.
func words(s string) []string {
	return strings.Fields(unspaced.ReplaceAllString(fold(s), " $0 "))
}

func parseCaptions(j any) []caption {
	tracks, _ := dig(j, "captions", "playerCaptionsTracklistRenderer", "captionTracks").([]any)
	var out []caption
	for _, t := range tracks {
		out = append(out, caption{lang: str(dig(t, "languageCode")), name: cmp.Or(runsText(dig(t, "name")), str(dig(t, "name", "simpleText"))),
			url: str(dig(t, "baseUrl")), heard: str(dig(t, "kind")) == "asr"})
	}
	return out
}

// sungCaptions are the track a person made in the language YouTube heard
// sung, and the one it heard. Without a language heard there is no telling a
// transcript from a translation, and with several the video is dubbed.
func sungCaptions(ts []caption) (made, heard caption, ok bool) {
	n := 0
	for _, t := range ts {
		if t.heard {
			heard = t
			n++
		}
	}
	i := slices.IndexFunc(ts, func(t caption) bool { return !t.heard && baseLang(t.lang) == baseLang(heard.lang) })
	if n != 1 || i < 0 {
		return made, heard, false
	}
	return ts[i], heard, true
}

func baseLang(code string) string {
	base, _, _ := strings.Cut(strings.ToLower(code), "-")
	return base
}

var (
	noteMarks = regexp.MustCompile(`[♩♪♫♬]+`)
	wholeSide = regexp.MustCompile(`^(\s*(\[[^\]]*\]|\([^)]*\))\s*)+$`)
	unspaced  = regexp.MustCompile(`[\p{Han}\p{Hiragana}\p{Katakana}\p{Thai}]`)
	aside     = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)
	brackets  = regexp.MustCompile(`\[[^\]]*\]`)
)

func sungText(s string) string {
	return strings.Join(strings.Fields(noteMarks.ReplaceAllString(s, " ")), " ")
}

// captionLines are the sung lines of a caption track, without its sound
// descriptions, with a rest where nothing is sung for a while.
func captionLines(j any) []now.Line {
	events, _ := dig(j, "events").([]any)
	var out []now.Line
	var end int64
	sung := 0
	for _, e := range events {
		segs, _ := dig(e, "segs").([]any)
		var b strings.Builder
		for _, s := range segs {
			b.WriteString(str(dig(s, "utf8")))
		}
		text := sungText(b.String())
		if wholeSide.MatchString(text) {
			continue
		}
		if text = sungText(brackets.ReplaceAllString(text, " ")); text == "" {
			continue
		}
		at, long := num(dig(e, "tStartMs")), num(dig(e, "dDurationMs"))
		if end > 0 && at-end >= captionRestMs {
			out = append(out, now.Line{AtMs: end})
		}
		out = append(out, now.Line{AtMs: at, Text: text})
		end = at + long
		sung++
	}
	if sung < captionLinesMin {
		return nil
	}
	return out
}

func num(v any) int64 { f, _ := v.(float64); return int64(f) }
