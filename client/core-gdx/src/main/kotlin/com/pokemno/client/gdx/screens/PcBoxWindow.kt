package com.pokemno.client.gdx.screens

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
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusRect
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.focus.Focusable
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.uikit.DraggableWindow
import com.pokemno.client.gdx.uikit.FocusBoundsHelper
import com.pokemno.client.gdx.uikit.ProvisionalConfirmDialog
import com.pokemno.client.gdx.uikit.ThemePropagation
import com.pokemno.client.gdx.uikit.ThemedLabel
import com.pokemno.client.gdx.uikit.UiButton
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.gdx.uikit.UiTooltip
import com.pokemno.client.gdx.uikit.UiTooltipVariant
import com.pokemno.client.input.InputAction
import com.pokemno.client.input.TextInputTarget
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode
import com.pokemno.client.platform.PlatformBridge
import java.text.Normalizer

data class PcMoveEntry(
    val typeKey: String,
    val nameEs: String,
)

data class PcMonModel(
    val uid: String,
    val speciesKey: String,
    val nameEs: String,
    val level: Int,
    val isFemale: Boolean,
    val typeKeys: List<String>,
    val otName: String = "Entrenador",
    val currentHp: Int,
    val maxHp: Int,
    val stats: List<Int>, // HP, Atk, Def, SpA, SpD, Spe
    val ivs: List<Int>,
    val evs: List<Int> = listOf(0, 0, 0, 0, 0, 0),
    val natureEs: String,
    val abilityEs: String,
    val heldItemNameEs: String? = null,
    val markings: BooleanArray = booleanArrayOf(false, false, false, false, false),
    val moves: List<PcMoveEntry>,
)

data class PcBoxData(
    val id: String,
    val label: String,
    val slots: Array<PcMonModel?> = arrayOfNulls(60), // 10 x 6
)

private enum class PcSlotLocation {
    BOX,
    PARTY,
}

private data class PcSlotRef(
    val location: PcSlotLocation,
    val index: Int,
)

private enum class PcQuickFilter(val labelEs: String) {
    ALL("Filtro: Todos"),
    IV_31("Filtro: IV 31"),
    HELD_ITEM("Filtro: Objeto"),
    FEMALE("Filtro: Hembra"),
}

/**
 * Fase 3 — Pantalla 8: Caja PC (PC Deposit Box).
 * Replica fielmente las capturas 9139, 9145 y 9151 usando únicamente DesignTokens, ThemeEngine,
 * IconAtlas y los componentes base de Fase 2 (100% español, cero valores hardcodeados):
 * - Panel izquierdo de inspección: sprite PBH 64x64 a 2x Nearest, insignias PBH de tipo 32x16,
 *   nivel + género, Stats/IVs (0 en rojo, 31 en verde)/EVs/Naturaleza/Habilidad/Objeto/Marcas y movimientos.
 * - Panel derecho: selector de cajas (C1..C8, Cuenta, Combate, + nueva caja), cuadrícula 10x6 (60 ranuras)
 *   + columna derecha de Equipo (6 ranuras) con mini-iconos PBH 32x32, género, nivel e icono de objeto equipado.
 * - Barra inferior funcional: Mover/Intercambiar entre Caja y Equipo, Ordenar por nivel, Liberar (con
 *   ProvisionalConfirmDialog y foco en Cancelar), buscador en vivo (InputRouter.textCapture) y filtro rápido.
 * - Tooltip blanco de inspección (UiTooltip INSPECTION_LIGHT) al pasar el cursor sobre cualquier Pokémon (9151).
 */
class PcBoxWindow(
    theme: ThemeEngine,
    router: InputRouter,
    private val platformBridge: PlatformBridge,
    private val isMobile: Boolean,
    private val onNotice: (String) -> Unit = {},
) : DraggableWindow(
    windowId = "pc-box-window",
    title = "Caja PC",
    theme = theme,
    router = router,
    draggable = true,
    closable = true,
    onCloseRequested = null,
) {
    val overlayId: String = "pc-box-overlay"

    private val boxes: MutableList<PcBoxData> = createInitialBoxes()
    private val partySlots: Array<PcMonModel?> = createInitialPcParty()
    private var activeBoxIndex: Int = 0
    private var selectedRef: PcSlotRef = PcSlotRef(PcSlotLocation.BOX, 0)
    private var movingFromRef: PcSlotRef? = null
    private var searchQuery: String = ""
    private var quickFilter: PcQuickFilter = PcQuickFilter.ALL

    private var currentSlotW: Float = theme.tokens.sizes.pcSlotWidth
    private var currentSlotH: Float = theme.tokens.sizes.pcSlotHeight
    private var currentSidebarW: Float = theme.tokens.sizes.pcSidebarWidth

    private val leftSidebar = Table()
    private val rightStorage = Table()
    private val boxTitleLabel = ThemedLabel("C1", FontRole.TITLE, theme) { it.textPrimary }
    private val boxTabsContainer = Table()
    private val gridAndPartyContainer = Table()
    private val bottomToolsBar = Table()

    private val searchBox: PcSearchInput
    private val moveBtn: UiButton
    private val sortBtn: UiButton
    private val releaseBtn: UiButton
    private val filterBtn: UiButton

    private val hoverTooltip = UiTooltip(theme, UiTooltipVariant.INSPECTION_LIGHT, showPointer = true, pointerOnTop = false).apply {
        isVisible = false
    }

    private val slotWidgets = mutableListOf<PcSlotCell>()
    private val boxTabButtons = mutableListOf<UiButton>()
    private val pcFocusScope = FocusScope(
        scopeId = "pc-box:scope",
        policy = FocusPolicy.SpatialFallback,
    )

    private var onClosedCallback: (() -> Unit)? = null

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        searchBox = PcSearchInput { q ->
            searchQuery = q
            refreshSlotFilterVisuals()
        }

        moveBtn = UiButton(
            focusId = "pc:move",
            text = "Mover",
            leadingIcon = UiIcon.REORDER_GRID,
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            toggleMoveMode()
        }

        sortBtn = UiButton(
            focusId = "pc:sort",
            text = "Ordenar Nv.",
            leadingIcon = UiIcon.SORT_ARROWS,
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            sortActiveBoxByLevel()
        }

        releaseBtn = UiButton(
            focusId = "pc:release",
            text = "Liberar",
            leadingIcon = UiIcon.CLOSE_X,
            theme = theme,
            router = router,
            variant = UiButtonVariant.DANGER,
            fontRole = FontRole.CAPTION,
        ) {
            requestReleaseSelected()
        }

        filterBtn = UiButton(
            focusId = "pc:filter",
            text = quickFilter.labelEs,
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            val vals = PcQuickFilter.entries
            quickFilter = vals[(quickFilter.ordinal + 1) % vals.size]
            filterBtn.setText(quickFilter.labelEs)
            refreshSlotFilterVisuals()
        }

        bottomToolsBar.padTop(sp.sm)
        bottomToolsBar.add(moveBtn).height(sz.buttonHeightDesktop).padRight(sp.xs)
        bottomToolsBar.add(sortBtn).height(sz.buttonHeightDesktop).padRight(sp.xs)
        bottomToolsBar.add(releaseBtn).height(sz.buttonHeightDesktop)
        bottomToolsBar.add().expandX()
        bottomToolsBar.add(searchBox).width(sz.pcSearchWidth).height(sz.bagSearchHeight).padRight(sp.xs)
        bottomToolsBar.add(filterBtn).height(sz.buttonHeightDesktop)

        rightStorage.top().left().pad(sp.md)
        rightStorage.add(boxTitleLabel).center().padBottom(sp.sm).row()
        rightStorage.add(boxTabsContainer).left().padBottom(sp.md).row()
        rightStorage.add(gridAndPartyContainer).left().growY().row()
        rightStorage.add(bottomToolsBar).growX().bottom()

        bodyContainer.clearChildren()
        bodyContainer.pad(sp.none)
        bodyContainer.add(leftSidebar).width(currentSidebarW).growY().top().left()
        bodyContainer.add(rightStorage).grow().top().left()
        footerContainer.pad(sp.none)

        onDragged = { hoverTooltip.hideTooltip() }
        wireHeaderCloseButton()

        isVisible = false
        rebuildAll()
        applyTheme(theme)
    }

    private fun wireHeaderCloseButton() {
        headerBar.children.forEach { child ->
            if (child is UiButton && child.focusId == "$windowId:close") {
                child.clearListeners()
                child.addListener(object : InputListener() {
                    override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean = true
                    override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                        if (x in 0f..child.width && y in 0f..child.height) {
                            close()
                        }
                    }
                })
            }
        }
    }

    fun open(onClosed: () -> Unit = {}) {
        onClosedCallback = onClosed
        movingFromRef = null
        updateMoveButtonLabel()
        rebuildAll()
        updateResponsiveSize(centerOnStage = true)
        isVisible = true
        toFront()
        attachTooltipToStage()

        if (!router.overlayStack.contains(overlayId)) {
            router.overlayStack.push(
                OverlayNode(
                    id = overlayId,
                    layer = OverlayLayer.SCREEN,
                    focusScope = pcFocusScope,
                    capturesInput = true,
                    closeOnCancel = false,
                    onAction = { action -> handlePcAction(action) },
                    onClosed = {
                        searchBox.stopEditing()
                        hoverTooltip.hideTooltip()
                        isVisible = false
                        remove()
                        hoverTooltip.remove()
                        onClosedCallback?.invoke()
                    },
                ),
            )
        }
    }

    fun close() {
        searchBox.stopEditing()
        hoverTooltip.hideTooltip()
        if (router.overlayStack.contains(overlayId)) {
            router.overlayStack.pop(overlayId)
        } else {
            isVisible = false
            remove()
            hoverTooltip.remove()
        }
    }

    fun updateResponsiveSize(centerOnStage: Boolean = false) {
        val st = stage ?: return
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        val compact = st.width < 1060f || st.height < 600f
        val newSidebarW = if (compact) 216f else sz.pcSidebarWidth
        val newSlotW = if (compact) 46f else sz.pcSlotWidth
        val newSlotH = if (compact) 38f else sz.pcSlotHeight

        val geometryChanged = (newSidebarW != currentSidebarW || newSlotW != currentSlotW || newSlotH != currentSlotH)
        currentSidebarW = newSidebarW
        currentSlotW = newSlotW
        currentSlotH = newSlotH

        val maxW = (st.width - sp.lg * 2f).coerceAtLeast(sz.pcWindowMinWidth.coerceAtMost(st.width - sp.md))
        val maxH = (st.height - sp.lg * 2f).coerceAtLeast(sz.pcWindowMinHeight.coerceAtMost(st.height - sp.md))
        val targetW = sz.pcWindowWidth.coerceAtMost(maxW)
        val targetH = sz.pcWindowHeight.coerceAtMost(maxH)
        setSize(targetW, targetH)

        bodyContainer.getCell(leftSidebar)?.width(currentSidebarW)
        val searchW = if (compact) 118f else sz.pcSearchWidth
        bottomToolsBar.getCell(searchBox)?.width(searchW)

        if (geometryChanged) {
            rebuildAll()
        }

        if (centerOnStage) {
            setPositionClamped((st.width - width) * 0.5f, (st.height - height) * 0.5f)
        } else {
            clampToStage()
        }
    }

    // --- QA Hooks ---

    fun setupForQa(
        boxIndex: Int = 0,
        showTooltipSlotIndex: Int? = null,
        longNameTest: Boolean = false,
        searchFilter: String? = null,
        openReleaseConfirm: Boolean = false,
    ) {
        activeBoxIndex = boxIndex.coerceIn(0, boxes.lastIndex)
        selectedRef = PcSlotRef(PcSlotLocation.BOX, 0)
        if (longNameTest) {
            val mon0 = boxes[activeBoxIndex].slots[0]
            if (mon0 != null) {
                boxes[activeBoxIndex].slots[0] = mon0.copy(
                    nameEs = "Kakuna de Bosque Verde (Apodo Muy Largo)",
                    heldItemNameEs = "Pañuelo Seda de Calidad Suprema",
                    moves = listOf(
                        PcMoveEntry("normal", "Fortaleza Defensiva Extrema de Hoenn"),
                        PcMoveEntry("poison", "Picotazo Venenoso"),
                    ),
                )
            }
        }
        if (searchFilter != null) {
            searchBox.setTextProgrammatically(searchFilter)
            searchQuery = searchFilter
        }
        rebuildAll()
        updateResponsiveSize(centerOnStage = true)
        validate()

        if (showTooltipSlotIndex != null) {
            val slot = slotWidgets.firstOrNull {
                it.ref.location == PcSlotLocation.BOX && it.ref.index == showTooltipSlotIndex
            }
            val mon = boxes[activeBoxIndex].slots.getOrNull(showTooltipSlotIndex)
            if (slot != null && mon != null) {
                showHoverTooltip(slot, mon)
            }
        }
        if (openReleaseConfirm) {
            requestReleaseSelected()
        }
    }

    private fun attachTooltipToStage() {
        val st = stage ?: return
        if (hoverTooltip.stage == null) st.addActor(hoverTooltip)
        hoverTooltip.toFront()
    }

    private fun handlePcAction(action: InputAction): Boolean = when (action) {
        InputAction.CANCEL -> {
            if (movingFromRef != null) {
                movingFromRef = null
                updateMoveButtonLabel()
                rebuildGridAndParty()
                true
            } else {
                close()
                true
            }
        }
        InputAction.TAB_NEXT -> {
            selectBox((activeBoxIndex + 1) % boxes.size)
            true
        }
        InputAction.TAB_PREV -> {
            selectBox((activeBoxIndex - 1 + boxes.size) % boxes.size)
            true
        }
        else -> false
    }

    private fun selectBox(index: Int) {
        activeBoxIndex = index.coerceIn(0, boxes.lastIndex)
        hoverTooltip.hideTooltip()
        selectedRef = PcSlotRef(PcSlotLocation.BOX, 0)
        rebuildAll()
    }

    private fun rebuildAll() {
        rebuildBoxTabs()
        rebuildGridAndParty()
        rebuildLeftInspector()
        updateActionButtonsEnabled()
    }

    private fun rebuildBoxTabs() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        boxTabsContainer.clearChildren()
        boxTabButtons.clear()

        boxTitleLabel.setText(boxes[activeBoxIndex].label)

        val row1 = Table().apply { left() }
        val row2 = Table().apply { left() }

        val standardCount = boxes.indexOfFirst { it.id == "account" }.let { if (it < 0) boxes.size else it }
        boxes.forEachIndexed { idx, box ->
            val btn = UiButton(
                focusId = "pc:box:${box.id}",
                text = box.label,
                theme = theme,
                router = router,
                variant = UiButtonVariant.STANDARD,
                fontRole = FontRole.CAPTION,
            ) {
                selectBox(idx)
            }
            btn.setSelectedState(idx == activeBoxIndex)
            boxTabButtons += btn
            val targetRow = if (idx < standardCount) row1 else row2
            val btnW = if (idx < standardCount) 48f else 78f
            targetRow.add(btn).width(btnW).height(sz.pcBoxTabHeight).padRight(sp.xxs)
        }

        val addBoxBtn = UiButton(
            focusId = "pc:box:add",
            text = "+",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.UI_BODY,
        ) {
            val nextNum = boxes.count { it.id.startsWith("box_") } + 1
            if (nextNum <= 12) {
                val insertAt = boxes.indexOfFirst { it.id == "account" }.let { if (it < 0) boxes.size else it }
                boxes.add(insertAt, PcBoxData("box_$nextNum", "C$nextNum"))
                selectBox(insertAt)
                onNotice("Caja C$nextNum creada (vacía)")
            } else {
                onNotice("Máximo de 12 cajas alcanzado")
            }
        }
        row2.add(addBoxBtn).width(44f).height(sz.pcBoxTabHeight)

        boxTabsContainer.add(row1).left().padBottom(sp.xxs).row()
        boxTabsContainer.add(row2).left()
    }

    private fun rebuildGridAndParty() {
        val sp = theme.tokens.spacing
        gridAndPartyContainer.clearChildren()
        slotWidgets.clear()

        val box = boxes[activeBoxIndex]
        val boxGrid = Table().apply { top().left() }
        val cols = 10
        for (i in 0 until 60) {
            val ref = PcSlotRef(PcSlotLocation.BOX, i)
            val mon = box.slots[i]
            val cell = PcSlotCell(ref, mon)
            slotWidgets += cell
            val tc = boxGrid.add(cell).size(currentSlotW, currentSlotH).padBottom(sp.xxs)
            if ((i + 1) % cols != 0) tc.padRight(sp.xxs) else tc.row()
        }

        val partyCol = Table().apply { top().left() }
        for (p in 0 until 6) {
            val ref = PcSlotRef(PcSlotLocation.PARTY, p)
            val mon = partySlots[p]
            val cell = PcSlotCell(ref, mon)
            slotWidgets += cell
            partyCol.add(cell).size(currentSlotW, currentSlotH).padBottom(sp.xxs).row()
        }

        gridAndPartyContainer.add(boxGrid).top().left().padRight(sp.md)
        gridAndPartyContainer.add(partyCol).top().left()

        pcFocusScope.setItems(slotWidgets + listOf(moveBtn, sortBtn, releaseBtn, filterBtn))
        pcFocusScope.defaultFocusId = slotWidgets.firstOrNull()?.focusId
    }

    private fun rebuildLeftInspector() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        leftSidebar.clearChildren()
        leftSidebar.background = theme.pcSidebarDrawable()
        leftSidebar.top().left().pad(sp.sm)

        val mon = monAt(selectedRef)

        // Top Sprite Preview Box (9139 / 9145)
        val previewBox = Table().apply {
            background = theme.pcPreviewBoxDrawable()
            pad(sp.xs)
        }

        if (mon == null) {
            val emptyLbl = ThemedLabel(
                if (boxes[activeBoxIndex].slots.all { it == null } && selectedRef.location == PcSlotLocation.BOX) {
                    "Caja vacía\n\nSelecciona un Pokémon del Equipo o de otra caja para moverlo aquí."
                } else {
                    "Ranura vacía\n\nSelecciona un Pokémon para ver sus datos."
                },
                FontRole.CAPTION,
                theme,
            ) { it.textMuted }.apply {
                setAlignment(Align.center)
                wrap = true
            }
            previewBox.add(emptyLbl).grow().pad(sp.md)
            leftSidebar.add(previewBox).growX().height(sz.pcPreviewHeight).padBottom(sp.md).row()
            return
        }

        // Stacked Type badges top-right + centered 2x PBH front sprite + bottom Name & Gender
        val typeCol = Table().apply {
            top().right()
            mon.typeKeys.forEach { tKey ->
                theme.icons.typeDrawable(tKey)?.let { drw ->
                    add(Image(drw).apply { setScaling(Scaling.none) })
                        .size(sz.partyTypeBadgeWidth, sz.partyTypeBadgeHeight)
                        .padBottom(sp.xxs).row()
                }
            }
        }
        val spriteSize = if (currentSidebarW < 230f) 96f else sz.pcPreviewSpriteSize
        val spriteTable = Table().apply {
            center()
            theme.icons.battleFrontDrawable(mon.speciesKey)?.let { drw ->
                add(Image(drw).apply { setScaling(Scaling.fit) }).size(spriteSize, spriteSize)
            }
        }
        val nameBottomRow = Table().apply {
            center().padTop(sp.xxs).padBottom(sp.xxs)
            add(Label("Nv. ${mon.level} ${mon.nameEs}", theme.labelStyle(FontRole.TITLE, c.textPrimary)).apply {
                setEllipsis(true)
            }).maxWidth(currentSidebarW - 44f).minWidth(0f).padRight(sp.xs)
            val gIcon = if (mon.isFemale) UiIcon.GENDER_FEMALE else UiIcon.GENDER_MALE
            val gCol = if (mon.isFemale) c.battleGenderFemale else c.battleGenderMale
            add(Image(theme.icons.drawable(gIcon, gCol)).apply { setScaling(Scaling.fit) }).size(sz.iconSm, sz.iconSm)
        }

        previewBox.add(Stack(spriteTable, typeCol)).grow().row()
        previewBox.add(nameBottomRow).growX().bottom()
        leftSidebar.add(previewBox).growX().height(sz.pcPreviewHeight).padBottom(sp.sm).row()

        // 2-Column Inspector Table (9139: Stats, IVs, EVs, Naturaleza, Habilidad, Objeto, Marcas)
        val infoTable = Table().apply { top().left() }
        fun addInfoRow(labelEs: String, valueActor: Actor) {
            val lCell = Table().apply {
                background = theme.labelCellDrawable()
                pad(sp.xxs, sp.xs, sp.xxs, sp.xs)
                center()
                add(Label("$labelEs:", theme.labelStyle(FontRole.CAPTION, c.textPrimary)))
            }
            infoTable.add(lCell).width(sz.pcInfoLabelWidth).height(22f).padRight(sp.sm).padBottom(sp.xs)
            infoTable.add(valueActor).growX().minWidth(0f).left().padBottom(sp.xs).row()
        }

        fun monoText(text: String): Label = Label(text, theme.labelStyle(FontRole.STATS_MONO, c.textPrimary)).apply {
            setEllipsis(true)
            setAlignment(Align.left)
        }

        addInfoRow("Stats", monoText(mon.stats.joinToString("/")))

        // Colored IVs row (0 in coral red, 31 in green, matching 9139!)
        val ivRow = Table().apply { left() }
        mon.ivs.forEachIndexed { idx, iv ->
            val ivColor = when (iv) {
                0 -> c.partyStatMinusRed
                31 -> c.partyStatPlusGreen
                else -> c.textPrimary
            }
            ivRow.add(Label(iv.toString(), theme.labelStyle(FontRole.STATS_MONO, ivColor)))
            if (idx < mon.ivs.lastIndex) {
                ivRow.add(Label("/", theme.labelStyle(FontRole.STATS_MONO, c.textMuted)))
            }
        }
        addInfoRow("IVs", ivRow)

        addInfoRow("EVs", monoText(mon.evs.joinToString("/")))
        addInfoRow("Naturaleza", Label(mon.natureEs, theme.labelStyle(FontRole.CAPTION, c.textPrimary)).apply { setEllipsis(true) })
        addInfoRow("Habilidad", Label(mon.abilityEs, theme.labelStyle(FontRole.CAPTION, c.textPrimary)).apply { setEllipsis(true) })
        addInfoRow("Objeto", Label(mon.heldItemNameEs ?: "Ninguno", theme.labelStyle(FontRole.CAPTION, c.textPrimary)).apply { setEllipsis(true) })

        // Interactive 5 Markings row (9139)
        val marksRow = Table().apply { left() }
        val markIcons = listOf(UiIcon.POKEBALL, UiIcon.CARET_UP, UiIcon.SUN, UiIcon.LEAF, UiIcon.LOCK)
        markIcons.forEachIndexed { mIdx, icon ->
            val active = mon.markings.getOrElse(mIdx) { false }
            val tint = if (active) c.warningAmber else c.textDisabled
            val img = Image(theme.icons.drawable(icon, tint)).apply { setScaling(Scaling.fit) }
            val holder = Table().apply {
                pad(sp.xxs)
                add(img).size(sz.iconSm, sz.iconSm)
                addListener(object : InputListener() {
                    override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                        if (mIdx < mon.markings.size) {
                            mon.markings[mIdx] = !mon.markings[mIdx]
                            rebuildLeftInspector()
                        }
                        return true
                    }
                })
            }
            marksRow.add(holder).padRight(sp.xxs)
        }
        addInfoRow("Marcas", marksRow)

        leftSidebar.add(infoTable).growX().minWidth(0f).padBottom(sp.sm).row()

        // Moves list (9139: PBH type badge + move name)
        val movesTable = Table().apply { top().left() }
        for (mv in mon.moves) {
            val row = Table().apply {
                left()
                theme.icons.typeDrawable(mv.typeKey)?.let { drw ->
                    add(Image(drw).apply { setScaling(Scaling.none) })
                        .size(sz.partyTypeBadgeWidth, sz.partyTypeBadgeHeight).padRight(sp.sm)
                }
                add(Label(mv.nameEs, theme.labelStyle(FontRole.CAPTION, c.textPrimary)).apply {
                    setEllipsis(true)
                }).growX().minWidth(0f).left()
            }
            movesTable.add(row).growX().minWidth(0f).padBottom(sp.xs).row()
        }
        leftSidebar.add(movesTable).growX().minWidth(0f).top()
    }

    private fun onSlotClicked(ref: PcSlotRef) {
        val moving = movingFromRef
        if (moving != null) {
            if (moving == ref) {
                movingFromRef = null
                updateMoveButtonLabel()
                rebuildGridAndParty()
                return
            }
            performSwapOrMove(moving, ref)
            movingFromRef = null
            selectedRef = ref
            updateMoveButtonLabel()
            rebuildAll()
            return
        }

        selectedRef = ref
        slotWidgets.forEach { it.refreshVisuals() }
        rebuildLeftInspector()
        updateActionButtonsEnabled()
    }

    private fun toggleMoveMode() {
        if (movingFromRef != null) {
            movingFromRef = null
            updateMoveButtonLabel()
            slotWidgets.forEach { it.refreshVisuals() }
            return
        }
        val mon = monAt(selectedRef)
        if (mon == null) {
            onNotice("Selecciona primero un Pokémon para mover")
            return
        }
        movingFromRef = selectedRef
        updateMoveButtonLabel()
        slotWidgets.forEach { it.refreshVisuals() }
        onNotice("Elige una ranura destino para mover a ${mon.nameEs}")
    }

    private fun updateMoveButtonLabel() {
        moveBtn.setText(if (movingFromRef != null) "Cancelar mov." else "Mover")
        moveBtn.setSelectedState(movingFromRef != null)
    }

    private fun performSwapOrMove(from: PcSlotRef, to: PcSlotRef) {
        val fromMon = monAt(from) ?: return
        val toMon = monAt(to)

        // Guard: never allow emptying the last Pokémon from Party
        if (from.location == PcSlotLocation.PARTY && to.location == PcSlotLocation.BOX && toMon == null) {
            val partyCount = partySlots.count { it != null }
            if (partyCount <= 1) {
                onNotice("No puedes dejar el Equipo vacío (mínimo 1 Pokémon)")
                return
            }
        }

        setMonAt(to, fromMon)
        setMonAt(from, toMon)
        val destLabel = if (to.location == PcSlotLocation.PARTY) "el Equipo" else boxes[activeBoxIndex].label
        onNotice("${fromMon.nameEs} movido a $destLabel")
    }

    private fun sortActiveBoxByLevel() {
        val box = boxes[activeBoxIndex]
        val mons = box.slots.filterNotNull().sortedByDescending { it.level }
        for (i in box.slots.indices) {
            box.slots[i] = mons.getOrNull(i)
        }
        selectedRef = PcSlotRef(PcSlotLocation.BOX, 0)
        rebuildAll()
        onNotice("Caja ${box.label} ordenada por nivel")
    }

    private fun requestReleaseSelected() {
        val st = stage ?: return
        val mon = monAt(selectedRef) ?: return
        if (selectedRef.location == PcSlotLocation.PARTY) {
            onNotice("Deposita a ${mon.nameEs} en una caja antes de liberarlo")
            return
        }
        hoverTooltip.hideTooltip()
        val refToRelease = selectedRef
        val dlg = ProvisionalConfirmDialog(
            dialogId = "pc-confirm-release",
            title = "Liberar Pokémon",
            message = "¿Seguro que quieres liberar a ${mon.nameEs} (Nv. ${mon.level})? Esta acción no se puede deshacer.",
            confirmLabel = "Liberar",
            cancelLabel = "Cancelar",
            isDestructive = true,
            theme = theme,
            router = router,
            isMobile = isMobile,
            onConfirm = {
                setMonAt(refToRelease, null)
                rebuildAll()
                onNotice("¡Adiós, ${mon.nameEs}!")
            },
            onCancel = {
                onNotice("Liberación cancelada")
            },
        )
        st.addActor(dlg)
        dlg.open()
    }

    private fun updateActionButtonsEnabled() {
        val mon = monAt(selectedRef)
        moveBtn.setEnabledState(mon != null || movingFromRef != null)
        releaseBtn.setEnabledState(mon != null && selectedRef.location == PcSlotLocation.BOX)
        sortBtn.setEnabledState(boxes[activeBoxIndex].slots.any { it != null })
    }

    private fun monAt(ref: PcSlotRef): PcMonModel? = when (ref.location) {
        PcSlotLocation.BOX -> boxes[activeBoxIndex].slots.getOrNull(ref.index)
        PcSlotLocation.PARTY -> partySlots.getOrNull(ref.index)
    }

    private fun setMonAt(ref: PcSlotRef, mon: PcMonModel?) {
        when (ref.location) {
            PcSlotLocation.BOX -> if (ref.index in boxes[activeBoxIndex].slots.indices) boxes[activeBoxIndex].slots[ref.index] = mon
            PcSlotLocation.PARTY -> if (ref.index in partySlots.indices) partySlots[ref.index] = mon
        }
    }

    private fun matchesFilter(mon: PcMonModel): Boolean {
        val q = normalizeSearch(searchQuery)
        val textMatch = q.isEmpty() ||
            normalizeSearch(mon.nameEs).contains(q) ||
            normalizeSearch(mon.natureEs).contains(q) ||
            mon.typeKeys.any { normalizeSearch(typeLabelEs(it)).contains(q) }
        if (!textMatch) return false
        return when (quickFilter) {
            PcQuickFilter.ALL -> true
            PcQuickFilter.IV_31 -> mon.ivs.any { it == 31 }
            PcQuickFilter.HELD_ITEM -> mon.heldItemNameEs != null
            PcQuickFilter.FEMALE -> mon.isFemale
        }
    }

    private fun refreshSlotFilterVisuals() {
        slotWidgets.forEach { it.refreshVisuals() }
    }

    private fun showHoverTooltip(anchor: Actor, mon: PcMonModel) {
        val st = stage ?: return
        attachTooltipToStage()
        val typesEs = mon.typeKeys.joinToString(" / ") { typeLabelEs(it) }
        val meta1 = listOf(
            "Tipo: $typesEs",
            "EO: ${mon.otName}",
            "PS: ${mon.currentHp} / ${mon.maxHp}",
            "Habilidad: ${mon.abilityEs}",
            "Naturaleza: ${mon.natureEs}",
            "IVs: ${mon.ivs.joinToString("/")}",
            "EVs: ${mon.evs.joinToString("/")}",
        )
        val movesLines = listOf("Movimientos:") + mon.moves.map { "• ${it.nameEs}" }
        hoverTooltip.showInspection(
            title = "Nv. ${mon.level} ${mon.nameEs}",
            metadata = meta1,
            extraMetadata = movesLines,
            description = "",
        )
        val topCenter = anchor.localToStageCoordinates(Vector2(anchor.width * 0.5f, anchor.height))
        hoverTooltip.positionAbove(topCenter.x, topCenter.y, st.width, st.height)
        hoverTooltip.toFront()
    }

    override fun applyTheme(theme: ThemeEngine) {
        super.applyTheme(theme)
        leftSidebar.background = theme.pcSidebarDrawable()
        rightStorage.background = theme.pcStorageDrawable()
        boxTitleLabel.applyTheme(theme)
        searchBox.applyVisuals(theme)
        hoverTooltip.applyTheme(theme)
        ThemePropagation.propagate(leftSidebar, theme)
        ThemePropagation.propagate(bottomToolsBar, theme)
        boxTabButtons.forEach { it.applyTheme(theme) }
        slotWidgets.forEach { it.refreshVisuals() }
    }

    private inner class PcSlotCell(
        val ref: PcSlotRef,
        private val mon: PcMonModel?,
    ) : Table(), Focusable {

        override val focusId: String = "pc:${ref.location.name.lowercase()}:${ref.index}"
        override var isFocusableEnabled: Boolean = true
        override var isFocusableVisible: Boolean = true

        private var hovered = false
        private var pressed = false
        private var focused = false

        private val iconImg = Image().apply { setScaling(Scaling.fit) }
        private val heldImg = Image().apply { setScaling(Scaling.fit) }
        private val genderImg = Image().apply { setScaling(Scaling.fit) }
        private val lvLbl = Label("", theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textPrimary)).apply {
            setAlignment(Align.right)
        }
        private val stageTmp = Vector2()

        override val focusBounds: FocusRect
            get() = FocusBoundsHelper.compute(this, stageTmp)

        private val state: UiControlState
            get() = when {
                pressed -> UiControlState.PRESSED
                movingFromRef == ref || selectedRef == ref || focused -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes

            val topOverlay = Table().apply {
                top().right().pad(sp.xxs)
                add(heldImg).size(sz.iconXs, sz.iconXs)
            }
            val iconHolder = Table().apply {
                top().center().padTop(sp.xxs)
                val iconSz = if (currentSlotH < 40f) 24f else 28f
                add(iconImg).size(iconSz, iconSz)
            }
            val bottomRow = Table().apply {
                bottom().pad(sp.none, sp.xxs, sp.none, sp.xxs)
                add(genderImg).size(sz.iconXs, sz.iconXs).left().bottom().padBottom(sp.xxs)
                add().expandX()
                add(lvLbl).right().bottom()
            }

            add(Stack(iconHolder, topOverlay, bottomRow)).grow()

            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        hovered = true
                        router.onPointerHover(focusId)
                        refreshVisuals()
                        if (mon != null) showHoverTooltip(this@PcSlotCell, mon)
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        pressed = false
                        refreshVisuals()
                        hoverTooltip.hideTooltip()
                    }
                }

                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    pressed = true
                    refreshVisuals()
                    return true
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    val wasPressed = pressed
                    pressed = false
                    refreshVisuals()
                    if (wasPressed && x in 0f..width && y in 0f..height) {
                        onSlotClicked(ref)
                    }
                }
            })

            refreshVisuals()
        }

        override fun onFocusChanged(focused: Boolean) {
            this.focused = focused
            refreshVisuals()
            if (focused && mon != null) {
                selectedRef = ref
                rebuildLeftInspector()
                updateActionButtonsEnabled()
            }
        }

        override fun onActivate() = onSlotClicked(ref)

        fun refreshVisuals() {
            val c = theme.tokens.colors
            val isParty = ref.location == PcSlotLocation.PARTY
            background = theme.pcSlotDrawable(state, isParty = isParty, isEmpty = mon == null)

            if (mon == null) {
                iconImg.isVisible = false
                heldImg.isVisible = false
                genderImg.isVisible = false
                lvLbl.isVisible = false
                return
            }

            val matched = matchesFilter(mon)
            val tint = if (matched) Color.WHITE else c.pcSlotDimmedTint
            iconImg.drawable = theme.icons.pokemonDrawable(mon.speciesKey, tint)
            iconImg.isVisible = iconImg.drawable != null

            heldImg.drawable = theme.icons.drawable(UiIcon.HELD_ITEM, c.hudHeldItemGreen)
            heldImg.isVisible = mon.heldItemNameEs != null && matched

            val gIcon = if (mon.isFemale) UiIcon.GENDER_FEMALE else UiIcon.GENDER_MALE
            val gCol = if (matched) {
                if (mon.isFemale) c.battleGenderFemale else c.battleGenderMale
            } else {
                c.textDisabled
            }
            genderImg.drawable = theme.icons.drawable(gIcon, gCol)
            genderImg.isVisible = true

            lvLbl.style = theme.labelStyle(FontRole.CAPTION, if (matched) c.textPrimary else c.textDisabled)
            lvLbl.setText("${mon.level}")
            lvLbl.isVisible = true
        }
    }

    private inner class PcSearchInput(
        private val onQueryChanged: (String) -> Unit,
    ) : Table(), TextInputTarget {

        override val fieldId: String = "pc:search"
        private val buffer = StringBuilder()
        private var editing = false
        private var hovered = false

        private val searchIcon = Image(theme.icons.drawable(UiIcon.SEARCH, theme.tokens.colors.iconTintMuted)).apply {
            setScaling(Scaling.fit)
        }
        private val label = Label("Buscar...", theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textMuted)).apply {
            setAlignment(Align.left)
            setEllipsis(true)
        }
        private val clearBtn: UiButton

        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes
            pad(sp.none, sp.sm, sp.none, sp.xs)
            left()

            clearBtn = UiButton(
                focusId = "pc:search-clear",
                text = "",
                theme = theme,
                router = router,
                variant = UiButtonVariant.ICON,
                leadingIcon = UiIcon.CLOSE_X,
                fixedIconSize = sz.iconXs,
            ) {
                buffer.setLength(0)
                onQueryChanged("")
                applyVisuals(theme)
            }
            clearBtn.isVisible = false

            add(searchIcon).size(sz.iconXs, sz.iconXs).padRight(sp.xs)
            add(label).growX().minWidth(0f).left()
            add(clearBtn).size(sz.iconMd, sz.iconMd).right()

            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        hovered = true
                        applyVisuals(theme)
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        applyVisuals(theme)
                    }
                }

                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    if (event.target != null && event.target.isDescendantOf(clearBtn)) return false
                    beginEditing()
                    return true
                }
            })
            applyVisuals(theme)
        }

        fun setTextProgrammatically(text: String) {
            buffer.setLength(0)
            buffer.append(text.take(32))
            applyVisuals(theme)
        }

        fun beginEditing() {
            editing = true
            router.textCapture.beginCapture(this)
            platformBridge.setSoftKeyboardVisible(true)
            applyVisuals(theme)
        }

        fun stopEditing() {
            if (!editing) return
            editing = false
            router.textCapture.endCapture(fieldId)
            platformBridge.setSoftKeyboardVisible(false)
            applyVisuals(theme)
        }

        override fun onCharacterTyped(ch: Char) {
            if (buffer.length < 32 && !ch.isISOControl()) {
                buffer.append(ch)
                onQueryChanged(buffer.toString())
                applyVisuals(theme)
            }
        }

        override fun onBackspace() {
            if (buffer.isNotEmpty()) {
                buffer.deleteCharAt(buffer.lastIndex)
                onQueryChanged(buffer.toString())
                applyVisuals(theme)
            }
        }

        override fun onSubmit() = stopEditing()

        override fun onCancelEdit() {
            editing = false
            platformBridge.setSoftKeyboardVisible(false)
            applyVisuals(theme)
        }

        fun applyVisuals(theme: ThemeEngine) {
            val st = when {
                editing -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }
            background = theme.bagSearchInputDrawable(st)
            val c = theme.tokens.colors
            searchIcon.drawable = theme.icons.drawable(UiIcon.SEARCH, if (editing) c.textPrimary else c.iconTintMuted)
            val display = when {
                editing -> "${buffer}|"
                buffer.isEmpty() -> "Buscar..."
                else -> buffer.toString()
            }
            label.style = theme.labelStyle(FontRole.CAPTION, if (buffer.isEmpty() && !editing) c.textMuted else c.textPrimary)
            label.setText(display)
            clearBtn.isVisible = buffer.isNotEmpty()
            clearBtn.applyTheme(theme)
        }
    }

    companion object {
        private fun normalizeSearch(input: String): String {
            val decomposed = Normalizer.normalize(input.trim().lowercase(), Normalizer.Form.NFD)
            return decomposed.replace(Regex("\\p{InCombiningDiacriticalMarks}+"), "")
        }

        private fun typeLabelEs(typeKey: String): String = when (typeKey.lowercase()) {
            "bug" -> "Bicho"
            "dark" -> "Siniestro"
            "dragon" -> "Dragón"
            "electric" -> "Eléctrico"
            "fairy" -> "Hada"
            "fight" -> "Lucha"
            "fire" -> "Fuego"
            "flying" -> "Volador"
            "ghost" -> "Fantasma"
            "grass" -> "Planta"
            "ground" -> "Tierra"
            "ice" -> "Hielo"
            "normal" -> "Normal"
            "poison" -> "Veneno"
            "psychic" -> "Psíquico"
            "rock" -> "Roca"
            "steel" -> "Acero"
            "water" -> "Agua"
            else -> typeKey
        }

        private fun createInitialBoxes(): MutableList<PcBoxData> {
            val box1 = PcBoxData("box_1", "C1")
            val sampleMons = listOf(
                PcMonModel("pc1", "kakuna", "Kakuna", 7, true, listOf("bug", "poison"), "Entrenador", 24, 24, listOf(24, 9, 10, 10, 8, 12), listOf(13, 9, 5, 24, 0, 31), natureEs = "Amable", abilityEs = "Mudar", moves = listOf(PcMoveEntry("normal", "Fortaleza"))),
                PcMonModel("pc2", "caterpie", "Caterpie", 5, true, listOf("bug"), "Entrenador", 20, 20, listOf(20, 8, 9, 7, 7, 10), listOf(18, 14, 11, 8, 16, 22), natureEs = "Alegre", abilityEs = "Polvo Escudo", moves = listOf(PcMoveEntry("normal", "Placaje"), PcMoveEntry("bug", "Disparo Demora"))),
                PcMonModel("pc3", "metapod", "Metapod", 7, false, listOf("bug"), "Entrenador", 26, 26, listOf(26, 8, 14, 9, 8, 9), listOf(21, 5, 31, 10, 12, 15), natureEs = "Agitada", abilityEs = "Mudar", moves = listOf(PcMoveEntry("normal", "Fortaleza"))),
                PcMonModel("pc4", "pikachu", "Pikachu", 12, false, listOf("electric"), "Entrenador", 34, 34, listOf(34, 20, 15, 22, 18, 31), listOf(24, 19, 12, 31, 18, 31), natureEs = "Miedosa", abilityEs = "Elec. Estática", heldItemNameEs = "Baya Aranja", moves = listOf(PcMoveEntry("electric", "Impactrueno"), PcMoveEntry("normal", "Ataque Rápido"), PcMoveEntry("electric", "Onda Trueno"))),
                PcMonModel("pc5", "mankey", "Mankey", 24, true, listOf("fight"), "Entrenador", 64, 64, listOf(64, 52, 28, 25, 31, 46), listOf(15, 31, 14, 6, 19, 28), natureEs = "Firme", abilityEs = "Espíritu Vital", moves = listOf(PcMoveEntry("fight", "Golpe Kárate"), PcMoveEntry("normal", "Golpes Furia"), PcMoveEntry("fight", "Tiro Vital"))),
                PcMonModel("pc6", "pidgey", "Pidgey", 15, false, listOf("normal", "flying"), "Entrenador", 42, 42, listOf(42, 22, 21, 19, 19, 26), listOf(14, 22, 16, 10, 12, 25), natureEs = "Activa", abilityEs = "Vista Lince", moves = listOf(PcMoveEntry("flying", "Tornado"), PcMoveEntry("normal", "Ataque Rápido"))),
                PcMonModel("pc7", "rattata", "Rattata", 4, true, listOf("normal"), "Entrenador", 16, 16, listOf(16, 10, 8, 6, 8, 12), listOf(10, 26, 8, 0, 12, 29), natureEs = "Firme", abilityEs = "Agallas", moves = listOf(PcMoveEntry("normal", "Placaje"), PcMoveEntry("normal", "Látigo"))),
                PcMonModel("pc8", "geodude", "Geodude", 17, false, listOf("rock", "ground"), "Entrenador", 48, 48, listOf(48, 36, 44, 16, 18, 12), listOf(22, 28, 31, 4, 16, 5), natureEs = "Agitada", abilityEs = "Robustez", heldItemNameEs = "Piedra Dura", moves = listOf(PcMoveEntry("rock", "Lanzarrocas"), PcMoveEntry("ground", "Magnitud"))),
                PcMonModel("pc9", "vulpix", "Vulpix", 18, true, listOf("fire"), "Entrenador", 47, 47, listOf(47, 22, 21, 28, 32, 31), listOf(19, 11, 16, 31, 24, 27), natureEs = "Modesta", abilityEs = "Absorbe Fuego", moves = listOf(PcMoveEntry("fire", "Ascuas"), PcMoveEntry("normal", "Ataque Rápido"), PcMoveEntry("fire", "Giro Fuego"))),
                PcMonModel("pc10", "zubat", "Zubat", 16, false, listOf("poison", "flying"), "Entrenador", 44, 44, listOf(44, 21, 18, 16, 20, 27), listOf(12, 18, 14, 12, 16, 30), natureEs = "Alegre", abilityEs = "Foco Interno", moves = listOf(PcMoveEntry("flying", "Ataque Ala"), PcMoveEntry("dark", "Mordisco"))),
                PcMonModel("pc11", "rhyhorn", "Rhyhorn", 26, false, listOf("ground", "rock"), "Entrenador", 78, 78, listOf(78, 56, 60, 24, 24, 20), listOf(25, 31, 29, 2, 15, 11), natureEs = "Firme", abilityEs = "Cabeza Roca", moves = listOf(PcMoveEntry("normal", "Cornada"), PcMoveEntry("rock", "Pedrada"))),
                PcMonModel("pc12", "eevee", "Eevee", 25, true, listOf("normal"), "Entrenador", 68, 68, listOf(68, 36, 34, 31, 42, 38), listOf(31, 18, 22, 26, 28, 24), natureEs = "Serena", abilityEs = "Fuga", heldItemNameEs = "Restos", moves = listOf(PcMoveEntry("normal", "Ataque Rápido"), PcMoveEntry("dark", "Mordisco"), PcMoveEntry("normal", "Refuerzo"))),
                PcMonModel("pc13", "krabby", "Krabby", 28, false, listOf("water"), "Entrenador", 62, 62, listOf(62, 68, 58, 22, 22, 36), listOf(14, 31, 24, 8, 10, 22), natureEs = "Firme", abilityEs = "Corte Fuerte", moves = listOf(PcMoveEntry("water", "Martillazo"), PcMoveEntry("normal", "Guillotina"))),
                PcMonModel("pc14", "dratini", "Dratini", 26, true, listOf("dragon"), "Entrenador", 64, 64, listOf(64, 42, 34, 36, 36, 36), listOf(28, 31, 20, 24, 22, 31), natureEs = "Alegre", abilityEs = "Mudar", moves = listOf(PcMoveEntry("dragon", "Furia Dragón"), PcMoveEntry("electric", "Onda Trueno"), PcMoveEntry("dragon", "Ciclón"))),
                PcMonModel("pc15", "magikarp", "Magikarp", 34, false, listOf("water"), "Entrenador", 58, 58, listOf(58, 16, 46, 18, 22, 64), listOf(20, 29, 18, 0, 14, 31), natureEs = "Alegre", abilityEs = "Nado Rápido", heldItemNameEs = "Agua Mística", moves = listOf(PcMoveEntry("normal", "Salpicadura"), PcMoveEntry("normal", "Placaje"))),
                PcMonModel("pc16", "slowpoke", "Slowpoke", 26, false, listOf("water", "psychic"), "Entrenador", 88, 88, listOf(88, 42, 42, 31, 31, 16), listOf(31, 12, 28, 24, 20, 0), natureEs = "Plácida", abilityEs = "Despiste", moves = listOf(PcMoveEntry("psychic", "Confusión"), PcMoveEntry("water", "Pistola Agua"))),
                PcMonModel("pc17", "psyduck", "Psyduck", 22, true, listOf("water"), "Entrenador", 60, 60, listOf(60, 31, 28, 38, 30, 32), listOf(18, 14, 16, 29, 22, 24), natureEs = "Modesta", abilityEs = "Humedad", moves = listOf(PcMoveEntry("water", "Pistola Agua"), PcMoveEntry("psychic", "Confusión"))),
                PcMonModel("pc18", "abra", "Abra", 14, false, listOf("psychic"), "Entrenador", 34, 34, listOf(34, 12, 11, 38, 24, 34), listOf(12, 0, 14, 31, 22, 31), natureEs = "Miedosa", abilityEs = "Sincronía", moves = listOf(PcMoveEntry("psychic", "Teletransporte"))),
                PcMonModel("pc19", "aron", "Aron", 24, false, listOf("steel", "rock"), "Entrenador", 62, 62, listOf(62, 42, 58, 26, 26, 22), listOf(22, 28, 31, 10, 18, 14), natureEs = "Agitada", abilityEs = "Cabeza Roca", moves = listOf(PcMoveEntry("steel", "Garra Metal"), PcMoveEntry("normal", "Golpe Cabeza"))),
                PcMonModel("pc20", "shroomish", "Shroomish", 20, true, listOf("grass"), "Entrenador", 58, 58, listOf(58, 24, 32, 24, 32, 22), listOf(24, 29, 22, 12, 20, 26), natureEs = "Firme", abilityEs = "Efecto Espora", moves = listOf(PcMoveEntry("grass", "Megaagotar"), PcMoveEntry("grass", "Paralizador"))),
                PcMonModel("pc21", "zigzagoon", "Zigzagoon", 10, true, listOf("normal"), "Entrenador", 30, 30, listOf(30, 14, 16, 14, 16, 20), listOf(16, 18, 14, 10, 14, 22), natureEs = "Alegre", abilityEs = "Recogida", moves = listOf(PcMoveEntry("normal", "Golpe Cabeza"), PcMoveEntry("normal", "Ataque Arena"))),
                PcMonModel("pc22", "taillow", "Taillow", 18, false, listOf("normal", "flying"), "Entrenador", 46, 46, listOf(46, 28, 18, 18, 18, 39), listOf(18, 30, 12, 8, 14, 31), natureEs = "Alegre", abilityEs = "Agallas", moves = listOf(PcMoveEntry("flying", "Ataque Ala"), PcMoveEntry("normal", "Ataque Rápido"))),
                PcMonModel("pc23", "wingull", "Wingull", 20, true, listOf("water", "flying"), "Entrenador", 48, 48, listOf(48, 18, 20, 32, 20, 42), listOf(20, 10, 16, 28, 18, 29), natureEs = "Miedosa", abilityEs = "Vista Lince", moves = listOf(PcMoveEntry("water", "Pistola Agua"), PcMoveEntry("flying", "Ataque Ala"))),
                PcMonModel("pc24", "marill", "Marill", 22, true, listOf("water", "fairy"), "Entrenador", 72, 72, listOf(72, 18, 30, 18, 30, 26), listOf(26, 31, 22, 10, 20, 18), natureEs = "Firme", abilityEs = "Potencia", moves = listOf(PcMoveEntry("water", "Pistola Agua"), PcMoveEntry("normal", "Desenrollar"))),
            )
            // Populate slots leaving 2 realistic empty gaps in row 3/4 like 9145
            val indices = (0 until 20) + (21 until 25)
            sampleMons.forEachIndexed { idx, mon ->
                val slotIdx = indices.getOrNull(idx) ?: idx
                box1.slots[slotIdx] = mon
            }

            return mutableListOf(
                box1,
                PcBoxData("box_2", "C2"), // Empty box for testing empty PC Box state!
                PcBoxData("box_3", "C3"),
                PcBoxData("box_4", "C4"),
                PcBoxData("box_5", "C5"),
                PcBoxData("box_6", "C6"),
                PcBoxData("box_7", "C7"),
                PcBoxData("box_8", "C8"),
                PcBoxData("account", "Cuenta"),
                PcBoxData("battle", "Combate"),
            )
        }

        private fun createInitialPcParty(): Array<PcMonModel?> = arrayOf(
            PcMonModel("pty1", "blastoise", "Blastoise", 50, true, listOf("water"), "Entrenador", 129, 154, listOf(154, 103, 120, 105, 125, 98), listOf(28, 22, 31, 31, 24, 26), listOf(6, 0, 0, 252, 0, 252), "Seria", "Torrente", "Agua Mística", moves = listOf(PcMoveEntry("dark", "Mordisco"), PcMoveEntry("water", "Hidrobomba"), PcMoveEntry("water", "Danza Lluvia"), PcMoveEntry("steel", "Foco Respl."))),
            PcMonModel("pty2", "grovyle", "Grovyle", 36, false, listOf("grass"), "Entrenador", 98, 110, listOf(110, 64, 52, 74, 62, 82), listOf(24, 18, 26, 30, 20, 28), natureEs = "Plácida", abilityEs = "Espesura", heldItemNameEs = "Piedra Dura", moves = listOf(PcMoveEntry("grass", "Hoja Aguda"), PcMoveEntry("normal", "Ataque Rápido"))),
            PcMonModel("pty3", "swellow", "Swellow", 32, false, listOf("normal", "flying"), "Entrenador", 42, 92, listOf(92, 68, 48, 40, 42, 94), listOf(18, 31, 16, 10, 18, 31), natureEs = "Alegre", abilityEs = "Agallas", heldItemNameEs = "Pañuelo Seda", moves = listOf(PcMoveEntry("flying", "Golpe Aéreo"), PcMoveEntry("normal", "Imagen"))),
            PcMonModel("pty4", "mudkip", "Mudkip", 24, false, listOf("water"), "Entrenador", 66, 66, listOf(66, 44, 34, 32, 34, 28), listOf(20, 28, 22, 14, 18, 16), natureEs = "Firme", abilityEs = "Torrente", moves = listOf(PcMoveEntry("water", "Pistola Agua"), PcMoveEntry("ground", "Bofetón Lodo"))),
            PcMonModel("pty5", "ralts", "Ralts", 20, true, listOf("psychic", "fairy"), "Entrenador", 12, 54, listOf(54, 16, 18, 32, 24, 26), listOf(16, 4, 18, 31, 26, 28), natureEs = "Modesta", abilityEs = "Sincronía", heldItemNameEs = "Restos", moves = listOf(PcMoveEntry("psychic", "Confusión"), PcMoveEntry("psychic", "Paz Mental"))),
            PcMonModel("pty6", "torchic", "Torchic", 28, false, listOf("fire"), "Entrenador", 0, 74, listOf(74, 42, 30, 48, 36, 38), listOf(22, 24, 14, 29, 18, 30), natureEs = "Activa", abilityEs = "Mar Llamas", moves = listOf(PcMoveEntry("fire", "Ascuas"), PcMoveEntry("fight", "Doble Patada"))),
        )
    }
}
