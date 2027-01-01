<div align="center">

# lirik

**Now playing, from every player you have, with the lyrics in time, on every screen you look at.**

Spotify · YouTube on your TV · YouTube and YouTube Music in Chrome · any app on your Android phone · your own players

[![CI](https://github.com/zcag/lirik/actions/workflows/ci.yml/badge.svg)](https://github.com/zcag/lirik/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/license-AGPL--3.0-blue.svg)](LICENSE)

</div>

<picture>
  <img src="docs/img/now.webp" alt="lirik's player in a browser: two players at the top (Demo on the desk speaker, YouTube on the laptop), the cover of Scarborough Fair with progress, controls and volume on the left, and the lyrics large on the right, the line sung now lit and filling as it is sung.">
</picture>

lirik watches what plays on all your players at once, works out which song it really is, finds its lyrics and scrolls them
as they are sung: in a browser, on your phone, on your car's screen, beside the YouTube video, in your terminal. You can
play, pause, skip and seek any of those players from any of those screens, and every play is kept for good.

It is one Go binary and one SQLite file, running on your own machine. No account and no cloud: what you play stays
there, and the only lookups that leave it go to LRCLIB and YouTube, plus the model you pick if you turn on translations.

## Contents

[How it fits together](#how-it-fits-together) · [Chrome extension](#chrome-extension-lyrics-on-youtube) ·
[Phone and car](#phone-and-android-auto) · [Public page](#a-public-page-to-share) · [Terminal](#in-your-terminal) ·
[Lyrics](#lyrics-that-fit-the-recording) · [Translation and reading](#translation-reading-and-notes) · [Lyrics list and agents](#a-lyrics-list-your-agents-can-work-through) ·
[History](#history) · [Install](#install) · [API](#api)

## How it fits together

```mermaid
flowchart LR
  subgraph players [Players]
    sp[Spotify<br/>any device]
    tv[YouTube on a TV<br/>linked with a TV code]
    ch[Chrome extension<br/>YouTube, YouTube Music]
    an[Android app<br/>every app's player]
    hk[Report hook<br/>anything that posts JSON]
  end
  subgraph lirik [lirik: one binary, one SQLite file]
    id[Which song is this?]
    ly[Lyrics: yours, the player's, LRCLIB, YouTube]
    hi[History of every play]
  end
  subgraph screens [Screens]
    web[Web player]
    pub[Public page]
    ph[Phone stage]
    aa[Android Auto]
    yt[Beside and over the YouTube video]
    cli[Terminal, status bar]
    api[HTTP API, live events, MCP]
  end
  players --> lirik --> screens
  screens -. play, pause, skip, seek, volume .-> players
```

| Player | How it connects | What lirik can do to it |
|---|---|---|
| **Spotify** | your own app at developer.spotify.com, signed in through lirik | play, pause, skip, seek, volume, shuffle, repeat (Premium) |
| **YouTube on a TV** | linked like YouTube's phone app, with the TV's "Link with TV code" (Android TV, Apple TV, smart TVs) | play, pause, skip, seek, volume |
| **YouTube and YouTube Music in Chrome** | the [Chrome extension](extension) in this repo | play, pause, skip, seek, volume |
| **Your Android phone** | the [Android app](android) in this repo reads every app's player: Spotify, YouTube, YouTube Music, podcasts, radio | whatever that app takes |
| **Anything else** | a [report hook](docs/API.md#report-hook): post what plays as JSON, get commands back | what you implement |
| **Demo** | two songs on a loop, to try lirik with nothing to connect | everything |

Connect them under **Sources** in the web app. When several play at once, each gets a chip at the top of the player and
the one playing comes first. The same song reported by two players counts once.

## Chrome extension: lyrics on YouTube

<picture>
  <img src="docs/img/extension-youtube.webp" alt="A YouTube watch page for AURORA's Scarborough Fair. Beside the video, a lirik panel with the song's cover, title and artist and the synced lyrics, the current line lit; under them the credit, Synced, LRCLIB, found by the extension, and a flag button. Over the video, the current line large and filling as it is sung, the next line smaller below it.">
</picture>

The extension makes every YouTube and YouTube Music tab a player lirik can see and control, and brings lirik's lyrics back
onto the page:

- **A lyrics panel beside the video**, tinted by the cover: the song as it really is (not the video's title), synced
  lyrics following the video, a countdown to the first line, click a line to seek there, scroll to read ahead.
- **The sung line over the video**, with the next one under it, filling as it is sung. It works in full screen and in the
  mini player, moves above the controls when they show and to the top when captions are on. `Shift L` turns it off.
- **YouTube Music's Lyrics tab** shows synced lyrics in place of its own untimed ones.
- **Flag** lyrics that are missing, wrong or out of sync from the panel, with a note and the moment in the video.
- **Lyrics you give in lirik** reach the open tab within a moment.

<picture>
  <img src="docs/img/extension-fullscreen.webp" alt="The same video in full screen: the line For once he was a true love of mine large over the picture, partly lit, and Tell him to make me a cambric shirt smaller below it.">
</picture>

<img src="docs/img/extension-popup.webp" width="380" align="right" alt="The extension's popup: In lirik, with the time of the last report; Scarborough Fair, AURORA, playing; Synced lyrics from LRCLIB, song from YouTube Music; an offset control at 0.0 s and a Look again button.">

The popup lists what each tab plays, where the song and its lyrics came from, and whether lirik is getting the reports.
Its offset moves the lyrics earlier or later for that one video (a music video's intro is not in the album's timing) and
is remembered per video. **Look again** identifies the video anew.

Install it unpacked from [`extension/`](extension); its [README](extension/README.md) covers setup and how it works.

<br clear="right"/>

## Phone and Android Auto

<picture>
  <img src="docs/img/phone.webp" alt="Two phones. On the left, lirik's player in the Android app: lyrics of Scarborough Fair large, the current line lit, the song, progress and controls below. On the right, the app's full-screen stage: a slim header with the cover of Greensleeves, the artist, album and time, and the lyrics large below it, the current line lit and glowing.">
</picture>

The [Android app](android) does three things:

- **Reports every player on the phone.** Through notification access it reads each app's media session (Spotify,
  YouTube, YouTube Music, podcasts, radio) and sends it to lirik, which identifies a YouTube video as the song it is. lirik's
  controls reach those apps back.
- **The web app**, signed in, keeping the screen on while it plays.
- **A native full-screen stage** for whatever lirik shows: the lyrics large, the line sung now lit.

The same stage runs on **Android Auto**, drawn straight onto the car's screen rather than squeezed into a stock media
template. Tap the lyrics to switch between the lyrics over the whole area and the cover beside them; play, previous
and next sit at the top, and beside the song one tap turns the translation on or off and another flags wrong lyrics.
Tap the title for the info card, tap the card to close it.

<picture>
  <img src="docs/img/car.webp" alt="Two Android Auto screens. On the left, lirik in Lyrics mode: a slim header with the cover of Greensleeves, Mira Vale, Harbour Lights, Desk speaker and the time, and the line To cast me off discourteously very large. On the right, Song mode: the cover large on the left with title, artist and progress, the lyrics on the right.">
</picture>

### Updates of the Android app

`make android android-publish` builds the app and puts it in the `app/` folder of lirik's data. Get it on a phone the first
time from `https://lirik.example.com/app/lirik.apk`; from then on the app looks there by itself every few hours and when
opened, downloads a newer build, checks its hash, package and signing key, and shows what changed with an Update button.
Settings in the app has the same, and the server's address. With nothing in the folder the app stays as it is and says
nothing about it.

- Keep the signing key: a build signed with another one never goes in over the app.
- Android Auto lists only apps that Android has down as installed from the Play Store. The app's own updates keep that
  record, a plain `adb install` or a browser download drops it.
- When a private authority signs lirik's address, the app shows you its fingerprint when you connect and trusts that
  authority for your server alone. `make android-publish APP_CA=root.pem` hands it the root certificate to show.

## A public page to share

<img src="docs/img/public-phone.webp" width="260" align="right" alt="The public page on a phone: the lyrics of Scarborough Fair large over a dark tinted backdrop, the line sung now lit, the title, artist and progress under them.">

`/nowplaying` shows the song playing now and its lyrics, live, to anyone with the address: put it on a TV, send it to a
friend in the car, or link it from your site. It says nothing about where the music plays.

Give it a passcode if you want one, and a second passcode that also opens the controls, so a guest can skip a song
without getting into anything else.

The player itself has a **car style** for reading from across a room, text sizes, a lyrics-only view and full screen.

<br clear="right"/>

### A card for your other pages

`/embed` is the player as a small card to put in an `<iframe>` on a page of your own, such as a home dashboard: the song,
the lines around the one sung now, and play, pause and skip. It is yours only, signed in like the web app, and it tells the
page around it how tall it is and whether anything plays. Allow the pages that may frame it with `--embed-origins`; the
details are in [the API reference](docs/API.md#embedding).

## In your terminal

```console
$ lirik
Mira Vale - Greensleeves
For I have loved you well and long

$ lirik -w          # a line per lyric line, for a status or menu bar
Mira Vale - Greensleeves
For I have loved you well and long
Delighting in your company
Greensleeves was all my joy

$ lirik -pc         # the rest of the song, from the line sung now
$ lirik -w --with translation   # each line with its translation (or ipa, respell)
$ lirik -j          # the whole player view as JSON
$ lirik toggle      # also play, pause, next, prev, vol 40
```

It reads `LIRIK_URL` and `LIRIK_TOKEN`, or `url=` and `token=` lines in `~/.config/lirik/client`.

## Lyrics that fit the recording

**The right song.** A YouTube video's title is not a song: "Artist - Song (Official Video)", "Song | Live at ...", a channel
named "ArtistVEVO", a title in the wrong order. lirik reads the video the way YouTube Music files it (its entry for the
video, the music card in the description, an auto-generated "Provided to YouTube by" description) and only then the
title. Videos that are not songs show nothing. A video of a song carries the length of the song's own recording, so lyrics
timed to the album still fit.

**The right lyrics.** For each song, in order: lyrics you gave it, the player's own, [LRCLIB](https://lrclib.net), or
YouTube, matched on title, artist and the recording's length, since a radio edit, a live take and a remaster all differ. Lyrics
timed to the video that plays win over ones timed to the album, and timed ones over untimed. On YouTube, lirik takes YouTube Music's
own lyrics, then the captions a person made for the video in the language it is sung in; never the auto-generated ones, which
mishear sung words.

**One info card**, behind the small mark by the title on every screen (in the car a tap on the title opens it), says where the
lyrics came from, whether lines and words are in time, what the song is about, and how a flag on it stands: waiting, being
fixed, fixed, or given up on and why.

**Lines that fit a screen.** Some lyrics come with a verse run together in one line, which fills a car's screen. lirik cuts a
long line where a phrase ends (a comma, a bracket, a pause, a "but") and brings up each part when it is sung: at its first
word where words are timed, else by its share of the line. The lyrics kept stay as they came.

**Your lyrics.** Lyrics you give (from the API or an agent, LRC or plain lines) are kept for good, win over everything
else and follow the song to every player that plays the same recording. The **Your lyrics** page lists them to search,
read with their times, and drop.

**Word by word.** When the words of a line are timed too, they light up as they are sung, on every screen. The times come with
enhanced LRC, from [`fix-lyrics`](fix-lyrics#word-by-word), which works them out from the recording, or through the
[API](docs/API.md#word-times).

<img src="docs/img/words.webp" alt="The player with Scarborough Fair playing: each word of the current line lights up as it is sung, then the next line moves up.">

## Translation, reading and notes

For songs in a language you don't speak, lirik can show under each sung line its **translation**, **how to say it**
(respelled for an English reader, or in IPA; a non-Latin script gets its romanization) and, where a translation loses
something, a **note**: an idiom, a name, a reference. The info card also says what the song is about, who made it and whether it covers
another. One small translate button next to the lyric sizes turns each on, remembered per screen: on the player, the public
page and the YouTube panel they show small under every line (on the video, the translation as a second line), on the car's
screen one of them under the line sung now. The car's screen and the phone's stage have the button too, there a single tap
for the translation; the phone app, its stage and the car share one choice. With all of them off, nothing changes. The **Translations** page keeps every
song translated so far, by language, to read whole: each line with how to say it, its translation and its note.

They come from a language model you choose, through any OpenAI-compatible endpoint: a hosted one, or your own through
Ollama or LM Studio. One call per song makes everything for every line, the first time a screen asks for that song, and it
is kept for good: playing it again, on any player, costs nothing. Without a model set up the button does not show, and
extras given by hand or by an agent (`set_extras`) still do.

```sh
lirik serve --extras-url https://api.openai.com/v1 --extras-model "$MODEL" --extras-key "$OPENAI_API_KEY"
lirik serve --extras-url http://localhost:11434/v1 --extras-model qwen3:30b   # Ollama on this machine
```

**Main languages.** On the Settings page, pick the languages you need no translation of. Songs in them (and their lines in
other songs) then show no translation or pronunciation by themselves, on any screen; the translate button still shows them for the one
song playing. None are set to begin with.

A small local model translates passably but is often wrong on how to say a line; a mid-size hosted model gets both right.

## A lyrics list your agents can work through

<picture>
  <img src="docs/img/list.webp" alt="The lyrics list: Slow Fireworks by Ada Lune, no lyrics; Concrete Garden by Mira Vale, wrong words, with the note Second verse is from another song; Kite Season by Juniper & Co, out of sync at 1:01, with the note The chorus comes in about a second late. Each has a Close button.">
</picture>

Flag a song from the player, the public page or the YouTube panel: no lyrics, wrong words, out of sync, with a note and the
moment. In the car, on the phone's stage, on an embed card and with `lirik flag` it is one tap, with nothing to fill in. A song that played a minute with none joins the list by itself.

lirik does not guess at fixes. An agent can make them: [`fix-lyrics/`](fix-lyrics) is a folder with all it needs, the brief, the
method and a tool that listens to the recording on your own machine. Point yours at it:

```console
$ cd fix-lyrics
$ claude "work through the lyrics list"
```

It finds the real words, times every line to the recording you played, checks each against where it is sung, and gives them
to lirik, which closes the entry. [How it works](fix-lyrics/README.md).

Anything else can give lyrics too: you by hand, a script over the [API](docs/API.md#lyrics), or any agent over MCP:

```sh
claude mcp add --transport http lirik https://lirik.example.com/mcp --header "Authorization: Bearer $LIRIK_TOKEN"
```

Its tools: `now_playing`, `lyrics_list`, `get_lyrics`, `set_lyrics`, `flag_lyrics`, `resolve_lyrics`, `make_extras`,
`set_extras`, `history`.

## History

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/img/history-dark.webp">
  <img src="docs/img/history-light.webp" alt="History for the last 7 days: 5 h 54 min listened, 118 plays, 5 artists; top songs with covers and play counts, top artists with time listened, and every play by day with the time and the device.">
</picture>

Every track any player played, from its first second to the next song: where, on what, how long it really played, how far
it got, its pauses and seeks. Top songs and artists by time listened. Nothing expires; `lirik backup FILE` writes a
consistent copy of the database, and the API hands the plays to anything that wants them.

The years before lirik come from YouTube: export your watch history with [Google Takeout](https://takeout.google.com)
(YouTube and YouTube Music, history, JSON) and bring its songs in.

```sh
lirik import youtube --history watch-history.json --songs identified.jsonl --since 2020-01-01
```

lirik decides which videos are songs the way it does for what plays now. `--songs` is a file of `lirik identify` output to
reuse; videos not in it are looked up when they were played twice or more or on YouTube Music (four at a time), and what is
found is added to the file. `--offline` looks nothing up, `--dry-run` saves nothing. The plays land under a YouTube history
source. Takeout keeps when a video started but not how long it played, so a play counts as listened to the end, or until
the next video started if that came sooner. Running it again adds only what is new, and a video a live player already
logged within two minutes of the same start is not added twice.

## Install

Try it with the demo player, nothing else needed:

```sh
git clone https://github.com/zcag/lirik && cd lirik && make build
./bin/lirik token me      # prints a token to sign in with
./bin/lirik serve         # open http://localhost:8740, Sources, Connect a player, Demo player
```

Building needs Go 1.27 and Node 22: `make build` puts the web app inside the binary. `make android` builds the Android
app (JDK 17 and the Android SDK, signed with your own key in `~/.config/lirik/android`), and `make android-publish` has the
lirik on this machine [offer it to your phones](#updates-of-the-android-app). The Chrome extension loads unpacked from
[`extension/`](extension).

```sh
lirik serve --addr :8740 --data ~/.local/share/lirik --public-url https://lirik.example.com
```

| Flag | Environment | |
|---|---|---|
| `--addr` | `LIRIK_ADDR` | where to listen, `:8740` by default |
| `--data` | `LIRIK_DATA` | the database and its key, `~/.local/share/lirik` by default |
| `--public-url` | `LIRIK_PUBLIC_URL` | lirik's address as your browser reaches it; Spotify's sign-in comes back there |
| `--trust` | `LIRIK_TRUST` | networks that count as you without a token (your home network, a tailnet), comma-separated CIDRs |
| `--proxies` | `LIRIK_PROXIES` | reverse proxies whose `X-Forwarded-For` lirik believes |
| `--embed-origins` | `LIRIK_EMBED_ORIGINS` | origins whose pages may frame the [embed card](docs/API.md#embedding), comma-separated (`https://home.example.com`); any page may without |
| `--extras-url` | `LIRIK_EXTRAS_URL` | an OpenAI-compatible endpoint (up to `/v1`) for [translations and readings](#translation-reading-and-notes); off without one |
| `--extras-model` | `LIRIK_EXTRAS_MODEL` | the model it runs |
| `--extras-key` | `LIRIK_EXTRAS_KEY` | its API key, when it needs one |
| `--extras-lang` | `LIRIK_EXTRAS_LANG` | what lyrics are translated into, `en` by default |
| `--pprof` | `LIRIK_PPROF` | where to serve Go's profiles (`net/http/pprof`), such as `127.0.0.1:6060`; off without one |

Everything but the public page and the report hooks needs a token (`lirik token NAME`, or under Settings). Put lirik
behind a reverse proxy with TLS before you let it out of your network, and expose only `/nowplaying` if the public page is
all the world should see.

## API

Every screen above is built on the same API, so anything you write gets what they get. The reference is
[docs/API.md](docs/API.md).

```sh
curl -H "Authorization: Bearer $TOKEN" https://lirik.example.com/api/v1/player          # what plays, everywhere
curl -N -H "Authorization: Bearer $TOKEN" https://lirik.example.com/api/v1/player/live  # the same, live, as server-sent events
curl -H "Authorization: Bearer $TOKEN" -X POST https://lirik.example.com/api/v1/player/control \
  -d '{"session": "3:desk", "op": "next"}'                                               # skip, on whichever player that is
```

Also: lyrics for any song, giving lyrics, the lyrics list, history and top songs, sources, the report hook for your own
players, and `/mcp` for agents.

## Credits

lirik began as a Spotify lyrics TUI in Rust, inspired by [sptlrx](https://github.com/raitonoberu/sptlrx); that version lives
on the [`rust`](https://github.com/zcag/lirik/tree/rust) branch. YouTube title parsing follows
[Web Scrobbler](https://github.com/web-scrobbler/web-scrobbler). Lyrics come from [LRCLIB](https://lrclib.net), a free,
open lyrics database: if lirik shows you lyrics it had to find elsewhere, consider giving them back there.

The demo's covers are Van Gogh's *The Starry Night* and Monet's *Impression, Sunrise* (public domain). Its songs and the
lyrics in these screenshots are traditional.

Licensed under the [AGPL-3.0](LICENSE).
