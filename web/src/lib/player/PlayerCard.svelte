<script lang="ts">
  import { onDestroy } from 'svelte'
  import type { FlagLyrics, MakeExtras } from '../api'
  import type { ArtColors } from '../artcolor'
  import Icon from '../common/Icon.svelte'
  import { artists, canDo, current, deviceIcon, lyricsFit, player, positionOf, ticking } from '../player.svelte'
  import Backdrop from './Backdrop.svelte'
  import Bars from './Bars.svelte'
  import Deck from './Deck.svelte'
  import Lyrics from './Lyrics.svelte'
  import LyricsFlag from './LyricsFlag.svelte'
  import SongInfo from './SongInfo.svelte'
  import SongInfoCard from './SongInfoCard.svelte'
  import Scrub from './Scrub.svelte'
  import Transport from './Transport.svelte'

  // The player as a card for a column on another page: the song, its lines
  // around the one sung now, and play, pause and skip. open is where the
  // cover and title lead (the full player); surface is what it is painted
  // on: its cover dark or light, or nothing (the page around it shows).
  // large is the full player's deck with the lyrics under it, for a tall
  // column. flag is how to flag the lyrics, absent where that is not
  // allowed: in one tap, since a card has no room for the form. make asks for
  // the song's story, shown in the info card: in place of the lyrics when
  // compact, since the frame has no room over them.
  let { open, flag, make, surface = 'dark', size = 'compact' }: { open: string; flag?: FlagLyrics; make?: MakeExtras; surface?: 'dark' | 'light' | 'none'; size?: 'compact' | 'large' } = $props()

  const s = $derived(current())
  const song = $derived(!!s && !['ad', 'talk', 'episode'].includes(s.track.kind ?? ''))
  let colors = $state<ArtColors>()
  let pos = $state(0)
  let info = $state(false)
  const stop = ticking((now) => {
    const x = current()
    pos = x ? positionOf(x, now) : 0
  })
  onDestroy(stop)

  const paint = $derived(
    !colors || surface === 'none' ? '' : surface === 'light' ? `--art-base: ${colors.paleBase}; --art-tint: ${colors.deepAccent}` : `--art-base: ${colors.base}; --art-tint: ${colors.accent}`,
  )
  const transport = $derived(!!s && (['play', 'pause', 'next', 'previous'] as const).some((op) => canDo(s, op)))

  function nextPlayer() {
    const i = player.sessions.findIndex((x) => x.key === s?.key)
    player.pick = player.sessions[(i + 1) % player.sessions.length].key
  }
</script>

{#snippet flagIt()}
  {#if s && flag && !['ad', 'talk'].includes(s.track.kind ?? '')}<LyricsFlag {s} send={flag} quick />{/if}
{/snippet}

{#snippet about()}
  {#if s && song}<SongInfo {s} {make} />{/if}
{/snippet}

<article class="card media on-{surface} {size}" class:paused={s && !s.playing} style={paint} aria-label="Now playing">
  {#if surface !== 'none'}<Backdrop art={s?.art} bind:colors />{/if}
  {#if s && size === 'large'}
    <Deck {s} {pos} {open} info={about} tail={flagIt} />
    {#if lyricsFit(s)}
      <section class="words" aria-label="Lyrics"><Lyrics {s} /></section>
    {/if}
  {:else if s}
    <header class="head">
      <a class="art" href={open} target="_blank" rel="noopener" tabindex="-1" aria-hidden="true">
        {#if s.art}<img src={s.art} alt="" />{:else}<Icon name="music" size={22} />{/if}
      </a>
      <div class="meta">
        <a class="title" href={open} target="_blank" rel="noopener" title="Open in lirik">{s.track.title}</a>
        {#if artists(s)}<p class="artist">{artists(s)}</p>{/if}
        {#if player.sessions.length > 1}
          <button class="device" title="Show another player" onclick={nextPlayer}>
            {#if s.playing}<Bars playing size={10} />{:else}<Icon name={deviceIcon(s)} size={13} />{/if}
            <span>{s.device || s.player}</span>
            <span class="more">+{player.sessions.length - 1}</span>
          </button>
        {:else}
          <p class="device" title={s.player}>
            {#if s.playing}<Bars playing size={10} />{:else}<Icon name={deviceIcon(s)} size={13} />{/if}
            <span>{s.device || s.player}</span>
          </p>
        {/if}
      </div>
      <div class="tail">
        {#if song}<SongInfo {s} shown={info} onopen={() => (info = !info)} />{/if}
        {@render flagIt()}
      </div>
    </header>

    {#if info && song}
      <SongInfoCard {s} {make} />
    {:else}
      <section class="words" aria-label="Lyrics"><Lyrics {s} compact /></section>
    {/if}

    <div class="foot">
      {#if s.track.durationMs}
        <Scrub {s} {pos}>{#if transport}<Transport {s} sides={false} />{/if}</Scrub>
      {:else if transport}
        <Transport {s} sides={false} />
      {/if}
    </div>
  {:else}
    <p class="idle"><Icon name="music" size={16} /> Nothing is playing</p>
  {/if}
</article>

<style>
  .card {
    --fs-lyric: 1.125rem;
    --pp: 44px;
    --skip: 38px;
    --backdrop-blur: 48px;
    --controls-justify: center;
    --controls-gap: 10px;
    position: relative;
    isolation: isolate;
    overflow: hidden;
    display: grid;
    gap: 12px;
    padding: 14px 16px 10px;
    border-radius: var(--radius-l);
    color: var(--on-media);
    background: linear-gradient(var(--art-base, var(--media-bg)), var(--art-base, var(--media-bg))), #000;
    transition: background calc(var(--dur-5) * 3) var(--ease);
  }
  .card.large {
    --fs-lyric: clamp(1.5rem, 5.2vw, 2.1rem);
    --pp: 64px;
    --skip: 52px;
    --art-size: 100%;
    --fs-title: clamp(1.4rem, 4.4vw, 1.9rem);
    --fs-artist: var(--fs-l);
    --controls-justify: space-between;
    --controls-gap: 0;
    --backdrop-blur: 64px;
    gap: 24px;
    padding: 20px 20px 16px;
  }
  .large .words {
    height: 21rem;
  }
  .large .words:has(:global(.state)) {
    height: 7rem;
  }
  .card.on-light {
    --on-media: var(--ink);
    --media-bg: var(--panel);
    --backdrop-light: 1.08;
    --backdrop-opacity: 0.55;
    background: var(--art-base, var(--panel));
  }
  .card.on-none {
    --on-media: var(--ink);
    --media-bg: var(--panel);
    padding: 4px 2px 10px;
    border-radius: 0;
    background: none;
  }
  .head {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }
  .art {
    flex: none;
    display: grid;
    place-items: center;
    width: 60px;
    height: 60px;
    border-radius: var(--radius);
    overflow: hidden;
    color: color-mix(in oklab, var(--on-media) 60%, transparent);
    background: color-mix(in oklab, var(--on-media) 10%, transparent);
    box-shadow: var(--shadow-pop);
    transition: transform calc(var(--dur-5) * 1.6) var(--ease-push);
  }
  .paused .art {
    transform: scale(0.92);
  }
  .art img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .meta {
    min-width: 0;
    display: grid;
    gap: 1px;
  }
  .title,
  .artist,
  .device span:not(.more) {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .title {
    font-size: var(--fs-l);
    font-weight: 720;
    letter-spacing: -0.01em;
    line-height: 1.25;
    color: var(--on-media);
    text-decoration: none;
  }
  @media (hover: hover) {
    .title:hover {
      text-decoration: underline;
      text-underline-offset: 3px;
    }
  }
  .artist {
    margin: 0;
    font-size: var(--fs-s);
    font-weight: 550;
    color: color-mix(in oklab, var(--on-media) 78%, transparent);
  }
  .device {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    margin: 2px 0 0;
    padding: 0;
    font-size: var(--fs-xs);
    color: color-mix(in oklab, var(--on-media) 60%, transparent);
  }
  button.device {
    justify-self: start;
    max-width: 100%;
  }
  @media (hover: hover) {
    button.device:hover {
      color: var(--on-media);
    }
  }
  .tail {
    display: flex;
    align-items: center;
    flex: none;
    align-self: start;
    margin: -6px -8px 0 auto;
  }
  .more {
    flex: none;
    padding: 0 6px;
    border-radius: var(--radius-pill);
    background: color-mix(in oklab, var(--on-media) 14%, transparent);
    font-weight: 600;
  }
  .words {
    position: relative;
    height: 5rem;
    min-width: 0;
  }
  .words:has(:global(.state)) {
    height: 2.5rem;
  }
  .foot {
    min-width: 0;
  }
  .foot :global(.scrub input) {
    display: block;
  }
  .idle {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    padding: 4px 0 6px;
    font-weight: 600;
    color: color-mix(in oklab, var(--on-media) 70%, transparent);
  }
</style>
