package com.pokemno.client.gdx.screens

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Stack
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Disposable
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusRect
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.focus.Focusable
import com.pokemno.client.gdx.settingsui.SettingsOverlay
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.uikit.DraggableWindow
import com.pokemno.client.gdx.uikit.FocusBoundsHelper
import com.pokemno.client.gdx.uikit.ProvisionalConfirmDialog
import com.pokemno.client.gdx.uikit.ThemeAware
import com.pokemno.client.gdx.uikit.ThemePropagation
import com.pokemno.client.gdx.uikit.ThemedLabel
import com.pokemno.client.gdx.uikit.ToastBanner
import com.pokemno.client.gdx.uikit.UiButton
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.gdx.viewport.DualViewportRig
import com.pokemno.client.input.InputAction
import com.pokemno.client.input.TextInputTarget
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode
import com.pokemno.client.platform.PlatformBridge
import com.pokemno.client.settings.SettingsStore

enum class PreGameStep {
    LOGIN,
    SERVER_SELECT,
    CHARACTER_SELECT,
}

data class PreGameServerRow(
    val id: String,
    val nameEs: String,
    val statusEs: String,
    val online: Boolean,
)

data class PreGameCharacterSlot(
    val id: String,
    val name: String,
    val trainerSpriteKey: String,
    val partySpecies: List<String>,
)

/**
 * Fase 3 — Pantalla 11: Flujo previo al juego (Inicio de sesión, Selección de servidor y Selección de personaje).
 * Replica fielmente las capturas 8512, 8528 y 8540 con 100 % componentes del sistema de diseño,
 * recursos PBH nítidos (Rayquaza, Bruno, Aura, Máximo y mini-sprites de equipo), soporte completo
 * de teclado/ratón, Configuración en vivo y retorno limpio al cerrar sesión desde el juego.
 */
class PreGameFlowScreen(
    private val platformBridge: PlatformBridge,
    private val settingsStore: SettingsStore,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val viewports: DualViewportRig,
    initialStep: PreGameStep = PreGameStep.LOGIN,
    private val onEnterWorld: (PreGameCharacterSlot) -> Unit,
) : ThemeAware, Disposable {

    val uiStage: Stage = Stage(viewports.uiViewport)
    private val shapeRenderer = ShapeRenderer()

    private var currentStep: PreGameStep = initialStep
    private var rememberMe: Boolean = true
    private var selectedCharacterIndex: Int = 0
    private var lastStageW: Float = 0f
    private var lastStageH: Float = 0f

    private val servers: List<PreGameServerRow> = listOf(
        PreGameServerRow("live", "Principal", "Normal", online = true),
        PreGameServerRow("ptr", "Pruebas", "Mantenimiento", online = false),
    )

    private val characterSlots: MutableList<PreGameCharacterSlot?> = mutableListOf(
        PreGameCharacterSlot(
            id = "char-bruno",
            name = "Bruno",
            trainerSpriteKey = "brendan",
            partySpecies = listOf("blastoise", "grovyle", "swellow", "mudkip", "ralts", "torchic"),
        ),
        PreGameCharacterSlot(
            id = "char-aura",
            name = "Aura",
            trainerSpriteKey = "may",
            partySpecies = listOf("blaziken", "gardevoir", "aggron", "pelipper", "breloom"),
        ),
        PreGameCharacterSlot(
            id = "char-maximo",
            name = "Máximo",
            trainerSpriteKey = "steven",
            partySpecies = listOf("swampert", "charizard", "pikachu", "eevee"),
        ),
    )

    // Persistent overlays shared across Login / Server / Character Select
    private val toast = ToastBanner(theme)
    private val settingsOverlay = SettingsOverlay(settingsStore, platformBridge, theme, router) { msg ->
        toast.show(msg)
    }

    // Backdrop & chrome elements for LOGIN & SERVER_SELECT (8512, 8528)
    private val rayquazaBackdrop = Image().apply { setScaling(Scaling.fit) }
    private val loadedDataPanel = Table()
    private val wordmarkContainer = Table()
    private val announcementsPanel = Table()
    private val utilityButtonsPanel = Table()

    // Step windows
    private lateinit var loginWindow: DraggableWindow
    private lateinit var userInput: AuthInputField
    private lateinit var passInput: AuthInputField
    private lateinit var rememberCheckBox: Table
    private lateinit var rememberCheckImg: Image
    private lateinit var loginBtn: UiButton
    private lateinit var loginStatusLabel: Label

    private lateinit var serverWindow: DraggableWindow
    private val serverTable = Table()
    private val serverLoginBtns = mutableListOf<UiButton>()

    private lateinit var charWindow: DraggableWindow
    private val charCardsRow = Table()
    private val charCardWidgets = mutableListOf<CharacterCardWidget>()
    private lateinit var newCharBtn: UiButton
    private lateinit var deleteCharBtn: UiButton
    private lateinit var logoutCharBtn: UiButton

    private val stepFocusScope = FocusScope(
        scopeId = "pregame:step",
        policy = FocusPolicy.SpatialFallback,
    )

    init {
        buildLoadedDataHeader()
        buildWordmark()
        buildAnnouncements()
        buildUtilityButtons()
        buildLoginWindow()
        buildServerWindow()
        buildCharacterWindow()

        uiStage.addActor(rayquazaBackdrop)
        uiStage.addActor(loadedDataPanel)
        uiStage.addActor(wordmarkContainer)
        uiStage.addActor(announcementsPanel)
        uiStage.addActor(utilityButtonsPanel)
        uiStage.addActor(loginWindow)
        uiStage.addActor(serverWindow)
        uiStage.addActor(charWindow)
        uiStage.addActor(toast)

        applyTheme(theme)
        installPreGameOverlay()
        switchToStep(initialStep)
        layoutScreen()
    }

    fun activateOverlay() {
        installPreGameOverlay()
        switchToStep(currentStep)
        layoutScreen()
    }

    fun resetToLogin() {
        switchToStep(PreGameStep.LOGIN)
        layoutScreen()
    }

    fun setupForQa(
        step: PreGameStep,
        emptyCharacters: Boolean = false,
        longUsername: Boolean = false,
        focusPassword: Boolean = false,
    ) {
        if (longUsername) {
            userInput.setTextProgrammatically("EntrenadorHoennEsmeralda2027")
        }
        if (emptyCharacters) {
            for (i in characterSlots.indices) characterSlots[i] = null
            selectedCharacterIndex = -1
        }
        switchToStep(step)
        layoutScreen()
        if (step == PreGameStep.LOGIN && focusPassword) {
            passInput.setPreviewFocused(true)
            loginBtn.onFocusChanged(false)
            loginBtn.setSelectedState(false)
        }
        if (step == PreGameStep.SERVER_SELECT) {
            serverLoginBtns.firstOrNull()?.setSelectedState(true)
        }
    }

    fun update(deltaSeconds: Float) {
        toast.tick(deltaSeconds)
        settingsOverlay.updatePendingBanner()
        if (uiStage.width != lastStageW || uiStage.height != lastStageH) {
            layoutScreen()
        }
        uiStage.act(deltaSeconds)
    }

    fun renderBackdropAndUi() {
        renderBackdrop()
        viewports.applyUi()
        uiStage.draw()
    }

    fun onThemeReloaded() {
        applyTheme(theme)
        ThemePropagation.propagate(uiStage.root, theme)
        settingsOverlay.applyTheme(theme)
        theme.disposeRetiredAssets()
    }

    private fun renderBackdrop() {
        viewports.applyUi()
        val w = uiStage.width
        val h = uiStage.height
        val pg = theme.tokens.colors.preGame

        shapeRenderer.projectionMatrix = viewports.uiCamera.combined
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)

        if (currentStep == PreGameStep.CHARACTER_SELECT) {
            // Crisp tiled Emerald Hoenn meadow & sandy village loop backdrop (matching 8540 mood cleanly)
            val c = theme.tokens.colors
            shapeRenderer.color = c.overworldGrassLight
            shapeRenderer.rect(0f, 0f, w, h)

            // Crisp tiled pixel grass tufts
            val tile = 32f
            shapeRenderer.color = c.overworldGrassDark
            var gy = 0
            while (gy * tile < h) {
                var gx = 0
                while (gx * tile < w) {
                    if (((gx * 7 + gy * 13) and 3) == 0) {
                        val tx = gx * tile
                        val ty = gy * tile
                        shapeRenderer.rect(tx + 8f, ty + 12f, 4f, 4f)
                        shapeRenderer.rect(tx + 16f, ty + 8f, 4f, 4f)
                        shapeRenderer.rect(tx + 20f, ty + 14f, 4f, 4f)
                    }
                    gx++
                }
                gy++
            }

            // Sandy village loop path
            val pathW = (w * 0.62f).coerceAtLeast(380f)
            val pathH = (h * 0.62f).coerceAtLeast(240f)
            val pathX = (w - pathW) * 0.5f
            val pathY = (h - pathH) * 0.48f
            val road = (h * 0.085f).coerceIn(32f, 56f)
            shapeRenderer.color = c.overworldPath
            shapeRenderer.rect(pathX, pathY, pathW, road)
            shapeRenderer.rect(pathX, pathY + pathH - road, pathW, road)
            shapeRenderer.rect(pathX, pathY, road, pathH)
            shapeRenderer.rect(pathX + pathW - road, pathY, road, pathH)

            // Pixel-art Emerald trees framing the left & right village edges
            fun drawPixelTree(tx: Float, ty: Float) {
                shapeRenderer.color = c.overworldTreeDark
                shapeRenderer.rect(tx + 4f, ty + 2f, 24f, 28f)
                shapeRenderer.color = c.overworldTreeMid
                shapeRenderer.rect(tx + 6f, ty + 8f, 20f, 20f)
                shapeRenderer.color = c.overworldTreeLight
                shapeRenderer.rect(tx + 10f, ty + 16f, 12f, 10f)
            }
            val colsPerSide = ((w * 0.14f) / tile).toInt().coerceAtLeast(2)
            val rowsCount = (h / tile).toInt() + 1
            for (r in 0..rowsCount) {
                for (col in 0 until colsPerSide) {
                    drawPixelTree(col * tile, r * tile)
                    drawPixelTree(w - (col + 1) * tile, r * tile)
                }
            }

            // Calm dim scrim so the Character Selection window stands out cleanly
            Gdx.gl.glEnable(com.badlogic.gdx.graphics.GL20.GL_BLEND)
            shapeRenderer.color = pg.townDimOverlay
            shapeRenderer.rect(0f, 0f, w, h)
        } else {
            // Dark sober checkerboard backdrop matching Login/Server references 8512 & 8528
            shapeRenderer.color = pg.backdropDark
            shapeRenderer.rect(0f, 0f, w, h)

            val cell = 36f
            shapeRenderer.color = pg.backdropTile
            var row = 0
            var y = 0f
            while (y < h) {
                var col = row and 1
                var x = col * cell
                while (x < w) {
                    shapeRenderer.rect(x, y, cell, cell)
                    x += cell * 2f
                    col += 2
                }
                y += cell
                row++
            }
        }
        shapeRenderer.end()
    }

    private fun installPreGameOverlay() {
        router.overlayStack.clear()
        router.overlayStack.push(
            OverlayNode(
                id = "pregame-root",
                layer = OverlayLayer.WORLD,
                focusScope = stepFocusScope,
                capturesInput = true,
                closeOnCancel = false,
                onAction = { action ->
                    when (action) {
                        InputAction.CANCEL -> {
                            when (currentStep) {
                                PreGameStep.SERVER_SELECT -> {
                                    switchToStep(PreGameStep.LOGIN)
                                    true
                                }
                                PreGameStep.CHARACTER_SELECT -> {
                                    switchToStep(PreGameStep.SERVER_SELECT)
                                    true
                                }
                                PreGameStep.LOGIN -> {
                                    openExitConfirmation()
                                    true
                                }
                            }
                        }
                        else -> false
                    }
                },
            ),
        )
    }

    private fun switchToStep(step: PreGameStep) {
        userInput.stopEditing()
        passInput.stopEditing()
        currentStep = step

        val showAuthChrome = step == PreGameStep.LOGIN || step == PreGameStep.SERVER_SELECT
        rayquazaBackdrop.isVisible = showAuthChrome
        loadedDataPanel.isVisible = showAuthChrome
        wordmarkContainer.isVisible = showAuthChrome
        announcementsPanel.isVisible = showAuthChrome
        utilityButtonsPanel.isVisible = showAuthChrome

        loginWindow.isVisible = step == PreGameStep.LOGIN
        serverWindow.isVisible = step == PreGameStep.SERVER_SELECT
        charWindow.isVisible = step == PreGameStep.CHARACTER_SELECT

        when (step) {
            PreGameStep.LOGIN -> {
                loginStatusLabel.setText("")
                stepFocusScope.setItems(listOf(loginBtn))
                stepFocusScope.defaultFocusId = loginBtn.focusId
                loginWindow.toFront()
            }
            PreGameStep.SERVER_SELECT -> {
                rebuildServerRows()
                stepFocusScope.setItems(serverLoginBtns.filter { it.isFocusableEnabled })
                stepFocusScope.defaultFocusId = serverLoginBtns.firstOrNull { it.isFocusableEnabled }?.focusId
                serverWindow.toFront()
            }
            PreGameStep.CHARACTER_SELECT -> {
                rebuildCharacterCards()
                val focusables = mutableListOf<Focusable>()
                focusables.addAll(charCardWidgets)
                focusables += newCharBtn
                if (deleteCharBtn.isFocusableEnabled) focusables += deleteCharBtn
                focusables += logoutCharBtn
                stepFocusScope.setItems(focusables)
                stepFocusScope.defaultFocusId = charCardWidgets.getOrNull(selectedCharacterIndex)?.focusId ?: newCharBtn.focusId
                charWindow.toFront()
            }
        }
        toast.toFront()
        layoutScreen()
    }

    private fun buildLoadedDataHeader() {
        val sp = theme.tokens.spacing
        val c = theme.tokens.colors
        loadedDataPanel.clearChildren()
        loadedDataPanel.top().left()
        loadedDataPanel.add(shadowedCaption("Datos cargados:", c.textPrimary)).left().padBottom(sp.xxs).row()
        loadedDataPanel.add(shadowedCaption("Base: Pokémon Esmeralda (PBH v1.0)", c.textSecondary)).left().padBottom(sp.xxs).row()
        loadedDataPanel.add(shadowedCaption("Cliente: Pokemno Desktop • Español", c.textSecondary)).left()
        loadedDataPanel.pack()
    }

    private fun buildWordmark() {
        val pg = theme.tokens.colors.preGame
        wordmarkContainer.clearChildren()

        fun bigChunk(text: String, fill: Color): Stack {
            fun makeOutline(dx: Float, dy: Float): Table = Table().apply {
                if (dy > 0f) padTop(dy) else if (dy < 0f) padBottom(-dy)
                if (dx > 0f) padLeft(dx) else if (dx < 0f) padRight(-dx)
                add(Label(text, theme.labelStyle(FontRole.TITLE, pg.wordmarkShadow)).apply {
                    setFontScale(2.0f)
                })
            }
            val fillLbl = Label(text, theme.labelStyle(FontRole.TITLE, fill)).apply {
                setFontScale(2.0f)
            }
            return Stack().apply {
                add(makeOutline(-2f, 0f))
                add(makeOutline(2f, 0f))
                add(makeOutline(0f, -2f))
                add(makeOutline(0f, 2f))
                add(makeOutline(2f, 2f))
                add(Table().apply { add(fillLbl) })
            }
        }

        wordmarkContainer.add(bigChunk("POKE", pg.wordmarkWhite))
        wordmarkContainer.add(bigChunk("MNO", pg.wordmarkGold))
        wordmarkContainer.pack()
    }

    private fun buildAnnouncements() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors
        announcementsPanel.clearChildren()
        announcementsPanel.bottom().left()
        announcementsPanel.add(shadowedCaption("Anuncios", c.textPrimary)).left().padBottom(sp.xs).row()

        val items = listOf(
            "Cambios: 1 de enero de 2027" to "Fase 3 completa: rediseño integral de interfaz y flujo de entrada.",
            "Cambios: 19 de diciembre de 2026" to "Caja PC, Pokédex y Ficha de Entrenador con recursos PBH.",
            "Cambios: 13 de diciembre de 2026" to "Sistema de diálogos y configuración en vivo.",
            "Cambios: 5 de diciembre de 2026" to "Interfaz de combate, mochila y equipo unificados.",
            "Cambios: Evento de Hoenn" to "Ruta 102 y catálogo regional de Hoenn disponibles.",
            "Cambios: 30/10/2026" to "Motor cliente Kotlin + LibGDX multiplataforma.",
        )
        items.forEachIndexed { idx, (title, summary) ->
            val row = AnnouncementRow(title) {
                toast.show("$title — $summary")
            }
            val padB = if (idx == items.lastIndex) sp.none else sp.xxs
            announcementsPanel.add(row).width(sz.preGameAnnouncementWidth).height(sz.preGameAnnouncementRowHeight).padBottom(padB).row()
        }
        announcementsPanel.pack()
    }

    private fun buildUtilityButtons() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        utilityButtonsPanel.clearChildren()
        utilityButtonsPanel.bottom().right()

        val buttons = listOf(
            "client-mgmt" to ("Gestión del cliente" to { toast.show("Gestión del cliente — base PBH verificada") }),
            "mod-mgmt" to ("Gestión de mods" to { toast.show("Gestión de mods — 0 paquetes activos") }),
            "register" to ("Registrarse" to { toast.show("Registro de cuenta — disponible al conectar servidor") }),
            "forgot-user" to ("¿Olvidaste tu usuario?" to { toast.show("Recuperación de usuario — disponible en línea") }),
            "forgot-pass" to ("¿Olvidaste tu contraseña?" to { toast.show("Recuperación de contraseña — disponible en línea") }),
            "support" to ("Soporte" to { toast.show("Centro de soporte de Pokemno") }),
            "settings" to ("Configuración" to { openSettings() }),
            "exit" to ("Salir" to { openExitConfirmation() }),
        )
        buttons.forEachIndexed { idx, (id, pair) ->
            val btn = UiButton(
                focusId = "pregame:util:$id",
                text = pair.first,
                theme = theme,
                router = router,
                variant = UiButtonVariant.STANDARD,
                fontRole = FontRole.CAPTION,
                onActivateCallback = pair.second,
            )
            val padB = if (idx == buttons.lastIndex) sp.none else sp.xxs
            utilityButtonsPanel.add(btn).width(sz.preGameUtilityBtnWidth).height(sz.preGameUtilityBtnHeight).padBottom(padB).row()
        }
        utilityButtonsPanel.pack()
    }

    private fun buildLoginWindow() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        loginWindow = DraggableWindow(
            windowId = "pregame-login",
            title = "INICIO DE SESIÓN",
            theme = theme,
            router = router,
            draggable = false,
            closable = false,
        )

        userInput = AuthInputField(
            fieldId = "login:user",
            placeholder = "Usuario...",
            initialText = "f4nk1",
            masked = false,
            onSubmit = { passInput.beginEditing() },
        )
        passInput = AuthInputField(
            fieldId = "login:pass",
            placeholder = "Contraseña...",
            initialText = "esmeralda2027",
            masked = true,
            onSubmit = { attemptLogin() },
        )

        rememberCheckImg = Image(theme.icons.drawable(UiIcon.CHECKMARK, c.checkGreen)).apply {
            setScaling(Scaling.fit)
            isVisible = rememberMe
        }
        rememberCheckBox = Table().apply {
            center()
            add(rememberCheckImg).size(sz.iconSm, sz.iconSm)
        }
        val rememberRow = Table().apply {
            left()
            add(rememberCheckBox).size(sz.iconLg - 4f, sz.iconLg - 4f).padRight(sp.sm)
            add(ThemedLabel("Recordarme", FontRole.CAPTION, theme) { it.textPrimary }).left()
            addListener(object : InputListener() {
                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    rememberMe = !rememberMe
                    refreshRememberVisuals()
                    return true
                }
            })
        }

        loginBtn = UiButton(
            focusId = "login:submit",
            text = "ENTRAR",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            attemptLogin()
        }

        loginStatusLabel = Label("", theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.warningAmber)).apply {
            setAlignment(Align.center)
        }

        val form = Table()
        form.pad(sp.md, sp.lg, sp.sm, sp.lg)
        form.add(ThemedLabel("Usuario:", FontRole.CAPTION, theme) { it.textPrimary })
            .width(78f).left().padRight(sp.sm).padBottom(sp.sm)
        form.add(userInput).growX().minWidth(0f).height(sz.buttonHeightDesktop - 2f).padBottom(sp.sm).row()

        form.add(ThemedLabel("Contraseña:", FontRole.CAPTION, theme) { it.textPrimary })
            .width(78f).left().padRight(sp.sm).padBottom(sp.md)
        form.add(passInput).growX().minWidth(0f).height(sz.buttonHeightDesktop - 2f).padBottom(sp.md).row()

        val bottomBar = Table()
        bottomBar.add(rememberRow).left().expandX()
        bottomBar.add(loginBtn).width(78f).height(sz.buttonHeightDesktop - 2f).right()
        form.add(bottomBar).colspan(2).growX().row()
        form.add(loginStatusLabel).colspan(2).growX().padTop(sp.xs)

        loginWindow.bodyContainer.clearChildren()
        loginWindow.bodyContainer.add(form).grow()
        loginWindow.footerContainer.pad(sp.none)
        refreshRememberVisuals()
    }

    private fun attemptLogin() {
        userInput.stopEditing()
        passInput.stopEditing()
        val u = userInput.currentText().trim()
        val p = passInput.currentText()
        if (u.isEmpty() || p.isEmpty()) {
            loginStatusLabel.setText("Introduce usuario y contraseña.")
            return
        }
        loginStatusLabel.setText("")
        toast.show("Sesión iniciada como $u")
        switchToStep(PreGameStep.SERVER_SELECT)
    }

    private fun refreshRememberVisuals() {
        rememberCheckImg.drawable = theme.icons.drawable(UiIcon.CHECKMARK, theme.tokens.colors.checkGreen)
        rememberCheckImg.isVisible = rememberMe
        rememberCheckBox.background = theme.settingControlDrawable(UiControlState.NORMAL, offState = !rememberMe)
    }

    private fun buildServerWindow() {
        val sp = theme.tokens.spacing
        serverWindow = DraggableWindow(
            windowId = "pregame-server",
            title = "SELECCIÓN DE SERVIDOR",
            theme = theme,
            router = router,
            draggable = false,
            closable = false,
        )

        val backBtn = UiButton(
            focusId = "server:back",
            text = "Volver",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            switchToStep(PreGameStep.LOGIN)
        }

        serverWindow.bodyContainer.clearChildren()
        serverWindow.bodyContainer.pad(sp.lg, sp.xl, sp.md, sp.xl)
        serverWindow.bodyContainer.add(serverTable).grow().top().row()
        serverWindow.bodyContainer.add(backBtn).width(78f).height(theme.tokens.sizes.buttonHeightDesktop - 2f).left().padTop(sp.sm)
        serverWindow.footerContainer.pad(sp.none)
        rebuildServerRows()
    }

    private fun rebuildServerRows() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        serverTable.clearChildren()
        serverLoginBtns.clear()
        serverTable.top().left()

        serverTable.add(ThemedLabel("Servidor", FontRole.CAPTION, theme) { it.textSecondary })
            .growX().left().padRight(sp.sm).padBottom(sp.sm)
        serverTable.add(ThemedLabel("Estado", FontRole.CAPTION, theme) { it.textSecondary })
            .width(114f).left().padRight(sp.sm).padBottom(sp.sm)
        serverTable.add(ThemedLabel("Acceso", FontRole.CAPTION, theme) { it.textSecondary })
            .width(76f).center().padBottom(sp.sm).row()

        servers.forEach { srv ->
            val btn = UiButton(
                focusId = "server:enter:${srv.id}",
                text = "ENTRAR",
                theme = theme,
                router = router,
                variant = UiButtonVariant.STANDARD,
                fontRole = FontRole.CAPTION,
            ) {
                toast.show("Conectado al servidor ${srv.nameEs}")
                switchToStep(PreGameStep.CHARACTER_SELECT)
            }
            btn.setEnabledState(srv.online)
            serverLoginBtns += btn

            serverTable.add(ThemedLabel(srv.nameEs, FontRole.UI_BODY, theme) {
                if (srv.online) it.textPrimary else it.textDisabled
            }).growX().left().padRight(sp.sm).padBottom(sp.sm)
            serverTable.add(ThemedLabel(srv.statusEs, FontRole.UI_BODY, theme) {
                if (srv.online) it.textPrimary else it.textMuted
            }).width(114f).left().padRight(sp.sm).padBottom(sp.sm)
            serverTable.add(btn).width(76f).height(sz.buttonHeightDesktop - 2f).padBottom(sp.sm).row()
        }
    }

    private fun buildCharacterWindow() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        charWindow = DraggableWindow(
            windowId = "pregame-chars",
            title = "Selección de personaje",
            theme = theme,
            router = router,
            draggable = false,
            closable = false,
        )

        newCharBtn = UiButton(
            focusId = "char:new",
            text = "NUEVO PERSONAJE",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            createNewCharacter()
        }

        deleteCharBtn = UiButton(
            focusId = "char:delete",
            text = "ELIMINAR PERSONAJE",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            confirmDeleteSelectedCharacter()
        }

        logoutCharBtn = UiButton(
            focusId = "char:logout",
            text = "CERRAR SESIÓN",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) {
            toast.show("Sesión cerrada")
            switchToStep(PreGameStep.LOGIN)
        }

        charWindow.bodyContainer.clearChildren()
        charWindow.bodyContainer.pad(sp.md)
        charWindow.bodyContainer.add(charCardsRow).growX().height(112f).padBottom(sp.sm).row()
        charWindow.bodyContainer.add(newCharBtn).growX().height(sz.buttonHeightDesktop).padBottom(sp.xs).row()
        charWindow.bodyContainer.add(deleteCharBtn).growX().height(sz.buttonHeightDesktop).padBottom(sp.xs).row()
        charWindow.bodyContainer.add(logoutCharBtn).growX().height(sz.buttonHeightDesktop)
        charWindow.footerContainer.pad(sp.none)
        rebuildCharacterCards()
    }

    private fun rebuildCharacterCards() {
        val sp = theme.tokens.spacing
        charCardsRow.clearChildren()
        charCardWidgets.clear()

        if (selectedCharacterIndex !in characterSlots.indices || characterSlots[selectedCharacterIndex] == null) {
            selectedCharacterIndex = characterSlots.indexOfFirst { it != null }
        }

        characterSlots.forEachIndexed { idx, slot ->
            val card = CharacterCardWidget(idx, slot)
            charCardWidgets += card
            val padR = if (idx == characterSlots.lastIndex) sp.none else sp.xs
            charCardsRow.add(card).grow().uniformX().minWidth(0f).padRight(padR)
        }

        val hasSelection = selectedCharacterIndex in characterSlots.indices && characterSlots[selectedCharacterIndex] != null
        deleteCharBtn.setEnabledState(hasSelection)
        val hasFreeSlot = characterSlots.any { it == null }
        newCharBtn.setEnabledState(hasFreeSlot || !hasSelection)
    }

    private fun createNewCharacter() {
        val emptyIdx = characterSlots.indexOfFirst { it == null }
        if (emptyIdx < 0) {
            toast.show("Máximo de 3 personajes alcanzado")
            return
        }
        val names = listOf("Bruno", "Aura", "Máximo")
        val sprites = listOf("brendan", "may", "steven")
        val starters = listOf(listOf("mudkip"), listOf("torchic"), listOf("treecko"))
        characterSlots[emptyIdx] = PreGameCharacterSlot(
            id = "char-new-$emptyIdx",
            name = names[emptyIdx % names.size],
            trainerSpriteKey = sprites[emptyIdx % sprites.size],
            partySpecies = starters[emptyIdx % starters.size],
        )
        selectedCharacterIndex = emptyIdx
        rebuildCharacterCards()
        toast.show("Personaje ${names[emptyIdx % names.size]} creado (datos de prueba)")
    }

    private fun confirmDeleteSelectedCharacter() {
        val slot = characterSlots.getOrNull(selectedCharacterIndex) ?: return
        val dlg = ProvisionalConfirmDialog(
            dialogId = "pregame-delete-char",
            title = "Eliminar personaje",
            message = "¿Seguro que deseas eliminar a ${slot.name}? El foco inicial está en Cancelar por seguridad.",
            confirmLabel = "Eliminar",
            cancelLabel = "Cancelar",
            isDestructive = true,
            theme = theme,
            router = router,
            isMobile = false,
            onConfirm = {
                characterSlots[selectedCharacterIndex] = null
                selectedCharacterIndex = characterSlots.indexOfFirst { it != null }
                rebuildCharacterCards()
                toast.show("Personaje ${slot.name} eliminado")
            },
            onCancel = { toast.show("Eliminación cancelada") },
        )
        uiStage.addActor(dlg)
        dlg.open()
    }

    private fun openSettings() {
        if (!router.overlayStack.contains(settingsOverlay.modalId)) {
            uiStage.addActor(settingsOverlay)
            settingsOverlay.open()
        }
    }

    private fun openExitConfirmation() {
        val dlg = ProvisionalConfirmDialog(
            dialogId = "pregame-exit-confirm",
            title = "Salir del juego",
            message = "¿Seguro que quieres cerrar el cliente? El foco inicial está en Cancelar por seguridad.",
            confirmLabel = "Salir",
            cancelLabel = "Cancelar",
            isDestructive = true,
            theme = theme,
            router = router,
            isMobile = false,
            onConfirm = { Gdx.app.exit() },
            onCancel = { toast.show("Salida cancelada") },
        )
        uiStage.addActor(dlg)
        dlg.open()
    }

    private fun layoutScreen() {
        val w = uiStage.width.coerceAtLeast(320f)
        val h = uiStage.height.coerceAtLeast(240f)
        lastStageW = w
        lastStageH = h

        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        // 1. Rayquaza emerald centerpiece behind Login & Server Select (crisp integer scale)
        val rayScale = if (h >= 900f) 8f else if (h >= 660f) 6f else 5f
        val raySize = 64f * rayScale
        rayquazaBackdrop.setSize(raySize, raySize)
        rayquazaBackdrop.setPosition((w - raySize) * 0.5f, (h - raySize) * 0.64f)

        // 2. Top-left loaded data
        loadedDataPanel.pack()
        loadedDataPanel.setPosition(sp.md, h - sp.sm - loadedDataPanel.height)

        // 3. Bottom-left announcements
        announcementsPanel.pack()
        announcementsPanel.setPosition(sp.md, sp.sm)

        // 4. Bottom-right utility button stack
        utilityButtonsPanel.pack()
        utilityButtonsPanel.setPosition(w - sp.md - utilityButtonsPanel.width, sp.sm)

        // 5. Center step windows & wordmark positioned directly above Login / Server window (8512, 8528)
        val loginW = sz.preGameLoginWidth.coerceAtMost(w - sp.xl * 2f)
        loginWindow.setSize(loginW, sz.preGameLoginHeight)
        loginWindow.setPosition((w - loginWindow.width) * 0.5f, (h - loginWindow.height) * 0.50f)

        val serverW = sz.preGameServerWidth.coerceAtMost(w - sp.xl * 2f)
        serverWindow.setSize(serverW, sz.preGameServerHeight)
        serverWindow.setPosition((w - serverWindow.width) * 0.5f, (h - serverWindow.height) * 0.48f)

        val activeAuthWin = if (currentStep == PreGameStep.SERVER_SELECT) serverWindow else loginWindow
        wordmarkContainer.pack()
        wordmarkContainer.setPosition(
            (w - wordmarkContainer.width) * 0.5f,
            (activeAuthWin.y + activeAuthWin.height + sp.lg).coerceAtMost(h - wordmarkContainer.height - sp.lg),
        )

        val charW = sz.preGameCharWidth.coerceAtMost(w - sp.xl * 2f)
        charWindow.setSize(charW, sz.preGameCharHeight)
        charWindow.setPosition((w - charWindow.width) * 0.5f, (h - charWindow.height) * 0.5f)

        if (settingsOverlay.isVisible) {
            settingsOverlay.updateResponsiveSize(centerOnStage = false)
        }

        toast.setPosition((w - toast.width) * 0.5f, h - toast.height - sp.lg)
    }

    private fun shadowedCaption(text: String, color: Color): Stack {
        val shadow = Label(text, theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.hudTextShadow))
        val fg = Label(text, theme.labelStyle(FontRole.CAPTION, color))
        return Stack().apply {
            add(Table().apply { padTop(1f).padLeft(1f); add(shadow) })
            add(Table().apply { add(fg) })
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        rayquazaBackdrop.drawable = theme.icons.trainerFrontDrawable("rayquaza")
        rayquazaBackdrop.color = Color(1f, 1f, 1f, 0.72f)
        buildLoadedDataHeader()
        buildWordmark()
        buildAnnouncements()
        buildUtilityButtons()
        loginWindow.applyTheme(theme)
        userInput.applyVisuals(theme)
        passInput.applyVisuals(theme)
        refreshRememberVisuals()
        loginBtn.applyTheme(theme)
        loginStatusLabel.style = theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.warningAmber)
        serverWindow.applyTheme(theme)
        rebuildServerRows()
        charWindow.applyTheme(theme)
        rebuildCharacterCards()
        newCharBtn.applyTheme(theme)
        deleteCharBtn.applyTheme(theme)
        logoutCharBtn.applyTheme(theme)
        toast.applyTheme(theme)
    }

    override fun dispose() {
        uiStage.dispose()
        shapeRenderer.dispose()
    }

    private inner class AnnouncementRow(
        title: String,
        private val onClick: () -> Unit,
    ) : Table() {
        private var hovered = false
        private var pressed = false
        private val lbl = Label(title, theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textPrimary)).apply {
            setAlignment(Align.left)
            setEllipsis(true)
        }

        init {
            val sp = theme.tokens.spacing
            pad(sp.none, sp.sm, sp.none, sp.sm)
            left()
            add(lbl).growX().minWidth(0f).left()
            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        hovered = true
                        refresh()
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        pressed = false
                        refresh()
                    }
                }

                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    pressed = true
                    refresh()
                    return true
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    val was = pressed
                    pressed = false
                    refresh()
                    if (was && x in 0f..width && y in 0f..height) onClick()
                }
            })
            refresh()
        }

        private fun refresh() {
            val st = when {
                pressed -> UiControlState.PRESSED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }
            background = theme.preGameAnnouncementDrawable(st)
        }
    }

    private inner class AuthInputField(
        override val fieldId: String,
        private val placeholder: String,
        initialText: String,
        private val masked: Boolean,
        private val onSubmit: () -> Unit,
    ) : Table(), TextInputTarget {

        private val buffer = StringBuilder(initialText)
        private var editing = false
        private var hovered = false
        private var previewFocused = false

        private val label = Label("", theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textPrimary)).apply {
            setAlignment(Align.left)
            setEllipsis(true)
        }

        init {
            val sp = theme.tokens.spacing
            pad(sp.none, sp.sm, sp.none, sp.sm)
            left()
            add(label).growX().minWidth(0f).left()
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
                    beginEditing()
                    return true
                }
            })
            applyVisuals(theme)
        }

        fun currentText(): String = buffer.toString()

        fun setTextProgrammatically(text: String) {
            buffer.setLength(0)
            buffer.append(text.take(36))
            applyVisuals(theme)
        }

        fun setPreviewFocused(focused: Boolean) {
            previewFocused = focused
            applyVisuals(theme)
        }

        fun beginEditing() {
            editing = true
            previewFocused = false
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
            if (buffer.length < 36 && !ch.isISOControl()) {
                buffer.append(ch)
                applyVisuals(theme)
            }
        }

        override fun onBackspace() {
            if (buffer.isNotEmpty()) {
                buffer.deleteCharAt(buffer.lastIndex)
                applyVisuals(theme)
            }
        }

        override fun onSubmit() {
            stopEditing()
            onSubmit.invoke()
        }

        override fun onCancelEdit() {
            editing = false
            platformBridge.setSoftKeyboardVisible(false)
            applyVisuals(theme)
        }

        fun applyVisuals(theme: ThemeEngine) {
            val st = when {
                editing || previewFocused -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }
            background = theme.bagSearchInputDrawable(st)
            val c = theme.tokens.colors
            val raw = if (masked) "#".repeat(buffer.length) else buffer.toString()
            val display = when {
                editing -> "$raw|"
                buffer.isEmpty() -> placeholder
                else -> raw
            }
            label.style = theme.labelStyle(FontRole.CAPTION, if (buffer.isEmpty() && !editing) c.textMuted else c.textPrimary)
            label.setText(display)
        }
    }

    private inner class CharacterCardWidget(
        private val index: Int,
        private val slot: PreGameCharacterSlot?,
    ) : Table(), Focusable {

        override val focusId: String = "char:slot:$index"
        override var isFocusableEnabled: Boolean = slot != null
        override var isFocusableVisible: Boolean = true

        private var hovered = false
        private var pressed = false
        private var focused = false
        private val stageTmp = Vector2()

        override val focusBounds: FocusRect
            get() = FocusBoundsHelper.compute(this, stageTmp)

        private val state: UiControlState
            get() = when {
                slot == null -> UiControlState.NORMAL
                pressed -> UiControlState.PRESSED
                selectedCharacterIndex == index || focused -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes
            pad(sp.sm, sp.sm, sp.sm, sp.sm)
            center()

            if (slot == null) {
                add(ThemedLabel("Ranura vacía", FontRole.CAPTION, theme) { it.textMuted }).center()
            } else {
                add(Label(slot.name, theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textPrimary)).apply {
                    setAlignment(Align.center)
                    setEllipsis(true)
                }).growX().minWidth(0f).padBottom(sp.xs).row()

                val content = Table()
                val spriteDrawable = theme.icons.trainerFrontDrawable(slot.trainerSpriteKey)
                if (spriteDrawable != null) {
                    content.add(Image(spriteDrawable).apply { setScaling(Scaling.fit) })
                        .size(sz.preGameCharSpriteSize, sz.preGameCharSpriteSize)
                        .padRight(sp.xs)
                }

                // 3x2 party preview grid (matching 8540)
                val partyGrid = Table()
                for (i in 0 until 6) {
                    val species = slot.partySpecies.getOrNull(i)
                    val cellImg = if (species != null) {
                        Image(theme.icons.pokemonDrawable(species)).apply { setScaling(Scaling.fit) }
                    } else {
                        Actor()
                    }
                    val cell = partyGrid.add(cellImg).size(sz.preGameCharMiniSize, sz.preGameCharMiniSize)
                    if (i % 3 == 2) cell.row() else cell.padRight(sp.xxs)
                }
                content.add(partyGrid).center()
                add(content).center()

                addListener(object : InputListener() {
                    override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1) {
                            hovered = true
                            refreshVisuals()
                        }
                    }

                    override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1) {
                            hovered = false
                            pressed = false
                            refreshVisuals()
                        }
                    }

                    override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                        pressed = true
                        refreshVisuals()
                        return true
                    }

                    override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                        val was = pressed
                        pressed = false
                        if (was && x in 0f..width && y in 0f..height) {
                            if (selectedCharacterIndex == index) {
                                onEnterWorld(slot)
                            } else {
                                selectedCharacterIndex = index
                                charCardWidgets.forEach { it.refreshVisuals() }
                                deleteCharBtn.setEnabledState(true)
                                toast.show("${slot.name} seleccionado — pulsa de nuevo o Enter para entrar")
                            }
                        } else {
                            refreshVisuals()
                        }
                    }
                })
            }
            refreshVisuals()
        }

        override fun onFocusChanged(focused: Boolean) {
            this.focused = focused
            if (focused && slot != null) {
                selectedCharacterIndex = index
                charCardWidgets.forEach { it.refreshVisuals() }
            } else {
                refreshVisuals()
            }
        }

        override fun onActivate() {
            if (slot != null) {
                onEnterWorld(slot)
            }
        }

        fun refreshVisuals() {
            background = theme.preGameCharCardDrawable(state, empty = slot == null)
        }
    }
}
