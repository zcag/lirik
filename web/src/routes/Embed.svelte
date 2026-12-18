<script lang="ts">
  import { onMount } from 'svelte'
  import { api } from '../lib/api'
  import Icon from '../lib/common/Icon.svelte'
  import PlayerCard from '../lib/player/PlayerCard.svelte'
  import { current, followPlayer, player } from '../lib/player.svelte'
  import { href } from '../lib/router.svelte'

  // The card another page frames (docs/API.md, Embedding): it tells the
  // page its height, whether it is signed in and whether anything plays.
  const q = new URLSearchParams(location.search)
  const root = document.documentElement
  let theme = $state(root.dataset.theme)
  const surface = $derived(root.dataset.bg === 'transparent' ? 'none' : theme === 'light' ? 'light' : 'dark')

  let owner = $state<boolean>()
  let box = $state<HTMLElement>()
  let height = $state(0)

  const check = () =>
    api
      .me()
      .then((m) => (owner = m.owner))
      .catch(() => (owner = false))

  onMount(() => {
    check()
    const again = () => document.visibilityState === 'visible' && owner === false && check()
    addEventListener('focus', again)
    document.addEventListener('visibilitychange', again)
    const system = matchMedia('(prefers-color-scheme: dark)')
    const follow = () => !q.get('theme') && (theme = root.dataset.theme = system.matches ? 'dark' : 'light')
    system.addEventListener('change', follow)
    return () => {
      removeEventListener('focus', again)
      document.removeEventListener('visibilitychange', again)
      system.removeEventListener('change', follow)
    }
  })

  $effect(() => {
    if (owner) return followPlayer(() => (owner = false))
  })

  $effect(() => {
    const el = box
    if (!el) return
    const ro = new ResizeObserver(() => (height = Math.ceil(el.getBoundingClientRect().height)))
    ro.observe(el)
    return () => ro.disconnect()
  })

  const ready = $derived(owner === false || (owner === true && player.loaded))
  const playing = $derived(!!owner && !!current())

  $effect(() => {
    if (!ready || !height || window.parent === window) return
    window.parent.postMessage({ lirik: 'embed', height, playing, signedIn: !!owner }, '*')
  })
</script>

<div class="embed" bind:this={box}>
  {#if owner === false}
    <a class="signin" href="/" target="_blank" rel="noopener"><Icon name="music" size={16} /> Open lirik to sign in</a>
  {:else if owner && player.loaded}
    <PlayerCard open="/{href('now')}" {surface} />
  {/if}
</div>

<style>
  :global(html),
  :global(body) {
    min-height: 0;
    background: transparent;
    overflow: hidden;
  }
  .signin {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 8px 2px;
    font-weight: 600;
    color: var(--ink-2);
  }
</style>
