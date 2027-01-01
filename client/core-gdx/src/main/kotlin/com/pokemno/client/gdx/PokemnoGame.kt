package com.pokemno.client.gdx

import com.badlogic.gdx.ApplicationAdapter
import com.badlogic.gdx.Gdx
import com.badlogic.gdx.InputMultiplexer
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.PixmapIO
import com.badlogic.gdx.graphics.glutils.FrameBuffer
import com.pokemno.client.gdx.input.GdxInputAdapter
import com.pokemno.client.gdx.screens.BagPocket
import com.pokemno.client.gdx.screens.BattleMenuMode
import com.pokemno.client.gdx.screens.DockPopupKind
import com.pokemno.client.gdx.screens.OverworldHudScreen
import com.pokemno.client.gdx.screens.PokedexRegion
import com.pokemno.client.gdx.screens.PreGameCharacterSlot
import com.pokemno.client.gdx.screens.PreGameFlowScreen
import com.pokemno.client.gdx.screens.PreGameStep
import com.pokemno.client.gdx.screens.TrainerCardModel
import com.pokemno.client.gdx.showcase.DesignSystemGalleryScreen
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.viewport.DualViewportRig
import com.pokemno.client.gdx.viewport.RenderSafetyLoop
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.UiFeedbackEvent
import com.pokemno.client.platform.HapticKind
import com.pokemno.client.platform.PlatformBridge
import com.pokemno.client.settings.FileSettingsStorage
import com.pokemno.client.settings.SettingCategory
import com.pokemno.client.settings.SettingsStore
import java.nio.file.Path
import java.nio.file.Paths

/**
 * Main LibGDX entrypoint wiring PlatformBridge, SettingsStore, ThemeEngine,
 * DualViewportRig, InputRouter, GdxInputAdapter, and the active screen.
 */
class PokemnoGame(
    val platformBridge: PlatformBridge,
    private val initialScreen: String = "hud",
    private val captureDir: Path? = null,
    private val captureTag: String = "default",
    private val captureWidth: Int = 0,
    private val captureHeight: Int = 0,
    private val captureEmptyList: Boolean = false,
    private val captureCollapsedChat: Boolean = false,
    private val captureChatOpen: Boolean = false,
    private val capturePopup: String = "",
    private val captureLongText: Boolean = false,
    private val captureTooltip: String = "",
) : ApplicationAdapter() {

    private lateinit var settingsStore: SettingsStore
    private lateinit var themeEngine: ThemeEngine
    private lateinit var viewports: DualViewportRig
    private lateinit var inputRouter: InputRouter
    private lateinit var gdxInputAdapter: GdxInputAdapter

    private var hudScreen: OverworldHudScreen? = null
    private var preGameScreen: PreGameFlowScreen? = null
    private var galleryScreen: DesignSystemGalleryScreen? = null
    private var activeScreenMode: String = "hud"

    private val safetyLoop = RenderSafetyLoop()
    private var lastWindowFocused: Boolean = true
    private var lastUiScale: Float = 1.0f
    private var lastWorldZoom: Int = 0
    private var screenWidthPx: Int = 1280
    private var screenHeightPx: Int = 720
    private var framesRendered: Int = 0

    override fun create() {
        val storage = FileSettingsStorage(Paths.get(platformBridge.localStorageDir()))
        settingsStore = SettingsStore(storage)
        themeEngine = ThemeEngine()
        themeEngine.syncWith(settingsStore.current)

        viewports = DualViewportRig(platformBridge.deviceProfile)
        screenWidthPx = Gdx.graphics.width.coerceAtLeast(1)
        screenHeightPx = Gdx.graphics.height.coerceAtLeast(1)
        lastUiScale = settingsStore.current.device.uiScale
        lastWorldZoom = settingsStore.current.device.worldIntegerZoom
        viewports.resize(screenWidthPx, screenHeightPx, lastUiScale, lastWorldZoom)

        inputRouter = InputRouter(
            actionMap = settingsStore.current.account.actionMap,
            feedbackListener = { event -> dispatchUiFeedback(event) },
        )
        syncInputWithSettings()

        activeScreenMode = initialScreen
        val activeStage = when (initialScreen) {
            "gallery" -> {
                val g = DesignSystemGalleryScreen(
                    platformBridge = platformBridge,
                    settingsStore = settingsStore,
                    theme = themeEngine,
                    router = inputRouter,
                    viewports = viewports,
                )
                if (captureEmptyList) g.toggleEmptyListForTest(true)
                if (captureCollapsedChat) g.setChatExpandedForTest(false)
                galleryScreen = g
                g.uiStage
            }
            "login" -> {
                val p = ensurePreGameScreen()
                p.activateOverlay()
                p.uiStage
            }
            else -> {
                val h = ensureHudScreen()
                if (captureLongText) h.setLongTextAndChannelForQa()
                if (captureEmptyList) h.setEmptyStatesForQa()
                h.uiStage
            }
        }

        gdxInputAdapter = GdxInputAdapter(inputRouter)
        gdxInputAdapter.attachControllers()

        Gdx.input.inputProcessor = InputMultiplexer(gdxInputAdapter, activeStage)

        Gdx.app.log(
            TAG,
            "PokemnoGame ($initialScreen) ready on ${platformBridge.deviceProfile.platform} " +
                "(${platformBridge.deviceProfile.formFactor})",
        )
    }

    override fun resize(width: Int, height: Int) {
        screenWidthPx = width.coerceAtLeast(1)
        screenHeightPx = height.coerceAtLeast(1)
        viewports.resize(
            screenWidthPx,
            screenHeightPx,
            settingsStore.current.device.uiScale,
            settingsStore.current.device.worldIntegerZoom,
        )
    }

    override fun render() {
        safetyLoop.step(
            rawDeltaSeconds = Gdx.graphics.deltaTime,
            updateBlock = { dt -> updateFrame(dt) },
            renderBlock = { renderFrame() },
        )
    }

    private fun updateFrame(dt: Float) {
        val focusedNow = platformBridge.windowFocused.value
        if (lastWindowFocused && !focusedNow) {
            inputRouter.onWindowFocusLost()
        }
        lastWindowFocused = focusedNow

        settingsStore.tick(dt)
        val currentSettings = settingsStore.current

        syncInputWithSettings()

        if (currentSettings.device.uiScale != lastUiScale ||
            currentSettings.device.worldIntegerZoom != lastWorldZoom
        ) {
            lastUiScale = currentSettings.device.uiScale
            lastWorldZoom = currentSettings.device.worldIntegerZoom
            viewports.resize(screenWidthPx, screenHeightPx, lastUiScale, lastWorldZoom)
        }

        if (themeEngine.syncWith(currentSettings)) {
            when (activeScreenMode) {
                "login" -> preGameScreen?.onThemeReloaded()
                "gallery" -> galleryScreen?.onThemeReloaded()
                else -> hudScreen?.onThemeReloaded()
            }
        }

        inputRouter.update(dt)
        when (activeScreenMode) {
            "login" -> preGameScreen?.update(dt)
            "gallery" -> galleryScreen?.update(dt)
            else -> hudScreen?.update(dt)
        }
    }

    private fun ensurePreGameScreen(): PreGameFlowScreen {
        val existing = preGameScreen
        if (existing != null) return existing
        val created = PreGameFlowScreen(
            platformBridge = platformBridge,
            settingsStore = settingsStore,
            theme = themeEngine,
            router = inputRouter,
            viewports = viewports,
            initialStep = PreGameStep.LOGIN,
            onEnterWorld = { slot -> switchToOverworld(slot) },
        )
        preGameScreen = created
        return created
    }

    private fun ensureHudScreen(): OverworldHudScreen {
        val existing = hudScreen
        if (existing != null) return existing
        val created = OverworldHudScreen(
            platformBridge = platformBridge,
            settingsStore = settingsStore,
            theme = themeEngine,
            router = inputRouter,
            viewports = viewports,
            initialChatExpanded = captureChatOpen,
            onLogoutConfirmed = { switchToPreGameLogin() },
        )
        hudScreen = created
        return created
    }

    private fun switchToOverworld(slot: PreGameCharacterSlot) {
        val h = ensureHudScreen()
        activeScreenMode = "hud"
        h.activateWorldOverlay()
        h.setActiveCharacter(slot)
        Gdx.input.inputProcessor = InputMultiplexer(gdxInputAdapter, h.uiStage)
    }

    private fun switchToPreGameLogin() {
        val p = ensurePreGameScreen()
        activeScreenMode = "login"
        p.resetToLogin()
        p.activateOverlay()
        Gdx.input.inputProcessor = InputMultiplexer(gdxInputAdapter, p.uiStage)
    }

    private fun renderFrame() {
        val bg = themeEngine.tokens.colors.worldBackdrop
        Gdx.gl.glClearColor(bg.r, bg.g, bg.b, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)
        when (activeScreenMode) {
            "login" -> preGameScreen?.renderBackdropAndUi()
            "gallery" -> galleryScreen?.renderWorldAndUi()
            else -> hudScreen?.renderWorldAndUi()
        }

        if (captureDir != null) {
            framesRendered++
            if (framesRendered == 4) {
                val targetW = if (captureWidth > 0) captureWidth else Gdx.graphics.backBufferWidth
                val targetH = if (captureHeight > 0) captureHeight else Gdx.graphics.backBufferHeight
                val outFile = captureDir.resolve("${captureTag}_${targetW}x${targetH}.png")

                val fbo = FrameBuffer(Pixmap.Format.RGBA8888, targetW, targetH, false)
                fbo.begin()
                viewports.resize(targetW, targetH, settingsStore.current.device.uiScale, settingsStore.current.device.worldIntegerZoom)
                when (activeScreenMode) {
                    "login" -> preGameScreen?.update(0.016f)
                    "gallery" -> galleryScreen?.update(0.016f)
                    else -> hudScreen?.update(0.016f)
                }

                // Apply post-layout QA overlays if requested
                preGameScreen?.takeIf { activeScreenMode == "login" }?.let { p ->
                    when (capturePopup.lowercase()) {
                        "login-main" -> p.setupForQa(PreGameStep.LOGIN, focusPassword = true)
                        "server-select" -> p.setupForQa(PreGameStep.SERVER_SELECT)
                        "char-select" -> p.setupForQa(PreGameStep.CHARACTER_SELECT)
                        "char-empty" -> p.setupForQa(PreGameStep.CHARACTER_SELECT, emptyCharacters = true)
                        "login-compact" -> p.setupForQa(PreGameStep.LOGIN, longUsername = true, focusPassword = true)
                        "char-fhd" -> p.setupForQa(PreGameStep.CHARACTER_SELECT)
                    }
                    p.update(0.016f)
                }
                hudScreen?.takeIf { activeScreenMode == "hud" }?.let { h ->
                    when (capturePopup.lowercase()) {
                        "menu" -> h.openDockPopupForQa(DockPopupKind.MENU)
                        "community" -> h.openDockPopupForQa(DockPopupKind.COMMUNITY)
                        "pvp" -> h.openDockPopupForQa(DockPopupKind.PVP)
                        "esc-menu" -> h.openEscMenuForQa()
                        "esc-confirm" -> {
                            h.openEscMenuForQa()
                            h.openProvisionalExitConfirmForQa()
                        }
                        "party-hover" -> h.showPartyPopoverForQa(0, withActions = false)
                        "party-nature" -> h.showPartyPopoverForQa(1, withActions = false)
                        "party-status-largo" -> {
                            h.setPartyLongMoveAndStatusForQa()
                            h.showPartyPopoverForQa(2, withActions = false)
                        }
                        "party-actions" -> h.showPartyPopoverForQa(0, withActions = true)
                        "bag-items" -> h.openBagForQa(BagPocket.ITEMS, tooltipItemId = "escape_rope")
                        "bag-pokeballs" -> h.openBagForQa(BagPocket.POKE_BALLS, tooltipItemId = "poke_ball")
                        "bag-tm-menu" -> h.openBagForQa(BagPocket.TM_HM, contextMenuItemId = "hm_surf")
                        "bag-empty" -> h.openBagForQa(BagPocket.COSMETICS)
                        "bag-search-empty" -> h.openBagForQa(BagPocket.ITEMS, searchQuery = "ObjetoInexistente")
                        "bag-compact-largo" -> h.openBagForQa(BagPocket.TM_HM, longNames = true, tossConfirmItemId = "tm_ice_beam")
                        "bag-medicine" -> h.openBagForQa(BagPocket.MEDICINE, tooltipItemId = "potion")
                        "battle-main" -> h.openBattleForQa(BattleMenuMode.MAIN)
                        "battle-fight-tooltip" -> h.openBattleForQa(BattleMenuMode.FIGHT, inspectMoveIndex = 1)
                        "battle-bag" -> h.openBattleForQa(BattleMenuMode.BAG)
                        "battle-bag-empty" -> h.openBattleForQa(BattleMenuMode.BAG, emptyBagPocket = true)
                        "battle-pokemon" -> h.openBattleForQa(BattleMenuMode.POKEMON)
                        "battle-compact-largo" -> h.openBattleForQa(BattleMenuMode.FIGHT, longMoveAndStatus = true)
                        "battle-fhd-msg" -> h.openBattleForQa(BattleMenuMode.MESSAGE, messageOverride = "¡Entrenador saca a Blastoise!")
                        "settings-interface" -> h.openSettingsForQa(SettingCategory.INTERFACE_AND_TYPOGRAPHY, focusRowIndex = 0)
                        "settings-audio" -> h.openSettingsForQa(SettingCategory.AUDIO, focusRowIndex = 1)
                        "settings-controls" -> h.openSettingsForQa(SettingCategory.CONTROLS_AND_INPUT, focusRowIndex = 0)
                        "settings-compact-largo" -> h.openSettingsForQa(SettingCategory.DISPLAY_AND_PERFORMANCE, focusRowIndex = 0, longLabel = true)
                        "settings-fhd" -> h.openSettingsForQa(SettingCategory.GAMEPLAY_AND_BATTLE, focusRowIndex = 0)
                        "dialogue-pc" -> h.openDialogueForQa("pc")
                        "dialogue-npc" -> h.openDialogueForQa("npc")
                        "dialogue-compact-largo" -> h.openDialogueForQa("compact-largo")
                        "pc-main" -> h.openPcBoxForQa(boxIndex = 0)
                        "pc-tooltip" -> h.openPcBoxForQa(boxIndex = 0, showTooltipSlotIndex = 0)
                        "pc-empty" -> h.openPcBoxForQa(boxIndex = 1)
                        "pc-compact-largo" -> h.openPcBoxForQa(boxIndex = 0, longNameTest = true, openReleaseConfirm = true)
                        "pc-fhd-filter" -> h.openPcBoxForQa(boxIndex = 0, searchFilter = "Agua")
                        "pokedex-main" -> h.openPokedexForQa(hoverDexNumber = 1)
                        "pokedex-empty" -> h.openPokedexForQa(searchFilter = "Mewtwo")
                        "pokedex-compact-hoenn" -> h.openPokedexForQa(region = PokedexRegion.HOENN, routeOnly = true)
                        "pokedex-fhd" -> h.openPokedexForQa(hoverDexNumber = 9)
                        "trainer-main" -> h.openTrainerCardForQa()
                        "trainer-tooltip" -> h.openTrainerCardForQa(hoverBadgeIndex = 5)
                        "trainer-compact-largo" -> h.openTrainerCardForQa(
                            customModel = TrainerCardModel(
                                trainerName = "EntrenadorCampeonDeLaLigaDeHoennEsmeralda",
                                issuedDateEs = "01/01/27",
                                pokedexCount = 0,
                                moneyAmount = 3_000,
                                battlePoints = 0,
                                hoursPlayed = 1,
                                maxObedienceLevel = 20,
                                badges = TrainerCardModel.defaultHoennBadges(earnedCount = 0),
                            ),
                        )
                        "trainer-fhd" -> h.openTrainerCardForQa(hoverBadgeIndex = 0)
                    }
                    if (captureTooltip.isNotEmpty()) {
                        h.showSampleTooltipsForQa(captureTooltip.lowercase())
                    }
                    h.update(0.016f)
                }

                val clearBg = themeEngine.tokens.colors.worldBackdrop
                Gdx.gl.glClearColor(clearBg.r, clearBg.g, clearBg.b, 1f)
                Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)
                when (activeScreenMode) {
                    "login" -> preGameScreen?.renderBackdropAndUi()
                    "gallery" -> galleryScreen?.renderWorldAndUi()
                    else -> hudScreen?.renderWorldAndUi()
                }

                val pm = Pixmap.createFromFrameBuffer(0, 0, targetW, targetH)
                fbo.end()
                fbo.dispose()

                val flipped = Pixmap(pm.width, pm.height, pm.format)
                val pixels = pm.pixels
                val outPixels = flipped.pixels
                val rowBytes = pm.width * 4
                val row = ByteArray(rowBytes)
                for (y in 0 until pm.height) {
                    pixels.position((pm.height - 1 - y) * rowBytes)
                    pixels.get(row)
                    // Force opaque PNG alpha to match actual on-screen compositor output (prevents FBO alpha washout)
                    var aIdx = 3
                    while (aIdx < rowBytes) {
                        row[aIdx] = (-1).toByte()
                        aIdx += 4
                    }
                    outPixels.position(y * rowBytes)
                    outPixels.put(row)
                }
                outPixels.rewind()
                PixmapIO.writePNG(Gdx.files.absolute(outFile.toAbsolutePath().toString()), flipped)
                flipped.dispose()
                pm.dispose()
                Gdx.app.exit()
            }
        }
    }

    override fun pause() {
        inputRouter.onWindowFocusLost()
        settingsStore.flush()
    }

    override fun dispose() {
        settingsStore.flush()
        gdxInputAdapter.detachControllers()
        preGameScreen?.dispose()
        hudScreen?.dispose()
        galleryScreen?.dispose()
        themeEngine.dispose()
    }

    private fun syncInputWithSettings() {
        val acc = settingsStore.current.account
        inputRouter.actionMap = acc.actionMap
        inputRouter.stuckKeyGuard.runMode = acc.runInputMode
        inputRouter.keyRepeat.speed = acc.menuRepeatSpeed
    }

    private fun dispatchUiFeedback(event: UiFeedbackEvent) {
        if (!settingsStore.current.device.hapticsEnabled) return
        val haptic = when (event) {
            UiFeedbackEvent.FOCUS_MOVED -> HapticKind.FOCUS_MOVE
            UiFeedbackEvent.CONFIRMED -> HapticKind.CONFIRM
            UiFeedbackEvent.CANCELED -> HapticKind.CANCEL
            UiFeedbackEvent.BLOCKED_OR_ERROR -> HapticKind.ERROR
        }
        platformBridge.triggerHaptic(haptic)
    }

    companion object {
        private const val TAG = "PokemnoGame"
    }
}
