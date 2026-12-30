<script lang="ts">
  import type { MakeExtras, Playing } from '../api'
  import Icon from '../common/Icon.svelte'
  import { languageName as lang } from '../common/language'
  import { askExtras, asking } from '../extras.svelte'
  import { fixWords } from '../fix'
  import { player } from '../player.svelte'

  // All lirik knows about the song that plays: how its flag stands, what it
  // is about, and where its lyrics come from. make asks for the song's story
  // while the card is open; without it only a story already made shows.
  let { s, make }: { s: Playing; make?: MakeExtras } = $props()

  const ORIGIN = { player: "the player's own", lookup: 'found by lirik', manual: 'set by hand' }
  const WHEN = { player: 'Sent', lookup: 'Looked up', manual: 'Set' }

  const lyrics = $derived(s.lyrics && (s.lyrics.instrumental || s.lyrics.lines.length) ? s.lyrics : undefined)
  const ex = $derived(lyrics?.extras)
  const fix = $derived(s.lyricsFix && fixWords(s.lyricsFix))
  const makes = $derived(!!make && player.extras && !!lyrics?.lines.length)

  $effect(() => {
    if (makes) askExtras(s, make, true)
  })

  const facts = $derived(
    [ex?.languages?.length ? ex.languages.map(lang).join(', ') : lang(ex?.language), ex?.mood, ...(ex?.themes ?? []), ex?.explicit && 'explicit'].filter(Boolean).join(' · '),
  )
  const from = $derived([lyrics?.source, lyrics?.origin && ORIGIN[lyrics.origin]].filter(Boolean).join(', ').replace(/^./, (c) => c.toUpperCase()) || 'Unknown')
  const timed = $derived(lyrics?.lines.filter((l) => l.words).length ?? 0)
  const timing = $derived.by(() => {
    if (!lyrics) return ''
    const n = lyrics.lines.length
    if (lyrics.instrumental) return 'Instrumental'
    if (!lyrics.synced) return `Not synced, ${n} lines`
    return `Synced line by line${!timed ? '' : timed === n ? ' and word by word' : `, ${timed} of ${n} lines word by word`}`
  })
  const when = $derived(lyrics?.at ? new Date(lyrics.at).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }) : '')
  const host = $derived.by(() => {
    try {
      return lyrics?.url ? new URL(lyrics.url).host : ''
    } catch {
      return ''
    }
  })
</script>

<div class="info">
  {#if fix}
    <p class="fix {s.lyricsFix?.state}"><strong>{fix.head}</strong>{#if fix.more}<span>{fix.more}</span>{/if}</p>
  {/if}

  {#if ex?.state === 'ready' || makes}
    <section>
      <h2>About the song</h2>
      {#if ex?.state === 'ready'}
        {#if ex.title}<p class="title">“{ex.title}”</p>{/if}
        {#if ex.about}<p>{ex.about}</p>{/if}
        {#if ex.background}<p class="soft">{ex.background}</p>{/if}
        {#if ex.original}
          <p class="soft">
            Of {ex.original.title}{ex.original.artist ? ` by ${ex.original.artist}` : ''}{ex.original.language ? ` (${lang(ex.original.language)})` : ''}{ex.original.note ? `: ${ex.original.note}` : ''}
          </p>
        {/if}
        {#if facts}<p class="meta">{facts}</p>{/if}
        {#if ex.by}<p class="meta">{ex.own ? 'Given by' : 'Written by'} {ex.by}</p>{/if}
      {:else if ex?.state === 'failed'}
        <p class="meta">Couldn't write about it: {ex.error}</p>
      {:else if asking.error}
        <p class="meta">Couldn't ask lirik about it: {asking.error}</p>
      {:else}
        <p class="meta">Reading the song, a moment…</p>
      {/if}
    </section>
  {/if}

  <section>
    <h2>Lyrics</h2>
    {#if lyrics}
      <dl>
        <dt>From</dt>
        <dd>
          {#if lyrics.url}<a href={lyrics.url} target="_blank" rel="noopener noreferrer" title="Open on {host}">{from} <Icon name="ext" size={12} /></a>{:else}{from}{/if}
        </dd>
        <dt>Timing</dt>
        <dd>{timing}</dd>
        {#if lyrics.wordsBy}
          <dt>Words timed by</dt>
          <dd>{lyrics.wordsBy}</dd>
        {/if}
        {#if lyrics.record}
          <dt>Record</dt>
          <dd>{lyrics.record}</dd>
        {/if}
        {#if lyrics.match}
          <dt>Matched on</dt>
          <dd>{lyrics.match}</dd>
        {/if}
        {#if lyrics.note}
          <dt>Note</dt>
          <dd class="note">{lyrics.note}</dd>
        {/if}
        {#if when}
          <dt>{WHEN[lyrics.origin ?? 'lookup']}</dt>
          <dd>{when}</dd>
        {/if}
      </dl>
    {:else}
      <p class="meta">{s.lyricsState === 'looking' ? 'Looking for them…' : 'None found for this one'}</p>
    {/if}
  </section>
</div>

<style>
  .info {
    display: grid;
    gap: 14px;
    font-size: var(--fs-s);
    line-height: 1.4;
  }
  section {
    display: grid;
    gap: 6px;
  }
  section + section {
    padding-top: 12px;
    border-top: 1px solid color-mix(in oklab, var(--on-media) 14%, transparent);
  }
  h2 {
    margin: 0;
    font-size: var(--fs-xs);
    font-weight: 650;
    color: color-mix(in oklab, var(--on-media) 55%, transparent);
  }
  p {
    margin: 0;
  }
  .title {
    font-weight: 650;
  }
  .soft {
    color: color-mix(in oklab, var(--on-media) 72%, transparent);
  }
  .meta {
    font-size: var(--fs-xs);
    color: color-mix(in oklab, var(--on-media) 55%, transparent);
  }
  .fix {
    display: grid;
    gap: 2px;
    padding: 8px 12px;
    border-radius: var(--radius-m);
    background: color-mix(in oklab, var(--on-media) 10%, transparent);
  }
  .fix.failed {
    background: color-mix(in oklab, var(--bad) 26%, transparent);
  }
  .fix.fixed {
    background: color-mix(in oklab, var(--ok) 22%, transparent);
  }
  .fix span {
    color: color-mix(in oklab, var(--on-media) 78%, transparent);
  }
  dl {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr);
    gap: 6px 14px;
    margin: 0;
  }
  dt {
    color: color-mix(in oklab, var(--on-media) 55%, transparent);
  }
  dd {
    margin: 0;
    overflow-wrap: anywhere;
  }
  .note {
    white-space: pre-line;
  }
  a {
    color: var(--on-media);
    text-underline-offset: 3px;
    text-decoration-color: color-mix(in oklab, var(--on-media) 40%, transparent);
  }
</style>
