<script lang="ts">
  import type { Playing, Repeat } from '../api'
  import Icon from '../common/Icon.svelte'
  import { canDo, control, positionOf, togglePlay } from '../player.svelte'

  // Previous, play or pause, next; sides adds shuffle and repeat, and
  // sides 'hidden' keeps their room without showing them.
  let { s, sides = true }: { s: Playing; sides?: boolean | 'hidden' } = $props()

  const REPEAT_NEXT: Record<Repeat, Repeat> = { off: 'all', all: 'one', one: 'off' }

  function previous() {
    if (positionOf(s) > 3000 && canDo(s, 'seek')) control(s, { op: 'seek', positionMs: 0 })
    else control(s, { op: 'previous' })
  }
</script>

<div class="controls">
  {#if sides}
    <button class="ctl" class:on={s.shuffle} class:gone={sides === 'hidden'} aria-label="Shuffle" aria-pressed={!!s.shuffle} disabled={!canDo(s, 'shuffle')} onclick={() => control(s, { op: 'shuffle', shuffle: !s.shuffle })}>
      <Icon name="shuffle" size={20} />
    </button>
  {/if}
  <button class="ctl big" aria-label="Previous" disabled={!canDo(s, 'previous') && !canDo(s, 'seek')} onclick={previous}><Icon name="skipPrev" size={28} fill stroke={1.2} /></button>
  <button class="pp" aria-label={s.playing ? 'Pause' : 'Play'} disabled={!canDo(s, s.playing ? 'pause' : 'play')} onclick={() => togglePlay(s)}>
    <Icon name={s.playing ? 'pause' : 'play'} size={32} fill stroke={0} />
  </button>
  <button class="ctl big" aria-label="Next" disabled={!canDo(s, 'next')} onclick={() => control(s, { op: 'next' })}><Icon name="skipNext" size={28} fill stroke={1.2} /></button>
  {#if sides}
    <button
      class="ctl"
      class:on={s.repeat === 'all' || s.repeat === 'one'}
      class:gone={sides === 'hidden'}
      aria-label="Repeat: {s.repeat ?? 'off'}"
      disabled={!canDo(s, 'repeat')}
      onclick={() => control(s, { op: 'repeat', repeat: REPEAT_NEXT[s.repeat ?? 'off'] })}
    >
      <Icon name={s.repeat === 'one' ? 'repeatOne' : 'repeat'} size={20} />
    </button>
  {/if}
</div>

<style>
  .controls {
    display: flex;
    align-items: center;
    justify-content: var(--controls-justify, space-between);
    gap: var(--controls-gap, 0);
  }
  .gone {
    visibility: hidden;
  }
  .pp {
    display: grid;
    place-items: center;
    width: var(--pp, 68px);
    height: var(--pp, 68px);
    border-radius: 50%;
    background: var(--on-media);
    color: var(--art-base, var(--media-bg));
    box-shadow: var(--shadow-pop);
    transition: transform var(--dur-3) var(--ease);
  }
  .pp :global(svg) {
    width: calc(var(--pp, 68px) * 0.47);
    height: calc(var(--pp, 68px) * 0.47);
  }
  .ctl.big :global(svg) {
    width: calc(var(--skip, 52px) * 0.54);
    height: calc(var(--skip, 52px) * 0.54);
  }
  .pp:disabled {
    opacity: 0.3;
  }
  .pp:active:not(:disabled) {
    transform: scale(0.92);
  }
  @media (hover: hover) {
    .pp:hover:not(:disabled) {
      transform: scale(1.04);
    }
  }
</style>
