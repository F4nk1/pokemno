package com.pokemno.client.screen

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.Input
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
import com.pokemno.client.PokemnoGame
import com.pokemno.client.state.GameEvent
import com.pokemno.client.ui.FloatingTooltipOverlay
import pokemno.v1.Pokemno
import kotlin.math.PI
import kotlin.math.roundToInt
import kotlin.math.sin

class BattleScreen(private val game: PokemnoGame) : ScreenAdapter() {
    private val stage = Stage(FitViewport(1280f, 720f), game.batch)
    private val tooltips = FloatingTooltipOverlay(stage)
    private val shapeRenderer = ShapeRenderer()

    private val opponentCardHolder = Table()
    private val playerCardHolder = Table()
    private val opponentSpriteHolder = Group()
    private val playerSpriteHolder = Group()
    private var opponentSpriteImg: Image? = null
    private var playerSpriteImg: Image? = null
    private val routeBadgeHolder = Table()
    private val logLabel = Label("", game.skin, "secondary").apply {
        setWrap(true)
        setAlignment(Align.topLeft)
    }
    private val logHintLabel = Label("", game.skin, "tiny").apply {
        color = Color(0.75f, 0.82f, 0.90f, 0.72f)
    }
    private val actionsContainer = Table()
    private val bottomBar = Table()

    private val fx = BattleFxState()
    private var lastOppSpeciesId = -1
    private var lastPlayerSpeciesId = -1
    private var lastOppFormId = ""
    private var lastPlayerFormId = ""
    private val deferredMovePrompts = ArrayDeque<GameEvent.MoveLearnPrompted>()

    private val menus: BattleActionMenus = BattleActionMenus(
        game = game,
        tooltips = tooltips,
        container = actionsContainer,
        onExitBattle = {
            while (deferredMovePrompts.isNotEmpty()) {
                game.state.pendingEvents.add(deferredMovePrompts.removeFirst())
            }
            game.state.activeBattle = null
            game.showWorldScreen()
        },
        onRefreshMenu = {
            (director.displayedState ?: game.state.activeBattle)?.let { menus.rebuild(it, false) }
        },
        onSendAction = {
            (director.displayedState ?: game.state.activeBattle)?.let { menus.rebuild(it, true) }
        },
    )

    private val director: BattleDirector = BattleDirector(
        game = game,
        fx = fx,
        logLabel = logLabel,
        logHintLabel = logHintLabel,
        onCommitFinalState = ::commitFinalState,
        onHpVisualUpdate = { side, hpInt, maxHp ->
            val st = director.displayedState ?: director.pendingFinalState ?: return@BattleDirector
            if (side == "opponent") {
                BattleHudWidgets.rebuildPokemonCard(game, opponentCardHolder, st.opponentMon, false, st, hpInt, maxHp)
            } else {
                BattleHudWidgets.rebuildPokemonCard(game, playerCardHolder, st.playerMon, true, st, hpInt, maxHp, director.visPlayerExp.roundToInt(), director.visPlayerExpMax)
            }
        },
        onExpVisualUpdate = { expInt, expMax ->
            val st = director.pendingFinalState ?: director.displayedState ?: return@BattleDirector
            BattleHudWidgets.rebuildPokemonCard(game, playerCardHolder, st.playerMon, true, st, director.visPlayerHp.roundToInt(), director.visPlayerMaxHp, expInt, expMax)
        },
        onMegaSpritesRefresh = { fs ->
            playerSpriteImg = BattleHudWidgets.rebuildSprite(game, playerSpriteHolder, fs.playerMon, "back", 215f)
            opponentSpriteImg = BattleHudWidgets.rebuildSprite(game, opponentSpriteHolder, fs.opponentMon, "front", 190f)
        },
        onSwitchRefresh = { side, fs ->
            if (side == "opponent") {
                opponentSpriteImg = BattleHudWidgets.rebuildSprite(game, opponentSpriteHolder, fs.opponentMon, "front", 190f)
                BattleHudWidgets.rebuildPokemonCard(game, opponentCardHolder, fs.opponentMon, false, fs, director.visOppHp.roundToInt(), director.visOppMaxHp)
            } else {
                playerSpriteImg = BattleHudWidgets.rebuildSprite(game, playerSpriteHolder, fs.playerMon, "back", 215f)
                BattleHudWidgets.rebuildPokemonCard(game, playerCardHolder, fs.playerMon, true, fs, director.visPlayerHp.roundToInt(), director.visPlayerMaxHp, director.visPlayerExp.roundToInt(), director.visPlayerExpMax)
            }
        },
    )

    init {
        Gdx.input.inputProcessor = stage
        buildLayout()
        val initial = game.state.activeBattle
        if (initial != null) initializeFirstState(initial)
        else game.audio.playMusicById("MUS_VS_WILD")
    }

    private fun playBattleMusic(state: Pokemno.BattleState) {
        val mus = state.musicId.ifBlank {
            when (state.kind) {
                Pokemno.BattleKind.BATTLE_KIND_TRAINER -> "MUS_VS_TRAINER"
                Pokemno.BattleKind.BATTLE_KIND_PVP -> "MUS_VS_GYM_LEADER"
                else -> "MUS_VS_WILD"
            }
        }
        game.audio.playMusicById(mus)
    }

    private fun buildLayout() {
        val root = Table().apply {
            setFillParent(true)
            pad(32f, 56f, 16f, 56f)
        }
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

        bottomBar.apply {
            background = game.skin.getDrawable("hud-pill")
            pad(10f, 16f, 10f, 16f)
        }
        val logBox = Table().apply {
            top().left()
            touchable = Touchable.enabled
            add(logLabel).expand().fill().top().left().row()
            add(logHintLabel).right().bottom()
            addListener(object : ClickListener() {
                override fun clicked(event: InputEvent?, x: Float, y: Float) {
                    director.fastForwardCurrentBeat()
                }
            })
        }
        bottomBar.add(logBox).width(390f).height(118f).padRight(14f)
        bottomBar.add(Table().apply { background = game.skin.getDrawable("divider") }).width(1f).height(106f).padRight(14f)
        bottomBar.add(actionsContainer).expand().fill().height(118f)
        root.add(bottomBar).expandX().fillX()
    }

    private fun initializeFirstState(state: Pokemno.BattleState) {
        director.displayedState = state
        director.pendingFinalState = state
        fx.currentWeather = state.weather.ifBlank { "none" }
        playBattleMusic(state)

        director.visPlayerHp = state.playerMon.hp.toFloat()
        director.visPlayerMaxHp = state.playerMon.maxHp.coerceAtLeast(1)
        director.visOppHp = state.opponentMon.hp.toFloat()
        director.visOppMaxHp = state.opponentMon.maxHp.coerceAtLeast(1)
        director.visPlayerExp = state.playerMon.exp.toFloat()
        director.visPlayerExpMax = state.playerMon.expToNext.coerceAtLeast(1)
        lastOppSpeciesId = state.opponentMon.speciesId
        lastPlayerSpeciesId = state.playerMon.speciesId
        lastOppFormId = state.opponentMon.formId
        lastPlayerFormId = state.playerMon.formId

        BattleHudWidgets.updateRouteBadge(game, routeBadgeHolder, state)
        BattleHudWidgets.rebuildPokemonCard(game, opponentCardHolder, state.opponentMon, false, state, director.visOppHp.roundToInt(), director.visOppMaxHp)
        BattleHudWidgets.rebuildPokemonCard(game, playerCardHolder, state.playerMon, true, state, director.visPlayerHp.roundToInt(), director.visPlayerMaxHp, director.visPlayerExp.roundToInt(), director.visPlayerExpMax)
        opponentSpriteImg = BattleHudWidgets.rebuildSprite(game, opponentSpriteHolder, state.opponentMon, "front", 190f)
        playerSpriteImg = BattleHudWidgets.rebuildSprite(game, playerSpriteHolder, state.playerMon, "back", 215f)

        fx.introSlideProgress = 0f
        director.enqueueIntro(state)
        menus.rebuild(state, lockedByAnim = true)
    }

    private fun commitFinalState(state: Pokemno.BattleState) {
        director.displayedState = state
        menus.actionPending = false
        if (state.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_ONGOING) {
            menus.subMenu = "root"
            menus.megaSelected = false
        } else if (state.needsSwitch) {
            menus.subMenu = "party"
            menus.megaSelected = false
        }
        if (state.megaAlreadyUsed) menus.megaSelected = false
        fx.currentWeather = state.weather.ifBlank { "none" }

        if (state.outcome == Pokemno.BattleOutcome.BATTLE_OUTCOME_WON || state.outcome == Pokemno.BattleOutcome.BATTLE_OUTCOME_CAUGHT) {
            val vicMus = when (state.kind) {
                Pokemno.BattleKind.BATTLE_KIND_TRAINER -> "MUS_VICTORY_TRAINER"
                Pokemno.BattleKind.BATTLE_KIND_PVP -> "MUS_VICTORY_GYM_LEADER"
                else -> "MUS_VICTORY_WILD"
            }
            game.audio.playMusicById(vicMus)
        } else {
            playBattleMusic(state)
        }

        director.visPlayerHp = state.playerMon.hp.toFloat()
        director.visPlayerMaxHp = state.playerMon.maxHp.coerceAtLeast(1)
        director.visOppHp = state.opponentMon.hp.toFloat()
        director.visOppMaxHp = state.opponentMon.maxHp.coerceAtLeast(1)
        director.visPlayerExp = state.playerMon.exp.toFloat()
        director.visPlayerExpMax = state.playerMon.expToNext.coerceAtLeast(1)
        director.lastRenderedPlayerHpInt = state.playerMon.hp
        director.lastRenderedOppHpInt = state.opponentMon.hp

        if (state.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_CAUGHT) fx.oppHiddenInBall = false
        if (state.opponentMon.hp > 0) fx.faintDropOpponent = 0f
        if (state.playerMon.hp > 0) fx.faintDropPlayer = 0f

        if (state.opponentMon.speciesId != lastOppSpeciesId || state.opponentMon.formId != lastOppFormId) {
            lastOppSpeciesId = state.opponentMon.speciesId
            lastOppFormId = state.opponentMon.formId
            opponentSpriteImg = BattleHudWidgets.rebuildSprite(game, opponentSpriteHolder, state.opponentMon, "front", 190f)
        }
        if (state.playerMon.speciesId != lastPlayerSpeciesId || state.playerMon.formId != lastPlayerFormId) {
            lastPlayerSpeciesId = state.playerMon.speciesId
            lastPlayerFormId = state.playerMon.formId
            playerSpriteImg = BattleHudWidgets.rebuildSprite(game, playerSpriteHolder, state.playerMon, "back", 215f)
        }

        BattleHudWidgets.updateRouteBadge(game, routeBadgeHolder, state)
        BattleHudWidgets.rebuildPokemonCard(game, opponentCardHolder, state.opponentMon, false, state, state.opponentMon.hp, director.visOppMaxHp)
        BattleHudWidgets.rebuildPokemonCard(game, playerCardHolder, state.playerMon, true, state, state.playerMon.hp, director.visPlayerMaxHp, state.playerMon.exp, director.visPlayerExpMax)
        menus.rebuild(state, lockedByAnim = false)
        logHintLabel.setText("")
    }

    override fun render(delta: Float) {
        fx.animTime += delta
        if (fx.introFadeAlpha > 0f) fx.introFadeAlpha = (fx.introFadeAlpha - delta * 2.8f).coerceAtLeast(0f)

        drainEvents()
        if (game.screen !== this) return

        if (director.isAnimating() && (Gdx.input.isKeyJustPressed(Input.Keys.SPACE) || Gdx.input.isKeyJustPressed(Input.Keys.ENTER) || Gdx.input.isKeyJustPressed(Input.Keys.E))) {
            director.fastForwardCurrentBeat()
        }

        director.update(delta)
        updateSpriteTransforms(delta)

        Gdx.gl.glClearColor(0.03f, 0.05f, 0.08f, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)

        BattleFxRenderer.renderBackdrop(game, shapeRenderer, stage.camera.combined)
        stage.act(delta)
        stage.draw()
        BattleFxRenderer.renderBattleFx(shapeRenderer, stage.camera.combined, fx, director.currentBeat, director.beatElapsed, director.speedScale())
        BattleFxRenderer.renderScreenFlashes(shapeRenderer, stage.camera.combined, fx, delta)
    }

    private fun updateSpriteTransforms(delta: Float) {
        val slideOffsetOpp = (1f - fx.introSlideProgress) * 240f
        val slideOffsetPl = -(1f - fx.introSlideProgress) * 240f
        val opBob = if (fx.faintDropOpponent > 0f) 0f else sin(fx.animTime * 2.5f) * 3.5f
        val plBob = if (fx.faintDropPlayer > 0f) 0f else sin(fx.animTime * 2.2f + 1.2f) * 3f

        val opShake = if (fx.shakeOpponent > 0f) {
            fx.shakeOpponent = (fx.shakeOpponent - delta).coerceAtLeast(0f)
            sin(fx.animTime * 68f) * 11f
        } else 0f
        val plShake = if (fx.shakePlayer > 0f) {
            fx.shakePlayer = (fx.shakePlayer - delta).coerceAtLeast(0f)
            sin(fx.animTime * 68f) * 11f
        } else 0f

        val opLungeX = if (fx.lungeOpponent > 0f) {
            fx.lungeOpponent = (fx.lungeOpponent - delta).coerceAtLeast(0f)
            -sin((fx.lungeOpponent / 0.24f) * PI.toFloat()) * 42f
        } else 0f
        val plLungeX = if (fx.lungePlayer > 0f) {
            fx.lungePlayer = (fx.lungePlayer - delta).coerceAtLeast(0f)
            sin((fx.lungePlayer / 0.24f) * PI.toFloat()) * 42f
        } else 0f

        if (fx.blinkOpponent > 0f) fx.blinkOpponent = (fx.blinkOpponent - delta).coerceAtLeast(0f)
        if (fx.blinkPlayer > 0f) fx.blinkPlayer = (fx.blinkPlayer - delta).coerceAtLeast(0f)
        if (fx.attackFxTimer > 0f) fx.attackFxTimer = (fx.attackFxTimer - delta).coerceAtLeast(0f)
        if (fx.shinySparkleTimer > 0f) fx.shinySparkleTimer = (fx.shinySparkleTimer - delta).coerceAtLeast(0f)

        opponentSpriteImg?.let { img ->
            img.isVisible = !fx.oppHiddenInBall && (fx.blinkOpponent <= 0f || ((fx.animTime * 28f).toInt() and 1) == 0)
            img.setPosition(slideOffsetOpp + opShake + opLungeX, opBob - fx.faintDropOpponent * 140f)
            img.color = Color(1f, 1f, 1f, (1f - fx.faintDropOpponent).coerceIn(0f, 1f))
        }
        playerSpriteImg?.let { img ->
            img.isVisible = fx.blinkPlayer <= 0f || ((fx.animTime * 28f).toInt() and 1) == 0
            img.setPosition(slideOffsetPl + plShake + plLungeX, plBob - fx.faintDropPlayer * 140f)
            img.color = Color(1f, 1f, 1f, (1f - fx.faintDropPlayer).coerceIn(0f, 1f))
        }
    }

    private fun drainEvents() {
        while (true) {
            val ev = game.state.pendingEvents.poll() ?: break
            when (ev) {
                is GameEvent.BattleUpdated -> {
                    menus.actionPending = false
                    if (director.enqueueStateUpdate(ev.state)) {
                        menus.rebuild(ev.state, lockedByAnim = true)
                    } else {
                        commitFinalState(ev.state)
                    }
                }
                is GameEvent.MoveLearnPrompted -> deferredMovePrompts.addLast(ev)
                is GameEvent.DialogReceived -> director.enqueueMessage(ev.text)
                is GameEvent.ErrorReceived -> {
                    menus.actionPending = false
                    director.startTypewriterText(ev.message)
                    (director.displayedState ?: game.state.activeBattle)?.let { menus.rebuild(it, director.isAnimating()) }
                }
                is GameEvent.ConnectionChanged -> {
                    if (!ev.connected) {
                        menus.actionPending = false
                        director.startTypewriterText("Conexión interrumpida: ${ev.detail}. Reconectando...")
                        (director.displayedState ?: game.state.activeBattle)?.let { menus.rebuild(it, false) }
                    } else {
                        director.startTypewriterText("Conexión restablecida.")
                    }
                }
                else -> Unit
            }
        }
    }

    override fun resize(width: Int, height: Int) {
        stage.viewport.update(width, height, true)
    }

    override fun dispose() {
        shapeRenderer.dispose()
        stage.dispose()
    }
}
