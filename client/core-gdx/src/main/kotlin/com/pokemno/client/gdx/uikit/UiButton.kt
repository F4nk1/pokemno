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
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.overlay.InputRouter

/**
 * Component 2: Universal button supporting all 5 states (normal, hover, pressed, selected, disabled)
 * and all reference visual variants (STANDARD, DANGER, MENU_ROW, BATTLE_COMMAND, ICON).
 * Zero hardcoded colors, sizes, or margins — everything is sourced from ThemeEngine.tokens.
 */
class UiButton(
    override val focusId: String,
    text: String,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val variant: UiButtonVariant = UiButtonVariant.STANDARD,
    private val subtitle: String? = null,
    private val trailingBadge: String? = null,
    private val leadingIcon: UiIcon? = null,
    private val fixedIconSize: Float? = null,
    private val iconTintOverride: (() -> Color)? = null,
    private val fontRole: FontRole = FontRole.UI_BODY,
    private val isMobile: Boolean = false,
    private val forcedPreviewState: UiControlState? = null,
    private val onHoverChanged: ((Boolean, UiButton) -> Unit)? = null,
    private val onActivateCallback: () -> Unit,
) : Table(), Focusable, ThemeAware {

    override var isFocusableEnabled: Boolean = forcedPreviewState != UiControlState.DISABLED
    override var isFocusableVisible: Boolean = true

    private var hovered: Boolean = false
    private var pressed: Boolean = false
    private var focused: Boolean = false
    private var selected: Boolean = false

    private var labelText: String = text
    private var subtitleText: String? = subtitle

    private val iconImage: Image? = leadingIcon?.let {
        Image(theme.icons.drawable(it, theme.tokens.colors.iconTintDefault)).apply {
            setScaling(Scaling.fit)
        }
    }
    private val titleLabel = Label(text, theme.labelStyle(fontRole)).apply {
        setEllipsis(true)
    }
    private val subtitleLabel: Label? = subtitle?.let {
        Label(it, theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textSecondary)).apply {
            setEllipsis(true)
        }
    }
    private val badgeLabel: Label? = trailingBadge?.let {
        Label(it, theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textMuted))
    }
    private val stageCoordTmp = Vector2()

    override val focusBounds: FocusRect
        get() = FocusBoundsHelper.compute(this, stageCoordTmp)

    val currentState: UiControlState
        get() = forcedPreviewState ?: when {
            !isFocusableEnabled -> UiControlState.DISABLED
            pressed -> UiControlState.PRESSED
            selected || focused -> UiControlState.SELECTED
            hovered -> UiControlState.HOVER
            else -> UiControlState.NORMAL
        }

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        when (variant) {
            UiButtonVariant.ICON -> {
                pad(sp.xs)
                if (iconImage != null) {
                    val iconDim = fixedIconSize ?: sz.iconMd
                    add(iconImage).size(iconDim, iconDim).center()
                } else {
                    titleLabel.setAlignment(Align.center)
                    add(titleLabel).center()
                }
            }
            UiButtonVariant.BATTLE_COMMAND -> {
                pad(sp.xs, sp.md, sp.xs, sp.md)
                titleLabel.setAlignment(Align.center)
                add(titleLabel).growX().center().row()
                if (subtitleLabel != null) {
                    subtitleLabel.setAlignment(Align.center)
                    add(subtitleLabel).growX().center().padTop(sp.xxs)
                }
            }
            UiButtonVariant.MENU_ROW, UiButtonVariant.MENU_ROW_DANGER,
            UiButtonVariant.ESC_MENU_TILE, UiButtonVariant.ESC_MENU_DANGER -> {
                val h = when {
                    isMobile -> sz.menuRowHeightMobile
                    variant == UiButtonVariant.ESC_MENU_TILE || variant == UiButtonVariant.ESC_MENU_DANGER -> sz.escMenuTileHeight
                    else -> sz.menuRowHeightDesktop
                }
                pad(sp.xs, sp.md, sp.xs, sp.md)
                defaults().minHeight(h - sp.md)
                if (iconImage != null) {
                    val iconDim = fixedIconSize ?: sz.iconSm
                    add(iconImage).size(iconDim, iconDim).padRight(sp.md)
                }
                titleLabel.setAlignment(Align.left)
                add(titleLabel).growX().left().minWidth(0f).prefWidth(0f)
                if (badgeLabel != null) {
                    add(badgeLabel).right().padLeft(sp.sm)
                }
            }
            UiButtonVariant.STANDARD, UiButtonVariant.DANGER, UiButtonVariant.ESC_HEADER_BTN -> {
                val h = if (isMobile) sz.buttonHeightMobile else sz.buttonHeightDesktop
                pad(sp.xs, sp.md, sp.xs, sp.md)
                defaults().minHeight(h - sp.md)
                if (iconImage != null) {
                    val iconDim = fixedIconSize ?: sz.iconSm
                    add(iconImage).size(iconDim, iconDim).padRight(sp.sm)
                }
                titleLabel.setAlignment(if (iconImage != null || badgeLabel != null) Align.left else Align.center)
                add(titleLabel).growX().minWidth(0f)
                if (badgeLabel != null) {
                    add(badgeLabel).right().padLeft(sp.sm)
                }
            }
        }

        if (forcedPreviewState == null) {
            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1 && isFocusableEnabled) {
                        hovered = true
                        router.onPointerHover(focusId)
                        applyVisuals(theme)
                        onHoverChanged?.invoke(true, this@UiButton)
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        pressed = false
                        applyVisuals(theme)
                        onHoverChanged?.invoke(false, this@UiButton)
                    }
                }

                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    if (!isFocusableEnabled) return false
                    pressed = true
                    applyVisuals(theme)
                    return true
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    val wasPressed = pressed
                    pressed = false
                    applyVisuals(theme)
                    if (!wasPressed || !isFocusableEnabled) return
                    val inside = x in 0f..width && y in 0f..height
                    if (!inside) return
                    if (!router.onPointerActivate(focusId, isTouch = isMobile)) {
                        onActivateCallback()
                    }
                }
            })
        }

        applyVisuals(theme)
    }

    fun setText(text: String) {
        labelText = text
        titleLabel.setText(text)
    }

    fun setSubtitle(text: String?) {
        subtitleText = text
        subtitleLabel?.setText(text ?: "")
    }

    fun setSelectedState(isSelected: Boolean) {
        if (selected == isSelected) return
        selected = isSelected
        applyVisuals(theme)
    }

    fun setEnabledState(enabled: Boolean) {
        isFocusableEnabled = enabled
        if (!enabled) {
            hovered = false
            pressed = false
        }
        applyVisuals(theme)
    }

    override fun onFocusChanged(focused: Boolean) {
        this.focused = focused
        applyVisuals(theme)
    }

    override fun onActivate() {
        if (isFocusableEnabled && isFocusableVisible && forcedPreviewState == null) {
            onActivateCallback()
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        applyVisuals(theme)
    }

    private fun applyVisuals(theme: ThemeEngine) {
        val state = currentState
        val c = theme.tokens.colors
        background = theme.buttonStateDrawable(variant, state)

        val textColor = theme.buttonTextColor(variant, state)
        titleLabel.style = theme.labelStyle(fontRole, textColor)
        titleLabel.setText(labelText)

        if (subtitleLabel != null) {
            val subColor = if (state == UiControlState.DISABLED) c.textDisabled else c.textSecondary
            subtitleLabel.style = theme.labelStyle(FontRole.CAPTION, subColor)
            subtitleLabel.setText(subtitleText ?: "")
        }

        val isDarkTextHighlight = when (variant) {
            UiButtonVariant.MENU_ROW, UiButtonVariant.MENU_ROW_DANGER ->
                state == UiControlState.HOVER || state == UiControlState.PRESSED || state == UiControlState.SELECTED
            UiButtonVariant.ESC_MENU_TILE, UiButtonVariant.ESC_MENU_DANGER ->
                state == UiControlState.SELECTED
            else -> false
        }

        if (badgeLabel != null) {
            val badgeColor = when {
                state == UiControlState.DISABLED -> c.textDisabled
                isDarkTextHighlight -> c.menuRowHoverText
                else -> c.textMuted
            }
            badgeLabel.style = theme.labelStyle(FontRole.CAPTION, badgeColor)
        }

        if (leadingIcon != null && iconImage != null) {
            val tint = when {
                state == UiControlState.DISABLED -> c.textDisabled
                iconTintOverride != null -> iconTintOverride.invoke()
                isDarkTextHighlight -> c.menuRowHoverText
                variant == UiButtonVariant.DANGER ||
                    variant == UiButtonVariant.MENU_ROW_DANGER ||
                    variant == UiButtonVariant.ESC_MENU_DANGER -> c.dangerText
                else -> c.iconTintDefault
            }
            iconImage.drawable = theme.icons.drawable(leadingIcon, tint)
        }
        invalidateHierarchy()
    }

    override fun draw(batch: Batch, parentAlpha: Float) {
        super.draw(batch, parentAlpha)
        val state = currentState
        if (variant == UiButtonVariant.BATTLE_COMMAND &&
            (state == UiControlState.SELECTED || state == UiControlState.HOVER)
        ) {
            theme.battleCornerBracketDrawable().draw(batch, x, y, width, height)
        }
    }
}
