// The same rules as lirik's player (web/src/lib/extras.svelte.ts): what shows
// beside the lyrics. A video sung in one of the owner's main languages shows
// no translation or reading unless extras.asked names it: the last video a
// translation was turned on for by hand.
{
  const asked = v => v.extras?.asked === v.videoId
  const main = v => Boolean(v.lyrics?.extras?.main)

  const translationOn = v => asked(v) || Boolean(v.extras?.translation && !main(v))

  /** The user's choices after the translation is turned on or off on v. */
  const turned = (v, on) => ({ ...(!main(v) && { translation: on }), asked: on ? v.videoId : '' })

  /** What line l of v shows under it. */
  function subsOf(v, l) {
    const p = v.extras ?? {}
    if (v.lyrics?.extras?.state !== 'ready' || (l.main && !asked(v))) return {}
    return {
      translation: p.translation || asked(v) ? l.translation : undefined,
      reading: p.reading === 'ipa' ? l.ipa : p.reading === 'respell' ? l.respell : undefined,
    }
  }

  globalThis.lirikExtras = { translationOn, turned, subsOf }
}
