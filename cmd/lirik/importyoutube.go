package main

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/zcag/lirik/source/ythistory"
	"github.com/zcag/lirik/store"
)

type ytImport struct {
	history, songs, since, until string
	dryRun, offline              bool
}

func ytImportFlags(fs *flag.FlagSet) *ytImport {
	o := &ytImport{}
	fs.StringVar(&o.history, "history", "", "")
	fs.StringVar(&o.songs, "songs", "", "")
	fs.StringVar(&o.since, "since", "", "")
	fs.StringVar(&o.until, "until", "", "")
	fs.BoolVar(&o.dryRun, "dry-run", false, "")
	fs.BoolVar(&o.offline, "offline", false, "")
	return o
}

// importYouTube brings the songs of a Takeout watch history into the
// history as plays of the YouTube history source. Takeout keeps when a
// video started, not how long it played, so a play counts as listened to
// the end or until the next video started, whichever came first. Running it
// again adds only what is new, and a watch a live source already logged is
// left out.
func importYouTube(ctx context.Context, st *store.Store, o *ytImport) error {
	if o.history == "" {
		return errors.New("lirik import youtube --history watch-history.json [--songs identified.jsonl] [--since DATE] [--until DATE] [--offline] [--dry-run]")
	}
	since, err := day(o.since, time.Time{})
	if err != nil {
		return err
	}
	until, err := day(o.until, time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		return err
	}
	f, err := os.Open(o.history)
	if err != nil {
		return err
	}
	all, err := ythistory.Parse(f)
	f.Close()
	if err != nil {
		return err
	}
	watches := slices.DeleteFunc(all, func(w ythistory.Watch) bool { return w.At.Before(since) || !w.At.Before(until) })
	songs, err := readSongs(o.songs)
	if err != nil {
		return err
	}
	if !o.offline {
		if err := identifyMissing(watches, songs, o.songs); err != nil {
			return err
		}
	}
	plays := ytPlays(watches, songs)
	fmt.Printf("%d videos watched, %d of them songs\n", len(watches), len(plays))
	src := int64(0)
	if !o.dryRun {
		if src, err = st.SourceOfKind(ctx, ythistory.Kind, "YouTube history"); err != nil {
			return err
		}
	}
	byYear := map[int][]store.Play{}
	for _, p := range plays {
		p.SourceID = src
		y := p.StartedAt.Local().Year()
		byYear[y] = append(byYear[y], p)
	}
	for _, y := range slices.Sorted(maps.Keys(byYear)) {
		added := 0
		if !o.dryRun {
			if added, err = st.AddPlays(ctx, byYear[y], 2*time.Minute); err != nil {
				return err
			}
		}
		fmt.Printf("%d: %d song plays, %d new\n", y, len(byYear[y]), added)
	}
	if o.dryRun {
		fmt.Println("dry run: nothing saved")
	}
	return nil
}

func day(v string, def time.Time) (time.Time, error) {
	if v == "" {
		return def, nil
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t, nil
	}
	return time.ParseInLocation(time.DateOnly, v, time.Local)
}

// readSongs reads lirik identify's JSON lines, keeping only answers that
// settle what a video is.
func readSongs(path string) (map[string]identified, error) {
	songs := map[string]identified{}
	if path == "" {
		return songs, nil
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return songs, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	for sc.Scan() {
		var o identified
		if json.Unmarshal(sc.Bytes(), &o) == nil && o.ID != "" && o.known() {
			songs[o.ID] = o
		}
	}
	return songs, sc.Err()
}

// identifyMissing looks up the videos not in songs that were played twice
// or more or on YouTube Music, adding what it finds to songs and to the
// file at cache.
func identifyMissing(watches []ythistory.Watch, songs map[string]identified, cache string) error {
	count, music := map[string]int{}, map[string]bool{}
	for _, w := range watches {
		count[w.VideoID]++
		music[w.VideoID] = music[w.VideoID] || w.Player == "YouTube Music"
	}
	var todo []string
	for id, n := range count {
		if _, ok := songs[id]; !ok && (n >= 2 || music[id]) {
			todo = append(todo, id)
		}
	}
	if len(todo) == 0 {
		return nil
	}
	var out *json.Encoder
	if cache != "" {
		f, err := os.OpenFile(cache, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		defer f.Close()
		out = json.NewEncoder(f)
	}
	fmt.Fprintf(os.Stderr, "identifying %d videos\n", len(todo))
	ids := make(chan string)
	go func() {
		for _, id := range todo {
			ids <- id
		}
		close(ids)
	}()
	done, retry := 0, 0
	identifyEach(ids, func(o identified) {
		done++
		if !o.known() {
			retry++
			return
		}
		songs[o.ID] = o
		if out != nil {
			out.Encode(o)
		}
		if done%100 == 0 {
			fmt.Fprintf(os.Stderr, "identified %d of %d\n", done, len(todo))
		}
	})
	if retry > 0 {
		fmt.Fprintf(os.Stderr, "%d videos could not be identified now (YouTube may be asking to sign in): run again later\n", retry)
	}
	return nil
}

// ytPlays are the watches of songs as plays.
func ytPlays(watches []ythistory.Watch, songs map[string]identified) []store.Play {
	var out []store.Play
	for _, w := range watches {
		o, ok := songs[w.VideoID]
		if !ok || o.Song == nil {
			continue
		}
		d := cmp.Or(o.DurationMs, o.Song.AudioMs)
		heard := d
		if gap := w.Next.Sub(w.At).Milliseconds(); gap > 0 && gap < heard {
			heard = gap
		}
		end := w.At.Add(time.Duration(heard) * time.Millisecond)
		out = append(out, store.Play{
			SourceKind: ythistory.Kind, Session: "youtube-history:" + w.VideoID + ":" + strconv.FormatInt(w.At.UnixMilli(), 10),
			Player: w.Player, TrackID: w.VideoID, Kind: "track", Title: o.Song.Title, Artists: o.Song.Artists, Album: o.Song.Album,
			DurationMs: d, AudioMs: o.Song.AudioMs, Link: ythistory.Link(w.VideoID), Art: o.Song.Art,
			StartedAt: w.At, LastSeenAt: end, EndedAt: &end, ListenedMs: heard, MaxPositionMs: heard,
		})
	}
	return out
}
