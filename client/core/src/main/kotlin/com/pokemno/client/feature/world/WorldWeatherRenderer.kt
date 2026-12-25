package com.pokemno.client.feature.world

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.math.MathUtils
import com.badlogic.gdx.math.Matrix4
import com.badlogic.gdx.utils.Disposable
import com.badlogic.gdx.utils.viewport.Viewport
import kotlin.math.abs
import kotlin.math.sin
import kotlin.math.sqrt

/**
 * Overworld weather particles & atmospheric overlays (all PBH WEATHER_* values),
 * drawn in screen space over the lightmap with a zero-allocation fixed particle pool.
 */
class WorldWeatherRenderer : Disposable {
    private enum class Kind { NONE, RAIN, ASH, SAND, FOG, SNOW, CLOUDS, SUNNY, DROUGHT, UNDERWATER }

    private val maxParticles = 220
    private val px = FloatArray(maxParticles)
    private val py = FloatArray(maxParticles)
    private val pv = FloatArray(maxParticles)   // speed multiplier
    private val pp = FloatArray(maxParticles)   // phase / size seed
    private var activeKind = Kind.NONE
    private var fogDiagonal = false
    private var thunder = false
    private var bubbles = false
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
    private val bubbleRing: Texture = Pixmap(16, 16, Pixmap.Format.RGBA8888).let { pm ->
        val c = 7.5f
        for (y in 0 until 16) for (x in 0 until 16) {
            val d = sqrt((x - c) * (x - c) + (y - c) * (y - c))
            if (d in 4.6f..6.8f) {
                pm.setColor(0.82f, 0.96f, 1f, 0.78f)
                pm.drawPixel(x, y)
            } else if (d < 4.6f) {
                pm.setColor(0.65f, 0.90f, 1f, 0.22f)
                pm.drawPixel(x, y)
            }
        }
        pm.setColor(1f, 1f, 1f, 0.95f)
        pm.drawPixel(5, 10)
        pm.drawPixel(6, 11)
        Texture(pm).also { it.setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest); pm.dispose() }
    }

    /** Resolves dynamic route weather cycles (Route 119 / Route 123) into a concrete PBH weather constant. */
    fun resolveEffectiveWeather(weather: String): String = when (weather) {
        "WEATHER_ROUTE119_CYCLE" -> {
            val slot = ((time / 22f).toInt()) % 3
            when (slot) {
                0 -> "WEATHER_RAIN"
                1 -> "WEATHER_RAIN_THUNDERSTORM"
                else -> "WEATHER_SUNNY_CLOUDS"
            }
        }
        "WEATHER_ROUTE123_CYCLE" -> {
            val slot = ((time / 26f).toInt()) % 2
            if (slot == 0) "WEATHER_SUNNY_CLOUDS" else "WEATHER_RAIN"
        }
        else -> weather
    }

    private fun kindFor(weather: String): Kind = when (resolveEffectiveWeather(weather)) {
        "WEATHER_RAIN", "WEATHER_RAIN_THUNDERSTORM", "WEATHER_DOWNPOUR" -> Kind.RAIN
        "WEATHER_VOLCANIC_ASH" -> Kind.ASH
        "WEATHER_SANDSTORM" -> Kind.SAND
        "WEATHER_FOG_HORIZONTAL", "WEATHER_FOG_DIAGONAL" -> Kind.FOG
        "WEATHER_SNOW" -> Kind.SNOW
        "WEATHER_SUNNY_CLOUDS" -> Kind.CLOUDS
        "WEATHER_SUNNY" -> Kind.SUNNY
        "WEATHER_DROUGHT" -> Kind.DROUGHT
        "WEATHER_UNDERWATER", "WEATHER_UNDERWATER_BUBBLES" -> Kind.UNDERWATER
        else -> Kind.NONE
    }

    private fun configure(weather: String, w: Float, h: Float) {
        val eff = resolveEffectiveWeather(weather)
        val kind = kindFor(eff)
        thunder = eff == "WEATHER_RAIN_THUNDERSTORM" || eff == "WEATHER_DOWNPOUR"
        fogDiagonal = eff == "WEATHER_FOG_DIAGONAL"
        bubbles = eff == "WEATHER_UNDERWATER_BUBBLES"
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

    /** Ambient multiplier fed into the lightmap (shade/rain dim slightly, drought warms/brightens). */
    fun ambientScale(weather: String): Float = when (resolveEffectiveWeather(weather)) {
        "WEATHER_SHADE" -> 0.82f
        "WEATHER_RAIN_THUNDERSTORM", "WEATHER_DOWNPOUR" -> 0.88f
        "WEATHER_RAIN" -> 0.93f
        "WEATHER_UNDERWATER", "WEATHER_UNDERWATER_BUBBLES" -> 0.86f
        else -> 1f
    }

    fun render(batch: SpriteBatch, viewport: Viewport, weather: String, delta: Float) {
        val w = viewport.worldWidth
        val h = viewport.worldHeight
        time += delta
        configure(weather, w, h)
        if (activeKind == Kind.NONE) return
        viewport.apply()
        screenProjection.setToOrtho2D(0f, 0f, w, h)
        batch.projectionMatrix = screenProjection
        batch.begin()
        when (activeKind) {
            Kind.RAIN -> drawRain(batch, w, h, delta)
            Kind.ASH -> drawAsh(batch, w, h, delta)
            Kind.SAND -> drawSand(batch, w, h, delta)
            Kind.FOG -> drawFog(batch, w, h)
            Kind.SNOW -> drawSnow(batch, w, h, delta)
            Kind.CLOUDS -> drawSunnyClouds(batch, w, h)
            Kind.SUNNY -> drawSunny(batch, w, h, intense = false)
            Kind.DROUGHT -> drawSunny(batch, w, h, intense = true)
            Kind.UNDERWATER -> drawUnderwater(batch, w, h, delta)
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

    private fun drawSnow(batch: SpriteBatch, w: Float, h: Float, delta: Float) {
        val n = count(0.55f)
        color.set(0.94f, 0.97f, 1f, 0.82f)
        batch.color = color
        for (i in 0 until n) {
            py[i] -= 52f * pv[i] * delta
            px[i] += sin(time * 1.4f + pp[i]) * 26f * delta - 12f * delta
            if (py[i] < -8f) { py[i] = h + 8f; px[i] = MathUtils.random(0f, w) }
            if (px[i] < -8f) px[i] = w + 8f
            val s = 3f + pv[i] * 2.5f
            batch.draw(soft, px[i], py[i], s * 2f, s * 2f)
        }
    }

    private fun drawSunnyClouds(batch: SpriteBatch, w: Float, h: Float) {
        val clouds = 6
        color.set(0.10f, 0.16f, 0.26f, 0.14f)
        batch.color = color
        for (i in 0 until clouds) {
            val seed = pp[i]
            val cw = w * (0.34f + (i % 3) * 0.08f)
            val ch = h * (0.24f + (i % 2) * 0.08f)
            val span = w + cw
            val x = ((time * (26f + (i % 3) * 6f) + seed * 220f) % span + span) % span - cw
            val y = ((i * 0.18f + 0.08f) * h) + sin(time * 0.25f + seed) * 16f
            batch.draw(soft, x, y, cw, ch)
        }
    }

    private fun drawSunny(batch: SpriteBatch, w: Float, h: Float, intense: Boolean) {
        val pulse = 0.78f + 0.22f * abs(sin(time * (if (intense) 1.5f else 0.7f)))
        color.set(1f, if (intense) 0.78f else 0.92f, if (intense) 0.42f else 0.65f, (if (intense) 0.14f else 0.055f) * pulse)
        batch.color = color
        batch.draw(pixel, 0f, 0f, w, h)
        // Diagonal warm sun glare from top-right corner
        color.set(1f, 0.96f, 0.76f, (if (intense) 0.24f else 0.11f) * pulse)
        batch.color = color
        batch.draw(soft, w * 0.52f, h * 0.44f, w * 0.68f, h * 0.74f)
    }

    private fun drawUnderwater(batch: SpriteBatch, w: Float, h: Float, delta: Float) {
        // Aquatic blue-teal veil + subtle moving caustic bands
        color.set(0.06f, 0.34f, 0.54f, 0.22f)
        batch.color = color
        batch.draw(pixel, 0f, 0f, w, h)
        color.set(0.38f, 0.82f, 0.96f, 0.075f)
        batch.color = color
        for (i in 0 until 4) {
            val bx = ((time * 18f + i * 320f) % (w + 360f)) - 180f
            val by = h * (0.2f + i * 0.22f) + sin(time * 0.8f + i) * 24f
            batch.draw(soft, bx, by, 340f, 120f)
        }
        if (bubbles) {
            val n = count(0.28f)
            color.set(0.85f, 0.97f, 1f, 0.78f)
            batch.color = color
            for (i in 0 until n) {
                py[i] += 54f * pv[i] * delta
                px[i] += sin(time * 2.2f + pp[i]) * 18f * delta
                if (py[i] > h + 24f) {
                    py[i] = -MathUtils.random(12f, 80f)
                    px[i] = MathUtils.random(0f, w)
                }
                val sz = 10f + pv[i] * 8f
                batch.draw(bubbleRing, px[i], py[i], sz, sz)
            }
        }
    }

    override fun dispose() {
        pixel.dispose()
        soft.dispose()
        bubbleRing.dispose()
    }
}
