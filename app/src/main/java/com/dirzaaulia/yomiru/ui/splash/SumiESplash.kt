package com.dirzaaulia.yomiru.ui.splash

import android.content.Context
import android.graphics.Paint
import android.graphics.Path
import android.graphics.PathMeasure
import android.graphics.RadialGradient
import android.graphics.RectF
import android.graphics.Shader
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.Easing
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asAndroidPath
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.nativeCanvas
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.window.core.layout.WindowSizeClass
import androidx.window.core.layout.WindowSizeClass.Companion.HEIGHT_DP_MEDIUM_LOWER_BOUND
import androidx.window.core.layout.WindowSizeClass.Companion.WIDTH_DP_EXPANDED_LOWER_BOUND
import androidx.window.core.layout.WindowSizeClass.Companion.WIDTH_DP_MEDIUM_LOWER_BOUND
import com.dirzaaulia.yomiru.R
import org.xmlpull.v1.XmlPullParser
import kotlin.math.min

/**
 * 墨絵 splash: 本 「ほん」 is written stroke by stroke, then the ink dries.
 *
 * The geometry is not duplicated here — every contour is read at runtime out of
 * `vector_kanji_hon_ink`, whose five stroke paths trace the exact Mincho outline
 * used by the launcher icon, so the settled frame is the app icon itself.
 *
 * This is drawn in Compose rather than shipped as an AnimatedVectorDrawable
 * because the platform route proved unreliable: on Android 13+ the system splash
 * infers the AVD's duration and some OEM launchers only snapshot the icon rather
 * than animate it, and driving `AnimatedVectorDrawable.start()` directly still
 * left the animators unattached on Android 16.
 *
 * Stroke order is the canonical one for 本:
 *   1 一 upper crossbar    2 丨 vertical spine    3 丿 left falling sweep
 *   4 ㇏ right falling sweep    5 一 lower crossbar
 */
private const val VIEWPORT = 108f
private const val WRITE_MS = 2_600f
private const val FADE_MS = 420f
private const val TOTAL_MS = WRITE_MS + FADE_MS

/** Matches `windowSplashScreenBackground`; the mark is white, so it must stay dark. */
private val InkPaper = Color(0xFF050508)
private val Ink = Color(0xFFFFFFFF)

/** A brush stroke's place and shape on the timeline. */
private class Beat(val startMs: Int, val durationMs: Int, val easing: Easing) {
    fun progressAt(elapsedMs: Float): Float =
        ((elapsedMs - startMs) / durationMs).coerceIn(0f, 1f).let(easing::transform)
}

/**
 * The brush curves. A loaded brush bites slowly, is pulled faster, and is
 * released into a decelerating flick — a falling sweep is the other way round.
 */
private val Bite = CubicBezierEasing(0.30f, 0.04f, 0.45f, 0.70f)
private val Press = CubicBezierEasing(0.26f, 0.34f, 0.54f, 0.88f)
private val Sweep = CubicBezierEasing(0.45f, 0.02f, 0.68f, 0.56f)
private val PressOut = CubicBezierEasing(0.45f, 0.02f, 0.55f, 1.00f)
private val Lift = CubicBezierEasing(0.24f, 0.46f, 0.70f, 1.00f)
private val Bleed = CubicBezierEasing(0.42f, 0.00f, 0.34f, 1.00f)

private val BRACKETS = listOf(
    "bracket_left" to Beat(0, 240, Bite),
    "bracket_right" to Beat(70, 240, Bite),
)

/** One beat per stroke of 本, in writing order. */
private val STROKES = listOf(
    Beat(200, 300, Bite),    // 一 pressed, drawn right, tip lifted
    Beat(520, 340, Press),   // 丨 the weighted spine
    Beat(880, 280, Sweep),   // 丿 gravity carries it away
    Beat(1180, 320, PressOut), // ㇏ accelerating, then pressing out
    Beat(1520, 240, Lift),   // 一 the mark that makes 本
)

/** 飛白 — the gaps left when the bristles split. */
private val DRY = listOf(
    "dry_2a" to Beat(660, 200, Lift),
    "dry_2b" to Beat(760, 200, Lift),
    "dry_2c" to Beat(860, 200, Lift),
    "dry_3a" to Beat(1000, 150, Lift),
    "dry_3b" to Beat(1080, 150, Lift),
    "dry_3c" to Beat(1160, 150, Lift),
    "dry_4a" to Beat(1300, 180, Lift),
    "dry_4b" to Beat(1380, 180, Lift),
    "dry_4c" to Beat(1460, 180, Lift),
)

/** Ink pooled where the brush came to rest. */
private val BLOTS = listOf(
    "blot_a" to Beat(400, 280, Bite),
    "blot_b" to Beat(1300, 300, Bite),
    "blot_c" to Beat(700, 260, Bite),
)

/** The paper drinks the wet ink back in, closing the skips and settling the pools. */
private val BLEED_DRY = Beat(1760, 700, Bleed)
private val DRY_FADE = Beat(1820, 560, Bleed)
private val BLOT_DRY = Beat(1900, 620, Bleed)

/** A named contour parsed out of the vector, ready to be revealed. */
private class Contour(
    val path: Path,
    val strokeWidth: Float,
    val pivot: Pair<Float, Float>,
) {
    private val measure = PathMeasure(path, false)
    private val length = measure.length
    private val segment = Path()
    private val bounds = RectF().also { path.computeBounds(it, true) }

    val radius: Float = maxOf(bounds.width(), bounds.height()) / 2f

    /** Replaces [segment] with the leading [progress] of this contour. */
    fun reveal(progress: Float) {
        segment.rewind()
        if (progress <= 0f || length <= 0f) return
        measure.getSegment(0f, length * min(progress, 1f), segment, true)
        segment.close()
    }

    fun draw(canvas: android.graphics.Canvas, paint: Paint, progress: Float) {
        reveal(progress)
        if (segment.isEmpty) return
        canvas.drawPath(segment, paint)
    }
}

/** The mark is scaled to the form factor, per the responsive matrix. */
private fun sumiEMarkSize(windowSizeClass: WindowSizeClass): Dp = when {
    !windowSizeClass.isHeightAtLeastBreakpoint(HEIGHT_DP_MEDIUM_LOWER_BOUND) ->
        96.dp // Phone landscape — a short window cannot spare vertical room.

    windowSizeClass.isWidthAtLeastBreakpoint(WIDTH_DP_EXPANDED_LOWER_BOUND) -> 176.dp
    windowSizeClass.isWidthAtLeastBreakpoint(WIDTH_DP_MEDIUM_LOWER_BOUND) -> 152.dp
    else -> 128.dp
}

/**
 * Reads every named path out of [resId] together with its stroke width, plus the
 * pivot of the group it sits in. Keeping this in the drawable means the vector
 * stays the single source of truth for the mark.
 */
private fun readContours(resId: Int, context: Context): Map<String, Contour> {
    val out = LinkedHashMap<String, Contour>()
    val parser = context.resources.getXml(resId)
    var pivot = 0f to 0f
    var event = parser.eventType
    while (event != XmlPullParser.END_DOCUMENT) {
        if (event == XmlPullParser.START_TAG) {
            when (parser.name) {
                "group" -> pivot = parser.floatAttr("pivotX") to parser.floatAttr("pivotY")

                "path" -> {
                    val name = parser.getAttributeValue(null, "name")
                    val data = parser.getAttributeValue(null, "pathData")
                    val path = data?.let { PathParser().parsePathString(it).toPath().asAndroidPath() }
                    if (name != null && path != null) {
                        out[name] = Contour(
                            path = path,
                            strokeWidth = parser.floatAttr("strokeWidth"),
                            pivot = pivot,
                        )
                    }
                }
            }
        }
        event = parser.next()
    }
    return out
}

private fun XmlPullParser.floatAttr(name: String): Float =
    getAttributeValue(null, name)?.toFloatOrNull() ?: 0f

@Composable
fun SumiESplash(
    windowSizeClass: WindowSizeClass,
    onFinished: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val context = LocalContext.current
    val contours = remember { readContours(R.drawable.vector_kanji_hon_ink, context) }

    var elapsedMs by remember { mutableFloatStateOf(0f) }
    LaunchedEffect(Unit) {
        val origin = withFrameNanos { it }
        while (true) {
            elapsedMs = (withFrameNanos { it } - origin) / 1_000_000f
            if (elapsedMs >= TOTAL_MS) break
        }
        onFinished()
    }

    val markSize = sumiEMarkSize(windowSizeClass)
    Box(modifier = modifier.fillMaxSize().drawBehind {
        drawSumiE(contours, elapsedMs, markSize.toPx())
    })
}

private fun DrawScope.drawSumiE(
    contours: Map<String, Contour>,
    elapsedMs: Float,
    markPx: Float,
) {
    val paperAlpha = 1f - ((elapsedMs - WRITE_MS) / FADE_MS).coerceIn(0f, 1f)
    if (paperAlpha > 0.01f) {
        drawRect(InkPaper.copy(alpha = paperAlpha))
    }
    if (elapsedMs <= 0f) return

    val scale = markPx / VIEWPORT
    val canvas = drawContext.canvas.nativeCanvas
    canvas.save()
    canvas.translate((size.width - markPx) / 2f, (size.height - markPx) / 2f)
    canvas.scale(scale, scale)

    val fill = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.FILL
        color = Ink.toArgb()
    }
    val ink = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeCap = Paint.Cap.ROUND
        color = Ink.toArgb()
    }
    val bristle = Paint(Paint.ANTI_ALIAS_FLAG).apply {
        style = Paint.Style.STROKE
        strokeCap = Paint.Cap.ROUND
        color = InkPaper.toArgb()
    }
    val pool = Paint(Paint.ANTI_ALIAS_FLAG).apply { style = Paint.Style.FILL }

    // Wet ink spreading into the paper fibres.
    val bleedAlpha = 1f - BLEED_DRY.progressAt(elapsedMs)
    if (bleedAlpha > 0.01f) {
        ink.alpha = (0.18f * bleedAlpha * 255f).toInt().coerceIn(0, 255)
        STROKES.forEachIndexed { i, beat ->
            contours["bleed_${i + 1}"]?.let { contour ->
                ink.strokeWidth = contour.strokeWidth.coerceAtLeast(0.1f)
                contour.draw(canvas, ink, beat.progressAt(elapsedMs))
            }
        }
    }

    // The frame is laid down before the character is written.
    ink.alpha = 255
    BRACKETS.forEach { (key, beat) ->
        contours[key]?.let { contour ->
            ink.strokeWidth = contour.strokeWidth.coerceAtLeast(0.1f)
            contour.draw(canvas, ink, beat.progressAt(elapsedMs))
        }
    }

    // The five brush strokes, in writing order.
    STROKES.forEachIndexed { i, beat ->
        contours["stroke_${i + 1}"]?.draw(canvas, fill, beat.progressAt(elapsedMs))
    }

    // 飛白 — the streaks the split bristles leave behind.
    val dryAlpha = 0.5f * (1f - DRY_FADE.progressAt(elapsedMs))
    if (dryAlpha > 0.01f) {
        bristle.alpha = (dryAlpha * 255f).toInt().coerceIn(0, 255)
        DRY.forEach { (key, beat) ->
            contours[key]?.let { contour ->
                bristle.strokeWidth = contour.strokeWidth.coerceAtLeast(0.1f)
                contour.draw(canvas, bristle, beat.progressAt(elapsedMs))
            }
        }
    }

    // Ink pooled at the terminals.
    val blotAlpha = 0.9f * (1f - BLOT_DRY.progressAt(elapsedMs))
    if (blotAlpha > 0.01f) {
        BLOTS.forEach { (key, beat) ->
            val contour = contours[key] ?: return@forEach
            val progress = beat.progressAt(elapsedMs)
            if (progress <= 0f) return@forEach
            val radius = contour.radius * maxOf(progress, 0.2f)
            pool.alpha = (blotAlpha * 255f).toInt().coerceIn(0, 255)
            pool.shader = RadialGradient(
                contour.pivot.first,
                contour.pivot.second,
                radius,
                intArrayOf(0x60FFFFFF, 0x30FFFFFF, 0x00FFFFFF),
                floatArrayOf(0f, 0.5f, 1f),
                Shader.TileMode.CLAMP,
            )
            canvas.drawCircle(contour.pivot.first, contour.pivot.second, radius, pool)
        }
    }

    canvas.restore()
}
