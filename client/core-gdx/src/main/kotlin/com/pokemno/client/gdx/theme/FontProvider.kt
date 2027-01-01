package com.pokemno.client.gdx.theme

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.files.FileHandle
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.BitmapFont
import com.badlogic.gdx.graphics.g2d.freetype.FreeTypeFontGenerator
import com.badlogic.gdx.utils.Disposable
import com.pokemno.client.settings.AccountSettings
import com.pokemno.client.settings.FontFamilyPreset
import kotlin.math.roundToInt

/**
 * Generates and caches UTF-8 Spanish BitmapFonts via FreeType and reloads them live
 * without restarting when fontFamily or font scale settings change.
 */
class FontProvider : Disposable {

    private val fonts = mutableMapOf<FontRole, BitmapFont>()
    private val retiredFonts = mutableListOf<BitmapFont>()
    private var lastKey: FontCacheKey? = null

    private data class FontCacheKey(
        val family: FontFamilyPreset,
        val uiScaleBucket: Int,
        val dialogueScaleBucket: Int,
        val chatScaleBucket: Int,
    )

    fun ensureLoaded(account: AccountSettings): Boolean {
        val key = FontCacheKey(
            family = account.fontFamily,
            uiScaleBucket = (account.uiFontScale * 100f).roundToInt(),
            dialogueScaleBucket = (account.dialogueFontScale * 100f).roundToInt(),
            chatScaleBucket = (account.chatFontScale * 100f).roundToInt(),
        )
        if (key == lastKey && fonts.isNotEmpty()) {
            return false
        }
        rebuildFonts(account)
        lastKey = key
        return true
    }

    fun fontFor(role: FontRole): BitmapFont =
        fonts[role] ?: fonts.values.firstOrNull() ?: BitmapFont().also { fonts[role] = it }

    private fun rebuildFonts(account: AccountSettings) {
        val oldFonts = fonts.values.toList()
        fonts.clear()

        val fontHandle = resolveFontHandle(account.fontFamily)
        if (fontHandle != null && fontHandle.exists()) {
            val generator = FreeTypeFontGenerator(fontHandle)
            try {
                for (role in FontRole.entries) {
                    val roleScale = when (role) {
                        FontRole.DIALOGUE -> account.dialogueFontScale
                        FontRole.CHAT -> account.chatFontScale
                        else -> account.uiFontScale
                    }
                    val pixelSize = (role.basePixelSize * roleScale).roundToInt().coerceIn(11, 44)
                    val params = FreeTypeFontGenerator.FreeTypeFontParameter().apply {
                        size = pixelSize
                        characters = SPANISH_CHARSET
                        if (account.fontFamily == FontFamilyPreset.PIXEL_CLASSIC) {
                            minFilter = Texture.TextureFilter.Nearest
                            magFilter = Texture.TextureFilter.Nearest
                            hinting = FreeTypeFontGenerator.Hinting.Full
                        } else {
                            minFilter = Texture.TextureFilter.Linear
                            magFilter = Texture.TextureFilter.Linear
                            hinting = FreeTypeFontGenerator.Hinting.AutoMedium
                        }
                        if (account.fontFamily == FontFamilyPreset.HIGH_LEGIBILITY) {
                            spaceX = 1
                        }
                    }
                    val generated = generator.generateFont(params)
                    if (role == FontRole.CHAT) {
                        generated.data.markupEnabled = true
                    }
                    fonts[role] = generated
                }
            } finally {
                generator.dispose()
            }
        } else {
            for (role in FontRole.entries) {
                fonts[role] = BitmapFont()
            }
        }

        // Defer disposing old fonts until after all Scene2D Labels have swapped their LabelStyles.
        retiredFonts.addAll(oldFonts)
    }

    /** Disposes retired BitmapFonts safely after ThemeAware propagation completes. */
    fun disposeRetiredFonts() {
        retiredFonts.forEach { it.dispose() }
        retiredFonts.clear()
    }

    private fun resolveFontHandle(family: FontFamilyPreset): FileHandle? {
        val path = when (family) {
            FontFamilyPreset.PIXEL_CLASSIC -> "fonts/pixel_classic.ttf"
            FontFamilyPreset.CLEAN_SANS -> "fonts/clean_sans.ttf"
            FontFamilyPreset.HIGH_LEGIBILITY -> "fonts/high_legibility.ttf"
        }
        val internal = Gdx.files.internal(path)
        if (internal.exists()) return internal
        val classpath = Gdx.files.classpath(path)
        if (classpath.exists()) return classpath
        return null
    }

    override fun dispose() {
        disposeRetiredFonts()
        fonts.values.forEach { it.dispose() }
        fonts.clear()
        lastKey = null
    }

    companion object {
        // Pure Latin/Spanish text characters only — UI icons are rendered via procedural Textures, never fragile Unicode glyphs.
        private val SPANISH_CHARSET: String =
            FreeTypeFontGenerator.DEFAULT_CHARS + "áéíóúÁÉÍÓÚñÑüÜ¡¿…—«»°×·•"
    }
}
