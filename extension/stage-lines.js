// The same rules as lirik's player (web/src/lib/sung.ts): which line is
// sung, how much of it, and which of its words.
{
  const LEAD = 250
  const WORD_LEAD = 60
  const GAP = 6000
  const SWEEP_MAX = 6000

  const part = (done, whole) => Math.max(0, Math.min(1, done / whole))
  const sungUntil = l => l?.words?.at(-1)?.end

  /** When each line comes up: a moment before it is sung, but not while the last word of the line before still is. */
  function lineStarts(lines) {
    const out = []
    lines.forEach((l, i) => {
      const at = Math.min(l.at, l.words?.[0].at ?? l.at)
      const from = Math.max(at - LEAD, Math.min(sungUntil(lines[i - 1]) ?? 0, at))
      out.push(Math.max(from, out[i - 1] ?? -Infinity))
    })
    return out
  }

  /** The line sung at ms (-1 before the first), whether nothing is sung for a while, and how much of it and its words is sung. */
  function sungAt(lines, starts, ms) {
    const i = lastBefore(starts, ms)
    const pos = ms + LEAD
    if (i < 0) return { i, gap: lines[0].at > 2500, fill: 0 }
    const { at, text, words } = lines[i]
    const next = lines[i + 1]?.at ?? at + 5000
    const over = words ? sungUntil(lines[i]) + 700 : at + 4500
    return {
      i,
      gap: !text.trim() || (next - at > GAP && pos > over && (!words || next - over > 2000)),
      fill: part(pos - at, Math.max(400, Math.min(next - at, SWEEP_MAX))),
      words: words?.map(w => part(ms + WORD_LEAD - w.at, Math.max(80, w.end - w.at))),
    }
  }

  function lastBefore(starts, ms) {
    let lo = 0
    let hi = starts.length
    while (lo < hi) {
      const mid = (lo + hi) >> 1
      if (starts[mid] <= ms) lo = mid + 1
      else hi = mid
    }
    return lo - 1
  }

  globalThis.lirikLines = { lineStarts, sungAt }
}
