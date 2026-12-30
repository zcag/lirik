import { moved, shift } from './report.js'

/**
 * What the YouTube page shows for a tab, or null when its video is not a
 * song. While a video YouTube files under Music is being identified it shows
 * the video as it is, waiting; once known, the song. lirik's lyrics win when
 * lirik has its own for the video (given by hand, or its own lookup);
 * otherwise the extension's. The user's offset for the video (set in the
 * popup) moves either. flag is the user's open flag on the song's lyrics in
 * lirik, null without one, and fix how its fix stands. extras are what the user shows beside the
 * lyrics (translation, reading, notes), extrasOn whether lirik can make
 * them; lirik's extras and word times of the extension's own lyrics are
 * carried over to them.
 */
export function stageView({ s, r, local, offsetMs = 0, echo, lirik, overlay, looking = false, extras = {}, extrasOn = false }) {
  const fresh = echo?.trackId === s.videoId ? echo : null
  const base = { videoId: s.videoId, site: s.site, ad: Boolean(s.ad), can: s.can ?? [], offsetMs, lirik, overlay, finding: looking, flag: null, fix: null, extras, extrasOn }
  const thumb = `https://i.ytimg.com/vi/${s.videoId}/hqdefault.jpg`
  if (!r?.song) {
    if (!looking || (s.site !== 'music' && s.category !== 'Music')) return null
    return {
      ...base,
      song: { title: s.title, artists: s.author ? [s.author] : [], album: '', via: '', art: thumb },
      lyrics: null, lyricsState: 'looking', artColor: null,
    }
  }
  const fromlirik = Boolean(fresh?.lyrics && fresh.lyrics.origin !== 'player')
  let lyrics = fromlirik ? shift(fresh.lyrics, offsetMs) : withAdded(local, fresh?.lyrics)
  if (lyrics && !lyrics.instrumental && !lyrics.lines?.some(l => l.text.trim())) lyrics = null
  const { title, artists, album, via } = r.song
  return {
    ...base,
    song: { title, artists, album: album || '', via, art: r.song.art || thumb },
    lyrics: lyrics && { ...lyrics, origin: fromlirik ? lyrics.origin : 'extension' },
    lyricsState: lyrics ? 'found' : looking || fresh?.lyricsState === 'looking' ? 'looking' : 'none',
    artColor: fresh?.artColor || null,
    flag: fresh?.lyricsFlag ?? null,
    fix: fresh?.lyricsFix ?? null,
  }
}

/**
 * The extension's lyrics with what lirik adds to them: extras by a line's words, and where lirik shows the same lines, its
 * long ones cut in parts (cont) and their words timed, each line moved with the extension's own time for it.
 */
function withAdded(local, echoed) {
  if (!local || !echoed) return local
  const extras = echoed.extras && { extras: echoed.extras }
  const whole = []
  for (const l of echoed.lines) (l.cont && whole.length ? whole.at(-1) : whole[whole.push([]) - 1]).push(l)
  const same = (parts, l) => spaced(parts.map(p => p.text).join(' ')) === spaced(l.text)
  if (local.synced && whole.length === local.lines.length && local.lines.every((l, i) => same(whole[i], l)))
    return { ...local, ...extras, lines: whole.flatMap((parts, i) => parts.map(p => moved(p, local.lines[i].at - parts[0].at))) }
  if (!extras) return local
  const by = new Map(echoed.lines.map(({ at, text, words, cont, ...x }) => [text.trim(), x]))
  return { ...local, ...extras, lines: local.lines.map(l => ({ ...by.get(l.text.trim()), ...l })) }
}

const spaced = text => text.trim().split(/\s+/).join(' ')
