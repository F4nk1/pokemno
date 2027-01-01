package com.pokemno.client.gdx.screens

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
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.focus.Focusable
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.theme.UiTabStyle
import com.pokemno.client.gdx.uikit.DraggableWindow
import com.pokemno.client.gdx.uikit.ItemSlot
import com.pokemno.client.gdx.uikit.ItemSlotData
import com.pokemno.client.gdx.uikit.ProvisionalConfirmDialog
import com.pokemno.client.gdx.uikit.ThemePropagation
import com.pokemno.client.gdx.uikit.ThemedLabel
import com.pokemno.client.gdx.uikit.UiButton
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.gdx.uikit.UiList
import com.pokemno.client.gdx.uikit.UiListEntry
import com.pokemno.client.gdx.uikit.UiTabBar
import com.pokemno.client.gdx.uikit.UiTabItem
import com.pokemno.client.gdx.uikit.UiTooltip
import com.pokemno.client.gdx.uikit.UiTooltipVariant
import com.pokemno.client.input.InputAction
import com.pokemno.client.input.TextInputTarget
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode
import com.pokemno.client.platform.PlatformBridge
import java.text.Normalizer

enum class BagPocket(
    val id: String,
    val titleEs: String,
    val tabIconKey: String,
    val fallbackIcon: UiIcon,
) {
    ITEMS("items", "OBJETOS", "berry_pouch", UiIcon.BAG),
    MEDICINE("medicine", "MEDICINA", "potion", UiIcon.MEDICINE),
    BATTLE("battle", "OBJETOS DE COMBATE", "x_attack", UiIcon.PVP),
    KEY_ITEMS("key_items", "OBJETOS CLAVE", "basement_key", UiIcon.KEY_ITEM),
    POKE_BALLS("poke_balls", "POKÉ BALLS", "poke_ball", UiIcon.POKEBALL),
    TM_HM("tm_hm", "MT / MO", "tm_case", UiIcon.LIST),
    BERRIES("berries", "BAYAS", "oran_berry", UiIcon.BERRY),
    COSMETICS("cosmetics", "COSMÉTICOS", "parcel", UiIcon.GIFT),
}

data class BagItemModel(
    val id: String,
    val pocket: BagPocket,
    val sectionTitleEs: String?,
    val nameEs: String,
    val iconKey: String,
    val quantity: Int,
    val price: Int? = null,
    val sellPrice: Int? = null,
    val extraMetaLines: List<String> = emptyList(),
    val descriptionEs: String,
    val usable: Boolean = true,
    val holdable: Boolean = true,
    val registrable: Boolean = false,
    val tossable: Boolean = true,
    val isHm: Boolean = false,
)

interface BagActions {
    fun onUseItem(item: BagItemModel): String?
    fun onGiveItemToParty(item: BagItemModel): String?
    fun isRegisteredInHotbar(itemId: String): Boolean
    fun onToggleHotbarRegistration(item: BagItemModel): String
    fun onNotice(message: String)
}

/**
 * Fase 3 — Pantalla 4: Mochila (Bag).
 * Replica fielmente las capturas 8643, 8652, 8659, 8664, 8670, 8676, 8683, 8689, 8709, 8715 y 8723
 * usando únicamente DesignTokens y los componentes base aprobados de Fase 2:
 * - DraggableWindow con 8 pestañas trapezoidales superiores (UiTabBar BAG_TRAPEZOID) con iconos PBH 24x24
 *   (activo a color fundido en la cabecera #3E505E; inactivos desaturados).
 * - Buscador vivo en la barra de título conectado a InputRouter.textCapture (cero fugas al overworld).
 * - Cuadrícula categorizada de ItemSlot (48x52) y lista MT/MO de 2 columnas (UiList) con cantidad xN a la derecha.
 * - Tooltip blanco de inspección (UiTooltip INSPECTION_LIGHT) con precio, venta, ratio/datos y descripción.
 * - Menú contextual de objeto (Provisional) + diálogo de confirmación (ProvisionalConfirmDialog).
 */
class BagWindow(
    theme: ThemeEngine,
    router: InputRouter,
    private val platformBridge: PlatformBridge,
    private val isMobile: Boolean,
    private val actions: BagActions,
) : DraggableWindow(
    windowId = "bag-window",
    title = "Mochila - OBJETOS",
    theme = theme,
    router = router,
    draggable = true,
    closable = true,
    hasTopTabStrip = true,
    onCloseRequested = null,
) {
    val overlayId: String = "bag-window-overlay"

    private val items: MutableList<BagItemModel> = createInitialBagItems()
    private var activePocket: BagPocket = BagPocket.ITEMS
    private var searchQuery: String = ""
    private var lastGridCols: Int = 10

    private val pocketTabs: UiTabBar
    private val searchBox: BagSearchInput
    private val bodyScroll: ScrollPane
    private val bodyContent = Table()
    private val inspectionTooltip = UiTooltip(theme, UiTooltipVariant.INSPECTION_LIGHT, showPointer = true, pointerOnTop = false).apply {
        isVisible = false
    }
    private val itemContextMenu = Table().apply { isVisible = false }

    private val activeSlots = mutableListOf<ItemSlot>()
    private val activeTmLists = mutableListOf<UiList>()
    private val bagFocusScope = FocusScope(
        scopeId = "bag-window:items",
        policy = FocusPolicy.SpatialFallback,
        onEnsureVisible = { targetId -> scrollToFocusId(targetId) },
    )
    private val focusActorsById = mutableMapOf<String, Actor>()

    private var onWindowClosed: (() -> Unit)? = null

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        // 1. 8 Trapezoid Pocket Tabs sitting seamlessly above headerBar
        val tabItems = BagPocket.entries.map { pocket ->
            UiTabItem(
                id = pocket.id,
                label = pocket.titleEs,
                itemIconKey = pocket.tabIconKey,
                icon = pocket.fallbackIcon,
            )
        }
        pocketTabs = UiTabBar(
            tabStyle = UiTabStyle.BAG_TRAPEZOID,
            items = tabItems,
            theme = theme,
            initialIndex = 0,
        ) { idx, _ ->
            selectPocket(BagPocket.entries[idx])
        }
        topTabStripSlot.add(pocketTabs).growX().minWidth(0f)

        // 2. Recessed Search Input in headerAccessorySlot (8643-8689)
        searchBox = BagSearchInput { query ->
            searchQuery = query
            closeItemContextMenu()
            inspectionTooltip.hideTooltip()
            rebuildPocketBody()
        }
        headerAccessorySlot.add(searchBox).width(sz.bagSearchWidth).height(sz.bagSearchHeight)

        // 3. Scrollable Body Container with thin white scrollbar (8676)
        bodyContainer.clearChildren()
        bodyContainer.pad(sp.md, sp.lg, sp.md, sp.sm)
        bodyContent.top().left()
        bodyScroll = ScrollPane(bodyContent, theme.scrollPaneStyle()).apply {
            setFadeScrollBars(false)
            setOverscroll(false, false)
            setScrollingDisabled(true, false)
        }
        bodyContainer.add(bodyScroll).grow().minWidth(0f).prefWidth(0f)
        footerContainer.pad(sp.none)

        // Hide floating tooltip & context menu whenever the window is dragged
        onDragged = {
            inspectionTooltip.hideTooltip()
            closeItemContextMenu()
        }

        // Wire close button via headerBar override
        wireCloseButton()
        isVisible = false
        rebuildPocketBody()
        applyTheme(theme)
    }

    private fun wireCloseButton() {
        // Intercept clicks on the header close button so it pops the OverlayStack cleanly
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

    fun open(initialPocket: BagPocket? = null, onClosed: () -> Unit = {}) {
        onWindowClosed = onClosed
        if (initialPocket != null) {
            pocketTabs.selectTab(initialPocket.ordinal)
        } else {
            updateTitle()
            rebuildPocketBody()
        }
        updateResponsiveSize(centerOnStage = true)
        isVisible = true
        toFront()
        attachFloatingOverlaysToStage()

        val node = OverlayNode(
            id = overlayId,
            layer = OverlayLayer.SCREEN,
            focusScope = bagFocusScope,
            capturesInput = true,
            closeOnCancel = true,
            onAction = { action ->
                when (action) {
                    InputAction.TAB_NEXT -> {
                        pocketTabs.nextTab()
                        true
                    }
                    InputAction.TAB_PREV -> {
                        pocketTabs.prevTab()
                        true
                    }
                    else -> false
                }
            },
            onClosed = {
                searchBox.stopEditing()
                inspectionTooltip.hideTooltip()
                closeItemContextMenu()
                isVisible = false
                remove()
                inspectionTooltip.remove()
                itemContextMenu.remove()
                onWindowClosed?.invoke()
            },
        )
        if (!router.overlayStack.contains(overlayId)) {
            router.overlayStack.push(node)
        }
    }

    fun close() {
        closeItemContextMenu()
        inspectionTooltip.hideTooltip()
        searchBox.stopEditing()
        if (router.overlayStack.contains(overlayId)) {
            router.overlayStack.pop(overlayId)
        } else {
            isVisible = false
            remove()
            inspectionTooltip.remove()
            itemContextMenu.remove()
        }
    }

    fun selectPocket(pocket: BagPocket) {
        activePocket = pocket
        closeItemContextMenu()
        inspectionTooltip.hideTooltip()
        updateTitle()
        rebuildPocketBody()
        bodyScroll.scrollY = 0f
    }

    fun updateResponsiveSize(centerOnStage: Boolean = false) {
        val st = stage ?: return
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val maxW = (st.width - sp.xl * 2f).coerceAtLeast(sz.bagWindowMinWidth.coerceAtMost(st.width - sp.md))
        val maxH = (st.height - sp.xl * 2f).coerceAtLeast(sz.bagWindowMinHeight.coerceAtMost(st.height - sp.md))
        val targetW = sz.bagWindowWidth.coerceAtMost(maxW)
        val targetH = sz.bagWindowHeight.coerceAtMost(maxH)
        setSize(targetW, targetH)

        // Responsive search input width for compact viewports (e.g. 960x540)
        val searchW = if (targetW < 540f) sz.bagSearchWidth * 0.72f else sz.bagSearchWidth
        headerAccessorySlot.getCell(searchBox)?.width(searchW)

        val newCols = computeGridColumns(targetW)
        if (newCols != lastGridCols) {
            lastGridCols = newCols
            rebuildPocketBody()
        }

        if (centerOnStage) {
            setPositionClamped((st.width - width) * 0.5f, (st.height - height) * 0.5f)
        } else {
            clampToStage()
        }
    }

    // --- QA Hooks (used strictly by --capture-dir verification shots) ---

    fun selectPocketForQa(pocket: BagPocket) {
        pocketTabs.selectTab(pocket.ordinal)
        updateResponsiveSize(centerOnStage = true)
    }

    fun setSearchQueryForQa(query: String) {
        searchBox.setTextProgrammatically(query)
        searchQuery = query
        rebuildPocketBody()
    }

    fun injectLongNamesForQa() {
        val idx = items.indexOfFirst { it.id == "hm_cut" }
        if (idx >= 0) {
            items[idx] = items[idx].copy(
                nameEs = "MO - Corte Supersónico Especial de Hoenn (Prueba de Recorte)",
            )
        }
        val idx2 = items.indexOfFirst { it.id == "tm_ice_beam" }
        if (idx2 >= 0) {
            items[idx2] = items[idx2].copy(
                nameEs = "MT - Rayo Hielo Absoluto de Precisión Extrema (Texto Largo)",
            )
        }
        rebuildPocketBody()
    }

    fun showTooltipForItemIdForQa(itemId: String) {
        validate()
        bodyScroll.validate()
        val item = items.firstOrNull { it.id == itemId } ?: return
        val slot = activeSlots.firstOrNull { it.data?.id == itemId }
        if (slot != null) {
            slot.setSelectedState(true)
            showInspectionTooltipFor(slot, item)
        }
    }

    fun openContextMenuForItemIdForQa(itemId: String) {
        validate()
        bodyScroll.validate()
        val item = items.firstOrNull { it.id == itemId } ?: return
        val anchor = focusActorsById.entries.firstOrNull { it.key.endsWith(":$itemId") }?.value ?: this
        openProvisionalItemContextMenu(item, anchor)
    }

    fun openTossConfirmForItemIdForQa(itemId: String) {
        val item = items.firstOrNull { it.id == itemId } ?: return
        openProvisionalTossConfirm(item)
    }

    private fun attachFloatingOverlaysToStage() {
        val st = stage ?: return
        if (inspectionTooltip.stage == null) st.addActor(inspectionTooltip)
        if (itemContextMenu.stage == null) st.addActor(itemContextMenu)
        inspectionTooltip.toFront()
        itemContextMenu.toFront()
    }

    private fun updateTitle() {
        setTitle("Mochila - ${activePocket.titleEs}")
    }

    private fun computeGridColumns(windowW: Float): Int {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val usableW = (windowW - sp.lg * 2f - sz.scrollbarWidth - sp.lg).coerceAtLeast(sz.itemSlotWidth * 4f)
        val perSlot = sz.itemSlotWidth + sp.sm
        return (usableW / perSlot).toInt().coerceIn(5, 11)
    }

    private fun filteredPocketItems(): List<BagItemModel> {
        val q = normalizeSearch(searchQuery)
        return items.filter { item ->
            item.pocket == activePocket && item.quantity > 0 && (
                q.isEmpty() ||
                    normalizeSearch(item.nameEs).contains(q) ||
                    normalizeSearch(item.sectionTitleEs ?: "").contains(q)
                )
        }
    }

    private fun rebuildPocketBody() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        bodyContent.clearChildren()
        activeSlots.clear()
        activeTmLists.clear()
        focusActorsById.clear()

        val pocketItems = filteredPocketItems()
        val focusables = mutableListOf<Focusable>()

        if (pocketItems.isEmpty()) {
            val emptyMsg = if (searchQuery.isNotBlank()) {
                "No se encontraron objetos para \"${searchQuery.trim()}\"."
            } else {
                "Este bolsillo está vacío."
            }
            val emptyLbl = ThemedLabel(emptyMsg, FontRole.UI_BODY, theme) { it.textMuted }.apply {
                setAlignment(Align.center)
                wrap = true
            }
            bodyContent.add(emptyLbl).growX().minWidth(0f).prefWidth(0f).padTop(sp.xl * 2f).padLeft(sp.lg).padRight(sp.lg).center()
            updateFocusScope(focusables)
            bodyContent.invalidateHierarchy()
            return
        }

        // Preserve insertion order of section headers
        val grouped = LinkedHashMap<String?, MutableList<BagItemModel>>()
        for (item in pocketItems) {
            grouped.getOrPut(item.sectionTitleEs) { mutableListOf() }.add(item)
        }

        if (activePocket == BagPocket.TM_HM) {
            // Reference 8676: Categorized 2-column flat list using approved UiList base component!
            grouped.forEach { (sectionTitle, sectionItems) ->
                if (!sectionTitle.isNullOrEmpty()) {
                    val headerLbl = ThemedLabel("$sectionTitle:", FontRole.UI_BODY, theme) { it.textPrimary }
                    bodyContent.add(headerLbl).left().padTop(sp.xs).padBottom(sp.sm).row()
                }
                val tmList = UiList(
                    scopeId = "bag:tm:${sectionTitle ?: "default"}",
                    theme = theme,
                    router = router,
                    columns = 2,
                    isMobile = isMobile,
                    rowHeightOverride = sz.bagTmRowHeight,
                    transparentContainer = true,
                )
                val entries = sectionItems.map { item ->
                    UiListEntry(
                        id = item.id,
                        primaryText = item.nameEs,
                        quantity = item.quantity,
                        itemIconKey = item.iconKey,
                        onHoverChanged = { hovered, actor ->
                            if (hovered) {
                                showInspectionTooltipFor(actor, item)
                            } else {
                                inspectionTooltip.hideTooltip()
                            }
                        },
                        onSelect = {
                            val anchor = focusActorsById["${tmList.focusScope.scopeId}:${item.id}"] ?: tmList
                            openProvisionalItemContextMenu(item, anchor)
                        },
                    )
                }
                tmList.setEntries(entries)
                activeTmLists += tmList
                // Register TM rows into unified Bag focus scope
                tmList.focusScope.items.forEach { f ->
                    focusables += f
                    if (f is Actor) {
                        focusActorsById[f.focusId] = f
                    }
                }
                val rowsCount = (sectionItems.size + 1) / 2
                val listH = rowsCount * (sz.bagTmRowHeight + sp.xxs) + sp.xs
                bodyContent.add(tmList).growX().minWidth(0f).prefWidth(0f).height(listH).padBottom(sp.md).row()
            }
            updateFocusScope(focusables)
        } else {
            // References 8643-8683: Categorized ItemSlot grids (48x52 non-overlapping sprite + xN strip)
            val cols = lastGridCols.coerceAtLeast(5)
            grouped.forEach { (sectionTitle, sectionItems) ->
                if (!sectionTitle.isNullOrEmpty()) {
                    val headerLbl = ThemedLabel("$sectionTitle:", FontRole.UI_BODY, theme) { it.textPrimary }
                    bodyContent.add(headerLbl).left().padTop(sp.xs).padBottom(sp.sm).row()
                }
                val grid = Table().apply { top().left() }
                sectionItems.forEachIndexed { idx, item ->
                    val slotData = ItemSlotData(
                        id = item.id,
                        name = item.nameEs,
                        itemIconKey = item.iconKey,
                        fallbackIcon = item.pocket.fallbackIcon,
                        quantity = item.quantity,
                        priceText = item.price?.let { "Precio: $${formatMoney(it)}" },
                        sellPriceText = item.sellPrice?.let { "Venta: $${formatMoney(it)}" },
                        description = item.descriptionEs,
                    )
                    val slot = ItemSlot(
                        focusId = "bag:slot:${item.id}",
                        theme = theme,
                        router = router,
                        initialData = slotData,
                        onHoverChanged = { hovered, actor, _ ->
                            if (hovered) {
                                showInspectionTooltipFor(actor, item)
                            } else {
                                inspectionTooltip.hideTooltip()
                            }
                        },
                        onActivateCallback = {
                            val anchor = focusActorsById["bag:slot:${item.id}"] ?: this@BagWindow
                            openProvisionalItemContextMenu(item, anchor)
                        },
                    )
                    activeSlots += slot
                    focusables += slot
                    focusActorsById[slot.focusId] = slot

                    val isRowEnd = ((idx + 1) % cols == 0) || idx == sectionItems.lastIndex
                    val cell = grid.add(slot)
                        .size(sz.itemSlotWidth, sz.itemSlotHeight)
                        .padBottom(sp.sm)
                    if (!isRowEnd) {
                        cell.padRight(sp.sm)
                    } else {
                        cell.row()
                    }
                }
                bodyContent.add(grid).left().padBottom(sp.md).row()
            }
            updateFocusScope(focusables)
        }

        bodyContent.invalidateHierarchy()
    }

    private fun updateFocusScope(focusables: List<Focusable>) {
        bagFocusScope.setItems(focusables)
        bagFocusScope.defaultFocusId = focusables.firstOrNull { it.isFocusableEnabled }?.focusId
    }

    private fun scrollToFocusId(focusId: String) {
        val target = focusActorsById[focusId] ?: return
        bodyContent.validate()
        bodyScroll.validate()
        val coords = target.localToActorCoordinates(bodyScroll.actor, Vector2(0f, 0f))
        bodyScroll.scrollTo(coords.x, coords.y, target.width, target.height, false, true)
    }

    private fun showInspectionTooltipFor(anchor: Actor, item: BagItemModel) {
        if (itemContextMenu.isVisible) return
        val st = stage ?: return
        attachFloatingOverlaysToStage()

        val meta1 = mutableListOf<String>()
        if (item.price != null) {
            meta1 += "Precio: $${formatMoney(item.price)}"
        }
        if (item.sellPrice != null) {
            meta1 += "Venta: $${formatMoney(item.sellPrice)}"
        }
        if (meta1.isEmpty()) {
            meta1 += if (item.pocket == BagPocket.KEY_ITEMS) "Objeto clave (no vendible)" else "No se puede vender"
        }

        inspectionTooltip.showInspection(
            title = item.nameEs,
            metadata = meta1,
            extraMetadata = item.extraMetaLines,
            description = item.descriptionEs,
        )

        val anchorTopCenter = anchor.localToStageCoordinates(Vector2(anchor.width * 0.5f, anchor.height))
        inspectionTooltip.positionAbove(anchorTopCenter.x, anchorTopCenter.y, st.width, st.height)
        inspectionTooltip.toFront()
    }

    private fun openProvisionalItemContextMenu(item: BagItemModel, anchor: Actor) {
        val st = stage ?: return
        attachFloatingOverlaysToStage()
        inspectionTooltip.hideTooltip()

        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        itemContextMenu.clearChildren()
        itemContextMenu.background = theme.popupPanelDrawable()
        itemContextMenu.pad(sp.sm)

        val titleLbl = ThemedLabel("${item.nameEs} • PROVISIONAL", FontRole.CAPTION, theme) { it.textMuted }.apply {
            setEllipsis(true)
        }
        itemContextMenu.add(titleLbl).left().width(sz.bagContextMenuWidth).padLeft(sp.xs).padBottom(sp.xs).row()

        val focusRows = mutableListOf<UiButton>()
        fun addRow(
            id: String,
            label: String,
            icon: UiIcon,
            enabled: Boolean = true,
            danger: Boolean = false,
            onClick: () -> Unit,
        ) {
            val btn = UiButton(
                focusId = "bag-ctx:$id",
                text = label,
                leadingIcon = icon,
                theme = theme,
                router = router,
                variant = if (danger) UiButtonVariant.MENU_ROW_DANGER else UiButtonVariant.MENU_ROW,
                fontRole = FontRole.UI_BODY,
                isMobile = isMobile,
            ) {
                closeItemContextMenu()
                onClick()
            }
            btn.setEnabledState(enabled)
            focusRows += btn
            itemContextMenu.add(btn).width(sz.bagContextMenuWidth).padBottom(sp.xxs).row()
        }

        addRow("use", "Usar", UiIcon.CHECKMARK, enabled = item.usable) {
            val feedback = actions.onUseItem(item)
            if (item.pocket == BagPocket.MEDICINE || item.pocket == BagPocket.BERRIES || item.id == "repel" || item.id == "super_repel" || item.id == "max_repel") {
                decrementItem(item.id, 1)
            }
            actions.onNotice(feedback ?: "Usado: ${item.nameEs}")
        }

        if (item.pocket != BagPocket.KEY_ITEMS && item.pocket != BagPocket.TM_HM) {
            addRow("give", "Dar a Pokémon", UiIcon.HELD_ITEM, enabled = item.holdable) {
                val feedback = actions.onGiveItemToParty(item)
                if (feedback != null) {
                    decrementItem(item.id, 1)
                    actions.onNotice(feedback)
                }
            }
        }

        if (item.registrable) {
            val registered = actions.isRegisteredInHotbar(item.id)
            addRow(
                id = "register",
                label = if (registered) "Quitar de barra rápida" else "Registrar en barra rápida",
                icon = UiIcon.KEY_ITEM,
            ) {
                val msg = actions.onToggleHotbarRegistration(item)
                actions.onNotice(msg)
            }
        }

        itemContextMenu.add(Image(theme.solidDrawable(c.popupDivider)))
            .growX().height(theme.tokens.borders.thinPx.toFloat()).padTop(sp.xs).padBottom(sp.xs).row()

        addRow(
            id = "toss",
            label = if (item.tossable) "Tirar" else "No se puede tirar",
            icon = UiIcon.CLOSE_X,
            enabled = item.tossable,
            danger = true,
        ) {
            openProvisionalTossConfirm(item)
        }

        addRow("cancel", "Cancelar", UiIcon.CARET_LEFT) {}

        itemContextMenu.pack()
        itemContextMenu.isVisible = true

        val anchorPos = anchor.localToStageCoordinates(Vector2(anchor.width, anchor.height))
        val desiredX = if (anchorPos.x + sp.sm + itemContextMenu.width <= st.width - sp.md) {
            anchorPos.x + sp.sm
        } else {
            anchorPos.x - anchor.width - itemContextMenu.width - sp.sm
        }
        val desiredY = anchorPos.y - itemContextMenu.height
        itemContextMenu.setPosition(
            desiredX.coerceIn(sp.md, (st.width - itemContextMenu.width - sp.md).coerceAtLeast(sp.md)),
            desiredY.coerceIn(sp.md, (st.height - itemContextMenu.height - sp.md).coerceAtLeast(sp.md)),
        )
        itemContextMenu.toFront()

        val scope = FocusScope(
            scopeId = "bag-item-menu",
            policy = FocusPolicy.LinearVertical(wrap = true),
            items = focusRows,
            defaultFocusId = focusRows.firstOrNull { it.isFocusableEnabled }?.focusId,
        )
        router.overlayStack.replaceTopInLayer(
            OverlayNode(
                id = "bag-item-menu",
                layer = OverlayLayer.MODAL,
                focusScope = scope,
                capturesInput = true,
                closeOnCancel = true,
                onClosed = {
                    itemContextMenu.isVisible = false
                },
            ),
        )
    }

    private fun closeItemContextMenu() {
        if (router.overlayStack.contains("bag-item-menu")) {
            router.overlayStack.pop("bag-item-menu")
        }
        itemContextMenu.isVisible = false
    }

    private fun openProvisionalTossConfirm(item: BagItemModel) {
        val st = stage ?: return
        val dlg = ProvisionalConfirmDialog(
            dialogId = "bag-confirm-toss",
            title = "Tirar objeto",
            message = "¿Seguro que quieres tirar 1x ${item.nameEs}? Esta acción descarta el objeto de la mochila.",
            confirmLabel = "Tirar",
            cancelLabel = "Cancelar",
            isDestructive = true,
            theme = theme,
            router = router,
            isMobile = isMobile,
            onConfirm = {
                decrementItem(item.id, 1)
                actions.onNotice("Se tiró 1x ${item.nameEs}")
            },
            onCancel = {
                actions.onNotice("Acción cancelada")
            },
        )
        st.addActor(dlg)
        dlg.open()
    }

    private fun decrementItem(itemId: String, amount: Int) {
        val idx = items.indexOfFirst { it.id == itemId }
        if (idx < 0) return
        val cur = items[idx]
        val nextQty = (cur.quantity - amount).coerceAtLeast(0)
        if (nextQty == 0) {
            items.removeAt(idx)
        } else {
            items[idx] = cur.copy(quantity = nextQty)
        }
        rebuildPocketBody()
    }

    override fun applyTheme(theme: ThemeEngine) {
        super.applyTheme(theme)
        pocketTabs.applyTheme(theme)
        searchBox.applyVisuals(theme)
        bodyScroll.style = theme.scrollPaneStyle()
        inspectionTooltip.applyTheme(theme)
        if (itemContextMenu.isVisible) {
            itemContextMenu.background = theme.popupPanelDrawable()
            ThemePropagation.propagate(itemContextMenu, theme)
        }
        activeSlots.forEach { it.applyTheme(theme) }
        activeTmLists.forEach { it.applyTheme(theme) }
    }

    /**
     * Recessed slate search field inside the Bag header bar (8643-8689),
     * wired cleanly to InputRouter.textCapture so typing never leaks to overworld movement or shortcuts.
     */
    private inner class BagSearchInput(
        private val onQueryChanged: (String) -> Unit,
    ) : Table(), TextInputTarget {

        override val fieldId: String = "bag:search"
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
                focusId = "bag:search-clear",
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
                    if (event.target != null && event.target.isDescendantOf(clearBtn)) {
                        return false
                    }
                    beginEditing()
                    return true
                }
            })

            applyVisuals(theme)
        }

        fun setTextProgrammatically(text: String) {
            buffer.setLength(0)
            buffer.append(text.take(40))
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
            if (buffer.length < 40 && !ch.isISOControl()) {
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

        override fun onSubmit() {
            stopEditing()
        }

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
            val color = if (buffer.isEmpty() && !editing) c.textMuted else c.textPrimary
            label.style = theme.labelStyle(FontRole.CAPTION, color)
            label.setText(display)
            clearBtn.isVisible = buffer.isNotEmpty()
            clearBtn.applyTheme(theme)
        }
    }

    companion object {
        private fun formatMoney(value: Int): String = String.format("%,d", value)

        private fun normalizeSearch(input: String): String {
            val decomposed = Normalizer.normalize(input.trim().lowercase(), Normalizer.Form.NFD)
            return decomposed.replace(Regex("\\p{InCombiningDiacriticalMarks}+"), "")
        }

        /**
         * Authentic Spanish PBH mock Bag inventory mirroring references 8643-8723 across all 8 pockets.
         */
        fun createInitialBagItems(): MutableList<BagItemModel> = mutableListOf(
            // --- 1. OBJETOS (8643 & 8723) ---
            BagItemModel(
                id = "escape_rope",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos de aventura",
                nameEs = "Cuerda Huida",
                iconKey = "escape_rope",
                quantity = 4,
                price = 750,
                sellPrice = 375,
                descriptionEs = "Cuerda larga y resistente que sirve para huir de cuevas y sitios cerrados en general.",
                registrable = true,
            ),
            BagItemModel(
                id = "repel",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos de aventura",
                nameEs = "Repelente",
                iconKey = "repel",
                quantity = 2,
                price = 350,
                sellPrice = 175,
                descriptionEs = "Evita encuentros con Pokémon salvajes débiles durante 100 pasos.",
                registrable = true,
            ),
            BagItemModel(
                id = "super_repel",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos de aventura",
                nameEs = "Superrepelente",
                iconKey = "super_repel",
                quantity = 1,
                price = 500,
                sellPrice = 250,
                descriptionEs = "Evita encuentros con Pokémon salvajes débiles durante 200 pasos.",
                registrable = true,
            ),
            BagItemModel(
                id = "max_repel",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos de aventura",
                nameEs = "Máx. Repelente",
                iconKey = "max_repel",
                quantity = 3,
                price = 700,
                sellPrice = 350,
                descriptionEs = "Evita encuentros con Pokémon salvajes débiles durante 250 pasos.",
                registrable = true,
            ),
            BagItemModel(
                id = "leftovers",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos equipables",
                nameEs = "Restos",
                iconKey = "leftovers",
                quantity = 1,
                price = 4000,
                sellPrice = 2000,
                descriptionEs = "Objeto equipable que restaura poco a poco los PS del Pokémon en combate.",
                usable = false,
            ),
            BagItemModel(
                id = "mystic_water",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos equipables",
                nameEs = "Agua Mística",
                iconKey = "mystic_water",
                quantity = 1,
                price = 1000,
                sellPrice = 500,
                descriptionEs = "Gema en forma de gota que potencia los movimientos de tipo Agua al equiparla.",
                usable = false,
            ),
            BagItemModel(
                id = "hard_stone",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos equipables",
                nameEs = "Piedra Dura",
                iconKey = "hard_stone",
                quantity = 1,
                price = 1000,
                sellPrice = 500,
                descriptionEs = "Piedra indestructible que fortalece los movimientos de tipo Roca al equiparla.",
                usable = false,
            ),
            BagItemModel(
                id = "amulet_coin",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos equipables",
                nameEs = "Moneda Amuleto",
                iconKey = "amulet_coin",
                quantity = 1,
                price = 10000,
                sellPrice = 5000,
                descriptionEs = "Duplica el dinero obtenido tras un combate si el Pokémon que la lleva participa.",
                usable = false,
            ),
            BagItemModel(
                id = "leaf_stone",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos evolutivos",
                nameEs = "Piedra Hoja",
                iconKey = "leaf_stone",
                quantity = 1,
                price = 2100,
                sellPrice = 1050,
                descriptionEs = "Curiosa piedra con dibujo de hoja que hace evolucionar a determinadas especies.",
            ),
            BagItemModel(
                id = "water_stone",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos evolutivos",
                nameEs = "Piedra Agua",
                iconKey = "water_stone",
                quantity = 2,
                price = 2100,
                sellPrice = 1050,
                descriptionEs = "Piedra de un azul cristalino que hace evolucionar a determinadas especies.",
            ),
            BagItemModel(
                id = "fire_stone",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos evolutivos",
                nameEs = "Piedra Fuego",
                iconKey = "fire_stone",
                quantity = 1,
                price = 2100,
                sellPrice = 1050,
                descriptionEs = "Piedra de tono anaranjado que hace evolucionar a determinadas especies.",
            ),
            BagItemModel(
                id = "thunder_stone",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos evolutivos",
                nameEs = "Piedra Trueno",
                iconKey = "thunder_stone",
                quantity = 1,
                price = 2100,
                sellPrice = 1050,
                descriptionEs = "Piedra con dibujo de rayo que hace evolucionar a determinadas especies.",
            ),
            BagItemModel(
                id = "sun_stone",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos evolutivos",
                nameEs = "Piedra Solar",
                iconKey = "sun_stone",
                quantity = 1,
                price = 2100,
                sellPrice = 1050,
                descriptionEs = "Curiosa piedra roja como el sol que hace evolucionar a determinadas especies.",
            ),
            BagItemModel(
                id = "moon_stone",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos evolutivos",
                nameEs = "Piedra Lunar",
                iconKey = "moon_stone",
                quantity = 1,
                price = 2100,
                sellPrice = 1050,
                descriptionEs = "Piedra negra como la noche que hace evolucionar a determinadas especies.",
            ),
            BagItemModel(
                id = "nugget",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos varios",
                nameEs = "Pepita",
                iconKey = "nugget",
                quantity = 2,
                price = 10000,
                sellPrice = 5000,
                descriptionEs = "Pepita de oro puro con un brillo resplandeciente. Alcanza un alto precio en tiendas.",
                usable = false,
            ),
            BagItemModel(
                id = "pearl",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos varios",
                nameEs = "Perla",
                iconKey = "pearl",
                quantity = 1,
                price = 1400,
                sellPrice = 700,
                descriptionEs = "Brillante perla plateada de tamaño discreto que puede venderse en tiendas.",
                usable = false,
            ),
            BagItemModel(
                id = "heart_scale",
                pocket = BagPocket.ITEMS,
                sectionTitleEs = "Objetos varios",
                nameEs = "Escama Corazón",
                iconKey = "heart_scale",
                quantity = 1,
                price = 100,
                sellPrice = 50,
                descriptionEs = "Escama hermosa y poco común con forma de corazón muy apreciada por coleccionistas.",
                usable = false,
            ),

            // --- 2. MEDICINA (8652) ---
            BagItemModel(
                id = "potion",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = null,
                nameEs = "Poción",
                iconKey = "potion",
                quantity = 2,
                price = 300,
                sellPrice = 150,
                descriptionEs = "Medicina en espray que restaura 20 PS de un Pokémon.",
                registrable = true,
            ),
            BagItemModel(
                id = "super_potion",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = null,
                nameEs = "Superpoción",
                iconKey = "super_potion",
                quantity = 2,
                price = 700,
                sellPrice = 350,
                descriptionEs = "Medicina en espray que restaura 50 PS de un Pokémon.",
                registrable = true,
            ),
            BagItemModel(
                id = "rare_candy",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = null,
                nameEs = "Caramelo Raro",
                iconKey = "rare_candy",
                quantity = 4,
                price = 4800,
                sellPrice = 2400,
                descriptionEs = "Caramelo energético que sube de inmediato un nivel a un Pokémon.",
            ),
            BagItemModel(
                id = "hyper_potion",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = null,
                nameEs = "Hiperpoción",
                iconKey = "hyper_potion",
                quantity = 1,
                price = 1200,
                sellPrice = 600,
                descriptionEs = "Medicina en espray que restaura 200 PS de un Pokémon.",
                registrable = true,
            ),
            BagItemModel(
                id = "full_restore",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = null,
                nameEs = "Restau. Todo",
                iconKey = "full_restore",
                quantity = 2,
                price = 3000,
                sellPrice = 1500,
                descriptionEs = "Restaura todos los PS y cura cualquier problema de estado de un Pokémon.",
            ),
            BagItemModel(
                id = "antidote",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = null,
                nameEs = "Antídoto",
                iconKey = "antidote",
                quantity = 1,
                price = 100,
                sellPrice = 50,
                descriptionEs = "Medicina en espray que cura el envenenamiento de un Pokémon.",
            ),
            BagItemModel(
                id = "paralyze_heal",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = null,
                nameEs = "Antiparalizar",
                iconKey = "paralyze_heal",
                quantity = 1,
                price = 200,
                sellPrice = 100,
                descriptionEs = "Medicina en espray que elimina la parálisis de un Pokémon.",
            ),
            BagItemModel(
                id = "revive",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = null,
                nameEs = "Revivir",
                iconKey = "revive",
                quantity = 5,
                price = 1500,
                sellPrice = 750,
                descriptionEs = "Medicina que reanima a un Pokémon debilitado y restaura la mitad de sus PS.",
            ),
            BagItemModel(
                id = "awakening",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = null,
                nameEs = "Despertar",
                iconKey = "awakening",
                quantity = 1,
                price = 250,
                sellPrice = 125,
                descriptionEs = "Medicina en espray que despierta a un Pokémon dormido.",
            ),
            BagItemModel(
                id = "full_heal",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = null,
                nameEs = "Cura Total",
                iconKey = "full_heal",
                quantity = 3,
                price = 600,
                sellPrice = 300,
                descriptionEs = "Medicina en espray que cura todos los problemas de estado de un Pokémon.",
            ),
            BagItemModel(
                id = "hp_up",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = "Vitaminas",
                nameEs = "Más PS",
                iconKey = "hp_up",
                quantity = 2,
                price = 9800,
                sellPrice = 4900,
                descriptionEs = "Nutritiva bebida que aumenta los puntos base de PS de un Pokémon.",
            ),
            BagItemModel(
                id = "protein",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = "Vitaminas",
                nameEs = "Proteína",
                iconKey = "protein",
                quantity = 1,
                price = 9800,
                sellPrice = 4900,
                descriptionEs = "Nutritiva bebida que aumenta los puntos base de Ataque de un Pokémon.",
            ),
            BagItemModel(
                id = "iron",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = "Vitaminas",
                nameEs = "Hierro",
                iconKey = "iron",
                quantity = 1,
                price = 9800,
                sellPrice = 4900,
                descriptionEs = "Nutritiva bebida que aumenta los puntos base de Defensa de un Pokémon.",
            ),
            BagItemModel(
                id = "carbos",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = "Vitaminas",
                nameEs = "Carburante",
                iconKey = "carbos",
                quantity = 1,
                price = 9800,
                sellPrice = 4900,
                descriptionEs = "Nutritiva bebida que aumenta los puntos base de Velocidad de un Pokémon.",
            ),
            BagItemModel(
                id = "calcium",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = "Vitaminas",
                nameEs = "Calcio",
                iconKey = "calcium",
                quantity = 2,
                price = 9800,
                sellPrice = 4900,
                descriptionEs = "Nutritiva bebida que aumenta los puntos base de Ataque Especial.",
            ),
            BagItemModel(
                id = "zinc",
                pocket = BagPocket.MEDICINE,
                sectionTitleEs = "Vitaminas",
                nameEs = "Zinc",
                iconKey = "zinc",
                quantity = 1,
                price = 9800,
                sellPrice = 4900,
                descriptionEs = "Nutritiva bebida que aumenta los puntos base de Defensa Especial.",
            ),

            // --- 3. OBJETOS DE COMBATE (8659) ---
            BagItemModel(
                id = "x_attack",
                pocket = BagPocket.BATTLE,
                sectionTitleEs = null,
                nameEs = "Ataque X",
                iconKey = "x_attack",
                quantity = 1,
                price = 500,
                sellPrice = 250,
                descriptionEs = "Aumenta el Ataque del Pokémon en combate. Solo tiene efecto hasta el cambio.",
                usable = false,
            ),
            BagItemModel(
                id = "x_defend",
                pocket = BagPocket.BATTLE,
                sectionTitleEs = null,
                nameEs = "Defensa X",
                iconKey = "x_defend",
                quantity = 1,
                price = 550,
                sellPrice = 275,
                descriptionEs = "Aumenta la Defensa del Pokémon en combate. Solo tiene efecto hasta el cambio.",
                usable = false,
            ),
            BagItemModel(
                id = "x_speed",
                pocket = BagPocket.BATTLE,
                sectionTitleEs = null,
                nameEs = "Velocidad X",
                iconKey = "x_speed",
                quantity = 2,
                price = 350,
                sellPrice = 175,
                descriptionEs = "Aumenta la Velocidad del Pokémon en combate. Solo tiene efecto hasta el cambio.",
                usable = false,
            ),
            BagItemModel(
                id = "dire_hit",
                pocket = BagPocket.BATTLE,
                sectionTitleEs = null,
                nameEs = "Directo",
                iconKey = "dire_hit",
                quantity = 1,
                price = 650,
                sellPrice = 325,
                descriptionEs = "Aumenta la probabilidad de asestar golpes críticos durante un combate.",
                usable = false,
            ),

            // --- 4. OBJETOS CLAVE (8664) ---
            BagItemModel(
                id = "bicycle",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos usables",
                nameEs = "Bicicleta",
                iconKey = "bicycle",
                quantity = 1,
                descriptionEs = "Bicicleta plegable con la que se avanza mucho más rápido que corriendo.",
                holdable = false,
                registrable = true,
                tossable = false,
            ),
            BagItemModel(
                id = "old_rod",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos usables",
                nameEs = "Caña Vieja",
                iconKey = "old_rod",
                quantity = 1,
                descriptionEs = "Caña de pescar vieja y desgastada. Sirve para pescar Pokémon acuáticos.",
                holdable = false,
                registrable = true,
                tossable = false,
            ),
            BagItemModel(
                id = "good_rod",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos usables",
                nameEs = "Caña Buena",
                iconKey = "good_rod",
                quantity = 1,
                descriptionEs = "Caña de pescar de buena calidad para capturar Pokémon en cualquier agua.",
                holdable = false,
                registrable = true,
                tossable = false,
            ),
            BagItemModel(
                id = "super_rod",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos usables",
                nameEs = "Supercaña",
                iconKey = "super_rod",
                quantity = 1,
                descriptionEs = "La mejor caña de pescar existente. Atrae Pokémon acuáticos raros.",
                holdable = false,
                registrable = true,
                tossable = false,
            ),
            BagItemModel(
                id = "town_map",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos usables",
                nameEs = "Mapa",
                iconKey = "town_map",
                quantity = 1,
                descriptionEs = "Mapa práctico que muestra tu posición actual en la región de Hoenn.",
                holdable = false,
                registrable = true,
                tossable = false,
            ),
            BagItemModel(
                id = "coin_case",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos usables",
                nameEs = "Monedero",
                iconKey = "coin_case",
                quantity = 1,
                descriptionEs = "Sirve para guardar hasta 9.999 fichas conseguidas en el Casino.",
                holdable = false,
                registrable = true,
                tossable = false,
            ),
            BagItemModel(
                id = "dowsing_machine",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos usables",
                nameEs = "Buscaobjetos",
                iconKey = "dowsing_machine",
                quantity = 1,
                descriptionEs = "Dispositivo que reacciona con señales acústicas ante objetos ocultos.",
                holdable = false,
                registrable = true,
                tossable = false,
            ),
            BagItemModel(
                id = "ss_ticket",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos de historia",
                nameEs = "Ticket Barco",
                iconKey = "ss_ticket",
                quantity = 1,
                descriptionEs = "Billete necesario para embarcar en el ferry S.S. Marea.",
                usable = false,
                holdable = false,
                tossable = false,
            ),
            BagItemModel(
                id = "go_goggles",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos de historia",
                nameEs = "Gafas Aislantes",
                iconKey = "go_goggles",
                quantity = 1,
                descriptionEs = "Ingeniosas gafas que protegen los ojos de las tormentas de arena del desierto.",
                usable = false,
                holdable = false,
                tossable = false,
            ),
            BagItemModel(
                id = "devon_scope",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos de historia",
                nameEs = "Devonscopio",
                iconKey = "devon_scope",
                quantity = 1,
                descriptionEs = "Aparato de Devon S.A. que revela Pokémon camuflados e invisibles.",
                usable = false,
                holdable = false,
                tossable = false,
            ),
            BagItemModel(
                id = "meteorite",
                pocket = BagPocket.KEY_ITEMS,
                sectionTitleEs = "Objetos de historia",
                nameEs = "Meteorito",
                iconKey = "meteorite",
                quantity = 1,
                descriptionEs = "Meteorito hallado en la Cascada Meteoro y recuperado en el Monte Cenizo.",
                usable = false,
                holdable = false,
                tossable = false,
            ),

            // --- 5. POKÉ BALLS (8670, 8709, 8715) ---
            BagItemModel(
                id = "poke_ball",
                pocket = BagPocket.POKE_BALLS,
                sectionTitleEs = null,
                nameEs = "Poké Ball",
                iconKey = "poke_ball",
                quantity = 125,
                price = 200,
                sellPrice = 100,
                extraMetaLines = listOf("Ratio de captura: 1.0x"),
                descriptionEs = "Dispositivo con diseño capsular que atrapa Pokémon salvajes. Se lanza como una bola contra el blanco.",
                usable = false,
                registrable = true,
            ),
            BagItemModel(
                id = "great_ball",
                pocket = BagPocket.POKE_BALLS,
                sectionTitleEs = null,
                nameEs = "Superball",
                iconKey = "great_ball",
                quantity = 9,
                price = 600,
                sellPrice = 300,
                extraMetaLines = listOf("Ratio de captura: 1.5x"),
                descriptionEs = "Poké Ball de alto rendimiento. Tiene un índice de éxito superior al de la Poké Ball.",
                usable = false,
                registrable = true,
            ),
            BagItemModel(
                id = "ultra_ball",
                pocket = BagPocket.POKE_BALLS,
                sectionTitleEs = null,
                nameEs = "Ultraball",
                iconKey = "ultra_ball",
                quantity = 7,
                price = 1200,
                sellPrice = 600,
                extraMetaLines = listOf("Ratio de captura: 2.0x"),
                descriptionEs = "Poké Ball de rendimiento excelente con mayor probabilidad de captura que la Superball.",
                usable = false,
                registrable = true,
            ),
            BagItemModel(
                id = "master_ball",
                pocket = BagPocket.POKE_BALLS,
                sectionTitleEs = null,
                nameEs = "Master Ball",
                iconKey = "master_ball",
                quantity = 1,
                extraMetaLines = listOf("Ratio de captura: 255.0x (Infalible)"),
                descriptionEs = "La Poké Ball definitiva. Atrapa sin fallar a cualquier Pokémon salvaje.",
                usable = false,
                tossable = false,
            ),
            BagItemModel(
                id = "net_ball",
                pocket = BagPocket.POKE_BALLS,
                sectionTitleEs = null,
                nameEs = "Malla Ball",
                iconKey = "net_ball",
                quantity = 3,
                price = 1000,
                sellPrice = 500,
                extraMetaLines = listOf("Ratio de captura: 3.0x (Agua / Bicho)"),
                descriptionEs = "Poké Ball algo distinta que funciona especialmente bien con Pokémon de tipo Agua y Bicho.",
                usable = false,
            ),
            BagItemModel(
                id = "dive_ball",
                pocket = BagPocket.POKE_BALLS,
                sectionTitleEs = null,
                nameEs = "Buceo Ball",
                iconKey = "dive_ball",
                quantity = 2,
                price = 1000,
                sellPrice = 500,
                extraMetaLines = listOf("Ratio de captura: 3.5x (Bajo agua)"),
                descriptionEs = "Poké Ball diseñada para capturar Pokémon que habitan en el fondo marino.",
                usable = false,
            ),

            // --- 6. MT / MO (8676) ---
            BagItemModel(
                id = "hm_cut",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos de utilidad",
                nameEs = "MO - Corte",
                iconKey = "hm_normal",
                quantity = 1,
                extraMetaLines = listOf("Tipo: Normal • Potencia: 50 • PP: 30"),
                descriptionEs = "Corta al objetivo con cuchillas o garras. También sirve para talar arbustos finos.",
                holdable = false,
                tossable = false,
                isHm = true,
            ),
            BagItemModel(
                id = "hm_flash",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos de utilidad",
                nameEs = "MO - Destello",
                iconKey = "hm_normal",
                quantity = 1,
                extraMetaLines = listOf("Tipo: Normal • Estado • PP: 20"),
                descriptionEs = "Luz cegadora que baja la Precisión del rival e ilumina cuevas oscuras.",
                holdable = false,
                tossable = false,
                isHm = true,
            ),
            BagItemModel(
                id = "hm_strength",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos de utilidad",
                nameEs = "MO - Fuerza",
                iconKey = "hm_normal",
                quantity = 1,
                extraMetaLines = listOf("Tipo: Normal • Potencia: 80 • PP: 15"),
                descriptionEs = "Golpea con gran potencia física y permite desplazar rocas pesadas.",
                holdable = false,
                tossable = false,
                isHm = true,
            ),
            BagItemModel(
                id = "hm_fly",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos de utilidad",
                nameEs = "MO - Vuelo",
                iconKey = "hm_flying",
                quantity = 1,
                extraMetaLines = listOf("Tipo: Volador • Potencia: 90 • PP: 15"),
                descriptionEs = "Alza el vuelo en el primer turno y ataca en el segundo. Permite volar a ciudades visitadas.",
                holdable = false,
                tossable = false,
                isHm = true,
            ),
            BagItemModel(
                id = "hm_surf",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos de utilidad",
                nameEs = "MO - Surf",
                iconKey = "hm_water",
                quantity = 1,
                extraMetaLines = listOf("Tipo: Agua • Potencia: 95 • PP: 15"),
                descriptionEs = "Crea una gran ola que golpea a todos en combate y permite navegar sobre el agua.",
                holdable = false,
                tossable = false,
                isHm = true,
            ),
            BagItemModel(
                id = "tm_facade",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos de tipo Normal",
                nameEs = "MT - Imagen",
                iconKey = "tm_normal",
                quantity = 1,
                price = 3000,
                sellPrice = 1500,
                extraMetaLines = listOf("Tipo: Normal • Potencia: 70 • PP: 20"),
                descriptionEs = "Duplica su potencia si el usuario está envenenado, paralizado o quemado.",
                holdable = false,
            ),
            BagItemModel(
                id = "tm_screech",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos de tipo Normal",
                nameEs = "MT - Chirrido",
                iconKey = "tm_normal",
                quantity = 1,
                price = 2000,
                sellPrice = 1000,
                extraMetaLines = listOf("Tipo: Normal • Estado • PP: 40"),
                descriptionEs = "Emite un agudo chirrido que reduce mucho la Defensa del objetivo.",
                holdable = false,
            ),
            BagItemModel(
                id = "tm_take_down",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos de tipo Normal",
                nameEs = "MT - Derribo",
                iconKey = "tm_normal",
                quantity = 1,
                price = 2500,
                sellPrice = 1250,
                extraMetaLines = listOf("Tipo: Normal • Potencia: 90 • PP: 20"),
                descriptionEs = "Carga temeraria que también hiere ligeramente al usuario.",
                holdable = false,
            ),
            BagItemModel(
                id = "tm_pay_day",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos de tipo Normal",
                nameEs = "MT - Día de Pago",
                iconKey = "tm_normal",
                quantity = 1,
                price = 3000,
                sellPrice = 1500,
                extraMetaLines = listOf("Tipo: Normal • Potencia: 40 • PP: 20"),
                descriptionEs = "Arroja monedas al objetivo que se recogen al finalizar el combate.",
                holdable = false,
            ),
            BagItemModel(
                id = "tm_ice_beam",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos elementales",
                nameEs = "MT - Rayo Hielo",
                iconKey = "tm_ice",
                quantity = 2,
                price = 4000,
                sellPrice = 2000,
                extraMetaLines = listOf("Tipo: Hielo • Potencia: 95 • PP: 10"),
                descriptionEs = "Lanza un rayo gélido al enemigo que puede llegar a congelarlo.",
                holdable = false,
            ),
            BagItemModel(
                id = "tm_flamethrower",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos elementales",
                nameEs = "MT - Lanzallamas",
                iconKey = "tm_fire",
                quantity = 1,
                price = 4000,
                sellPrice = 2000,
                extraMetaLines = listOf("Tipo: Fuego • Potencia: 95 • PP: 15"),
                descriptionEs = "Ataque con intensas llamas que puede provocar quemaduras al objetivo.",
                holdable = false,
            ),
            BagItemModel(
                id = "tm_thunderbolt",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos elementales",
                nameEs = "MT - Rayo",
                iconKey = "tm_electric",
                quantity = 1,
                price = 4000,
                sellPrice = 2000,
                extraMetaLines = listOf("Tipo: Eléctrico • Potencia: 95 • PP: 15"),
                descriptionEs = "Potente descarga eléctrica que puede paralizar al rival.",
                holdable = false,
            ),
            BagItemModel(
                id = "tm_psychic",
                pocket = BagPocket.TM_HM,
                sectionTitleEs = "Movimientos elementales",
                nameEs = "MT - Psíquico",
                iconKey = "tm_psychic",
                quantity = 1,
                price = 4000,
                sellPrice = 2000,
                extraMetaLines = listOf("Tipo: Psíquico • Potencia: 90 • PP: 10"),
                descriptionEs = "Fuerte ataque telequinético que puede bajar la Defensa Especial del rival.",
                holdable = false,
            ),

            // --- 7. BAYAS (8683) ---
            BagItemModel(
                id = "oran_berry",
                pocket = BagPocket.BERRIES,
                sectionTitleEs = "Bayas curativas",
                nameEs = "Baya Aranja",
                iconKey = "oran_berry",
                quantity = 3,
                price = 20,
                sellPrice = 10,
                descriptionEs = "Restaura 10 PS al usarla o cuando el Pokémon que la lleva tiene poca salud.",
                registrable = true,
            ),
            BagItemModel(
                id = "pecha_berry",
                pocket = BagPocket.BERRIES,
                sectionTitleEs = "Bayas curativas",
                nameEs = "Baya Meloc",
                iconKey = "pecha_berry",
                quantity = 2,
                price = 20,
                sellPrice = 10,
                descriptionEs = "Baya dulce que cura el envenenamiento de un Pokémon al instante.",
            ),
            BagItemModel(
                id = "cheri_berry",
                pocket = BagPocket.BERRIES,
                sectionTitleEs = "Bayas curativas",
                nameEs = "Baya Zreza",
                iconKey = "cheri_berry",
                quantity = 2,
                price = 20,
                sellPrice = 10,
                descriptionEs = "Baya picante que elimina la parálisis de un Pokémon al instante.",
            ),
            BagItemModel(
                id = "sitrus_berry",
                pocket = BagPocket.BERRIES,
                sectionTitleEs = "Bayas curativas",
                nameEs = "Baya Zidra",
                iconKey = "sitrus_berry",
                quantity = 1,
                price = 40,
                sellPrice = 20,
                descriptionEs = "Restaura el 25% de los PS máximos de un Pokémon cuando su salud baja.",
            ),
            BagItemModel(
                id = "chesto_berry",
                pocket = BagPocket.BERRIES,
                sectionTitleEs = "Bayas curativas",
                nameEs = "Baya Atania",
                iconKey = "chesto_berry",
                quantity = 1,
                price = 20,
                sellPrice = 10,
                descriptionEs = "Baya seca que despierta al instante a un Pokémon dormido.",
            ),
            BagItemModel(
                id = "lum_berry",
                pocket = BagPocket.BERRIES,
                sectionTitleEs = "Bayas curativas",
                nameEs = "Baya Ziuela",
                iconKey = "lum_berry",
                quantity = 1,
                price = 60,
                sellPrice = 30,
                descriptionEs = "Baya milagrosa capaz de curar cualquier problema de estado.",
            ),
            // --- 8. COSMÉTICOS (8689) — vacío intencionalmente como en la captura de referencia ---
        )
    }
}
