export type AppUpdate = { state: 'none' | 'checking' | 'loading' | 'ready' | 'failed' | 'unserved'; version?: string; notes?: string[]; why?: string }
export type NativeApp = { version: string; server: string; update: AppUpdate }

// native is the Android app around this page; an older app lacks the newer calls.
export const native = (
  globalThis as {
    lirikNative?: {
      keepAwake?: (on: boolean) => void
      openStage?: () => void
      setExtras?: (json: string) => void
      getExtras?: () => string | null
      app?: () => string
      checkUpdate?: () => void
      installUpdate?: () => void
      changeServer?: () => void
    }
  }
).lirikNative

const read = () => (native?.app ? (JSON.parse(native.app()) as NativeApp) : undefined)
export const app = $state({ now: read() })
if (native?.app) addEventListener('lirik-app', () => (app.now = read()))
