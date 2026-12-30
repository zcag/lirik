import type { LyricLine, MakeExtras, Playing } from './api'
import { load, save } from './local'

export type Reading = 'off' | 'ipa' | 'respell'

// extras is what this device shows beside the lyrics, remembered here:
// nothing until it is turned on. In the Android app the choice is the phone's,
// shared with its stage and car screen, which can change it too.
const native = (globalThis as { lirikNative?: { setExtras?: (json: string) => void; getExtras?: () => string | null } }).lirikNative
const picked = () => JSON.parse(native?.getExtras?.() || 'null') as Partial<{ translation: boolean; reading: Reading; notes: boolean }> | null
export const extras = $state({
  translation: load('extras.translation', false),
  reading: load<Reading>('extras.reading', 'off'),
  notes: load('extras.notes', false),
  ...picked(),
})

export function setExtras(k: 'translation' | 'notes', on: boolean): void
export function setExtras(k: 'reading', v: Reading): void
export function setExtras(k: keyof typeof extras, v: boolean | Reading) {
  ;(extras as Record<string, unknown>)[k] = v
  save(`extras.${k}`, v === false || v === 'off' ? undefined : v)
  tellApp()
}

const tellApp = () => native?.setExtras?.(JSON.stringify(extras))
tellApp()
if (native?.getExtras) document.addEventListener('visibilitychange', () => document.hidden || Object.assign(extras, picked()))

export const extrasWanted = () => extras.translation || extras.reading !== 'off' || extras.notes

export function readingOf(l: LyricLine): string | undefined {
  return extras.reading === 'ipa' ? l.ipa : extras.reading === 'respell' ? l.respell : undefined
}

// askExtras asks lirik to make the extras of what s shows while any is on
// and they are not there, and again every AGAIN while they still are not:
// a restart loses the ones being made, and a request can fail. lirik makes
// each set of words once and keeps it.
const AGAIN = 20_000
const asked = new Map<string, number>()
export const asking = $state({ tick: 0, error: '' })
export function askExtras(s: Playing | undefined, make: MakeExtras | undefined) {
  void asking.tick
  const l = s?.lyrics
  if (!s || !make || !extrasWanted() || !l?.lines.length || l.instrumental) return
  if (l.extras && l.extras.state !== 'failed') return
  const k = `${s.key}|${s.track.title}|${l.lines.length}`
  const now = Date.now()
  if (now - (asked.get(k) ?? 0) < AGAIN) return
  asked.set(k, now)
  setTimeout(() => asking.tick++, AGAIN)
  make(s.key).then(
    () => (asking.error = ''),
    (e: unknown) => (asking.error = e instanceof Error ? e.message : String(e)),
  )
}
