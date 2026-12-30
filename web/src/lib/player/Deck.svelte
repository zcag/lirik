<script lang="ts">
  import { onDestroy, type Snippet } from 'svelte'
  import type { Playing } from '../api'
  import Icon from '../common/Icon.svelte'
  import { artists, canDo, control, deviceIcon, fromWords } from '../player.svelte'
  import Scrub from './Scrub.svelte'
  import Transport from './Transport.svelte'

  // The player's deck: cover, title, artists, where it is from, progress,
  // controls, device and volume. open, when given, is where the cover and
  // title lead (else the title leads to the track); sides hides shuffle
  // and repeat but keeps their room; info goes beside the title, tail at
  // the end of the last row.
  let { s, pos, open, info, tail, sides = true }: { s: Playing; pos: number; open?: string; info?: Snippet; tail?: Snippet; sides?: boolean | 'hidden' } = $props()

  let vol = $state<number>()
  let volTimer: ReturnType<typeof setTimeout>
  onDestroy(() => clearTimeout(volTimer))

  function setVolume(v: number) {
    vol = v
    clearTimeout(volTimer)
    volTimer = setTimeout(() => {
      control(s, { op: 'volume', volume: v })
      vol = undefined
    }, 250)
  }

  const link = $derived(open ?? s.track.link)
</script>

<section class="deck" class:paused={!s.playing} aria-label="Player">
  <svelte:element this={open ? 'a' : 'div'} class="art" href={open} target={open ? '_blank' : undefined} rel={open ? 'noopener' : undefined} tabindex={open ? -1 : undefined}>
    {#if s.art}<img src={s.art} alt="Cover of {s.track.album || s.track.title}" />{:else}<Icon name="music" size={32} />{/if}
  </svelte:element>
  <div class="head">
    <div class="meta">
      <h1 class="title">
        {#if link}<a href={link} target="_blank" rel="noopener noreferrer">{s.track.title}</a>{:else}{s.track.title}{/if}
      </h1>
      {#if artists(s)}<p class="artist">{artists(s)}</p>{/if}
      {#if fromWords(s)}<p class="from">{fromWords(s)}</p>{/if}
    </div>
    {@render info?.()}
  </div>

  <Scrub {s} {pos} />

  {#if s.can.length}
    <Transport {s} {sides} />
  {/if}

  <div class="aux">
    <span class="device" title={s.player}>
      <Icon name={deviceIcon(s)} size={16} />
      {s.device || s.player}
    </span>
    {#if s.volume !== undefined && canDo(s, 'volume')}
      <label class="vol">
        <Icon name="volume" size={16} />
        <input type="range" min="0" max="100" value={vol ?? s.volume} style="--p: {vol ?? s.volume}%" aria-label="Volume" oninput={(e) => setVolume(Number(e.currentTarget.value))} />
      </label>
    {/if}
    {#if tail}<span class="tail">{@render tail()}</span>{/if}
  </div>
</section>

<style>
  .deck {
    align-self: center;
    display: grid;
    gap: var(--deck-gap, 20px);
    min-width: 0;
  }
  .art {
    aspect-ratio: 1;
    width: var(--art-size, min(100%, max(160px, calc(100dvh - 400px))));
    display: grid;
    place-items: center;
    border-radius: var(--radius-l);
    overflow: hidden;
    color: color-mix(in oklab, var(--on-media) 60%, transparent);
    background: color-mix(in oklab, var(--on-media) 8%, transparent);
    box-shadow: var(--shadow-pop);
    transform: scale(1);
    transition: transform calc(var(--dur-5) * 1.6) var(--ease-push);
  }
  .art img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .paused .art {
    transform: scale(0.94);
  }
  .head {
    display: flex;
    align-items: flex-start;
    gap: 8px;
  }
  .meta {
    flex: 1;
    min-width: 0;
    display: grid;
    gap: 4px;
  }
  .title {
    margin: 0;
    font-size: var(--fs-title, var(--fs-2xl));
    font-weight: 750;
    letter-spacing: -0.02em;
    line-height: 1.15;
  }
  .title a {
    color: inherit;
    text-decoration: none;
  }
  @media (hover: hover) {
    .title a:hover {
      text-decoration: underline;
      text-underline-offset: 4px;
    }
  }
  .artist {
    margin: 0;
    font-size: var(--fs-artist, var(--fs-l));
    font-weight: 550;
    color: color-mix(in oklab, var(--on-media) 78%, transparent);
  }
  .from {
    margin: 0;
    font-size: var(--fs-s);
    color: color-mix(in oklab, var(--on-media) 55%, transparent);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .aux {
    display: flex;
    align-items: center;
    gap: 16px;
    font-size: var(--fs-xs);
    color: color-mix(in oklab, var(--on-media) 60%, transparent);
  }
  .device {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .tail {
    flex: none;
    margin: -8px -8px -8px auto;
  }
  .vol + .tail {
    margin-left: -8px;
  }
  .vol {
    margin-left: auto;
    display: flex;
    align-items: center;
    gap: 8px;
    width: 140px;
    flex: none;
  }
</style>
