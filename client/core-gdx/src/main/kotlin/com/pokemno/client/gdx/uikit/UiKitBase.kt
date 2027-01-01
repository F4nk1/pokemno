package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.ThemePalette

/**
 * Implemented by every UiKit widget so live changes in ThemeEngine (font, theme, scale,
 * colorblind mode, dialogue frame) propagate instantly without recreating screens.
 */
interface ThemeAware {
    fun applyTheme(theme: ThemeEngine)
}

/**
 * Recursively propagates live ThemeEngine updates across a Scene2D actor hierarchy.
 */
object ThemePropagation {
    fun propagate(actor: Actor, theme: ThemeEngine) {
        if (actor is ThemeAware) {
            actor.applyTheme(theme)
        }
        if (actor is Group) {
            for (child in actor.children) {
                propagate(child, theme)
            }
        }
    }
}

/**
 * Theme-aware Label that refreshes its BitmapFont and color whenever ThemeEngine reloads live,
 * preventing dangling references to disposed FreeType fonts.
 */
class ThemedLabel(
    text: String,
    private val role: FontRole = FontRole.UI_BODY,
    theme: ThemeEngine,
    private val colorSelector: (ThemePalette) -> Color = { it.textPrimary },
) : Label(text, theme.labelStyle(role, colorSelector(theme.palette))), ThemeAware {

    override fun applyTheme(theme: ThemeEngine) {
        style = theme.labelStyle(role, colorSelector(theme.palette))
        invalidateHierarchy()
    }
}

/**
 * Non-blocking notification banner (OverlayLayer.SYSTEM_TOAST) styled via ThemeEngine.tokens.
 */
class ToastBanner(
    theme: ThemeEngine,
) : Table(), ThemeAware {

    private val messageLabel = ThemedLabel("", FontRole.UI_BODY, theme)
    private var remainingSeconds: Float = 0f

    init {
        val sp = theme.tokens.spacing
        isVisible = false
        pad(sp.sm, sp.lg, sp.sm, sp.lg)
        add(messageLabel)
        applyVisuals(theme)
    }

    fun show(message: String, durationSeconds: Float = 2.6f) {
        messageLabel.setText(message)
        remainingSeconds = durationSeconds
        isVisible = true
        pack()
    }

    fun tick(deltaSeconds: Float) {
        if (!isVisible) return
        remainingSeconds -= deltaSeconds
        if (remainingSeconds <= 0f) {
            isVisible = false
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        applyVisuals(theme)
    }

    private fun applyVisuals(theme: ThemeEngine) {
        background = theme.popupPanelDrawable()
        messageLabel.applyTheme(theme)
        invalidateHierarchy()
    }
}
