package com.pokemno.client.gdx.screens

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.g2d.Batch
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
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.uikit.DraggableWindow
import com.pokemno.client.gdx.uikit.FocusBoundsHelper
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
import kotlin.math.roundToInt

enum class PokedexStatus {
    UNSEEN,
    SEEN,
    CAUGHT_OT,
    OWNED_TRADE,
}

enum class PokedexRegion(val labelEs: String) {
    NATIONAL("Pokédex Nacional"),
    HOENN("Pokédex de Hoenn"),
    KANTO("Pokédex de Kanto"),
}

enum class PokedexStatusFilter(val labelEs: String) {
    ALL("Búsqueda: Todos"),
    CAUGHT("Búsqueda: Capturados"),
    SEEN("Búsqueda: Vistos"),
    UNSEEN("Búsqueda: Sin ver"),
}

enum class PokedexTier(val labelEs: String) {
    ALL("Categorías"),
    OU("OU"),
    UU("UU"),
    NU("NU"),
    LC("LC"),
}

data class PokedexEntryModel(
    val dexNumber: Int,
    val speciesKey: String,
    val nameEs: String,
    val region: PokedexRegion,
    val tier: PokedexTier,
    val status: PokedexStatus,
    val inCurrentRoute: Boolean = false,
) {
    val formattedNumber: String
        get() = dexNumber.toString().padStart(3, '0')
}

/**
 * Fase 3 — Pantalla 9: Pokédex (catálogo y progreso).
 * Replica fielmente las capturas 8787 y 8827 usando únicamente DesignTokens, ThemeEngine,
 * IconAtlas y DraggableWindow (100% español, detalle individual de especie pospuesto según alcance aprobado):
 * - Barra superior de filtros: selector de región, buscador vivo (InputRouter.textCapture),
 *   filtro de estado, botón de mapa (Ruta 102 actual) y selector de categoría competitiva.
 * - Cuadrícula desplazable de 12 columnas con scrollbar blanco fino y 4 estados visuales:
 *   silueta oscura (sin ver), normal (visto), borde verde 2px (capturado EO) y borde azul 2px (obtenido/foco).
 * - Tooltip blanco compacto (UiTooltip INSPECTION_LIGHT) al pasar el cursor (8827).
 * - Pie de 2 filas con contadores y barras de progreso (Vistos, Obtenidos, Capturados EO, Alfa, Variocolor, Formas).
 */
class PokedexWindow(
    theme: ThemeEngine,
    router: InputRouter,
    private val platformBridge: PlatformBridge,
    private val onNotice: (String) -> Unit = {},
) : DraggableWindow(
    windowId = "pokedex-window",
    title = "Pokédex",
    theme = theme,
    router = router,
    draggable = true,
    closable = true,
    onCloseRequested = null,
) {
    val overlayId: String = "pokedex-window-overlay"

    private val entries: MutableList<PokedexEntryModel> = createInitialPokedexEntries()
    private var selectedRegion: PokedexRegion = PokedexRegion.NATIONAL
    private var statusFilter: PokedexStatusFilter = PokedexStatusFilter.ALL
    private var tierFilter: PokedexTier = PokedexTier.ALL
    private var routeOnlyFilter: Boolean = false
    private var searchQuery: String = ""
    private var selectedDexNum: Int? = null
    private var gridCols: Int = 12

    private val filterBar = Table()
    private val regionBtn: UiButton
    private val searchBox: DexSearchInput
    private val advFilterBtn: UiButton
    private val mapFilterBtn: Table
    private val tierBtn: UiButton

    private val gridFrame = Table()
    private val gridContent = Table()
    private val gridScroll: ScrollPane
    private val statsFooter = Table()
    private val hoverTooltip = UiTooltip(theme, UiTooltipVariant.INSPECTION_LIGHT, showPointer = true, pointerOnTop = false).apply {
        isVisible = false
    }
    private var suppressFocusTooltip: Boolean = false

    private val tileWidgets = mutableListOf<PokedexTile>()
    private val dexFocusScope = FocusScope(
        scopeId = "pokedex:grid",
        policy = FocusPolicy.SpatialFallback,
        onEnsureVisible = { targetId -> scrollToTile(targetId) },
    )
    private var onClosedCallback: (() -> Unit)? = null

    init {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        regionBtn = UiButton(
            focusId = "dex:region",
            text = selectedRegion.labelEs,
            leadingIcon = UiIcon.SORT_ARROWS,
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            val vals = PokedexRegion.entries
            selectedRegion = vals[(selectedRegion.ordinal + 1) % vals.size]
            regionBtn.setText(selectedRegion.labelEs)
            rebuildGridAndFooter()
        }

        searchBox = DexSearchInput { q ->
            searchQuery = q
            hoverTooltip.hideTooltip()
            rebuildGridAndFooter()
        }

        advFilterBtn = UiButton(
            focusId = "dex:adv",
            text = statusFilter.labelEs,
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            val vals = PokedexStatusFilter.entries
            statusFilter = vals[(statusFilter.ordinal + 1) % vals.size]
            advFilterBtn.setText(statusFilter.labelEs)
            rebuildGridAndFooter()
        }

        mapFilterBtn = buildMapToggleButton()

        tierBtn = UiButton(
            focusId = "dex:tier",
            text = tierFilter.labelEs,
            leadingIcon = UiIcon.SORT_ARROWS,
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            val vals = PokedexTier.entries
            tierFilter = vals[(tierFilter.ordinal + 1) % vals.size]
            tierBtn.setText(tierFilter.labelEs)
            rebuildGridAndFooter()
        }

        filterBar.padBottom(sp.sm)
        filterBar.add(regionBtn).width(sz.pokedexRegionBtnWidth).height(sz.buttonHeightDesktop).padRight(sp.xs)
        filterBar.add(searchBox).growX().minWidth(96f).height(sz.buttonHeightDesktop).padRight(sp.xs)
        filterBar.add(advFilterBtn).width(sz.pokedexAdvBtnWidth).height(sz.buttonHeightDesktop).padRight(sp.xs)
        filterBar.add(mapFilterBtn).size(sz.buttonHeightDesktop + 4f, sz.buttonHeightDesktop).padRight(sp.xs)
        filterBar.add(tierBtn).width(sz.pokedexTierBtnWidth).height(sz.buttonHeightDesktop)

        gridContent.top().left()
        gridScroll = ScrollPane(gridContent, theme.scrollPaneStyle()).apply {
            setFadeScrollBars(false)
            setOverscroll(false, false)
            setScrollingDisabled(true, false)
        }
        gridFrame.pad(sp.xs, sp.xs, sp.xs, sp.xs)
        gridFrame.add(gridScroll).grow().minWidth(0f).prefWidth(0f)

        bodyContainer.clearChildren()
        bodyContainer.pad(sp.sm, sp.md, sp.xs, sp.md)
        bodyContainer.add(filterBar).growX().minWidth(0f).prefWidth(0f).row()
        bodyContainer.add(gridFrame).grow().minWidth(0f).prefWidth(0f).padBottom(sp.xs).row()
        bodyContainer.add(statsFooter).growX().minWidth(0f).prefWidth(0f)
        footerContainer.pad(sp.none)

        onDragged = { hoverTooltip.hideTooltip() }
        wireHeaderCloseButton()

        isVisible = false
        rebuildGridAndFooter()
        applyTheme(theme)
    }

    private fun buildMapToggleButton(): Table {
        val btn = Table()
        val img = Image(theme.icons.itemDrawable("town_map")).apply { setScaling(Scaling.fit) }
        btn.center().add(img).size(theme.tokens.sizes.iconMd, theme.tokens.sizes.iconMd)
        btn.addListener(object : InputListener() {
            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                routeOnlyFilter = !routeOnlyFilter
                refreshMapButtonVisual()
                rebuildGridAndFooter()
                onNotice(if (routeOnlyFilter) "Mostrando solo especies de Ruta 102" else "Mostrando todas las rutas")
                return true
            }
        })
        return btn
    }

    private fun refreshMapButtonVisual() {
        mapFilterBtn.background = theme.buttonStateDrawable(
            UiButtonVariant.STANDARD,
            if (routeOnlyFilter) UiControlState.SELECTED else UiControlState.NORMAL,
        )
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
        rebuildGridAndFooter()
        updateResponsiveSize(centerOnStage = true)
        isVisible = true
        toFront()
        attachTooltipToStage()

        if (!router.overlayStack.contains(overlayId)) {
            suppressFocusTooltip = true
            router.overlayStack.push(
                OverlayNode(
                    id = overlayId,
                    layer = OverlayLayer.SCREEN,
                    focusScope = dexFocusScope,
                    capturesInput = true,
                    closeOnCancel = true,
                    onAction = { action ->
                        when (action) {
                            InputAction.TAB_NEXT -> {
                                val vals = PokedexRegion.entries
                                selectedRegion = vals[(selectedRegion.ordinal + 1) % vals.size]
                                regionBtn.setText(selectedRegion.labelEs)
                                rebuildGridAndFooter()
                                true
                            }
                            InputAction.TAB_PREV -> {
                                val vals = PokedexRegion.entries
                                selectedRegion = vals[(selectedRegion.ordinal - 1 + vals.size) % vals.size]
                                regionBtn.setText(selectedRegion.labelEs)
                                rebuildGridAndFooter()
                                true
                            }
                            else -> false
                        }
                    },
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
            suppressFocusTooltip = false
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
        val maxW = (st.width - sp.xl * 2f).coerceAtLeast(sz.pokedexWindowMinWidth.coerceAtMost(st.width - sp.md))
        val verticalReserve = if (st.height < 600f) sz.dockIconBtnSize + sp.xl * 2f + sp.md else sp.xl * 2f
        val maxH = (st.height - verticalReserve).coerceAtLeast(sz.pokedexWindowMinHeight.coerceAtMost(st.height - sp.md))
        val targetW = sz.pokedexWindowWidth.coerceAtMost(maxW)
        val targetH = sz.pokedexWindowHeight.coerceAtMost(maxH)
        setSize(targetW, targetH)

        val compact = targetW < 680f
        filterBar.getCell(regionBtn)?.width(if (compact) 128f else sz.pokedexRegionBtnWidth)
        filterBar.getCell(advFilterBtn)?.width(if (compact) 118f else sz.pokedexAdvBtnWidth)
        filterBar.getCell(tierBtn)?.width(if (compact) 102f else sz.pokedexTierBtnWidth)

        val usableW = (targetW - sp.md * 2f - sp.xs * 2f - sz.scrollbarWidth - sp.sm).coerceAtLeast(sz.pokedexTileWidth * 6f)
        val newCols = (usableW / (sz.pokedexTileWidth + sp.xs)).toInt().coerceIn(7, 12)
        if (newCols != gridCols) {
            gridCols = newCols
            rebuildGridAndFooter()
        }

        if (centerOnStage) {
            val yOffset = if (st.height < 600f) (st.height - height) * 0.56f else (st.height - height) * 0.5f
            setPositionClamped((st.width - width) * 0.5f, yOffset)
        } else {
            clampToStage()
        }
    }

    // --- QA Hooks ---

    fun setupForQa(
        hoverDexNumber: Int? = null,
        searchFilter: String? = null,
        region: PokedexRegion = PokedexRegion.NATIONAL,
        routeOnly: Boolean = false,
    ) {
        suppressFocusTooltip = true
        hoverTooltip.hideTooltip()
        selectedDexNum = null
        selectedRegion = region
        regionBtn.setText(selectedRegion.labelEs)
        routeOnlyFilter = routeOnly
        refreshMapButtonVisual()
        if (searchFilter != null) {
            searchBox.setTextProgrammatically(searchFilter)
            searchQuery = searchFilter
        } else {
            searchBox.setTextProgrammatically("")
            searchQuery = ""
        }
        rebuildGridAndFooter()
        updateResponsiveSize(centerOnStage = true)
        validate()
        gridScroll.validate()
        suppressFocusTooltip = false

        if (hoverDexNumber != null) {
            val tile = tileWidgets.firstOrNull { it.entry.dexNumber == hoverDexNumber }
            if (tile != null) {
                selectedDexNum = hoverDexNumber
                tile.refreshVisuals()
                showSpeciesTooltip(tile, tile.entry)
            }
        }
    }

    private fun attachTooltipToStage() {
        val st = stage ?: return
        if (hoverTooltip.stage == null) st.addActor(hoverTooltip)
        hoverTooltip.toFront()
    }

    private fun filteredEntries(): List<PokedexEntryModel> {
        val q = normalizeSearch(searchQuery)
        return entries.filter { e ->
            val regionOk = selectedRegion == PokedexRegion.NATIONAL || e.region == selectedRegion
            val tierOk = tierFilter == PokedexTier.ALL || e.tier == tierFilter
            val routeOk = !routeOnlyFilter || e.inCurrentRoute
            val statusOk = when (statusFilter) {
                PokedexStatusFilter.ALL -> true
                PokedexStatusFilter.CAUGHT -> e.status == PokedexStatus.CAUGHT_OT || e.status == PokedexStatus.OWNED_TRADE
                PokedexStatusFilter.SEEN -> e.status != PokedexStatus.UNSEEN
                PokedexStatusFilter.UNSEEN -> e.status == PokedexStatus.UNSEEN
            }
            val queryOk = q.isEmpty() ||
                e.formattedNumber.contains(q) ||
                (e.status != PokedexStatus.UNSEEN && normalizeSearch(e.nameEs).contains(q))
            regionOk && tierOk && routeOk && statusOk && queryOk
        }
    }

    private fun rebuildGridAndFooter() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        hoverTooltip.hideTooltip()
        gridContent.clearChildren()
        tileWidgets.clear()

        val list = filteredEntries()
        if (list.isEmpty()) {
            val msg = if (searchQuery.isNotBlank()) {
                "No se encontraron especies para \"${searchQuery.trim()}\"."
            } else {
                "No hay especies que coincidan con los filtros activos."
            }
            gridContent.add(ThemedLabel(msg, FontRole.UI_BODY, theme) { it.textMuted }.apply {
                setAlignment(Align.center)
                wrap = true
            }).growX().minWidth(0f).prefWidth(0f).padTop(sp.xl * 2f).center()
        } else {
            val cols = gridCols.coerceAtLeast(7)
            list.forEachIndexed { idx, entry ->
                val tile = PokedexTile(entry)
                tileWidgets += tile
                val isRowEnd = ((idx + 1) % cols == 0) || idx == list.lastIndex
                val cell = gridContent.add(tile)
                    .size(sz.pokedexTileWidth, sz.pokedexTileHeight)
                    .padBottom(sp.xs)
                if (!isRowEnd) cell.padRight(sp.xs) else cell.row()
            }
        }

        dexFocusScope.setItems(tileWidgets)
        dexFocusScope.defaultFocusId = tileWidgets.firstOrNull()?.focusId
        rebuildStatsFooter()
        gridContent.invalidateHierarchy()
    }

    private fun rebuildStatsFooter() {
        val sp = theme.tokens.spacing
        val c = theme.tokens.colors
        val pool = entries.filter { selectedRegion == PokedexRegion.NATIONAL || it.region == selectedRegion }
        val total = pool.size.coerceAtLeast(1)
        val seen = pool.count { it.status != PokedexStatus.UNSEEN }
        val owned = pool.count { it.status == PokedexStatus.CAUGHT_OT || it.status == PokedexStatus.OWNED_TRADE }
        val caughtOt = pool.count { it.status == PokedexStatus.CAUGHT_OT }

        statsFooter.clearChildren()
        statsFooter.padTop(sp.xs)
        statsFooter.add(Image(theme.solidDrawable(c.windowInnerBorder)))
            .growX().colspan(4).height(theme.tokens.borders.thinPx.toFloat()).padBottom(sp.xs).row()

        statsFooter.add(ProgressStatCell("Vistos: $seen / $total", seen.toFloat() / total, c.pokedexProgressSeen))
            .growX().uniformX().minWidth(0f).padRight(sp.md).padBottom(sp.xs)
        statsFooter.add(ProgressStatCell("Obtenidos: $owned / $total", owned.toFloat() / total, c.pokedexProgressOwned))
            .growX().uniformX().minWidth(0f).padRight(sp.md).padBottom(sp.xs)
        statsFooter.add(ProgressStatCell("Capturados EO: $caughtOt / $total", caughtOt.toFloat() / total, c.pokedexProgressCaughtOt))
            .growX().uniformX().minWidth(0f).padRight(sp.md).padBottom(sp.xs)
        statsFooter.add(ProgressStatCell("Alfa: 0 / $total", 0f, c.pokedexProgressAlpha))
            .growX().uniformX().minWidth(0f).padBottom(sp.xs).row()

        statsFooter.add(ProgressStatCell("Variocolor: 0 / $total", 0f, c.pokedexProgressShiny))
            .growX().uniformX().minWidth(0f).padRight(sp.md)
        statsFooter.add(ProgressStatCell("Formas / Eventos: 0 / 9", 0f, c.textMuted))
            .growX().uniformX().minWidth(0f).padRight(sp.md)
        statsFooter.add().growX().uniformX()
        statsFooter.add().growX().uniformX()
    }

    private fun scrollToTile(focusId: String) {
        val target = tileWidgets.firstOrNull { it.focusId == focusId } ?: return
        gridContent.validate()
        gridScroll.validate()
        val coords = target.localToActorCoordinates(gridScroll.actor, Vector2(0f, 0f))
        gridScroll.scrollTo(coords.x, coords.y, target.width, target.height, false, true)
    }

    private fun showSpeciesTooltip(anchor: Actor, entry: PokedexEntryModel) {
        val st = stage ?: return
        attachTooltipToStage()
        val displayName = if (entry.status == PokedexStatus.UNSEEN) "???" else entry.nameEs
        hoverTooltip.showInspection(title = displayName, metadata = emptyList(), description = "")
        val topCenter = anchor.localToStageCoordinates(Vector2(anchor.width * 0.5f, anchor.height))
        hoverTooltip.positionAbove(topCenter.x, topCenter.y, st.width, st.height)
        hoverTooltip.toFront()
    }

    override fun applyTheme(theme: ThemeEngine) {
        super.applyTheme(theme)
        regionBtn.applyTheme(theme)
        searchBox.applyVisuals(theme)
        advFilterBtn.applyTheme(theme)
        refreshMapButtonVisual()
        tierBtn.applyTheme(theme)
        gridFrame.background = theme.solidDrawable(theme.tokens.colors.pcStorageBg)
        gridScroll.style = theme.scrollPaneStyle()
        hoverTooltip.applyTheme(theme)
        tileWidgets.forEach { it.refreshVisuals() }
        ThemePropagation.propagate(statsFooter, theme)
    }

    private inner class ProgressStatCell(
        labelText: String,
        private val fraction: Float,
        private val fillColor: Color,
    ) : Table() {
        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes
            left()
            add(Label(labelText, theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textPrimary)).apply {
                setEllipsis(true)
            }).growX().minWidth(0f).left().padBottom(sp.xxs).row()
            add(object : Table() {
                override fun draw(batch: Batch, parentAlpha: Float) {
                    super.draw(batch, parentAlpha)
                    val c = theme.tokens.colors
                    theme.solidDrawable(c.pokedexProgressTrack).draw(batch, x, y, width, height)
                    val fillW = (width * fraction.coerceIn(0f, 1f)).roundToInt().toFloat()
                    if (fillW > 0f) {
                        theme.solidDrawable(fillColor).draw(batch, x, y, fillW, height)
                    }
                }
            }).growX().height(sz.pokedexProgressHeight)
        }
    }

    private inner class PokedexTile(
        val entry: PokedexEntryModel,
    ) : Table(), Focusable {

        override val focusId: String = "dex:sp:${entry.dexNumber}"
        override var isFocusableEnabled: Boolean = true
        override var isFocusableVisible: Boolean = true

        private var hovered = false
        private var pressed = false
        private var focused = false

        private val spriteImg = Image().apply { setScaling(Scaling.fit) }
        private val numLbl = Label(entry.formattedNumber, theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textPrimary)).apply {
            setAlignment(Align.center)
        }
        private val stageTmp = Vector2()

        override val focusBounds: FocusRect
            get() = FocusBoundsHelper.compute(this, stageTmp)

        private val state: UiControlState
            get() = when {
                pressed -> UiControlState.PRESSED
                focused || selectedDexNum == entry.dexNumber -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes
            pad(sp.xxs)
            center()
            add(spriteImg).size(sz.partySpriteSize, sz.partySpriteSize).center().row()
            add(numLbl).growX().center()

            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        hovered = true
                        router.onPointerHover(focusId)
                        refreshVisuals()
                        showSpeciesTooltip(this@PokedexTile, entry)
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
                        activateTile()
                    }
                }
            })
            refreshVisuals()
        }

        private fun activateTile() {
            selectedDexNum = entry.dexNumber
            tileWidgets.forEach { it.refreshVisuals() }
            val name = if (entry.status == PokedexStatus.UNSEEN) "Especie desconocida" else entry.nameEs
            onNotice("#${entry.formattedNumber} $name — Detalle individual de Pokédex pospuesto")
        }

        override fun onFocusChanged(focused: Boolean) {
            this.focused = focused
            refreshVisuals()
            if (focused) {
                if (!suppressFocusTooltip && isVisible && stage != null && width > 0f && height > 0f) {
                    showSpeciesTooltip(this, entry)
                }
            } else if (!hovered) {
                hoverTooltip.hideTooltip()
            }
        }

        override fun onActivate() = activateTile()

        fun refreshVisuals() {
            val c = theme.tokens.colors
            background = theme.pokedexTileDrawable(
                state = state,
                caughtOt = entry.status == PokedexStatus.CAUGHT_OT,
                ownedNonOt = entry.status == PokedexStatus.OWNED_TRADE,
            )
            val tint = if (entry.status == PokedexStatus.UNSEEN) c.pokedexUnseenTint else Color.WHITE
            spriteImg.drawable = theme.icons.pokemonDrawable(entry.speciesKey, tint)
            numLbl.style = theme.labelStyle(
                FontRole.CAPTION,
                if (entry.status == PokedexStatus.UNSEEN) c.textMuted else c.textPrimary,
            )
        }
    }

    private inner class DexSearchInput(
        private val onQueryChanged: (String) -> Unit,
    ) : Table(), TextInputTarget {

        override val fieldId: String = "dex:search"
        private val buffer = StringBuilder()
        private var editing = false
        private var hovered = false

        private val searchIcon = Image(theme.icons.drawable(UiIcon.SEARCH, theme.tokens.colors.iconTintMuted)).apply {
            setScaling(Scaling.fit)
        }
        private val label = Label("Buscar Pokémon o #...", theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textMuted)).apply {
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
                focusId = "dex:search-clear",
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
                buffer.isEmpty() -> "Buscar Pokémon o #..."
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

        private fun createInitialPokedexEntries(): MutableList<PokedexEntryModel> = mutableListOf(
            // Kanto classics (matching 8787 visual mix of Seen, Unseen silhouette, Green Caught OT, Blue Owned)
            PokedexEntryModel(1, "bulbasaur", "Bulbasaur", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.SEEN),
            PokedexEntryModel(2, "ivysaur", "Ivysaur", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(3, "venusaur", "Venusaur", PokedexRegion.KANTO, PokedexTier.UU, PokedexStatus.SEEN),
            PokedexEntryModel(4, "charmander", "Charmander", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.SEEN),
            PokedexEntryModel(5, "charmeleon", "Charmeleon", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.UNSEEN),
            PokedexEntryModel(6, "charizard", "Charizard", PokedexRegion.KANTO, PokedexTier.UU, PokedexStatus.SEEN),
            PokedexEntryModel(7, "squirtle", "Squirtle", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(8, "wartortle", "Wartortle", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(9, "blastoise", "Blastoise", PokedexRegion.KANTO, PokedexTier.UU, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(10, "caterpie", "Caterpie", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(11, "metapod", "Metapod", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(12, "butterfree", "Butterfree", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(13, "weedle", "Weedle", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.SEEN),
            PokedexEntryModel(14, "kakuna", "Kakuna", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(15, "beedrill", "Beedrill", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(16, "pidgey", "Pidgey", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(17, "pidgeotto", "Pidgeotto", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(18, "pidgeot", "Pidgeot", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(19, "rattata", "Rattata", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(25, "pikachu", "Pikachu", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(26, "raichu", "Raichu", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(33, "nidorino", "Nidorino", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(34, "nidoking", "Nidoking", PokedexRegion.KANTO, PokedexTier.UU, PokedexStatus.SEEN),
            PokedexEntryModel(35, "clefairy", "Clefairy", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.SEEN),
            PokedexEntryModel(37, "vulpix", "Vulpix", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(38, "ninetales", "Ninetales", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(41, "zubat", "Zubat", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(42, "golbat", "Golbat", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(43, "oddish", "Oddish", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(44, "gloom", "Gloom", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(45, "vileplume", "Vileplume", PokedexRegion.KANTO, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(50, "diglett", "Diglett", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.SEEN),
            PokedexEntryModel(54, "psyduck", "Psyduck", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(56, "mankey", "Mankey", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(59, "arcanine", "Arcanine", PokedexRegion.KANTO, PokedexTier.UU, PokedexStatus.OWNED_TRADE),
            PokedexEntryModel(63, "abra", "Abra", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(74, "geodude", "Geodude", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(79, "slowpoke", "Slowpoke", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(98, "krabby", "Krabby", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(111, "rhyhorn", "Rhyhorn", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(129, "magikarp", "Magikarp", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(133, "eevee", "Eevee", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.OWNED_TRADE),
            PokedexEntryModel(147, "dratini", "Dratini", PokedexRegion.KANTO, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(183, "marill", "Marill", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.CAUGHT_OT, inCurrentRoute = true),
            // Hoenn / Emerald Dex
            PokedexEntryModel(252, "treecko", "Treecko", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(253, "grovyle", "Grovyle", PokedexRegion.HOENN, PokedexTier.NU, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(254, "sceptile", "Sceptile", PokedexRegion.HOENN, PokedexTier.UU, PokedexStatus.UNSEEN),
            PokedexEntryModel(255, "torchic", "Torchic", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(256, "combusken", "Combusken", PokedexRegion.HOENN, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(257, "blaziken", "Blaziken", PokedexRegion.HOENN, PokedexTier.OU, PokedexStatus.UNSEEN),
            PokedexEntryModel(258, "mudkip", "Mudkip", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(259, "marshtomp", "Marshtomp", PokedexRegion.HOENN, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(260, "swampert", "Swampert", PokedexRegion.HOENN, PokedexTier.OU, PokedexStatus.SEEN),
            PokedexEntryModel(261, "poochyena", "Poochyena", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.SEEN, inCurrentRoute = true),
            PokedexEntryModel(263, "zigzagoon", "Zigzagoon", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.CAUGHT_OT, inCurrentRoute = true),
            PokedexEntryModel(265, "wurmple", "Wurmple", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.SEEN, inCurrentRoute = true),
            PokedexEntryModel(270, "lotad", "Lotad", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.SEEN, inCurrentRoute = true),
            PokedexEntryModel(273, "seedot", "Seedot", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.UNSEEN, inCurrentRoute = true),
            PokedexEntryModel(276, "taillow", "Taillow", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.CAUGHT_OT, inCurrentRoute = true),
            PokedexEntryModel(277, "swellow", "Swellow", PokedexRegion.HOENN, PokedexTier.UU, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(278, "wingull", "Wingull", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(279, "pelipper", "Pelipper", PokedexRegion.HOENN, PokedexTier.OU, PokedexStatus.SEEN),
            PokedexEntryModel(280, "ralts", "Ralts", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.CAUGHT_OT, inCurrentRoute = true),
            PokedexEntryModel(281, "kirlia", "Kirlia", PokedexRegion.HOENN, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(282, "gardevoir", "Gardevoir", PokedexRegion.HOENN, PokedexTier.UU, PokedexStatus.UNSEEN),
            PokedexEntryModel(285, "shroomish", "Shroomish", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(286, "breloom", "Breloom", PokedexRegion.HOENN, PokedexTier.OU, PokedexStatus.OWNED_TRADE),
            PokedexEntryModel(304, "aron", "Aron", PokedexRegion.HOENN, PokedexTier.LC, PokedexStatus.CAUGHT_OT),
            PokedexEntryModel(305, "lairon", "Lairon", PokedexRegion.HOENN, PokedexTier.NU, PokedexStatus.SEEN),
            PokedexEntryModel(306, "aggron", "Aggron", PokedexRegion.HOENN, PokedexTier.UU, PokedexStatus.UNSEEN),
        )
    }
}
