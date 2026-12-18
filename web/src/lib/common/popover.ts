const MARGIN = 8

// popover places a card that opens under its button inside the window:
// right-aligned to the button where it fits, else moved in from the edge.
// Pointer down outside anchor, or Escape, calls close.
export function popover(card: HTMLElement, { anchor, close }: { anchor: HTMLElement; close: () => void }) {
  card.style.position = 'fixed'
  const place = () => {
    const a = (anchor.firstElementChild ?? anchor).getBoundingClientRect()
    const w = Math.min(card.offsetWidth, innerWidth - 2 * MARGIN)
    card.style.top = `${a.bottom + MARGIN}px`
    card.style.left = `${Math.max(MARGIN, Math.min(a.right - w, innerWidth - w - MARGIN))}px`
    card.style.right = 'auto'
    card.style.maxHeight = `${Math.max(160, innerHeight - a.bottom - 2 * MARGIN)}px`
  }
  const away = (e: PointerEvent) => !anchor.contains(e.target as Node) && close()
  const esc = (e: KeyboardEvent) => e.key === 'Escape' && (e.preventDefault(), close())
  place()
  const settled = requestAnimationFrame(place)
  addEventListener('resize', place)
  addEventListener('scroll', place)
  addEventListener('pointerdown', away, true)
  addEventListener('keydown', esc, true)
  return {
    destroy() {
      cancelAnimationFrame(settled)
      removeEventListener('resize', place)
      removeEventListener('scroll', place)
      removeEventListener('pointerdown', away, true)
      removeEventListener('keydown', esc, true)
    },
  }
}
