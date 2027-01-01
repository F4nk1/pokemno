package com.pokemno.client.gdx.theme

import com.badlogic.gdx.graphics.Color
import com.pokemno.client.settings.ColorblindMode
import com.pokemno.client.settings.ThemePreset

/**
 * Compatibility projection over DesignTokens so existing settings/tests and legacy callers
 * stay synchronized with the single centralized reference palette (zero neon/cyberpunk colors).
 */
data class ThemePalette(
    val backdrop: Color,
    val panelBg: Color,
    val panelAltBg: Color,
    val border: Color,
    val textPrimary: Color,
    val textSecondary: Color,
    val textMuted: Color,
    val textDisabled: Color,
    val accent: Color,
    val accentHover: Color,
    val focusRing: Color,
    val danger: Color,
    val success: Color,
    val modalScrim: Color,
) {
    companion object {
        fun fromTokens(tokens: DesignTokens): ThemePalette {
            val c = tokens.colors
            return ThemePalette(
                backdrop = c.worldBackdrop,
                panelBg = c.windowBodyBg,
                panelAltBg = c.controlBg,
                border = c.windowBorder,
                textPrimary = c.textPrimary,
                textSecondary = c.textSecondary,
                textMuted = c.textMuted,
                textDisabled = c.textDisabled,
                accent = c.windowHeaderBg,
                accentHover = c.controlSelectedBorder,
                focusRing = c.menuRowHoverBg,
                danger = c.dangerText,
                success = c.checkGreen,
                modalScrim = c.modalScrim,
            )
        }

        fun forPreset(
            preset: ThemePreset,
            highContrastFocus: Boolean,
            colorblindMode: ColorblindMode,
        ): ThemePalette = fromTokens(DesignTokens.forPreset(preset, highContrastFocus, colorblindMode))

        /**
         * Sober frame accent for PBH's 20 window frame types (0..19) until PBH tileable
         * window frame PNGs from assets_raw/graphics/text_window/ are wired in Fase 3.
         */
        fun dialogueFrameAccent(frameType: Int, fallback: Color): Color {
            val idx = frameType.coerceIn(0, 19)
            if (idx == 0) return fallback
            val hue = (idx * 18f) % 360f
            return Color().fromHsv(hue, 0.28f, 0.52f).apply { a = 1f }
        }
    }
}
