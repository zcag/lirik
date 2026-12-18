<script lang="ts">
  import { artColors, type ArtColors } from '../artcolor'

  // The cover, blurred, behind a player; colors is its mood for the
  // player to paint with. The player is the positioned, clipped box.
  let { art, colors = $bindable() }: { art?: string; colors?: ArtColors } = $props()

  $effect(() => {
    if (!art) return void (colors = undefined)
    let live = true
    artColors(art).then((c) => live && (colors = c))
    return () => (live = false)
  })
</script>

{#if art}
  {#key art}
    <div class="backdrop" aria-hidden="true"><img src={art} alt="" /></div>
  {/key}
{/if}
<div class="scrim" aria-hidden="true"></div>

<style>
  .backdrop {
    position: absolute;
    inset: -20%;
    z-index: -2;
    animation: fade-in calc(var(--dur-5) * 3) var(--ease);
  }
  .backdrop img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    filter: blur(var(--backdrop-blur, 72px)) saturate(1.6) brightness(var(--backdrop-light, 0.62));
    opacity: var(--backdrop-opacity, 1);
    animation: drift 46s ease-in-out infinite alternate;
  }
  @keyframes drift {
    from {
      transform: scale(1.1) rotate(0deg) translate(0, 0);
    }
    to {
      transform: scale(1.35) rotate(8deg) translate(-4%, 3%);
    }
  }
  @keyframes fade-in {
    from {
      opacity: 0;
    }
  }
  .scrim {
    position: absolute;
    inset: 0;
    z-index: -1;
    background: var(
      --scrim-paint,
      radial-gradient(120% 90% at 20% 30%, transparent, color-mix(in oklab, var(--art-base, var(--media-bg)) 55%, transparent)),
      linear-gradient(to bottom, color-mix(in oklab, var(--art-base, var(--media-bg)) 25%, transparent), color-mix(in oklab, var(--art-base, var(--media-bg)) 70%, transparent))
    );
  }
  @media (prefers-reduced-motion: reduce) {
    .backdrop img {
      animation: none;
      transform: scale(1.2);
    }
  }
</style>
