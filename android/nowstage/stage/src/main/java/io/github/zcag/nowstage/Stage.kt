package io.github.zcag.nowstage

import android.graphics.Bitmap
import android.graphics.BlendMode
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.LinearGradient
import android.graphics.Matrix
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RadialGradient
import android.graphics.Rect
import android.graphics.RectF
import android.graphics.Shader
import android.graphics.Typeface
import android.text.Layout
import android.text.StaticLayout
import android.text.TextPaint
import android.text.TextUtils
import android.util.LruCache
import androidx.core.graphics.ColorUtils
import androidx.core.graphics.PathParser
import androidx.palette.graphics.Palette
import kotlin.math.abs
import kotlin.math.cos
import kotlin.math.exp
import kotlin.math.floor
import kotlin.math.max
import kotlin.math.min
import kotlin.math.sin

/**
 * Draws the now playing stage (art, song, progress, up next and scrolling lyrics) on any Canvas: the car's surface
 * or a phone View. Call [update] with new state, [draw] every frame; [animating] says whether the next frame should
 * come soon (a scroll or fade in flight) or can wait.
 */
class Stage {
    enum class Hit { ART, LYRICS, FLAG, TRANSLATE, INFO }

    private var w = 1
    private var h = 1
    private val area = Rect()
    private var state = NowState()
    private var shownKey: String? = null
    private var changedAt = 0L
    private var lastFrame = 0L
    private var scroll = -0.6f
    private var bg: Bitmap? = null
    private var oldBg: Bitmap? = null
    private var bgKey: Bitmap? = null
    private var artAccent = GOLD
    private val artRect = RectF()
    private val lyricRect = RectF()
    private val flagRect = RectF()
    private val translateRect = RectF()
    private val infoRect = RectF()
    private val layouts = LruCache<String, StaticLayout>(240)
    private val p = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG)
    private val fadePaint = Paint()

    var animating = true
        private set

    /** [StageMode.LYRICS] falls back to the song layout while there are no lyrics to show. */
    var mode = StageMode.LYRICS
        private set
    private var modeAt = 0L

    fun toggleMode(now: Long) { setMode(if (mode == StageMode.LYRICS) StageMode.SONG else StageMode.LYRICS, now) }

    fun setMode(m: StageMode, now: Long = 0L) { if (m != mode) { mode = m; modeAt = now } }

    private var infoOpen = false

    /** Opens or closes the info card; true when it is open now. */
    fun toggleInfo(now: Long): Boolean {
        infoOpen = !infoOpen
        modeAt = now
        return infoOpen
    }

    /** Pixels per dp of the target (surface dpi / 160); text never goes below a readable size in dp. */
    var density = 1f

    fun resize(width: Int, height: Int) { w = max(1, width); h = max(1, height); if (area.isEmpty || area.right > w || area.bottom > h) area.set(0, 0, w, h) }

    fun visible(r: Rect) { if (!r.isEmpty) area.set(r) }

    fun update(s: NowState) {
        val key = s.track?.key
        if (key != shownKey) {
            shownKey = key
            changedAt = s.at
            scroll = -0.6f
            infoOpen = false
        }
        if (s.track?.art !== bgKey) {
            bgKey = s.track?.art
            oldBg = bg
            bg = s.track?.art?.let(::blur)
            artAccent = s.track?.art?.let(::paletteAccent) ?: GOLD
        }
        state = s
    }

    private fun blur(b: Bitmap): Bitmap {
        val n = 48
        val src = Bitmap.createScaledBitmap(b.copy(Bitmap.Config.ARGB_8888, false), n, n, true)
        val px = IntArray(n * n)
        src.getPixels(px, 0, n, 0, 0, n, n)
        val tmp = IntArray(n * n)
        repeat(3) {
            boxPass(px, tmp, n, true)
            boxPass(tmp, px, n, false)
        }
        return Bitmap.createBitmap(px, n, n, Bitmap.Config.ARGB_8888)
    }

    private fun boxPass(from: IntArray, to: IntArray, n: Int, horizontal: Boolean) {
        val r = 5
        for (line in 0 until n) for (k in 0 until n) {
            var a = 0; var red = 0; var g = 0; var bl = 0
            for (o in -r..r) {
                val q = (k + o).coerceIn(0, n - 1)
                val c = if (horizontal) from[line * n + q] else from[q * n + line]
                a += c ushr 24; red += (c shr 16) and 255; g += (c shr 8) and 255; bl += c and 255
            }
            val w = 2 * r + 1
            val v = ((a / w) shl 24) or ((red / w) shl 16) or ((g / w) shl 8) or (bl / w)
            if (horizontal) to[line * n + k] = v else to[k * n + line] = v
        }
    }

    fun hit(x: Float, y: Float): Hit? = when {
        flagRect.contains(x, y) -> Hit.FLAG
        translateRect.contains(x, y) -> Hit.TRANSLATE
        infoRect.contains(x, y) -> Hit.INFO
        artRect.contains(x, y) -> Hit.ART
        lyricRect.contains(x, y) -> Hit.LYRICS
        else -> null
    }

    private val accent get() = brighten(state.accent ?: artAccent)

    fun draw(c: Canvas, now: Long) {
        val dt = if (lastFrame == 0L) 0.016f else ((now - lastFrame) / 1000f).coerceIn(0f, 0.25f)
        lastFrame = now
        val fade = ((now - changedAt) / 650f).coerceIn(0f, 1f)
        val ease = 1 - (1 - fade) * (1 - fade)
        background(c, now, ease)

        flagRect.setEmpty()
        translateRect.setEmpty()
        infoRect.setEmpty()
        val V = RectF(area)
        val wide = V.width() >= V.height() * 1.25f
        val t = state.track
        if (t == null) {
            idle(c, V)
            animating = false
            return
        }
        val pos = state.position(now)
        val switch = ((now - modeAt) / 320f).coerceIn(0f, 1f)
        val contentAlpha = (ease * (1 - (1 - switch) * (1 - switch)) * 255).toInt()
        val lyricsMoving = when {
            infoShown() || mode == StageMode.LYRICS && lyricsShown() -> lyricsLayout(c, V, t, pos, contentAlpha, dt)
            wide -> wideLayout(c, V, t, pos, contentAlpha, dt)
            else -> narrowLayout(c, V, t, pos, contentAlpha, dt)
        }
        animating = fade < 1f || switch < 1f || lyricsMoving
    }

    private fun background(c: Canvas, now: Long, ease: Float) {
        c.drawColor(Color.rgb(9, 9, 12))
        val dst = RectF(-w * 0.1f, -h * 0.1f, w * 1.1f, h * 1.1f)
        oldBg?.takeIf { ease < 1f }?.let { p.alpha = ((1 - ease) * 150).toInt(); c.drawBitmap(it, null, dst, p) }
        bg?.let { p.alpha = (ease * 150).toInt(); c.drawBitmap(it, null, dst, p) }
        p.alpha = 255
        p.color = Color.argb(70, 0, 0, 0)
        c.drawRect(0f, 0f, w.toFloat(), h.toFloat(), p)
        val tt = now / 1000f
        val a = accent
        p.shader = RadialGradient(w * (0.22f + 0.12f * sin(tt * 0.21f)), h * (0.28f + 0.14f * cos(tt * 0.17f)), max(w, h) * 0.7f,
            ColorUtils.setAlphaComponent(a, 70), Color.TRANSPARENT, Shader.TileMode.CLAMP)
        c.drawRect(0f, 0f, w.toFloat(), h.toFloat(), p)
        p.shader = RadialGradient(w * (0.85f + 0.08f * cos(tt * 0.13f)), h * (0.9f + 0.1f * sin(tt * 0.19f)), max(w, h) * 0.6f,
            ColorUtils.setAlphaComponent(ColorUtils.blendARGB(a, Color.BLUE, 0.35f), 40), Color.TRANSPARENT, Shader.TileMode.CLAMP)
        c.drawRect(0f, 0f, w.toFloat(), h.toFloat(), p)
        p.shader = LinearGradient(0f, 0f, 0f, h.toFloat(), Color.argb(90, 0, 0, 0), Color.argb(170, 0, 0, 0), Shader.TileMode.CLAMP)
        c.drawRect(0f, 0f, w.toFloat(), h.toFloat(), p)
        p.shader = null
    }

    private fun idle(c: Canvas, V: RectF) {
        val l = lay("Nothing playing", V.width() * 0.8f, V.height() * 0.07f, BOLD, 1, Layout.Alignment.ALIGN_CENTER)
        l.paint.color = Color.argb(200, 255, 255, 255)
        put(c, l, V.centerX() - l.width / 2f, V.centerY() - l.height / 2f)
    }

    /** Lyrics first: a slim header (art, song, time) and a hairline of progress, then the lyrics as large as the area allows. */
    private fun lyricsLayout(c: Canvas, V: RectF, t: Track, pos: Long, alpha: Int, dt: Float): Boolean {
        val pad = min(V.width(), V.height()) * 0.05f
        val hh = max(min(V.height() * 0.12f, V.width() * 0.13f), density * 44f)
        artRect.set(V.left + pad, V.top + pad * 0.8f, V.left + pad + hh, V.top + pad * 0.8f + hh)
        drawArt(c, t, artRect, alpha)
        val tx = artRect.right + pad * 0.6f
        val right = V.right - pad - buttons(c, V.right - pad, artRect.centerY(), hh * 0.9f, alpha)
        val timeW = if (t.durationMs > 0 && right - tx > hh * 4.4f) hh * 1.9f else 0f
        val tw = right - tx - timeW
        val titleSize = hh * 0.36f
        val sub = listOf(t.artist, t.source).filter(String::isNotEmpty).joinToString("  ·  ")
        val subSize = hh * 0.24f
        val blockH = titleSize * 1.25f + if (sub.isEmpty()) 0f else subSize * 1.3f
        var y = artRect.centerY() - blockH / 2
        val top = y
        y = title(c, t.title, tx, y, tw, titleSize, 1, alpha)
        if (sub.isNotEmpty()) y = text(c, sub, tx, y, tw, subSize, REGULAR, 1, 0xC8FFFFFF.toInt(), alpha)
        infoTap(tx, top, tw, y)
        if (timeW > 0) {
            text(c, clock(pos) + " / " + clock(t.durationMs), right - timeW, artRect.centerY() - subSize * 0.65f, timeW, subSize, MEDIUM, 1,
                0xA0FFFFFF.toInt(), alpha, align = Layout.Alignment.ALIGN_OPPOSITE)
        }
        if (t.durationMs > 0) {
            bar(c, V.left + pad, artRect.bottom + pad * 0.6f, V.width() - 2 * pad, max(3f, density * 2.5f), pos, t.durationMs, alpha)
        }
        lyricRect.set(V.left + pad, artRect.bottom + pad * 1.1f, V.right - pad, V.bottom)
        if (infoShown()) {
            infoRect.set(lyricRect)
            val r = RectF(lyricRect.left, lyricRect.top + pad * 0.3f, lyricRect.right, lyricRect.bottom - pad)
            InfoCard(density, accent) { s, w, size, bold, lines -> lay(s, w, size, if (bold) MEDIUM else REGULAR, lines) }.draw(c, r, state.info!!, alpha)
            return false
        }
        return lyricsOrSchedule(c, lyricRect, t, pos, min(lyricRect.height() * 0.2f, lyricRect.width() * if (V.height() > V.width()) 0.125f else 0.1f), alpha, dt)
    }

    private fun wideLayout(c: Canvas, V: RectF, t: Track, pos: Long, alpha: Int, dt: Float): Boolean {
        val pad = V.height() * 0.06f
        val leftW = min(V.height() * 0.64f, V.width() * 0.4f)
        val buttonSize = max(V.height() * 0.11f, density * 48f)
        val art = min(leftW - if (state.flagged != null || state.translated != null) buttonSize * PITCH else 0f, V.height() * 0.44f)
        artRect.set(V.left + pad, V.top + pad, V.left + pad + art, V.top + pad + art)
        drawArt(c, t, artRect, alpha)
        buttons(c, artRect.left + leftW, artRect.top + buttonSize / 2, buttonSize, alpha, stacked = true)
        var y = artRect.bottom + pad * 0.55f
        val tw = leftW
        val top = y
        y = title(c, t.title, artRect.left, y, tw, V.height() * 0.052f, 2, alpha)
        if (t.artist.isNotEmpty()) y = text(c, t.artist, artRect.left, y + V.height() * 0.006f, tw, V.height() * 0.034f, REGULAR, 1, 0xD0FFFFFF.toInt(), alpha)
        infoTap(artRect.left, top, tw, y)
        val src = listOfNotNull(t.source.ifEmpty { null }, t.label.takeIf { lyricsShown() }).joinToString("  ·  ").uppercase()
        if (src.isNotEmpty()) y = text(c, src, artRect.left, y + V.height() * 0.012f, tw, V.height() * 0.022f, MEDIUM, 1, accent, alpha, 0.14f)
        if (t.durationMs > 0) progress(c, artRect.left, y + V.height() * 0.03f, tw, V.height(), pos, t.durationMs, alpha)
        if (lyricsShown()) state.upNext.firstOrNull()?.let { upNext(c, it, artRect.left, V.bottom - pad - V.height() * 0.07f, tw, V.height(), alpha) }

        lyricRect.set(V.left + pad * 2 + leftW, V.top, V.right - pad, V.bottom)
        return lyricsOrSchedule(c, lyricRect, t, pos, min(V.height() * 0.1f, lyricRect.width() * 0.11f), alpha, dt)
    }

    private fun narrowLayout(c: Canvas, V: RectF, t: Track, pos: Long, alpha: Int, dt: Float): Boolean {
        val pad = min(V.width(), V.height()) * 0.05f
        val art = min(V.height() * 0.2f, V.width() * 0.26f)
        artRect.set(V.left + pad, V.top + pad, V.left + pad + art, V.top + pad + art)
        drawArt(c, t, artRect, alpha)
        val tx = artRect.right + pad * 0.8f
        val size = max(art * 0.42f, density * 48f)
        val top0 = artRect.centerY() - if (state.flagged != null && state.translated != null) size * PITCH / 2 else 0f
        val tw = V.right - pad - buttons(c, V.right - pad, top0, size, alpha, stacked = true) - tx
        var y = artRect.top + art * 0.06f
        val titleTop = y
        y = title(c, t.title, tx, y, tw, art * 0.24f, 2, alpha)
        if (t.artist.isNotEmpty()) y = text(c, t.artist, tx, y + art * 0.02f, tw, art * 0.16f, REGULAR, 1, 0xD0FFFFFF.toInt(), alpha)
        infoTap(tx, titleTop, tw, y)
        val src = listOfNotNull(t.source.ifEmpty { null }, t.label.takeIf { lyricsShown() }).joinToString("  ·  ").uppercase()
        if (src.isNotEmpty()) text(c, src, tx, y + art * 0.04f, tw, art * 0.11f, MEDIUM, 1, accent, alpha, 0.14f)
        var top = artRect.bottom + pad * 0.8f
        if (t.durationMs > 0) {
            progress(c, V.left + pad, top, V.width() - 2 * pad, V.height(), pos, t.durationMs, alpha)
            top += V.height() * 0.045f + pad * 0.6f
        }
        var bottom = V.bottom - pad * 0.5f
        val next = state.upNext.firstOrNull()
        if (next != null && lyricsShown()) {
            val nh = max(V.height() * 0.06f, density * 40f)
            p.color = Color.argb((alpha * 0.12f).toInt(), 255, 255, 255)
            c.drawRect(V.left + pad, bottom - nh - pad * 0.3f, V.right - pad, bottom - nh - pad * 0.3f + max(1f, density), p)
            upNext(c, next, V.left + pad, bottom - nh, V.width() - 2 * pad, V.height(), alpha)
            bottom -= nh + pad * 0.5f
        }
        lyricRect.set(V.left + pad, top, V.right - pad, bottom)
        return lyricsOrSchedule(c, lyricRect, t, pos, min(V.height() * 0.085f, V.width() * 0.11f), alpha, dt)
    }

    private fun drawArt(c: Canvas, t: Track, r: RectF, alpha: Int) {
        val radius = r.width() * 0.06f
        p.alpha = alpha
        p.color = ColorUtils.setAlphaComponent(accent, (alpha * 0.45f).toInt())
        p.setShadowLayer(r.width() * 0.12f, 0f, r.width() * 0.03f, ColorUtils.setAlphaComponent(accent, (alpha * 0.5f).toInt()))
        c.drawRoundRect(r, radius, radius, p)
        p.clearShadowLayer()
        val art = t.art
        if (art != null) {
            c.save()
            val path = Path().apply { addRoundRect(r, radius, radius, Path.Direction.CW) }
            c.clipPath(path)
            p.color = Color.rgb(16, 16, 20); p.alpha = alpha
            c.drawRect(r, p)
            p.alpha = alpha
            c.drawBitmap(art, null, fit(art, r), p)
            c.restore()
        } else {
            p.color = ColorUtils.blendARGB(accent, Color.BLACK, 0.6f); p.alpha = alpha
            c.drawRoundRect(r, radius, radius, p)
            text(c, "♪", r.left, r.centerY() - r.height() * 0.25f, r.width(), r.height() * 0.4f, BOLD, 1, Color.WHITE, alpha, align = Layout.Alignment.ALIGN_CENTER)
        }
        if (!state.playing) {
            p.color = Color.argb((alpha * 0.55f).toInt(), 0, 0, 0)
            c.drawRoundRect(r, radius, radius, p)
            val s = r.width() * 0.09f
            p.color = Color.argb(alpha, 255, 255, 255)
            c.drawRoundRect(r.centerX() - s * 1.1f, r.centerY() - s * 1.4f, r.centerX() - s * 0.3f, r.centerY() + s * 1.4f, s * 0.2f, s * 0.2f, p)
            c.drawRoundRect(r.centerX() + s * 0.3f, r.centerY() - s * 1.4f, r.centerX() + s * 1.1f, r.centerY() + s * 1.4f, s * 0.2f, s * 0.2f, p)
        }
        p.alpha = 255
    }

    private fun infoShown() = infoOpen && state.info != null

    /** The title, with a small info mark after it when there is more to tell. */
    private fun title(c: Canvas, s: String, x: Float, y: Float, width: Float, size0: Float, lines: Int, alpha: Int): Float {
        if (state.info == null) return text(c, s, x, y, width, size0, BOLD, lines, Color.WHITE, alpha)
        val size = max(size0, minText(BOLD, 0f))
        val d = size * 0.85f
        val w = width - d * 1.5f
        val end = text(c, s, x, y, w, size, BOLD, lines, Color.WHITE, alpha)
        val l = lay(s, w, size, BOLD, lines)
        val row = l.lineCount - 1
        val cx = x + l.getLineRight(row) + d
        val cy = y + (l.getLineTop(row) + l.getLineBottom(row)) / 2f
        val u = d / 24
        p.color = if (infoOpen) ColorUtils.setAlphaComponent(accent, alpha) else Color.argb((alpha * 0.6f).toInt(), 255, 255, 255)
        p.style = Paint.Style.STROKE
        p.strokeWidth = 2.2f * u
        p.strokeCap = Paint.Cap.ROUND
        c.drawCircle(cx, cy, 10 * u, p)
        c.drawLine(cx, cy - 0.5f * u, cx, cy + 5 * u, p)
        p.style = Paint.Style.FILL
        c.drawCircle(cx, cy - 4.8f * u, 1.5f * u, p)
        return end
    }

    /** The title and what is under it open the info card: too small a mark to aim at while driving. */
    private fun infoTap(x: Float, top: Float, width: Float, bottom: Float) {
        if (state.info == null) return
        val grow = max(0f, density * 56f - (bottom - top)) / 2
        infoRect.set(x, top - grow, x + width, bottom + grow)
    }

    /**
     * The flag and translate buttons, those the source offers, the first's right edge at [right] and the next to its left,
     * or under it when [stacked]; returns the width they took. Drawn here and not in the car's action strip, which hides
     * after a few seconds, so each is always one tap away.
     */
    private fun buttons(c: Canvas, right: Float, cy: Float, size0: Float, alpha: Int, stacked: Boolean = false): Float {
        val size = max(size0, density * 48f)
        val offered = listOfNotNull(
            state.flagged?.let { on -> flagRect to { r: RectF -> button(c, r, if (state.flagFailed) FLAG_OFF_ICON else FLAG_ICON, on, alpha, filled = true) } },
            state.translated?.let { on -> translateRect to { r: RectF -> button(c, r, TRANSLATE_ICON, on, alpha) } },
        )
        for ((i, b) in offered.withIndex()) {
            val x = if (stacked) right else right - i * size * PITCH
            val y = if (stacked) cy + i * size * PITCH else cy
            val r = RectF(x - size, y - size / 2, x, y + size / 2)
            b.first.set(r)
            b.first.inset(-size * (PITCH - 1) / 2, -size * (PITCH - 1) / 2)
            b.second(r)
        }
        return size * PITCH * if (stacked) min(1, offered.size) else offered.size
    }

    /** A round button with an icon of a 24 by 24 grid: lit in the accent while [on], its icon solid too if [filled]. */
    private fun button(c: Canvas, r: RectF, icon: Path, on: Boolean, alpha: Int, filled: Boolean = false) {
        p.color = if (on) ColorUtils.setAlphaComponent(accent, alpha) else Color.argb((alpha * 0.12f).toInt(), 255, 255, 255)
        c.drawOval(r, p)
        val u = r.width() * 0.5f / 24
        val shape = Path(icon).apply { transform(Matrix().apply { setScale(u, u); postTranslate(r.centerX() - 12 * u, r.centerY() - 12 * u) }) }
        p.color = if (on) Color.argb(alpha, 16, 16, 20) else Color.argb((alpha * 0.85f).toInt(), 255, 255, 255)
        p.style = if (on && filled) Paint.Style.FILL_AND_STROKE else Paint.Style.STROKE
        p.strokeWidth = 2.2f * u
        p.strokeCap = Paint.Cap.ROUND
        p.strokeJoin = Paint.Join.ROUND
        c.drawPath(shape, p)
        p.style = Paint.Style.FILL
    }

    private fun progress(c: Canvas, x: Float, y: Float, width: Float, vh: Float, pos: Long, dur: Long, alpha: Int) {
        bar(c, x, y, width, max(4f, vh * 0.008f), pos, dur, alpha)
        val sz = vh * 0.022f
        text(c, clock(pos), x, y + vh * 0.018f, width / 2, sz, MEDIUM, 1, 0xA0FFFFFF.toInt(), alpha)
        text(c, "-" + clock(max(0, dur - pos)), x + width / 2, y + vh * 0.018f, width / 2, sz, MEDIUM, 1, 0xA0FFFFFF.toInt(), alpha, align = Layout.Alignment.ALIGN_OPPOSITE)
    }

    private fun bar(c: Canvas, x: Float, y: Float, width: Float, hgt: Float, pos: Long, dur: Long, alpha: Int) {
        val f = (pos.toFloat() / dur).coerceIn(0f, 1f)
        p.color = Color.argb((alpha * 0.22f).toInt(), 255, 255, 255)
        c.drawRoundRect(x, y, x + width, y + hgt, hgt / 2, hgt / 2, p)
        p.color = ColorUtils.setAlphaComponent(accent, alpha)
        c.drawRoundRect(x, y, x + max(hgt, width * f), y + hgt, hgt / 2, hgt / 2, p)
    }

    private fun upNext(c: Canvas, n: Track, x: Float, y: Float, width: Float, vh: Float, alpha: Int) {
        val head = "UP NEXT" + n.timing().ifEmpty { null }?.let { "  ·  $it" }.orEmpty()
        val yy = text(c, head, x, y, width, vh * 0.021f, MEDIUM, 1, accent, alpha, 0.16f)
        text(c, n.line(), x, yy + vh * 0.006f, width, vh * 0.03f, REGULAR, 1, 0xE0FFFFFF.toInt(), alpha)
    }

    private fun lyricsShown() = state.showLyrics && state.lyrics?.lines?.isNotEmpty() == true

    private fun lyricsOrSchedule(c: Canvas, r: RectF, t: Track, pos: Long, base: Float, alpha: Int, dt: Float): Boolean {
        val l = state.lyrics
        if (lyricsShown() && l != null) return lyrics(c, r, l, t, pos, base, alpha, dt)
        schedule(c, r, t, base, alpha)
        return false
    }

    private fun lyrics(c: Canvas, r: RectF, l: Lyrics, t: Track, pos: Long, base: Float, alpha: Int, dt: Float): Boolean {
        @Suppress("NAME_SHADOWING") val base = max(base, density * 28f)
        val target = if (l.timed) l.index(pos).let { if (it < 0) -0.7f else it.toFloat() } else l.estimate(pos, t.durationMs)
        if (abs(target - scroll) > 6) scroll = target
        scroll += (target - scroll) * (1 - exp(-dt / 0.2f))
        val moving = abs(target - scroll) > 0.002f
        if (!moving) scroll = target
        val f = scroll

        val width = r.width()
        val gap = base * 0.38f
        fun scaleOf(i: Int) = if (!l.timed) 0.8f else 1f - (1f - SMALL) * min(abs(i - f), 1f)
        fun layOf(i: Int, sc: Float): StaticLayout = lay(l.lines[i].text.ifBlank { "♪" }, when { !l.timed -> width / 0.8f; sc > 0.86f -> width; else -> width / 0.86f }, base, BOLD, 4)
        val lays = l.lines.indices.map { layOf(it, scaleOf(it)) }
        fun subOf(i: Int) = l.lines[i].sub?.takeIf { it.isNotBlank() }?.let { lay(it, width, base * 0.5f, REGULAR, 3) }
        fun subShown(i: Int) = if (!l.timed) 1f else (1f - abs(i - f) * 2f).coerceIn(0f, 1f)
        val subs = l.lines.indices.map(::subOf)
        val tops = FloatArray(l.lines.size)
        val hs = FloatArray(l.lines.size)
        var acc = 0f
        for (i in l.lines.indices) {
            val sc = scaleOf(i)
            val extra = if (speakerShown(l, i) != null) base * 0.46f else 0f
            tops[i] = acc + extra
            hs[i] = lays[i].height * sc + (subs[i]?.let { (it.height + base * 0.12f) * subShown(i) } ?: 0f)
            acc += extra + hs[i] + gap * (0.6f + 0.4f * sc)
        }
        fun center(i: Int) = tops[i] + hs[i] / 2
        val cy = when {
            f <= 0f -> center(0) + f * (hs[0] + gap)
            f >= l.lines.size - 1 -> center(l.lines.size - 1)
            else -> { val i = floor(f).toInt(); center(i) + (center(i + 1) - center(i)) * (f - i) }
        }
        val dy = r.top + r.height() * 0.4f - cy

        val saved = c.saveLayer(r.left - base, r.top, r.right + base, r.bottom, null)
        for (i in l.lines.indices) {
            val top = tops[i] + dy
            if (top > r.bottom || top + hs[i] < r.top) continue
            val d = abs(i - f)
            val past = i < f
            var a = if (!l.timed) 0.86f else if (d < 1) 1f - 0.5f * d else max(0.14f, 0.5f - (d - 1) * 0.13f)
            if (past && l.timed && d >= 0.5f) a *= 0.75f
            val sc = scaleOf(i)
            speakerShown(l, i)?.let { sp ->
                text(c, sp.uppercase(), r.left, top - base * 0.44f, width, base * 0.3f, MEDIUM, 1, accent, (alpha * max(a, 0.45f)).toInt(), 0.14f)
            }
            val lay = lays[i]
            lay.paint.color = Color.WHITE
            val words = l.lines[i].words
            lay.paint.alpha = (alpha * a * if (words.isEmpty()) 1f else 1f - UNSUNG * (1f - d).coerceIn(0f, 1f)).toInt()
            val lit = if (l.timed) (1 - d * 1.6f).coerceIn(0f, 1f) else 0f
            if (lit > 0f) lay.paint.setShadowLayer(base * 0.55f, 0f, 0f, ColorUtils.setAlphaComponent(accent, (alpha * 0.7f * lit).toInt()))
            else lay.paint.setShadowLayer(base * 0.12f, 0f, base * 0.04f, Color.argb((alpha * 0.5f * a).toInt(), 0, 0, 0))
            c.save()
            c.translate(r.left, top)
            c.scale(sc, sc, 0f, 0f)
            lay.draw(c)
            lay.paint.clearShadowLayer()
            if (lit > 0f) sungWords(c, lay, words, pos, (alpha * a * lit).toInt())
            c.restore()
            val sub = subs[i]
            val k = subShown(i)
            if (sub != null && k > 0f) {
                sub.paint.color = Color.WHITE
                sub.paint.alpha = (alpha * 0.78f * k * a).toInt()
                put(c, sub, r.left, top + lay.height * sc + base * 0.12f)
            }
        }
        val fadeH = r.height() * 0.2f
        fadePaint.blendMode = BlendMode.DST_IN
        fadePaint.shader = LinearGradient(0f, r.top, 0f, r.top + fadeH, Color.TRANSPARENT, Color.BLACK, Shader.TileMode.CLAMP)
        c.drawRect(r.left - base, r.top, r.right + base, r.top + fadeH, fadePaint)
        fadePaint.shader = LinearGradient(0f, r.bottom - fadeH, 0f, r.bottom, Color.BLACK, Color.TRANSPARENT, Shader.TileMode.CLAMP)
        c.drawRect(r.left - base, r.bottom - fadeH, r.right + base, r.bottom, fadePaint)
        c.restoreToCount(saved)

        val note = if (l.timed) null else "Lyrics not timed to this cut"
        note?.let { text(c, it, r.left, r.bottom - base * 0.55f, width, base * 0.3f, REGULAR, 1, 0x80FFFFFF.toInt(), alpha) }
        val singing = if (l.timed) l.lines.getOrNull(l.index(pos))?.words?.lastOrNull() else null
        return moving || singing != null && pos < singing.endMs
    }

    /** The words of a line sung so far, lit over it, the one being sung as far as it is, with a soft edge. */
    private fun sungWords(c: Canvas, lay: StaticLayout, words: List<LyricWord>, pos: Long, alpha: Int) {
        val white = Color.argb(alpha, 255, 255, 255)
        var from = 0
        for (w in words) {
            val end = from + w.text.trimEnd().length
            val f = w.sung(pos)
            if (f <= 0f || end > lay.text.length) return
            var done = 0f
            for (row in lay.getLineForOffset(from)..lay.getLineForOffset(max(from, end - 1))) {
                val a = max(from, lay.getLineStart(row))
                val b = min(end, lay.getLineEnd(row))
                if (b <= a) continue
                val share = (b - a).toFloat() / (end - from)
                val part = ((f - done) / share).coerceIn(0f, 1f)
                done += share
                if (part <= 0f) break
                val rtl = lay.isRtlCharAt(a)
                val x0 = lay.getPrimaryHorizontal(a)
                val x1 = if (b < lay.getLineVisibleEnd(row)) lay.getPrimaryHorizontal(b) else if (rtl) lay.getLineLeft(row) else lay.getLineRight(row)
                if (part < 1f) {
                    val edge = x0 + (x1 - x0) * part * (1 + SOFT)
                    lay.paint.shader = LinearGradient(edge - (x1 - x0) * SOFT, 0f, edge, 0f, white, Color.TRANSPARENT, Shader.TileMode.CLAMP)
                    lay.paint.alpha = 255
                } else {
                    lay.paint.color = white
                }
                c.save()
                c.clipRect(min(x0, x1), lay.getLineTop(row).toFloat(), max(x0, x1), lay.getLineBottom(row).toFloat())
                lay.draw(c)
                c.restore()
                lay.paint.shader = null
            }
            from += w.text.length
        }
    }

    private fun speakerShown(l: Lyrics, i: Int): String? {
        val sp = l.lines[i].speaker ?: return null
        return if (i > 0 && l.lines[i - 1].speaker == sp) null else sp
    }

    /** No lyrics on screen: the song is already in the header, so this is what kind of item it is and what follows. */
    private fun schedule(c: Canvas, r: RectF, t: Track, base0: Float, alpha: Int) {
        val base = max(base0, density * 26f)
        var y = r.top + r.height() * 0.08f
        val label = when {
            !state.showLyrics -> "Lyrics hidden"
            t.label != null -> t.label
            state.lyrics?.lines?.isEmpty() == true -> "No lyrics for this one"
            else -> "On air"
        }
        y = text(c, label, r.left, y, r.width(), base * 0.95f, BOLD, 2, ColorUtils.setAlphaComponent(accent, 235), alpha) + base * 0.9f
        val next = state.upNext.take(4)
        if (next.isEmpty()) return
        y = text(c, "COMING UP", r.left, y, r.width(), base * 0.34f, MEDIUM, 1, 0x90FFFFFF.toInt(), alpha, 0.18f) + base * 0.35f
        for ((i, n) in next.withIndex()) {
            if (y > r.bottom - base * 1.4f) break
            val big = i == 0
            val size = if (big) base * 0.72f else base * 0.5f
            p.color = ColorUtils.setAlphaComponent(accent, if (big) alpha else alpha / 2)
            c.drawCircle(r.left + base * 0.14f, y + size * 0.62f, base * (if (big) 0.11f else 0.08f), p)
            val yy = text(c, n.line(), r.left + base * 0.5f, y, r.width() - base * 0.5f, size, if (big) BOLD else REGULAR, 2,
                if (big) Color.WHITE else 0xD8FFFFFF.toInt(), alpha)
            y = text(c, n.timing(), r.left + base * 0.5f, yy + base * 0.04f, r.width(), base * 0.32f, REGULAR, 1, 0x90FFFFFF.toInt(), alpha) + base * 0.42f
        }
    }

    private fun text(c: Canvas, s: String, x: Float, y: Float, width: Float, size: Float, face: Typeface, lines: Int, color: Int, alpha: Int,
                     spacing: Float = 0f, align: Layout.Alignment = Layout.Alignment.ALIGN_NORMAL): Float {
        if (s.isEmpty() || width <= 4) return y
        val l = lay(s, width, max(size, minText(face, spacing)), face, lines, align, spacing)
        l.paint.color = color
        l.paint.alpha = Color.alpha(color) * alpha / 255
        put(c, l, x, y)
        return y + l.height
    }

    private fun minText(face: Typeface, spacing: Float) = density * when {
        spacing > 0f -> 11f
        face === BOLD -> 18f
        else -> 14f
    }

    private fun put(c: Canvas, l: StaticLayout, x: Float, y: Float) { c.save(); c.translate(x, y); l.draw(c); c.restore() }

    private fun lay(s: String, width: Float, size: Float, face: Typeface, lines: Int, align: Layout.Alignment = Layout.Alignment.ALIGN_NORMAL, spacing: Float = 0f): StaticLayout {
        val k = "$s|${width.toInt()}|${size.toInt()}|${System.identityHashCode(face)}|$lines|$align|$spacing"
        layouts.get(k)?.let { return it }
        val tp = TextPaint(Paint.ANTI_ALIAS_FLAG).apply { textSize = size; typeface = face; letterSpacing = spacing }
        return StaticLayout.Builder.obtain(s, 0, s.length, tp, width.toInt())
            .setAlignment(align).setMaxLines(lines).setEllipsize(TextUtils.TruncateAt.END)
            .setLineSpacing(0f, 1.04f).setBreakStrategy(Layout.BREAK_STRATEGY_BALANCED).build()
            .also { layouts.put(k, it) }
    }

    private fun fit(b: Bitmap, box: RectF): RectF {
        val s = max(box.width() / b.width, box.height() / b.height)
        val bw = b.width * s
        val bh = b.height * s
        return RectF(box.centerX() - bw / 2, box.centerY() - bh / 2, box.centerX() + bw / 2, box.centerY() + bh / 2)
    }

    private fun clock(ms: Long): String { val s = ms / 1000; return "%d:%02d".format(s / 60, s % 60) }


    companion object {
        private val BOLD = Typeface.create("sans-serif-condensed", Typeface.BOLD)
        private val MEDIUM = Typeface.create("sans-serif-medium", Typeface.NORMAL)
        private val REGULAR = Typeface.create("sans-serif", Typeface.NORMAL)
        private const val GOLD = 0xFFE8B04B.toInt()
        private const val SMALL = 0.66f
        private const val UNSUNG = 0.52f
        private const val SOFT = 0.25f
        private const val PITCH = 1.2f
        private val FLAG_ICON = PathParser.createPathFromPathData("M5.5 20.5V3.5H18.5L16 8L18.5 12.5H5.5")
        private val FLAG_OFF_ICON = PathParser.createPathFromPathData("M5.5 20.5V6.5M8 3.5H18.5L16 8L18.5 12.5H17M5.5 12.5H11M2.5 3.5L19.5 20.5")
        private val TRANSLATE_ICON = PathParser.createPathFromPathData(
            "M4 5h9M8.5 3v2M6 5c.6 3.2 2.8 5.8 6 7.5M11 5c-.6 3.4-3.2 6.4-7 8M12.5 21l4-10 4 10M14 17.5h5")

        fun paletteAccent(b: Bitmap): Int {
            val pal = Palette.from(b).maximumColorCount(16).generate()
            return (pal.vibrantSwatch ?: pal.lightVibrantSwatch ?: pal.dominantSwatch)?.rgb ?: GOLD
        }

        fun brighten(color: Int): Int {
            val hsl = FloatArray(3)
            ColorUtils.colorToHSL(color, hsl)
            hsl[2] = hsl[2].coerceIn(0.58f, 0.74f)
            hsl[1] = max(hsl[1], 0.55f)
            return ColorUtils.HSLToColor(hsl)
        }
    }
}
