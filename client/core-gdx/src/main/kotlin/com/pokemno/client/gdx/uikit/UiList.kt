package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusRect
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.focus.Focusable
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.overlay.InputRouter

data class UiListEntry(
    val id: String,
    val primaryText: String,
    val quantity: Int? = null,
    val trailingText: String? = null,
    val icon: UiIcon? = null,
    val itemIconKey: String? = null,
    val enabled: Boolean = true,
    val forcedPreviewState: UiControlState? = null,
    val onHoverChanged: ((Boolean, Actor) -> Unit)? = null,
    val onSelect: () -> Unit = {},
) {
    /** Canonical right-column display: always formatted as xN when quantity is provided. */
    val resolvedTrailingText: String?
        get() = quantity?.let { "x$it" } ?: trailingText
}

/**
 * Component 4: Dense utilitarian scrollable list (Battle Bag, Bag MT/MO 2-column, Settings lists).
 * - Thin white scrollbar (3px from tokens), empty-state message, ellipsis for long texts,
 *   keyboard/gamepad scroll-to-focus, and all 5 states (normal, hover, pressed, selected, disabled).
 */
class UiList(
    scopeId: String,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val columns: Int = 1,
    private val isMobile: Boolean = false,
    private val emptyText: String = "Sin elementos disponibles.",
    private val rowHeightOverride: Float? = null,
    private val transparentContainer: Boolean = false,
) : Table(), ThemeAware {

    private val contentTable = Table()
    private val scrollPane: ScrollPane
    private val emptyLabel = ThemedLabel(emptyText, FontRole.CAPTION, theme) { it.textMuted }.apply {
        setAlignment(Align.center)
        wrap = true
    }

    private val rows = mutableListOf<ListRow>()
    var selectedEntryId: String? = null
        private set

    val focusScope: FocusScope

    init {
        val sp = theme.tokens.spacing
        pad(if (transparentContainer) sp.none else sp.xs)
        contentTable.top().left()
        scrollPane = ScrollPane(contentTable, theme.scrollPaneStyle()).apply {
            setFadeScrollBars(false)
            setOverscroll(false, false)
            setScrollingDisabled(true, transparentContainer)
        }
        add(scrollPane).grow().minWidth(0f).prefWidth(0f)

        focusScope = FocusScope(
            scopeId = scopeId,
            policy = if (columns > 1) FocusPolicy.Grid2D(columns) else FocusPolicy.LinearVertical(wrap = true),
            onEnsureVisible = { targetId -> scrollToFocusId(targetId) },
        )

        applyTheme(theme)
    }

    fun setEntries(entries: List<UiListEntry>, selectId: String? = null) {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        contentTable.clearChildren()
        rows.clear()
        selectedEntryId = selectId

        if (entries.isEmpty()) {
            contentTable.add(emptyLabel).growX().minWidth(0f).prefWidth(0f).pad(sp.lg).center()
            focusScope.setItems(emptyList())
            focusScope.defaultFocusId = null
            contentTable.invalidateHierarchy()
            return
        }

        val rowHeight = rowHeightOverride ?: if (isMobile) sz.listRowHeightMobile else sz.listRowHeightDesktop
        entries.forEachIndexed { idx, entry ->
            val row = ListRow(
                rowFocusId = "${focusScope.scopeId}:${entry.id}",
                entry = entry,
                alternate = idx % 2 == 1,
            )
            rows += row
            val isLastCol = ((idx + 1) % columns == 0)
            val cell = contentTable.add(row)
                .growX()
                .minWidth(0f)
                .prefWidth(0f)
                .height(rowHeight)
                .padBottom(sp.xxs)
            if (!isLastCol) {
                cell.padRight(sp.xs)
            } else {
                cell.row()
            }
        }
        focusScope.setItems(rows)
        focusScope.defaultFocusId = rows.firstOrNull { it.isFocusableEnabled }?.focusId
        contentTable.invalidateHierarchy()
    }

    fun selectById(entryId: String?) {
        selectedEntryId = entryId
        rows.forEach { it.applyVisuals(theme) }
    }

    fun scrollToFocusId(focusId: String) {
        val target = rows.firstOrNull { it.focusId == focusId } ?: return
        contentTable.validate()
        scrollPane.validate()
        val coords = target.localToActorCoordinates(scrollPane.actor, Vector2(0f, 0f))
        scrollPane.scrollTo(coords.x, coords.y, target.width, target.height, false, true)
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = if (transparentContainer) null else theme.listContainerDrawable()
        scrollPane.style = theme.scrollPaneStyle()
        emptyLabel.applyTheme(theme)
        rows.forEach { it.applyVisuals(theme) }
        invalidateHierarchy()
    }

    private inner class ListRow(
        rowFocusId: String,
        private val entry: UiListEntry,
        private val alternate: Boolean,
    ) : Table(), Focusable {

        override val focusId: String = rowFocusId
        override var isFocusableEnabled: Boolean = entry.enabled && entry.forcedPreviewState != UiControlState.DISABLED
        override var isFocusableVisible: Boolean = true

        private var hovered: Boolean = false
        private var pressed: Boolean = false
        private var focused: Boolean = false

        private val iconImage: Image? = when {
            entry.itemIconKey != null -> Image().apply { setScaling(Scaling.none) }
            entry.icon != null -> Image(theme.icons.drawable(entry.icon, theme.tokens.colors.iconTintDefault)).apply {
                setScaling(Scaling.fit)
            }
            else -> null
        }
        private val primaryLabel = Label(entry.primaryText, theme.labelStyle(FontRole.UI_BODY)).apply {
            setAlignment(Align.left)
            setEllipsis(true)
        }
        private val trailingLabel: Label? = entry.resolvedTrailingText?.let {
            Label(it, theme.labelStyle(FontRole.STATS_MONO, theme.tokens.colors.textSecondary)).apply {
                setAlignment(Align.right)
            }
        }
        private val stageCoordTmp = Vector2()

        override val focusBounds: FocusRect
            get() = FocusBoundsHelper.compute(this, stageCoordTmp)

        private val state: UiControlState
            get() = entry.forcedPreviewState ?: when {
                !isFocusableEnabled -> UiControlState.DISABLED
                pressed -> UiControlState.PRESSED
                focused || selectedEntryId == entry.id -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes
            pad(sp.xxs, sp.md, sp.xxs, sp.md)
            left()
            if (iconImage != null) {
                val iconDim = if (entry.itemIconKey != null) sz.itemIconSize else sz.iconSm
                add(iconImage).size(iconDim, iconDim).padRight(sp.sm)
            }
            add(primaryLabel).growX().minWidth(0f).prefWidth(0f).left()
            if (trailingLabel != null) {
                add(trailingLabel).width(sz.listQtyColWidth).right().padLeft(sp.sm)
            }

            if (entry.forcedPreviewState == null) {
                addListener(object : InputListener() {
                    override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1 && isFocusableEnabled) {
                            hovered = true
                            router.onPointerHover(focusId)
                            applyVisuals(theme)
                            entry.onHoverChanged?.invoke(true, this@ListRow)
                        }
                    }

                    override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1) {
                            hovered = false
                            pressed = false
                            applyVisuals(theme)
                            entry.onHoverChanged?.invoke(false, this@ListRow)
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
                            selectById(entry.id)
                            if (!router.onPointerActivate(focusId, isTouch = isMobile)) {
                                entry.onSelect()
                            }
                        }
                    }
                })
            }

            applyVisuals(theme)
        }

        override fun onFocusChanged(focused: Boolean) {
            this.focused = focused
            applyVisuals(theme)
            if (entry.forcedPreviewState == null) {
                entry.onHoverChanged?.invoke(focused, this)
            }
        }

        override fun onActivate() {
            if (isFocusableEnabled && entry.forcedPreviewState == null) {
                selectById(entry.id)
                entry.onSelect()
            }
        }

        fun applyVisuals(theme: ThemeEngine) {
            val st = state
            val c = theme.tokens.colors
            background = theme.listRowDrawable(st, alternate)
            val primaryColor = if (st == UiControlState.DISABLED) c.textDisabled else c.textPrimary
            val secondaryColor = if (st == UiControlState.DISABLED) c.textDisabled else c.textSecondary
            primaryLabel.style = theme.labelStyle(FontRole.UI_BODY, primaryColor)
            trailingLabel?.style = theme.labelStyle(FontRole.STATS_MONO, secondaryColor)
            if (iconImage != null) {
                if (entry.itemIconKey != null) {
                    val tint = if (st == UiControlState.DISABLED) c.slotDisabledIconTint else com.badlogic.gdx.graphics.Color.WHITE
                    iconImage.drawable = theme.icons.itemDrawable(entry.itemIconKey, tint)
                } else if (entry.icon != null) {
                    val tint = if (st == UiControlState.DISABLED) c.textDisabled else c.iconTintDefault
                    iconImage.drawable = theme.icons.drawable(entry.icon, tint)
                }
            }
            invalidateHierarchy()
        }
    }
}
