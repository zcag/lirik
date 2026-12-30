<div align="center">

# Fix lyrics

**Flag a song whose lyrics are missing, wrong or out of time. Point your agent here. It fixes the list, word by word if you like.**

</div>

lirik finds lyrics by itself for most songs. The rest are the ones nobody has timed: a cover, a live video, a medley, a
remix, an artist with forty listeners. For those lirik keeps a [list](../README.md#a-lyrics-list-your-agents-can-work-through),
and this folder is everything an agent needs to work through it: the brief, the method, and one tool that does the
listening and the timing on your own machine.

```console
$ cd fix-lyrics
$ claude "work through the lyrics list"
```

Or one song: `claude "fix the lyrics of what is playing"`. Any agent that can run commands will do: tell it to read
[AGENTS.md](AGENTS.md), which has everything it needs to know.

## Set up

1. **Install** [uv](https://docs.astral.sh/uv/getting-started/installation/) and [ffmpeg](https://ffmpeg.org/download.html). Everything
   else is fetched the first time it is needed, Whisper's model (1.6 GB) included.
2. **Make a token** where lirik runs, and tell the tool where that is:

   ```sh
   lirik token fix-lyrics
   export LIRIK_URL=https://lirik.example.com LIRIK_TOKEN=lirik_...
   ```

   If the [`lirik` command](../README.md#in-your-terminal) already works on this machine, skip this: the tool reads the same file.
3. **Check:** `./lyrics doctor`

   ```console
   $ ./lyrics doctor
   ok  uv
   ok  ffmpeg
   ok  ffprobe
   ok  yt-dlp
   ok  lirik at https://lirik.example.com, 3 on the list
   ok  Whisper: large-v3-turbo on this machine (downloaded the first time)
   ```

## What happens to a song

```mermaid
flowchart LR
  list[An entry on<br/>the list] --> which[Which song is it?<br/><i>title, description</i>]
  which --> words[Real words<br/><i>LRCLIB, captions, the web</i>]
  which --> sound[The recording<br/><i>that you played</i>]
  sound --> hear[What is heard,<br/>word by word<br/><i>Whisper</i>]
  words --> align{{align}}
  hear --> align
  align --> check{{check}}
  check -- a line is off --> align
  check -- fits --> set[lirik shows it<br/>everywhere]
```

**The words are never made up.** Neither the agent's memory nor the speech recognition writes a line: words come from a
source, and every song's credit links to it. What Whisper hears is only used to find *when* each line is sung, and it can
mishear half of it and still get that right, because known words are matched against heard ones by how they look and sound.

**They are timed to the recording you played,** not to the album. That is the point: a live take has its own tempo, its own
intro and its own number of choruses.

**The result is checked before you see it.** `check` compares every line's stamp with where its words are heard:

```console
$ ./lyrics check work/7/rec.wav work/7/song.lrc
language: en (from the lyrics; --lang to say otherwise)
   5.12  +0.0s 100%       Are you going to Scarborough …
  15.56  +0.0s 100%       Parsley, sage, rosemary and thyme
  26.34  +0.0s 100%       Remember me to one who …
  ...
  95.46  -0.0s  80%       Parsley, sage, rosemary and thyme
 101.14          0% LOW   (Parsley, sage, rosemary and thyme)
 106.00  +0.0s  86%       Between the saltwater and the …

18 lines: 0 SLIP (over 0.7 s from where their words are heard), 1 LOW (under 40% of their words heard)
```

`SLIP` is a line more than 0.7 s from where it is sung. `LOW` is one whose words were mostly not heard: misheard, or not
sung at all in this version. The agent has to fix or explain each one, then reports what it did, song by song. From a real run, a cover of a folk song with a choir echoing it:

> **Uncertain:** the two echo lines in brackets. 1:32 is only partly heard. 1:41 is the LOW: its words were never heard
> under the held "thyme", so it rests on the LRCLIB record alone.

## Word by word

<img src="../docs/img/words.webp" alt="The player with Scarborough Fair playing: each word of the current line lights up as it is sung, then the next line moves up.">

Once a song's lines are right, one more command lights it up word by word, on every screen:

```sh
./lyrics words --entry 12 rec.wav
```

The words are already known, so nothing is recognised here: an alignment model
([MMS](https://docs.pytorch.org/audio/2.8/tutorials/forced_alignment_for_multilingual_data_tutorial.html), one for every language)
finds where each one's letters are sung, inside the times its line already has. It does that twice, on the separated voice and
on the full recording, and **a line gets its words only when both agree on every one** within 0.3 s. The rest keep lirik's even
sweep, so a song never looks worse for it.

On the 79 songs of [JamendoLyrics](https://github.com/f90/jamendolyrics), whose words people timed by hand (English, French, German
and Spanish):

| | |
|---|---|
| Lines that get their words | 78% |
| Typical error of a word | 35 ms |
| Words within 0.2 s | 99% |
| Songs refused when given another song's recording | 866 of 869 |

Tell the agent "and time the words too", or run it yourself on any song lirik shows timed lines for. The model's weights are
licensed for non-commercial use (CC-BY-NC 4.0).

Thanks to [@tuncersahinci](https://github.com/tuncersahinci) for the word syncing.

## Without an agent

The tool is an ordinary command. A song by hand:

```sh
./lyrics list                                              # 12  missing  Scarborough Fair  ...  https://youtu.be/...
./lyrics search scarborough fair                           # LRCLIB's records, with their lengths
./lyrics get 123 --plain > words.txt
./lyrics audio https://youtu.be/... rec.wav
./lyrics align rec.wav words.txt > song.lrc
./lyrics check rec.wav song.lrc
./lyrics set --entry 12 song.lrc --source LRCLIB --url https://lrclib.net/api/get/123
```

| | |
|---|---|
| `list` `now` `show` `set` `clear` `resolve` | lirik: the list, what plays, the lyrics a song has, giving and dropping them |
| `search` `get` | LRCLIB |
| `captions` | the captions a person made for a YouTube video, already timed |
| `find` `info` `audio` | a song's videos, a video's title and description, its sound |
| `hear` `voice` | what Whisper hears and when; when anybody sings at all |
| `align` `check` | time the lines, then judge every one |
| `fit` | the words, their order and their times in one go: which of LRCLIB's records the recording sings, or why none |
| `words` | when each word is sung |

`./lyrics` prints them all with their options. It has no dependencies of its own: uv fetches the models' libraries when a
command needs them.

## Good to know

- **Speed.** Whisper reads the song once, then again only where lines were not heard, cut differently, because it goes deaf in
  different places each time. A four minute song takes about a minute on a recent Mac, and can take 15 or more on an older
  computer without a GPU: there, use `WHISPER_MODEL=small` or a server (below). Everything heard is kept in `~/.cache/lirik-fix-lyrics`, so checking again is instant.
  One model runs at a time, on half the processor (`OMP_NUM_THREADS` changes that).
- **A faster Whisper.** `WHISPER_URL=http://your-server:8000/v1` uses any server with OpenAI's transcription API that gives
  word times, with `WHISPER_KEY` and `WHISPER_MODEL` when it wants them. `WHISPER_MODEL=small` is quicker on this machine and
  hears less.
- **Languages.** The language is read off the lyrics, two of them for a song that mixes two. `--lang` overrides.
- **What it cannot do.** Lyrics published nowhere stay missing; the entry is closed saying so. Choirs, chants
  and heavily processed voices are often not heard, and those lines are placed by reasoning rather than by ear: the
  [hard cases](guide/hard-cases.md) say how, and the agent's report says which.
- **YouTube says "not a bot".** It does after many downloads in a row. The agent leaves those songs open; run it again
  later. If it keeps happening, yt-dlp's own config file can hold
  [your browser's cookies](https://github.com/yt-dlp/yt-dlp/wiki/FAQ#how-do-i-pass-cookies-to-yt-dlp).
- **What leaves your machine.** Searches go to LRCLIB and the web, the recording comes through yt-dlp from the link you played, and
  your agent sees the words. The sound stays here unless you set `WHISPER_URL`.
- **Permissions.** In Claude Code, `.claude/settings.json` here lets the agent run `./lyrics`, search the web and write in
  `work/` without asking, once you have trusted the folder (it asks the first time you start `claude` in it; `claude -p`
  does not, and refuses everything until then). Reading a web page still asks.
- **Lyrics belong to their authors.** This gives them to your own lirik. If words you timed are missing from
  [LRCLIB](https://lrclib.net), consider adding them there, so the next person needs none of this.

## In this folder

| | |
|---|---|
| [`AGENTS.md`](AGENTS.md) | the brief: rules, the steps for one song, many songs, the report |
| [`guide/hard-cases.md`](guide/hard-cases.md) | what goes wrong on real recordings and what settles it |
| [`lyrics`](lyrics) | the tool |
| [`wordtime.py`](wordtime.py) | the word aligner behind `./lyrics words` |
| [`tests/`](tests) | `python3 -m unittest discover fix-lyrics/tests` |
| `work/` | a folder per song while it is being done (not in git) |

Found a case the guide does not have? A pull request with the song's problem and what settled it helps every agent after yours.
