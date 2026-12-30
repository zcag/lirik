import assert from 'node:assert/strict'
import { test } from 'node:test'
import { stageView } from '../stage-view.js'
import '../stage-lines.js'
import '../stage-extras.js'

const { lineStarts, sungAt } = globalThis.lirikLines

const tab = { videoId: 'v1', site: 'web', ad: false, can: ['seek'] }
const found = { song: { title: 'Song', artists: ['Band'], album: 'LP', via: 'YouTube Music', art: '' } }
const ours = { synced: true, lines: [{ at: 1000, text: 'ours' }], source: 'LRCLIB' }

test('not a song shows nothing', () => {
  assert.equal(stageView({ s: tab, r: { song: null }, local: null }), null)
  assert.equal(stageView({ s: tab, r: undefined, local: null }), null)
})

test("lirik's own lyrics win over the extension's, and the offset moves them on the page", () => {
  const echo = { id: 'tab-1', trackId: 'v1', lyricsState: 'found', artColor: '#123456', lyrics: { synced: true, lines: [{ at: 2000, text: 'given' }], origin: 'manual' } }
  const v = stageView({ s: tab, r: found, local: ours, offsetMs: 500, echo, lirik: { ok: true }, overlay: true })
  assert.equal(v.lyrics.lines[0].text, 'given')
  assert.equal(v.lyrics.lines[0].at, 2500)
  assert.equal(v.lyrics.origin, 'manual')

  assert.equal(v.artColor, '#123456')
  assert.equal(v.song.art, 'https://i.ytimg.com/vi/v1/hqdefault.jpg')
})

test("lirik echoing the extension's own lyrics shows the extension's", () => {
  const echo = { id: 'tab-1', trackId: 'v1', lyricsState: 'found', lyrics: { ...ours, origin: 'player' } }
  const v = stageView({ s: tab, r: found, local: ours, offsetMs: 0, echo, lirik: null, overlay: true })
  assert.equal(v.lyrics.origin, 'extension')

})

test("the song's flag in lirik shows, never the one for the video before", () => {
  const flag = { id: 3, problem: 'timing', at: '2026-01-01T00:00:00Z' }
  assert.deepEqual(stageView({ s: tab, r: found, local: ours, echo: { trackId: 'v1', lyricsFlag: flag } }).flag, flag)
  assert.equal(stageView({ s: tab, r: found, local: ours, echo: { trackId: "v1", lyricsFix: { state: "failed" } } }).fix.state, "failed")
  assert.equal(stageView({ s: tab, r: found, local: ours, echo: { trackId: 'v0', lyricsFlag: flag } }).flag, null)
  assert.equal(stageView({ s: tab, r: found, local: ours }).flag, null)
})

test('an echo for the video before is ignored', () => {
  const echo = { id: 'tab-1', trackId: 'v0', lyricsState: 'found', artColor: '#000000', lyrics: { synced: false, lines: [{ at: 0, text: 'old' }], origin: 'manual' } }
  const v = stageView({ s: tab, r: found, local: null, offsetMs: 0, echo, lirik: null, overlay: true })
  assert.equal(v.lyrics, null)
  assert.equal(v.lyricsState, 'none')
  assert.equal(v.artColor, null)
})

test('lyrics with no words are none, instrumental stays', () => {
  assert.equal(stageView({ s: tab, r: found, local: { synced: true, lines: [{ at: 0, text: ' ' }] } }).lyricsState, 'none')
  assert.equal(stageView({ s: tab, r: found, local: { synced: false, instrumental: true, lines: [] } }).lyricsState, 'found')
})

test('a Music video being identified shows as it is, waiting; another shows nothing', () => {
  const video = { ...tab, title: 'Some Video', author: 'Some Channel', category: 'Music' }
  const v = stageView({ s: video, r: undefined, looking: true })
  assert.equal(v.song.title, 'Some Video')
  assert.deepEqual(v.song.artists, ['Some Channel'])
  assert.equal(v.lyricsState, 'looking')
  assert.equal(v.finding, true)
  assert.equal(stageView({ s: { ...video, category: 'Gaming' }, r: undefined, looking: true }), null)
  assert.equal(stageView({ s: video, r: { song: null }, looking: false }), null)
})

test('looking again keeps what was found on show', () => {
  const v = stageView({ s: tab, r: found, local: ours, looking: true })
  assert.equal(v.lyrics.lines[0].text, 'ours')
  assert.equal(v.finding, true)
})

test('the line at a position, a moment before it is sung', () => {
  const lines = [{ at: 1000, text: 'a' }, { at: 3000, text: 'b' }, { at: 3000, text: 'c' }, { at: 9000, text: 'd' }]
  const at = ms => sungAt(lines, lineStarts(lines), ms).i
  assert.deepEqual([0, 750, 2749, 3500, 99999].map(at), [-1, 0, 0, 2, 3])
})

test('words fill as they are sung, and the last one holds its line', () => {
  const lines = [
    { at: 1000, text: 'one two', words: [{ at: 1000, end: 1500, text: 'one ' }, { at: 2000, end: 2900, text: 'two' }] },
    { at: 3000, text: 'next' },
  ]
  const starts = lineStarts(lines)
  assert.deepEqual(starts, [750, 2900])
  assert.deepEqual(sungAt(lines, starts, 1190).words, [0.5, 0])
  assert.deepEqual(sungAt(lines, starts, 1700).words, [1, 0])
  assert.equal(sungAt(lines, starts, 2850).i, 0)
  assert.equal(sungAt(lines, starts, 2950).words, undefined)
})

test("lirik's word times of the extension's own lyrics carry over, moved by the offset", () => {
  const words = [{ at: 1000, end: 1400, text: 'ours' }]
  const echo = { trackId: 'v1', lyrics: { synced: true, origin: 'player', lines: [{ at: 1000, text: 'ours', words }] } }
  const v = stageView({ s: tab, r: found, local: { ...ours, lines: [{ at: 1500, text: 'ours' }] }, echo })
  assert.deepEqual(v.lyrics.lines[0].words, [{ at: 1500, end: 1900, text: 'ours' }])
  assert.equal(v.lyrics.extras, undefined)
  const given = stageView({ s: tab, r: found, local: ours, offsetMs: 500, echo: { trackId: 'v1', lyrics: { ...echo.lyrics, origin: 'manual' } } })
  assert.equal(given.lyrics.lines[0].words[0].at, 1500)
})

test("lirik's extras of the extension's own lyrics carry over to them by their words", () => {
  const echoed = { synced: true, origin: 'player', extras: { state: 'ready', by: 'm' }, lines: [{ at: 1000, text: 'ours', translation: 'mine', ipa: 'aʊɚz' }] }
  const echo = { id: 'tab-1', trackId: 'v1', lyricsState: 'found', lyrics: echoed }
  const v = stageView({ s: tab, r: found, local: ours, offsetMs: 0, echo, lirik: null, overlay: true, extras: { translation: true }, extrasOn: true })
  assert.equal(v.lyrics.origin, 'extension')
  assert.equal(v.lyrics.extras.state, 'ready')
  assert.equal(v.lyrics.lines[0].translation, 'mine')
  assert.equal(v.lyrics.lines[0].at, 1000)
  assert.deepEqual(v.extras, { translation: true })
  assert.equal(v.extrasOn, true)
})

test("a long line lirik cut in parts shows so, moved to the extension's own time for it", () => {
  const local = { ...ours, lines: [{ at: 1500, text: 'one half, and the other' }, { at: 9000, text: 'next' }] }
  const lines = [{ at: 1000, text: 'one half,' }, { at: 3000, text: 'and the other', cont: true, words: [{ at: 3000, end: 3400, text: 'and the other' }] }, { at: 9000, text: 'next' }]
  const v = stageView({ s: tab, r: found, local, echo: { trackId: 'v1', lyrics: { synced: true, origin: 'player', lines } } })
  assert.deepEqual(v.lyrics.lines.map(l => [l.at, l.text]), [[1500, 'one half,'], [3500, 'and the other'], [9000, 'next']])
  assert.equal(v.lyrics.lines[1].words[0].at, 3500)
})

test('a video in a main language shows its translation only when asked for by hand', () => {
  const { translationOn, turned, subsOf } = globalThis.lirikExtras
  const line = { text: 'l', translation: 't', respell: 'r', main: true }
  const v = { videoId: 'v1', extras: { translation: true, reading: 'respell' }, lyrics: { extras: { state: 'ready', main: true }, lines: [line] } }
  assert.equal(translationOn(v), false)
  assert.deepEqual(subsOf(v, line), {})
  assert.equal(subsOf(v, { ...line, main: undefined }).translation, 't')
  const on = { ...v, extras: { ...v.extras, ...turned(v, true) } }
  assert.equal(translationOn(on), true)
  assert.deepEqual(subsOf(on, line), { translation: 't', reading: 'r' })
  assert.equal(translationOn({ ...on, videoId: 'v2' }), false)
  const off = turned(on, false)
  assert.deepEqual(off, { asked: '' })
  assert.deepEqual(turned({ ...v, lyrics: null }, false), { translation: false, asked: '' })
})
