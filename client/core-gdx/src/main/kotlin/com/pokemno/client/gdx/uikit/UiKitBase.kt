package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.g2d.Batch
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.focus.FocusRect
import com.pokemno.client.focus.Focusable
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.ThemePalette
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer

/**
 * Implemented by every UiKit widget so live changes in ThemeEngine (font, theme, scale,
 * colorblind mode, dialogue frame) propagate instantly without recreating screens.
 */
interface ThemeAware {
    fun applyTheme(theme: ThemeEngine)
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

enum class ButtonTone {
    NEUTRAL,
    PRIMARY,
    DANGER,
    SUCCESS,
}

/**
 * Backwards-compatible interactive button delegating all colors, sizes, and margins to ThemeEngine.tokens.
 * New screens in Fase 2/3 should use UiButton directly.
 */
class FocusableButton(
    override val focusId: String,
    text: String,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean = false,
    tone: ButtonTone = ButtonTone.NEUTRAL,
    private val fontRole: FontRole = FontRole.UI_BODY,
    private val showCaretSlot: Boolean = true,
    private val ownerOverlayId: String? = null,
    private val onActivateCallback: () -> Unit,
) : Table(), Focusable, ThemeAware {

    override var isFocusableEnabled: Boolean = true
    override var isFocusableVisible: Boolean = true

    var tone: ButtonTone = tone
        private set

    var isFocused: Boolean = false
        private set

    private var labelText: String = text
    private val caretImage = Image(theme.caretRightDrawable()).apply {
        setScaling(Scaling.fit)
        isVisible = false
    }
    private val titleLabel = Label(text, theme.labelStyle(fontRole))
    private val stageCoordTmp = Vector2()

    override val focusBounds: FocusRect
        get() = FocusBoundsHelper.compute(this, stageCoordTmp)

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val minHeight = if (isMobile) sz.buttonHeightMobile else sz.buttonHeightDesktop
        pad(sp.xs, sp.lg, sp.xs, sp.lg)
        defaults().minHeight(minHeight - sp.md)
        titleLabel.setAlignment(if (showCaretSlot) Align.left else Align.center)
        if (showCaretSlot) {
            add(caretImage).size(sz.iconXs, sz.iconXs).padRight(sp.sm)
            add(titleLabel).growX().left()
        } else {
            add(titleLabel).growX().center()
        }

        addListener(object : InputListener() {
            override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1 && isFocusableEnabled) {
                    router.onPointerHover(focusId)
                }
            }

            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                if (!isFocusableEnabled) return false
                if (router.onPointerActivate(focusId, isTouch = isMobile)) {
                    return true
                }
                if (ownerOverlayId != null && isOwnerAllowedForDirectPointer()) {
                    onActivateCallback()
                    return true
                }
                return false
            }
        })

        applyVisuals(theme)
    }

    private fun isOwnerAllowedForDirectPointer(): Boolean {
        val owner = router.overlayStack.activeInputOwner() ?: return false
        if (owner.id == ownerOverlayId) return true
        return owner.layer.priority <= OverlayLayer.SCREEN.priority &&
            router.overlayStack.contains(ownerOverlayId!!)
    }

    fun setText(newText: String) {
        labelText = newText
        titleLabel.setText(newText)
    }

    fun setTone(newTone: ButtonTone) {
        if (tone == newTone) return
        tone = newTone
        applyVisuals(theme)
    }

    fun setEnabledState(enabled: Boolean) {
        isFocusableEnabled = enabled
        applyVisuals(theme)
    }

    override fun onFocusChanged(focused: Boolean) {
        isFocused = focused
        applyVisuals(theme)
    }

    override fun onActivate() {
        if (isFocusableEnabled && isFocusableVisible) {
            onActivateCallback()
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        applyVisuals(theme)
    }

    private fun applyVisuals(theme: ThemeEngine) {
        val c = theme.tokens.colors
        background = theme.buttonDrawable(
            isPrimary = tone == ButtonTone.PRIMARY,
            isDanger = tone == ButtonTone.DANGER,
            isSuccess = tone == ButtonTone.SUCCESS,
            focused = isFocused,
            enabled = isFocusableEnabled,
        )

        val textColor = when {
            !isFocusableEnabled -> c.textDisabled
            tone == ButtonTone.DANGER -> c.dangerText
            else -> c.textPrimary
        }
        caretImage.drawable = theme.caretRightDrawable(c.menuRowHoverBg)
        caretImage.isVisible = showCaretSlot && isFocused
        titleLabel.style = theme.labelStyle(fontRole, textColor)
        titleLabel.setText(labelText)
        invalidateHierarchy()
    }

    override fun draw(batch: Batch, parentAlpha: Float) {
        super.draw(batch, parentAlpha)
        if (isFocused && isFocusableEnabled && (router.isFocusRingVisible || theme.highContrastFocus)) {
            theme.focusRingDrawable().draw(batch, x, y, width, height)
        }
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
