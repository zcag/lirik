// Package demo is a made-up player: two traditional songs on a loop with
// synced lyrics and public domain paintings for covers (Van Gogh's The
// Starry Night, Monet's Impression, Sunrise), taking every command. For
// trying lirik out, development and tests.
package demo

import (
	"context"
	"embed"
	"encoding/base64"
	"sync"
	"time"

	"github.com/zcag/lirik/lyrics"
	"github.com/zcag/lirik/now"
	"github.com/zcag/lirik/source"
)

func init() {
	source.Register(source.Kind{Name: "demo", Label: "Demo player", Description: "Two songs on a loop, with lyrics, to try lirik out.",
		New: func(env source.Env) (now.Source, error) { return &Demo{env: env, kick: make(chan struct{}, 1)}, nil }})
}

//go:embed covers/*.jpg
var covers embed.FS

func cover(id string) string {
	b, _ := covers.ReadFile("covers/" + id + ".jpg")
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b)
}

func init() {
	for i := range Songs {
		Songs[i].Art = cover(Songs[i].ID)
	}
}

// scarborough has its words timed, all but one line; Greensleeves only its
// lines.
const scarborough = `
[00:03.00]<00:03.00>Are <00:03.50>you <00:04.00>going <00:05.00>to <00:05.50>Scarborough <00:07.00>Fair?<00:08.40>
[00:09.00]<00:09.00>Parsley, <00:10.20><00:10.50>sage, <00:11.40><00:11.70>rosemary <00:13.00>and <00:13.40>thyme<00:14.60>
[00:15.00]<00:15.00>Remember <00:16.30>me <00:16.80>to <00:17.20>one <00:17.90>who <00:18.40>lives <00:19.20>there<00:20.40>
[00:21.00]<00:21.00>She <00:21.60>once <00:22.40>was <00:22.80>a <00:23.10>true <00:24.10>love <00:25.00>of <00:25.40>mine<00:26.80>
[00:28.00]Tell her to make me a cambric shirt
[00:34.00]<00:34.00>Parsley, <00:35.20><00:35.50>sage, <00:36.40><00:36.70>rosemary <00:38.00>and <00:38.40>thyme<00:39.60>
[00:40.00]<00:40.00>Without <00:41.00>any <00:41.80>seam <00:42.70>or <00:43.10>needlework<00:45.20>
[00:46.00]<00:46.00>Then <00:46.60>she <00:47.10>shall <00:47.80>be <00:48.30>a <00:48.60>true <00:49.70>love <00:50.70>of <00:51.10>mine<00:52.80>
[00:54.00]
`

var Songs = []now.Track{
	{ID: "s1", Title: "Scarborough Fair", Artists: []string{"The Night Shift"}, Album: "Old Roads", DurationMs: 62000, Link: "https://example.com/songs/s1",
		Lyrics: &now.Lyrics{Synced: true, Source: "Traditional", Lines: lyrics.ParseLRC(scarborough)}},
	{ID: "s2", Title: "Greensleeves", Artists: []string{"Mira Vale"}, Album: "Harbour Lights", DurationMs: 52000, Link: "https://example.com/songs/s2",
		Lyrics: &now.Lyrics{Synced: true, Source: "Traditional", Lines: []now.Line{
			{AtMs: 2500, Text: "Alas, my love, you do me wrong"}, {AtMs: 8500, Text: "To cast me off discourteously"},
			{AtMs: 14500, Text: "For I have loved you well and long"}, {AtMs: 20500, Text: "Delighting in your company"},
			{AtMs: 27000, Text: "Greensleeves was all my joy"}, {AtMs: 33000, Text: "Greensleeves was my delight"},
			{AtMs: 39000, Text: "Greensleeves was my heart of gold"}, {AtMs: 45000, Text: "And who but my lady Greensleeves?"}}}},
}

type Demo struct {
	env  source.Env
	kick chan struct{}

	mu      sync.Mutex
	song    int
	playing bool
	pos     int64
	at      time.Time
	volume  int
	shuffle bool
	repeat  string
}

func (d *Demo) position(t time.Time) int64 {
	if !d.playing {
		return d.pos
	}
	return d.pos + t.Sub(d.at).Milliseconds()
}

func (d *Demo) state() []now.Session {
	d.mu.Lock()
	defer d.mu.Unlock()
	t := time.Now()
	for d.playing && d.position(t) >= Songs[d.song].DurationMs {
		over := d.position(t) - Songs[d.song].DurationMs
		d.song, d.pos, d.at = (d.song+1)%len(Songs), 0, t.Add(-time.Duration(over)*time.Millisecond)
	}
	vol, shuffle := d.volume, d.shuffle
	return []now.Session{{ID: "desk", Player: "Demo", Device: "Desk speaker", DeviceKind: "speaker",
		Track: Songs[d.song], Playing: d.playing, PositionMs: d.position(t), At: t, Volume: &vol, Shuffle: &shuffle, Repeat: d.repeat,
		From: &now.From{Kind: "album", Name: Songs[d.song].Album},
		Can:  []now.Op{now.Play, now.Pause, now.Next, now.Previous, now.Seek, now.Volume, now.Shuffle, now.Repeat}}}
}

func (d *Demo) Run(ctx context.Context) error {
	d.mu.Lock()
	d.playing, d.at, d.pos, d.volume, d.repeat = true, time.Now().Add(-5*time.Second), 0, 60, "all"
	d.mu.Unlock()
	d.env.Status(source.Connected, "")
	for {
		d.env.Report(d.state())
		select {
		case <-ctx.Done():
			d.env.Report(nil)
			return nil
		case <-d.kick:
		case <-time.After(5 * time.Second):
		}
	}
}

func (d *Demo) Refresh(context.Context) error {
	select {
	case d.kick <- struct{}{}:
	default:
	}
	return nil
}

func (d *Demo) Control(_ context.Context, _ string, c now.Command) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	t := time.Now()
	d.pos, d.at = d.position(t), t
	switch c.Op {
	case now.Play:
		d.playing = true
	case now.Pause:
		d.playing = false
	case now.Next:
		d.song, d.pos = (d.song+1)%len(Songs), 0
	case now.Previous:
		if d.pos < 3000 {
			d.song = (d.song + len(Songs) - 1) % len(Songs)
		}
		d.pos = 0
	case now.Seek:
		d.pos = min(max(c.PositionMs, 0), Songs[d.song].DurationMs)
	case now.Volume:
		d.volume = min(max(c.Volume, 0), 100)
	case now.Shuffle:
		d.shuffle = c.Shuffle
	case now.Repeat:
		d.repeat = c.Repeat
	}
	return nil
}
