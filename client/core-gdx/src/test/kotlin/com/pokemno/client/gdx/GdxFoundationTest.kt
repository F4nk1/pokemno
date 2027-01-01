package com.pokemno.client.gdx

import com.badlogic.gdx.Input
import com.pokemno.client.gdx.input.GdxInputAdapter
import com.pokemno.client.gdx.theme.DesignTokens
import com.pokemno.client.gdx.theme.ThemePalette
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.input.LogicalKey
import com.pokemno.client.settings.ColorblindMode
import com.pokemno.client.settings.ThemePreset
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class GdxFoundationTest {

    @Test
    fun mapsCoreKeyboardAndAndroidBackKeysAccurately() {
        assertEquals(LogicalKey.UP, GdxInputAdapter.mapGdxKey(Input.Keys.UP))
        assertEquals(LogicalKey.ENTER, GdxInputAdapter.mapGdxKey(Input.Keys.ENTER))
        assertEquals(LogicalKey.ENTER, GdxInputAdapter.mapGdxKey(Input.Keys.NUMPAD_ENTER))
        assertEquals(LogicalKey.ESCAPE, GdxInputAdapter.mapGdxKey(Input.Keys.ESCAPE))
        assertEquals(LogicalKey.ANDROID_BACK, GdxInputAdapter.mapGdxKey(Input.Keys.BACK))
        assertEquals(LogicalKey.Q, GdxInputAdapter.mapGdxKey(Input.Keys.Q))
        assertEquals(LogicalKey.E, GdxInputAdapter.mapGdxKey(Input.Keys.E))
    }

    @Test
    fun generatesValidSoberTokensAcrossAllPresetsColorblindModesAnd5States() {
        assertEquals(5, UiControlState.entries.size)
        for (preset in ThemePreset.entries) {
            for (cb in ColorblindMode.entries) {
                val tokens = DesignTokens.forPreset(preset, highContrastFocus = true, colorblindMode = cb)
                val c = tokens.colors
                for (col in listOf(
                    c.windowHeaderBg,
                    c.windowBodyBg,
                    c.controlBg,
                    c.controlHoverBg,
                    c.controlPressedBg,
                    c.controlSelectedBorder,
                    c.controlDisabledBg,
                    c.menuRowHoverBg,
                    c.battleSelectedCorner,
                    c.hpHighTop,
                    c.hpMidTop,
                    c.hpLowTop,
                    c.expFillTop,
                    c.expFillBottom,
                    c.tooltipLightBg,
                    c.chatBg,
                )) {
                    assertTrue(col.r in 0f..1f && col.g in 0f..1f && col.b in 0f..1f && col.a in 0f..1f)
                }
                assertTrue(tokens.borders.cornerRadiusWindow <= 2)
                assertTrue(tokens.borders.cornerRadiusControl <= 2)
            }
        }

        val fallback = ThemePalette.forPreset(ThemePreset.DARK, false, ColorblindMode.NONE).border
        for (frame in 0..19) {
            val accent = ThemePalette.dialogueFrameAccent(frame, fallback)
            assertTrue(accent.r in 0f..1f && accent.g in 0f..1f && accent.b in 0f..1f)
        }
    }
}
