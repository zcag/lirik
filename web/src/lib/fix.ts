import type { LyricsFix } from './api'

const day = (at: string) => new Date(at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })

const HEAD = { waiting: 'Flagged, waiting to be fixed', working: 'Flagged, being fixed now', fixed: 'Lyrics fixed', failed: 'Could not be fixed' }

// fixWords is how a flagged song's fix stands, in words: what, then why and when.
export function fixWords(f: LyricsFix): { head: string; more: string } {
  const more = [
    f.why?.replace(/[.\s]*$/, '').replace(/^./, (c) => c.toUpperCase()),
    f.state === 'fixed' && f.at && day(f.at),
    f.state === 'failed' && (f.retryAt ? `It will be tried again ${day(f.retryAt)}, or now if you flag it again` : 'Flag it again to have it retried'),
  ].filter(Boolean) as string[]
  return { head: HEAD[f.state], more: more.map((m) => m + (more.length > 1 ? '.' : '')).join(' ') }
}
