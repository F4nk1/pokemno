package com.pokemno.client.feature.battle

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.Input
import com.badlogic.gdx.ScreenAdapter
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.viewport.FitViewport
import com.pokemno.client.app.AssetStore
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameEvent
import com.pokemno.client.domain.GameState
import com.pokemno.client.feature.world.MapPack
import com.pokemno.client.net.WsProtobufClient
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno
import kotlin.math.roundToInt

/** Thin ScreenAdapter glue composing [BattleTimeline], [BattleRenderer], [BattleCards], and [BattleMenus]. */
class BattleScreen(
    batch: SpriteBatch,
    private val skin: Skin,
    private val state: GameState,
    ws: WsProtobufClient,
    maps: MapPack,
    private val assets: AssetStore,
    private val audio: AudioManager,
    private val onExitToWorld: () -> Unit,
) : ScreenAdapter() {
    private val stage = Stage(FitViewport(1280f, 720f), batch)
    private val tooltips = FloatingTooltipOverlay(stage)
    private val shapeRenderer = ShapeRenderer()
    private val renderer = BattleRenderer(batch, state, maps, assets)

    private val opponentCardHolder = Table()
    private val playerCardHolder = Table()
    private val opponentSpriteHolder = Group()
    private val playerSpriteHolder = Group()
    private var opponentSpriteImg: Image? = null
    private var playerSpriteImg: Image? = null
    private val routeBadgeHolder = Table()
    private val logLabel = Label("", skin, "secondary").apply {
        setWrap(true)
        setAlignment(Align.topLeft)
    }
    private val logHintLabel = Label("", skin, "tiny").apply {
        color = Color(0.75f, 0.82f, 0.90f, 0.72f)
    }
    private val actionsContainer = Table()

    private val fx = BattleFxState()
    private var lastOppSpeciesId = -1
    private var lastPlayerSpeciesId = -1
    private var lastOppFormId = ""
    private var lastPlayerFormId = ""
    private var exited = false
    private val deferredMovePrompts = ArrayDeque<GameEvent.MoveLearnPrompted>()

    private val menus: BattleMenus = BattleMenus(
        skin = skin,
        state = state,
        assets = assets,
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
    )

    private val timeline: BattleTimeline = BattleTimeline(
        animSpeedProvider = { state.battleAnimSpeed },
        textSpeedProvider = { state.textSpeed },
        listener = createTimelineListener(),
    )

    init {
        Gdx.input.inputProcessor = stage
        buildLayout()
        val initial = state.activeBattle
        if (initial != null) initializeFirstState(initial)
        else audio.playMusicById("MUS_VS_WILD")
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
                BattleCards.rebuildPokemonCard(skin, state, assets, opponentCardHolder, st.opponentMon, false, st, hpInt, maxHp)
            } else {
                BattleCards.rebuildPokemonCard(skin, state, assets, playerCardHolder, st.playerMon, true, st, hpInt, maxHp, timeline.visPlayerExp.roundToInt(), timeline.visPlayerExpMax)
            }
        }
        override fun onExpVisualUpdate(expInt: Int, expMax: Int) {
            val st = timeline.pendingFinalState ?: timeline.displayedState ?: return
            BattleCards.rebuildPokemonCard(skin, state, assets, playerCardHolder, st.playerMon, true, st, timeline.visPlayerHp.roundToInt(), timeline.visPlayerMaxHp, expInt, expMax)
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
            renderer.applyBeatFx(
                beat = beat,
                cur = currentState ?: pendingFinal,
                pendingFinal = pendingFinal,
                fx = fx,
                audio = audio,
                speedScale = timeline.speedScale(),
                onMegaRefresh = { fs ->
                    playerSpriteImg = BattleCards.rebuildSprite(skin, assets, playerSpriteHolder, fs.playerMon, "back", 215f)
                    opponentSpriteImg = BattleCards.rebuildSprite(skin, assets, opponentSpriteHolder, fs.opponentMon, "front", 190f)
                },
                onSwitchRefresh = { side, fs ->
                    if (side == "opponent") {
                        opponentSpriteImg = BattleCards.rebuildSprite(skin, assets, opponentSpriteHolder, fs.opponentMon, "front", 190f)
                        BattleCards.rebuildPokemonCard(skin, state, assets, opponentCardHolder, fs.opponentMon, false, fs, timeline.visOppHp.roundToInt(), timeline.visOppMaxHp)
                    } else {
                        playerSpriteImg = BattleCards.rebuildSprite(skin, assets, playerSpriteHolder, fs.playerMon, "back", 215f)
                        BattleCards.rebuildPokemonCard(skin, state, assets, playerCardHolder, fs.playerMon, true, fs, timeline.visPlayerHp.roundToInt(), timeline.visPlayerMaxHp, timeline.visPlayerExp.roundToInt(), timeline.visPlayerExpMax)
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
        val root = Table().apply { setFillParent(true); pad(32f, 56f, 16f, 56f) }
        stage.addActor(root)

        val topRow = Table()
        topRow.add(opponentCardHolder).width(355f).left().top()
        topRow.add().expandX()
        topRow.add(routeBadgeHolder).right().top()
        root.add(topRow).expandX().fillX().padBottom(2f).row()

        val arena = Table()
        arena.add(playerSpriteHolder).size(220f).left().bottom().padLeft(130f).padBottom(2f)
        arena.add().expandX()
        arena.add(opponentSpriteHolder).size(200f).right().top().padRight(135f).padTop(2f)
        root.add(arena).expand().fill().row()

        val playerInfoRow = Table()
        playerInfoRow.add().expandX()
        playerInfoRow.add(playerCardHolder).width(385f).right().bottom().padBottom(8f)
        root.add(playerInfoRow).expandX().fillX().row()

        val bottomBar = Table().apply { background = skin.getDrawable("hud-pill"); pad(10f, 16f, 10f, 16f) }
        val logBox = Table().apply {
            top().left()
            touchable = Touchable.enabled
            add(logLabel).expand().fill().top().left().row()
            add(logHintLabel).right().bottom()
            addListener(object : ClickListener() {
                override fun clicked(event: InputEvent?, x: Float, y: Float) = timeline.fastForwardCurrentBeat()
            })
        }
        bottomBar.add(logBox).width(390f).height(118f).padRight(14f)
        bottomBar.add(Table().apply { background = skin.getDrawable("divider") }).width(1f).height(106f).padRight(14f)
        bottomBar.add(actionsContainer).expand().fill().height(118f)
        root.add(bottomBar).expandX().fillX()
    }

    private fun initializeFirstState(bs: Pokemno.BattleState) {
        timeline.initializeState(bs)
        fx.currentWeather = bs.weather.ifBlank { "none" }
        playBattleMusic(bs)
        lastOppSpeciesId = bs.opponentMon.speciesId; lastPlayerSpeciesId = bs.playerMon.speciesId
        lastOppFormId = bs.opponentMon.formId; lastPlayerFormId = bs.playerMon.formId
        BattleCards.updateRouteBadge(skin, routeBadgeHolder, bs)
        BattleCards.rebuildPokemonCard(skin, state, assets, opponentCardHolder, bs.opponentMon, false, bs, bs.opponentMon.hp, timeline.visOppMaxHp)
        BattleCards.rebuildPokemonCard(skin, state, assets, playerCardHolder, bs.playerMon, true, bs, bs.playerMon.hp, timeline.visPlayerMaxHp, bs.playerMon.exp, timeline.visPlayerExpMax)
        opponentSpriteImg = BattleCards.rebuildSprite(skin, assets, opponentSpriteHolder, bs.opponentMon, "front", 190f)
        playerSpriteImg = BattleCards.rebuildSprite(skin, assets, playerSpriteHolder, bs.playerMon, "back", 215f)
        fx.introSlideProgress = 0f
        timeline.enqueueIntro(bs)
        menus.rebuild(bs, lockedByAnim = true)
    }

    private fun commitFinalState(bs: Pokemno.BattleState) {
        menus.actionPending = false
        if (bs.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_ONGOING) { menus.subMenu = "root"; menus.megaSelected = false }
        else if (bs.needsSwitch) { menus.subMenu = "party"; menus.megaSelected = false }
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
            opponentSpriteImg = BattleCards.rebuildSprite(skin, assets, opponentSpriteHolder, bs.opponentMon, "front", 190f)
        }
        if (bs.playerMon.speciesId != lastPlayerSpeciesId || bs.playerMon.formId != lastPlayerFormId) {
            lastPlayerSpeciesId = bs.playerMon.speciesId; lastPlayerFormId = bs.playerMon.formId
            playerSpriteImg = BattleCards.rebuildSprite(skin, assets, playerSpriteHolder, bs.playerMon, "back", 215f)
        }

        BattleCards.updateRouteBadge(skin, routeBadgeHolder, bs)
        BattleCards.rebuildPokemonCard(skin, state, assets, opponentCardHolder, bs.opponentMon, false, bs, bs.opponentMon.hp, timeline.visOppMaxHp)
        BattleCards.rebuildPokemonCard(skin, state, assets, playerCardHolder, bs.playerMon, true, bs, bs.playerMon.hp, timeline.visPlayerMaxHp, bs.playerMon.exp, timeline.visPlayerExpMax)
        menus.rebuild(bs, lockedByAnim = false)
        logHintLabel.setText("")
    }

    override fun render(delta: Float) {
        fx.animTime += delta
        if (fx.introFadeAlpha > 0f) fx.introFadeAlpha = (fx.introFadeAlpha - delta * 2.8f).coerceAtLeast(0f)

        drainEvents()
        if (exited) return

        if (timeline.isAnimating() && (Gdx.input.isKeyJustPressed(Input.Keys.SPACE) || Gdx.input.isKeyJustPressed(Input.Keys.ENTER) || Gdx.input.isKeyJustPressed(Input.Keys.E))) {
            timeline.fastForwardCurrentBeat()
        }

        timeline.update(delta)
        renderer.updateSpriteTransforms(delta, fx, opponentSpriteImg, playerSpriteImg)

        Gdx.gl.glClearColor(0.03f, 0.05f, 0.08f, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)

        renderer.renderBackdrop(shapeRenderer, stage.camera.combined)
        stage.act(delta)
        stage.draw()
        renderer.renderBattleFx(shapeRenderer, stage.camera.combined, fx, timeline.currentBeat, timeline.beatElapsed, timeline.speedScale())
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
                    timeline.startTypewriterText(ev.message)
                    (timeline.displayedState ?: state.activeBattle)?.let { menus.rebuild(it, timeline.isAnimating()) }
                }
                is GameEvent.ConnectionChanged -> {
                    if (!ev.connected) {
                        menus.actionPending = false
                        timeline.startTypewriterText("Conexión interrumpida: ${ev.detail}. Reconectando...")
                        (timeline.displayedState ?: state.activeBattle)?.let { menus.rebuild(it, false) }
                    } else timeline.startTypewriterText("Conexión restablecida.")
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
