package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Stack
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.focus.FocusRect
import com.pokemno.client.focus.Focusable
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.overlay.InputRouter

data class ItemSlotData(
    val id: String,
    val name: String,
    val itemIconKey: String? = null,
    val fallbackIcon: UiIcon? = null,
    val quantity: Int = 0,
    val priceText: String? = null,
    val sellPriceText: String? = null,
    val description: String = "",
    val ownedHighlight: Boolean = false,
)

/**
 * Component 5: Compact vertical-split item slot matching Bag (8643-8670):
 * - Dedicated upper sprite zone (48x32) hosting the crisp 1:1 Nearest 24x24 pixel-art icon.
 * - Dedicated lower quantity strip (48x16) below the sprite so 'x12' NEVER covers the sprite.
 * - Full 5 states (normal, hover, pressed, selected, disabled) + empty slot + owned green border.
 */
class ItemSlot(
    override val focusId: String,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    initialData: ItemSlotData? = null,
    private val enabled: Boolean = true,
    private val forcedPreviewState: UiControlState? = null,
    private val onHoverChanged: ((Boolean, ItemSlot, ItemSlotData?) -> Unit)? = null,
    private val onActivateCallback: (ItemSlotData?) -> Unit = {},
) : Table(), Focusable, ThemeAware {

    override var isFocusableEnabled: Boolean = enabled && forcedPreviewState != UiControlState.DISABLED
    override var isFocusableVisible: Boolean = true

    var data: ItemSlotData? = initialData
        private set

    private var hovered: Boolean = false
    private var pressed: Boolean = false
    private var focused: Boolean = false
    private var selected: Boolean = false

    private val iconImage = Image().apply {
        setScaling(Scaling.none) // Integer 1:1 Nearest pixel-art scaling
    }
    private val qtyShadowLabel = Label("", theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.slotQtyShadow)).apply {
        setAlignment(Align.right)
    }
    private val qtyLabel = Label("", theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textPrimary)).apply {
        setAlignment(Align.right)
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

        val spriteRow = Table().apply {
            center()
            add(iconImage).size(sz.itemIconSize, sz.itemIconSize)
        }

        val qtyStack = Stack().apply {
            val shadowWrap = Table().apply {
                pad(sp.xxs, sp.xxs, sp.none, sp.none)
                add(qtyShadowLabel).right()
            }
            val fgWrap = Table().apply {
                pad(sp.none, sp.none, sp.xxs, sp.xxs)
                add(qtyLabel).right()
            }
            add(shadowWrap)
            add(fgWrap)
        }

        val qtyRow = Table().apply {
            bottom().right().pad(sp.none, sp.xs, sp.xxs, sp.xs)
            add(qtyStack).right().bottom()
        }

        // Strict non-overlapping vertical layout: sprite on top, quantity strip below
        top()
        add(spriteRow).width(sz.itemSlotWidth).height(sz.itemSlotSpriteAreaHeight).row()
        add(qtyRow).width(sz.itemSlotWidth).height(sz.itemSlotQtyAreaHeight)

        if (forcedPreviewState == null) {
            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1 && isFocusableEnabled) {
                        hovered = true
                        router.onPointerHover(focusId)
                        applyVisuals(theme)
                        onHoverChanged?.invoke(true, this@ItemSlot, data)
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        pressed = false
                        applyVisuals(theme)
                        onHoverChanged?.invoke(false, this@ItemSlot, data)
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
                    if (wasPressed && isFocusableEnabled && x in 0f..width && y in 0f..height) {
                        if (!router.onPointerActivate(focusId, isTouch = false)) {
                            onActivateCallback(data)
                        }
                    }
                }
            })
        }

        applyVisuals(theme)
    }

    fun setData(newData: ItemSlotData?) {
        data = newData
        applyVisuals(theme)
    }

    fun setSelectedState(isSelected: Boolean) {
        if (selected == isSelected) return
        selected = isSelected
        applyVisuals(theme)
    }

    override fun onFocusChanged(focused: Boolean) {
        this.focused = focused
        applyVisuals(theme)
        if (forcedPreviewState == null) {
            onHoverChanged?.invoke(focused, this, data)
        }
    }

    override fun onActivate() {
        if (isFocusableEnabled && forcedPreviewState == null) {
            onActivateCallback(data)
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        applyVisuals(theme)
    }

    private fun applyVisuals(theme: ThemeEngine) {
        val st = currentState
        val c = theme.tokens.colors
        val item = data

        background = theme.slotStateDrawable(st, ownedBorder = item?.ownedHighlight == true)

        val iconTint = if (st == UiControlState.DISABLED) {
            c.slotDisabledIconTint
        } else {
            Color.WHITE
        }

        val resolvedDrawable = when {
            item == null -> null
            item.itemIconKey != null -> theme.icons.itemDrawable(item.itemIconKey, iconTint)
                ?: item.fallbackIcon?.let { theme.icons.drawable(it, iconTint) }
            item.fallbackIcon != null -> theme.icons.drawable(item.fallbackIcon, iconTint)
            else -> null
        }

        iconImage.drawable = resolvedDrawable
        iconImage.isVisible = resolvedDrawable != null

        val showQty = item != null && item.quantity > 0
        val qtyStr = if (showQty) "x${item.quantity}" else ""
        qtyShadowLabel.style = theme.labelStyle(FontRole.CAPTION, c.slotQtyShadow)
        qtyShadowLabel.setText(qtyStr)
        qtyShadowLabel.isVisible = showQty

        val qtyColor = if (st == UiControlState.DISABLED) c.textDisabled else c.textPrimary
        qtyLabel.style = theme.labelStyle(FontRole.CAPTION, qtyColor)
        qtyLabel.setText(qtyStr)
        qtyLabel.isVisible = showQty

        invalidateHierarchy()
    }
}
