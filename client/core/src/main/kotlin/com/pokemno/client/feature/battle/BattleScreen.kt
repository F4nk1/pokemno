package com.pokemno.client.feature.battle

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.ScreenAdapter
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.viewport.FitViewport
import com.pokemno.client.app.AppServices
import com.pokemno.client.domain.GameEvent
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.NinePatchInsets
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno
import kotlin.math.roundToInt

/**
 * Thin ScreenAdapter coordinating the unified-theme Battle UI:
 * - Default **Classic Hoenn**, live-switchable to **Cyberpunk Holo** (`references/UI.png`), **Phone**, **Techglass**
 * - Smooth left-panning **Combat Log** drawer (`BattleCombatLog`) with flush edge pull-tab
 * - **Two-step anti-misclick** Party Selector (`TwoStepSelectionState`) for mouse & keyboard
 * - Zero-rebuild **hover / lift / chevron / tick SFX** across all buttons
 * - Canonical **2:1 PBH pixel Type Badges** everywhere
 */
class BattleScreen(
    services: AppServices,
    private val onExitToWorld: () -> Unit,
) : ScreenAdapter() {
    private val uiSkin = services.skin
    private val state = services.state
    private val assets = services.assets
    private val uiAssets = services.uiAssets
    private val audio = services.audio
    private val ws = services.ws
    private val stage = Stage(FitViewport(1280f, 720f), services.batch)
    private val tooltips = FloatingTooltipOverlay(stage)
    private val shapeRenderer = ShapeRenderer()
    private val renderer = BattleRenderer(services.batch, state, services.maps, assets)

    private val opponentCardHolder = Table()
    private val playerCardHolder = Table()
    private val opponentSpriteHolder = Group()
    private val playerSpriteHolder = Group()
    private var opponentSpriteImg: Image? = null
    private var playerSpriteImg: Image? = null
    private val routeBadgeHolder = Table()
    private val bottomBar = Table()
    private val bottomDivider = Table()
    private val overlayHolder = Table().apply { setFillParent(true) }

    private val logLabel = Label("", uiSkin, "pixel-small").apply {
        setWrap(true)
        setAlignment(Align.topLeft)
    }
    private val logHintLabel = Label("", uiSkin, "pixel-tiny").apply {
        color = Color(0.85f, 0.90f, 0.88f, 0.78f)
    }
    private val actionsContainer = Table()

    private val combatLog = BattleCombatLog(uiSkin, uiAssets, audio, state.battleUiConfig, state.battleKeybinds)
    private val fx = BattleFxState()
    private var lastOppSpeciesId = -1
    private var lastPlayerSpeciesId = -1
    private var lastOppFormId = ""
    private var lastPlayerFormId = ""
    private var exited = false
    private val deferredMovePrompts = ArrayDeque<GameEvent.MoveLearnPrompted>()

    // Overlay & two-step selection state
    private var activeOverlay: String = "none" // "none" | "party" | "party_item" | "bag" | "move_target" | "config"
    private var partyForced = false
    private val partySelection = TwoStepSelectionState()
    private var activeBagPocket = "medicine"
    private var pendingBagItem: Pokemno.ItemView? = null
    private var pendingItemTargetMon: Pokemno.PokemonView? = null
    private var overlayFocusIndex = 0
    private var waitingRebindAction: BattleInputAction? = null
    private var configKeyConsumer: ((Int) -> Boolean)? = null

    private var playerPlacement: SpritePlacement = BattleLayoutModel.computeSinglesPair(state.showOverworldInBattle, state.battleUiConfig).first
    private var opponentPlacement: SpritePlacement = BattleLayoutModel.computeSinglesPair(state.showOverworldInBattle, state.battleUiConfig).second

    private val menus: BattleMenus = BattleMenus(
        skin = uiSkin,
        state = state,
        uiAssets = uiAssets,
        audio = audio,
        ws = ws,
        tooltips = tooltips,
        container = actionsContainer,
        onExitBattle = {
            while (deferredMovePrompts.isNotEmpty()) state.pendingEvents.add(deferredMovePrompts.removeFirst())
            state.activeBattle = null
            exited = true
            onExitToWorld()
        },
        onRefreshMenu = { (timeline.displayedState ?: state.activeBattle)?.let { menus.rebuild(it, false) } },
        onSendAction = { (timeline.displayedState ?: state.activeBattle)?.let { menus.rebuild(it, true) } },
        onOpenBagOverlay = { openBagOverlay() },
        onOpenPartyOverlay = { forced -> openPartyOverlay(forced = forced, itemTarget = null) },
    )

    private val timeline: BattleTimeline = BattleTimeline(
        animSpeedProvider = { state.battleAnimSpeed },
        textSpeedProvider = { state.textSpeed },
        listener = createTimelineListener(),
    )

    init {
        Gdx.input.inputProcessor = stage
        recomputePlacements()
        buildLayout()
        applyBottomBarTheme()
        val initial = state.activeBattle
        if (initial != null) initializeFirstState(initial)
        else audio.playMusicById("MUS_VS_WILD")
    }

    private fun recomputePlacements() {
        val (p, o) = BattleLayoutModel.computeSinglesPair(state.showOverworldInBattle, state.battleUiConfig)
        playerPlacement = p
        opponentPlacement = o
        playerSpriteHolder.setSize(p.size, p.size)
        playerSpriteHolder.setPosition(p.x, p.y)
        playerSpriteImg?.setSize(p.size, p.size)
        opponentSpriteHolder.setSize(o.size, o.size)
        opponentSpriteHolder.setPosition(o.x, o.y)
        opponentSpriteImg?.setSize(o.size, o.size)
    }

    private fun applyBottomBarTheme() {
        val spec = uiAssets.themeManifest().themeById(state.battleUiConfig.unifiedThemeId)
        val bg = uiAssets.svgNinePatch(spec.dialogBoxSvg, 64, 32, NinePatchInsets(10, 10, 10, 10))
            ?: uiSkin.getDrawable("hud-pill")
        bottomBar.background = bg
        val isCyber = spec.id == "cyberpunk"
        logLabel.style = uiSkin.get(if (isCyber) "pixel-dark-small" else "pixel-small", Label.LabelStyle::class.java)
        logLabel.color = if (isCyber) Color.valueOf(spec.bodyTextHex) else Color.WHITE
        logHintLabel.color = if (isCyber) Color.valueOf(spec.mutedTextHex) else Color(0.85f, 0.90f, 0.88f, 0.78f)
        val accent = Color.valueOf(spec.accentHex)
        bottomDivider.background = UiTheme.solidDrawable(Color(accent.r, accent.g, accent.b, if (isCyber) 0.40f else 0.50f))
    }

    private fun refreshThemeVisuals() {
        recomputePlacements()
        applyBottomBarTheme()
        combatLog.applyConfig()
        val bs = timeline.displayedState ?: state.activeBattle
        if (bs != null) {
            BattleCards.updateRouteBadge(uiSkin, routeBadgeHolder, bs)
            BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, opponentCardHolder, bs.opponentMon, false, bs, tooltips, timeline.visOppHp.roundToInt(), timeline.visOppMaxHp)
            BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, playerCardHolder, bs.playerMon, true, bs, tooltips, timeline.visPlayerHp.roundToInt(), timeline.visPlayerMaxHp, timeline.visPlayerExp.roundToInt(), timeline.visPlayerExpMax)
            menus.rebuild(bs, timeline.isAnimating())
        }
    }

    private fun createTimelineListener() = object : BattleTimelineListener {
        override fun onLogTextChanged(text: String) = logLabel.setText(text)
        override fun onHintChanged(hint: String) = logHintLabel.setText(hint)
        override fun onIntroSlideProgress(progress: Float) { fx.introSlideProgress = progress }
        override fun onFaintProgress(side: String, progress: Float) {
            if (side == "opponent") fx.faintDropOpponent = progress else fx.faintDropPlayer = progress
        }
        override fun onHpVisualUpdate(side: String, hpInt: Int, maxHp: Int) {
            val st = timeline.displayedState ?: timeline.pendingFinalState ?: return
            if (side == "opponent") {
                BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, opponentCardHolder, st.opponentMon, false, st, tooltips, hpInt, maxHp)
            } else {
                BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, playerCardHolder, st.playerMon, true, st, tooltips, hpInt, maxHp, timeline.visPlayerExp.roundToInt(), timeline.visPlayerExpMax)
            }
        }
        override fun onExpVisualUpdate(expInt: Int, expMax: Int) {
            val st = timeline.pendingFinalState ?: timeline.displayedState ?: return
            BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, playerCardHolder, st.playerMon, true, st, tooltips, timeline.visPlayerHp.roundToInt(), timeline.visPlayerMaxHp, expInt, expMax)
        }
        override fun onCatchAbsorb() {
            fx.oppHiddenInBall = true
            fx.flashColor = Color(1f, 0.92f, 0.85f, 1f)
            fx.flashAlpha = 0.25f
        }
        override fun onCatchWobble(wobbleIndex: Int) = audio.playSfx("wobble", 0.85f)
        override fun onCatchResult(caught: Boolean) {
            if (caught) {
                audio.playSfx("caught"); fx.flashColor = UiTheme.gold; fx.flashAlpha = 0.38f
            } else {
                fx.oppHiddenInBall = false; audio.playSfx("switch"); fx.flashColor = Color.WHITE; fx.flashAlpha = 0.28f
            }
        }
        override fun onBeatStarted(beat: BattleBeat, currentState: Pokemno.BattleState?, pendingFinal: Pokemno.BattleState?) {
            val curTurn = (currentState ?: pendingFinal)?.turn ?: 1
            combatLog.recordBeat(beat, curTurn)
            renderer.applyBeatFx(
                beat = beat,
                cur = currentState ?: pendingFinal,
                pendingFinal = pendingFinal,
                fx = fx,
                audio = audio,
                speedScale = timeline.speedScale(),
                onMegaRefresh = { fs ->
                    playerSpriteImg = BattleCards.rebuildSprite(uiSkin, assets, playerSpriteHolder, fs.playerMon, "back", playerPlacement.size)
                    opponentSpriteImg = BattleCards.rebuildSprite(uiSkin, assets, opponentSpriteHolder, fs.opponentMon, "front", opponentPlacement.size)
                },
                onSwitchRefresh = { side, fs ->
                    if (side == "opponent") {
                        opponentSpriteImg = BattleCards.rebuildSprite(uiSkin, assets, opponentSpriteHolder, fs.opponentMon, "front", opponentPlacement.size)
                        BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, opponentCardHolder, fs.opponentMon, false, fs, tooltips, timeline.visOppHp.roundToInt(), timeline.visOppMaxHp)
                    } else {
                        playerSpriteImg = BattleCards.rebuildSprite(uiSkin, assets, playerSpriteHolder, fs.playerMon, "back", playerPlacement.size)
                        BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, playerCardHolder, fs.playerMon, true, fs, tooltips, timeline.visPlayerHp.roundToInt(), timeline.visPlayerMaxHp, timeline.visPlayerExp.roundToInt(), timeline.visPlayerExpMax)
                    }
                },
            )
        }
        override fun onCommitFinalState(state: Pokemno.BattleState) = commitFinalState(state)
    }

    private fun playBattleMusic(bs: Pokemno.BattleState) {
        val mus = bs.musicId.ifBlank {
            when (bs.kind) {
                Pokemno.BattleKind.BATTLE_KIND_TRAINER -> "MUS_VS_TRAINER"
                Pokemno.BattleKind.BATTLE_KIND_PVP -> "MUS_VS_GYM_LEADER"
                else -> "MUS_VS_WILD"
            }
        }
        audio.playMusicById(mus)
    }

    private fun buildLayout() {
        stage.addActor(opponentSpriteHolder)
        stage.addActor(playerSpriteHolder)

        val root = Table().apply { setFillParent(true); pad(18f, 20f, 12f, 20f) }
        stage.addActor(root)

        val topRow = Table()
        topRow.add(opponentCardHolder).width(365f).left().top().padLeft(10f)
        topRow.add().expandX()
        val rightTop = Table()
        rightTop.add(routeBadgeHolder).right().top().padRight(8f)
        val gearActor = BattleUiWidgets.buildHoverIconButton(
            uiAssets = uiAssets,
            audio = audio,
            idleSvg = "ui/battle/battle_btn_config.svg",
            hoverSvg = "ui/battle/battle_btn_config_hover.svg",
            w = 34,
            h = 34,
            onHoverEnter = { anchor ->
                tooltips.showBelow(
                    anchor,
                    FloatingTooltipOverlay.buildDarkKeybindPill(
                        uiSkin,
                        "Configuración UI",
                        state.battleKeybinds.shortKeycap(BattleInputAction.CONFIG),
                        "Temas, sprites y atajos",
                    ),
                )
            },
            onHoverExit = { anchor -> tooltips.hideIfAnchor(anchor) },
            onClick = { tooltips.hide(); openConfigModal() },
        )
        rightTop.add(gearActor).size(34f, 34f).top()
        topRow.add(rightTop).right().top()
        root.add(topRow).expandX().fillX().row()

        val midRow = Table()
        midRow.add().expand()
        midRow.add(playerCardHolder).width(385f).right().bottom().padRight(10f).padBottom(6f)
        root.add(midRow).expand().fill().row()

        bottomBar.pad(10f, 16f, 10f, 16f)
        val logBox = Table().apply {
            top().left()
            touchable = Touchable.enabled
            add(logLabel).expand().fill().top().left().row()
            add(logHintLabel).right().bottom()
            addListener(object : ClickListener() {
                override fun clicked(event: InputEvent?, x: Float, y: Float) = timeline.fastForwardCurrentBeat()
            })
        }
        bottomBar.add(logBox).width(440f).height(114f).padRight(14f)
        bottomBar.add(bottomDivider).width(2f).height(100f).padRight(14f)
        bottomBar.add(actionsContainer).expand().fill().height(114f)
        root.add(bottomBar).expandX().fillX()

        // Smooth left-panning combat log drawer (R12)
        stage.addActor(combatLog.root)
        // Floating overlays (Party Gadget, Vector Bag, Target Picker, Config Modal)
        stage.addActor(overlayHolder)
    }

    private fun closeOverlay() {
        tooltips.hide()
        overlayHolder.clear()
        activeOverlay = "none"
        partyForced = false
        partySelection.reset(0)
        pendingBagItem = null
        pendingItemTargetMon = null
        waitingRebindAction = null
        configKeyConsumer = null
        overlayFocusIndex = 0
    }

    private fun isPartyMonEligible(mon: Pokemno.PokemonView, activeMonId: String, item: Pokemno.ItemView?): Boolean =
        if (item != null) {
            when {
                item.isRevive -> mon.hp <= 0
                item.ppRestore > 0 -> mon.hp > 0 && mon.movesList.any { it.pp < it.maxPp }
                else -> mon.hp > 0 && (mon.hp < mon.maxHp || (mon.status.isNotBlank() && mon.status != "none"))
            }
        } else {
            mon.id != activeMonId && mon.hp > 0
        }

    private fun openPartyOverlay(forced: Boolean, itemTarget: Pokemno.ItemView?) {
        val bs = timeline.displayedState ?: state.activeBattle ?: return
        closeOverlay()
        activeOverlay = if (itemTarget != null) "party_item" else "party"
        partyForced = forced
        pendingBagItem = itemTarget
        val initialIdx = state.party.indexOfFirst { isPartyMonEligible(it, bs.playerMon.id, itemTarget) }.coerceAtLeast(0)
        partySelection.reset(initialIdx)
        rebuildPartyOverlay(bs)
    }

    private fun confirmPartyMon(bs: Pokemno.BattleState, mon: Pokemno.PokemonView, item: Pokemno.ItemView?) {
        if (item != null) {
            if (item.ppRestore > 0 && !item.ppAll) {
                openMoveTargetPicker(bs, item, mon)
            } else {
                closeOverlay()
                menus.actionPending = true
                menus.subMenu = "root"
                ws.sendBattleItem(bs.battleId, item.itemId, mon.id, -1)
                menus.rebuild(bs, true)
            }
        } else {
            closeOverlay()
            menus.actionPending = true
            menus.subMenu = "root"
            ws.sendSwitchPokemon(bs.battleId, mon.id)
            menus.rebuild(bs, true)
        }
    }

    private fun rebuildPartyOverlay(bs: Pokemno.BattleState) {
        overlayHolder.clear()
        val item = pendingBagItem
        val gadget = BattlePartyGadget.build(
            skin = uiSkin,
            assets = assets,
            uiAssets = uiAssets,
            audio = audio,
            themeId = state.battleUiConfig.effectivePartyThemeId(),
            party = state.party,
            activeMonId = bs.playerMon.id,
            opponentTypes = bs.opponentMon.typesList,
            forced = partyForced,
            itemTarget = item,
            selection = partySelection,
            onSelectionChanged = { rebuildPartyOverlay(bs) },
            onConfirmMon = { mon -> confirmPartyMon(bs, mon, item) },
            onClose = { if (item != null) openBagOverlay() else closeOverlay() },
        )
        overlayHolder.add(gadget).expand().fill()
        overlayHolder.toFront()
    }

    private fun openBagOverlay() {
        val bs = timeline.displayedState ?: state.activeBattle ?: return
        val isWild = bs.kind == Pokemno.BattleKind.BATTLE_KIND_WILD
        val totalBalls = state.bag.filter { it.isBall && it.quantity > 0 }.sumOf { it.quantity }
        if (activeBagPocket == "balls" && !isWild) activeBagPocket = "medicine"
        else if (isWild && bs.canCatch && totalBalls > 0 && activeOverlay == "none") activeBagPocket = "balls"
        closeOverlay()
        activeOverlay = "bag"
        overlayFocusIndex = 0
        rebuildBagOverlay(bs)
    }

    private fun rebuildBagOverlay(bs: Pokemno.BattleState) {
        overlayHolder.clear()
        val isWild = bs.kind == Pokemno.BattleKind.BATTLE_KIND_WILD
        val overlay = BattleBagOverlay.build(
            skin = uiSkin,
            uiAssets = uiAssets,
            audio = audio,
            tooltips = tooltips,
            unifiedThemeId = state.battleUiConfig.unifiedThemeId,
            bagStyleId = state.battleUiConfig.bagStyleId,
            activePocket = activeBagPocket,
            bag = state.bag,
            isWild = isWild,
            canCatch = bs.canCatch,
            focusedItemIndex = overlayFocusIndex,
            onPocketChanged = { pid ->
                activeBagPocket = pid
                overlayFocusIndex = 0
                rebuildBagOverlay(bs)
            },
            onSelectItem = { item ->
                when {
                    item.isBall -> {
                        closeOverlay(); menus.actionPending = true; menus.subMenu = "root"
                        ws.sendThrowBall(bs.battleId, item.itemId); menus.rebuild(bs, true)
                    }
                    item.battleStatBoost.isNotBlank() -> {
                        closeOverlay(); menus.actionPending = true; menus.subMenu = "root"
                        ws.sendBattleItem(bs.battleId, item.itemId, "", -1); menus.rebuild(bs, true)
                    }
                    else -> openPartyOverlay(forced = false, itemTarget = item)
                }
            },
            onClose = ::closeOverlay,
        )
        overlayHolder.add(overlay).expand().fill()
        overlayHolder.toFront()
    }

    private fun openMoveTargetPicker(bs: Pokemno.BattleState, item: Pokemno.ItemView, mon: Pokemno.PokemonView) {
        overlayHolder.clear()
        activeOverlay = "move_target"
        pendingBagItem = item
        pendingItemTargetMon = mon
        overlayFocusIndex = mon.movesList.indexOfFirst { it.pp < it.maxPp }.coerceAtLeast(0)
        val themeSpec = uiAssets.themeManifest().themeById(state.battleUiConfig.unifiedThemeId)
        val picker = BattleTargetPicker.buildMovePicker(
            skin = uiSkin,
            uiAssets = uiAssets,
            audio = audio,
            themeSpec = themeSpec,
            mon = mon,
            itemName = item.name,
            focusedIndex = overlayFocusIndex,
            onPickMove = { slot ->
                closeOverlay(); menus.actionPending = true; menus.subMenu = "root"
                ws.sendBattleItem(bs.battleId, item.itemId, mon.id, slot); menus.rebuild(bs, true)
            },
            onClose = { openPartyOverlay(forced = false, itemTarget = item) },
        )
        overlayHolder.add(picker).expand().fill()
        overlayHolder.toFront()
    }

    private fun openConfigModal() {
        if (activeOverlay == "config") {
            closeOverlay()
            return
        }
        closeOverlay()
        activeOverlay = "config"
        val (modal, consumer) = BattleConfigModal.build(
            skin = uiSkin,
            state = state,
            audio = audio,
            uiAssets = uiAssets,
            onConfigChanged = ::refreshThemeVisuals,
            onWaitingRebindChanged = { waitingRebindAction = it },
            onClose = ::closeOverlay,
        )
        configKeyConsumer = consumer
        overlayHolder.add(modal).expand().fill()
        overlayHolder.toFront()
    }

    private fun initializeFirstState(bs: Pokemno.BattleState) {
        combatLog.clear()
        timeline.initializeState(bs)
        fx.currentWeather = bs.weather.ifBlank { "none" }
        playBattleMusic(bs)
        lastOppSpeciesId = bs.opponentMon.speciesId; lastPlayerSpeciesId = bs.playerMon.speciesId
        lastOppFormId = bs.opponentMon.formId; lastPlayerFormId = bs.playerMon.formId
        BattleCards.updateRouteBadge(uiSkin, routeBadgeHolder, bs)
        BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, opponentCardHolder, bs.opponentMon, false, bs, tooltips, bs.opponentMon.hp, timeline.visOppMaxHp)
        BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, playerCardHolder, bs.playerMon, true, bs, tooltips, bs.playerMon.hp, timeline.visPlayerMaxHp, bs.playerMon.exp, timeline.visPlayerExpMax)
        opponentSpriteImg = BattleCards.rebuildSprite(uiSkin, assets, opponentSpriteHolder, bs.opponentMon, "front", opponentPlacement.size)
        playerSpriteImg = BattleCards.rebuildSprite(uiSkin, assets, playerSpriteHolder, bs.playerMon, "back", playerPlacement.size)
        renderer.bindOpponentAnimFrames(fx, bs.opponentMon)
        renderer.bindPlayerEntryStyle(fx, bs.playerMon)
        fx.introSlideProgress = 0f
        timeline.enqueueIntro(bs)
        menus.rebuild(bs, lockedByAnim = true)
    }

    private fun commitFinalState(bs: Pokemno.BattleState) {
        menus.actionPending = false
        if (bs.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_ONGOING) {
            closeOverlay()
            menus.subMenu = "root"
            menus.megaSelected = false
        } else if (bs.needsSwitch) {
            menus.subMenu = "root"
            menus.megaSelected = false
            openPartyOverlay(forced = true, itemTarget = null)
        }
        if (bs.megaAlreadyUsed) menus.megaSelected = false
        fx.currentWeather = bs.weather.ifBlank { "none" }

        if (bs.outcome == Pokemno.BattleOutcome.BATTLE_OUTCOME_WON || bs.outcome == Pokemno.BattleOutcome.BATTLE_OUTCOME_CAUGHT) {
            audio.playMusicById(
                when (bs.kind) {
                    Pokemno.BattleKind.BATTLE_KIND_TRAINER -> "MUS_VICTORY_TRAINER"
                    Pokemno.BattleKind.BATTLE_KIND_PVP -> "MUS_VICTORY_GYM_LEADER"
                    else -> "MUS_VICTORY_WILD"
                },
            )
        } else playBattleMusic(bs)

        if (bs.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_CAUGHT) fx.oppHiddenInBall = false
        if (bs.opponentMon.hp > 0) fx.faintDropOpponent = 0f
        if (bs.playerMon.hp > 0) fx.faintDropPlayer = 0f

        if (bs.opponentMon.speciesId != lastOppSpeciesId || bs.opponentMon.formId != lastOppFormId) {
            lastOppSpeciesId = bs.opponentMon.speciesId; lastOppFormId = bs.opponentMon.formId
            opponentSpriteImg = BattleCards.rebuildSprite(uiSkin, assets, opponentSpriteHolder, bs.opponentMon, "front", opponentPlacement.size)
            renderer.bindOpponentAnimFrames(fx, bs.opponentMon)
        }
        if (bs.playerMon.speciesId != lastPlayerSpeciesId || bs.playerMon.formId != lastPlayerFormId) {
            lastPlayerSpeciesId = bs.playerMon.speciesId; lastPlayerFormId = bs.playerMon.formId
            playerSpriteImg = BattleCards.rebuildSprite(uiSkin, assets, playerSpriteHolder, bs.playerMon, "back", playerPlacement.size)
            renderer.bindPlayerEntryStyle(fx, bs.playerMon)
        }

        BattleCards.updateRouteBadge(uiSkin, routeBadgeHolder, bs)
        BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, opponentCardHolder, bs.opponentMon, false, bs, tooltips, bs.opponentMon.hp, timeline.visOppMaxHp)
        BattleCards.rebuildPokemonCard(uiSkin, state, assets, uiAssets, playerCardHolder, bs.playerMon, true, bs, tooltips, bs.playerMon.hp, timeline.visPlayerMaxHp, bs.playerMon.exp, timeline.visPlayerExpMax)
        menus.rebuild(bs, lockedByAnim = false)
        logHintLabel.setText("")
    }

    private fun handleKeyboardInput() {
        val kb = state.battleKeybinds
        val consumer = configKeyConsumer
        if (activeOverlay == "config" && waitingRebindAction != null && consumer != null) {
            for (code in 0..255) {
                if (Gdx.input.isKeyJustPressed(code)) {
                    consumer(code)
                    return
                }
            }
            return
        }

        fun pressed(action: BattleInputAction): Boolean =
            kb.allKeysFor(action).any { Gdx.input.isKeyJustPressed(it) }

        if (pressed(BattleInputAction.TOGGLE_LOG)) {
            combatLog.toggle()
            return
        }
        if (pressed(BattleInputAction.CONFIG)) {
            openConfigModal()
            return
        }

        if (timeline.isAnimating()) {
            if (pressed(BattleInputAction.CONFIRM)) timeline.fastForwardCurrentBeat()
            return
        }

        val bs = timeline.displayedState ?: state.activeBattle ?: return
        if (bs.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_ONGOING) {
            if (pressed(BattleInputAction.CONFIRM) || pressed(BattleInputAction.SLOT_1)) menus.activateSlot(0, bs)
            return
        }

        if (activeOverlay == "config") {
            if (pressed(BattleInputAction.BACK)) closeOverlay()
            return
        }

        if (activeOverlay == "party" || activeOverlay == "party_item") {
            val size = state.party.size.coerceAtLeast(1)
            when {
                pressed(BattleInputAction.BACK) -> {
                    if (partySelection.onBack()) {
                        audio.playSfx("blip", 0.55f)
                        rebuildPartyOverlay(bs)
                    } else if (!partyForced) {
                        if (pendingBagItem != null) openBagOverlay() else closeOverlay()
                    }
                }
                pressed(BattleInputAction.UP) -> {
                    partySelection.onArrowMove(-1, size)
                    audio.playSfx("blip", 0.35f)
                    rebuildPartyOverlay(bs)
                }
                pressed(BattleInputAction.DOWN) -> {
                    partySelection.onArrowMove(1, size)
                    audio.playSfx("blip", 0.35f)
                    rebuildPartyOverlay(bs)
                }
                pressed(BattleInputAction.CONFIRM) -> {
                    val idx = partySelection.focusedIndex
                    val mon = state.party.getOrNull(idx) ?: return
                    val item = pendingBagItem
                    val eligible = isPartyMonEligible(mon, bs.playerMon.id, item)
                    if (partySelection.onPrimaryInteract(idx, eligible)) {
                        audio.playSfx("click", 0.8f)
                        confirmPartyMon(bs, mon, item)
                    } else {
                        audio.playSfx("blip", if (eligible) 0.72f else 0.35f)
                        rebuildPartyOverlay(bs)
                    }
                }
            }
            return
        }

        if (activeOverlay == "bag") {
            val isWild = bs.kind == Pokemno.BattleKind.BATTLE_KIND_WILD
            val pockets = uiAssets.themeManifest().bagById(state.battleUiConfig.bagStyleId).pockets
                .filter { isWild || it.id != "balls" }
            val items = BattleBagOverlay.filterItemsForPocket(state.bag, activeBagPocket, isWild)
            when {
                pressed(BattleInputAction.BACK) -> closeOverlay()
                pressed(BattleInputAction.LEFT) -> {
                    val curIdx = pockets.indexOfFirst { it.id == activeBagPocket }.coerceAtLeast(0)
                    activeBagPocket = pockets[(curIdx - 1 + pockets.size) % pockets.size].id
                    overlayFocusIndex = 0; rebuildBagOverlay(bs)
                }
                pressed(BattleInputAction.RIGHT) -> {
                    val curIdx = pockets.indexOfFirst { it.id == activeBagPocket }.coerceAtLeast(0)
                    activeBagPocket = pockets[(curIdx + 1) % pockets.size].id
                    overlayFocusIndex = 0; rebuildBagOverlay(bs)
                }
                pressed(BattleInputAction.UP) && items.isNotEmpty() -> {
                    overlayFocusIndex = (overlayFocusIndex - 1 + items.size) % items.size; rebuildBagOverlay(bs)
                }
                pressed(BattleInputAction.DOWN) && items.isNotEmpty() -> {
                    overlayFocusIndex = (overlayFocusIndex + 1) % items.size; rebuildBagOverlay(bs)
                }
                pressed(BattleInputAction.CONFIRM) && items.isNotEmpty() -> {
                    val item = items.getOrNull(overlayFocusIndex) ?: return
                    when {
                        item.isBall -> {
                            closeOverlay(); menus.actionPending = true; menus.subMenu = "root"
                            ws.sendThrowBall(bs.battleId, item.itemId); menus.rebuild(bs, true)
                        }
                        item.battleStatBoost.isNotBlank() -> {
                            closeOverlay(); menus.actionPending = true; menus.subMenu = "root"
                            ws.sendBattleItem(bs.battleId, item.itemId, "", -1); menus.rebuild(bs, true)
                        }
                        else -> openPartyOverlay(forced = false, itemTarget = item)
                    }
                }
            }
            return
        }

        if (activeOverlay == "move_target") {
            val mon = pendingItemTargetMon ?: return
            val item = pendingBagItem ?: return
            val sz = mon.movesList.size.coerceAtLeast(1)
            when {
                pressed(BattleInputAction.BACK) -> openPartyOverlay(forced = false, itemTarget = item)
                pressed(BattleInputAction.LEFT) || pressed(BattleInputAction.UP) -> {
                    overlayFocusIndex = (overlayFocusIndex - 1 + sz) % sz; openMoveTargetPicker(bs, item, mon)
                }
                pressed(BattleInputAction.RIGHT) || pressed(BattleInputAction.DOWN) -> {
                    overlayFocusIndex = (overlayFocusIndex + 1) % sz; openMoveTargetPicker(bs, item, mon)
                }
                pressed(BattleInputAction.CONFIRM) -> {
                    val mv = mon.movesList.getOrNull(overlayFocusIndex) ?: return
                    if (mv.pp < mv.maxPp) {
                        closeOverlay(); menus.actionPending = true; menus.subMenu = "root"
                        ws.sendBattleItem(bs.battleId, item.itemId, mon.id, mv.slot); menus.rebuild(bs, true)
                    }
                }
            }
            return
        }

        if (pressed(BattleInputAction.MEGA) && bs.playerMon.canMegaEvolve && !bs.playerMon.isMega && !bs.megaAlreadyUsed) {
            menus.megaSelected = !menus.megaSelected
            audio.playSfx("blip", 0.7f)
            menus.rebuild(bs, false)
            return
        }
        if (pressed(BattleInputAction.BACK) && menus.subMenu == "moves") {
            menus.subMenu = "root"; menus.focusIndex = 0; audio.playSfx("blip", 0.65f); menus.rebuild(bs, false); return
        }
        val directSlots = listOf(BattleInputAction.SLOT_1, BattleInputAction.SLOT_2, BattleInputAction.SLOT_3, BattleInputAction.SLOT_4)
        directSlots.forEachIndexed { i, act ->
            if (pressed(act)) { menus.activateSlot(i, bs); return }
        }
        var moved = false
        if (pressed(BattleInputAction.LEFT)) { menus.focusIndex = menus.focusIndex xor 1; moved = true }
        if (pressed(BattleInputAction.RIGHT)) { menus.focusIndex = menus.focusIndex xor 1; moved = true }
        if (pressed(BattleInputAction.UP)) { menus.focusIndex = menus.focusIndex xor 2; moved = true }
        if (pressed(BattleInputAction.DOWN)) { menus.focusIndex = menus.focusIndex xor 2; moved = true }
        if (moved) {
            audio.playSfx("blip", 0.45f)
            menus.rebuild(bs, false)
            return
        }
        if (pressed(BattleInputAction.CONFIRM)) {
            menus.activateSlot(menus.focusIndex, bs)
        }
    }

    override fun render(delta: Float) {
        fx.animTime += delta
        if (fx.introFadeAlpha > 0f) fx.introFadeAlpha = (fx.introFadeAlpha - delta * 2.8f).coerceAtLeast(0f)

        drainEvents()
        if (exited) return

        handleKeyboardInput()
        combatLog.update(delta)
        timeline.update(delta)
        renderer.updateSpriteTransforms(delta, fx, opponentSpriteImg, playerSpriteImg, timeline.currentBeat, timeline.beatElapsed, timeline.speedScale())

        Gdx.gl.glClearColor(0.03f, 0.05f, 0.08f, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)

        renderer.renderBackdrop(shapeRenderer, stage.camera.combined, playerPlacement, opponentPlacement)
        stage.act(delta)
        stage.draw()
        renderer.renderBattleFx(shapeRenderer, stage.camera.combined, fx, timeline.currentBeat, timeline.beatElapsed, timeline.speedScale(), playerPlacement, opponentPlacement)
        renderer.renderScreenFlashes(shapeRenderer, stage.camera.combined, fx, delta)
    }

    private fun drainEvents() {
        while (true) {
            val ev = state.pendingEvents.poll() ?: break
            when (ev) {
                is GameEvent.BattleUpdated -> {
                    menus.actionPending = false
                    if (timeline.enqueueStateUpdate(ev.state)) menus.rebuild(ev.state, lockedByAnim = true)
                    else { timeline.initializeState(ev.state); commitFinalState(ev.state) }
                }
                is GameEvent.MoveLearnPrompted -> deferredMovePrompts.addLast(ev)
                is GameEvent.DialogReceived -> timeline.enqueueMessage(ev.text)
                is GameEvent.ErrorReceived -> {
                    menus.actionPending = false
                    combatLog.recordSystem(ev.message)
                    timeline.startTypewriterText(ev.message)
                    (timeline.displayedState ?: state.activeBattle)?.let { menus.rebuild(it, timeline.isAnimating()) }
                }
                is GameEvent.ConnectionChanged -> {
                    if (!ev.connected) {
                        menus.actionPending = false
                        val msg = "Conexión interrumpida: ${ev.detail}. Reconectando..."
                        combatLog.recordSystem(msg)
                        timeline.startTypewriterText(msg)
                        (timeline.displayedState ?: state.activeBattle)?.let { menus.rebuild(it, false) }
                    } else {
                        combatLog.recordSystem("Conexión restablecida.")
                        timeline.startTypewriterText("Conexión restablecida.")
                    }
                }
                else -> Unit
            }
        }
    }

    override fun resize(width: Int, height: Int) = stage.viewport.update(width, height, true)

    override fun dispose() {
        shapeRenderer.dispose()
        stage.dispose()
    }
}
