package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.theme.UiTabStyle

data class UiTabItem(
    val id: String,
    val label: String,
    val icon: UiIcon? = null,
    val itemIconKey: String? = null,
    val enabled: Boolean = true,
    val forcedPreviewState: UiControlState? = null,
)

/**
 * Component 3: Multi-style tab bar matching the 3 exact tab patterns in Pictures/:
 * - CLASSIC_TOP: Bag top tabs where active tab merges into header (#415767)
 * - SIDEBAR_VERTICAL: Settings left vertical list with 3px white active indicator (#FDFDFD)
 * - CHAT_COMPACT: Compact flat chat channel tabs (Local, Global, Trade, Whispers, Battle)
 * Supports all 5 states (normal, hover, pressed, selected, disabled) and Q/E cycling.
 */
class UiTabBar(
    private val tabStyle: UiTabStyle,
    private val items: List<UiTabItem>,
    private val theme: ThemeEngine,
    initialIndex: Int = 0,
    private val onTabSelected: (Int, UiTabItem) -> Unit,
) : Table(), ThemeAware {

    var activeIndex: Int = initialIndex.coerceIn(0, (items.size - 1).coerceAtLeast(0))
        private set

    private val tabCells = mutableListOf<TabCell>()

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        left().top()

        items.forEachIndexed { idx, item ->
            val cell = TabCell(idx, item)
            tabCells += cell
            when (tabStyle) {
                UiTabStyle.SIDEBAR_VERTICAL ->
                    add(cell).width(sz.sidebarTabWidth).height(sz.sidebarTabHeight).padBottom(sp.xxs).row()
                UiTabStyle.BAG_TRAPEZOID ->
                    add(cell).growX().uniformX().height(sz.bagTabHeight).padRight(if (idx < items.lastIndex) sp.xxs else sp.none)
                else ->
                    add(cell).height(sz.tabHeight).minWidth(sz.tabMinWidth).padRight(sp.xxs)
            }
        }
        refreshTabs()
    }

    fun selectTab(index: Int) {
        if (items.isEmpty()) return
        val clamped = index.coerceIn(0, items.lastIndex)
        if (!items[clamped].enabled) return
        activeIndex = clamped
        refreshTabs()
        onTabSelected(activeIndex, items[activeIndex])
    }

    fun nextTab() {
        if (items.isEmpty()) return
        for (offset in 1..items.size) {
            val candidate = (activeIndex + offset) % items.size
            if (items[candidate].enabled) {
                selectTab(candidate)
                return
            }
        }
    }

    fun prevTab() {
        if (items.isEmpty()) return
        for (offset in 1..items.size) {
            val candidate = (activeIndex - offset + items.size) % items.size
            if (items[candidate].enabled) {
                selectTab(candidate)
                return
            }
        }
    }

    private fun refreshTabs() {
        tabCells.forEach { it.applyVisuals(theme) }
    }

    override fun applyTheme(theme: ThemeEngine) {
        refreshTabs()
        invalidateHierarchy()
    }

    private inner class TabCell(
        private val index: Int,
        private val item: UiTabItem,
    ) : Table() {

        private var hovered: Boolean = false
        private var pressed: Boolean = false

        private val sidebarIndicator: Image? = if (tabStyle == UiTabStyle.SIDEBAR_VERTICAL) {
            Image(theme.solidDrawable(theme.tokens.colors.sidebarTabIndicator))
        } else {
            null
        }
        private val iconImage: Image? = when {
            item.itemIconKey != null -> Image().apply { setScaling(Scaling.none) }
            item.icon != null -> Image(theme.icons.drawable(item.icon, theme.tokens.colors.iconTintMuted)).apply {
                setScaling(Scaling.fit)
            }
            else -> null
        }
        private val label = Label(
            item.label,
            theme.labelStyle(
                if (tabStyle == UiTabStyle.CHAT_COMPACT) FontRole.CAPTION else FontRole.UI_BODY,
            ),
        ).apply {
            setEllipsis(true)
        }

        private val state: UiControlState
            get() = item.forcedPreviewState ?: when {
                !item.enabled -> UiControlState.DISABLED
                pressed -> UiControlState.PRESSED
                index == activeIndex -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes

            if (tabStyle == UiTabStyle.SIDEBAR_VERTICAL) {
                pad(sp.xxs, sp.xs, sp.xxs, sp.sm)
                left()
                add(sidebarIndicator).size(sz.sidebarIndicatorWidth, sz.sidebarIndicatorHeight).padRight(sp.md)
                if (iconImage != null) {
                    add(iconImage).size(sz.iconSm, sz.iconSm).padRight(sp.sm)
                }
                label.setAlignment(Align.left)
                add(label).growX().left().minWidth(0f)
            } else if (tabStyle == UiTabStyle.BAG_TRAPEZOID) {
                pad(sp.xxs, sp.xs, sp.none, sp.xs)
                center()
                if (iconImage != null) {
                    add(iconImage).size(sz.itemIconSize, sz.itemIconSize).center()
                }
            } else {
                pad(sp.xxs, sp.md, sp.xxs, sp.md)
                center()
                if (iconImage != null) {
                    add(iconImage).size(sz.iconSm, sz.iconSm).padRight(if (item.label.isNotEmpty()) sp.xs else sp.none)
                }
                if (item.label.isNotEmpty()) {
                    label.setAlignment(Align.center)
                    add(label).minWidth(0f)
                }
            }

            if (item.forcedPreviewState == null) {
                addListener(object : InputListener() {
                    override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1 && item.enabled) {
                            hovered = true
                            applyVisuals(theme)
                        }
                    }

                    override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1) {
                            hovered = false
                            pressed = false
                            applyVisuals(theme)
                        }
                    }

                    override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                        if (!item.enabled) return false
                        pressed = true
                        applyVisuals(theme)
                        return true
                    }

                    override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                        val wasPressed = pressed
                        pressed = false
                        applyVisuals(theme)
                        if (wasPressed && item.enabled && x in 0f..width && y in 0f..height) {
                            selectTab(index)
                        }
                    }
                })
            }
        }

        fun applyVisuals(theme: ThemeEngine) {
            val st = state
            val c = theme.tokens.colors
            background = theme.tabStateDrawable(tabStyle, st)

            val role = if (tabStyle == UiTabStyle.CHAT_COMPACT) FontRole.CAPTION else FontRole.UI_BODY
            val textColor = when (st) {
                UiControlState.DISABLED -> c.textDisabled
                UiControlState.SELECTED -> c.textPrimary
                UiControlState.HOVER, UiControlState.PRESSED -> c.textSecondary
                UiControlState.NORMAL -> if (tabStyle == UiTabStyle.SIDEBAR_VERTICAL) c.textMuted else c.textSecondary
            }
            label.style = theme.labelStyle(role, textColor)

            if (sidebarIndicator != null) {
                sidebarIndicator.drawable = theme.solidDrawable(c.sidebarTabIndicator)
                sidebarIndicator.isVisible = (st == UiControlState.SELECTED)
            }

            if (iconImage != null) {
                if (item.itemIconKey != null) {
                    val useFullColor = (st == UiControlState.SELECTED || st == UiControlState.HOVER)
                    iconImage.drawable = if (useFullColor) {
                        theme.icons.itemDrawable(item.itemIconKey)
                    } else {
                        theme.icons.itemDrawableDesaturated(item.itemIconKey)
                            ?: theme.icons.itemDrawable(item.itemIconKey)
                    }
                } else if (item.icon != null) {
                    val iconTint = when (st) {
                        UiControlState.DISABLED -> c.textDisabled
                        UiControlState.SELECTED -> c.textPrimary
                        else -> c.iconTintMuted
                    }
                    iconImage.drawable = theme.icons.drawable(item.icon, iconTint)
                }
            }
            invalidateHierarchy()
        }
    }
}
