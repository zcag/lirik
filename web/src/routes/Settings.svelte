<script lang="ts">
  import { onMount } from 'svelte'
  import { api, playerApi, type PlayerShare, type Settings, type Token } from '../lib/api'
  import { languageName } from '../lib/common/language'
  import { app, native } from '../lib/native.svelte'
  import { setTheme, toast, toastError, ui, type Theme } from '../lib/ui.svelte'

  let tokens = $state<Token[]>([])
  let name = $state('')
  let made = $state('')
  let share = $state<PlayerShare>()
  let settings = $state<Settings>()

  const LANGUAGES = 'af am ar az be bg bn bs ca cs cy da de el en eo es et eu fa fi fil fr ga gl gu ha he hi hr hu hy id ig is it ja jv ka kk km kn ko ku ky la lo lt lv mk ml mn mr ms mt my ne nl no pa pl ps pt ro ru si sk sl so sq sr sv sw ta te th tr uk ur uz vi xh yo zh zu'
    .split(' ')
    .map((id) => ({ id, name: languageName(id) }))
    .sort((a, b) => a.name.localeCompare(b.name))

  async function setMains(mainLanguages: string[]) {
    try {
      settings = await api.setSettings({ mainLanguages })
    } catch (e) {
      toastError(e, "Couldn't save your languages")
    }
  }

  onMount(() => {
    api.tokens().then((t) => (tokens = t ?? []))
    playerApi.share().then((s) => (share = s))
    api.settings().then((s) => (settings = s))
  })

  async function make(e: SubmitEvent) {
    e.preventDefault()
    try {
      made = (await api.newToken(name.trim())).token
      name = ''
      tokens = (await api.tokens()) ?? []
    } catch (err) {
      toastError(err, "Couldn't make a token")
    }
  }

  async function revoke(t: Token) {
    if (!confirm(`Revoke ${t.name}? Whatever uses it stops working.`)) return
    await api.removeToken(t.id).catch((e) => toastError(e, "Couldn't revoke it"))
    tokens = (await api.tokens()) ?? []
  }

  const themes: { id: Theme; label: string }[] = [
    { id: 'system', label: 'System' },
    { id: 'light', label: 'Light' },
    { id: 'dark', label: 'Dark' },
  ]
  const when = (s?: string) => (s ? new Date(s).toLocaleDateString() : 'never')
</script>

<h1>Settings</h1>

<section>
  <h2>Look</h2>
  <div class="seg" role="radiogroup" aria-label="Theme">
    {#each themes as t (t.id)}
      <button role="radio" aria-checked={ui.theme === t.id} class:on={ui.theme === t.id} onclick={() => setTheme(t.id)}>{t.label}</button>
    {/each}
  </div>
</section>

{#if app.now}
  {@const { version, server, update } = app.now}
  <section>
    <h2>Android app</h2>
    <p class="muted">
      Version {version}, connected to {server}.
      {#if update.state === 'checking'}Looking for an update…
      {:else if update.state === 'loading'}Downloading an update…
      {:else if update.state === 'ready'}Version {update.version} is downloaded.
      {:else if update.state === 'failed'}The last check for an update failed: {update.why}.
      {:else if update.state === 'unserved'}This server has no newer app to offer.{/if}
    </p>
    {#if update.state === 'ready' && update.notes?.length}
      <ul class="notes">
        {#each update.notes as n, i (i)}<li>{n}</li>{/each}
      </ul>
    {/if}
    <div class="acts">
      {#if update.state === 'ready'}<button class="btn primary" onclick={() => native?.installUpdate?.()}>Update</button>
      {:else}<button class="btn" disabled={update.state === 'checking' || update.state === 'loading'} onclick={() => native?.checkUpdate?.()}>Check for updates</button>{/if}
      <button class="btn" onclick={() => native?.changeServer?.()}>Change the server</button>
    </div>
  </section>
{/if}

{#if settings}
  {@const mains = settings.mainLanguages}
  <section>
    <h2>Main languages</h2>
    <p class="muted">The languages you need no translation of. Songs in them show no translation or pronunciation by themselves, on any screen; the translate button still shows them for one song.</p>
    <div class="langs">
      {#each mains as l (l)}
        <button class="lang" title="Remove {languageName(l)}" aria-label="Remove {languageName(l)}" onclick={() => setMains(mains.filter((x) => x !== l))}>{languageName(l)} <span aria-hidden="true">×</span></button>
      {/each}
      <select
        class="input"
        aria-label="Add a main language"
        onchange={(e) => {
          const l = e.currentTarget.value
          e.currentTarget.value = ''
          setMains([...mains, l])
        }}
      >
        <option value="">Add a language</option>
        {#each LANGUAGES.filter((l) => !mains.includes(l.id)) as l (l.id)}<option value={l.id}>{l.name}</option>{/each}
      </select>
    </div>
  </section>
{/if}

<section>
  <h2>Public page</h2>
  <p class="muted">
    {#if share?.on}On at <a href="/nowplaying" target="_blank">{location.origin}/nowplaying</a>{share.passcode ? ', behind a passcode' : ''}{share.controls ? ', with controls behind their own passcode' : ''}. Change it from the share button on Now playing.
    {:else}Off. Turn it on from the share button on Now playing: anyone with the address then sees the song playing now and its lyrics.{/if}
  </p>
</section>

<section>
  <h2>API tokens</h2>
  <p class="muted">For your own tools, the browser extension's controls, scripts and agents: send it as <code>Authorization: Bearer TOKEN</code>.</p>
  {#if made}
    <div class="made">
      <p>Copy it now, it is not shown again:</p>
      <code>{made}</code>
      <button class="btn" onclick={() => navigator.clipboard.writeText(made).then(() => toast('Copied'))}>Copy</button>
    </div>
  {/if}
  <form onsubmit={make}>
    <input class="input" placeholder="What it is for" bind:value={name} required />
    <button class="btn primary" disabled={!name.trim()}>Make a token</button>
  </form>
  <ul>
    {#each tokens as t (t.id)}
      <li>
        <strong>{t.name}</strong>
        <span class="muted">made {when(t.createdAt)}, used {when(t.usedAt)}</span>
        <button class="btn danger" onclick={() => revoke(t)}>Revoke</button>
      </li>
    {/each}
  </ul>
</section>

<section>
  <button class="btn" onclick={() => api.logout().then(() => location.reload())}>Sign out</button>
</section>

<style>
  h1 {
    margin: 0;
    font-size: var(--fs-h1);
    letter-spacing: -0.02em;
  }
  section {
    margin-top: 28px;
    max-width: 640px;
  }
  h2 {
    font-size: var(--fs-l);
    margin: 0 0 8px;
  }
  p {
    margin: 0 0 10px;
  }
  code {
    font-family: var(--mono);
    font-size: 0.92em;
    overflow-wrap: anywhere;
  }
  .seg {
    display: inline-flex;
    gap: 2px;
    padding: 3px;
    border-radius: var(--radius);
    background: var(--sunk);
  }
  .seg button {
    padding: 5px 14px;
    border-radius: var(--radius-s);
    font-size: var(--fs-s);
    font-weight: 500;
  }
  .seg button.on {
    background: var(--panel);
    box-shadow: var(--shadow-1);
  }
  .langs {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
  }
  .langs select {
    width: auto;
  }
  .lang {
    padding: 5px 12px;
    border-radius: var(--radius-pill);
    background: var(--accent-soft);
    font-size: var(--fs-s);
    font-weight: 500;
  }
  .acts {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }
  .notes {
    margin: 0 0 10px;
    font-size: var(--fs-s);
  }
  form {
    display: flex;
    gap: 8px;
    margin-bottom: 10px;
  }
  .made {
    display: flex;
    flex-direction: column;
    gap: 6px;
    align-items: flex-start;
    padding: 12px;
    border-radius: var(--radius);
    background: var(--accent-soft);
    margin-bottom: 10px;
  }
  .made p {
    margin: 0;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  li {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 0;
    border-bottom: 1px solid var(--line);
  }
  li .muted {
    flex: 1;
    font-size: var(--fs-s);
  }
</style>
