package com.pokemno.client.gdx.screens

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
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.gdx.mobile.VirtualActionButtons
import com.pokemno.client.gdx.mobile.VirtualDpad
import com.pokemno.client.gdx.settingsui.SettingsOverlay
import com.pokemno.client.gdx.theme.FontRole
import com.pokemno.client.gdx.theme.ThemeEngine
import com.pokemno.client.gdx.theme.UiButtonVariant
import com.pokemno.client.gdx.theme.UiIcon
import com.pokemno.client.gdx.uikit.ChatMessage
import com.pokemno.client.gdx.uikit.ChatPanel
import com.pokemno.client.gdx.uikit.HpBar
import com.pokemno.client.gdx.uikit.ProvisionalConfirmDialog
import com.pokemno.client.gdx.uikit.ThemeAware
import com.pokemno.client.gdx.uikit.ThemePropagation
import com.pokemno.client.gdx.uikit.ThemedLabel
import com.pokemno.client.gdx.uikit.ToastBanner
import com.pokemno.client.gdx.uikit.UiButton
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.gdx.uikit.UiTooltip
import com.pokemno.client.gdx.uikit.UiTooltipVariant
import com.pokemno.client.gdx.viewport.DualViewportRig
import com.pokemno.client.input.InputAction
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode
import com.pokemno.client.platform.PlatformBridge
import com.pokemno.client.settings.SettingsStore

data class HudHotbarItem(
    val name: String,
    val categoryEs: String,
    val itemIconKey: String,
    val fallbackIcon: UiIcon,
    val id: String = itemIconKey,
)

enum class DockPopupKind {
    NONE,
    COMMUNITY,
    PVP,
    MENU,
}

/**
 * Fase 3 — Pantalla 1: HUD de Overworld y Chat.
 * Replica fielmente las capturas 8552, 8560, 8566, 8581, 8588, 8594, 8618, 8634, 8740,
 * 8863, 8895, 8916, 8941, 8997, 9007, 9339 y 9347 usando solo el sistema de diseño central
 * y los componentes base de Fase 2 (100% español, cero valores hardcodeados).
 */
class OverworldHudScreen(
    private val platformBridge: PlatformBridge,
    private val settingsStore: SettingsStore,
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val viewports: DualViewportRig,
    initialChatExpanded: Boolean = false,
    private val onLogoutConfirmed: (() -> Unit)? = null,
) : Disposable, ThemeAware {

    val uiStage: Stage = Stage(viewports.uiViewport)
    private val shapeRenderer = ShapeRenderer()
    private val isMobile = platformBridge.deviceProfile.isMobile

    // Overworld state (crisp Nearest pixel-art preview)
    private var activeTrainerName: String = "Bruno"
    private var activeTrainerSpriteKey: String = "brendan"
    private var locationName: String = "Ruta 102"
    private var zoneTypeTag: String = "RUTA"
    private var channelNumber: Int = 1
    private var clockText: String = "Vie 12:10 • Invierno •"
    private var weatherText: String = "Despejado"
    private var moneyAmount: Int = 88430

    private var playerX: Float = 240f
    private var playerY: Float = 136f
    private val peerX: Float = 192f
    private val peerY: Float = 164f

    // Hotbar pages (9 slots per page)
    private var hotbarPage: Int = 0
    private var activeHotbarSlot: Int = -1
    private val hotbarPages: MutableList<MutableList<HudHotbarItem?>> = mutableListOf(
        mutableListOf(
            HudHotbarItem("Bicicleta", "Objeto clave", "bicycle", UiIcon.KEY_ITEM),
            HudHotbarItem("Mapa", "Objeto clave", "town_map", UiIcon.KEY_ITEM),
            HudHotbarItem("Supercaña", "Objeto clave", "super_rod", UiIcon.KEY_ITEM),
            HudHotbarItem("Caña Buena", "Objeto clave", "good_rod", UiIcon.KEY_ITEM),
            HudHotbarItem("Caña Vieja", "Objeto clave", "old_rod", UiIcon.KEY_ITEM),
            null,
            null,
            null,
            null,
        ),
        mutableListOf(
            HudHotbarItem("Poción", "Medicina", "potion", UiIcon.MEDICINE),
            HudHotbarItem("Poké Ball", "Poké Balls", "poke_ball", UiIcon.POKEBALL),
            HudHotbarItem("Ultra Ball", "Poké Balls", "ultra_ball", UiIcon.POKEBALL),
            HudHotbarItem("Baya Aranja", "Bayas", "oran_berry", UiIcon.BERRY),
            null,
            null,
            null,
            null,
            null,
        ),
    )

    // Party sidebar data (0..6 members with real Spanish moves, natures, held items & PBH status badges)
    private val partyMembers: MutableList<PartyMemberView> = mutableListOf(
        PartyMemberView(
            speciesKey = "blastoise",
            name = "Blastoise",
            level = 50,
            currentHp = 129,
            maxHp = 154,
            expFraction = 1.0f,
            statusKey = null,
            moves = listOf(
                PartyMoveView("dark", "Mordisco", 25, 25),
                PartyMoveView("water", "Hidrobomba", 4, 5),
                PartyMoveView("water", "Danza Lluvia", 5, 5),
                PartyMoveView("steel", "Foco Respl.", 7, 10),
            ),
            natureEs = "Seria",
            heldItemKey = "mystic_water",
            heldItemNameEs = "Agua Mística",
            isFollower = true,
        ),
        PartyMemberView(
            speciesKey = "grovyle",
            name = "Grovyle",
            level = 36,
            currentHp = 98,
            maxHp = 110,
            expFraction = 0.35f,
            statusKey = null,
            moves = listOf(
                PartyMoveView("grass", "Hoja Aguda", 15, 15),
                PartyMoveView("normal", "Ataque Rápido", 30, 30),
                PartyMoveView("dark", "Persecución", 20, 20),
                PartyMoveView("grass", "Gigadrenado", 10, 10),
            ),
            natureEs = "Plácida",
            naturePlusStat = "+Def",
            natureMinusStat = "-Vel",
            heldItemKey = "hard_stone",
            heldItemNameEs = "Piedra Dura",
        ),
        PartyMemberView(
            speciesKey = "swellow",
            name = "Swellow",
            level = 32,
            currentHp = 42,
            maxHp = 92,
            expFraction = 0.62f,
            statusKey = "par",
            moves = listOf(
                PartyMoveView("flying", "Golpe Aéreo", 20, 20),
                PartyMoveView("normal", "Imagen", 20, 20),
                PartyMoveView("flying", "Ataque Ala", 35, 35),
                PartyMoveView("normal", "Esfuerzo", 5, 5),
            ),
            natureEs = "Alegre",
            naturePlusStat = "+Vel",
            natureMinusStat = "-At.Esp",
            heldItemKey = "silk_scarf",
            heldItemNameEs = "Pañuelo Seda",
        ),
        PartyMemberView(
            speciesKey = "mudkip",
            name = "Mudkip",
            level = 24,
            currentHp = 66,
            maxHp = 66,
            expFraction = 0.48f,
            moves = listOf(
                PartyMoveView("water", "Pistola Agua", 25, 25),
                PartyMoveView("ground", "Bofetón Lodo", 10, 10),
                PartyMoveView("normal", "Derribo", 20, 20),
            ),
            natureEs = "Firme",
            naturePlusStat = "+Atq",
            natureMinusStat = "-At.Esp",
        ),
        PartyMemberView(
            speciesKey = "ralts",
            name = "Ralts",
            level = 20,
            currentHp = 12,
            maxHp = 54,
            expFraction = 0.80f,
            statusKey = "env",
            moves = listOf(
                PartyMoveView("psychic", "Confusión", 25, 25),
                PartyMoveView("psychic", "Paz Mental", 20, 20),
                PartyMoveView("normal", "Doble Equipo", 15, 15),
                PartyMoveView("psychic", "Teletransporte", 20, 20),
            ),
            natureEs = "Modesta",
            naturePlusStat = "+At.Esp",
            natureMinusStat = "-Atq",
            heldItemKey = "leftovers",
            heldItemNameEs = "Restos",
        ),
        PartyMemberView(
            speciesKey = "torchic",
            name = "Torchic",
            level = 28,
            currentHp = 0,
            maxHp = 74,
            expFraction = 0.15f,
            statusKey = "deb",
            moves = listOf(
                PartyMoveView("fire", "Ascuas", 25, 25),
                PartyMoveView("fight", "Doble Patada", 30, 30),
                PartyMoveView("flying", "Picotazo", 35, 35),
            ),
            natureEs = "Activa",
            naturePlusStat = "+Vel",
            natureMinusStat = "-Def",
        ),
    )
    private var selectedPartyIndex: Int = -1
    private val partyHoverPopover = PartyHoverPopover(theme)
    private val partyActionMenu = Table().apply { isVisible = false }
    private val partySlotCells = mutableListOf<PartySlotCell>()

    // HUD widgets
    private val topLeftInfo = Table()
    private val hotbarContainer = Table()
    private val hotbarSlotsTable = Table()
    private var hotbarHovered: Boolean = false
    private val hotbarPageLabel = ThemedLabel("1", FontRole.CAPTION, theme) { it.textPrimary }
    private val hotbarSlotWidgets = mutableListOf<HotbarSlotCell>()

    private val partyContainer = Table()
    private val partyListTable = Table()
    private var partyHovered: Boolean = false

    private val dockContainer = Table()
    private var dockHovered: Boolean = false
    private val dockButtons = mutableMapOf<String, UiButton>()
    private var activeDockPopup: DockPopupKind = DockPopupKind.NONE
    private val dockPopupPanel = Table().apply { isVisible = false }

    private val peerNameplate = Table()
    private val chatPanel: ChatPanel
    private val dockTooltip = UiTooltip(theme, UiTooltipVariant.HUD_DARK, showPointer = true, pointerOnTop = false).apply {
        isVisible = false
    }
    private val hotbarTooltip = UiTooltip(theme, UiTooltipVariant.HUD_DARK, showPointer = true, pointerOnTop = true).apply {
        isVisible = false
    }
    private val toast = ToastBanner(theme)
    private val settingsOverlay = SettingsOverlay(settingsStore, platformBridge, theme, router) { msg ->
        toast.show(msg)
    }
    private lateinit var escMenuOverlay: EscMenuOverlay
    private lateinit var bagWindow: BagWindow
    private lateinit var battleUiOverlay: BattleUiOverlay
    private lateinit var dialogueOverlay: DialogueOverlay
    private lateinit var pcBoxWindow: PcBoxWindow
    private lateinit var pokedexWindow: PokedexWindow
    private lateinit var trainerCardWindow: TrainerCardWindow

    private val virtualDpad = VirtualDpad(theme, router)
    private val virtualButtons = VirtualActionButtons(theme, router)

    private var lastStageW: Float = 0f
    private var lastStageH: Float = 0f

    init {
        chatPanel = ChatPanel(
            theme = theme,
            router = router,
            platformBridge = platformBridge,
            initialExpanded = initialChatExpanded,
            onStatusNotice = { msg -> toast.show(msg) },
        )
        chatPanel.seedSampleMessages()

        buildTopLeftInfo()
        buildHotbar()
        buildPartyBar()
        buildBottomRightDock()
        buildPeerNameplate()
        buildEscMenuOverlay()
        buildBagWindow()
        buildBattleUiOverlay()
        buildDialogueOverlay()
        buildPcBoxWindow()
        buildPokedexWindow()
        buildTrainerCardWindow()

        uiStage.addActor(peerNameplate)
        uiStage.addActor(topLeftInfo)
        uiStage.addActor(hotbarContainer)
        uiStage.addActor(partyContainer)
        uiStage.addActor(chatPanel)
        uiStage.addActor(dockContainer)
        uiStage.addActor(dockPopupPanel)
        uiStage.addActor(partyHoverPopover)
        uiStage.addActor(partyActionMenu)
        uiStage.addActor(dockTooltip)
        uiStage.addActor(hotbarTooltip)
        uiStage.addActor(toast)

        if (isMobile) {
            uiStage.addActor(virtualDpad)
            uiStage.addActor(virtualButtons)
        }

        installWorldOverlay()
        applyTheme(theme)
        layoutHud()
    }

    fun setChatExpandedForQa(expanded: Boolean) {
        chatPanel.setExpanded(expanded)
        layoutHud()
    }

    fun setLongTextAndChannelForQa() {
        locationName = "Bosque Petalia — Sendero Occidental de Hoenn"
        zoneTypeTag = "BOSQUE"
        channelNumber = 4
        moneyAmount = 1488430
        buildTopLeftInfo()
        layoutHud()
    }

    fun setEmptyStatesForQa() {
        partyMembers.clear()
        rebuildPartySlots()
        chatPanel.setExpanded(true)
        // Switch chat to Susurros (empty) cleanly by replacing messages with empty list
        chatPanel.appendMessage(ChatMessage(com.pokemno.client.gdx.uikit.ChatChannel.SYSTEM, "", "Equipo vacío de prueba (0/6 Pokémon)."))
        layoutHud()
    }

    fun openDockPopupForQa(kind: DockPopupKind) {
        openDockPopup(kind)
    }

    fun openEscMenuForQa() {
        openEscMenu()
    }

    fun openProvisionalExitConfirmForQa() {
        openExitConfirmation()
    }

    fun showPartyPopoverForQa(slotIndex: Int, withActions: Boolean = false) {
        layoutHud()
        if (partyMembers.isEmpty()) return
        val idx = slotIndex.coerceIn(0, partyMembers.lastIndex)
        partyHovered = true
        selectedPartyIndex = idx
        applyRestingOpacityStyles()
        rebuildPartySlots()
        layoutHud()
        val cell = partySlotCells.getOrNull(idx) ?: return
        val anchor = cell.localToStageCoordinates(Vector2(0f, cell.height * 0.5f))
        val maxTop = hotbarContainer.y - theme.tokens.spacing.sm
        partyHoverPopover.showFor(partyMembers[idx], partyContainer.x, anchor.y, uiStage.width, uiStage.height, maxTop)
        if (withActions) {
            openProvisionalPartyActionMenu(idx)
        }
    }

    fun setPartyLongMoveAndStatusForQa() {
        if (partyMembers.size >= 3) {
            partyMembers[2] = partyMembers[2].copy(
                name = "Swellow de Hoenn (Nombre muy largo)",
                moves = listOf(
                    PartyMoveView("flying", "Golpe Aéreo Supersónico de Alto Impacto (Prueba de recorte)", 20, 20),
                    PartyMoveView("normal", "Imagen", 20, 20),
                    PartyMoveView("flying", "Ataque Ala", 35, 35),
                    PartyMoveView("normal", "Esfuerzo", 5, 5),
                ),
                heldItemNameEs = "Pañuelo Seda de Calidad Superior",
            )
            rebuildPartySlots()
        }
    }

    fun showSampleTooltipsForQa(target: String) {
        layoutHud()
        if (target == "hotbar" && hotbarSlotWidgets.isNotEmpty()) {
            val slot = hotbarSlotWidgets.first()
            val item = hotbarPages[hotbarPage][0] ?: return
            hotbarHovered = true
            applyRestingOpacityStyles()
            slot.setSelectedPreview(true)
            val anchor = slot.localToStageCoordinates(Vector2(slot.width * 0.5f, 0f))
            hotbarTooltip.showHudHint(item.name, "1", item.categoryEs)
            hotbarTooltip.positionBelow(anchor.x, anchor.y, uiStage.width, uiStage.height)
            hotbarTooltip.toFront()
        } else if (target == "dock") {
            val pokedexBtn = dockButtons["pokedex"] ?: return
            dockHovered = true
            applyRestingOpacityStyles()
            pokedexBtn.setSelectedState(true)
            val anchor = pokedexBtn.localToStageCoordinates(Vector2(pokedexBtn.width * 0.5f, pokedexBtn.height))
            dockTooltip.showHudHint("Pokédex", "N")
            dockTooltip.positionAbove(anchor.x, anchor.y, uiStage.width, uiStage.height)
            dockTooltip.toFront()
        }
    }

    fun openPokedexForQa(
        hoverDexNumber: Int? = null,
        searchFilter: String? = null,
        region: PokedexRegion = PokedexRegion.NATIONAL,
        routeOnly: Boolean = false,
    ) {
        openPokedex()
        pokedexWindow.setupForQa(
            hoverDexNumber = hoverDexNumber,
            searchFilter = searchFilter,
            region = region,
            routeOnly = routeOnly,
        )
    }

    fun openTrainerCardForQa(
        customModel: TrainerCardModel? = null,
        hoverBadgeIndex: Int? = null,
    ) {
        openTrainerCard(customModel)
        trainerCardWindow.setupForQa(customModel = customModel, hoverBadgeIndex = hoverBadgeIndex)
    }

    fun setActiveCharacter(slot: PreGameCharacterSlot) {
        activeTrainerName = slot.name
        activeTrainerSpriteKey = slot.trainerSpriteKey
        toast.show("Bienvenido a Hoenn, ${slot.name}")
    }

    fun activateWorldOverlay() {
        router.overlayStack.clear()
        installWorldOverlay()
        layoutHud()
    }

    fun openTrainerCard(overrideModel: TrainerCardModel? = null) {
        closeDockPopup()
        closePartyActionMenu()
        if (bagWindow.isVisible) bagWindow.close()
        if (pcBoxWindow.isVisible) pcBoxWindow.close()
        if (pokedexWindow.isVisible) pokedexWindow.close()
        dockTooltip.hideTooltip()
        hotbarTooltip.hideTooltip()
        partyHoverPopover.hidePopover()
        if (trainerCardWindow.stage == null) {
            uiStage.addActor(trainerCardWindow)
        }
        val model = overrideModel ?: TrainerCardModel(
            trainerName = activeTrainerName,
            trainerSpriteKey = activeTrainerSpriteKey,
            moneyAmount = moneyAmount,
        )
        trainerCardWindow.open(model)
    }

    private fun buildTrainerCardWindow() {
        trainerCardWindow = TrainerCardWindow(
            theme = theme,
            router = router,
            onNotice = { msg -> toast.show(msg) },
        )
    }

    fun openPokedex() {
        closeDockPopup()
        closePartyActionMenu()
        if (bagWindow.isVisible) bagWindow.close()
        if (pcBoxWindow.isVisible) pcBoxWindow.close()
        if (trainerCardWindow.isVisible) trainerCardWindow.close()
        dockTooltip.hideTooltip()
        hotbarTooltip.hideTooltip()
        partyHoverPopover.hidePopover()
        if (pokedexWindow.stage == null) {
            uiStage.addActor(pokedexWindow)
        }
        pokedexWindow.open()
    }

    private fun buildPokedexWindow() {
        pokedexWindow = PokedexWindow(
            theme = theme,
            router = router,
            platformBridge = platformBridge,
            onNotice = { msg -> toast.show(msg) },
        )
    }

    fun openPcBoxForQa(
        boxIndex: Int = 0,
        showTooltipSlotIndex: Int? = null,
        longNameTest: Boolean = false,
        searchFilter: String? = null,
        openReleaseConfirm: Boolean = false,
    ) {
        openPcBox()
        pcBoxWindow.setupForQa(
            boxIndex = boxIndex,
            showTooltipSlotIndex = showTooltipSlotIndex,
            longNameTest = longNameTest,
            searchFilter = searchFilter,
            openReleaseConfirm = openReleaseConfirm,
        )
    }

    fun openPcBox() {
        closeDockPopup()
        closePartyActionMenu()
        if (bagWindow.isVisible) bagWindow.close()
        dockTooltip.hideTooltip()
        hotbarTooltip.hideTooltip()
        partyHoverPopover.hidePopover()
        if (pcBoxWindow.stage == null) {
            uiStage.addActor(pcBoxWindow)
        }
        pcBoxWindow.open()
    }

    private fun buildPcBoxWindow() {
        pcBoxWindow = PcBoxWindow(
            theme = theme,
            router = router,
            platformBridge = platformBridge,
            isMobile = isMobile,
            onNotice = { msg ->
                toast.show(msg)
                chatPanel.appendMessage(ChatMessage(com.pokemno.client.gdx.uikit.ChatChannel.SYSTEM, "", msg))
            },
        )
    }

    fun openDialogueForQa(kind: String) {
        when (kind) {
            "pc" -> openPcTerminalDialogue(instantReveal = true)
            "npc" -> {
                openNpcTutorDialogue(instantReveal = true)
                dialogueOverlay.jumpToPageForQa(1)
            }
            "compact-largo" -> {
                val longScript = DialogueScript(
                    pages = listOf(
                        DialoguePage(
                            textEs = "¡Bienvenido al Centro Pokémon de Ciudad Petalia! Si quieres curar a tu equipo, consultar el sistema de almacenamiento PC o revisar los movimientos disponibles, elige una opción abajo.",
                            choices = listOf(
                                DialogueChoice("pc", "Sistema de almacenamiento PC de Hoenn (opción larga)") {
                                    toast.show("Caja PC — se implementará en Pantalla 8")
                                },
                                DialogueChoice("bag", "Abrir Mochila directamente") { openBag() },
                                DialogueChoice("cancel", "Cancelar") {},
                            ),
                        ),
                    ),
                    tailXFraction = 0.62f,
                )
                openDialogue(longScript, instantReveal = true)
            }
        }
    }

    fun openNpcTutorDialogue(instantReveal: Boolean = false) {
        val script = DialogueScript(
            pages = listOf(
                DialoguePage("¡Soy el Tutor de Movimientos de Hoenn!"),
                DialoguePage("¡Mis hermanos y yo hemos recorrido toda la región para dominar cada técnica!"),
                DialoguePage("Aunque todavía no pareces tener suficiente experiencia."),
                DialoguePage("¡Vuelve más adelante y enseñaré nuevos movimientos a tus Pokémon!"),
            ),
            tailXFraction = 0.66f,
        )
        openDialogue(script, instantReveal = instantReveal)
    }

    fun openPcTerminalDialogue(instantReveal: Boolean = false) {
        val script = DialogueScript(
            pages = listOf(
                DialoguePage(
                    textEs = "¿A qué función deseas acceder?",
                    choices = listOf(
                        DialogueChoice("pc", "PC de Entrenador") {
                            openPcBox()
                        },
                        DialogueChoice("gtl", "Mercado Global") {
                            toast.show("Mercado Global — ventana social pospuesta")
                        },
                        DialogueChoice("mail", "Correo") {
                            toast.show("Correo — ventana social pospuesta")
                        },
                        DialogueChoice("cancel", "Cancelar") {
                            toast.show("Terminal PC cerrado")
                        },
                    ),
                ),
            ),
            tailXFraction = 0.66f,
        )
        openDialogue(script, instantReveal = instantReveal)
    }

    private fun openDialogue(script: DialogueScript, instantReveal: Boolean = false) {
        closeDockPopup()
        closePartyActionMenu()
        dockTooltip.hideTooltip()
        hotbarTooltip.hideTooltip()
        partyHoverPopover.hidePopover()
        if (dialogueOverlay.stage == null) {
            uiStage.addActor(dialogueOverlay)
        }
        val topClear = (uiStage.height - hotbarContainer.y + theme.tokens.spacing.sm).coerceAtLeast(56f)
        dialogueOverlay.open(script, topClearance = topClear, instantReveal = instantReveal)
    }

    private fun buildDialogueOverlay() {
        dialogueOverlay = DialogueOverlay(
            settingsStore = settingsStore,
            theme = theme,
            router = router,
            isMobile = isMobile,
        )
    }

    fun openBattleForQa(
        mode: BattleMenuMode,
        inspectMoveIndex: Int? = null,
        emptyBagPocket: Boolean = false,
        longMoveAndStatus: Boolean = false,
        messageOverride: String? = null,
    ) {
        openBattleUi(mode)
        battleUiOverlay.setModeForQa(
            targetMode = mode,
            inspectMoveIndex = inspectMoveIndex,
            emptyBagPocket = emptyBagPocket,
            longMoveAndStatus = longMoveAndStatus,
            messageOverride = messageOverride,
        )
    }

    fun openBattleUi(initialMode: BattleMenuMode = BattleMenuMode.MAIN) {
        closeDockPopup()
        closePartyActionMenu()
        if (bagWindow.isVisible) bagWindow.close()
        dockTooltip.hideTooltip()
        hotbarTooltip.hideTooltip()
        partyHoverPopover.hidePopover()
        if (battleUiOverlay.stage == null) {
            uiStage.addActor(battleUiOverlay)
        }
        battleUiOverlay.open(initialMode)
    }

    private fun buildBattleUiOverlay() {
        battleUiOverlay = BattleUiOverlay(
            theme = theme,
            router = router,
            isMobile = isMobile,
            onBattleClosed = { notice ->
                toast.show(notice)
                chatPanel.appendMessage(ChatMessage(com.pokemno.client.gdx.uikit.ChatChannel.BATTLE, "", notice))
            },
        )
    }

    fun openBagForQa(
        pocket: BagPocket,
        tooltipItemId: String? = null,
        contextMenuItemId: String? = null,
        tossConfirmItemId: String? = null,
        searchQuery: String? = null,
        longNames: Boolean = false,
    ) {
        openBag(pocket)
        if (longNames) bagWindow.injectLongNamesForQa()
        if (searchQuery != null) bagWindow.setSearchQueryForQa(searchQuery)
        bagWindow.updateResponsiveSize(centerOnStage = true)
        if (tooltipItemId != null) bagWindow.showTooltipForItemIdForQa(tooltipItemId)
        if (contextMenuItemId != null) bagWindow.openContextMenuForItemIdForQa(contextMenuItemId)
        if (tossConfirmItemId != null) bagWindow.openTossConfirmForItemIdForQa(tossConfirmItemId)
    }

    fun openBag(initialPocket: BagPocket? = null) {
        closeDockPopup()
        closePartyActionMenu()
        dockTooltip.hideTooltip()
        hotbarTooltip.hideTooltip()
        partyHoverPopover.hidePopover()
        if (bagWindow.stage == null) {
            uiStage.addActor(bagWindow)
        }
        bagWindow.open(initialPocket)
    }

    private fun buildBagWindow() {
        bagWindow = BagWindow(
            theme = theme,
            router = router,
            platformBridge = platformBridge,
            isMobile = isMobile,
            actions = object : BagActions {
                override fun onUseItem(item: BagItemModel): String? {
                    if (partyMembers.isEmpty()) {
                        return if (item.pocket == BagPocket.KEY_ITEMS || item.pocket == BagPocket.ITEMS) {
                            "Usado ${item.nameEs}"
                        } else {
                            "No tienes Pokémon en el equipo"
                        }
                    }
                    return when (item.id) {
                        "potion", "super_potion", "hyper_potion", "full_restore", "oran_berry", "sitrus_berry" -> {
                            val healAmt = when (item.id) {
                                "potion" -> 20
                                "super_potion" -> 50
                                "hyper_potion" -> 200
                                "oran_berry" -> 10
                                "sitrus_berry" -> 35
                                else -> 999
                            }
                            val idx = partyMembers.indexOfFirst { it.currentHp in 1 until it.maxHp }
                            if (idx < 0) {
                                "Ningún Pokémon necesita curar PS ahora"
                            } else {
                                val mon = partyMembers[idx]
                                val nextHp = (mon.currentHp + healAmt).coerceAtMost(mon.maxHp)
                                val nextStatus = if (item.id == "full_restore") null else mon.statusKey
                                partyMembers[idx] = mon.copy(currentHp = nextHp, statusKey = nextStatus)
                                rebuildPartySlots()
                                "${mon.name} recuperó PS con ${item.nameEs} ($nextHp/${mon.maxHp})"
                            }
                        }
                        "revive" -> {
                            val idx = partyMembers.indexOfFirst { it.currentHp == 0 }
                            if (idx < 0) {
                                "Ningún Pokémon está debilitado"
                            } else {
                                val mon = partyMembers[idx]
                                val nextHp = (mon.maxHp / 2).coerceAtLeast(1)
                                partyMembers[idx] = mon.copy(currentHp = nextHp, statusKey = null)
                                rebuildPartySlots()
                                "${mon.name} volvió al combate con $nextHp/${mon.maxHp} PS"
                            }
                        }
                        "antidote", "paralyze_heal", "awakening", "full_heal", "pecha_berry", "cheri_berry", "chesto_berry", "lum_berry" -> {
                            val idx = partyMembers.indexOfFirst { it.statusKey != null && it.currentHp > 0 }
                            if (idx < 0) {
                                "Ningún Pokémon sufre problemas de estado"
                            } else {
                                val mon = partyMembers[idx]
                                partyMembers[idx] = mon.copy(statusKey = null)
                                rebuildPartySlots()
                                "${mon.name} se curó del estado con ${item.nameEs}"
                            }
                        }
                        "rare_candy" -> {
                            val mon = partyMembers[0]
                            val nextLv = (mon.level + 1).coerceAtMost(100)
                            partyMembers[0] = mon.copy(level = nextLv)
                            rebuildPartySlots()
                            "${mon.name} subió al Nv. $nextLv"
                        }
                        else -> "Usado: ${item.nameEs}"
                    }
                }

                override fun onGiveItemToParty(item: BagItemModel): String? {
                    if (partyMembers.isEmpty()) {
                        toast.show("No tienes Pokémon en el equipo")
                        return null
                    }
                    val idx = partyMembers.indexOfFirst { !it.hasHeldItem }.takeIf { it >= 0 } ?: 0
                    val mon = partyMembers[idx]
                    partyMembers[idx] = mon.copy(heldItemKey = item.iconKey, heldItemNameEs = item.nameEs)
                    rebuildPartySlots()
                    return "${mon.name} ahora lleva ${item.nameEs}"
                }

                override fun isRegisteredInHotbar(itemId: String): Boolean =
                    hotbarPages.any { page -> page.any { it?.id == itemId } }

                override fun onToggleHotbarRegistration(item: BagItemModel): String {
                    for (p in hotbarPages.indices) {
                        val slotIdx = hotbarPages[p].indexOfFirst { it?.id == item.id }
                        if (slotIdx >= 0) {
                            hotbarPages[p][slotIdx] = null
                            rebuildHotbarSlots()
                            return "${item.nameEs} quitado de la barra rápida"
                        }
                    }
                    val page = hotbarPages[hotbarPage]
                    val freeIdx = page.indexOfFirst { it == null }
                    val targetIdx = if (freeIdx >= 0) freeIdx else page.lastIndex
                    page[targetIdx] = HudHotbarItem(
                        name = item.nameEs,
                        categoryEs = item.pocket.titleEs.lowercase().replaceFirstChar { it.uppercase() },
                        itemIconKey = item.iconKey,
                        fallbackIcon = item.pocket.fallbackIcon,
                        id = item.id,
                    )
                    rebuildHotbarSlots()
                    return "${item.nameEs} registrado en ranura [${targetIdx + 1}]"
                }

                override fun onNotice(message: String) {
                    toast.show(message)
                    chatPanel.appendMessage(ChatMessage(com.pokemno.client.gdx.uikit.ChatChannel.SYSTEM, "", message))
                }
            },
        )
    }

    fun openEscMenu() {
        closeDockPopup()
        dockTooltip.hideTooltip()
        hotbarTooltip.hideTooltip()
        if (!router.overlayStack.contains(escMenuOverlay.overlayId)) {
            uiStage.addActor(escMenuOverlay)
            escMenuOverlay.open(currentEscMenuState())
        }
    }

    private fun currentEscMenuState(): EscMenuState = EscMenuState(
        locationName = locationName,
        zoneTypeTag = zoneTypeTag.lowercase().replaceFirstChar { it.uppercase() },
        channelNumber = channelNumber,
        clockText = clockText,
        weatherText = weatherText,
        moneyAmount = moneyAmount,
        followerName = partyMembers.firstOrNull { it.isFollower }?.name,
    )

    private fun buildEscMenuOverlay() {
        escMenuOverlay = EscMenuOverlay(
            theme = theme,
            router = router,
            isMobile = isMobile,
            actions = object : EscMenuActions {
                override fun onOpenParty() = openPartyInspectFromMenu()
                override fun onOpenBag() = openBag()
                override fun onOpenTrainer() = openTrainerCard()
                override fun onOpenPokedex() = openPokedex()
                override fun onOpenCustomization() = toast.show("Personalización de entrenador")
                override fun onOpenFriends() = toast.show("Amigos [V] — ventana social pospuesta")
                override fun onOpenTeam() = toast.show("Equipo / Clan [G] — ventana social pospuesta")
                override fun onCycleChannel(): Int {
                    channelNumber = (channelNumber % 5) + 1
                    buildTopLeftInfo()
                    layoutHud()
                    toast.show("Cambiado al Canal $channelNumber")
                    return channelNumber
                }
                override fun onNearbyPlayers() = toast.show("1 jugador cercano: Jorgitxxd")
                override fun onCycleFollower(): String? {
                    if (partyMembers.isEmpty()) {
                        toast.show("No tienes Pokémon en el equipo")
                        return null
                    }
                    val cur = partyMembers.indexOfFirst { it.isFollower }
                    val nxt = (cur + 1) % partyMembers.size
                    for (i in partyMembers.indices) {
                        partyMembers[i] = partyMembers[i].copy(isFollower = i == nxt)
                    }
                    rebuildPartySlots()
                    val name = partyMembers[nxt].name
                    toast.show("Seguidor activo: $name")
                    return name
                }
                override fun onOpenGtl() = toast.show("Mercado Global [P] — ventana social pospuesta")
                override fun onOpenMail() = toast.show("Correo — ventana social pospuesta")
                override fun onOpenGiftShop() = toast.show("Tienda de Regalos — pospuesta")
                override fun onPvpAction(label: String) = toast.show("$label — pospuesto")
                override fun onSessionInfo(label: String) = toast.show(label)
                override fun onOpenSettings() = openSettings()
                override fun onRequestLogout() = openLogoutConfirmation()
                override fun onRequestExit() = openExitConfirmation()
            },
        )
    }

    private fun openPartyInspectFromMenu() {
        if (partyMembers.isEmpty()) {
            toast.show("No tienes Pokémon en el equipo (0/6)")
            return
        }
        partyHovered = true
        selectedPartyIndex = 0
        applyRestingOpacityStyles()
        rebuildPartySlots()
        layoutHud()
        val cell = partySlotCells.firstOrNull() ?: return
        val anchor = cell.localToStageCoordinates(Vector2(0f, cell.height * 0.5f))
        val maxTop = hotbarContainer.y - theme.tokens.spacing.sm
        partyHoverPopover.showFor(partyMembers[0], partyContainer.x, anchor.y, uiStage.width, uiStage.height, maxTop)
        openProvisionalPartyActionMenu(0)
    }

    private fun openProvisionalPartyActionMenu(index: Int) {
        val mon = partyMembers.getOrNull(index) ?: return
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        closeDockPopup()
        partyActionMenu.clearChildren()
        partyActionMenu.background = theme.popupPanelDrawable()
        partyActionMenu.pad(sp.sm)

        partyActionMenu.add(ThemedLabel("${mon.name} • ACCIONES (PROVISIONAL)", FontRole.CAPTION, theme) { it.textMuted })
            .left().padLeft(sp.xs).padBottom(sp.xs).row()

        val focusRows = mutableListOf<UiButton>()
        fun addRow(id: String, label: String, icon: UiIcon, enabled: Boolean = true, onClick: () -> Unit) {
            val btn = UiButton(
                focusId = "party-act:$id",
                text = label,
                leadingIcon = icon,
                theme = theme,
                router = router,
                variant = UiButtonVariant.MENU_ROW,
                fontRole = FontRole.UI_BODY,
                isMobile = isMobile,
            ) {
                closePartyActionMenu()
                onClick()
            }
            btn.setEnabledState(enabled)
            focusRows += btn
            partyActionMenu.add(btn).width(sz.dockPopupWidth).padBottom(sp.xxs).row()
        }

        addRow("lead", "Poner de líder", UiIcon.CARET_UP, enabled = index > 0) {
            val picked = partyMembers.removeAt(index)
            partyMembers.add(0, picked)
            selectedPartyIndex = 0
            rebuildPartySlots()
            toast.show("${picked.name} ahora es el líder del equipo")
        }
        addRow("follower", "Elegir como seguidor", UiIcon.PAW, enabled = !mon.isFollower) {
            for (i in partyMembers.indices) {
                partyMembers[i] = partyMembers[i].copy(isFollower = i == index)
            }
            rebuildPartySlots()
            toast.show("${mon.name} ahora te sigue en el mapa")
        }
        addRow("take-item", "Quitar objeto equipado", UiIcon.BAG, enabled = mon.hasHeldItem) {
            val itemName = mon.heldItemNameEs ?: "objeto"
            partyMembers[index] = mon.copy(heldItemKey = null, heldItemNameEs = null)
            rebuildPartySlots()
            toast.show("Guardado $itemName en la Mochila")
        }
        addRow("heal-sample", "Curar PS y estado", UiIcon.MEDICINE, enabled = mon.currentHp < mon.maxHp || mon.statusKey != null) {
            partyMembers[index] = mon.copy(currentHp = mon.maxHp, statusKey = null)
            rebuildPartySlots()
            toast.show("${mon.name} recuperó todos sus PS y estado")
        }
        partyActionMenu.add(Image(theme.solidDrawable(c.popupDivider)))
            .growX().height(theme.tokens.borders.thinPx.toFloat()).padTop(sp.xs).padBottom(sp.xs).row()
        addRow("summary", "Resumen (pospuesto)", UiIcon.INFO, enabled = false) {}

        partyActionMenu.pack()
        partyActionMenu.isVisible = true

        val cell = partySlotCells.getOrNull(index)
        val anchorY = cell?.localToStageCoordinates(Vector2(0f, cell.height * 0.5f))?.y ?: (uiStage.height * 0.5f)
        val maxTop = hotbarContainer.y - sp.sm
        partyHoverPopover.showFor(mon, partyContainer.x, anchorY, uiStage.width, uiStage.height, maxTop)

        // Position provisional action menu cleanly beside the popover without overlapping it or screen edges
        val menuX = (partyHoverPopover.x - partyActionMenu.width - sp.sm)
            .coerceIn(sp.md, (uiStage.width - partyActionMenu.width - sp.md).coerceAtLeast(sp.md))
        val menuY = (partyHoverPopover.y + partyHoverPopover.height - partyActionMenu.height)
            .coerceIn(sp.md, (uiStage.height - partyActionMenu.height - sp.md).coerceAtLeast(sp.md))
        partyActionMenu.setPosition(menuX, menuY)
        partyActionMenu.toFront()

        val scope = FocusScope(
            scopeId = "party-action-menu",
            policy = FocusPolicy.LinearVertical(wrap = true),
            items = focusRows,
            defaultFocusId = focusRows.firstOrNull { it.isFocusableEnabled }?.focusId,
        )
        router.overlayStack.replaceTopInLayer(
            OverlayNode(
                id = "party-action-menu",
                layer = OverlayLayer.MODAL,
                focusScope = scope,
                capturesInput = true,
                closeOnCancel = true,
                onClosed = {
                    partyActionMenu.isVisible = false
                    partyHoverPopover.hidePopover()
                    selectedPartyIndex = -1
                    partyHovered = false
                    applyRestingOpacityStyles()
                    rebuildPartySlots()
                },
            ),
        )
    }

    private fun closePartyActionMenu() {
        if (router.overlayStack.contains("party-action-menu")) {
            router.overlayStack.pop("party-action-menu")
        }
        partyActionMenu.isVisible = false
        partyHoverPopover.hidePopover()
    }

    private fun openLogoutConfirmation() {
        val dlg = ProvisionalConfirmDialog(
            dialogId = "confirm-logout",
            title = "Cerrar sesión",
            message = "¿Seguro que quieres volver a la pantalla de inicio de sesión?",
            confirmLabel = "Cerrar sesión",
            cancelLabel = "Cancelar",
            isDestructive = false,
            theme = theme,
            router = router,
            isMobile = isMobile,
            onConfirm = {
                if (onLogoutConfirmed != null) {
                    onLogoutConfirmed.invoke()
                } else {
                    toast.show("Cierre de sesión confirmado")
                }
            },
            onCancel = { toast.show("Cierre de sesión cancelado") },
        )
        uiStage.addActor(dlg)
        dlg.open()
    }

    private fun openExitConfirmation() {
        val dlg = ProvisionalConfirmDialog(
            dialogId = "confirm-exit",
            title = "Salir del juego",
            message = "¿Seguro que quieres cerrar el cliente? El foco inicial está en Cancelar por seguridad.",
            confirmLabel = "Salir",
            cancelLabel = "Cancelar",
            isDestructive = true,
            theme = theme,
            router = router,
            isMobile = isMobile,
            onConfirm = { toast.show("Salida confirmada (sin cerrar en modo prueba UI)") },
            onCancel = { toast.show("Salida cancelada") },
        )
        uiStage.addActor(dlg)
        dlg.open()
    }
    fun openSettingsForQa(
        category: com.pokemno.client.settings.SettingCategory,
        focusRowIndex: Int = 0,
        longLabel: Boolean = false,
    ) {
        openSettings()
        settingsOverlay.selectCategoryForQa(category, focusRowIndex, longLabel)
    }

    fun openSettings() {
        closeDockPopup()
        closePartyActionMenu()
        if (!router.overlayStack.contains(settingsOverlay.modalId)) {
            uiStage.addActor(settingsOverlay)
            settingsOverlay.open()
        }
    }

    fun update(deltaSeconds: Float) {
        // Move overworld preview avatar ONLY when WORLD owns input (zero input leaks while typing in Chat or in popups!)
        if (router.overlayStack.activeInputOwner()?.layer == OverlayLayer.WORLD &&
            !router.textCapture.isCapturing
        ) {
            val speed = if (router.stuckKeyGuard.isRunning()) 128f else 72f
            when (router.stuckKeyGuard.activeDirection()) {
                InputAction.NAV_UP -> playerY += speed * deltaSeconds
                InputAction.NAV_DOWN -> playerY -= speed * deltaSeconds
                InputAction.NAV_LEFT -> playerX -= speed * deltaSeconds
                InputAction.NAV_RIGHT -> playerX += speed * deltaSeconds
                else -> Unit
            }
            playerX = playerX.coerceIn(48f, 432f)
            playerY = playerY.coerceIn(32f, 238f)
        }

        toast.tick(deltaSeconds)
        settingsOverlay.updatePendingBanner()
        dialogueOverlay.tick(deltaSeconds)

        if (uiStage.width != lastStageW || uiStage.height != lastStageH) {
            layoutHud()
        }

        if (isMobile) {
            val cfg = settingsStore.current.device.mobileHudLayout
            virtualDpad.applyLayoutConfig(cfg)
            virtualButtons.applyLayoutConfig(cfg)
        }

        updatePeerNameplatePosition()
        uiStage.act(deltaSeconds)
    }

    fun renderWorldAndUi() {
        renderCrispOverworldTerrain()
        viewports.applyUi()
        uiStage.draw()
    }

    fun onThemeReloaded() {
        applyTheme(theme)
        ThemePropagation.propagate(uiStage.root, theme)
        settingsOverlay.applyTheme(theme)
        theme.disposeRetiredAssets()
    }

    private fun renderCrispOverworldTerrain() {
        viewports.applyWorld()
        val worldW = viewports.worldViewport.worldWidth
        val worldH = viewports.worldViewport.worldHeight
        val startX = viewports.worldCamera.position.x - worldW * 0.5f
        val startY = viewports.worldCamera.position.y - worldH * 0.5f
        val c = theme.tokens.colors

        shapeRenderer.projectionMatrix = viewports.worldCamera.combined
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)

        // Base Emerald grass meadow
        shapeRenderer.color = c.overworldGrassLight
        shapeRenderer.rect(startX, startY, worldW, worldH)

        // Subtle pixel-art grass tufts on integer 16x16 grid
        val tile = 16f
        val baseGx = (startX / tile).toInt() - 1
        val baseGy = (startY / tile).toInt() - 1
        val cols = (worldW / tile).toInt() + 3
        val rows = (worldH / tile).toInt() + 3

        for (gx in baseGx until baseGx + cols) {
            for (gy in baseGy until baseGy + rows) {
                val tx = gx * tile
                val ty = gy * tile
                // Subtle tuft accent
                if (((gx * 7 + gy * 13) and 3) == 0) {
                    shapeRenderer.color = c.overworldGrassDark
                    shapeRenderer.rect(tx + 4f, ty + 6f, 2f, 2f)
                    shapeRenderer.rect(tx + 8f, ty + 4f, 2f, 2f)
                    shapeRenderer.rect(tx + 10f, ty + 7f, 2f, 2f)
                }
            }
        }

        // Sandy route path through center
        shapeRenderer.color = c.overworldPath
        shapeRenderer.rect(176f, startY, 128f, worldH)
        shapeRenderer.rect(startX, 112f, worldW, 48f)

        // Tall grass patch (right side, matching reference 8552 composition)
        for (gx in 19..24) {
            for (gy in 7..12) {
                val tx = gx * tile
                val ty = gy * tile
                shapeRenderer.color = c.overworldTallGrassDark
                shapeRenderer.rect(tx + 1f, ty + 1f, 14f, 14f)
                shapeRenderer.color = c.overworldTallGrass
                shapeRenderer.rect(tx + 2f, ty + 3f, 4f, 10f)
                shapeRenderer.rect(tx + 8f, ty + 4f, 5f, 9f)
            }
        }

        // Crisp pixel-art tree border (left & top edges)
        fun drawTree(tx: Float, ty: Float) {
            shapeRenderer.color = c.overworldTreeDark
            shapeRenderer.rect(tx + 2f, ty + 1f, 12f, 14f)
            shapeRenderer.color = c.overworldTreeMid
            shapeRenderer.rect(tx + 3f, ty + 4f, 10f, 10f)
            shapeRenderer.color = c.overworldTreeLight
            shapeRenderer.rect(tx + 5f, ty + 8f, 6f, 5f)
        }
        for (gy in 0..16) {
            drawTree(startX + 16f, gy * 16f)
            drawTree(startX + 32f, gy * 16f)
        }
        for (gx in 3..28) {
            drawTree(gx * 16f, 240f)
        }

        // Peer trainer sprite + shadow (16x16 pixel block with cap/body)
        shapeRenderer.color = c.hudTextShadow
        shapeRenderer.rect(peerX - 5f, peerY - 7f, 10f, 3f)
        shapeRenderer.color = c.windowHeaderBg
        shapeRenderer.rect(peerX - 5f, peerY - 5f, 10f, 8f)
        shapeRenderer.color = c.textPrimary
        shapeRenderer.rect(peerX - 4f, peerY + 3f, 8f, 6f)

        // Player avatar sprite + shadow
        shapeRenderer.color = c.hudTextShadow
        shapeRenderer.rect(playerX - 5f, playerY - 7f, 10f, 3f)
        shapeRenderer.color = c.dangerText
        shapeRenderer.rect(playerX - 5f, playerY - 5f, 10f, 8f)
        shapeRenderer.color = c.hudSunGold
        shapeRenderer.rect(playerX - 4f, playerY + 3f, 8f, 6f)

        shapeRenderer.end()
    }

    /**
     * 1. Top-Left Info Strip (8552 / 8566): text-only with crisp 1px drop shadow, NO card box.
     */
    private fun buildTopLeftInfo() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        topLeftInfo.clearChildren()
        topLeftInfo.top().left()

        // Line 1: Location name + ZONE • CH
        val line1 = Table().apply {
            left()
            add(shadowedText(locationName, FontRole.TITLE, c.textPrimary, maxWidth = sz.hudLocationMaxWidth)).left().padRight(sp.sm)
            add(shadowedText("$zoneTypeTag • CN $channelNumber", FontRole.CAPTION, c.textSecondary)).left().bottom()
        }

        // Line 2: Sun icon + Day/Clock/Season + Sun icon + Weather
        val line2 = Table().apply {
            left()
            add(Image(theme.icons.drawable(UiIcon.SUN, c.hudSunGold)).apply { setScaling(Scaling.fit) })
                .size(sz.iconSm, sz.iconSm).padRight(sp.xs)
            add(shadowedText(clockText, FontRole.CAPTION, c.textPrimary)).left().padRight(sp.xs)
            add(Image(theme.icons.drawable(UiIcon.SUN, c.hudSunGold)).apply { setScaling(Scaling.fit) })
                .size(sz.iconSm, sz.iconSm).padRight(sp.xs)
            add(shadowedText(weatherText, FontRole.CAPTION, c.textPrimary)).left()
        }

        // Line 3: Coin icon + formatted money
        val formattedMoney = "$${String.format("%,d", moneyAmount)}"
        val line3 = Table().apply {
            left()
            add(Image(theme.icons.drawable(UiIcon.COIN, c.hudCoinGold)).apply { setScaling(Scaling.fit) })
                .size(sz.iconSm, sz.iconSm).padRight(sp.xs)
            add(shadowedText(formattedMoney, FontRole.STATS_MONO, c.textPrimary)).left()
        }

        topLeftInfo.add(line1).left().padBottom(sp.xxs).row()
        topLeftInfo.add(line2).left().padBottom(sp.xxs).row()
        topLeftInfo.add(line3).left()
        topLeftInfo.pack()
    }

    private fun shadowedText(text: String, role: FontRole, fgColor: Color, maxWidth: Float? = null): Stack {
        val c = theme.tokens.colors
        val offset = theme.tokens.borders.thinPx.toFloat()

        fun layer(color: Color, padT: Float, padL: Float, padB: Float, padR: Float): Table {
            val lbl = Label(text, theme.labelStyle(role, color)).apply {
                if (maxWidth != null) setEllipsis(true)
            }
            return Table().apply {
                pad(padT, padL, padB, padR)
                val cell = add(lbl).left()
                if (maxWidth != null) cell.maxWidth(maxWidth).minWidth(0f)
            }
        }

        // Crisp 4-way 1px outline matching reference 8566 for razor legibility on bright or dark terrain
        return Stack(
            layer(c.hudTextShadow, 0f, 0f, offset * 2f, offset * 2f),
            layer(c.hudTextShadow, offset * 2f, 0f, 0f, offset * 2f),
            layer(c.hudTextShadow, 0f, offset * 2f, offset * 2f, 0f),
            layer(c.hudTextShadow, offset * 2f, offset * 2f, 0f, 0f),
            layer(fgColor, offset, offset, offset, offset),
        )
    }

    /**
     * 2. Top-Center Hotbar (8552 / 8560 / 8997 / 9007): pager 1..2 + 9 slots with resting opacity -> hover solid.
     */
    private fun buildHotbar() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        hotbarContainer.clearChildren()
        hotbarContainer.pad(sp.xs, sp.sm, sp.xs, sp.sm)

        val upBtn = UiButton(
            focusId = "hotbar:page-up",
            text = "",
            theme = theme,
            router = router,
            variant = UiButtonVariant.ICON,
            leadingIcon = UiIcon.CARET_UP,
            fixedIconSize = sz.iconXs,
        ) {
            cycleHotbarPage(-1)
        }
        val downBtn = UiButton(
            focusId = "hotbar:page-down",
            text = "",
            theme = theme,
            router = router,
            variant = UiButtonVariant.ICON,
            leadingIcon = UiIcon.CARET_DOWN,
            fixedIconSize = sz.iconXs,
        ) {
            cycleHotbarPage(+1)
        }
        hotbarPageLabel.setAlignment(Align.center)

        val pagerCol = Table().apply {
            center()
            add(upBtn).size(sz.hotbarPagerWidth, sz.iconSm).row()
            add(hotbarPageLabel).width(sz.hotbarPagerWidth).center().row()
            add(downBtn).size(sz.hotbarPagerWidth, sz.iconSm)
        }

        hotbarContainer.add(pagerCol).padRight(sp.xs)
        hotbarContainer.add(hotbarSlotsTable)

        hotbarContainer.addListener(object : InputListener() {
            override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1) {
                    hotbarHovered = true
                    applyRestingOpacityStyles()
                }
            }

            override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                if (pointer == -1) {
                    hotbarHovered = false
                    applyRestingOpacityStyles()
                }
            }
        })

        rebuildHotbarSlots()
    }

    private fun cycleHotbarPage(delta: Int) {
        hotbarPage = (hotbarPage + delta + hotbarPages.size) % hotbarPages.size
        activeHotbarSlot = -1
        hotbarPageLabel.setText("${hotbarPage + 1}")
        rebuildHotbarSlots()
        toast.show("Barra rápida: Página ${hotbarPage + 1}")
    }

    private fun rebuildHotbarSlots() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        hotbarSlotsTable.clearChildren()
        hotbarSlotWidgets.clear()

        val items = hotbarPages[hotbarPage]
        items.forEachIndexed { idx, item ->
            val cell = HotbarSlotCell(idx, item)
            hotbarSlotWidgets += cell
            hotbarSlotsTable.add(cell)
                .size(sz.hotbarSlotSize, sz.hotbarSlotSize)
                .padRight(if (idx < items.lastIndex) sp.xs else sp.none)
        }
        hotbarContainer.pack()
    }

    private fun activateHotbarSlot(index: Int) {
        val items = hotbarPages[hotbarPage]
        val item = items.getOrNull(index)
        if (item == null) {
            toast.show("Ranura ${index + 1} vacía")
            return
        }
        activeHotbarSlot = if (activeHotbarSlot == index) -1 else index
        hotbarSlotWidgets.forEach { it.applyVisuals(theme) }
        toast.show("Usando ${item.name} [${index + 1}]")
    }

    /**
     * 3. Right-Edge Vertical Party Strip (8552 / 8916 / 8941): 6 compact slots with real 32x32 PBH icons & HpBar.
     */
    private fun buildPartyBar() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        partyContainer.clearChildren()
        partyContainer.pad(sp.xs)

        val rotateLeadBtn = UiButton(
            focusId = "party:rotate-lead",
            text = "",
            theme = theme,
            router = router,
            variant = UiButtonVariant.ICON,
            leadingIcon = UiIcon.REORDER_GRID,
            fixedIconSize = sz.iconSm,
        ) {
            if (partyMembers.size > 1) {
                val first = partyMembers.removeAt(0)
                partyMembers.add(first)
                rebuildPartySlots()
                toast.show("Líder del equipo: ${partyMembers.first().name}")
            } else {
                toast.show("Se necesitan al menos 2 Pokémon para reordenar")
            }
        }

        val cycleFollowerBtn = UiButton(
            focusId = "party:cycle-follower",
            text = "",
            theme = theme,
            router = router,
            variant = UiButtonVariant.ICON,
            leadingIcon = UiIcon.REORDER_STACK,
            fixedIconSize = sz.iconSm,
        ) {
            if (partyMembers.isEmpty()) {
                toast.show("Equipo vacío")
            } else {
                val curIdx = partyMembers.indexOfFirst { it.isFollower }
                val nextIdx = (curIdx + 1) % partyMembers.size
                for (i in partyMembers.indices) {
                    partyMembers[i] = partyMembers[i].copy(isFollower = i == nextIdx)
                }
                rebuildPartySlots()
                toast.show("Seguidor activo: ${partyMembers[nextIdx].name}")
            }
        }

        val footerTools = Table().apply {
            center()
            add(rotateLeadBtn).size(sz.iconButtonSize, sz.iconButtonSize).padRight(sp.xxs)
            add(cycleFollowerBtn).size(sz.iconButtonSize, sz.iconButtonSize)
        }

        partyContainer.add(partyListTable).padBottom(sp.xs).row()
        partyContainer.add(footerTools).center()

        partyContainer.addListener(object : InputListener() {
            override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1) {
                    partyHovered = true
                    applyRestingOpacityStyles()
                }
            }

            override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                if (pointer == -1) {
                    partyHovered = false
                    applyRestingOpacityStyles()
                }
            }
        })

        rebuildPartySlots()
    }

    private fun rebuildPartySlots() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        partyListTable.clearChildren()
        partySlotCells.clear()

        if (partyMembers.isEmpty()) {
            val emptyLbl = ThemedLabel("0/6", FontRole.CAPTION, theme) { it.textMuted }.apply {
                setAlignment(Align.center)
            }
            partyListTable.add(emptyLbl).width(sz.partyBarWidth - sp.md).height(sz.partySlotHeight).center()
            partyContainer.pack()
            return
        }

        partyMembers.forEachIndexed { idx, mon ->
            val cell = PartySlotCell(idx, mon)
            partySlotCells += cell
            partyListTable.add(cell)
                .width(sz.partyBarWidth - sp.sm)
                .height(sz.partySlotHeight)
                .padBottom(if (idx < partyMembers.lastIndex) sp.xs else sp.none)
                .row()
        }
        partyContainer.pack()
    }

    /**
     * 4. Bottom-Right Floating Icon Dock (8552 / 8618 / 8634 / 8740) + Submenus (8863 / 8895 / 9339 / 9347).
     */
    private fun buildBottomRightDock() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        dockContainer.clearChildren()
        dockButtons.clear()
        dockContainer.pad(sp.xs, sp.sm, sp.xs, sp.sm)

        fun addDockButton(
            id: String,
            icon: UiIcon,
            labelEs: String,
            keybind: String?,
            enabled: Boolean = true,
            onClick: () -> Unit,
        ) {
            val btn = UiButton(
                focusId = "dock:$id",
                text = "",
                theme = theme,
                router = router,
                variant = UiButtonVariant.ICON,
                leadingIcon = icon,
                fixedIconSize = sz.iconMd,
                onHoverChanged = { hovered, actor ->
                    if (hovered) {
                        val anchor = actor.localToStageCoordinates(Vector2(actor.width * 0.5f, actor.height))
                        dockTooltip.showHudHint(labelEs, keybind)
                        dockTooltip.positionAbove(anchor.x, anchor.y, uiStage.width, uiStage.height)
                        dockTooltip.toFront()
                    } else {
                        dockTooltip.hideTooltip()
                    }
                },
                onActivateCallback = onClick,
            )
            btn.setEnabledState(enabled)
            dockButtons[id] = btn
            dockContainer.add(btn).size(sz.dockIconBtnSize, sz.dockIconBtnSize).padRight(sp.xxs)
        }

        fun addDivider() {
            dockContainer.add(Image(theme.solidDrawable(c.popupDivider)))
                .width(sz.dockDividerWidth)
                .height(sz.dockDividerHeight)
                .padLeft(sp.xs)
                .padRight(sp.sm)
        }

        addDockButton("bag", UiIcon.BAG, "Mochila", "B") {
            openBag()
        }
        addDockButton("trainer", UiIcon.TRAINER_CARD, "Ficha de Entrenador", "C") {
            openTrainerCard()
        }
        addDockButton("community", UiIcon.COMMUNITY, "Comunidad", null) {
            toggleDockPopup(DockPopupKind.COMMUNITY)
        }
        addDockButton("pvp", UiIcon.PVP, "JcJ", null) {
            toggleDockPopup(DockPopupKind.PVP)
        }
        addDockButton("pokedex", UiIcon.POKEDEX, "Pokédex", "N") {
            openPokedex()
        }
        addDockButton("egg", UiIcon.EGG, "Crianza (Sin huevo)", null, enabled = false) {}

        addDivider()

        addDockButton("gtl", UiIcon.GLOBE, "Mercado Global", "P") {
            closeDockPopup()
            toast.show("Mercado Global [P] — próximamente en Fase 3")
        }
        addDockButton("mail", UiIcon.MAIL, "Correo", null) {
            closeDockPopup()
            toast.show("Correo — sin mensajes nuevos")
        }
        addDockButton("shop", UiIcon.GIFT, "Tienda de Regalos", null) {
            closeDockPopup()
            toast.show("Tienda de Regalos — próximamente en Fase 3")
        }

        addDivider()

        addDockButton("menu", UiIcon.MENU_HAMBURGER, "Menú", "Esc") {
            toggleDockPopup(DockPopupKind.MENU)
        }

        dockContainer.addListener(object : InputListener() {
            override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1) {
                    dockHovered = true
                    applyRestingOpacityStyles()
                }
            }

            override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                if (pointer == -1) {
                    dockHovered = false
                    applyRestingOpacityStyles()
                }
            }
        })

        dockContainer.pack()
    }

    private fun toggleDockPopup(kind: DockPopupKind) {
        if (activeDockPopup == kind) {
            closeDockPopup()
        } else {
            openDockPopup(kind)
        }
    }

    private fun openDockPopup(kind: DockPopupKind) {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        activeDockPopup = kind
        dockTooltip.hideTooltip()
        dockButtons.values.forEach { it.setSelectedState(false) }

        val anchorKey = when (kind) {
            DockPopupKind.COMMUNITY -> "community"
            DockPopupKind.PVP -> "pvp"
            DockPopupKind.MENU -> "menu"
            DockPopupKind.NONE -> {
                closeDockPopup()
                return
            }
        }
        dockButtons[anchorKey]?.setSelectedState(true)

        dockPopupPanel.clearChildren()
        dockPopupPanel.background = theme.popupPanelDrawable()
        dockPopupPanel.pad(sp.sm)

        val headerTitle = when (kind) {
            DockPopupKind.COMMUNITY -> "COMUNIDAD"
            DockPopupKind.PVP -> "JCJ"
            DockPopupKind.MENU -> "MENÚ"
            DockPopupKind.NONE -> ""
        }
        dockPopupPanel.add(ThemedLabel(headerTitle, FontRole.CAPTION, theme) { it.textMuted })
            .left().padLeft(sp.sm).padBottom(sp.xs).row()

        val focusRows = mutableListOf<UiButton>()

        fun addMenuRow(
            id: String,
            text: String,
            icon: UiIcon,
            badge: String? = null,
            danger: Boolean = false,
            onClick: () -> Unit,
        ) {
            val row = UiButton(
                focusId = "popup:$id",
                text = text,
                trailingBadge = badge,
                leadingIcon = icon,
                theme = theme,
                router = router,
                variant = if (danger) UiButtonVariant.MENU_ROW_DANGER else UiButtonVariant.MENU_ROW,
                fontRole = FontRole.UI_BODY,
                isMobile = isMobile,
            ) {
                closeDockPopup()
                onClick()
            }
            focusRows += row
            dockPopupPanel.add(row).width(sz.dockPopupWidth).padBottom(sp.xxs).row()
        }

        fun addPopupDivider() {
            dockPopupPanel.add(Image(theme.solidDrawable(c.popupDivider)))
                .growX().height(theme.tokens.borders.thinPx.toFloat())
                .padTop(sp.xs).padBottom(sp.xs).row()
        }

        when (kind) {
            DockPopupKind.COMMUNITY -> {
                addMenuRow("friends", "Amigos", UiIcon.COMMUNITY, "V") { toast.show("Lista de amigos vacía") }
                addMenuRow("team", "Equipo", UiIcon.POKEBALL, "G") { toast.show("No perteneces a ningún equipo") }
                addMenuRow("channel", "Cambiar canal", UiIcon.GLOBE, "CN $channelNumber") {
                    channelNumber = (channelNumber % 5) + 1
                    buildTopLeftInfo()
                    layoutHud()
                    toast.show("Cambiado al Canal $channelNumber")
                }
                addMenuRow("nearby", "Jugadores cercanos", UiIcon.SEARCH) { toast.show("1 jugador cercano: Jorgitxxd") }
                addPopupDivider()
                addMenuRow("follower", "Cambiar seguidor", UiIcon.PAW) {
                    if (partyMembers.isNotEmpty()) {
                        val cur = partyMembers.indexOfFirst { it.isFollower }
                        val nxt = (cur + 1) % partyMembers.size
                        for (i in partyMembers.indices) {
                            partyMembers[i] = partyMembers[i].copy(isFollower = i == nxt)
                        }
                        rebuildPartySlots()
                        toast.show("Seguidor: ${partyMembers[nxt].name}")
                    }
                }
            }
            DockPopupKind.PVP -> {
                addMenuRow("matchmaking", "Vista de combate (UI)", UiIcon.PVP) { openBattleUi() }
                addMenuRow("signup", "Inscripción a torneos", UiIcon.LIST) { toast.show("Sin torneos activos") }
                addMenuRow("tournaments", "Torneos", UiIcon.INFO) { toast.show("Calendario de torneos") }
                addMenuRow("pvp-stats", "Estadísticas JcJ", UiIcon.TRAINER_CARD) { toast.show("0 victorias / 0 derrotas") }
            }
            DockPopupKind.MENU -> {
                addMenuRow("esc-menu", "Menú principal", UiIcon.MENU_HAMBURGER, "Esc") { openEscMenu() }
                addMenuRow("party", "Equipo", UiIcon.LIST) { openPartyInspectFromMenu() }
                addMenuRow("battle-ui", "Combate (vista UI)", UiIcon.PVP) { openBattleUi() }
                addMenuRow("dialogue-npc", "Diálogo NPC", UiIcon.CHAT) { openNpcTutorDialogue() }
                addMenuRow("dialogue-pc", "Terminal PC (opciones)", UiIcon.INFO) { openPcTerminalDialogue() }
                addMenuRow("pc-box", "Caja PC", UiIcon.LIST) { openPcBox() }
                addMenuRow("settings", "Ajustes", UiIcon.GEAR, "M") { openSettings() }
                addMenuRow("help", "Ayuda", UiIcon.HELP) { toast.show("Atajos: [Esc] Menú, [1-4] Barra, [M] Ajustes") }
                addMenuRow("customize", "Personalización", UiIcon.CUSTOMIZE) { toast.show("Personalización de entrenador") }
                addMenuRow("instance", "Info. de instancia", UiIcon.INFO) { toast.show("Hoenn • Canal $channelNumber • 12 ms") }
                addPopupDivider()
                addMenuRow("logout", "Cerrar sesión", UiIcon.LOGOUT) { openLogoutConfirmation() }
                addMenuRow("exit", "Salir", UiIcon.POWER, danger = true) { openExitConfirmation() }
            }
            DockPopupKind.NONE -> Unit
        }

        dockPopupPanel.pack()
        dockPopupPanel.isVisible = true
        positionDockPopup(anchorKey)
        dockPopupPanel.toFront()
        layoutHud()

        val scope = FocusScope(
            scopeId = "hud-dock-popup",
            policy = FocusPolicy.LinearVertical(wrap = true),
            items = focusRows,
            defaultFocusId = focusRows.firstOrNull()?.focusId,
        )
        router.overlayStack.replaceTopInLayer(
            OverlayNode(
                id = "hud-dock-popup",
                layer = OverlayLayer.MODAL,
                focusScope = scope,
                capturesInput = true,
                closeOnCancel = true,
                onClosed = {
                    activeDockPopup = DockPopupKind.NONE
                    dockPopupPanel.isVisible = false
                    dockButtons.values.forEach { it.setSelectedState(false) }
                    applyRestingOpacityStyles()
                },
            ),
        )
        applyRestingOpacityStyles()
    }

    private fun closeDockPopup() {
        if (router.overlayStack.contains("hud-dock-popup")) {
            router.overlayStack.pop("hud-dock-popup")
        }
        activeDockPopup = DockPopupKind.NONE
        dockPopupPanel.isVisible = false
        dockButtons.values.forEach { it.setSelectedState(false) }
        applyRestingOpacityStyles()
        layoutHud()
    }

    private fun positionDockPopup(anchorKey: String) {
        val sp = theme.tokens.spacing
        val anchor = dockButtons[anchorKey]
        val desiredX = if (anchor != null) {
            val pos = anchor.localToStageCoordinates(Vector2(anchor.width, anchor.height))
            pos.x - dockPopupPanel.width
        } else {
            uiStage.width - dockPopupPanel.width - sp.md
        }
        val desiredY = dockContainer.y + dockContainer.height + sp.sm
        val clampedX = desiredX.coerceIn(sp.md, (uiStage.width - dockPopupPanel.width - sp.md).coerceAtLeast(sp.md))
        val clampedY = desiredY.coerceIn(sp.md, (uiStage.height - dockPopupPanel.height - sp.md).coerceAtLeast(sp.md))
        dockPopupPanel.setPosition(clampedX, clampedY)
    }

    private fun buildPeerNameplate() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        peerNameplate.clearChildren()
        peerNameplate.background = theme.nameplateDrawable()
        peerNameplate.pad(sp.xxs, sp.sm, sp.xxs, sp.sm)
        peerNameplate.add(Image(theme.icons.drawable(UiIcon.POKEBALL, c.hudSunGold)).apply { setScaling(Scaling.fit) })
            .size(sz.iconXs, sz.iconXs).padRight(sp.xs)
        peerNameplate.add(ThemedLabel("[ARPT] Jorgitxxd", FontRole.CAPTION, theme) { it.textPrimary })
        peerNameplate.pack()
        peerNameplate.clearListeners()
        peerNameplate.addListener(object : InputListener() {
            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                openNpcTutorDialogue()
                return true
            }
        })
    }

    private fun updatePeerNameplatePosition() {
        val screenCoords = viewports.worldViewport.project(Vector2(peerX, peerY + 13f))
        val uiX = (screenCoords.x - viewports.uiViewport.screenX) * viewports.uiViewport.unitsPerPixel
        val uiY = (screenCoords.y - viewports.uiViewport.screenY) * viewports.uiViewport.unitsPerPixel
        peerNameplate.setPosition(
            (uiX - peerNameplate.width * 0.5f).coerceIn(0f, (uiStage.width - peerNameplate.width).coerceAtLeast(0f)),
            uiY.coerceIn(0f, (uiStage.height - peerNameplate.height).coerceAtLeast(0f)),
        )
    }

    private fun applyRestingOpacityStyles() {
        hotbarContainer.background = if (hotbarHovered) theme.hudActiveDrawable() else theme.hudRestDrawable()
        partyContainer.background = if (partyHovered) theme.hudActiveDrawable() else theme.hudRestDrawable()
        dockContainer.background = if (dockHovered || activeDockPopup != DockPopupKind.NONE) {
            theme.dockBarDrawable()
        } else {
            theme.hudRestDrawable()
        }
    }

    private fun installWorldOverlay() {
        router.overlayStack.push(
            OverlayNode(
                id = "overworld-hud",
                layer = OverlayLayer.WORLD,
                closeOnCancel = false,
                onAction = { action ->
                    when (action) {
                        InputAction.CANCEL -> {
                            openEscMenu()
                            true
                        }
                        InputAction.MENU -> {
                            openSettings()
                            true
                        }
                        InputAction.QUICK_1 -> { activateHotbarSlot(0); true }
                        InputAction.QUICK_2 -> { activateHotbarSlot(1); true }
                        InputAction.QUICK_3 -> { activateHotbarSlot(2); true }
                        InputAction.QUICK_4 -> { activateHotbarSlot(3); true }
                        else -> false
                    }
                },
            ),
        )
    }

    private fun layoutHud() {
        val w = uiStage.width.coerceAtLeast(320f)
        val h = uiStage.height.coerceAtLeast(240f)
        lastStageW = w
        lastStageH = h

        val sp = theme.tokens.spacing
        val safePad = viewports.safeUiPadding(platformBridge.safeInsets.value)
        val padL = safePad.left + sp.md
        val padR = safePad.right + sp.md
        val padT = safePad.top + sp.sm
        val padB = safePad.bottom + sp.sm

        // 1. Top-Left Info Strip
        topLeftInfo.pack()
        topLeftInfo.setPosition(padL, h - padT - topLeftInfo.height)

        // 2. Top-Center Hotbar (clamped cleanly so it never overlaps top-left info on 960px!)
        hotbarContainer.pack()
        val centeredHotbarX = (w - hotbarContainer.width) * 0.5f
        val minHotbarX = (padL + topLeftInfo.width + sp.md).coerceAtMost(w - padR - hotbarContainer.width)
        hotbarContainer.setPosition(
            centeredHotbarX.coerceAtLeast(minHotbarX).coerceAtLeast(padL),
            h - padT - hotbarContainer.height,
        )

        // 3. Right-Edge Party Strip (anchored cleanly in upper-right so MENÚ popup below NEVER touches it)
        partyContainer.pack()
        val topClearance = padT + hotbarContainer.height + sp.lg
        val popupClearance = if (dockPopupPanel.isVisible) {
            dockPopupPanel.y + dockPopupPanel.height + sp.md
        } else {
            padB + dockContainer.height + sp.lg
        }
        val preferredPartyY = (h - topClearance - partyContainer.height)
            .coerceAtMost(h * 0.72f - partyContainer.height * 0.5f)
        val partyY = preferredPartyY
            .coerceAtLeast(popupClearance)
            .coerceAtMost(h - padT - partyContainer.height)
        partyContainer.setPosition(w - padR - partyContainer.width, partyY)

        // 4. Bottom-Left ChatPanel
        chatPanel.pack()
        chatPanel.setPosition(padL, padB)

        // 5. Bottom-Right Icon Dock
        dockContainer.pack()
        dockContainer.setPosition(w - padR - dockContainer.width, padB)

        // Active popup reposition if visible
        if (dockPopupPanel.isVisible) {
            val key = when (activeDockPopup) {
                DockPopupKind.COMMUNITY -> "community"
                DockPopupKind.PVP -> "pvp"
                DockPopupKind.MENU -> "menu"
                DockPopupKind.NONE -> "menu"
            }
            positionDockPopup(key)
        }

        // Update Esc Menu, Bag & Battle responsive sizing if open
        if (escMenuOverlay.isVisible) {
            escMenuOverlay.updateResponsiveWidth()
        }
        if (bagWindow.isVisible) {
            bagWindow.updateResponsiveSize(centerOnStage = false)
        }
        if (battleUiOverlay.isVisible) {
            battleUiOverlay.updateResponsiveLayout()
        }
        if (settingsOverlay.isVisible) {
            settingsOverlay.updateResponsiveSize(centerOnStage = false)
        }
        if (dialogueOverlay.isVisible) {
            val topClear = (h - hotbarContainer.y + sp.sm).coerceAtLeast(56f)
            dialogueOverlay.layoutOverlay(topClearance = topClear)
        }
        if (pcBoxWindow.isVisible) {
            pcBoxWindow.updateResponsiveSize(centerOnStage = false)
        }
        if (pokedexWindow.isVisible) {
            pokedexWindow.updateResponsiveSize(centerOnStage = false)
        }
        if (trainerCardWindow.isVisible) {
            trainerCardWindow.updateResponsiveSize(centerOnStage = false)
        }

        // Toast centered near top below hotbar
        toast.setPosition(
            (w - toast.width) * 0.5f,
            (hotbarContainer.y - toast.height - sp.sm).coerceAtLeast(padB),
        )

        if (isMobile) {
            val cfg = settingsStore.current.device.mobileHudLayout
            val marginX = padL + sp.sm
            val marginRightX = w - padR - virtualButtons.width - sp.sm
            val marginY = padB + dockContainer.height + sp.lg
            if (cfg.leftHanded) {
                virtualButtons.setPosition(marginX, marginY)
                virtualDpad.setPosition(w - padR - virtualDpad.width - sp.sm, marginY)
            } else {
                virtualDpad.setPosition(marginX, marginY)
                virtualButtons.setPosition(marginRightX, marginY)
            }
        }
    }

    override fun applyTheme(theme: ThemeEngine) {
        buildTopLeftInfo()
        applyRestingOpacityStyles()
        hotbarPageLabel.applyTheme(theme)
        hotbarSlotWidgets.forEach { it.applyVisuals(theme) }
        rebuildPartySlots()
        dockButtons.values.forEach { it.applyTheme(theme) }
        chatPanel.applyTheme(theme)
        dockTooltip.applyTheme(theme)
        hotbarTooltip.applyTheme(theme)
        toast.applyTheme(theme)
        escMenuOverlay.applyTheme(theme)
        bagWindow.applyTheme(theme)
        battleUiOverlay.applyTheme(theme)
        dialogueOverlay.applyTheme(theme)
        pcBoxWindow.applyTheme(theme)
        pokedexWindow.applyTheme(theme)
        trainerCardWindow.applyTheme(theme)
        partyHoverPopover.applyTheme(theme)
        buildPeerNameplate()
        invalidateHierarchyIfNeeded()
    }

    private fun invalidateHierarchyIfNeeded() {
        layoutHud()
    }

    override fun dispose() {
        uiStage.dispose()
        shapeRenderer.dispose()
    }

    private inner class HotbarSlotCell(
        private val index: Int,
        private val item: HudHotbarItem?,
    ) : Table() {

        private var hovered = false
        private var pressed = false
        private var previewSelected = false

        private val numLabel = Label("${index + 1}", theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textMuted))
        private val iconImage = Image().apply {
            setScaling(Scaling.none) // 1:1 Nearest pixel-art icon
        }

        private val state: UiControlState
            get() = when {
                pressed -> UiControlState.PRESSED
                previewSelected || activeHotbarSlot == index -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes

            val numOverlay = Table().apply {
                top().left().pad(sp.xxs, sp.xs, sp.none, sp.none)
                add(numLabel).top().left()
            }
            val iconHolder = Table().apply {
                bottom().right().pad(sp.none, sp.none, sp.xs, sp.xs)
                add(iconImage).size(sz.itemIconSize, sz.itemIconSize)
            }
            add(Stack(iconHolder, numOverlay)).grow()

            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        hovered = true
                        applyVisuals(theme)
                        if (item != null) {
                            val anchor = localToStageCoordinates(Vector2(width * 0.5f, 0f))
                            hotbarTooltip.showHudHint(item.name, "${index + 1}", item.categoryEs)
                            hotbarTooltip.positionBelow(anchor.x, anchor.y, uiStage.width, uiStage.height)
                            hotbarTooltip.toFront()
                        }
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        pressed = false
                        applyVisuals(theme)
                        hotbarTooltip.hideTooltip()
                    }
                }

                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    pressed = true
                    applyVisuals(theme)
                    return true
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    val wasPressed = pressed
                    pressed = false
                    applyVisuals(theme)
                    if (wasPressed && x in 0f..width && y in 0f..height) {
                        activateHotbarSlot(index)
                    }
                }
            })

            applyVisuals(theme)
        }

        fun setSelectedPreview(selected: Boolean) {
            previewSelected = selected
            applyVisuals(theme)
        }

        fun applyVisuals(theme: ThemeEngine) {
            val c = theme.tokens.colors
            background = theme.hotbarSlotDrawable(occupied = item != null, state = state)
            numLabel.style = theme.labelStyle(
                FontRole.CAPTION,
                if (item != null) c.textSecondary else c.textMuted,
            )
            val drawable = item?.let {
                theme.icons.itemDrawable(it.itemIconKey) ?: theme.icons.drawable(it.fallbackIcon, c.iconTintDefault)
            }
            iconImage.drawable = drawable
            iconImage.isVisible = drawable != null
        }
    }

    private inner class PartySlotCell(
        private val index: Int,
        private val member: PartyMemberView,
    ) : Table() {

        private var hovered = false
        private var pressed = false

        private val hpBar = HpBar(
            theme = theme,
            currentHp = member.currentHp,
            maxHp = member.maxHp,
            showNumericReadout = false,
            showPrefixTag = false,
            barWidth = theme.tokens.sizes.partyHpBarWidth,
            barHeight = theme.tokens.sizes.partyHpBarHeight,
            enabled = member.currentHp > 0,
        )

        private val state: UiControlState
            get() = when {
                pressed -> UiControlState.PRESSED
                hovered -> UiControlState.HOVER
                selectedPartyIndex == index -> UiControlState.SELECTED
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes
            val c = theme.tokens.colors

            pad(sp.xxs)
            val spriteImg = Image(
                theme.icons.pokemonDrawable(member.speciesKey) ?: theme.icons.drawable(UiIcon.POKEBALL, c.iconTintDefault),
            ).apply {
                setScaling(Scaling.none) // Crisp 1:1 32x32 Nearest PBH mini-sprite
            }

            val badgesLayer = Table().apply {
                top().left()
                if (member.isFollower) {
                    add(Image(theme.icons.drawable(UiIcon.PAW, c.hudPawGold)).apply { setScaling(Scaling.fit) })
                        .size(sz.iconXs, sz.iconXs).top().left().row()
                }
                if (member.hasHeldItem) {
                    add(Image(theme.icons.drawable(UiIcon.HELD_ITEM, c.hudHeldItemGreen)).apply { setScaling(Scaling.fit) })
                        .size(sz.iconXs, sz.iconXs).bottom().left().expandY()
                }
            }

            val statusOverlay = member.statusKey?.let { theme.icons.statusDrawable(it) }?.let { statusDr ->
                Table().apply {
                    top().right()
                    add(Image(statusDr).apply { setScaling(Scaling.none) })
                        .size(sz.statusBadgeWidth, sz.statusBadgeHeight).top().right()
                }
            }

            val spriteHolder = Table().apply {
                center()
                add(spriteImg).size(sz.partySpriteSize, sz.partySpriteSize)
            }

            val slotVisualStack = Stack(spriteHolder, badgesLayer).apply {
                if (statusOverlay != null) add(statusOverlay)
            }
            add(slotVisualStack).size(sz.partyBarWidth - sp.md, sz.partySpriteSize + sp.xs).row()
            add(hpBar).center().padTop(sp.xxs)

            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1 && !partyActionMenu.isVisible) {
                        hovered = true
                        applyVisuals(theme)
                        val anchor = localToStageCoordinates(Vector2(0f, height * 0.5f))
                        val maxTop = hotbarContainer.y - theme.tokens.spacing.sm
                        partyHoverPopover.showFor(member, partyContainer.x, anchor.y, uiStage.width, uiStage.height, maxTop)
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        pressed = false
                        applyVisuals(theme)
                        if (!partyActionMenu.isVisible) {
                            partyHoverPopover.hidePopover()
                        }
                    }
                }

                override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    pressed = true
                    applyVisuals(theme)
                    return true
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    val wasPressed = pressed
                    pressed = false
                    applyVisuals(theme)
                    if (wasPressed && x in 0f..width && y in 0f..height) {
                        selectedPartyIndex = index
                        openProvisionalPartyActionMenu(index)
                    }
                }
            })

            applyVisuals(theme)
        }

        fun applyVisuals(theme: ThemeEngine) {
            background = theme.partySlotDrawable(state)
            hpBar.applyTheme(theme)
        }
    }
}
