package com.pokemno.client.gdx.showcase

import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Disposable
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.gdx.mobile.VirtualActionButtons
import com.pokemno.client.gdx.mobile.VirtualDpad
import com.pokemno.client.gdx.settingsui.SettingsOverlay
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.theme.UiTabStyle
import com.pokemno.client.gdx.uikit.ChatPanel
import com.pokemno.client.gdx.uikit.DraggableWindow
import com.pokemno.client.gdx.uikit.ExpBar
import com.pokemno.client.gdx.uikit.HpBar
import com.pokemno.client.gdx.uikit.ItemSlot
import com.pokemno.client.gdx.uikit.ItemSlotData
import com.pokemno.client.gdx.uikit.ThemePropagation
import com.pokemno.client.gdx.uikit.ThemedLabel
import com.pokemno.client.gdx.uikit.ToastBanner
import com.pokemno.client.gdx.uikit.UiButton
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.gdx.uikit.UiList
import com.pokemno.client.gdx.uikit.UiListEntry
import com.pokemno.client.gdx.uikit.UiTabBar
import com.pokemno.client.gdx.uikit.UiTabItem
import com.pokemno.client.gdx.uikit.UiTooltip
import com.pokemno.client.gdx.uikit.UiTooltipVariant
import com.pokemno.client.gdx.viewport.DualViewportRig
import com.pokemno.client.input.InputAction
import com.pokemno.client.input.InputMode
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode
import com.pokemno.client.platform.PlatformBridge
import com.pokemno.client.settings.SettingsStore
import com.pokemno.client.settings.ThemePreset

/**
 * Fase 2: Pantalla de Prueba del Sistema de Diseño (100% en español).
 * Muestra todos los componentes base y sus 5 estados (Normal, Al pasar, Pulsado, Seleccionado, Desactivado)
 * incluyendo una ventana arrastrable estrecha dedicada para verificar el recorte con puntos suspensivos (...).
 */
class DesignSystemGalleryScreen(
    private val platformBridge: PlatformBridge,
    private val settingsStore: SettingsStore,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val viewports: DualViewportRig,
) : Disposable {

    val uiStage: Stage = Stage(viewports.uiViewport)
    private val shapeRenderer = ShapeRenderer()
    private val isMobile = platformBridge.deviceProfile.isMobile

    private val topBar = Table()
    private val statusLabel = ThemedLabel("", FontRole.CAPTION, theme) { it.textSecondary }.apply {
        setEllipsis(true)
    }
    private val toast = ToastBanner(theme)
    private val liveHoverTooltip = UiTooltip(theme, UiTooltipVariant.INSPECTION_LIGHT, showPointer = true).apply {
        isVisible = false
    }

    private val settingsOverlay = SettingsOverlay(settingsStore, platformBridge, theme, router) { msg ->
        toast.show(msg)
    }

    private val virtualDpad = VirtualDpad(theme, router)
    private val virtualButtons = VirtualActionButtons(theme, router)

    private lateinit var controlsWindow: DraggableWindow
    private lateinit var inventoryWindow: DraggableWindow
    private lateinit var narrowListWindow: DraggableWindow
    private lateinit var tooltipsShowcasePanel: Table
    private lateinit var darkHudTooltip: UiTooltip
    private lateinit var lightInspectionTooltip: UiTooltip
    private lateinit var chatPanel: ChatPanel

    private lateinit var demoList: UiList
    private lateinit var toggleEmptyListBtn: UiButton
    private lateinit var toggleChatBtn: UiButton
    private lateinit var liveHpBar: HpBar
    private var liveHpCurrent: Int = 129
    private val liveHpMax: Int = 154
    private var listEmptyMode: Boolean = false
    private var interactiveClicks: Int = 0
    private var lastStageW: Float = 0f
    private var lastStageH: Float = 0f

    private val sampleItems: List<ItemSlotData> = listOf(
        ItemSlotData("poke_ball", "Poké Ball", "poke_ball", UiIcon.POKEBALL, 12, "Precio: $200", "Venta: $100", "Dispositivo para capturar Pokémon salvajes. Se lanza como una bola."),
        ItemSlotData("great_ball", "Super Ball", "great_ball", UiIcon.POKEBALL, 5, "Precio: $600", "Venta: $300", "Poké Ball de alto rendimiento con mayor índice de captura."),
        ItemSlotData("ultra_ball", "Ultra Ball", "ultra_ball", UiIcon.POKEBALL, 8, "Precio: $1,200", "Venta: $600", "Poké Ball superior con el doble de índice de captura que una normal."),
        ItemSlotData("potion", "Poción", "potion", UiIcon.MEDICINE, 24, "Precio: $300", "Venta: $150", "Medicina en espray que restaura 20 PS a un Pokémon herido."),
        ItemSlotData("rare_candy", "Caramelo Raro", "rare_candy", UiIcon.INFO, 3, "Precio: —", "Venta: $2,400", "Caramelo energético que sube un nivel al Pokémon."),
        ItemSlotData("oran_berry", "Baya Aranja", "oran_berry", UiIcon.BERRY, 16, "Precio: —", "Venta: $10", "Baya natural que restaura 10 PS automáticamente en combate.", ownedHighlight = true),
        ItemSlotData("bicycle", "Bicicleta", "bicycle", UiIcon.KEY_ITEM, 1, "Objeto clave", null, "Bicicleta plegable para desplazarse mucho más rápido."),
    )

    init {
        buildTopBar()
        buildControlsWindow()
        buildInventoryWindow()
        buildNarrowListWindow()
        buildTooltipsShowcasePanel()
        buildChatPanel()

        uiStage.addActor(topBar)
        uiStage.addActor(tooltipsShowcasePanel)
        uiStage.addActor(chatPanel)
        uiStage.addActor(controlsWindow)
        uiStage.addActor(inventoryWindow)
        uiStage.addActor(narrowListWindow)
        uiStage.addActor(liveHoverTooltip)
        uiStage.addActor(toast)

        if (isMobile) {
            uiStage.addActor(virtualDpad)
            uiStage.addActor(virtualButtons)
        }

        installOverlayStack()
        layoutAllForViewport(forceResetWindows = true)
    }

    fun toggleEmptyListForTest(empty: Boolean) {
        listEmptyMode = empty
        populateDemoList()
        toggleEmptyListBtn.setText(if (listEmptyMode) "Lista: Vacía" else "Lista: Llena")
    }

    fun setChatExpandedForTest(expanded: Boolean) {
        chatPanel.setExpanded(expanded)
        toggleChatBtn.setText(if (chatPanel.isExpanded()) "Ocultar chat" else "Mostrar chat")
    }

    fun openSettings() {
        if (!router.overlayStack.contains(settingsOverlay.modalId)) {
            uiStage.addActor(settingsOverlay)
            settingsOverlay.open()
        }
    }

    fun update(deltaSeconds: Float) {
        toast.tick(deltaSeconds)
        settingsOverlay.updatePendingBanner()

        val s = settingsStore.current
        statusLabel.setText(
            "Modo: ${inputModeEs(router.inputMode.value)}  |  Tema: ${themeEs(s.account.theme)}  |  " +
                "Resolución: ${uiStage.width.toInt()}×${uiStage.height.toInt()}  |  [M] Opciones",
        )

        if (uiStage.width != lastStageW || uiStage.height != lastStageH) {
            layoutAllForViewport(forceResetWindows = true)
        }

        if (isMobile) {
            virtualDpad.applyLayoutConfig(s.device.mobileHudLayout)
            virtualButtons.applyLayoutConfig(s.device.mobileHudLayout)
        }

        uiStage.act(deltaSeconds)
    }

    fun renderWorldAndUi() {
        viewports.applyWorld()
        val worldW = viewports.worldViewport.worldWidth
        val worldH = viewports.worldViewport.worldHeight
        val startX = viewports.worldCamera.position.x - worldW * 0.5f
        val startY = viewports.worldCamera.position.y - worldH * 0.5f
        val c = theme.tokens.colors

        shapeRenderer.projectionMatrix = viewports.worldCamera.combined
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        shapeRenderer.color = c.worldBackdrop
        shapeRenderer.rect(startX, startY, worldW, worldH)

        val tile = 16f
        val cols = (worldW / tile).toInt() + 2
        val rows = (worldH / tile).toInt() + 2
        val baseGx = (startX / tile).toInt() - 1
        val baseGy = (startY / tile).toInt() - 1
        for (gx in baseGx until baseGx + cols) {
            for (gy in baseGy until baseGy + rows) {
                shapeRenderer.color = if (((gx + gy) and 1) == 0) c.worldGridEven else c.worldGridOdd
                shapeRenderer.rect(gx * tile, gy * tile, tile, tile)
            }
        }
        shapeRenderer.end()

        viewports.applyUi()
        uiStage.draw()
    }

    fun onThemeReloaded() {
        topBar.background = theme.hudActiveDrawable()
        ThemePropagation.propagate(uiStage.root, theme)
        settingsOverlay.applyTheme(theme)
        theme.disposeRetiredAssets()
    }

    private fun buildTopBar() {
        val sp = theme.tokens.spacing
        topBar.background = theme.hudActiveDrawable()
        topBar.pad(sp.xs, sp.md, sp.xs, sp.md)

        val titleLbl = ThemedLabel("Sistema de Diseño — Fase 2", FontRole.TITLE, theme)

        val resetBtn = UiButton(
            focusId = "topbar:reset",
            text = "Restaurar",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            controlsWindow.isVisible = true
            inventoryWindow.isVisible = true
            narrowListWindow.isVisible = true
            layoutAllForViewport(forceResetWindows = true)
            toast.show("Ventanas restauradas")
        }

        toggleEmptyListBtn = UiButton(
            focusId = "topbar:empty-list",
            text = "Lista: Llena",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            toggleEmptyListForTest(!listEmptyMode)
        }

        toggleChatBtn = UiButton(
            focusId = "topbar:chat",
            text = "Ocultar chat",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            setChatExpandedForTest(!chatPanel.isExpanded())
        }

        val settingsBtn = UiButton(
            focusId = "topbar:settings",
            text = "Opciones [M]",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            leadingIcon = UiIcon.GEAR,
            fontRole = FontRole.CAPTION,
        ) {
            openSettings()
        }

        val leftCol = Table().apply {
            left()
            add(titleLbl).left().padRight(sp.md)
            add(statusLabel).left().growX().minWidth(0f).prefWidth(0f)
        }
        val rightCol = Table().apply {
            right()
            add(resetBtn).padRight(sp.xs)
            add(toggleEmptyListBtn).padRight(sp.xs)
            add(toggleChatBtn).padRight(sp.xs)
            add(settingsBtn)
        }

        topBar.add(leftCol).left().growX().minWidth(0f).padRight(sp.sm)
        topBar.add(rightCol).right()
    }

    private fun buildControlsWindow() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        controlsWindow = DraggableWindow(
            windowId = "win-controls",
            title = "Botones y Pestañas (Arrastrable)",
            theme = theme,
            router = router,
            headerIcon = UiIcon.GEAR,
            onCloseRequested = {
                controlsWindow.isVisible = false
                toast.show("Ventana cerrada (usa 'Restaurar')")
            },
        )

        val body = controlsWindow.bodyContainer

        // --- SECTION 1: 5 Button States ---
        body.add(sectionTitle("BOTÓN — 5 ESTADOS"))
            .left().padBottom(sp.xs).row()

        val stateRow = Table().apply {
            left()
            val states = listOf(
                "Normal" to UiControlState.NORMAL,
                "Al pasar" to UiControlState.HOVER,
                "Pulsado" to UiControlState.PRESSED,
                "Selec." to UiControlState.SELECTED,
                "Desact." to UiControlState.DISABLED,
            )
            states.forEachIndexed { idx, (lbl, st) ->
                val btn = UiButton(
                    focusId = "preview:std:$idx",
                    text = lbl,
                    theme = theme,
                    router = router,
                    variant = UiButtonVariant.STANDARD,
                    fontRole = FontRole.CAPTION,
                    forcedPreviewState = st,
                ) {}
                add(btn).growX().minWidth(0f).padRight(if (idx < states.lastIndex) sp.xs else sp.none)
            }
        }
        body.add(stateRow).growX().minWidth(0f).padBottom(sp.sm).row()

        // --- SECTION 2: Unified Reference Variants (Menú desplegable + Combate + Estándar/Peligro) ---
        val variantsRow = Table().apply {
            left().top()

            val actionCol = Table().apply {
                top().left()
                lateinit var liveClickBtn: UiButton
                liveClickBtn = UiButton(
                    focusId = "live:click-action",
                    text = "Clic (0)",
                    theme = theme,
                    router = router,
                    variant = UiButtonVariant.STANDARD,
                    fontRole = FontRole.CAPTION,
                ) {
                    interactiveClicks++
                    liveClickBtn.setText("Clic ($interactiveClicks)")
                    toast.show("Clic #$interactiveClicks registrado")
                }
                val dangerBtn = UiButton(
                    focusId = "live:danger",
                    text = "Salir",
                    theme = theme,
                    router = router,
                    variant = UiButtonVariant.DANGER,
                    fontRole = FontRole.CAPTION,
                ) {
                    toast.show("Acción destructiva sobria")
                }
                add(liveClickBtn).growX().padBottom(sp.xs).row()
                add(dangerBtn).growX()
            }

            // Authentic dark popup menu container matching reference 9347 so amber highlight feels unified
            val popupMenuSample = Table().apply {
                background = theme.popupPanelDrawable()
                pad(sp.xs)
                add(ThemedLabel("MENÚ", FontRole.CAPTION, theme) { it.textMuted })
                    .left().padLeft(sp.xs).padBottom(sp.xxs).row()
                val menuNormal = UiButton(
                    focusId = "preview:menu-normal",
                    text = "Equipo",
                    leadingIcon = UiIcon.LIST,
                    theme = theme,
                    router = router,
                    variant = UiButtonVariant.MENU_ROW,
                    fontRole = FontRole.CAPTION,
                    forcedPreviewState = UiControlState.NORMAL,
                ) {}
                val menuHover = UiButton(
                    focusId = "preview:menu-hover",
                    text = "Ajustes",
                    trailingBadge = "[M]",
                    leadingIcon = UiIcon.GEAR,
                    theme = theme,
                    router = router,
                    variant = UiButtonVariant.MENU_ROW,
                    fontRole = FontRole.CAPTION,
                    forcedPreviewState = UiControlState.HOVER,
                ) {}
                add(menuNormal).growX().row()
                add(menuHover).growX()
            }

            // Authentic dark battle bar container matching reference 9285
            val battleBoxSample = Table().apply {
                background = theme.hudActiveDrawable()
                pad(sp.xs)
                add(ThemedLabel("COMBATE", FontRole.CAPTION, theme) { it.textMuted })
                    .left().padBottom(sp.xxs).row()
                val battleSelected = UiButton(
                    focusId = "live:battle-fight",
                    text = "LUCHAR",
                    subtitle = "Elegir ataque.",
                    theme = theme,
                    router = router,
                    variant = UiButtonVariant.BATTLE_COMMAND,
                    fontRole = FontRole.UI_BODY,
                    forcedPreviewState = UiControlState.SELECTED,
                ) {}
                add(battleSelected).width(sz.battleButtonWidth).height(sz.battleButtonHeight)
            }

            add(actionCol).width(sz.hpNameWidth).top().padRight(sp.sm)
            add(popupMenuSample).growX().minWidth(sz.sidebarTabWidth).top().padRight(sp.sm)
            add(battleBoxSample).top()
        }
        body.add(variantsRow).growX().minWidth(0f).padBottom(sp.sm).row()

        // --- SECTION 3: Tabs (Classic Top + Sidebar Vertical) ---
        body.add(sectionTitle("PESTAÑAS — MOCHILA Y CONFIGURACIÓN"))
            .left().padBottom(sp.xs).row()

        val classicTabBar = UiTabBar(
            tabStyle = UiTabStyle.CLASSIC_TOP,
            items = listOf(
                UiTabItem("items", "Objetos", UiIcon.BAG),
                UiTabItem("meds", "Med.", UiIcon.MEDICINE),
                UiTabItem("balls", "Poké Balls", UiIcon.POKEBALL),
                UiTabItem("locked", "Bloq.", UiIcon.LOCK, enabled = false),
            ),
            theme = theme,
            initialIndex = 0,
        ) { _, item ->
            toast.show("Pestaña clásica: ${item.label}")
        }
        val tabHeaderStrip = Table().apply {
            background = theme.windowHeaderDrawable()
            pad(sp.xs, sp.sm, sp.xs, sp.sm)
            add(ThemedLabel("Mochila — Bolsillo activo", FontRole.CAPTION, theme) { it.textPrimary })
                .left().growX().minWidth(0f)
        }

        val sidebarTabBar = UiTabBar(
            tabStyle = UiTabStyle.SIDEBAR_VERTICAL,
            items = listOf(
                UiTabItem("video", "Vídeo"),
                UiTabItem("sound", "Sonido"),
                UiTabItem("ui", "Interfaz"),
                UiTabItem("disabled", "Desact.", enabled = false),
            ),
            theme = theme,
            initialIndex = 2,
        ) { _, item ->
            toast.show("Categoría lateral: ${item.label}")
        }

        val tabsSplit = Table().apply {
            left().top()
            val leftTabs = Table().apply {
                top().left()
                add(classicTabBar).left().row()
                add(tabHeaderStrip).growX().minWidth(0f)
            }
            val rightSidebar = Table().apply {
                background = theme.windowSubPanelDrawable()
                pad(sp.xs)
                add(sidebarTabBar).left()
            }
            add(leftTabs).growX().minWidth(0f).top().padRight(sp.sm)
            add(rightSidebar).top()
        }
        body.add(tabsSplit).growX().minWidth(0f)
    }

    private fun buildInventoryWindow() {
        val sp = theme.tokens.spacing

        inventoryWindow = DraggableWindow(
            windowId = "win-inventory",
            title = "Casillas de Objeto y Barras PS (Arrastrable)",
            theme = theme,
            router = router,
            headerIcon = UiIcon.BAG,
            onCloseRequested = {
                inventoryWindow.isVisible = false
                toast.show("Ventana cerrada (usa 'Restaurar')")
            },
        )

        val body = inventoryWindow.bodyContainer

        // --- SECTION 1: ItemSlot (non-overlapping sprite + bottom quantity strip) ---
        body.add(sectionTitle("CASILLA DE OBJETO — 5 ESTADOS (CANTIDAD BAJO EL SPRITE)"))
            .left().padBottom(sp.xs).row()

        val stateSlotsRow = Table().apply {
            left()
            val previewDefs = listOf(
                Triple(sampleItems[0], UiControlState.NORMAL, "Norm."),
                Triple(sampleItems[1], UiControlState.HOVER, "Pasar"),
                Triple(sampleItems[2], UiControlState.PRESSED, "Puls."),
                Triple(sampleItems[3], UiControlState.SELECTED, "Selec."),
                Triple(sampleItems[4], UiControlState.DISABLED, "Desact."),
            )
            previewDefs.forEachIndexed { idx, (item, st, tag) ->
                val col = Table().apply {
                    add(
                        ItemSlot(
                            focusId = "slot:preview:$idx",
                            theme = theme,
                            router = router,
                            initialData = item,
                            forcedPreviewState = st,
                        ),
                    ).row()
                    add(ThemedLabel(tag, FontRole.CAPTION, theme) { it.textSecondary }).padTop(sp.xxs)
                }
                add(col).padRight(sp.xs)
            }
            val liveItems: List<Pair<ItemSlotData?, String>> = listOf(
                sampleItems[5] to "Capt.",
                sampleItems[6] to "Vivo",
                null to "Vacía",
            )
            liveItems.forEachIndexed { idx, (item, tag) ->
                val col = Table().apply {
                    add(
                        ItemSlot(
                            focusId = "slot:live:$idx",
                            theme = theme,
                            router = router,
                            initialData = item,
                            onHoverChanged = { hovered, slot, data ->
                                if (hovered && data != null) {
                                    val anchor = slot.localToStageCoordinates(Vector2(slot.width * 0.5f, slot.height))
                                    val meta = listOfNotNull(data.priceText, data.sellPriceText)
                                    liveHoverTooltip.showInspection(data.name, meta, data.description)
                                    liveHoverTooltip.positionAbove(anchor.x, anchor.y, uiStage.width, uiStage.height)
                                    liveHoverTooltip.toFront()
                                } else {
                                    liveHoverTooltip.hideTooltip()
                                }
                            },
                            onActivateCallback = { data ->
                                toast.show(data?.let { "Seleccionado: ${it.name} x${it.quantity}" } ?: "Casilla vacía")
                            },
                        ),
                    ).row()
                    add(ThemedLabel(tag, FontRole.CAPTION, theme) { it.textSecondary }).padTop(sp.xxs)
                }
                add(col).padRight(if (idx < liveItems.lastIndex) sp.xs else sp.none)
            }
        }
        body.add(stateSlotsRow).left().padBottom(sp.md).row()

        // --- SECTION 2: Short, thick, strictly aligned HP & EXP Bars ---
        body.add(sectionTitle("BARRA DE PS (VERDE / AMARILLO / ROJO / DESACT.) Y EXP"))
            .left().padBottom(sp.xs).row()

        liveHpBar = HpBar(theme, liveHpCurrent, liveHpMax, entityName = "Blastoise", showNumericReadout = true)
        val expBar = ExpBar(theme, 0.68f, includeNameSpacer = true, showLabel = true)
        val midHpBar = HpBar(theme, 44, 110, entityName = "Grovyle", showNumericReadout = true)
        val lowHpBar = HpBar(theme, 14, 92, entityName = "Swellow", showNumericReadout = true)
        val disabledHpBar = HpBar(theme, 0, 44, entityName = "Debilitado", showNumericReadout = true, enabled = false)

        val dmgBtn = UiButton(
            focusId = "live:hp-dmg",
            text = "-25",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            liveHpCurrent = (liveHpCurrent - 25).coerceAtLeast(0)
            liveHpBar.setHp(liveHpCurrent, liveHpMax)
        }
        val healBtn = UiButton(
            focusId = "live:hp-heal",
            text = "Curar",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            liveHpCurrent = liveHpMax
            liveHpBar.setHp(liveHpCurrent, liveHpMax)
        }

        val hpPanel = Table().apply {
            background = theme.windowSubPanelDrawable()
            pad(sp.sm)
            left()

            add(liveHpBar).left().padRight(sp.sm)
            add(dmgBtn).padRight(sp.xxs)
            add(healBtn).left().row()

            add(expBar).colspan(3).left().padTop(sp.xs).padBottom(sp.sm).row()
            add(midHpBar).colspan(3).left().padBottom(sp.xs).row()
            add(lowHpBar).colspan(3).left().padBottom(sp.xs).row()
            add(disabledHpBar).colspan(3).left()
        }
        body.add(hpPanel).growX().minWidth(0f)
    }

    /**
     * Dedicated genuinely narrow draggable window (264px fixed) to prove real ellipsis truncation
     * on BOTH the window title AND long list rows across 960x540, 1280x720, and 1920x1080,
     * while preserving right-aligned xN quantities and the thin white scrollbar.
     */
    private fun buildNarrowListWindow() {
        val sp = theme.tokens.spacing

        narrowListWindow = DraggableWindow(
            windowId = "win-narrow-list",
            title = "Lista estrecha — Prueba de recorte de título largo",
            theme = theme,
            router = router,
            headerIcon = UiIcon.LIST,
            onCloseRequested = {
                narrowListWindow.isVisible = false
                toast.show("Lista estrecha cerrada (usa 'Restaurar')")
            },
        )

        val body = narrowListWindow.bodyContainer
        body.add(sectionTitle("LISTA ESTRECHA (xN A LA DERECHA)"))
            .growX().minWidth(0f).prefWidth(0f).left().padBottom(sp.xs).row()

        demoList = UiList(
            scopeId = "gallery-list",
            theme = theme,
            router = router,
            columns = 1,
            isMobile = isMobile,
            emptyText = "No hay objetos en este bolsillo.",
        )
        populateDemoList()
        body.add(demoList).grow().minWidth(0f).prefWidth(0f).minHeight(theme.tokens.sizes.listRowHeightDesktop * 5f + sp.md)
    }

    private fun populateDemoList() {
        if (listEmptyMode) {
            demoList.setEntries(emptyList())
            return
        }
        val entries = listOf(
            UiListEntry("item-1", "MO01 — Corte (Seleccionado)", quantity = 1, icon = UiIcon.POKEBALL) {
                toast.show("MO01 — Corte seleccionado")
            },
            UiListEntry(
                "item-2",
                "MT24 — Rayo Eléctrico de Alto Voltaje de la Liga Pokémon de Hoenn (texto largo)",
                quantity = 3,
                icon = UiIcon.BAG,
            ) {
                toast.show("MT24 — Rayo seleccionado")
            },
            UiListEntry("item-3", "Piedra Evolutiva Resplandeciente de Ciudad Arrecípolis", quantity = 1, icon = UiIcon.INFO) {
                toast.show("Piedra Evolutiva seleccionada")
            },
            UiListEntry("item-4", "Antiparaliz — Medicina en espray", quantity = 2, icon = UiIcon.MEDICINE) {
                toast.show("Antiparaliz seleccionado")
            },
            UiListEntry("item-5", "Objeto desactivado en esta zona de prueba", quantity = 0, icon = UiIcon.LOCK, enabled = false),
            UiListEntry("item-6", "Hiperpoción — Restaura 200 PS", quantity = 4, icon = UiIcon.MEDICINE) {
                toast.show("Hiperpoción seleccionada")
            },
            UiListEntry("item-7", "Máx. Revivir — Recupera todos los PS", quantity = 1, icon = UiIcon.MEDICINE) {
                toast.show("Máx. Revivir seleccionado")
            },
        )
        demoList.setEntries(entries, selectId = "item-1")
    }

    private fun buildTooltipsShowcasePanel() {
        val sp = theme.tokens.spacing
        tooltipsShowcasePanel = Table().apply {
            bottom().right()
        }

        lightInspectionTooltip = UiTooltip(theme, UiTooltipVariant.INSPECTION_LIGHT, showPointer = true).apply {
            showInspection(
                title = "Ultra Ball",
                metadata = listOf("Precio: $1,200   |   Venta: $600", "Ratio de captura: 2.0x"),
                description = "Poké Ball superior con el doble de índice de captura que una estándar.",
            )
        }

        darkHudTooltip = UiTooltip(theme, UiTooltipVariant.HUD_DARK, showPointer = true).apply {
            showHudHint(
                label = "Pokédex",
                keybind = "[N]",
                subtitle = "Enciclopedia de Hoenn",
            )
        }

        tooltipsShowcasePanel.add(darkHudTooltip).bottom().padRight(sp.sm)
        tooltipsShowcasePanel.add(lightInspectionTooltip).bottom()
        tooltipsShowcasePanel.pack()
    }

    private fun buildChatPanel() {
        chatPanel = ChatPanel(
            theme = theme,
            router = router,
            platformBridge = platformBridge,
            initialExpanded = true,
            onStatusNotice = { msg -> toast.show(msg) },
        )
        chatPanel.seedSampleMessages()
    }

    private fun sectionTitle(text: String): ThemedLabel =
        ThemedLabel(text, FontRole.CAPTION, theme) { it.textSecondary }.apply {
            setEllipsis(true)
        }

    private fun installOverlayStack() {
        router.overlayStack.push(
            OverlayNode(
                id = "design-system-gallery",
                layer = OverlayLayer.SCREEN,
                focusScope = FocusScope(
                    scopeId = "gallery-root",
                    policy = FocusPolicy.LinearVertical(wrap = true),
                ),
                closeOnCancel = false,
                onAction = { action ->
                    if (action == InputAction.MENU) {
                        openSettings()
                        true
                    } else {
                        false
                    }
                },
            ),
        )
    }

    private fun layoutAllForViewport(forceResetWindows: Boolean) {
        val w = uiStage.width.coerceAtLeast(320f)
        val h = uiStage.height.coerceAtLeast(240f)
        lastStageW = w
        lastStageH = h

        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val safePad = viewports.safeUiPadding(platformBridge.safeInsets.value)
        val padL = safePad.left + sp.md
        val padR = safePad.right + sp.md
        val padT = safePad.top + sp.xs
        val padB = safePad.bottom + sp.sm

        // Top status bar
        topBar.pack()
        val topH = topBar.prefHeight
        topBar.setSize(w - padL - padR, topH)
        topBar.setPosition(padL, h - padT - topH)

        // Bottom-left ChatPanel
        chatPanel.pack()
        chatPanel.setPosition(padL, padB)

        // Bottom-right Tooltips showcase
        tooltipsShowcasePanel.clearChildren()
        if (w < 1160f) {
            // Stack tooltips cleanly on narrow/compact viewports so narrowListWindow fits beside them
            tooltipsShowcasePanel.add(darkHudTooltip).right().padBottom(sp.xs).row()
            tooltipsShowcasePanel.add(lightInspectionTooltip).right()
        } else {
            tooltipsShowcasePanel.add(darkHudTooltip).bottom().padRight(sp.sm)
            tooltipsShowcasePanel.add(lightInspectionTooltip).bottom()
        }
        tooltipsShowcasePanel.pack()
        tooltipsShowcasePanel.setPosition(
            (w - padR - tooltipsShowcasePanel.width).coerceAtLeast(padL),
            padB,
        )

        if (forceResetWindows) {
            val usableW = w - padL - padR
            val gap = sp.md
            val topEdge = h - padT - topH - gap

            if (w >= 1180f) {
                // 3-column desktop layout: Controls | Slots+HP | Narrow List (264px fixed)
                val narrowW = sz.narrowWindowWidth
                val remW = usableW - narrowW - gap * 2f
                val leftW = (remW * 0.49f).coerceAtLeast(sz.windowMinWidth)
                val midW = (remW - leftW).coerceAtLeast(sz.windowMinWidth)

                val leftBottom = padB + sz.chatHeight + gap
                val leftAvailH = (topEdge - leftBottom).coerceAtLeast(sz.windowMinHeight)
                controlsWindow.setSize(leftW, leftAvailH)
                controlsWindow.validate()
                val ctrlH = controlsWindow.prefHeight.coerceIn(sz.windowMinHeight, leftAvailH)
                controlsWindow.setSize(leftW, ctrlH)
                controlsWindow.setPositionClamped(padL, topEdge - ctrlH)

                val midBottom = padB + tooltipsShowcasePanel.height + gap
                val midAvailH = (topEdge - midBottom).coerceAtLeast(sz.windowMinHeight)
                inventoryWindow.setSize(midW, midAvailH)
                inventoryWindow.validate()
                val invH = inventoryWindow.prefHeight.coerceIn(sz.windowMinHeight, midAvailH)
                inventoryWindow.setSize(midW, invH)
                inventoryWindow.setPositionClamped(padL + leftW + gap, topEdge - invH)

                val narrowBottom = padB + tooltipsShowcasePanel.height + gap
                val narrowAvailH = (topEdge - narrowBottom).coerceAtLeast(sz.windowMinHeight)
                val narrowH = narrowAvailH.coerceAtMost(280f)
                narrowListWindow.setSize(narrowW, narrowH)
                narrowListWindow.setPositionClamped(padL + leftW + gap + midW + gap, topEdge - narrowH)
            } else {
                // Compact 960x540 layout: Left (Controls over Chat), Right (Slots+HP over NarrowList + Tooltips)
                val leftW = (usableW * 0.47f).coerceAtLeast(sz.windowMinWidth)
                val rightW = (usableW - leftW - gap).coerceAtLeast(sz.windowMinWidth)

                val leftBottom = padB + sz.chatHeight + gap
                val leftAvailH = (topEdge - leftBottom).coerceAtLeast(sz.windowMinHeight)
                controlsWindow.setSize(leftW, leftAvailH)
                controlsWindow.setPositionClamped(padL, topEdge - leftAvailH)

                val bottomRightH = tooltipsShowcasePanel.height.coerceAtLeast(204f)
                val invAvailH = (topEdge - (padB + bottomRightH + gap)).coerceAtLeast(sz.windowMinHeight)
                inventoryWindow.setSize(rightW, invAvailH)
                inventoryWindow.setPositionClamped(padL + leftW + gap, topEdge - invAvailH)

                val narrowX = padL + leftW + gap
                val narrowW = (tooltipsShowcasePanel.x - narrowX - gap).coerceAtLeast(220f)
                narrowListWindow.setSize(narrowW, bottomRightH)
                narrowListWindow.setPositionClamped(narrowX, padB)
            }
        } else {
            controlsWindow.clampToStage()
            inventoryWindow.clampToStage()
            narrowListWindow.clampToStage()
        }

        toast.setPosition(w * 0.5f - toast.width * 0.5f, h - padT - topH - toast.height - sp.sm)

        if (isMobile) {
            val cfg = settingsStore.current.device.mobileHudLayout
            val marginX = padL + sp.sm
            val marginRightX = w - padR - virtualButtons.width - sp.sm
            val marginY = padB + sp.sm
            if (cfg.leftHanded) {
                virtualButtons.setPosition(marginX, marginY)
                virtualDpad.setPosition(w - padR - virtualDpad.width - sp.sm, marginY)
            } else {
                virtualDpad.setPosition(marginX, marginY)
                virtualButtons.setPosition(marginRightX, marginY)
            }
        }
    }

    private fun inputModeEs(mode: InputMode): String = when (mode) {
        InputMode.KEYBOARD -> "Teclado"
        InputMode.MOUSE -> "Ratón"
        InputMode.GAMEPAD -> "Mando"
        InputMode.TOUCH -> "Táctil"
    }

    private fun themeEs(preset: ThemePreset): String = when (preset) {
        ThemePreset.DARK -> "Oscuro"
        ThemePreset.LIGHT -> "Claro"
        ThemePreset.EMERALD_CLASSIC -> "Esmeralda"
        ThemePreset.HIGH_CONTRAST -> "Alto contraste"
    }

    override fun dispose() {
        uiStage.dispose()
        shapeRenderer.dispose()
    }
}
