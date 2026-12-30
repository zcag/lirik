<script lang="ts">
  import type { MakeExtras, Playing } from '../api'
  import Icon from '../common/Icon.svelte'
  import { popover } from '../common/popover'
  import SongInfoCard from './SongInfoCard.svelte'

  // The small info button and its card. With onopen the page shows the card
  // itself, where a popover has no room.
  let { s, make, shown = false, onopen }: { s: Playing; make?: MakeExtras; shown?: boolean; onopen?: () => void } = $props()

  let open = $state(false)
  let box = $state<HTMLElement>()
</script>

<div class="songinfo" bind:this={box}>
  <button class:shown={open || shown} aria-expanded={open || shown} aria-label="About the song and its lyrics" title="About the song and its lyrics" onclick={() => (onopen ? onopen() : (open = !open))}>
    <Icon name="info" size={18} />
  </button>
  {#if open && box}
    <div class="card" use:popover={{ anchor: box, close: () => (open = false) }} role="dialog" aria-label="About the song and its lyrics">
      <SongInfoCard {s} {make} />
    </div>
  {/if}
</div>

<style>
  .songinfo {
    position: relative;
    flex: none;
  }
  button {
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    background: none;
    color: color-mix(in oklab, var(--on-media) 45%, transparent);
    transition: color var(--dur-3) var(--ease);
  }
  button:focus-visible,
  button.shown {
    color: var(--on-media);
  }
  @media (hover: hover) {
    button:hover {
      color: var(--on-media);
    }
  }
  .card {
    z-index: var(--z-pop);
    overflow-y: auto;
    width: min(400px, calc(100vw - 16px));
    padding: 14px 16px;
    border-radius: var(--radius-l);
    background: color-mix(in oklab, var(--art-base, var(--media-bg)) 60%, var(--media-bg));
    border: 1px solid color-mix(in oklab, var(--on-media) 14%, transparent);
    box-shadow: var(--shadow-pop);
    backdrop-filter: blur(20px);
    color: var(--on-media);
    animation: rise var(--dur-3) var(--ease);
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
