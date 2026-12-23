package com.pokemno.client.feature.world

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.math.MathUtils
import com.badlogic.gdx.math.Matrix4
import com.badlogic.gdx.utils.Disposable
import com.badlogic.gdx.utils.viewport.Viewport
import kotlin.math.sin
import kotlin.math.sqrt

/**
 * Overworld weather particles (PBH WEATHER_* values), drawn in screen space over the lightmap.
 * Uses a fixed particle pool, so no allocations happen per frame.
 */
class WorldWeatherRenderer : Disposable {
    private enum class Kind { NONE, RAIN, ASH, SAND, FOG }

    private val maxParticles = 220
    private val px = FloatArray(maxParticles)
    private val py = FloatArray(maxParticles)
    private val pv = FloatArray(maxParticles)   // speed multiplier
    private val pp = FloatArray(maxParticles)   // phase / size seed
    private var activeKind = Kind.NONE
    private var fogDiagonal = false
    private var thunder = false
    private var flash = 0f
    private var nextFlashIn = 6f
    private var time = 0f

    private val screenProjection = Matrix4()
    private val color = Color()
    private val pixel: Texture = Pixmap(1, 1, Pixmap.Format.RGBA8888).let { pm ->
        pm.setColor(Color.WHITE)
        pm.fill()
        Texture(pm).also { pm.dispose() }
    }
    private val soft: Texture = Pixmap(64, 64, Pixmap.Format.RGBA8888).let { pm ->
        val c = 31.5f
        for (y in 0 until 64) for (x in 0 until 64) {
            val d = (sqrt((x - c) * (x - c) + (y - c) * (y - c)) / c).coerceIn(0f, 1f)
            pm.setColor(1f, 1f, 1f, (1f - d) * (1f - d))
            pm.drawPixel(x, y)
        }
        Texture(pm).also { it.setFilter(Texture.TextureFilter.Linear, Texture.TextureFilter.Linear); pm.dispose() }
    }

    private fun kindFor(weather: String): Kind = when (weather) {
        "WEATHER_RAIN", "WEATHER_RAIN_THUNDERSTORM", "WEATHER_DOWNPOUR" -> Kind.RAIN
        "WEATHER_VOLCANIC_ASH" -> Kind.ASH
        "WEATHER_SANDSTORM" -> Kind.SAND
        "WEATHER_FOG_HORIZONTAL", "WEATHER_FOG_DIAGONAL" -> Kind.FOG
        else -> Kind.NONE
    }

    private fun configure(weather: String, w: Float, h: Float) {
        val kind = kindFor(weather)
        thunder = weather == "WEATHER_RAIN_THUNDERSTORM" || weather == "WEATHER_DOWNPOUR"
        fogDiagonal = weather == "WEATHER_FOG_DIAGONAL"
        if (kind == activeKind) return
        activeKind = kind
        flash = 0f
        for (i in 0 until maxParticles) {
            px[i] = MathUtils.random(0f, w)
            py[i] = MathUtils.random(0f, h)
            pv[i] = MathUtils.random(0.7f, 1.3f)
            pp[i] = MathUtils.random(0f, MathUtils.PI2)
        }
    }

    /** Ambient multiplier fed into the lightmap (WEATHER_SHADE dims the map slightly). */
    fun ambientScale(weather: String): Float = if (weather == "WEATHER_SHADE") 0.82f else 1f

    fun render(batch: SpriteBatch, viewport: Viewport, weather: String, delta: Float) {
        val w = viewport.worldWidth
        val h = viewport.worldHeight
        configure(weather, w, h)
        if (activeKind == Kind.NONE) return
        viewport.apply()
        time += delta
        screenProjection.setToOrtho2D(0f, 0f, w, h)
        batch.projectionMatrix = screenProjection
        batch.begin()
        when (activeKind) {
            Kind.RAIN -> drawRain(batch, w, h, delta)
            Kind.ASH -> drawAsh(batch, w, h, delta)
            Kind.SAND -> drawSand(batch, w, h, delta)
            Kind.FOG -> drawFog(batch, w, h)
            Kind.NONE -> Unit
        }
        batch.color = Color.WHITE
        batch.end()
    }

    private fun count(fraction: Float) = (maxParticles * fraction).toInt().coerceIn(1, maxParticles)

    private fun drawRain(batch: SpriteBatch, w: Float, h: Float, delta: Float) {
        val n = if (thunder) maxParticles else count(0.7f)
        color.set(0.72f, 0.82f, 1f, 0.55f)
        batch.color = color
        for (i in 0 until n) {
            px[i] -= 260f * pv[i] * delta
            py[i] -= 980f * pv[i] * delta
            if (py[i] < -20f || px[i] < -20f) {
                py[i] = h + MathUtils.random(0f, 40f)
                px[i] = MathUtils.random(0f, w + 280f)
            }
            batch.draw(pixel, px[i], py[i], 0f, 0f, 2f, 18f * pv[i], 1f, 1f, -14f, 0, 0, 1, 1, false, false)
        }
        if (thunder) {
            nextFlashIn -= delta
            if (nextFlashIn <= 0f) {
                flash = 0.55f
                nextFlashIn = MathUtils.random(5f, 14f)
            }
            if (flash > 0f) {
                color.set(1f, 1f, 1f, flash)
                batch.color = color
                batch.draw(pixel, 0f, 0f, w, h)
                flash = (flash - delta * 1.6f).coerceAtLeast(0f)
            }
        }
    }

    private fun drawAsh(batch: SpriteBatch, w: Float, h: Float, delta: Float) {
        val n = count(0.6f)
        color.set(0.78f, 0.75f, 0.74f, 0.8f)
        batch.color = color
        for (i in 0 until n) {
            py[i] -= 38f * pv[i] * delta
            px[i] += sin(time * 0.9f + pp[i]) * 22f * delta + 6f * delta
            if (py[i] < -6f) { py[i] = h + 6f; px[i] = MathUtils.random(0f, w) }
            if (px[i] > w + 6f) px[i] = -6f
            val s = 2f + pv[i] * 2f
            batch.draw(pixel, px[i], py[i], s, s)
        }
    }

    private fun drawSand(batch: SpriteBatch, w: Float, h: Float, delta: Float) {
        color.set(0.80f, 0.58f, 0.22f, 0.12f)
        batch.color = color
        batch.draw(pixel, 0f, 0f, w, h)
        val n = count(0.9f)
        color.set(0.93f, 0.78f, 0.45f, 0.6f)
        batch.color = color
        for (i in 0 until n) {
            px[i] -= 900f * pv[i] * delta
            py[i] -= 60f * pv[i] * delta
            if (px[i] < -40f) { px[i] = w + MathUtils.random(0f, 80f); py[i] = MathUtils.random(0f, h) }
            if (py[i] < 0f) py[i] = h
            batch.draw(pixel, px[i], py[i], 22f * pv[i], 2f)
        }
    }

    private fun drawFog(batch: SpriteBatch, w: Float, h: Float) {
        val blobs = 7
        color.set(0.85f, 0.88f, 0.92f, 0.20f)
        batch.color = color
        val sx = if (fogDiagonal) 70f else 38f
        val sy = if (fogDiagonal) -40f else 0f
        for (i in 0 until blobs) {
            val seed = pp[i]
            val bw = w * 0.55f
            val bh = h * (if (fogDiagonal) 0.55f else 0.4f)
            val span = w + bw
            val x = ((time * sx + seed * 160f) % span + span) % span - bw
            val baseY = (i / blobs.toFloat()) * h
            val y = ((baseY + time * sy) % h + h) % h - bh / 2f + sin(time * 0.3f + seed) * 18f
            batch.draw(soft, x, y, bw, bh)
        }
    }

    override fun dispose() {
        pixel.dispose()
        soft.dispose()
    }
}
