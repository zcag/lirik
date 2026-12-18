<script lang="ts">
  import { untrack } from 'svelte'
  import { playerApi, type PlayerPage } from '../lib/api'
  import { followShare, withKey } from '../lib/share'
  import Icon from '../lib/common/Icon.svelte'
  import PlayerStage from '../lib/player/PlayerStage.svelte'
  import { load, save } from '../lib/local'
  import { controlThrough, setPlayer } from '../lib/player.svelte'

  const first: PlayerPage = { state: 'off' }

  const keyName = 'player.share'
  const controlName = 'player.control'
  let key = $state<string>(load(keyName, ''))
  let control = $state<string>(load(controlName, ''))
  let phase = $state<PlayerPage['state']>(untrack(() => first.state))
  let controls = $state<PlayerPage['controls']>()
  let asking = $state(false)
  let passcode = $state('')
  let error = $state('')
  let busy = $state(false)

  controlThrough((_, c) => playerApi.controlShared(control, c))

  function show(p: PlayerPage, q: string) {
    phase = p.state
    controls = p.controls
    if (p.view) setPlayer(withKey(p.view, q))
  }
  untrack(() => show(first, ''))

  $effect(() => {
    const k = key
    const c = control
    if (!k && !c && untrack(() => phase) === 'locked') return
    return followShare(k, c, (p, q) => {
      if (c && p.controls !== 'on') forget()
      if (p.state === 'locked' && k) {
        save(keyName, undefined)
        key = ''
      }
      show(p, q)
    })
  })

  function forget() {
    save(controlName, undefined)
    control = ''
  }

  async function unlock() {
    busy = true
    error = ''
    try {
      const r = await playerApi.unlockShared(passcode)
      if (asking && !r.control) throw new Error("That isn't the controls' PIN")
      save(keyName, r.key)
      key = r.key
      if (r.control) {
        save(controlName, r.control)
        control = r.control
      }
      passcode = ''
      asking = false
    } catch (e) {
      error = e instanceof Error ? e.message : String(e)
    } finally {
      busy = false
    }
  }

  function closeAsk() {
    asking = false
    passcode = error = ''
  }
</script>

<svelte:window onkeydown={(e) => asking && e.key === 'Escape' && (e.preventDefault(), closeAsk())} />

{#snippet pinForm(label: string)}
  <form onsubmit={(e) => (e.preventDefault(), unlock())}>
    <!-- svelte-ignore a11y_autofocus -->
    <input class="field" type="password" inputmode="numeric" autocomplete="current-password" aria-label="PIN" placeholder="PIN" autofocus={asking} bind:value={passcode} />
    <button class="btn primary" disabled={busy || !passcode}>{label}</button>
  </form>
  {#if error}<p class="err" role="alert">{error}</p>{/if}
{/snippet}

{#if phase === 'open' || (phase === 'locked' && (key || control))}
  <PlayerStage flag={controls === 'on' ? playerApi.flagShared(control) : undefined} make={playerApi.makeExtrasShared(key, control)}>
    {#snippet actions()}
      {#if controls === 'on'}
        <button class="ctl" aria-label="Lock the controls" title="Lock the controls" onclick={forget}><Icon name="lock" size={18} /></button>
      {:else if controls === 'ask'}
        <button class="ctl" aria-label="Controls" title="Controls" onclick={() => (asking = true)}><Icon name="key" size={18} /></button>
      {/if}
    {/snippet}
    {#snippet empty()}
      <p>Nothing right now. This page follows along as soon as something starts.</p>
    {/snippet}
  </PlayerStage>
  {#if asking}
    <div class="gate over" role="dialog" aria-modal="true" aria-label="Controls">
      <Icon name="key" size={32} />
      <h1>Controls</h1>
      <p>This browser remembers them once the PIN is right.</p>
      {@render pinForm('Unlock')}
      <button class="btn ghost" onclick={closeAsk}>Cancel</button>
    </div>
  {/if}
{:else}
  <main class="gate">
    <Icon name={phase === 'locked' ? 'lock' : 'music'} size={32} />
    {#if phase === 'locked'}
      <h1>Now playing</h1>
      {@render pinForm('Open')}
    {:else}
      <h1>Not sharing right now</h1>
      <p>What plays shows here while sharing is on.</p>
    {/if}
  </main>
{/if}

<style>
  .gate {
    position: fixed;
    inset: 0;
    display: grid;
    place-content: center;
    justify-items: center;
    gap: 12px;
    padding: 24px;
    text-align: center;
    color: var(--on-media);
    background: var(--media-bg);
  }
  .over {
    z-index: var(--z-modal);
    background: color-mix(in oklab, var(--media-bg) 88%, transparent);
    backdrop-filter: blur(12px);
  }
  h1 {
    margin: 0;
    font-size: var(--fs-xl);
  }
  p {
    margin: 0;
    color: color-mix(in oklab, var(--on-media) 70%, transparent);
  }
  form {
    display: flex;
    gap: 8px;
  }
  .field {
    width: 12em;
  }
  .err {
    color: var(--bad);
  }
</style>
