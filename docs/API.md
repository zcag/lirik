# lirik API

Everything lirik's own screens do goes through this API. JSON in and out; errors are `{"error": "..."}` with a fitting status.

**Auth.** Send a token as `Authorization: Bearer TOKEN` (make one with `lirik token NAME`, or under Settings). The web app signs in
with the same token and keeps it in a cookie (over HTTPS `SameSite=None`, so the [embed card](#embedding) on another site is
signed in too); requests that sign in with the cookie or a trusted network may change things only from lirik's own pages
(other sites get 403). Requests from a network given with `--trust` need none. The public page and the report hooks have their
own credentials, below.

## Now playing

`GET /api/v1/player` is every session, the playing ones first, then the paused ones of the last hour, most recent first:

```json
{
  "now": "2026-05-01T20:15:03.120Z",
  "sessions": [{
    "key": "3:desk", "sourceId": 3, "source": "spotify", "id": "desk",
    "player": "Spotify", "device": "Kitchen", "deviceKind": "speaker",
    "track": {"id": "t1", "title": "Paper Lanterns", "artists": ["The Night Shift"], "album": "Low Tide",
              "durationMs": 48000, "link": "https://open.spotify.com/track/t1"},
    "playing": true, "positionMs": 12000, "at": "2026-05-01T20:15:02.900Z",
    "volume": 60, "shuffle": false, "repeat": "all",
    "from": {"kind": "album", "name": "Low Tide"},
    "can": ["play", "pause", "next", "previous", "seek", "volume", "shuffle", "repeat"],
    "art": "/api/v1/player/art/9f2c...", "artColor": "#6d3fc9",
    "lyrics": {"synced": true, "lines": [{"at": 2000, "text": "Paper lanterns on the water"}],
               "source": "LRCLIB", "origin": "lookup", "url": "https://lrclib.net/api/get/123",
               "record": "#123 · The Night Shift, Paper Lanterns, 0:48", "match": "exact title and artist, the recording's length"},
    "lyricsState": "found",
    "lyricsFlag": null
  }]
}
```

- `positionMs` is where the track was at `at`. While `playing`, a client adds the time since `at` (on the server's clock: `now`
  says what it is) to follow the song between reports.
- `deviceKind` is computer, phone, speaker, tv, car or other. `track.kind` is track (the default), episode, ad or talk.
- `lyrics.origin` is `manual` (given through this API), `player` (the source's own) or `lookup`. `lyricsState` is `found`,
  `none` or `looking`. An instrumental has `instrumental: true` and no lines.
- A line has `words` when their times are known: `[{"at": 2100, "end": 2500, "text": "Paper "}, ...]`, the line's `text` cut up
  (put together they are the text, spaces and all), each with when it starts and ends. `lyrics.wordsBy` says what timed them.
- A long line comes in parts, cut where a phrase ends, each a line with its own time; those after its first have `cont: true`.
  Joined with spaces they are the line as the lyrics have it.
- `lyricsFlag` is the user's flag on the song's lyrics, its entry on the lyrics list, while it waits to be fixed or is worked on.
- `lyricsFix` says how the fixing of a flagged song stands: `{"state", "step", "why", "at", "retryAt"}`. `state` is `waiting`,
  `working`, `fixed`, or `failed`, which is given up on for now: `lyricsFlag` is gone then, so no player shows it as under way,
  and flagging the song again starts it over. `step` is who has it: `queue`, which tries every song first, or `session`, someone
  after it. `why` is a short reason, always there when it failed and sometimes while it waits; `at` is when that state began and
  `retryAt` when a failed one is tried again by itself. It is absent for a song never flagged, one whose flag was taken off, and
  one only lirik put on the list.
- `extras` (top level) is true when lirik can make translations and readings ([Extras](#extras)); `lyrics.extras` and the
  extra fields on each line are there once they are asked for.

`GET /api/v1/player/live` streams the same view as server-sent events: now, then whole every time it changes, with a comment every
25 s.

`POST /api/v1/player/control` `{"session": "3:desk", "op": "seek", "positionMs": 61000}` runs one command: `play`, `pause`,
`next`, `previous`, `seek` (`positionMs`), `volume` (`volume`, 0 to 100), `shuffle` (`shuffle`), `repeat` (`repeat`: off, all,
one). Only what the session's `can` lists.

`POST /api/v1/player/refresh` asks every source for its state now.

`GET /api/v1/player/art/{id}` is a session's cover, from lirik's own origin; `?size=N` scales it to fit N by N as a JPEG.

## Lyrics

`GET /api/v1/lyrics?title=&artist=&durationMs=&audioMs=` is what lirik shows for any song, with `state`; `looking` means ask again
in a moment.

`PUT /api/v1/lyrics` gives a song lyrics. They win over the player's and any lookup, never expire, show wherever the same
recording plays (same title and first artist, length within 2 s), and close the song's entries on the list.

```json
{"title": "Paper Lanterns", "artist": "The Night Shift", "durationMs": 48000,
 "text": "[00:02.00]Paper lanterns on the water\n[00:07.00]Drifting where the river bends",
 "source": "LRCLIB", "url": "https://lrclib.net/api/get/123", "note": "words from LRCLIB #123, timed to this recording"}
```

Name the song by `title`, `artist`, `durationMs` (and `audioMs` for a video of it), or by `session` (a key from the player,
with `title` as a check: it is refused when that session has moved on to another song). `text` is LRC (`[mm:ss.xx]`, with `<mm:ss.xx>`
before words that are timed too) or plain lines. `source`, `url` and `note` show in the lyrics' credit, the public page's too. `DELETE /api/v1/lyrics` with the same song
drops lyrics given before.

`GET /api/v1/lyrics/own` is every song given lyrics, `{"songs": [...]}`, newest first: `title`, `artist`, `album`,
`durationMs`, `audioMs`, where it was heard when lirik knows (`link`, the track on Spotify or YouTube, and `player`) and
`lyrics` (with `lines`, `synced`, `source`, `url`, `note` and `at`, when they were given). Where it was heard comes from the
session the lyrics were set for, else the song's entry on the list, else the next time it plays. Drop one with `DELETE /api/v1/lyrics`
and its `title`, `artist` and `durationMs`.

### Word times

`PUT /api/v1/lyrics/words` says when the words of the lyrics a song shows are sung, without touching the lyrics:

```json
{"title": "Paper Lanterns", "artist": "The Night Shift", "durationMs": 48000, "by": "an aligner 1.0",
 "lines": [{"at": 2000, "words": [{"at": 2100, "end": 2500, "text": "Paper"}, {"at": 2600, "end": 3000, "text": "lanterns"}]},
           {"at": 7000}]}
```

Name the song as for `PUT /api/v1/lyrics`. `lines` has exactly one entry per line, in order: per line shown, or with the parts of
a long line (`cont`) put together, which is better, since the parts' own times are estimates until words are timed. Each has its line's `at`
(another time is refused with 409: the lyrics have changed). The words of a line must spell it, spaces aside; `end` is
optional. A line without `words` keeps its even sweep. The times are kept for exactly these lines: when the song shows other
words or other line times they no longer show, and they are back if those lines are. Lyrics that came with word times keep
their own. `DELETE /api/v1/lyrics/words` with the song drops them.

### Extras

With a provider set up (`--extras-url`, below), lirik makes what goes beside a song's words, once per set of words, when a
screen asks for it: one call to the model for the whole song, kept for good. A re-timing keeps them; changed words make new
ones on the next ask. The parts of a long line have their own; ones made before a line was cut are added to when it next shows.

```json
"lyrics": {"synced": true,
  "lines": [{"at": 2000, "text": "La Maritza, c'est ma rivière", "lang": "fr", "translation": "The Maritza is my river",
             "ipa": "la ma.ʁit.za sɛ ma ʁi.vjɛʁ", "respell": "lah mah-REET-sah, seh mah ree-VYAIR", "section": "verse",
             "note": "The Maritza is the main river of Bulgaria, where the singer was born."}],
  "extras": {"state": "ready", "lang": "en", "language": "fr", "languages": ["fr"], "title": "",
             "about": "The singer remembers the river of her childhood...", "background": "Sylvie Vartan was born in Bulgaria...",
             "themes": ["exile", "memory"], "mood": "nostalgic", "explicit": false, "original": null,
             "by": "claude-sonnet-5-5", "at": "2026-12-06T19:07:28Z"}}
```

- On each line: `lang`, `translation` (empty when the line is already in `extras.lang`), `ipa`, `respell` (how to say it for
  an English reader; a standard romanization for a non-Latin script), `note` (only where a translation loses something) and
  `section` (verse, chorus, ...). A line repeated gets the same every time.
- `main` is true, on a line and on `extras`, when its language is one of the owner's [main languages](#settings): a screen shows
  those lines' translation and reading only when asked for by hand.
- `extras.state` is `making`, `ready` or `failed` (with `error`; asked again it tries again after ten minutes). No `extras`
  means none were asked for these words yet. `original` names the song this one covers or adapts, when it does. `own` is
  true for extras given by hand.

`POST /api/v1/lyrics/extras` with the song (`session`, or `title`, `artist`, `durationMs`) makes them and answers at once with
the lyrics, `making`; the live view has them when they are ready. `GET /api/v1/lyrics?...&extras=make` does the same.
`PUT /api/v1/lyrics/extras` gives them by hand: the song, `song` (the fields of `extras`) and `lines`, exactly one per line of
the lyrics shown, in order; they win over made ones and are never made over. `DELETE /api/v1/lyrics/extras` with the song
drops what is kept, so the next ask makes them again.

`GET /api/v1/lyrics/extras` is every song with extras kept, `{"songs": [...]}`, newest first: `key` (names its words),
`title`, `artist`, `lines` (distinct lines) and `song` (the fields of `extras`). `GET /api/v1/lyrics/extras/{key}` is one
whole: `song`, `lines` (each distinct line's extras by its text) and `order` (those texts as first sung).
`DELETE /api/v1/lyrics/extras/{key}` drops it. The web app's **Translations** page reads these.

### Settings

`GET /api/v1/settings` is `{"mainLanguages": ["en", "es"], "translatedInto": "en"}`. `PATCH /api/v1/settings` with `mainLanguages`
(ISO 639-1 codes) replaces them, `[]` for none, which is the default. `translatedInto` is `--extras-lang`.

### The lyrics list

`GET /api/v1/lyrics/list` (`?all=true` for closed ones too) is `{"flags": [...]}`, newest first: `id`, the song as the player
reported it (`title`, `artist`, `album`, `durationMs`, `audioMs`, `link`, `player`), `problem` (missing, words, timing, other),
`note`, `atMs` (where in the track), `shown` (the lyrics shown then, without lines), `by` (`lirik` for a song that played a
minute with none) and `at`, then `resolvedAt`, `resolvedBy` and `resolution` once closed. `fix` is how its fixing stands, as
`lyricsFix` above, for songs lirik listed too; an entry that failed stays open.

`POST /api/v1/lyrics/list` puts a song on it: the song as above (or `session`), `problem`, `note`, `atMs`. A song already on it
has its entry changed. `DELETE /api/v1/lyrics/list` with the song closes its entries. `POST /api/v1/lyrics/list/{id}/resolve`
`{"resolution": "instrumental"}` closes one when there is nothing to give.

Whoever fixes the songs says how it goes with `POST /api/v1/lyrics/list/{id}/fix`
`{"state": "failed", "why": "no lyrics found on LRCLIB or YouTube", "retryAt": "2026-01-15T09:00:00Z"}`. With
`"state": "waiting", "step": "session"` the queue leaves a song it could not do to a session. `fixed` closes the entry; giving
the song lyrics does that by itself.

## History

`GET /api/v1/history?since=&until=` is every play started in the span (RFC 3339 times or dates; the last week by default),
oldest first: the source, player, device, the track, what it played from, `startedAt`, `endedAt`, `listenedMs` (time really
playing), `startPositionMs`, `maxPositionMs`, `pauses` and `seeks`. It is not paged or capped: a year of plays comes in one
answer; ask for shorter spans to read less at a time.

Plays imported from a YouTube watch history (`sourceKind` `youtube-history`, see `lirik import youtube`) have no listening
data: `listenedMs` is an estimate, the video's length or the time until the next video started, whichever is shorter.

`GET /api/v1/history/top?since=&until=&limit=&by=` is `{"songs": [...], "artists": [...]}`, by time listened, or by how
often played with `by=plays`. Only plays listened to for 30 seconds or more count.

## Sources

`GET /api/v1/kinds` lists what lirik can read, with each one's setup form. `GET /api/v1/sources` lists the connected ones with
`state` (connected, waiting, failed, off, or import for one that only holds imported plays) and `detail`; a source waiting
on you has `setup`.

`POST /api/v1/sources` `{"kind": "spotify", "label": "Spotify"}` connects one. `POST /api/v1/sources/{id}/setup` answers its
form. `PATCH /api/v1/sources/{id}` `{"label": "...", "enabled": false}`, `DELETE /api/v1/sources/{id}`.

`GET /api/v1/sources/{id}/hook` is a report hook's `path` and `secret`.

## Report hook

Any player of your own reports to a **Report hook** source. Post to its path with its secret as `Authorization: Bearer SECRET`
(or `X-Lirik-Key`, or `?key=`); any origin may post, so a web page or a browser extension can.

```json
{"reporter": "laptop", "ttlS": 90, "waitS": 25,
 "sessions": [{"id": "tab-1", "player": "My radio", "device": "Laptop", "deviceKind": "computer",
   "playing": true, "positionMs": 61000, "at": "2026-05-01T20:15:02Z",
   "track": {"title": "Paper Lanterns", "artists": ["The Night Shift"], "durationMs": 48000, "art": "https://..."},
   "lyrics": {"synced": true, "lines": [{"at": 2000, "text": "..."}]},
   "can": ["play", "pause", "seek"]}]}
```

- Each post replaces what the same `reporter` said. A session not reported again within its ttl (90 s by default, at most 6 h)
  is gone, since a closed tab never says goodbye. An empty list says nothing plays.
- `track.art` is a public address or a `data:` address. `app` names an Android app: a YouTube app's video is identified as the
  song it is.
- **Commands.** A reporter with an address of its own names it as `control`, and gets `POST {"session", "op", ...}` there with
  the same secret. One nothing can reach sets `waitS`: the answer comes when lirik has a command for it or the wait is over, as
  `{"commands": [...], "sessions": [...]}`, where `sessions` is each of its sessions as lirik shows it (`lyrics`, `lyricsState`,
  `artColor`, `lyricsFlag`, `lyricsFix`). It is answered early when that changes, so a player shows lyrics set elsewhere within a moment.
- `flagLyrics: {"session", "problem", "note", "atMs"}` puts one of its sessions on the lyrics list; `{"session", "clear": true}`
  takes it off.
- `makeExtras: ["tab-1"]` asks lirik to make the [extras](#extras) of what those sessions show, while it can (the answer says
  `"extras": true`); they come back in `sessions` like the rest.

## The public page

`/nowplaying` is the page; it reads `GET /nowplaying/state` and `GET /nowplaying/live` (`?k=&c=`, the keys unlocking gave).
`POST /nowplaying/unlock` `{"passcode"}` gives `{"key", "control"}`; `POST /nowplaying/control` and `/nowplaying/flag` take
`control`. `POST /nowplaying/extras` `{"k", "c"}` makes the [extras](#extras) of the song the page shows. The owner turns it on with `PUT /api/v1/share` `{"passcode": "...", "controlPasscode": "..."}` (`""` for none) and
off with `DELETE /api/v1/share`. `GET /api/v1/share` gives the owner `key` and `controlKey` too, what unlocking with each
passcode gives: the same until that passcode changes, so a link can carry one (see [embedding](#embedding)).

## Embedding

`/embed` is the player as a card for an `<iframe>` on another page: cover, title, artists, device, the lyric lines around the
one sung now, progress, and previous, play or pause and next (only what the player can do). The cover and title open the full
player in a new tab. It is the owner's, signed in like the web app; a frame on another site gets the cookie only when lirik
is on HTTPS and the browser allows third-party cookies.

- `theme=light|dark` (the system's by default) and `bg=transparent`: no frame or backdrop of its own, drawn in the theme's
  ink on the page's own background.
- `size=large`: for a tall column, the full player's deck (the cover as wide as the card, title, progress, controls, device
  and volume) with several lyric lines under it, the one sung now large.
- It posts `{"lirik": "embed", "height": PX, "playing": BOOL, "signedIn": BOOL}` to the page around it (`window.parent`) on
  load and whenever any of them changes. `playing` is whether a player has a session (paused counts). Signed out it shows only
  an "Open lirik to sign in" link, with `playing: false` and `signedIn: false`; signing in in that tab signs the card in as
  soon as it is looked at again.
- `/nowplaying/embed` is the same card for anyone: what [the public page](#the-public-page) shows, through its endpoints,
  with the keys unlocking gave as `?k=` and `?c=` (none while it has no passcode); controls only with the controls' key
  (`controlKey` of `GET /api/v1/share`), so a page that should have them gets that key in its address and others do not.
  `signedIn` is always true there, and `playing` is false while the page is off or locked. Expose it on a public proxy with
  the public page's paths.
- `--embed-origins` (`LIRIK_EMBED_ORIGINS`) lists the origins allowed to frame either card, sent as `Content-Security-Policy:
  frame-ancestors`; without it any page may.

```html
<iframe id="lirik" src="https://lirik.example.com/embed?theme=dark" style="border:0;width:100%;height:0"></iframe>
<script>
  addEventListener('message', (e) => {
    if (e.origin !== 'https://lirik.example.com' || e.data?.lirik !== 'embed') return
    const f = document.getElementById('lirik')
    f.style.height = e.data.height + 'px'
    f.hidden = !e.data.playing && e.data.signedIn
  })
</script>
```

## MCP

`/mcp` is a streamable HTTP MCP server, with a token like the rest. Tools: `now_playing`, `lyrics_list`, `get_lyrics`,
`set_lyrics`, `flag_lyrics`, `resolve_lyrics`, `make_extras`, `set_extras`, `history`.
