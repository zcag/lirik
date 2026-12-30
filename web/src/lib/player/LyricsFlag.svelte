<script lang="ts">
  import type { FlagLyrics, LyricsProblem, Playing } from '../api'
  import Icon from '../common/Icon.svelte'
  import { popover } from '../common/popover'
  import { fixWords } from '../fix'
  import { fmtTime, positionOf } from '../player.svelte'
  import { toast, toastError } from '../ui.svelte'

  // quick flags in one tap, with nothing to fill in; tapped again it
  // clears the flag.
  let { s, send, quick = false }: { s: Playing; send: FlagLyrics; quick?: boolean } = $props()

  const PROBLEMS: { id: LyricsProblem; label: string }[] = [
    { id: 'missing', label: 'Missing' },
    { id: 'words', label: 'Wrong words' },
    { id: 'timing', label: 'Out of sync' },
    { id: 'other', label: 'Something else' },
  ]
  const LABEL = Object.fromEntries(PROBLEMS.map((p) => [p.id, p.label])) as Record<LyricsProblem, string>

  let open = $state(false)
  let box = $state<HTMLElement>()
  let problem = $state<LyricsProblem>('missing')
  let note = $state('')
  let atMs = $state<number>()
  let mark = $state(false)
  let busy = $state(false)

  const flag = $derived(s.lyricsFlag)
  const failed = $derived(s.lyricsFix?.state === 'failed')
  const fix = $derived(s.lyricsFix && s.lyricsFix.state !== 'fixed' ? fixWords(s.lyricsFix) : undefined)
  const label = $derived(flag ? `Lyrics flagged: ${LABEL[flag.problem]}` : failed ? 'These lyrics could not be fixed. Flag them again' : 'Lyrics missing or wrong? Flag them')

  async function tap() {
    if (busy) return
    busy = true
    try {
      await send(s.key, flag ? null : { title: s.track.title, problem: s.lyrics ? 'other' : 'missing' })
    } catch (err) {
      toastError(err, "Couldn't flag the lyrics")
    } finally {
      busy = false
    }
  }

  function toggle() {
    open = !open
    if (!open) return
    problem = flag?.problem ?? (s.lyrics ? 'words' : 'missing')
    note = flag?.note ?? ''
    atMs = Math.round(positionOf(s))
    mark = flag?.atMs !== undefined
  }

  async function submit(e: SubmitEvent) {
    e.preventDefault()
    busy = true
    try {
      await send(s.key, { title: s.track.title, problem, note: note.trim() || undefined, atMs: mark ? atMs : undefined })
      open = false
      toast(flag ? 'Flag changed' : 'Flagged for an agent to fix')
    } catch (err) {
      toastError(err, "Couldn't flag the lyrics")
    } finally {
      busy = false
    }
  }

  async function clear() {
    busy = true
    try {
      await send(s.key, null)
      open = false
      toast('Flag cleared')
    } catch (err) {
      toastError(err, "Couldn't clear the flag")
    } finally {
      busy = false
    }
  }

</script>

<div class="flag" bind:this={box}>
  <button
    class="ctl"
    class:on={!!flag}
    aria-expanded={quick ? undefined : open}
    aria-pressed={quick ? !!flag : undefined}
    aria-label={label}
    title={label}
    onclick={quick ? tap : toggle}
  >
    <Icon name={failed ? 'flagOff' : 'flag'} size={18} />
  </button>
  {#if open && box}
    <form class="card" use:popover={{ anchor: box, close: () => (open = false) }} aria-label="Flag the lyrics" onsubmit={submit}>
      <p class="head">{fix?.head ?? (flag ? 'Flagged' : "What's wrong with the lyrics?")}</p>
      {#if fix?.more}<p class="why">{fix.more}</p>{/if}
      <div class="problems" role="radiogroup" aria-label="Problem">
        {#each PROBLEMS as p (p.id)}
          <button type="button" role="radio" class="chip" aria-checked={problem === p.id} onclick={() => (problem = p.id)}>{p.label}</button>
        {/each}
      </div>
      <textarea rows="2" maxlength="500" placeholder="Anything to add (optional)" aria-label="Note" bind:value={note}></textarea>
      {#if atMs !== undefined && s.track.durationMs}
        <label class="at"><input type="checkbox" bind:checked={mark} /> At {fmtTime(atMs)}</label>
      {/if}
      <div class="row">
        {#if flag || failed}
          <button type="button" class="btn" disabled={busy} onclick={clear}>Clear flag</button>
        {/if}
        <button class="btn primary" disabled={busy}>{flag ? 'Update' : failed ? 'Flag again' : 'Flag'}</button>
      </div>
      {#if flag}
        <p class="meta">Flagged {new Date(flag.at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' })}{flag.by ? ` from ${flag.by}` : ''}</p>
      {/if}
    </form>
  {/if}
</div>

<style>
  .flag {
    position: relative;
  }
  .card {
    z-index: var(--z-pop);
    overflow-y: auto;
    display: grid;
    gap: 12px;
    width: min(320px, calc(100vw - 32px));
    padding: 14px 16px;
    border-radius: var(--radius-l);
    background: color-mix(in oklab, var(--art-base, var(--media-bg)) 60%, var(--media-bg));
    border: 1px solid color-mix(in oklab, var(--on-media) 14%, transparent);
    box-shadow: var(--shadow-pop);
    backdrop-filter: blur(20px);
    color: var(--on-media);
    font-size: var(--fs-s);
    animation: rise var(--dur-3) var(--ease);
  }
  .head {
    margin: 0;
    font-weight: 650;
  }
  .why {
    margin: -8px 0 0;
    color: color-mix(in oklab, var(--on-media) 78%, transparent);
  }
  .problems {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }
  .chip {
    padding: 4px 12px;
    border-radius: var(--radius-pill);
    background: color-mix(in oklab, var(--on-media) 10%, transparent);
    color: var(--on-media);
    font-size: var(--fs-xs);
    font-weight: 600;
  }
  .chip[aria-checked='true'] {
    background: var(--on-media);
    color: var(--art-base, var(--media-bg));
  }
  textarea {
    width: 100%;
    resize: vertical;
    padding: 8px 10px;
    border-radius: var(--radius-m);
    border: 1px solid color-mix(in oklab, var(--on-media) 20%, transparent);
    background: color-mix(in oklab, var(--on-media) 6%, transparent);
    color: var(--on-media);
    font: inherit;
  }
  textarea::placeholder {
    color: color-mix(in oklab, var(--on-media) 45%, transparent);
  }
  .at {
    display: flex;
    align-items: center;
    gap: 8px;
    color: color-mix(in oklab, var(--on-media) 75%, transparent);
  }
  .row {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }
  .meta {
    margin: 0;
    font-size: var(--fs-xs);
    color: color-mix(in oklab, var(--on-media) 55%, transparent);
  }
  @keyframes rise {
    from {
      opacity: 0;
      transform: translateY(-4px);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .card {
      animation: none;
    }
  }
</style>
