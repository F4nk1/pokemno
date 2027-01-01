package com.pokemno.client.gdx.screens

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Stack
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
import com.pokemno.client.gdx.uikit.ExpBar
import com.pokemno.client.gdx.uikit.FocusBoundsHelper
import com.pokemno.client.gdx.uikit.HpBar
import com.pokemno.client.gdx.uikit.ThemeAware
import com.pokemno.client.gdx.uikit.ThemePropagation
import com.pokemno.client.gdx.uikit.ThemedLabel
import com.pokemno.client.gdx.uikit.UiButton
import com.pokemno.client.gdx.uikit.UiControlState
import com.pokemno.client.gdx.uikit.UiList
import com.pokemno.client.gdx.uikit.UiListEntry
import com.pokemno.client.input.InputAction
import com.pokemno.client.overlay.InputRouter
import com.pokemno.client.overlay.OverlayLayer
import com.pokemno.client.overlay.OverlayNode

enum class BattleMenuMode {
    MAIN,
    FIGHT,
    BAG,
    POKEMON,
    MESSAGE,
}

enum class BattleMoveCategory(val iconKey: String, val labelEs: String) {
    PHYSICAL("physical", "Físico"),
    SPECIAL("special", "Especial"),
    STATUS("status", "Estado"),
}

enum class BattleEffectiveness(val labelEs: String) {
    SUPER("Muy eficaz"),
    NEUTRAL("Eficaz"),
    NOT_VERY("No muy eficaz"),
    STATUS("Estado"),
}

data class BattleMoveView(
    val id: String,
    val nameEs: String,
    val typeKey: String,
    val category: BattleMoveCategory,
    val effectiveness: BattleEffectiveness,
    val currentPp: Int,
    val maxPp: Int,
    val powerText: String,
    val accuracyText: String,
    val priorityText: String = "Normal",
    val targetText: String = "Pokémon adyacente elegido",
    val descriptionEs: String,
    val notesEs: List<String> = emptyList(),
)

data class BattleCombatantView(
    val speciesKey: String,
    val nameEs: String,
    val level: Int,
    val isFemale: Boolean,
    val currentHp: Int,
    val maxHp: Int,
    val expFraction: Float,
    val statusKey: String? = null,
    val caughtBefore: Boolean = true,
    val hasHeldItem: Boolean = false,
    val moves: List<BattleMoveView> = emptyList(),
)

enum class BattleBagCategory(val titleEs: String) {
    MEDICINE("Medicina"),
    POKE_BALLS("Poké Balls"),
    BATTLE_ITEMS("Objetos de combate"),
    BERRIES("Bayas"),
}

data class BattleBagItemView(
    val id: String,
    val category: BattleBagCategory,
    val nameEs: String,
    val iconKey: String,
    val quantity: Int,
    val descriptionEs: String,
)

/**
 * Fase 3 — Pantalla 5: Batalla (solo UI).
 * Replica fielmente las capturas 9218, 9229, 9236, 9248, 9265, 9280, 9285, 9302 y 9308
 * usando únicamente DesignTokens, ThemeEngine, IconAtlas y componentes base de Fase 2.
 * No modifica lógica de juego (:core-logic), red ni guardado: opera sobre estado visual de demostración.
 */
class BattleUiOverlay(
    private val theme: ThemeEngine,
    private val router: InputRouter,
    private val isMobile: Boolean,
    private val onBattleClosed: (String) -> Unit = {},
) : Table(), ThemeAware {

    val overlayId: String = "battle-ui-overlay"

    private var mode: BattleMenuMode = BattleMenuMode.MAIN
    private var closeAfterMessage: Boolean = false
    private var messageText: String = "¡Un Mankey salvaje!"

    private var foe: BattleCombatantView = createSampleFoe()
    private val party: MutableList<BattleCombatantView> = createSampleParty()
    private var activePartyIndex: Int = 0
    private val battleBagItems: MutableList<BattleBagItemView> = createSampleBattleBag()
    private var activeBagCategoryIndex: Int = 0
    private var selectedBagItemId: String? = null
    private val battleHotbar: MutableList<BattleBagItemView?> = mutableListOf(null, null, null, null, null)

    // Root stage layout elements
    private val arenaFrame = Table()
    private val arenaStageLayer = Table()
    private val arenaVisualLayer = Table()
    private val spriteOverlayGroup = Group()
    private val foeHudContainer = Table()
    private val playerHudContainer = Table()
    private val foeSpriteImage = Image().apply { setScaling(Scaling.fit) }
    private val playerSpriteImage = Image().apply { setScaling(Scaling.fit) }
    private val bottomBar = Table()
    private val topHotbar = Table()
    private val moveTooltip = Table().apply { isVisible = false }

    private var battleBagList: UiList? = null
    private val battleFocusScope = FocusScope(
        scopeId = "battle-ui:scope",
        policy = FocusPolicy.SpatialFallback,
    )
    private val modeFocusables = mutableListOf<Focusable>()

    init {
        setFillParent(true)
        isVisible = false

        // Pre-register 2 common items in the 5-slot battle hotbar so user sees live hotbar + empty slots
        battleHotbar[0] = battleBagItems.firstOrNull { it.id == "hyper_potion" }
        battleHotbar[1] = battleBagItems.firstOrNull { it.id == "poke_ball" }
        selectedBagItemId = battleBagItems.firstOrNull { it.category == BattleBagCategory.MEDICINE }?.id

        buildShell()
        applyTheme(theme)
    }

    fun open(initialMode: BattleMenuMode = BattleMenuMode.MAIN) {
        foe = createSampleFoe()
        party.clear()
        party.addAll(createSampleParty())
        activePartyIndex = 0
        battleBagItems.clear()
        battleBagItems.addAll(createSampleBattleBag())
        activeBagCategoryIndex = 0
        selectedBagItemId = battleBagItems.firstOrNull { it.category == BattleBagCategory.MEDICINE }?.id
        closeAfterMessage = false
        mode = initialMode
        if (initialMode == BattleMenuMode.MESSAGE) {
            messageText = "¡Un Mankey salvaje!"
        }

        rebuildAll()
        updateResponsiveLayout()
        isVisible = true
        toFront()
        attachFloatingActors()

        if (!router.overlayStack.contains(overlayId)) {
            router.overlayStack.push(
                OverlayNode(
                    id = overlayId,
                    layer = OverlayLayer.SCREEN,
                    focusScope = battleFocusScope,
                    capturesInput = true,
                    closeOnCancel = false,
                    onAction = { action -> handleBattleAction(action) },
                    onClosed = {
                        moveTooltip.isVisible = false
                        isVisible = false
                        remove()
                        topHotbar.remove()
                        moveTooltip.remove()
                    },
                ),
            )
        }
    }

    fun close(notice: String = "Combate finalizado (modo vista UI)") {
        moveTooltip.isVisible = false
        if (router.overlayStack.contains(overlayId)) {
            router.overlayStack.pop(overlayId)
        } else {
            isVisible = false
            remove()
            topHotbar.remove()
            moveTooltip.remove()
        }
        onBattleClosed(notice)
    }

    fun updateResponsiveLayout() {
        val st = stage ?: return
        val sz = theme.tokens.sizes
        val sp = theme.tokens.spacing

        val marginX = if (st.width <= 1000f) sp.lg else sz.battleArenaMarginX
        val marginY = if (st.height <= 600f) sp.lg else sz.battleArenaMarginY
        val arenaW = (st.width - marginX * 2f).coerceAtLeast(600f)
        val arenaH = (st.height - marginY * 2f).coerceAtLeast(420f)

        val cell = getCell(arenaFrame)
        if (cell != null) {
            cell.size(arenaW, arenaH)
        }
        invalidateHierarchy()
        validate()

        // Anchor foe & player sprites directly onto the exact normalized centers of the two grass platforms!
        // Backdrop platforms: foe (cx=224/320=0.70, cy=84/180 from top -> y=0.533 from bottom)
        //                     player (cx=112/320=0.35, cy=152/180 from top -> y=0.156 from bottom)
        val foeScale = if (arenaH >= 820f) 3 else 2
        val foeSize = 64f * foeScale
        foeSpriteImage.setSize(foeSize, foeSize)
        foeSpriteImage.setPosition(
            arenaW * 0.70f - foeSize * 0.5f,
            arenaH * 0.515f - foeSize * 0.14f,
        )

        val playerScale = when {
            arenaH >= 820f -> 4
            arenaH >= 560f -> 3
            else -> 2
        }
        val playerSize = 64f * playerScale
        playerSpriteImage.setSize(playerSize, playerSize)
        playerSpriteImage.setPosition(
            arenaW * 0.35f - playerSize * 0.5f,
            arenaH * 0.135f - playerSize * 0.08f,
        )

        // Float top 5-slot battle hotbar centered right along top edge of arenaFrame (9218)
        topHotbar.pack()
        val arenaTopY = (st.height + arenaH) * 0.5f
        topHotbar.setPosition(
            (st.width - topHotbar.width) * 0.5f,
            (arenaTopY - topHotbar.height * 0.5f).coerceAtMost(st.height - topHotbar.height - sp.xs),
        )
        topHotbar.toFront()
        if (moveTooltip.isVisible) {
            moveTooltip.toFront()
        }
    }

    // --- QA Hooks (used strictly by --capture-dir verification shots) ---

    fun setModeForQa(
        targetMode: BattleMenuMode,
        inspectMoveIndex: Int? = null,
        emptyBagPocket: Boolean = false,
        longMoveAndStatus: Boolean = false,
        messageOverride: String? = null,
    ) {
        if (longMoveAndStatus) {
            foe = foe.copy(
                nameEs = "Mankey Salvaje de Ruta 102 (Nombre Largo)",
                currentHp = 22,
                maxHp = 64,
                statusKey = "par",
            )
            val active = party[activePartyIndex]
            party[activePartyIndex] = active.copy(
                statusKey = "env",
                moves = active.moves.mapIndexed { idx, mv ->
                    if (idx == 1) mv.copy(nameEs = "Hidrobomba Torrencial de Presión Extrema") else mv
                },
            )
        }
        if (emptyBagPocket) {
            activeBagCategoryIndex = BattleBagCategory.BERRIES.ordinal
            battleBagItems.removeAll { it.category == BattleBagCategory.BERRIES }
            selectedBagItemId = null
        }
        if (messageOverride != null) {
            messageText = messageOverride
        }
        mode = targetMode
        rebuildAll()
        updateResponsiveLayout()

        if (targetMode == BattleMenuMode.FIGHT && inspectMoveIndex != null) {
            val active = party[activePartyIndex]
            val move = active.moves.getOrNull(inspectMoveIndex)
            val cardActor = modeFocusables.getOrNull(inspectMoveIndex) as? BattleMoveCard
            if (move != null && cardActor != null) {
                cardActor.setSelectedPreview(true)
                showMoveTooltipFor(cardActor, move)
            }
        }
    }

    private fun attachFloatingActors() {
        val st = stage ?: return
        if (topHotbar.stage == null) st.addActor(topHotbar)
        if (moveTooltip.stage == null) st.addActor(moveTooltip)
        topHotbar.toFront()
        moveTooltip.toFront()
    }

    private fun handleBattleAction(action: InputAction): Boolean {
        return when (action) {
            InputAction.CANCEL -> {
                when (mode) {
                    BattleMenuMode.FIGHT, BattleMenuMode.BAG, BattleMenuMode.POKEMON -> {
                        switchMode(BattleMenuMode.MAIN)
                        true
                    }
                    BattleMenuMode.MESSAGE -> {
                        advanceMessage()
                        true
                    }
                    BattleMenuMode.MAIN -> {
                        close("Has salido de la vista de combate")
                        true
                    }
                }
            }
            InputAction.CONFIRM -> {
                if (mode == BattleMenuMode.MESSAGE) {
                    advanceMessage()
                    true
                } else {
                    false
                }
            }
            InputAction.TAB_PREV -> {
                if (mode == BattleMenuMode.BAG) {
                    cycleBagCategory(-1)
                    true
                } else {
                    false
                }
            }
            InputAction.TAB_NEXT -> {
                if (mode == BattleMenuMode.BAG) {
                    cycleBagCategory(+1)
                    true
                } else {
                    false
                }
            }
            InputAction.QUICK_1 -> { useBattleHotbarSlot(0); true }
            InputAction.QUICK_2 -> { useBattleHotbarSlot(1); true }
            InputAction.QUICK_3 -> { useBattleHotbarSlot(2); true }
            InputAction.QUICK_4 -> { useBattleHotbarSlot(3); true }
            else -> false
        }
    }

    private fun buildShell() {
        clearChildren()
        center()

        arenaFrame.clearChildren()
        arenaFrame.clip = true

        // Stack: crisp pixel-art Emerald backdrop + sprites/HUD layer + bottom command strip
        val backdropImage = Image(theme.battleArenaBackdropDrawable()).apply {
            setScaling(Scaling.fill)
        }
        arenaVisualLayer.clearChildren()
        arenaVisualLayer.add(backdropImage).grow()

        spriteOverlayGroup.clearChildren()
        spriteOverlayGroup.addActor(foeSpriteImage)
        spriteOverlayGroup.addActor(playerSpriteImage)

        arenaStageLayer.clearChildren()
        arenaStageLayer.top().left()

        val upperArena = Table().apply {
            top().left()
            val foeRow = Table().apply {
                top()
                add(foeHudContainer).top().left().padTop(theme.tokens.spacing.xl * 2f)
                add().expandX()
            }
            val playerRow = Table().apply {
                bottom()
                add().expandX()
                add(playerHudContainer).bottom().right().padBottom(theme.tokens.spacing.md)
            }
            add(foeRow).growX().top().row()
            add().expandY().row()
            add(playerRow).growX().bottom()
        }

        arenaStageLayer.add(upperArena).grow().row()
        arenaStageLayer.add(bottomBar).growX().bottom()

        arenaFrame.add(Stack(arenaVisualLayer, spriteOverlayGroup, arenaStageLayer)).grow()
        add(arenaFrame)
    }

    private fun rebuildAll() {
        moveTooltip.isVisible = false
        rebuildTopBattleHotbar()
        rebuildSprites()
        rebuildFoeHud()
        rebuildPlayerHud()
        rebuildBottomBar()
    }

    private fun rebuildTopBattleHotbar() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        topHotbar.clearChildren()
        topHotbar.background = theme.battleHotbarDrawable()
        topHotbar.pad(sp.xs, sp.sm, sp.xs, sp.sm)

        topHotbar.add(Image(theme.icons.drawable(UiIcon.PVP, c.warningAmber)).apply { setScaling(Scaling.fit) })
            .size(sz.iconSm, sz.iconSm).padRight(sp.sm)

        for (i in 0 until 5) {
            val item = battleHotbar[i]
            val slot = Table().apply {
                background = theme.hotbarSlotDrawable(occupied = item != null, state = UiControlState.NORMAL)
                val numLbl = Label("${i + 1}", theme.labelStyle(FontRole.CAPTION, c.textMuted))
                val numOverlay = Table().apply {
                    top().left().pad(sp.none, sp.xxs, sp.none, sp.none)
                    add(numLbl).top().left()
                }
                val iconHolder = Table().apply {
                    bottom().right().pad(sp.xs, sp.xs, sp.xxs, sp.xxs)
                    if (item != null) {
                        val drw = theme.icons.itemDrawable(item.iconKey)
                        if (drw != null) {
                            add(Image(drw).apply { setScaling(Scaling.fit) }).size(sz.iconMd, sz.iconMd)
                        }
                    }
                }
                add(Stack(iconHolder, numOverlay)).grow()
                addListener(object : InputListener() {
                    override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                        useBattleHotbarSlot(i)
                        return true
                    }
                })
            }
            topHotbar.add(slot).size(sz.battleHotbarSlotSize, sz.battleHotbarSlotSize)
                .padRight(if (i < 4) sp.xs else sp.none)
        }
        topHotbar.pack()
    }

    private fun rebuildSprites() {
        val active = party[activePartyIndex]
        foeSpriteImage.drawable = theme.icons.battleFrontDrawable(foe.speciesKey)
        playerSpriteImage.drawable = theme.icons.battleBackDrawable(active.speciesKey)
    }

    private fun rebuildFoeHud() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        foeHudContainer.clearChildren()
        foeHudContainer.top().left()

        // Line 1: Shadowed name + Lv + Gender + Caught Poké Ball + optional PBH status badge
        val header = Table().apply {
            left().padLeft(sp.lg).padBottom(sp.xxs)
            add(shadowedBattleText("${foe.nameEs} Nv. ${foe.level}", FontRole.TITLE, c.textPrimary, maxW = sz.battleFoeHudWidth - 52f))
                .left().padRight(sp.xs)
            val genderIcon = if (foe.isFemale) UiIcon.GENDER_FEMALE else UiIcon.GENDER_MALE
            val genderColor = if (foe.isFemale) c.battleGenderFemale else c.battleGenderMale
            add(Image(theme.icons.drawable(genderIcon, genderColor)).apply { setScaling(Scaling.fit) })
                .size(sz.iconSm, sz.iconSm).padRight(sp.xs)
            if (foe.caughtBefore) {
                val ballDrw = theme.icons.itemDrawable("poke_ball")
                if (ballDrw != null) {
                    add(Image(ballDrw).apply { setScaling(Scaling.fit) }).size(sz.iconMd, sz.iconMd).padRight(sp.xs)
                }
            }
            foe.statusKey?.let { stKey ->
                theme.icons.statusDrawable(stKey)?.let { stDrw ->
                    add(Image(stDrw).apply { setScaling(Scaling.stretch) })
                        .size(sz.statusBadgeWidth * 1.5f, sz.statusBadgeHeight * 1.5f)
                }
            }
        }

        // Line 2: Sleek light beveled HP strip housing HpBar (matching 9218)
        val hpPlate = Table().apply {
            background = theme.battleHudLightStripDrawable()
            pad(sp.xxs, sp.lg, sp.xxs, sp.md)
            val bar = HpBar(
                theme = theme,
                currentHp = foe.currentHp,
                maxHp = foe.maxHp,
                showNumericReadout = false,
                showPrefixTag = false,
                barWidth = sz.battleFoeHudWidth - sp.xl * 2f,
                barHeight = sz.battleHpBarHeight,
            )
            add(bar).growX()
        }

        foeHudContainer.add(header).left().row()
        foeHudContainer.add(hpPlate).width(sz.battleFoeHudWidth).left()
    }

    private fun rebuildPlayerHud() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors
        val active = party[activePartyIndex]

        playerHudContainer.clearChildren()
        playerHudContainer.bottom().right()

        // Line 1: Shadowed name + Lv + Gender + Held Item icon + optional PBH status badge
        val header = Table().apply {
            right().padRight(sp.lg).padBottom(sp.xxs)
            active.statusKey?.let { stKey ->
                theme.icons.statusDrawable(stKey)?.let { stDrw ->
                    add(Image(stDrw).apply { setScaling(Scaling.stretch) })
                        .size(sz.statusBadgeWidth * 1.5f, sz.statusBadgeHeight * 1.5f).padRight(sp.xs)
                }
            }
            add(shadowedBattleText("${active.nameEs} Nv. ${active.level}", FontRole.TITLE, c.textPrimary, maxW = sz.battlePlayerHudWidth - 64f))
                .right().padRight(sp.xs)
            val genderIcon = if (active.isFemale) UiIcon.GENDER_FEMALE else UiIcon.GENDER_MALE
            val genderColor = if (active.isFemale) c.battleGenderFemale else c.battleGenderMale
            add(Image(theme.icons.drawable(genderIcon, genderColor)).apply { setScaling(Scaling.fit) })
                .size(sz.iconSm, sz.iconSm).padRight(sp.xs)
            if (active.hasHeldItem) {
                add(Image(theme.icons.drawable(UiIcon.HELD_ITEM, c.hudHeldItemGreen)).apply { setScaling(Scaling.fit) })
                    .size(sz.iconSm, sz.iconSm)
            }
        }

        // Line 2: Light HP plate
        val hpPlate = Table().apply {
            background = theme.battleHudLightStripDrawable()
            pad(sp.xxs, sp.md, sp.xxs, sp.lg)
            val bar = HpBar(
                theme = theme,
                currentHp = active.currentHp,
                maxHp = active.maxHp,
                showNumericReadout = false,
                showPrefixTag = false,
                barWidth = sz.battlePlayerHudWidth - sp.xl * 2f,
                barHeight = sz.battleHpBarHeight,
            )
            add(bar).growX()
        }

        // Line 3: Dark HP numeric plate (129 / 154)
        val readoutPlate = Table().apply {
            background = theme.battleHudDarkStripDrawable()
            pad(sp.xxs, sp.lg, sp.xxs, sp.lg)
            add(ThemedLabel("${active.currentHp} / ${active.maxHp}", FontRole.STATS_MONO, theme) { it.textPrimary }).center()
        }

        // Line 4: EXP bar
        val expBar = ExpBar(
            theme = theme,
            fraction = active.expFraction,
            showLabel = false,
            barWidth = sz.battleExpBarWidth,
            barHeight = sz.expBarHeight - 2f,
        )

        // Line 5: Compact 6-Pokémon mini icon strip (9218)
        val partyStrip = Table().apply {
            right().padTop(sp.sm).padRight(sp.lg)
            party.forEachIndexed { idx, mon ->
                val tint = if (mon.currentHp <= 0) c.slotDisabledIconTint else Color.WHITE
                val drw = theme.icons.pokemonDrawable(mon.speciesKey, tint)
                if (drw != null) {
                    val img = Image(drw).apply { setScaling(Scaling.fit) }
                    add(img).size(sz.battlePartyMiniSize, sz.battlePartyMiniSize)
                        .padRight(if (idx < party.lastIndex) sp.xs else sp.none)
                }
            }
        }

        playerHudContainer.add(header).right().row()
        playerHudContainer.add(hpPlate).width(sz.battlePlayerHudWidth).right().row()
        playerHudContainer.add(readoutPlate).width(sz.battlePlayerHudWidth - sp.lg).right().padBottom(sp.xs).row()
        playerHudContainer.add(expBar).right().padRight(sp.lg).padBottom(sp.xs).row()
        playerHudContainer.add(partyStrip).right()
    }

    private fun rebuildBottomBar() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        bottomBar.clearChildren()
        modeFocusables.clear()
        battleBagList = null
        moveTooltip.isVisible = false

        bottomBar.background = theme.battleBottomBarDrawable()
        bottomBar.pad(sp.sm, sp.md, sp.sm, sp.md)

        val targetBarH = if (mode == BattleMenuMode.BAG) sz.battleBagBarHeight else sz.battleBottomBarHeight
        arenaStageLayer.getCell(bottomBar)?.height(targetBarH)

        when (mode) {
            BattleMenuMode.MAIN -> buildMainCommandBar()
            BattleMenuMode.FIGHT -> buildFightMoveBar()
            BattleMenuMode.BAG -> buildBattleBagBar()
            BattleMenuMode.POKEMON -> buildSwitchPokemonBar()
            BattleMenuMode.MESSAGE -> buildMessageBar()
        }

        battleFocusScope.setItems(modeFocusables)
        battleFocusScope.defaultFocusId = modeFocusables.firstOrNull { it.isFocusableEnabled }?.focusId
        bottomBar.invalidateHierarchy()
    }

    /** Mode A (9218 / 9285): 2x2 LUCHAR / MOCHILA / POKÉMON / HUIR */
    private fun buildMainCommandBar() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        val grid = Table().apply { left() }
        val fightBtn = BattleCommandTile("battle:fight", "LUCHAR", "Elige un movimiento.") {
            switchMode(BattleMenuMode.FIGHT)
        }
        val bagBtn = BattleCommandTile("battle:bag", "MOCHILA", "Usa un objeto.") {
            switchMode(BattleMenuMode.BAG)
        }
        val partyBtn = BattleCommandTile("battle:pokemon", "POKÉMON", "Cambia el Pokémon activo.") {
            switchMode(BattleMenuMode.POKEMON)
        }
        val runBtn = BattleCommandTile("battle:run", "HUIR", "Escapa del combate.") {
            closeAfterMessage = true
            showBattleMessage("¡Has huido sin problemas!")
        }

        fightBtn.setSelectedPreview(true)
        modeFocusables += listOf(fightBtn, bagBtn, partyBtn, runBtn)

        grid.add(fightBtn).size(sz.battleCmdBtnWidth, sz.battleCmdBtnHeight).padRight(sp.sm).padBottom(sp.xs)
        grid.add(bagBtn).size(sz.battleCmdBtnWidth, sz.battleCmdBtnHeight).padBottom(sp.xs).row()
        grid.add(partyBtn).size(sz.battleCmdBtnWidth, sz.battleCmdBtnHeight).padRight(sp.sm)
        grid.add(runBtn).size(sz.battleCmdBtnWidth, sz.battleCmdBtnHeight)

        bottomBar.left()
        bottomBar.add(grid).left()
        bottomBar.add().expandX()
    }

    /** Mode B (9229 / 9236): 2x2 Move Cards + White Move Tooltip + VOLVER */
    private fun buildFightMoveBar() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val active = party[activePartyIndex]

        val grid = Table().apply { left() }
        for (idx in 0 until 4) {
            val move = active.moves.getOrNull(idx)
            if (move != null) {
                val card = BattleMoveCard(
                    focusId = "battle:move:${move.id}",
                    move = move,
                    onHover = { hovered, actor ->
                        if (hovered) {
                            showMoveTooltipFor(actor, move)
                        } else {
                            moveTooltip.isVisible = false
                        }
                    },
                    onActivate = { executeMockMove(idx) },
                )
                modeFocusables += card
                val cell = grid.add(card).size(sz.battleMoveBtnWidth, sz.battleMoveBtnHeight)
                if (idx % 2 == 0) cell.padRight(sp.sm)
                if (idx < 2) cell.padBottom(sp.xs)
                if (idx % 2 == 1) cell.row()
            } else {
                val emptyCell = Table().apply {
                    background = theme.buttonStateDrawable(UiButtonVariant.BATTLE_COMMAND, UiControlState.DISABLED)
                    add(ThemedLabel("—", FontRole.CAPTION, theme) { it.textDisabled })
                }
                val cell = grid.add(emptyCell).size(sz.battleMoveBtnWidth, sz.battleMoveBtnHeight)
                if (idx % 2 == 0) cell.padRight(sp.sm)
                if (idx < 2) cell.padBottom(sp.xs)
                if (idx % 2 == 1) cell.row()
            }
        }

        val backBtn = buildBackButton("battle:fight-back")
        modeFocusables += backBtn

        bottomBar.left()
        bottomBar.add(grid).left()
        bottomBar.add().expandX()
        bottomBar.add(backBtn).bottom().right()
    }

    /** Mode C (9248): Battle Bag with category pager + dense UiList (xN right) + preview + CONFIRMAR / Registrar */
    private fun buildBattleBagBar() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes
        val c = theme.tokens.colors

        val category = BattleBagCategory.entries[activeBagCategoryIndex]
        val catItems = battleBagItems.filter { it.category == category && it.quantity > 0 }
        if (selectedBagItemId == null || catItems.none { it.id == selectedBagItemId }) {
            selectedBagItemId = catItems.firstOrNull()?.id
        }
        val selectedItem = catItems.firstOrNull { it.id == selectedBagItemId }

        // Left column: [<<] Category [>>] + UiList
        val prevCatBtn = UiButton(
            focusId = "battle:bag-prev",
            text = "<<",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) { cycleBagCategory(-1) }
        val nextCatBtn = UiButton(
            focusId = "battle:bag-next",
            text = ">>",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.CAPTION,
        ) { cycleBagCategory(+1) }

        val pagerRow = Table().apply {
            add(prevCatBtn).width(sz.buttonMinWidth * 0.72f).height(sz.buttonHeightDesktop)
            add(ThemedLabel(category.titleEs, FontRole.UI_BODY, theme) { it.textPrimary }.apply {
                setAlignment(Align.center)
                setEllipsis(true)
            }).growX().minWidth(0f).padLeft(sp.xs).padRight(sp.xs)
            add(nextCatBtn).width(sz.buttonMinWidth * 0.72f).height(sz.buttonHeightDesktop)
        }

        val list = UiList(
            scopeId = "battle:bag-list",
            theme = theme,
            router = router,
            columns = 1,
            isMobile = isMobile,
            emptyText = "Sin objetos en ${category.titleEs}.",
        )
        list.setEntries(
            entries = catItems.map { item ->
                UiListEntry(
                    id = item.id,
                    primaryText = item.nameEs,
                    quantity = item.quantity,
                    onSelect = {
                        selectedBagItemId = item.id
                        rebuildBottomBar()
                    },
                )
            },
            selectId = selectedBagItemId,
        )
        battleBagList = list

        val leftCol = Table().apply {
            top().left()
            add(pagerRow).growX().padBottom(sp.xs).row()
            add(list).grow().minWidth(0f).prefWidth(0f)
        }

        // Middle column: Selected item preview + CONFIRMAR + Registrar en combate
        val confirmBtn = UiButton(
            focusId = "battle:bag-confirm",
            text = "CONFIRMAR",
            leadingIcon = UiIcon.CHECKMARK,
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.UI_BODY,
        ) {
            selectedItem?.let { useBattleBagItem(it) }
        }.apply { setEnabledState(selectedItem != null) }

        val isRegistered = selectedItem != null && battleHotbar.any { it?.id == selectedItem.id }
        val registerBtn = UiButton(
            focusId = "battle:bag-register",
            text = if (isRegistered) "Quitar de barra" else "Registrar en combate",
            theme = theme,
            router = router,
            variant = UiButtonVariant.STANDARD,
            fontRole = FontRole.UI_BODY,
        ) {
            selectedItem?.let { toggleBattleHotbarItem(it) }
        }.apply { setEnabledState(selectedItem != null) }

        val middleCol = Table().apply {
            top().left().padLeft(sp.md).padRight(sp.md)
            if (selectedItem != null) {
                val previewRow = Table().apply {
                    top().left()
                    val iconBox = Table().apply {
                        background = theme.slotStateDrawable(UiControlState.NORMAL)
                        val drw = theme.icons.itemDrawable(selectedItem.iconKey)
                        if (drw != null) {
                            add(Image(drw).apply { setScaling(Scaling.fit) }).size(sz.itemIconSize * 1.5f)
                        }
                    }
                    val descCol = Table().apply {
                        top().left().padLeft(sp.md)
                        add(ThemedLabel(selectedItem.nameEs, FontRole.TITLE, theme) { it.textPrimary }).left().row()
                        add(Image(theme.solidDrawable(c.popupDivider)))
                            .width(sz.battleMoveTooltipWidth * 0.65f).height(theme.tokens.borders.thinPx.toFloat())
                            .left().padTop(sp.xs).padBottom(sp.xs).row()
                        add(ThemedLabel(selectedItem.descriptionEs, FontRole.CAPTION, theme) { it.textSecondary }.apply {
                            wrap = true
                        }).width(sz.battleMoveTooltipWidth).left()
                    }
                    add(iconBox).size(sz.battleBagPreviewBoxSize, sz.battleBagPreviewBoxSize).top().left()
                    add(descCol).top().left()
                }
                add(previewRow).top().left().expandY().row()
            } else {
                add(ThemedLabel("No hay objetos disponibles en este bolsillo.", FontRole.CAPTION, theme) { it.textMuted })
                    .top().left().padTop(sp.lg).expandY().row()
            }

            val actionRow = Table().apply {
                left()
                add(confirmBtn).height(sz.buttonHeightDesktop).padRight(sp.sm)
                add(registerBtn).height(sz.buttonHeightDesktop)
            }
            add(actionRow).bottom().left()
        }

        val backBtn = buildBackButton("battle:bag-back")
        modeFocusables += prevCatBtn
        modeFocusables += nextCatBtn
        modeFocusables += list.focusScope.items
        modeFocusables += confirmBtn
        modeFocusables += registerBtn
        modeFocusables += backBtn

        bottomBar.left()
        bottomBar.add(leftCol).width(sz.battleBagListWidth).growY().left()
        bottomBar.add(middleCol).grow().left()
        bottomBar.add(backBtn).bottom().right()
    }

    /** Mode D (9265): 3x2 Switch Pokémon Party Cards + VOLVER */
    private fun buildSwitchPokemonBar() {
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        val grid = Table().apply { left() }
        party.forEachIndexed { idx, mon ->
            val card = BattleSwitchCard(
                focusId = "battle:switch:$idx",
                mon = mon,
                isActive = idx == activePartyIndex,
                onActivate = {
                    if (idx != activePartyIndex && mon.currentHp > 0) {
                        activePartyIndex = idx
                        rebuildSprites()
                        rebuildPlayerHud()
                        showBattleMessage("¡Adelante, ${mon.nameEs}!")
                    }
                },
            )
            modeFocusables += card
            val cell = grid.add(card).size(sz.battleSwitchCardWidth, sz.battleSwitchCardHeight)
            if (idx % 3 != 2) cell.padRight(sp.sm)
            if (idx < 3) cell.padBottom(sp.xs)
            if (idx % 3 == 2) cell.row()
        }

        val backBtn = buildBackButton("battle:switch-back")
        modeFocusables += backBtn

        bottomBar.left()
        bottomBar.add(grid).left()
        bottomBar.add().expandX()
        bottomBar.add(backBtn).bottom().right()
    }

    /** Mode E (9280 / 9302 / 9308): Full-width battle narrative dialogue strip */
    private fun buildMessageBar() {
        val sp = theme.tokens.spacing
        val c = theme.tokens.colors

        val msgLbl = ThemedLabel(messageText, FontRole.DIALOGUE, theme) { it.textPrimary }.apply {
            wrap = true
            setAlignment(Align.left)
        }
        val continueBtn = UiButton(
            focusId = "battle:msg-continue",
            text = "Continuar [Enter]",
            theme = theme,
            router = router,
            variant = UiButtonVariant.BATTLE_COMMAND,
            fontRole = FontRole.CAPTION,
        ) {
            advanceMessage()
        }
        modeFocusables += continueBtn

        bottomBar.left()
        bottomBar.add(msgLbl).growX().minWidth(0f).left().padLeft(sp.lg).padRight(sp.lg)
        bottomBar.add(continueBtn).bottom().right().padRight(sp.xs)

        // Clicking anywhere on message bar advances cleanly
        bottomBar.clearListeners()
        bottomBar.addListener(object : InputListener() {
            override fun touchDown(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                if (mode == BattleMenuMode.MESSAGE) {
                    advanceMessage()
                    return true
                }
                return false
            }
        })
        // Keep clean reference tint check
        msgLbl.style = theme.labelStyle(FontRole.DIALOGUE, c.textPrimary)
    }

    private fun buildBackButton(focusId: String): UiButton = UiButton(
        focusId = focusId,
        text = "[Esc] VOLVER",
        theme = theme,
        router = router,
        variant = UiButtonVariant.BATTLE_COMMAND,
        fontRole = FontRole.CAPTION,
    ) {
        switchMode(BattleMenuMode.MAIN)
    }

    private fun showMoveTooltipFor(anchor: Actor, move: BattleMoveView) {
        val st = stage ?: return
        attachFloatingActors()

        val c = theme.tokens.colors
        val sp = theme.tokens.spacing
        val sz = theme.tokens.sizes

        val box = Table().apply {
            background = theme.tooltipLightDrawable()
            pad(sp.md, sp.lg, sp.md, sp.lg)

            // Header: Move name + PBH Type badge + PBH Category badge (9236)
            val headerRow = Table().apply {
                left()
                add(Label(move.nameEs, theme.labelStyle(FontRole.TITLE, c.tooltipLightText)).apply {
                    setEllipsis(true)
                }).growX().minWidth(0f).left().padRight(sp.sm)
                theme.icons.typeDrawable(move.typeKey)?.let { tDrw ->
                    add(Image(tDrw).apply { setScaling(Scaling.none) })
                        .size(sz.partyTypeBadgeWidth, sz.partyTypeBadgeHeight).padRight(sp.xs)
                }
                theme.icons.battleCategoryDrawable(move.category.iconKey)?.let { catDrw ->
                    add(Image(catDrw).apply { setScaling(Scaling.none) })
                        .size(sz.battleCatIconSize, sz.battleCatIconSize)
                }
            }
            add(headerRow).width(sz.battleMoveTooltipWidth).left().padBottom(sp.xs).row()

            // Description
            add(Label(move.descriptionEs, theme.labelStyle(FontRole.CAPTION, c.tooltipLightText)).apply {
                wrap = true
            }).width(sz.battleMoveTooltipWidth).left().padBottom(sp.sm).row()

            // Divider + Stats
            add(Image(theme.solidDrawable(c.tooltipLightDivider)))
                .width(sz.battleMoveTooltipWidth).height(sz.tooltipDividerHeight).padBottom(sp.xs).row()

            val stats = listOf(
                "Categoría: ${move.category.labelEs}",
                "Potencia: ${move.powerText}",
                "Precisión: ${move.accuracyText}",
                "PP: ${move.maxPp}",
                "Prioridad: ${move.priorityText}",
                "Objetivos: ${move.targetText}",
            )
            for (line in stats) {
                add(Label(line, theme.labelStyle(FontRole.CAPTION, c.tooltipLightMuted))).left().padBottom(sp.xxs).row()
            }

            // Mechanical notes (9236 — crisp pixel caret icons, zero emojis)
            if (move.notesEs.isNotEmpty()) {
                add(Image(theme.solidDrawable(c.tooltipLightDivider)))
                    .width(sz.battleMoveTooltipWidth).height(sz.tooltipDividerHeight).padTop(sp.xs).padBottom(sp.xs).row()
                for (note in move.notesEs) {
                    val noteRow = Table().apply {
                        left()
                        add(Image(theme.icons.drawable(UiIcon.CARET_RIGHT, c.tooltipLightMuted)).apply { setScaling(Scaling.fit) })
                            .size(sz.iconXs, sz.iconXs).top().padTop(sp.xxs).padRight(sp.xs)
                        add(Label(note, theme.labelStyle(FontRole.CAPTION, c.tooltipLightText)).apply {
                            wrap = true
                        }).width(sz.battleMoveTooltipWidth - sz.iconXs - sp.sm).left()
                    }
                    add(noteRow).left().padBottom(sp.xxs).row()
                }
            }
        }

        val pointer = Image(theme.tooltipPointerDrawable(light = true, pointUp = false)).apply {
            setScaling(Scaling.none)
        }

        moveTooltip.clearChildren()
        moveTooltip.add(box).row()
        moveTooltip.add(pointer).size(sz.tooltipPointerWidth, sz.tooltipPointerHeight).center()
        moveTooltip.pack()

        val anchorTop = anchor.localToStageCoordinates(Vector2(anchor.width * 0.5f, anchor.height))
        val clampedX = (anchorTop.x - moveTooltip.width * 0.5f)
            .coerceIn(sp.md, (st.width - moveTooltip.width - sp.md).coerceAtLeast(sp.md))
        val clampedY = (anchorTop.y + sp.xs)
            .coerceIn(sp.md, (st.height - moveTooltip.height - sp.md).coerceAtLeast(sp.md))
        moveTooltip.setPosition(clampedX, clampedY)
        moveTooltip.isVisible = true
        moveTooltip.toFront()
    }

    private fun switchMode(next: BattleMenuMode) {
        mode = next
        bottomBar.clearListeners()
        rebuildBottomBar()
        updateResponsiveLayout()
    }

    private fun showBattleMessage(text: String) {
        messageText = text
        switchMode(BattleMenuMode.MESSAGE)
    }

    private fun advanceMessage() {
        if (closeAfterMessage) {
            closeAfterMessage = false
            close("Has huido del combate (modo vista UI)")
        } else {
            switchMode(BattleMenuMode.MAIN)
        }
    }

    private fun executeMockMove(moveIndex: Int) {
        val active = party[activePartyIndex]
        val move = active.moves.getOrNull(moveIndex) ?: return
        if (move.currentPp <= 0) {
            showBattleMessage("¡A ${move.nameEs} no le quedan PP!")
            return
        }
        val updatedMoves = active.moves.mapIndexed { i, m ->
            if (i == moveIndex) m.copy(currentPp = (m.currentPp - 1).coerceAtLeast(0)) else m
        }
        party[activePartyIndex] = active.copy(moves = updatedMoves)

        // Visual-only mock feedback on foe HP bar (does NOT modify game engine)
        if (move.category != BattleMoveCategory.STATUS) {
            val dmg = when (move.effectiveness) {
                BattleEffectiveness.SUPER -> 26
                BattleEffectiveness.NEUTRAL -> 18
                BattleEffectiveness.NOT_VERY -> 8
                BattleEffectiveness.STATUS -> 0
            }
            val nextFoeHp = (foe.currentHp - dmg).coerceAtLeast(1)
            foe = foe.copy(currentHp = nextFoeHp)
            rebuildFoeHud()
        }
        showBattleMessage("¡${active.nameEs} usó ${move.nameEs}!")
    }

    private fun cycleBagCategory(delta: Int) {
        val count = BattleBagCategory.entries.size
        activeBagCategoryIndex = (activeBagCategoryIndex + delta + count) % count
        selectedBagItemId = null
        rebuildBottomBar()
    }

    private fun useBattleBagItem(item: BattleBagItemView) {
        val idx = battleBagItems.indexOfFirst { it.id == item.id }
        if (idx >= 0) {
            val cur = battleBagItems[idx]
            if (cur.quantity <= 1) battleBagItems.removeAt(idx)
            else battleBagItems[idx] = cur.copy(quantity = cur.quantity - 1)
        }
        val active = party[activePartyIndex]
        val msg = when (item.category) {
            BattleBagCategory.POKE_BALLS -> "¡Has lanzado una ${item.nameEs} a ${foe.nameEs}!"
            BattleBagCategory.MEDICINE, BattleBagCategory.BERRIES -> {
                val healed = (active.currentHp + 40).coerceAtMost(active.maxHp)
                party[activePartyIndex] = active.copy(currentHp = healed, statusKey = null)
                rebuildPlayerHud()
                "¡Usaste ${item.nameEs} en ${active.nameEs}! ($healed / ${active.maxHp} PS)"
            }
            BattleBagCategory.BATTLE_ITEMS -> "¡Usaste ${item.nameEs}! Aumentaron las características de ${active.nameEs}."
        }
        showBattleMessage(msg)
    }

    private fun toggleBattleHotbarItem(item: BattleBagItemView) {
        val existing = battleHotbar.indexOfFirst { it?.id == item.id }
        if (existing >= 0) {
            battleHotbar[existing] = null
        } else {
            val free = battleHotbar.indexOfFirst { it == null }.takeIf { it >= 0 } ?: battleHotbar.lastIndex
            battleHotbar[free] = item
        }
        rebuildTopBattleHotbar()
        rebuildBottomBar()
    }

    private fun useBattleHotbarSlot(slotIndex: Int) {
        val item = battleHotbar.getOrNull(slotIndex) ?: return
        useBattleBagItem(item)
    }

    private fun shadowedBattleText(text: String, role: FontRole, fgColor: Color, maxW: Float): Stack {
        val c = theme.tokens.colors
        val o = theme.tokens.borders.thinPx.toFloat()
        fun layer(col: Color, pt: Float, pl: Float, pb: Float, pr: Float): Table {
            val lbl = Label(text, theme.labelStyle(role, col)).apply { setEllipsis(true) }
            return Table().apply {
                pad(pt, pl, pb, pr)
                add(lbl).left().maxWidth(maxW).minWidth(0f)
            }
        }
        return Stack(
            layer(c.hudTextShadow, 0f, 0f, o * 2f, o * 2f),
            layer(c.hudTextShadow, o * 2f, 0f, 0f, o * 2f),
            layer(c.hudTextShadow, 0f, o * 2f, o * 2f, 0f),
            layer(c.hudTextShadow, o * 2f, o * 2f, 0f, 0f),
            layer(fgColor, o, o, o, o),
        )
    }

    override fun applyTheme(theme: ThemeEngine) {
        background = theme.solidDrawable(theme.tokens.colors.modalScrim)
        arenaFrame.background = theme.solidDrawable(theme.tokens.colors.windowBorder)
        buildShell()
        rebuildAll()
        ThemePropagation.propagate(arenaFrame, theme)
        invalidateHierarchy()
    }

    // --- Inner Components (100% DesignTokens + ThemeEngine) ---

    private inner class BattleCommandTile(
        override val focusId: String,
        private val titleText: String,
        private val subtitleText: String,
        private val onClick: () -> Unit,
    ) : Table(), Focusable {

        override var isFocusableEnabled: Boolean = true
        override var isFocusableVisible: Boolean = true

        private var hovered = false
        private var pressed = false
        private var focused = false
        private var previewSelected = false

        private val titleLbl = Label(titleText, theme.labelStyle(FontRole.TITLE, theme.tokens.colors.textPrimary)).apply {
            setAlignment(Align.center)
        }
        private val subLbl = Label(subtitleText, theme.labelStyle(FontRole.CAPTION, theme.tokens.colors.textSecondary)).apply {
            setAlignment(Align.center)
            setEllipsis(true)
        }
        private val bracketOverlay = Image(theme.battleCornerBracketDrawable()).apply { isVisible = false }
        private val stageTmp = Vector2()

        override val focusBounds: com.pokemno.client.focus.FocusRect
            get() = FocusBoundsHelper.compute(this, stageTmp)

        private val state: UiControlState
            get() = when {
                pressed -> UiControlState.PRESSED
                focused || previewSelected -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            val content = Table().apply {
                center().pad(sp.xs, sp.sm, sp.xs, sp.sm)
                add(titleLbl).center().row()
                add(subLbl).growX().minWidth(0f).center()
            }
            add(Stack(content, bracketOverlay)).grow()

            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        hovered = true
                        previewSelected = false
                        router.onPointerHover(focusId)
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
                    val wasPressed = pressed
                    pressed = false
                    refreshVisuals()
                    if (wasPressed && x in 0f..width && y in 0f..height) {
                        onClick()
                    }
                }
            })
            refreshVisuals()
        }

        fun setSelectedPreview(selected: Boolean) {
            previewSelected = selected
            refreshVisuals()
        }

        override fun onFocusChanged(focused: Boolean) {
            this.focused = focused
            if (focused) previewSelected = false
            refreshVisuals()
        }

        override fun onActivate() = onClick()

        private fun refreshVisuals() {
            val st = state
            val c = theme.tokens.colors
            background = theme.buttonStateDrawable(UiButtonVariant.BATTLE_COMMAND, st)
            titleLbl.style = theme.labelStyle(FontRole.TITLE, c.textPrimary)
            subLbl.style = theme.labelStyle(FontRole.CAPTION, c.textSecondary)
            bracketOverlay.drawable = theme.battleCornerBracketDrawable()
            bracketOverlay.isVisible = (st == UiControlState.SELECTED || st == UiControlState.HOVER)
        }
    }

    private inner class BattleMoveCard(
        override val focusId: String,
        private val move: BattleMoveView,
        private val onHover: (Boolean, Actor) -> Unit,
        private val onActivate: () -> Unit,
    ) : Table(), Focusable {

        override var isFocusableEnabled: Boolean = true
        override var isFocusableVisible: Boolean = true

        private var hovered = false
        private var pressed = false
        private var focused = false
        private var previewSelected = false

        private val nameLbl = Label(move.nameEs, theme.labelStyle(FontRole.UI_BODY, theme.tokens.colors.textPrimary)).apply {
            setEllipsis(true)
            setAlignment(Align.left)
        }
        private val ppLbl = Label("PP: ${move.currentPp} / ${move.maxPp}", theme.labelStyle(FontRole.STATS_MONO, theme.tokens.colors.textPrimary)).apply {
            setAlignment(Align.right)
        }
        private val bracketOverlay = Image(theme.battleCornerBracketDrawable()).apply { isVisible = false }
        private val stageTmp = Vector2()

        override val focusBounds: com.pokemno.client.focus.FocusRect
            get() = FocusBoundsHelper.compute(this, stageTmp)

        private val state: UiControlState
            get() = when {
                pressed -> UiControlState.PRESSED
                focused || previewSelected -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes
            val c = theme.tokens.colors

            val effColor = when (move.effectiveness) {
                BattleEffectiveness.SUPER -> c.battleEffectSuper
                BattleEffectiveness.NEUTRAL -> c.battleEffectNeutral
                BattleEffectiveness.NOT_VERY -> c.battleEffectNotVery
                BattleEffectiveness.STATUS -> c.battleEffectStatus
            }
            val effPill = Table().apply {
                background = theme.battleEffectPillDrawable()
                pad(sp.none, sp.sm, sp.none, sp.sm)
                add(Label(move.effectiveness.labelEs, theme.labelStyle(FontRole.CAPTION, effColor))).center()
            }

            val topRow = Table().apply {
                left()
                add(nameLbl).growX().minWidth(0f).left().padRight(sp.xs)
                theme.icons.typeDrawable(move.typeKey)?.let { drw ->
                    add(Image(drw).apply { setScaling(Scaling.none) })
                        .size(sz.partyTypeBadgeWidth, sz.partyTypeBadgeHeight).right()
                }
            }
            val bottomRow = Table().apply {
                left()
                add(effPill).left()
                add().expandX()
                add(ppLbl).right()
            }

            val content = Table().apply {
                pad(sp.xs, sp.sm, sp.xs, sp.sm)
                add(topRow).growX().minWidth(0f).padBottom(sp.xxs).row()
                add(bottomRow).growX().minWidth(0f)
            }
            add(Stack(content, bracketOverlay)).grow()

            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        hovered = true
                        router.onPointerHover(focusId)
                        refreshVisuals()
                        onHover(true, this@BattleMoveCard)
                    }
                }

                override fun exit(event: InputEvent, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1) {
                        hovered = false
                        pressed = false
                        refreshVisuals()
                        onHover(false, this@BattleMoveCard)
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
                        onActivate()
                    }
                }
            })
            refreshVisuals()
        }

        fun setSelectedPreview(selected: Boolean) {
            previewSelected = selected
            refreshVisuals()
        }

        override fun onFocusChanged(focused: Boolean) {
            this.focused = focused
            refreshVisuals()
            onHover(focused, this)
        }

        override fun onActivate() = onActivate.invoke()

        private fun refreshVisuals() {
            val st = state
            background = theme.buttonStateDrawable(UiButtonVariant.BATTLE_COMMAND, st)
            bracketOverlay.drawable = theme.battleCornerBracketDrawable()
            bracketOverlay.isVisible = (st == UiControlState.SELECTED || st == UiControlState.HOVER)
        }
    }

    private inner class BattleSwitchCard(
        override val focusId: String,
        private val mon: BattleCombatantView,
        private val isActive: Boolean,
        private val onActivate: () -> Unit,
    ) : Table(), Focusable {

        private val canSwitch: Boolean = !isActive && mon.currentHp > 0
        override var isFocusableEnabled: Boolean = canSwitch
        override var isFocusableVisible: Boolean = true

        private var hovered = false
        private var pressed = false
        private var focused = false

        private val bracketOverlay = Image(theme.battleCornerBracketDrawable()).apply { isVisible = false }
        private val stageTmp = Vector2()

        override val focusBounds: com.pokemno.client.focus.FocusRect
            get() = FocusBoundsHelper.compute(this, stageTmp)

        private val state: UiControlState
            get() = when {
                !canSwitch && !isActive -> UiControlState.DISABLED
                pressed -> UiControlState.PRESSED
                focused -> UiControlState.SELECTED
                hovered -> UiControlState.HOVER
                else -> UiControlState.NORMAL
            }

        init {
            val sp = theme.tokens.spacing
            val sz = theme.tokens.sizes
            val c = theme.tokens.colors

            val tint = if (mon.currentHp <= 0) c.slotDisabledIconTint else Color.WHITE
            val iconCol = Table().apply {
                center().padRight(sp.xs)
                theme.icons.pokemonDrawable(mon.speciesKey, tint)?.let { drw ->
                    add(Image(drw).apply { setScaling(Scaling.fit) }).size(sz.partySpriteSize, sz.partySpriteSize)
                }
            }

            val pct = if (mon.maxHp > 0) (mon.currentHp * 100f / mon.maxHp) else 0f
            val hpText = if (mon.currentHp <= 0) {
                "PS: 0 / ${mon.maxHp} • Debilitado"
            } else {
                val pctStr = String.format("%.1f%%", pct)
                "PS: ${mon.currentHp} / ${mon.maxHp} - $pctStr"
            }
            val textColor = if (mon.currentHp <= 0) c.textDisabled else c.textPrimary
            val subColor = if (mon.currentHp <= 0) c.textDisabled else c.textSecondary

            val topRow = Table().apply {
                left()
                add(Label(mon.nameEs, theme.labelStyle(FontRole.CAPTION, textColor)).apply {
                    setEllipsis(true)
                }).growX().minWidth(0f).left().padRight(sp.xs)
                mon.statusKey?.let { stKey ->
                    theme.icons.statusDrawable(stKey)?.let { stDrw ->
                        add(Image(stDrw).apply { setScaling(Scaling.stretch) })
                            .size(sz.statusBadgeWidth, sz.statusBadgeHeight).padRight(sp.xs)
                    }
                }
                val lvLabel = if (isActive) "Activo • Nv. ${mon.level}" else "Nv. ${mon.level}"
                add(Label(lvLabel, theme.labelStyle(FontRole.CAPTION, subColor))).right()
            }

            val bar = HpBar(
                theme = theme,
                currentHp = mon.currentHp,
                maxHp = mon.maxHp,
                showNumericReadout = false,
                showPrefixTag = false,
                barWidth = sz.battleSwitchCardWidth - 52f,
                barHeight = 5f,
                enabled = mon.currentHp > 0,
            )

            val infoCol = Table().apply {
                left()
                add(topRow).growX().minWidth(0f).padBottom(sp.xxs).row()
                add(bar).growX().padBottom(sp.xxs).row()
                add(Label(hpText, theme.labelStyle(FontRole.CAPTION, subColor)).apply {
                    setEllipsis(true)
                }).growX().minWidth(0f).left()
            }

            val content = Table().apply {
                left().pad(sp.xs, sp.sm, sp.xs, sp.sm)
                add(iconCol).left()
                add(infoCol).growX().minWidth(0f).left()
            }
            add(Stack(content, bracketOverlay)).grow()

            addListener(object : InputListener() {
                override fun enter(event: InputEvent, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1 && canSwitch) {
                        hovered = true
                        router.onPointerHover(focusId)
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
                    if (!canSwitch) return false
                    pressed = true
                    refreshVisuals()
                    return true
                }

                override fun touchUp(event: InputEvent, x: Float, y: Float, pointer: Int, button: Int) {
                    val wasPressed = pressed
                    pressed = false
                    refreshVisuals()
                    if (wasPressed && canSwitch && x in 0f..width && y in 0f..height) {
                        onActivate()
                    }
                }
            })
            refreshVisuals()
        }

        override fun onFocusChanged(focused: Boolean) {
            this.focused = focused
            refreshVisuals()
        }

        override fun onActivate() = onActivate.invoke()

        private fun refreshVisuals() {
            val st = state
            background = theme.buttonStateDrawable(UiButtonVariant.BATTLE_COMMAND, st)
            bracketOverlay.drawable = theme.battleCornerBracketDrawable()
            bracketOverlay.isVisible = canSwitch && (st == UiControlState.SELECTED || st == UiControlState.HOVER)
        }
    }

    companion object {
        private fun createSampleFoe(): BattleCombatantView = BattleCombatantView(
            speciesKey = "mankey",
            nameEs = "Mankey",
            level = 24,
            isFemale = true,
            currentHp = 64,
            maxHp = 64,
            expFraction = 0f,
            caughtBefore = true,
        )

        private fun createSampleParty(): MutableList<BattleCombatantView> = mutableListOf(
            BattleCombatantView(
                speciesKey = "blastoise",
                nameEs = "Blastoise",
                level = 50,
                isFemale = true,
                currentHp = 129,
                maxHp = 154,
                expFraction = 1.0f,
                hasHeldItem = true,
                moves = listOf(
                    BattleMoveView(
                        id = "bite",
                        nameEs = "Mordisco",
                        typeKey = "dark",
                        category = BattleMoveCategory.PHYSICAL,
                        effectiveness = BattleEffectiveness.NOT_VERY,
                        currentPp = 25,
                        maxPp = 25,
                        powerText = "60",
                        accuracyText = "100",
                        descriptionEs = "Muerde al objetivo con afilados colmillos. Puede hacer retroceder al rival.",
                        notesEs = listOf("Hace contacto directo", "Bloqueable por Protección / Detección"),
                    ),
                    BattleMoveView(
                        id = "hydro_pump",
                        nameEs = "Hidrobomba",
                        typeKey = "water",
                        category = BattleMoveCategory.SPECIAL,
                        effectiveness = BattleEffectiveness.NEUTRAL,
                        currentPp = 4,
                        maxPp = 5,
                        powerText = "110",
                        accuracyText = "80",
                        descriptionEs = "Lanza una gran masa de agua a presión para atacar.",
                        notesEs = listOf(
                            "Potencia base x1,5 si el atacante comparte tipo",
                            "Bloqueable por Protección / Detección",
                            "Copiable por Mov. Espejo",
                        ),
                    ),
                    BattleMoveView(
                        id = "rain_dance",
                        nameEs = "Danza Lluvia",
                        typeKey = "water",
                        category = BattleMoveCategory.STATUS,
                        effectiveness = BattleEffectiveness.STATUS,
                        currentPp = 5,
                        maxPp = 5,
                        powerText = "—",
                        accuracyText = "—",
                        targetText = "Todo el campo",
                        descriptionEs = "Invoca lluvia durante cinco turnos que potencia los ataques de tipo Agua.",
                        notesEs = listOf("Debilita los ataques de tipo Fuego"),
                    ),
                    BattleMoveView(
                        id = "flash_cannon",
                        nameEs = "Foco Respl.",
                        typeKey = "steel",
                        category = BattleMoveCategory.SPECIAL,
                        effectiveness = BattleEffectiveness.NEUTRAL,
                        currentPp = 7,
                        maxPp = 10,
                        powerText = "80",
                        accuracyText = "100",
                        descriptionEs = "Concentra energía lumínica y la dispara. Puede bajar la Defensa Especial del rival.",
                        notesEs = listOf("Bloqueable por Protección / Detección"),
                    ),
                ),
            ),
            BattleCombatantView(
                speciesKey = "grovyle",
                nameEs = "Grovyle",
                level = 36,
                isFemale = false,
                currentHp = 98,
                maxHp = 110,
                expFraction = 0.35f,
                hasHeldItem = true,
                moves = listOf(
                    BattleMoveView("leaf_blade", "Hoja Aguda", "grass", BattleMoveCategory.PHYSICAL, BattleEffectiveness.NEUTRAL, 15, 15, "90", "100", descriptionEs = "Ataca con una hoja afilada con alto índice de golpe crítico."),
                    BattleMoveView("quick_attack", "Ataque Rápido", "normal", BattleMoveCategory.PHYSICAL, BattleEffectiveness.NEUTRAL, 30, 30, "40", "100", priorityText = "+1", descriptionEs = "Ataque veloz que suele golpear primero."),
                    BattleMoveView("pursuit", "Persecución", "dark", BattleMoveCategory.PHYSICAL, BattleEffectiveness.NOT_VERY, 20, 20, "40", "100", descriptionEs = "Daña el doble si el rival intenta cambiar de Pokémon."),
                    BattleMoveView("giga_drain", "Gigadrenado", "grass", BattleMoveCategory.SPECIAL, BattleEffectiveness.NEUTRAL, 10, 10, "75", "100", descriptionEs = "Absorbe energía y restaura la mitad del daño infligido."),
                ),
            ),
            BattleCombatantView(
                speciesKey = "swellow",
                nameEs = "Swellow",
                level = 32,
                isFemale = false,
                currentHp = 42,
                maxHp = 92,
                expFraction = 0.62f,
                statusKey = "par",
                hasHeldItem = true,
                moves = listOf(
                    BattleMoveView("aerial_ace", "Golpe Aéreo", "flying", BattleMoveCategory.PHYSICAL, BattleEffectiveness.SUPER, 20, 20, "60", "—", descriptionEs = "Ataque rapidísimo e ineludible que nunca falla."),
                    BattleMoveView("facade", "Imagen", "normal", BattleMoveCategory.PHYSICAL, BattleEffectiveness.NEUTRAL, 20, 20, "70", "100", descriptionEs = "Duplica su potencia si el usuario sufre un problema de estado."),
                    BattleMoveView("wing_attack", "Ataque Ala", "flying", BattleMoveCategory.PHYSICAL, BattleEffectiveness.SUPER, 35, 35, "60", "100", descriptionEs = "Golpea al objetivo con las alas desplegadas."),
                ),
            ),
            BattleCombatantView(
                speciesKey = "mudkip",
                nameEs = "Mudkip",
                level = 24,
                isFemale = false,
                currentHp = 66,
                maxHp = 66,
                expFraction = 0.48f,
                moves = listOf(
                    BattleMoveView("water_gun", "Pistola Agua", "water", BattleMoveCategory.SPECIAL, BattleEffectiveness.NEUTRAL, 25, 25, "40", "100", descriptionEs = "Dispara agua a presión contra el objetivo."),
                    BattleMoveView("mud_slap", "Bofetón Lodo", "ground", BattleMoveCategory.SPECIAL, BattleEffectiveness.NEUTRAL, 10, 10, "20", "100", descriptionEs = "Lanza barro a la cara y reduce la Precisión del objetivo."),
                ),
            ),
            BattleCombatantView(
                speciesKey = "ralts",
                nameEs = "Ralts",
                level = 20,
                isFemale = true,
                currentHp = 12,
                maxHp = 54,
                expFraction = 0.80f,
                statusKey = "env",
                hasHeldItem = true,
                moves = listOf(
                    BattleMoveView("confusion", "Confusión", "psychic", BattleMoveCategory.SPECIAL, BattleEffectiveness.SUPER, 25, 25, "50", "100", descriptionEs = "Débil ataque telequinético que puede confundir al objetivo."),
                    BattleMoveView("calm_mind", "Paz Mental", "psychic", BattleMoveCategory.STATUS, BattleEffectiveness.STATUS, 20, 20, "—", "—", targetText = "Usuario", descriptionEs = "Aumenta el Ataque Especial y la Defensa Especial."),
                ),
            ),
            BattleCombatantView(
                speciesKey = "torchic",
                nameEs = "Torchic",
                level = 28,
                isFemale = false,
                currentHp = 0,
                maxHp = 74,
                expFraction = 0.15f,
                statusKey = "deb",
                moves = listOf(
                    BattleMoveView("ember", "Ascuas", "fire", BattleMoveCategory.SPECIAL, BattleEffectiveness.NEUTRAL, 25, 25, "40", "100", descriptionEs = "Pequeñas llamas que pueden quemar al objetivo."),
                ),
            ),
        )

        private fun createSampleBattleBag(): MutableList<BattleBagItemView> = mutableListOf(
            BattleBagItemView("paralyze_heal", BattleBagCategory.MEDICINE, "Antiparalizar", "paralyze_heal", 2, "Medicina en espray que cura a un Pokémon paralizado."),
            BattleBagItemView("antidote", BattleBagCategory.MEDICINE, "Antídoto", "antidote", 2, "Medicina en espray que cura el envenenamiento de un Pokémon."),
            BattleBagItemView("full_heal", BattleBagCategory.MEDICINE, "Cura Total", "full_heal", 1, "Medicina en espray que cura cualquier problema de estado."),
            BattleBagItemView("awakening", BattleBagCategory.MEDICINE, "Despertar", "awakening", 2, "Medicina en espray que despierta a un Pokémon dormido."),
            BattleBagItemView("hyper_potion", BattleBagCategory.MEDICINE, "Hiperpoción", "hyper_potion", 1, "Medicina en espray que restaura 200 PS de un Pokémon."),
            BattleBagItemView("revive", BattleBagCategory.MEDICINE, "Revivir", "revive", 5, "Medicina que reanima a un Pokémon debilitado con la mitad de PS."),
            BattleBagItemView("poke_ball", BattleBagCategory.POKE_BALLS, "Poké Ball", "poke_ball", 125, "Dispositivo capsular que atrapa Pokémon salvajes (1.0x)."),
            BattleBagItemView("great_ball", BattleBagCategory.POKE_BALLS, "Superball", "great_ball", 9, "Poké Ball de alto rendimiento con ratio de captura 1.5x."),
            BattleBagItemView("ultra_ball", BattleBagCategory.POKE_BALLS, "Ultraball", "ultra_ball", 7, "Poké Ball de rendimiento excelente con ratio de captura 2.0x."),
            BattleBagItemView("x_attack", BattleBagCategory.BATTLE_ITEMS, "Ataque X", "x_attack", 1, "Aumenta el Ataque del Pokémon activo durante este combate."),
            BattleBagItemView("x_defend", BattleBagCategory.BATTLE_ITEMS, "Defensa X", "x_defend", 1, "Aumenta la Defensa del Pokémon activo durante este combate."),
            BattleBagItemView("oran_berry", BattleBagCategory.BERRIES, "Baya Aranja", "oran_berry", 3, "Baya curativa que restaura 10 PS al instante."),
            BattleBagItemView("pecha_berry", BattleBagCategory.BERRIES, "Baya Meloc", "pecha_berry", 2, "Baya dulce que cura el envenenamiento de un Pokémon."),
        )
    }
}
