<script lang="ts">
  import type { Playing } from '../api'
  import Icon from '../common/Icon.svelte'
  import { languageName as lang } from '../common/language'
  import { popover } from '../common/popover'
  import { asking, extras, extrasOn, setExtras, translationOn, turnTranslation, type Reading } from '../extras.svelte'

  let { s }: { s: Playing } = $props()

  let open = $state(false)
  let box = $state<HTMLElement>()
  const ex = $derived(s.lyrics?.extras)
  const on = $derived(extrasOn(s))

  const READINGS: { id: Reading; label: string }[] = [
    { id: 'off', label: 'Off' },
    { id: 'respell', label: 'Simple' },
    { id: 'ipa', label: 'IPA' },
  ]

  const translated = $derived(translationOn(s))
</script>

<div class="extras" bind:this={box}>
  <button class="ctl" class:on aria-expanded={open} aria-label="Translation and pronunciation" title="Translation and pronunciation" onclick={() => (open = !open)}>
    <Icon name="translate" size={18} />
  </button>
  {#if open && box}
    <div class="card" use:popover={{ anchor: box, close: () => (open = false) }} role="dialog" aria-label="Translation and pronunciation">
      <div class="row">
        <span>Translation</span>
        <button role="switch" class="chip" aria-checked={translated} onclick={() => turnTranslation(s, !translated)}>{translated ? 'On' : 'Off'}</button>
      </div>
      <div class="row">
        <span>Pronunciation</span>
        <div class="chips" role="radiogroup" aria-label="Pronunciation">
          {#each READINGS as r (r.id)}
            <button role="radio" class="chip" aria-checked={extras.reading === r.id} onclick={() => setExtras('reading', r.id)}>{r.label}</button>
          {/each}
        </div>
      </div>
      <div class="row">
        <span>Notes</span>
        <button role="switch" class="chip" aria-checked={extras.notes} onclick={() => setExtras('notes', !extras.notes)}>{extras.notes ? 'On' : 'Off'}</button>
      </div>
      {#if ex?.main}
        <p class="meta">{lang(ex.language)} is one of your main languages: its songs show no translation or pronunciation unless you turn the translation on for one.</p>
      {/if}
      {#if ex?.state === 'making'}
        <p class="meta">Making them for this song, a moment…</p>
      {:else if ex?.state === 'failed'}
        <p class="meta">Couldn't make them: {ex.error}</p>
      {:else if ex?.state === 'ready'}
        <div class="about">
          <p class="meta">
            {[ex.languages?.length ? ex.languages.map(lang).join(', ') : lang(ex.language), ex.mood, ...(ex.themes ?? [])].filter(Boolean).join(' · ')}
          </p>
          {#if ex.title}<p class="title">“{ex.title}”</p>{/if}
          {#if ex.about}<p>{ex.about}</p>{/if}
          {#if ex.background}<p class="soft">{ex.background}</p>{/if}
          {#if ex.original}
            <p class="soft">
              Of {ex.original.title}{ex.original.artist ? ` by ${ex.original.artist}` : ''}{ex.original.language ? ` (${lang(ex.original.language)})` : ''}{ex.original.note ? `: ${ex.original.note}` : ''}
            </p>
          {/if}
          <p class="meta">{ex.own ? 'Given by' : 'Made by'} {ex.by}</p>
        </div>
      {:else if !on}
        <p class="meta">Turn one on and lirik makes it for this song, once.</p>
      {:else if asking.error}
        <p class="meta">Couldn't ask lirik for them: {asking.error}</p>
      {:else if s.lyrics?.lines.length && !s.lyrics.instrumental}
        <p class="meta">Asking lirik for them…</p>
      {/if}
    </div>
  {/if}
</div>

<style>
  .extras {
    position: relative;
  }
  .ctl.on {
    opacity: 1;
  }
  .card {
    z-index: var(--z-pop);
    display: grid;
    gap: 10px;
    width: min(340px, calc(100vw - 32px));
    max-height: 70vh;
    overflow-y: auto;
    padding: 14px 16px;
    border-radius: var(--radius-l);
    background: color-mix(in oklab, var(--art-base, var(--media-bg)) 60%, var(--media-bg));
    border: 1px solid color-mix(in oklab, var(--on-media) 14%, transparent);
    box-shadow: var(--shadow-pop);
    backdrop-filter: blur(20px);
    color: var(--on-media);
    font-size: var(--fs-s);
    animation: rise var(--dur-3) var(--ease);
  }
  .row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    font-weight: 600;
  }
  .chips {
    display: flex;
    gap: 6px;
  }
  .chip {
    padding: 4px 12px;
    border-radius: var(--radius-pill);
    background: color-mix(in oklab, var(--on-media) 10%, transparent);
    color: var(--on-media);
    font-size: var(--fs-xs);
    font-weight: 600;
  }
  .chip[aria-checked='true'] {
    background: var(--on-media);
    color: var(--art-base, var(--media-bg));
  }
  .about {
    display: grid;
    gap: 6px;
    padding-top: 10px;
    border-top: 1px solid color-mix(in oklab, var(--on-media) 14%, transparent);
  }
  .about p {
    margin: 0;
    line-height: 1.4;
  }
  .title {
    font-weight: 650;
  }
  .soft {
    color: color-mix(in oklab, var(--on-media) 72%, transparent);
  }
  .meta {
    margin: 0;
    font-size: var(--fs-xs);
    color: color-mix(in oklab, var(--on-media) 55%, transparent);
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
