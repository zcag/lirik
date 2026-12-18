<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { Playing } from '../api'
  import { canDo, control, fmtTime } from '../player.svelte'

  // Where the song is, to drag through when the player can seek; children
  // sit between the two times.
  let { s, pos, children }: { s: Playing; pos: number; children?: Snippet } = $props()

  let drag = $state<number>()
  const dur = $derived(s.track.durationMs ?? 0)
  const shown = $derived(drag ?? pos)

  function seekTo(ms: number) {
    drag = undefined
    control(s, { op: 'seek', positionMs: Math.round(ms) })
  }
</script>

{#if dur}
  <div class="scrub">
    <input
      type="range"
      min="0"
      max={dur}
      step="1000"
      value={shown}
      style="--p: {(shown / dur) * 100}%"
      disabled={!canDo(s, 'seek')}
      aria-label="Position"
      aria-valuetext="{fmtTime(shown)} of {fmtTime(dur)}"
      oninput={(e) => (drag = Number(e.currentTarget.value))}
      onchange={(e) => seekTo(Number(e.currentTarget.value))}
    />
    <div class="times"><span>{fmtTime(shown)}</span>{@render children?.()}<span>-{fmtTime(dur - shown)}</span></div>
  </div>
{/if}

<style>
  .times {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: var(--fs-times, var(--fs-xs));
    font-variant-numeric: tabular-nums;
    color: color-mix(in oklab, var(--on-media) 60%, transparent);
  }
  .times > span {
    min-width: 4ch;
  }
  .times > span:last-child {
    text-align: right;
  }
</style>
