package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.OrthographicCamera
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.graphics.glutils.FrameBuffer
import com.badlogic.gdx.utils.Disposable
import com.badlogic.gdx.utils.viewport.Viewport
import kotlin.math.sqrt

/** A point light in world pixels; [intensity] scales the additive contribution. */
class WorldLight(
    var x: Float = 0f,
    var y: Float = 0f,
    var radius: Float = 96f,
    var r: Float = 1f,
    var g: Float = 0.82f,
    var b: Float = 0.52f,
    var intensity: Float = 1f,
)

/**
 * Multiplicative lightmap: an ambient-cleared half-resolution FBO with additive point lights, composited
 * over the world with (DST_COLOR, ZERO). All blend changes go through the SpriteBatch.
 */
class WorldLightingRenderer : Disposable {
    private var fbo: FrameBuffer? = null
    private val lightTex: Texture = buildLightTexture()
    private val tint = Color()

    private fun buildLightTexture(): Texture {
        val size = 128
        val pm = Pixmap(size, size, Pixmap.Format.RGBA8888)
        val c = (size - 1) / 2f
        for (y in 0 until size) {
            for (x in 0 until size) {
                val d = (sqrt((x - c) * (x - c) + (y - c) * (y - c)) / c).coerceIn(0f, 1f)
                val a = (1f - d) * (1f - d)
                pm.setColor(1f, 1f, 1f, a)
                pm.drawPixel(x, y)
            }
        }
        return Texture(pm).also {
            it.setFilter(Texture.TextureFilter.Linear, Texture.TextureFilter.Linear)
            pm.dispose()
        }
    }

    fun resize(width: Int, height: Int) {
        val bbW = Gdx.graphics.backBufferWidth.takeIf { it > 0 } ?: width
        val bbH = Gdx.graphics.backBufferHeight.takeIf { it > 0 } ?: height
        if (bbW <= 0 || bbH <= 0) return
        val fboW = (bbW / 2).coerceAtLeast(1)
        val fboH = (bbH / 2).coerceAtLeast(1)
        if (fbo?.width == fboW && fbo?.height == fboH) return
        fbo?.dispose()
        fbo = FrameBuffer(Pixmap.Format.RGBA8888, fboW, fboH, false).also {
            it.colorBufferTexture.setFilter(Texture.TextureFilter.Linear, Texture.TextureFilter.Linear)
        }
    }

    /** Renders ambient + point lights into the FBO. The batch must not be drawing when called. */
    fun renderLightmap(batch: SpriteBatch, worldCamera: OrthographicCamera, ambientColor: Color, lights: List<WorldLight>) {
        if (fbo == null) {
            resize(Gdx.graphics.backBufferWidth, Gdx.graphics.backBufferHeight)
        }
        val buffer = fbo ?: return
        buffer.begin()
        Gdx.gl.glClearColor(ambientColor.r, ambientColor.g, ambientColor.b, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)
        batch.projectionMatrix = worldCamera.combined
        batch.begin()
        batch.setBlendFunction(GL20.GL_SRC_ALPHA, GL20.GL_ONE)
        for (l in lights) {
            if (l.intensity <= 0.01f) continue
            tint.set(l.r, l.g, l.b, l.intensity.coerceIn(0f, 1f))
            batch.color = tint
            batch.draw(lightTex, l.x - l.radius, l.y - l.radius, l.radius * 2f, l.radius * 2f)
        }
        batch.end()
        batch.setBlendFunction(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        batch.color = Color.WHITE
        buffer.end()
    }

    /** Multiplies the lightmap over the world and restores the batch to normal alpha blending. */
    fun composite(batch: SpriteBatch, screenViewport: Viewport) {
        val buffer = fbo ?: return
        screenViewport.apply()
        val cam = screenViewport.camera
        val w = screenViewport.worldWidth
        val h = screenViewport.worldHeight
        val tex = buffer.colorBufferTexture
        batch.projectionMatrix = cam.combined
        batch.begin()
        batch.setBlendFunction(GL20.GL_DST_COLOR, GL20.GL_ZERO)
        batch.color = Color.WHITE
        batch.draw(
            tex, cam.position.x - w / 2f, cam.position.y - h / 2f, w, h,
            0, 0, tex.width, tex.height, false, true,
        )
        batch.end()
        batch.setBlendFunction(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        batch.color = Color.WHITE
    }

    override fun dispose() {
        fbo?.dispose()
        fbo = null
        lightTex.dispose()
    }
}
