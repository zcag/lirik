import type { LyricLine, MakeExtras, Playing } from './api'
import { load, save } from './local'

export type Reading = 'off' | 'ipa' | 'respell'

// extras is what this device shows beside the lyrics, remembered here:
// nothing until it is turned on. A song in one of the owner's main languages
// shows no translation or reading by itself: asked is the last song they were
// turned on for by hand. In the Android app the choice is the phone's, shared
// with its stage and car screen, which can change it too.
const native = (globalThis as { lirikNative?: { setExtras?: (json: string) => void; getExtras?: () => string | null } }).lirikNative
const picked = () => JSON.parse(native?.getExtras?.() || 'null') as Partial<{ translation: boolean; reading: Reading; notes: boolean; asked: string }> | null
export const extras = $state({
  translation: load('extras.translation', false),
  reading: load<Reading>('extras.reading', 'off'),
  notes: load('extras.notes', false),
  asked: load('extras.asked', ''),
  ...picked(),
})

function setExtras(k: 'translation' | 'notes', on: boolean): void
function setExtras(k: 'asked', song: string): void
function setExtras(k: 'reading', v: Reading): void
function setExtras(k: keyof typeof extras, v: boolean | string) {
  ;(extras as Record<string, unknown>)[k] = v
  save(`extras.${k}`, v === false || v === 'off' || v === '' ? undefined : v)
  tellApp()
}

const tellApp = () => native?.setExtras?.(JSON.stringify(extras))
tellApp()
if (native?.getExtras) document.addEventListener('visibilitychange', () => document.hidden || Object.assign(extras, picked()))

export { setExtras }

const songOf = (s: Playing) => `${s.track.title}|${(s.track.artists ?? []).join(', ')}`
const asked = (s: Playing) => extras.asked === songOf(s)
const main = (s: Playing) => !!s.lyrics?.extras?.main

// translationOn says whether s shows its translation, as its button does;
// turning it on for a song in a main language is for that song alone.
export const translationOn = (s: Playing) => asked(s) || (extras.translation && !main(s))
export function turnTranslation(s: Playing, on: boolean) {
  if (!main(s)) setExtras('translation', on)
  setExtras('asked', on ? songOf(s) : '')
}

const anyWanted = (s: Playing) => extras.translation || asked(s) || extras.reading !== 'off' || extras.notes
export const extrasOn = (s: Playing) => translationOn(s) || (extras.reading !== 'off' && !main(s)) || extras.notes

// subsOf is what l shows under it: its reading and its translation.
export function subsOf(s: Playing, l: LyricLine): { reading?: string; translation?: string } {
  if (l.main && !asked(s)) return {}
  return {
    reading: extras.reading === 'ipa' ? l.ipa : extras.reading === 'respell' ? l.respell : undefined,
    translation: extras.translation || asked(s) ? l.translation : undefined,
  }
}

// askExtras asks lirik to make the extras of what s shows while any is on
// and they are not there, and again every AGAIN while they still are not:
// a restart loses the ones being made, and a request can fail. lirik makes
// each set of words once and keeps it. wanted asks with none of them on, for
// the song's story.
const AGAIN = 20_000
const askedAt = new Map<string, number>()
export const asking = $state({ tick: 0, error: '' })
export function askExtras(s: Playing | undefined, make: MakeExtras | undefined, wanted = false) {
  void asking.tick
  const l = s?.lyrics
  if (!s || !make || !(wanted || anyWanted(s)) || !l?.lines.length || l.instrumental) return
  if (l.extras && l.extras.state !== 'failed') return
  const k = `${s.key}|${s.track.title}|${l.lines.length}`
  const now = Date.now()
  if (now - (askedAt.get(k) ?? 0) < AGAIN) return
  askedAt.set(k, now)
  setTimeout(() => asking.tick++, AGAIN)
  make(s.key).then(
    () => (asking.error = ''),
    (e: unknown) => (asking.error = e instanceof Error ? e.message : String(e)),
  )
}
