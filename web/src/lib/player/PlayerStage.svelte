<script lang="ts">
  import { onDestroy, onMount, type Snippet } from 'svelte'
  import type { FlagLyrics, MakeExtras } from '../api'
  import { askExtras } from '../extras.svelte'
  import LyricsExtras from './LyricsExtras.svelte'
  import type { ArtColors } from '../artcolor'
  import Icon from '../common/Icon.svelte'
  import Backdrop from './Backdrop.svelte'
  import Bars from './Bars.svelte'
  import Lyrics from './Lyrics.svelte'
  import LyricsFlag from './LyricsFlag.svelte'
  import Deck from './Deck.svelte'
  import SongInfo from './SongInfo.svelte'
  import { artists, canDo, control, current, lyricsFit, player, positionOf, ticking, togglePlay } from '../player.svelte'
  import { load, save } from '../local'
  const native = (window as { lirikNative?: { keepAwake?: (on: boolean) => void; openStage?: () => void } }).lirikNative

  // back is the way out (absent on the public page), actions more buttons
  // at the end of the header, empty what shows when nothing plays, flag how
  // to flag the lyrics (absent where that is not allowed), make how to ask
  // for their translation, reading and story.
  let { back, actions, empty, flag, make }: { back?: { href: string; go: () => void }; actions?: Snippet; empty: Snippet; flag?: FlagLyrics; make?: MakeExtras } =
    $props()

  const s = $derived(current())
  let colors = $state<ArtColors>()
  let pos = $state(0)
  let view = $state<'lyrics' | 'cover'>('lyrics')
  let focus = $state(load('player.focus', false))
  let car = $state(load('player.car', false))
  function toggleCar() {
    car = !car
    save('player.car', car || undefined)
  }
  let scale = $state(load('player.lyricScale', 1))
  const SCALES = [0.8, 0.9, 1, 1.15, 1.3, 1.5, 1.75]
  function resize(step: number) {
    const i = SCALES.indexOf(scale)
    scale = SCALES[Math.max(0, Math.min(SCALES.length - 1, (i < 0 ? 2 : i) + step))]
    save('player.lyricScale', scale === 1 ? undefined : scale)
  }
  function toggleFocus() {
    focus = !focus
    save('player.focus', focus || undefined)
    if (focus && !document.fullscreenElement) document.documentElement.requestFullscreen?.().catch(() => {})
    else if (!focus && document.fullscreenElement) document.exitFullscreen?.().catch(() => {})
  }

  const dur = $derived(s?.track.durationMs ?? 0)
  const lyricsShown = $derived(!!s && lyricsFit(s))

  $effect(() => askExtras(s, make))

  let lock: WakeLockSentinel | undefined
  async function awake() {
    if (document.visibilityState !== 'visible') return
    lock = await navigator.wakeLock?.request('screen').catch(() => undefined)
  }
  onMount(() => {
    native?.keepAwake?.(true)
    awake()
    document.addEventListener('visibilitychange', awake)
    return () => {
      document.removeEventListener('visibilitychange', awake)
      lock?.release().catch(() => {})
      native?.keepAwake?.(false)
      if (document.fullscreenElement) document.exitFullscreen?.().catch(() => {})
    }
  })
  const stop = ticking((now) => {
    const x = current()
    pos = x ? positionOf(x, now) : 0
  })
  onDestroy(stop)

  function onkey(e: KeyboardEvent) {
    const t = e.target as HTMLElement
    if (e.key === 'Escape' && back && !e.defaultPrevented && !t.closest('input, textarea, [contenteditable]')) return void back.go()
    if (!s || e.metaKey || e.ctrlKey || e.altKey || t.closest('input, textarea, [contenteditable]')) return
    if (e.key === ' ' && canDo(s, s.playing ? 'pause' : 'play')) {
      e.preventDefault()
      togglePlay(s)
    } else if ((e.key === 'ArrowLeft' || e.key === 'ArrowRight') && canDo(s, 'seek')) {
      e.preventDefault()
      control(s, { op: 'seek', positionMs: Math.round(Math.max(0, Math.min(dur, positionOf(s) + (e.key === 'ArrowLeft' ? -10000 : 10000)))) })
    }
  }
</script>

<svelte:window onkeydown={onkey} />

{#snippet info()}
  {#if s && !['ad', 'talk', 'episode'].includes(s.track.kind ?? '')}<SongInfo {s} {make} />{/if}
{/snippet}

<div
  class="stage media"
  class:empty={!s}
  class:paused={s && !s.playing}
  class:focus={focus && lyricsShown && view === 'lyrics'}
  class:car
  class:cover={view === 'cover' || !lyricsShown}
  style="--lyric-scale: {scale};{colors ? ` --art-base: ${colors.base}; --art-tint: ${colors.accent}` : ''}"
>
  <Backdrop art={s?.art} bind:colors />

  <header class="top">
    {#if back}
      <a href={back.href} class="ctl back-btn" aria-label="Back" onclick={(e) => (e.preventDefault(), back.go())}><Icon name="down" size={20} /></a>
    {/if}
    <span class="label">Now playing</span>
    {#if player.sessions.length > 1}
      <div class="sources" role="tablist" aria-label="Players">
        {#each player.sessions as x (x.key)}
          <button role="tab" class="src" aria-selected={x.key === s?.key} onclick={() => (player.pick = x.key)}>
            {#if x.playing}<Bars playing size={12} />{/if}
            {x.player}{x.device ? ' · ' + x.device : ''}
          </button>
        {/each}
      </div>
    {/if}
    {#if s && focus && lyricsShown && view === 'lyrics'}
      <span class="mini">{s.track.title}{artists(s) ? ' · ' + artists(s) : ''}</span>
    {/if}
    {#if s && lyricsShown && view === 'lyrics'}
      <button class="ctl style" aria-pressed={car} aria-label={car ? 'Car style: on' : 'Car style: big, bold lyrics to read from a distance'} title="Car style" onclick={toggleCar}><Icon name="car" size={20} /></button>
      <div class="sizes">
        <button class="ctl" aria-label="Smaller lyrics" disabled={scale === SCALES[0]} onclick={() => resize(-1)}><span class="aa small">A</span></button>
        <button class="ctl" aria-label="Larger lyrics" disabled={scale === SCALES[SCALES.length - 1]} onclick={() => resize(1)}><span class="aa">A</span></button>
      </div>
      {#if make && (player.extras || s.lyrics?.extras)}<LyricsExtras {s} />{/if}
      <button class="ctl" aria-pressed={focus} aria-label={focus ? 'Show the controls' : 'Only the lyrics'} onclick={toggleFocus}><Icon name={focus ? 'shrink' : 'expand'} size={18} /></button>
    {/if}
    {#if focus && s && canDo(s, s.playing ? 'pause' : 'play') && lyricsShown && view === 'lyrics'}
      <button class="ctl" aria-label={s.playing ? 'Pause' : 'Play'} onclick={() => togglePlay(s)}><Icon name={s.playing ? 'pause' : 'play'} size={18} fill stroke={0} /></button>
    {/if}
    {#if s && flag && !['ad', 'talk'].includes(s.track.kind ?? '')}
      <LyricsFlag {s} send={flag} />
    {/if}
    {#if s && lyricsShown}
      <button class="ctl toggle" aria-pressed={view === 'lyrics'} aria-label={view === 'lyrics' ? 'Show the cover' : 'Show the lyrics'} onclick={() => (view = view === 'lyrics' ? 'cover' : 'lyrics')}>
        <Icon name={view === 'lyrics' ? 'image' : 'quote'} size={18} />
      </button>
    {/if}
    {#if s && native?.openStage}
      <button class="ctl" aria-label="Full screen stage" title="Full screen stage" onclick={() => native?.openStage?.()}><Icon name="monitor" size={18} /></button>
    {/if}
    {@render actions?.()}
  </header>

  {#if s}
    <Deck {s} {pos} {info} sides={car ? 'hidden' : true} />

    {#if lyricsShown}
      <section class="words" aria-label="Lyrics">
        <Lyrics {s} big={car} {scale} />
      </section>
    {/if}
  {:else}
    <div class="none">
      <Icon name="music" size={32} />
      <h1>Nothing is playing</h1>
      {@render empty()}
    </div>
  {/if}
</div>

<style>
  .stage {
    --fs-lyric: var(--fs-display);
    position: fixed;
    inset: var(--pal-bar-h, 0px) 0 0;
    z-index: var(--z-panel);
    display: grid;
    grid-template-columns: minmax(280px, 400px) minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
    column-gap: 64px;
    padding: calc(12px + var(--safe-t)) 48px 24px;
    overflow: hidden;
    color: var(--on-media);
    background: linear-gradient(var(--art-base, var(--media-bg)), var(--art-base, var(--media-bg))), #000;
    isolation: isolate;
    transition: background calc(var(--dur-5) * 3) var(--ease);
  }
  .top {
    grid-column: 1 / -1;
    display: flex;
    align-items: center;
    gap: 12px;
    min-height: 44px;
    margin-bottom: 8px;
  }
  .label {
    font-size: var(--fs-xs);
    font-weight: 650;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: color-mix(in oklab, var(--on-media) 60%, transparent);
  }
  .sources {
    display: flex;
    gap: 6px;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .src {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    flex: none;
    padding: 4px 12px;
    border-radius: var(--radius-pill);
    font-size: var(--fs-xs);
    font-weight: 600;
    color: color-mix(in oklab, var(--on-media) 75%, transparent);
    background: color-mix(in oklab, var(--on-media) 10%, transparent);
  }
  .src[aria-selected='true'] {
    color: var(--art-base, var(--media-bg));
    background: var(--on-media);
  }
  .style {
    margin-left: auto;
  }
  .stage .style[aria-pressed='true'] {
    color: var(--art-base, var(--media-bg));
    background: var(--on-media);
  }
  .sizes {
    display: flex;
  }
  .toggle {
    margin-left: auto;
  }
  .style ~ .toggle {
    margin-left: 0;
  }
  .words {
    max-width: 1200px;
  }
  .stage.car {
    --fs-lyric: calc(var(--fs-display) * 1.3);
    --scrim-paint: color-mix(in oklab, var(--art-base, var(--media-bg)) 82%, var(--media-bg));
    --fs-times: var(--fs);
    --pp: 84px;
    --skip: 72px;
    --fs-title: var(--fs-3xl);
    --fs-artist: var(--fs-xl);
  }
  .car :global(.deck .from),
  .car :global(.deck .aux) {
    visibility: hidden;
  }
  .aa {
    font-size: var(--fs-l);
    font-weight: 750;
    line-height: 1;
  }
  .aa.small {
    font-size: var(--fs-s);
  }
  .mini {
    min-width: 0;
    font-size: var(--fs-s);
    font-weight: 600;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    color: color-mix(in oklab, var(--on-media) 75%, transparent);
  }
  .focus .label {
    display: none;
  }
  .focus :global(.deck) {
    display: none;
  }
  .focus .words {
    grid-column: 1 / -1;
    grid-row: 2 / -1;
    width: min(1100px, 100%);
    justify-self: center;
  }
  .words {
    position: relative;
    min-height: 0;
    min-width: 0;
  }
  .cover :global(.deck) {
    grid-column: 1 / -1;
    justify-self: center;
    width: min(400px, 100%);
  }
  .cover .words {
    display: none;
  }
  .none {
    grid-column: 1 / -1;
    align-self: center;
    justify-self: center;
    display: grid;
    justify-items: center;
    gap: 8px;
    text-align: center;
    max-width: 360px;
    color: color-mix(in oklab, var(--on-media) 70%, transparent);
  }
  .none h1 {
    margin: 8px 0 0;
    font-size: var(--fs-xl);
    color: var(--on-media);
  }
  .none :global(p) {
    margin: 0;
  }
  .none :global(a) {
    margin-top: 12px;
    padding: 8px 16px;
    border-radius: var(--radius-pill);
    background: var(--on-media);
    color: var(--art-base, var(--media-bg));
    font-weight: 650;
    text-decoration: none;
  }
  @media (max-width: 1100px) {
    .stage {
      --fs-lyric: var(--fs-3xl);
      column-gap: 40px;
      padding: calc(12px + var(--safe-t)) 32px 24px;
    }
  }
  @media (max-width: 760px) {
    .label {
      display: none;
    }
    .stage.car {
      --fs-lyric: var(--fs-3xl);
      --fs-title: var(--fs-2xl);
      --fs-artist: var(--fs-l);
    }
    .stage {
      --fs-lyric: var(--fs-2xl);
      --pp: 60px;
      --deck-gap: 12px;
      --fs-title: var(--fs-xl);
      --fs-artist: var(--fs);
      grid-template-columns: minmax(0, 1fr);
      grid-template-rows: auto minmax(0, 1fr) auto;
      padding: calc(8px + var(--safe-t)) 20px calc(16px + var(--safe-b));
    }
    .stage :global(.deck) {
      grid-row: 3;
    }
    .words {
      grid-row: 2;
    }
    .stage :global(.deck .art),
    .stage :global(.deck .from),
    .stage :global(.deck .vol) {
      display: none;
    }
    .cover :global(.deck) {
      grid-row: 2 / 4;
      align-self: end;
    }
    .cover :global(.deck .art) {
      display: grid;
      margin-bottom: 16px;
    }
  }
  @media (max-width: 960px) and (max-height: 520px) and (orientation: landscape) {
    .stage.car {
      --fs-lyric: var(--fs-3xl);
      --pp: 64px;
      --skip: 56px;
      --fs-title: var(--fs-xl);
      --fs-artist: var(--fs);
    }
    .stage {
      --fs-lyric: var(--fs-2xl);
      --pp: 56px;
      --deck-gap: 8px;
      --fs-title: var(--fs-l);
      --fs-artist: var(--fs-s);
      grid-template-columns: minmax(240px, 34%) minmax(0, 1fr);
      grid-template-rows: auto minmax(0, 1fr);
      column-gap: 28px;
      padding: 4px max(20px, env(safe-area-inset-right)) 8px max(20px, env(safe-area-inset-left));
    }
    .top {
      min-height: 40px;
      margin-bottom: 0;
    }
    .stage :global(.deck) {
      grid-row: 2;
    }
    .stage :global(.deck .art),
    .stage :global(.deck .from),
    .stage :global(.deck .aux) {
      display: none;
    }
    .words {
      grid-row: 2;
    }
    .cover :global(.deck) {
      grid-column: 1 / -1;
      grid-row: 2;
      width: min(420px, 100%);
    }
  }
</style>
