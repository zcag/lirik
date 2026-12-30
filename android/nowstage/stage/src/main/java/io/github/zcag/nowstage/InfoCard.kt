package io.github.zcag.nowstage

import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.RectF
import android.text.StaticLayout
import kotlin.math.max
import kotlin.math.min

/**
 * What the host knows about an item, shown as a card in place of the lyrics: [status] when something about it is under
 * way or went wrong ([bad]), then [blocks], the most important first; what does not fit is left out from the end.
 */
data class Info(val blocks: List<InfoBlock>, val status: String? = null, val statusMore: String = "", val bad: Boolean = false)

/** One part of the card: paragraphs, a [quiet] line under them, then label and value rows. */
data class InfoBlock(val title: String, val text: List<String> = emptyList(), val quiet: String = "", val rows: List<Pair<String, String>> = emptyList())

/** Lays the card out in the largest type that fits [r], from [MAX_DP] down to [MIN_DP]; two blocks go side by side when it is wide. */
internal class InfoCard(
    private val density: Float,
    private val accent: Int,
    private val lay: (text: String, width: Float, size: Float, bold: Boolean, lines: Int) -> StaticLayout,
) {
    private val p = Paint(Paint.ANTI_ALIAS_FLAG)

    /** Something placed, or only measured without a canvas. */
    private inner class Column(val c: Canvas?, val x: Float, val top: Float, val width: Float, val bottom: Float, val size: Float, val alpha: Int) {
        var y = top
        var whole = true

        fun put(s: String, color: Int, scale: Float = 1f, bold: Boolean = false, dx: Float = 0f, w: Float = width) {
            val left = ((bottom - y) / (size * scale * 1.25f)).toInt()
            if (left < 1) { whole = false; return }
            val l = lay(s, w, size * scale, bold, left)
            if (l.getEllipsisCount(l.lineCount - 1) > 0) whole = false
            if (c != null) {
                l.paint.color = color
                l.paint.alpha = Color.alpha(color) * alpha / 255
                c.save(); c.translate(x + dx, y); l.draw(c); c.restore()
            }
            y += l.height
        }

        fun block(b: InfoBlock) {
            put(b.title, accent, 0.8f, bold = true)
            y += size * 0.25f
            for (s in b.text) { put(s, Color.WHITE); y += size * 0.4f }
            if (b.quiet.isNotEmpty()) { put(b.quiet, FAINT, 0.85f); y += size * 0.4f }
            val label = b.rows.maxOfOrNull { lay(it.first, width, size * 0.85f, false, 1).getLineWidth(0) }?.let { min(it + size * 0.9f, width * 0.45f) } ?: 0f
            for ((k, v) in b.rows) {
                val at = y
                put(k, FAINT, 0.85f, w = label)
                if (y == at) return
                y = at
                put(v, Color.WHITE, 0.85f, dx = label, w = width - label)
                y += size * 0.25f
            }
        }
    }

    fun draw(c: Canvas, r: RectF, info: Info, alpha: Int) {
        val sizes = generateSequence(MAX_DP) { it - 1.5f }.takeWhile { it >= MIN_DP }.map { it * density }
        val size = sizes.firstOrNull { place(null, r, info, it, alpha) } ?: (MIN_DP * density)
        place(c, r, info, size, alpha)
    }

    /** Whether everything fits. */
    private fun place(c: Canvas?, r: RectF, info: Info, size: Float, alpha: Int): Boolean {
        var top = r.top
        info.status?.let { s ->
            val pad = size * 0.6f
            fun column(on: Canvas?) = Column(on, r.left + pad, r.top + pad * 0.8f, r.width() - 2 * pad, r.top + r.height() * 0.45f, size, alpha).apply {
                put(s, Color.WHITE, bold = true)
                if (info.statusMore.isNotEmpty()) put(info.statusMore, SOFT, 0.9f)
            }
            val bottom = column(null).y + pad * 0.8f
            if (c != null) {
                p.color = if (info.bad) Color.argb(alpha * 90 / 255, 235, 80, 70) else Color.argb(alpha * 36 / 255, 255, 255, 255)
                c.drawRoundRect(r.left, r.top, r.right, bottom, pad, pad, p)
                column(c)
            }
            top = bottom + size * 0.8f
        }
        val gap = size * 1.6f
        fun column(b: InfoBlock, x: Float, y: Float, w: Float, bottom: Float, on: Canvas? = c) = Column(on, x, y, w, bottom, size, alpha).apply { block(b) }
        val first = info.blocks.firstOrNull() ?: return true
        val second = info.blocks.getOrNull(1) ?: return column(first, r.left, top, r.width(), r.bottom).whole
        if (r.width() > 560 * density && r.width() > r.height() * 1.3f) {
            val w = (r.width() - gap) * 0.56f
            return column(first, r.left, top, w, r.bottom).whole and column(second, r.left + w + gap, top, r.width() - gap - w, r.bottom).whole
        }
        val kept = min(column(second, r.left, top, r.width(), r.bottom, null).y - top, (r.bottom - top) * 0.42f)
        val a = column(first, r.left, top, r.width(), r.bottom - kept - size)
        return a.whole and column(second, r.left, max(a.y, top) + size * 0.6f, r.width(), r.bottom).whole
    }

    private companion object {
        const val MAX_DP = 22f
        const val MIN_DP = 14f
        const val SOFT = 0xC8FFFFFF.toInt()
        const val FAINT = 0x96FFFFFF.toInt()
    }
}
