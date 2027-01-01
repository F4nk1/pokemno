package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.overlay.InputRouter

/**
 * Component 1: Classic draggable desktop-MMO window (Settings, Bag, Pokedex, PC Box, Login).
 * - Slate-blue header bar (#3E505E) with crisp title, optional icon/header slot, and close 'x' button.
 * - Dragging on the header clamps strictly inside the UI viewport and brings window to front.
 * - Zero hardcoded colors, sizes, or margins: 100% sourced from ThemeEngine.tokens.
 */
open class DraggableWindow(
    val windowId: String,
    title: String,
    protected val theme: ThemeEngine,
    protected val router: InputRouter,
    private val headerIcon: UiIcon? = null,
    private val draggable: Boolean = true,
    private val closable: Boolean = true,
    private val hasTopTabStrip: Boolean = false,
    private val onCloseRequested: (() -> Unit)? = null,
) : Table(), ThemeAware {

    val topTabStripSlot: Table = Table()
    val headerBar: Table = Table()
    val headerAccessorySlot: Table = Table()
    val bodyContainer: Table = Table()
    val footerContainer: Table = Table()
    private val windowFrame: Table = Table()

    var onDragged: (() -> Unit)? = null

    private val titleIconImage: Image? = headerIcon?.let { icon ->
        Image(theme.icons.drawable(icon, theme.tokens.colors.windowHeaderText)).apply {
            setScaling(Scaling.fit)
        }
    }
    private val titleLabel = ThemedLabel(title, FontRole.TITLE, theme) { it.textPrimary }
    private val closeButton: UiButton?

    private var dragging: Boolean = false
    private val dragStartStage = Vector2()
    private var windowStartX: Float = 0f
    private var windowStartY: Float = 0f

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        clip = true
        top().left()

        headerBar.pad(sp.xxs, sp.md, sp.xxs, sp.xs)
        if (titleIconImage != null) {
            headerBar.add(titleIconImage).size(sz.iconSm, sz.iconSm).padRight(sp.sm)
        }
        titleLabel.setEllipsis(true)
        headerBar.add(titleLabel).left().growX().minWidth(0f)
        headerBar.add(headerAccessorySlot).right().padRight(sp.xs)

        closeButton = if (closable) {
            UiButton(
                focusId = "$windowId:close",
                text = "",
                theme = theme,
                router = router,
                variant = UiButtonVariant.ICON,
                leadingIcon = UiIcon.CLOSE_X,
                fixedIconSize = sz.iconXs,
                iconTintOverride = { theme.tokens.colors.windowCloseGlyph },
            ) {
                if (onCloseRequested != null) {
                    onCloseRequested.invoke()
                } else {
                    isVisible = false
                }
            }.also { btn ->
                headerBar.add(btn).size(sz.windowCloseSize, sz.windowCloseSize).right()
            }
        } else {
            null
        }

        bodyContainer.top().left().pad(sp.md)
        footerContainer.right().pad(sp.none, sp.md, sp.md, sp.md)

        windowFrame.top().left()
        windowFrame.add(headerBar).growX().minWidth(0f).prefWidth(0f).height(sz.windowTitleHeight).row()
        windowFrame.add(bodyContainer).grow().minWidth(0f).prefWidth(0f).row()
        windowFrame.add(footerContainer).growX().minWidth(0f).prefWidth(0f)

        if (hasTopTabStrip) {
            topTabStripSlot.bottom().center().padLeft(sp.lg).padRight(sp.lg)
            // Overlap 2px over the header top border + highlight so the active trapezoid tab fuses seamlessly
            add(topTabStripSlot).growX().minWidth(0f).prefWidth(0f).padBottom(-(theme.tokens.borders.thinPx * 2f)).row()
            add(windowFrame).grow().minWidth(0f).prefWidth(0f)
            // Ensure topTabStripSlot renders on top of the frame's top border line
            topTabStripSlot.toFront()
        } else {
            add(windowFrame).grow().minWidth(0f).prefWidth(0f)
        }

        // Any touch brings the draggable window to top z-order
        addListener(object : InputListener() {
            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                toFront()
                return false
            }
        })

        if (draggable) {
            headerBar.addListener(object : InputListener() {
                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    if (closeButton != null && event.target != null && event.target.isDescendantOf(closeButton)) {
                        return false
                    }
                    if (event.target != null && event.target.isDescendantOf(headerAccessorySlot)) {
                        return false
                    }
                    toFront()
                    dragging = true
                    dragStartStage.set(event.stageX, event.stageY)
                    windowStartX = this@DraggableWindow.x
                    windowStartY = this@DraggableWindow.y
                    return true
                }

                override fun touchDragged(event: InputEvent, x: Float, y: Float, pointer: Int) {
                    if (!dragging) return
                    val dx = event.stageX - dragStartStage.x
                    val dy = event.stageY - dragStartStage.y
                    setPositionClamped(windowStartX + dx, windowStartY + dy)
                    onDragged?.invoke()
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    dragging = false
                }
            })
        }

        applyWindowBaseTheme(theme)
    }

    fun setTitle(text: String) {
        titleLabel.setText(text)
    }

    fun setPositionClamped(targetX: Float, targetY: Float) {
        val st = stage
        if (st == null) {
            setPosition(targetX, targetY)
            return
        }
        val margin = theme.tokens.spacing.xs
        val maxX = (st.width - width - margin).coerceAtLeast(margin)
        val maxY = (st.height - height - margin).coerceAtLeast(margin)
        setPosition(targetX.coerceIn(margin, maxX), targetY.coerceIn(margin, maxY))
    }

    fun clampToStage() {
        setPositionClamped(x, y)
    }

    private fun applyWindowBaseTheme(theme: ThemeEngine) {
        background = null
        windowFrame.background = theme.windowBodyDrawable()
        headerBar.background = theme.windowHeaderDrawable()
        titleLabel.style = theme.labelStyle(FontRole.TITLE, theme.tokens.colors.windowHeaderText)
        if (headerIcon != null && titleIconImage != null) {
            titleIconImage.drawable = theme.icons.drawable(headerIcon, theme.tokens.colors.windowHeaderText)
        }
        closeButton?.applyTheme(theme)
    }

    override fun applyTheme(theme: ThemeEngine) {
        applyWindowBaseTheme(theme)
        if (hasTopTabStrip) {
            ThemePropagation.propagate(topTabStripSlot, theme)
        }
        ThemePropagation.propagate(headerAccessorySlot, theme)
        ThemePropagation.propagate(bodyContainer, theme)
        ThemePropagation.propagate(footerContainer, theme)
        invalidateHierarchy()
    }
}
