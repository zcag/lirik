import type { LyricLine } from './api'

// Which line is sung, how much of it, and which of its words. The YouTube
// panel (extension/stage-lines.js) and the car (Lyrics in nowstage's
// Model.kt) follow the same rules.

const LEAD = 250
const WORD_LEAD = 60
const GAP = 6000
const SWEEP_MAX = 6000

export interface Sung {
  // the line, -1 before the first
  i: number
  // nothing is sung for a while
  gap: boolean
  // how much of the line is sung, 0 to 1
  fill: number
  // how much of each of its words, when their times are known
  words?: number[]
}

const sungUntil = (l?: LyricLine) => l?.words?.at(-1)?.end

// lineStarts is when each line comes up: a moment before it is sung, but
// not while the last word of the line before still is.
export function lineStarts(lines: LyricLine[]): number[] {
  const out: number[] = []
  lines.forEach((l, i) => {
    const at = Math.min(l.at, l.words?.[0].at ?? l.at)
    const from = Math.max(at - LEAD, Math.min(sungUntil(lines[i - 1]) ?? 0, at))
    out.push(Math.max(from, out[i - 1] ?? -Infinity))
  })
  return out
}

export function sungAt(lines: LyricLine[], starts: number[], ms: number, durationMs = Infinity): Sung {
  const i = lastBefore(starts, ms)
  const pos = ms + LEAD
  if (i < 0) return { i, gap: lines[0].at > 2500, fill: 0 }
  const { at, text, words } = lines[i]
  const next = lines[i + 1]?.at ?? Math.min(at + 5000, durationMs)
  const over = words ? sungUntil(lines[i])! + 700 : at + 4500
  return {
    i,
    gap: !text.trim() || (next - at > GAP && pos > over && (!words || next - over > 2000)),
    fill: part(pos - at, Math.max(400, Math.min(next - at, SWEEP_MAX))),
    words: words?.map((w) => part(ms + WORD_LEAD - w.at, Math.max(80, w.end - w.at))),
  }
}

const part = (done: number, whole: number) => Math.max(0, Math.min(1, done / whole))

function lastBefore(starts: number[], ms: number): number {
  let lo = 0
  let hi = starts.length
  while (lo < hi) {
    const mid = (lo + hi) >> 1
    if (starts[mid] <= ms) lo = mid + 1
    else hi = mid
  }
  return lo - 1
}
