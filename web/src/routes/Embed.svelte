<script lang="ts">
  import { onMount } from 'svelte'
  import { api, NOW_PLAYING, playerApi } from '../lib/api'
  import Icon from '../lib/common/Icon.svelte'
  import PlayerCard from '../lib/player/PlayerCard.svelte'
  import { controlThrough, current, followPlayer, player, setPlayer } from '../lib/player.svelte'
  import { href } from '../lib/router.svelte'
  import { followShare, withKey } from '../lib/share'

  // The card another page frames (docs/API.md, Embedding): it tells the
  // page its height, whether it is signed in and whether anything plays.
  // Under /nowplaying it is the public page's card: what the share shows,
  // with the keys k and c it was given, for anyone; signedIn is then
  // always true, since nobody signs in there.
  const q = new URLSearchParams(location.search)
  const shared = location.pathname.startsWith(NOW_PLAYING + '/')
  const root = document.documentElement
  let theme = $state(root.dataset.theme)
  const surface = $derived(root.dataset.bg === 'transparent' ? 'none' : theme === 'light' ? 'light' : 'dark')

  let owner = $state<boolean | undefined>(shared || undefined)
  let box = $state<HTMLElement>()
  let height = $state(0)
  // on the public page, only while its controls are unlocked
  let mayFlag = $state(!shared)

  const check = () =>
    api
      .me()
      .then((m) => (owner = m.owner))
      .catch(() => (owner = false))

  onMount(() => {
    const system = matchMedia('(prefers-color-scheme: dark)')
    const follow = () => !q.get('theme') && (theme = root.dataset.theme = system.matches ? 'dark' : 'light')
    system.addEventListener('change', follow)
    if (shared) return () => system.removeEventListener('change', follow)
    check()
    const again = () => document.visibilityState === 'visible' && owner === false && check()
    addEventListener('focus', again)
    document.addEventListener('visibilitychange', again)
    return () => {
      system.removeEventListener('change', follow)
      removeEventListener('focus', again)
      document.removeEventListener('visibilitychange', again)
    }
  })

  $effect(() => {
    if (shared) {
      const c = q.get('c') ?? ''
      controlThrough((_, cmd) => playerApi.controlShared(c, cmd))
      return followShare(q.get('k') ?? '', c, (p, keys) => {
        mayFlag = p.controls === 'on'
        setPlayer(p.view ? withKey(p.view, keys) : { sessions: [], now: new Date().toISOString() })
      })
    }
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
    <PlayerCard flag={mayFlag ? (shared ? playerApi.flagShared(q.get('c') ?? '') : playerApi.flag) : undefined} make={shared ? playerApi.makeExtrasShared(q.get('k') ?? '', q.get('c') ?? '') : playerApi.makeExtras} open={shared ? NOW_PLAYING : `/${href('now')}`} {surface} size={q.get('size') === 'large' ? 'large' : 'compact'} />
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
