package com.pokemno.client.ui

import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.github.weisj.jsvg.SVGDocument
import com.github.weisj.jsvg.parser.SVGLoader
import com.github.weisj.jsvg.attributes.ViewBox
import java.awt.RenderingHints
import java.awt.image.BufferedImage
import java.io.ByteArrayInputStream
import java.nio.charset.StandardCharsets

/**
 * Lightweight SVG rasterizer powered by JSVG.
 * Supports optional `{{TOKEN}}` color/string substitution before parsing (e.g., tinting a single
 * attack-button SVG template for all 18 Pokémon types) and renders cleanly into either a pure-JVM
 * [BufferedImage] (for headless unit tests) or a nearest-neighbor LibGDX [Texture].
 */
object SvgRasterizer {
    private val loader = SVGLoader()

    fun applyTokens(svgText: String, colorTokens: Map<String, String>): String {
        if (colorTokens.isEmpty()) return svgText
        var out = svgText
        for ((k, v) in colorTokens) {
            out = out.replace("{{$k}}", v)
        }
        return out
    }

    fun rasterizeToBufferedImage(
        svgBytes: ByteArray,
        width: Int,
        height: Int,
        colorTokens: Map<String, String> = emptyMap(),
        pixelCrisp: Boolean = true,
    ): BufferedImage {
        val resolvedBytes = if (colorTokens.isEmpty()) {
            svgBytes
        } else {
            applyTokens(String(svgBytes, StandardCharsets.UTF_8), colorTokens)
                .toByteArray(StandardCharsets.UTF_8)
        }
        val doc: SVGDocument = loader.load(ByteArrayInputStream(resolvedBytes))
            ?: throw IllegalArgumentException("Unable to parse SVG document (${resolvedBytes.size} bytes)")
        val w = width.coerceAtLeast(1)
        val h = height.coerceAtLeast(1)
        val img = BufferedImage(w, h, BufferedImage.TYPE_INT_ARGB)
        val g = img.createGraphics()
        try {
            if (pixelCrisp) {
                g.setRenderingHint(RenderingHints.KEY_ANTIALIASING, RenderingHints.VALUE_ANTIALIAS_OFF)
                g.setRenderingHint(RenderingHints.KEY_STROKE_CONTROL, RenderingHints.VALUE_STROKE_PURE)
                g.setRenderingHint(RenderingHints.KEY_INTERPOLATION, RenderingHints.VALUE_INTERPOLATION_NEAREST_NEIGHBOR)
            } else {
                g.setRenderingHint(RenderingHints.KEY_ANTIALIASING, RenderingHints.VALUE_ANTIALIAS_ON)
                g.setRenderingHint(RenderingHints.KEY_RENDERING, RenderingHints.VALUE_RENDER_QUALITY)
            }
            doc.render(null, g, ViewBox(0f, 0f, w.toFloat(), h.toFloat()))
        } finally {
            g.dispose()
        }
        return img
    }

    fun rasterizeToTexture(
        svgBytes: ByteArray,
        width: Int,
        height: Int,
        colorTokens: Map<String, String> = emptyMap(),
        pixelCrisp: Boolean = true,
    ): Texture? = try {
        val img = rasterizeToBufferedImage(svgBytes, width, height, colorTokens, pixelCrisp)
        val pm = Pixmap(img.width, img.height, Pixmap.Format.RGBA8888)
        try {
            pm.blending = Pixmap.Blending.None
            for (y in 0 until img.height) {
                for (x in 0 until img.width) {
                    val argb = img.getRGB(x, y)
                    val a = (argb ushr 24) and 0xFF
                    val r = (argb ushr 16) and 0xFF
                    val g = (argb ushr 8) and 0xFF
                    val b = argb and 0xFF
                    val rgba = (r shl 24) or (g shl 16) or (b shl 8) or a
                    pm.drawPixel(x, y, rgba)
                }
            }
            val tex = Texture(pm)
            val filter = if (pixelCrisp) Texture.TextureFilter.Nearest else Texture.TextureFilter.Linear
            tex.setFilter(filter, filter)
            tex
        } finally {
            pm.dispose()
        }
    } catch (_: Throwable) {
        null
    }
}
