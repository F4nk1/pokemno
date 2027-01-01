package com.pokemno.client.gdx.uikit

import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.overlay.InputRouter

/**
 * 2x2 (or MxN) command grid (e.g., Battle Fight/Bag/Pokemon/Run and 4-move selector).
 */
class CommandGrid(
    scopeId: String,
    columns: Int = 2,
    entries: List<Pair<String, () -> Unit>>,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean = false,
) : Table(), ThemeAware {

    val buttons: List<FocusableButton>
    val focusScope: FocusScope

    init {
        pad(6f)
        defaults().pad(4f).growX()
        buttons = entries.mapIndexed { idx, (label, callback) ->
            val btn = FocusableButton(
                focusId = "$scopeId:cmd_$idx",
                text = label,
                theme = theme,
                router = router,
                isMobile = isMobile,
                onActivateCallback = callback,
            )
            add(btn)
            if ((idx + 1) % columns == 0) row()
            btn
        }
        focusScope = FocusScope(
            scopeId = scopeId,
            policy = FocusPolicy.Grid2D(columns = columns),
            items = buttons,
            defaultFocusId = buttons.firstOrNull()?.focusId,
        )
        applyTheme(theme)
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.panelDrawable()
        buttons.forEach { it.applyTheme(theme) }
        invalidateHierarchy()
    }
}

/**
 * Scrollable vertical list with automatic scroll-to-focus when navigating with keyboard/gamepad.
 */
class FocusableList(
    scopeId: String,
    entries: List<Pair<String, () -> Unit>>,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean = false,
    private val wrap: Boolean = true,
) : Table(), ThemeAware {

    private val listTable = Table()
    private val scrollPane: ScrollPane
    val buttons: MutableList<FocusableButton> = mutableListOf()
    val focusScope: FocusScope

    init {
        listTable.top().left()
        scrollPane = ScrollPane(listTable, theme.scrollPaneStyle()).apply {
            setFadeScrollBars(false)
            setOverscroll(false, false)
            setScrollingDisabled(true, false)
        }
        add(scrollPane).grow()

        focusScope = FocusScope(
            scopeId = scopeId,
            policy = FocusPolicy.LinearVertical(wrap = wrap),
            onEnsureVisible = { targetId -> scrollToFocusId(targetId) },
        )

        setEntries(entries)
        applyTheme(theme)
    }

    fun setEntries(entries: List<Pair<String, () -> Unit>>) {
        listTable.clearChildren()
        buttons.clear()
        entries.forEachIndexed { idx, (label, callback) ->
            val btn = FocusableButton(
                focusId = "${focusScope.scopeId}:row_$idx",
                text = label,
                theme = theme,
                router = router,
                isMobile = isMobile,
                onActivateCallback = callback,
            )
            buttons += btn
            listTable.add(btn).growX().padBottom(4f).row()
        }
        focusScope.setItems(buttons)
        focusScope.defaultFocusId = buttons.firstOrNull()?.focusId
        listTable.invalidateHierarchy()
    }

    fun scrollToFocusId(focusId: String) {
        val target = buttons.firstOrNull { it.focusId == focusId } ?: return
        listTable.validate()
        scrollPane.validate()
        val coords = target.localToActorCoordinates(scrollPane.actor, Vector2(0f, 0f))
        scrollPane.scrollTo(coords.x, coords.y, target.width, target.height, false, true)
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.panelDrawable()
        scrollPane.style = theme.scrollPaneStyle()
        buttons.forEach { it.applyTheme(theme) }
        invalidateHierarchy()
    }
}

/**
 * 2D slot grid (e.g. 6x5 PC Box or inventory tiles) with full 4-way keyboard/gamepad and touch support.
 */
class SlotGrid(
    scopeId: String,
    columns: Int = 6,
    slotLabels: List<String>,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean = false,
    private val onSlotSelected: (Int, String) -> Unit,
) : Table(), ThemeAware {

    val slots: List<FocusableButton>
    val focusScope: FocusScope

    init {
        pad(6f)
        defaults().pad(3f).growX()
        slots = slotLabels.mapIndexed { idx, label ->
            val btn = FocusableButton(
                focusId = "$scopeId:slot_$idx",
                text = label,
                theme = theme,
                router = router,
                isMobile = isMobile,
            ) {
                onSlotSelected(idx, label)
            }
            add(btn)
            if ((idx + 1) % columns == 0) row()
            btn
        }
        focusScope = FocusScope(
            scopeId = scopeId,
            policy = FocusPolicy.Grid2D(columns = columns),
            items = slots,
            defaultFocusId = slots.firstOrNull()?.focusId,
        )
        applyTheme(theme)
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.panelDrawable()
        slots.forEach { it.applyTheme(theme) }
        invalidateHierarchy()
    }
}
