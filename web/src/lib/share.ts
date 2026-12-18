import { NOW_PLAYING, type PlayerPage, type PlayerView } from './api'

// shareQuery is the keys unlocking gave, as the public endpoints take them.
export const shareQuery = (k: string, c: string) => new URLSearchParams(Object.entries({ k, c }).filter(([, v]) => v)).toString()

// withKey makes the art addresses carry the keys, since an image is
// fetched without the page's script.
export const withKey = (v: PlayerView, q: string): PlayerView => (q ? { ...v, sessions: v.sessions.map((s) => (s.art ? { ...s, art: `${s.art}?${q}` } : s)) } : v)

// The stream pings every 25 s; one quiet for longer died without a word
// (a sleep, a network change), so it is opened again.
const QUIET = 60_000

// followShare keeps onPage told what the public page shows, until the
// returned stop is called or the share locks (a passcode is needed then).
export function followShare(k: string, c: string, onPage: (p: PlayerPage, q: string) => void): () => void {
  const q = shareQuery(k, c)
  let es: EventSource | undefined
  let heard = 0
  let done = false
  const open = () => {
    es?.close()
    if (done) return
    heard = Date.now()
    es = new EventSource(`${NOW_PLAYING}/live${q ? `?${q}` : ''}`)
    es.addEventListener('ping', () => (heard = Date.now()))
    es.onopen = () => (heard = Date.now())
    es.onmessage = (e) => {
      heard = Date.now()
      let p: PlayerPage
      try {
        p = JSON.parse(e.data)
      } catch {
        return
      }
      onPage(p, q)
      if (p.state === 'locked') stop()
    }
  }
  const stale = () => es && es.readyState !== EventSource.CLOSED && Date.now() - heard > QUIET
  const watch = setInterval(() => stale() && open(), 15_000)
  const visible = () => document.visibilityState === 'visible' && (stale() || es?.readyState === EventSource.CLOSED) && open()
  document.addEventListener('visibilitychange', visible)
  function stop() {
    done = true
    clearInterval(watch)
    document.removeEventListener('visibilitychange', visible)
    es?.close()
  }
  open()
  return stop
}
