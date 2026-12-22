package com.pokemno.client.screen

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.Input
import com.badlogic.gdx.ScreenAdapter
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.utils.Align
import com.badlogic.gdx.utils.Scaling
import com.badlogic.gdx.utils.viewport.FitViewport
import com.pokemno.client.PokemnoGame
import com.pokemno.client.state.GameEvent
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.TypeChartClient
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.cos
import kotlin.math.roundToInt
import kotlin.math.sin

/** One sequenced animation step executed in order by BattleScreen's BattleDirector. */
private data class BattleBeat(
    val kind: String, // "intro" | "damage" | "heal" | "status_move" | "status" | "catch" | "faint" | "mega" | "switch" | "level_up" | "exp_gain" | "badge" | "message"
    val text: String = "",
    val side: String = "", // "player" | "opponent"
    val targetHp: Int = -1,
    val maxHp: Int = 0,
    val moveType: String = "",
    val moveCategory: String = "",
    val effectiveness: Int = 0,
    val caught: Boolean = false,
    val shakes: Int = 0,
    val duration: Float = 0.70f,
    val targetExp: Int = -1,
    val targetExpMax: Int = -1,
    val commitState: Pokemno.BattleState? = null,
)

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
    private var battleBagTab = "medicine" // "medicine" | "balls"

    // Sequencer & Typewriter state
    private val beatQueue = ArrayDeque<BattleBeat>()
    private var currentBeat: BattleBeat? = null
    private var beatElapsed: Float = 0f
    private var beatStartHp: Float = 0f
    private var beatStartExp: Float = 0f
    private var lastWobbleIndex: Int = 0
    private var catchBurstPlayed: Boolean = false
    private var displayedLogFull: String = ""
    private var displayedLogChars: Int = 0
    private var displayedLogCharAcc: Float = 0f

    // Smooth visual HP/EXP/sprite state (independent of final committed turn state)
    private var displayedState: Pokemno.BattleState? = null
    private var pendingFinalState: Pokemno.BattleState? = null
    private var visPlayerHp: Float = 1f
    private var visPlayerMaxHp: Int = 1
    private var visOppHp: Float = 1f
    private var visOppMaxHp: Int = 1
    private var visPlayerExp: Float = 0f
    private var visPlayerExpMax: Int = 1
    private var lastRenderedPlayerHpInt: Int = -1
    private var lastRenderedOppHpInt: Int = -1
    private var lastRenderedExpPct: Int = -1

    // Sprite motion & FX state
    private var subMenu = "root" // root | moves | party | balls | bag
    private var megaSelected = false
    private var actionPending = false
    private var animTime = 0f
    private var introFadeAlpha = 0.95f
    private var introSlideProgress = 0f
    private var shakeOpponent = 0f
    private var shakePlayer = 0f
    private var blinkOpponent = 0f
    private var blinkPlayer = 0f
    private var lungeOpponent = 0f
    private var lungePlayer = 0f
    private var faintDropOpponent = 0f
    private var faintDropPlayer = 0f
    private var oppHiddenInBall = false
    private var shinySparkleTimer = 0f
    private var shinySparkleSide = ""

    private var attackFxTimer = 0f
    private var attackFxDuration = 0.45f
    private var attackFxColor = Color.WHITE
    private var attackFxCategory = "physical"
    private var attackFxTargetSide = "opponent"

    private var flashAlpha = 0f
    private var flashColor = Color.WHITE
    private var lastOppSpeciesId = -1
    private var lastPlayerSpeciesId = -1
    private var lastOppFormId = ""
    private var lastPlayerFormId = ""
    private var currentWeather = "none"
    private val deferredMovePrompts = ArrayDeque<GameEvent.MoveLearnPrompted>()

    init {
        Gdx.input.inputProcessor = stage
        buildLayout()
        val initial = game.state.activeBattle
        if (initial != null) {
            initializeFirstState(initial)
        } else {
            game.audio.playMusicById("MUS_VS_WILD")
        }
    }

    private fun speedScale(): Float = if (game.state.battleAnimSpeed == "agile") 0.58f else 1.0f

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
                    fastForwardCurrentBeat()
                }
            })
        }
        bottomBar.add(logBox).width(390f).height(118f).padRight(14f)
        bottomBar.add(Table().apply { background = game.skin.getDrawable("divider") }).width(1f).height(106f).padRight(14f)
        bottomBar.add(actionsContainer).expand().fill().height(118f)
        root.add(bottomBar).expandX().fillX()
    }

    private fun initializeFirstState(state: Pokemno.BattleState) {
        displayedState = state
        pendingFinalState = state
        currentWeather = state.weather.ifBlank { "none" }
        playBattleMusic(state)

        visPlayerHp = state.playerMon.hp.toFloat()
        visPlayerMaxHp = state.playerMon.maxHp.coerceAtLeast(1)
        visOppHp = state.opponentMon.hp.toFloat()
        visOppMaxHp = state.opponentMon.maxHp.coerceAtLeast(1)
        visPlayerExp = state.playerMon.exp.toFloat()
        visPlayerExpMax = state.playerMon.expToNext.coerceAtLeast(1)
        lastOppSpeciesId = state.opponentMon.speciesId
        lastPlayerSpeciesId = state.playerMon.speciesId
        lastOppFormId = state.opponentMon.formId
        lastPlayerFormId = state.playerMon.formId

        updateRouteBadge(state)
        rebuildPokemonCard(opponentCardHolder, state.opponentMon, isPlayer = false, hpOverride = visOppHp.roundToInt(), maxHpOverride = visOppMaxHp)
        rebuildPokemonCard(playerCardHolder, state.playerMon, isPlayer = true, hpOverride = visPlayerHp.roundToInt(), maxHpOverride = visPlayerMaxHp, expOverride = visPlayerExp.roundToInt(), expMaxOverride = visPlayerExpMax)
        rebuildSprite(opponentSpriteHolder, state.opponentMon, "front", 190f)
        rebuildSprite(playerSpriteHolder, state.playerMon, "back", 215f)

        // Queue authentic battle intro: slide-in -> cries + shiny sparkles -> intro events
        introSlideProgress = 0f
        val sc = speedScale()
        val introText = state.eventsList.firstOrNull { it.kind == "intro" }?.text
            ?: "¡Comienza el combate!"
        beatQueue.addLast(
            BattleBeat(
                kind = "intro",
                text = introText,
                duration = 1.05f * sc,
            ),
        )
        state.eventsList.filter { it.kind != "intro" }.forEach { ev ->
            enqueueServerEvent(ev, state)
        }
        beatQueue.addLast(BattleBeat(kind = "commit", duration = 0.01f, commitState = state))
        rebuildActions(state, lockedByAnim = true)
    }

    private fun enqueueStateUpdate(state: Pokemno.BattleState) {
        val prev = pendingFinalState ?: displayedState
        pendingFinalState = state
        actionPending = false

        val sc = speedScale()
        if (state.eventsList.isEmpty()) {
            commitFinalState(state)
            return
        }

        state.eventsList.forEach { ev ->
            enqueueServerEvent(ev, state)
        }

        // If player gained EXP (or leveled up) without a dedicated exp event, add smooth EXP bar fill
        if (prev != null && prev.playerMon.id == state.playerMon.id &&
            (state.playerMon.exp > prev.playerMon.exp || state.playerMon.level > prev.playerMon.level)
        ) {
            beatQueue.addLast(
                BattleBeat(
                    kind = "exp_gain",
                    text = if (state.playerMon.level > prev.playerMon.level) {
                        "¡${state.playerMon.nickname.ifBlank { state.playerMon.name }} subió al Nv. ${state.playerMon.level}!"
                    } else {
                        "${state.playerMon.nickname.ifBlank { state.playerMon.name }} ganó experiencia."
                    },
                    targetExp = state.playerMon.exp,
                    targetExpMax = state.playerMon.expToNext.coerceAtLeast(1),
                    duration = 0.65f * sc,
                ),
            )
        }

        beatQueue.addLast(BattleBeat(kind = "commit", duration = 0.01f, commitState = state))
        rebuildActions(state, lockedByAnim = true)
    }

    private fun enqueueServerEvent(ev: Pokemno.BattleEvent, finalState: Pokemno.BattleState) {
        val sc = speedScale()
        when (ev.kind) {
            "damage" -> {
                val dur = (if (ev.effectiveness == 2) 0.98f else 0.85f) * sc
                beatQueue.addLast(
                    BattleBeat(
                        kind = "damage",
                        text = ev.text,
                        side = ev.side,
                        targetHp = ev.hpAfter,
                        maxHp = ev.maxHp,
                        moveType = ev.moveType,
                        moveCategory = ev.moveCategory,
                        effectiveness = ev.effectiveness,
                        duration = dur,
                    ),
                )
            }
            "heal" -> {
                beatQueue.addLast(
                    BattleBeat(
                        kind = "heal",
                        text = ev.text,
                        side = ev.side,
                        targetHp = ev.hpAfter,
                        maxHp = ev.maxHp,
                        duration = 0.72f * sc,
                    ),
                )
            }
            "catch_attempt" -> {
                val shakes = ev.shakes.coerceIn(0, 3)
                // Throw (0.48s) + absorb (0.28s) + bounce (0.28s) + shakes (0.55s each) + result (0.75s)
                val totalDur = (1.04f + shakes * 0.55f + 0.75f) * sc
                beatQueue.addLast(
                    BattleBeat(
                        kind = "catch",
                        text = ev.text,
                        side = "opponent",
                        caught = ev.caught,
                        shakes = shakes,
                        duration = totalDur,
                    ),
                )
            }
            "faint" -> {
                beatQueue.addLast(
                    BattleBeat(
                        kind = "faint",
                        text = ev.text,
                        side = ev.side,
                        duration = 0.75f * sc,
                    ),
                )
            }
            "mega_evolve" -> {
                beatQueue.addLast(
                    BattleBeat(
                        kind = "mega",
                        text = ev.text,
                        side = ev.side,
                        duration = 1.05f * sc,
                    ),
                )
            }
            "switch", "send_out" -> {
                beatQueue.addLast(
                    BattleBeat(
                        kind = "switch",
                        text = ev.text,
                        side = ev.side,
                        duration = 0.70f * sc,
                    ),
                )
            }
            "level_up", "evolve" -> {
                beatQueue.addLast(
                    BattleBeat(
                        kind = "level_up",
                        text = ev.text,
                        side = "player",
                        duration = 0.90f * sc,
                    ),
                )
            }
            "badge" -> {
                beatQueue.addLast(
                    BattleBeat(
                        kind = "badge",
                        text = ev.text,
                        duration = 1.10f * sc,
                    ),
                )
            }
            "status_move" -> {
                beatQueue.addLast(
                    BattleBeat(
                        kind = "status_move",
                        text = ev.text,
                        side = ev.side,
                        moveType = ev.moveType,
                        duration = 0.72f * sc,
                    ),
                )
            }
            else -> {
                beatQueue.addLast(
                    BattleBeat(
                        kind = ev.kind.ifBlank { "message" },
                        text = ev.text,
                        side = ev.side,
                        targetHp = if (ev.hpAfter > 0) ev.hpAfter else -1,
                        duration = 0.68f * sc,
                    ),
                )
            }
        }
    }

    private fun startNextBeat() {
        val next = beatQueue.removeFirstOrNull()
        currentBeat = next
        beatElapsed = 0f
        lastWobbleIndex = 0
        catchBurstPlayed = false

        if (next == null) {
            logHintLabel.setText("")
            return
        }

        if (next.kind == "commit") {
            next.commitState?.let { commitFinalState(it) }
            currentBeat = null
            if (beatQueue.isNotEmpty()) startNextBeat()
            return
        }

        if (next.text.isNotBlank()) {
            startTypewriterText(next.text)
        }
        logHintLabel.setText("Espacio / Clic para acelerar ▸")

        val state = displayedState ?: pendingFinalState
        when (next.kind) {
            "intro" -> {
                if (state != null) {
                    if (state.opponentMon.speciesId > 0) game.audio.playCry(state.opponentMon.speciesId)
                    if (state.opponentMon.isShiny) {
                        shinySparkleTimer = 0.85f
                        shinySparkleSide = "opponent"
                        game.audio.playSfx("shiny")
                    } else if (state.playerMon.isShiny) {
                        shinySparkleTimer = 0.85f
                        shinySparkleSide = "player"
                        game.audio.playSfx("shiny")
                    }
                }
            }
            "damage" -> {
                val isTargetOpp = next.side == "opponent"
                beatStartHp = if (isTargetOpp) visOppHp else visPlayerHp
                if (next.maxHp > 0) {
                    if (isTargetOpp) visOppMaxHp = next.maxHp else visPlayerMaxHp = next.maxHp
                }
                // Lunge attacker + type-colored attack visual + impact blink & SFX
                if (isTargetOpp) {
                    lungePlayer = 0.24f
                    shakeOpponent = 0.36f
                    blinkOpponent = 0.36f
                } else {
                    lungeOpponent = 0.24f
                    shakePlayer = 0.36f
                    blinkPlayer = 0.36f
                }
                attackFxTargetSide = next.side.ifBlank { "opponent" }
                attackFxCategory = next.moveCategory.ifBlank { "physical" }
                attackFxColor = typeColorFromConst(next.moveType)
                attackFxDuration = 0.42f * speedScale()
                attackFxTimer = attackFxDuration

                when (next.effectiveness) {
                    2 -> {
                        game.audio.playSfx("super_effective")
                        flashColor = Color(1f, 0.92f, 0.65f, 1f)
                        flashAlpha = 0.30f
                    }
                    1 -> {
                        game.audio.playSfx("not_effective")
                        flashColor = Color(0.8f, 0.85f, 0.9f, 1f)
                        flashAlpha = 0.14f
                    }
                    -1 -> game.audio.playSfx("blip")
                    else -> {
                        game.audio.playSfx("hit")
                        flashColor = Color(1f, 0.96f, 0.88f, 1f)
                        flashAlpha = 0.22f
                    }
                }
            }
            "heal" -> {
                val isTargetOpp = next.side == "opponent"
                beatStartHp = if (isTargetOpp) visOppHp else visPlayerHp
                game.audio.playSfx("heal", 0.7f)
                flashColor = UiTheme.accentHover
                flashAlpha = 0.16f
            }
            "status_move" -> {
                attackFxTargetSide = next.side.ifBlank { "player" }
                attackFxCategory = "status"
                attackFxColor = typeColorFromConst(next.moveType)
                attackFxDuration = 0.46f * speedScale()
                attackFxTimer = attackFxDuration
                game.audio.playSfx("stat_up", 0.75f)
            }
            "status" -> {
                if (next.text.contains("bajó", ignoreCase = true) || next.text.contains("redujo", ignoreCase = true)) {
                    game.audio.playSfx("stat_down", 0.75f)
                } else if (next.text.contains("subió", ignoreCase = true) || next.text.contains("aumentó", ignoreCase = true)) {
                    game.audio.playSfx("stat_up", 0.75f)
                } else {
                    game.audio.playSfx("blip", 0.6f)
                }
            }
            "catch" -> {
                game.audio.playSfx("ball")
                oppHiddenInBall = false
            }
            "faint" -> {
                game.audio.playSfx("faint")
                if (next.side == "opponent") faintDropOpponent = 0.01f else faintDropPlayer = 0.01f
            }
            "mega" -> {
                game.audio.playSfx("mega")
                flashColor = UiTheme.violet
                flashAlpha = 0.48f
                pendingFinalState?.let { fs ->
                    rebuildSprite(playerSpriteHolder, fs.playerMon, "back", 215f)
                    rebuildSprite(opponentSpriteHolder, fs.opponentMon, "front", 190f)
                    if (next.side == "player") game.audio.playCry(fs.playerMon.speciesId)
                    else game.audio.playCry(fs.opponentMon.speciesId)
                }
            }
            "switch" -> {
                game.audio.playSfx("switch")
                faintDropOpponent = 0f
                faintDropPlayer = 0f
                oppHiddenInBall = false
                pendingFinalState?.let { fs ->
                    if (next.side == "opponent") {
                        visOppHp = fs.opponentMon.hp.toFloat()
                        visOppMaxHp = fs.opponentMon.maxHp.coerceAtLeast(1)
                        rebuildSprite(opponentSpriteHolder, fs.opponentMon, "front", 190f)
                        rebuildPokemonCard(opponentCardHolder, fs.opponentMon, false, visOppHp.roundToInt(), visOppMaxHp)
                        game.audio.playCry(fs.opponentMon.speciesId)
                    } else {
                        visPlayerHp = fs.playerMon.hp.toFloat()
                        visPlayerMaxHp = fs.playerMon.maxHp.coerceAtLeast(1)
                        rebuildSprite(playerSpriteHolder, fs.playerMon, "back", 215f)
                        rebuildPokemonCard(playerCardHolder, fs.playerMon, true, visPlayerHp.roundToInt(), visPlayerMaxHp, visPlayerExp.roundToInt(), visPlayerExpMax)
                        game.audio.playCry(fs.playerMon.speciesId)
                    }
                }
            }
            "level_up" -> {
                game.audio.playSfx("level_up")
                flashColor = UiTheme.blue
                flashAlpha = 0.30f
            }
            "exp_gain" -> {
                beatStartExp = visPlayerExp
                if (next.targetExpMax > 0) visPlayerExpMax = next.targetExpMax
                game.audio.playSfx("exp", 0.75f)
            }
            "badge" -> {
                game.audio.playSfx("badge")
                flashColor = UiTheme.gold
                flashAlpha = 0.32f
            }
            "flee" -> game.audio.playSfx("flee")
        }
    }

    private fun updateCurrentBeat(delta: Float) {
        val beat = currentBeat ?: return
        beatElapsed += delta
        val p = (beatElapsed / beat.duration).coerceIn(0f, 1f)

        when (beat.kind) {
            "intro" -> {
                introSlideProgress = (p / 0.55f).coerceIn(0f, 1f)
            }
            "damage", "heal" -> {
                if (beat.targetHp >= 0) {
                    // Drain HP smoothly after brief attack impact windup
                    val hpP = ((p - 0.22f) / 0.65f).coerceIn(0f, 1f)
                    val curVal = beatStartHp + (beat.targetHp.toFloat() - beatStartHp) * hpP
                    val st = displayedState ?: pendingFinalState
                    if (beat.side == "opponent") {
                        visOppHp = curVal
                        val hpInt = curVal.roundToInt().coerceIn(0, visOppMaxHp)
                        if (hpInt != lastRenderedOppHpInt && st != null) {
                            lastRenderedOppHpInt = hpInt
                            rebuildPokemonCard(opponentCardHolder, st.opponentMon, false, hpInt, visOppMaxHp)
                        }
                    } else if (beat.side == "player") {
                        visPlayerHp = curVal
                        val hpInt = curVal.roundToInt().coerceIn(0, visPlayerMaxHp)
                        if (hpInt != lastRenderedPlayerHpInt && st != null) {
                            lastRenderedPlayerHpInt = hpInt
                            rebuildPokemonCard(playerCardHolder, st.playerMon, true, hpInt, visPlayerMaxHp, visPlayerExp.roundToInt(), visPlayerExpMax)
                        }
                    }
                }
            }
            "exp_gain" -> {
                if (beat.targetExp >= 0) {
                    val curExp = beatStartExp + (beat.targetExp.toFloat() - beatStartExp) * p
                    visPlayerExp = curExp
                    val pct = ((curExp / visPlayerExpMax.coerceAtLeast(1)) * 100f).toInt()
                    val st = pendingFinalState ?: displayedState
                    if (pct != lastRenderedExpPct && st != null) {
                        lastRenderedExpPct = pct
                        rebuildPokemonCard(playerCardHolder, st.playerMon, true, visPlayerHp.roundToInt(), visPlayerMaxHp, curExp.roundToInt(), visPlayerExpMax)
                    }
                }
            }
            "faint" -> {
                if (beat.side == "opponent") faintDropOpponent = p else faintDropPlayer = p
            }
            "catch" -> {
                val sc = speedScale()
                val absorbTime = 0.48f * sc
                val wobbleStart = 1.04f * sc
                val wobbleStep = 0.55f * sc
                if (beatElapsed >= absorbTime && !oppHiddenInBall && !catchBurstPlayed) {
                    oppHiddenInBall = true
                    flashColor = Color(1f, 0.92f, 0.85f, 1f)
                    flashAlpha = 0.25f
                }
                if (beatElapsed >= wobbleStart && beat.shakes > 0) {
                    val idx = (((beatElapsed - wobbleStart) / wobbleStep).toInt() + 1).coerceAtMost(beat.shakes)
                    if (idx > lastWobbleIndex) {
                        lastWobbleIndex = idx
                        game.audio.playSfx("wobble", 0.85f)
                    }
                }
                val resultTime = wobbleStart + beat.shakes * wobbleStep
                if (beatElapsed >= resultTime && !catchBurstPlayed) {
                    catchBurstPlayed = true
                    if (beat.caught) {
                        game.audio.playSfx("caught")
                        flashColor = UiTheme.gold
                        flashAlpha = 0.38f
                    } else {
                        oppHiddenInBall = false
                        game.audio.playSfx("switch")
                        flashColor = Color.WHITE
                        flashAlpha = 0.28f
                    }
                }
            }
        }

        if (beatElapsed >= beat.duration) {
            // Snap beat end values cleanly
            if (beat.kind == "damage" || beat.kind == "heal") {
                if (beat.targetHp >= 0) {
                    if (beat.side == "opponent") visOppHp = beat.targetHp.toFloat()
                    else if (beat.side == "player") visPlayerHp = beat.targetHp.toFloat()
                }
            }
            if (beat.kind == "intro") introSlideProgress = 1f
            currentBeat = null
            if (beatQueue.isNotEmpty()) {
                startNextBeat()
            } else {
                logHintLabel.setText("")
            }
        }
    }

    private fun fastForwardCurrentBeat() {
        val beat = currentBeat ?: return
        if (displayedLogChars < displayedLogFull.length) {
            displayedLogChars = displayedLogFull.length
            logLabel.setText(displayedLogFull)
        }
        // Let catch shake finish dramatically if mid-catch, otherwise jump near end of beat
        if (beat.kind != "catch") {
            beatElapsed = (beat.duration - 0.02f).coerceAtLeast(beatElapsed)
        }
    }

    private fun startTypewriterText(text: String) {
        displayedLogFull = text
        displayedLogCharAcc = 0f
        if (game.state.textSpeed == "instant") {
            displayedLogChars = text.length
            logLabel.setText(text)
        } else {
            displayedLogChars = 0
            logLabel.setText("")
        }
    }

    private fun updateTypewriter(delta: Float) {
        if (displayedLogChars >= displayedLogFull.length) return
        val cps = when (game.state.textSpeed) {
            "medium" -> 38f
            "instant" -> 9999f
            else -> 76f
        }
        displayedLogCharAcc += delta * cps
        val add = displayedLogCharAcc.toInt()
        if (add > 0) {
            displayedLogCharAcc -= add
            displayedLogChars = (displayedLogChars + add).coerceAtMost(displayedLogFull.length)
            logLabel.setText(displayedLogFull.substring(0, displayedLogChars))
        }
    }

    private fun commitFinalState(state: Pokemno.BattleState) {
        displayedState = state
        actionPending = false
        if (state.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_ONGOING) {
            subMenu = "root"
            megaSelected = false
        } else if (state.needsSwitch) {
            subMenu = "party"
            megaSelected = false
        }
        if (state.megaAlreadyUsed) megaSelected = false
        currentWeather = state.weather.ifBlank { "none" }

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

        visPlayerHp = state.playerMon.hp.toFloat()
        visPlayerMaxHp = state.playerMon.maxHp.coerceAtLeast(1)
        visOppHp = state.opponentMon.hp.toFloat()
        visOppMaxHp = state.opponentMon.maxHp.coerceAtLeast(1)
        visPlayerExp = state.playerMon.exp.toFloat()
        visPlayerExpMax = state.playerMon.expToNext.coerceAtLeast(1)
        lastRenderedPlayerHpInt = state.playerMon.hp
        lastRenderedOppHpInt = state.opponentMon.hp

        if (state.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_CAUGHT) {
            oppHiddenInBall = false
        }
        if (state.opponentMon.hp > 0) faintDropOpponent = 0f
        if (state.playerMon.hp > 0) faintDropPlayer = 0f

        if (state.opponentMon.speciesId != lastOppSpeciesId || state.opponentMon.formId != lastOppFormId) {
            lastOppSpeciesId = state.opponentMon.speciesId
            lastOppFormId = state.opponentMon.formId
            rebuildSprite(opponentSpriteHolder, state.opponentMon, "front", 190f)
        }
        if (state.playerMon.speciesId != lastPlayerSpeciesId || state.playerMon.formId != lastPlayerFormId) {
            lastPlayerSpeciesId = state.playerMon.speciesId
            lastPlayerFormId = state.playerMon.formId
            rebuildSprite(playerSpriteHolder, state.playerMon, "back", 215f)
        }

        updateRouteBadge(state)
        rebuildPokemonCard(opponentCardHolder, state.opponentMon, false, state.opponentMon.hp, visOppMaxHp)
        rebuildPokemonCard(playerCardHolder, state.playerMon, true, state.playerMon.hp, visPlayerMaxHp, state.playerMon.exp, visPlayerExpMax)
        rebuildActions(state, lockedByAnim = false)
        logHintLabel.setText("")
    }

    private fun typeColorFromConst(moveType: String): Color {
        val clean = moveType.removePrefix("TYPE_").lowercase()
        return when (clean) {
            "fire" -> Color.valueOf("F97316")
            "water" -> Color.valueOf("38BDF8")
            "grass" -> Color.valueOf("22C55E")
            "electric" -> Color.valueOf("FACC15")
            "ice" -> Color.valueOf("67E8F9")
            "fighting" -> Color.valueOf("EF4444")
            "poison" -> Color.valueOf("A855F7")
            "ground" -> Color.valueOf("D97706")
            "flying" -> Color.valueOf("93C5FD")
            "psychic" -> Color.valueOf("EC4899")
            "bug" -> Color.valueOf("84CC16")
            "rock" -> Color.valueOf("B45309")
            "ghost" -> Color.valueOf("7C3AED")
            "dragon" -> Color.valueOf("6366F1")
            "dark" -> Color.valueOf("475569")
            "steel" -> Color.valueOf("CBD5E1")
            "fairy" -> Color.valueOf("F472B6")
            else -> Color(0.95f, 0.96f, 0.98f, 1f)
        }
    }

    private fun updateRouteBadge(state: Pokemno.BattleState) {
        routeBadgeHolder.clear()
        val (icon, text, color) = when {
            state.kind == Pokemno.BattleKind.BATTLE_KIND_TRAINER -> Triple("sword", "${state.trainerName}  ·  ${state.opponentRemaining} rest.", UiTheme.amber)
            state.kind == Pokemno.BattleKind.BATTLE_KIND_PVP -> Triple("users", state.trainerName.ifBlank { "Duelo PvP" }, UiTheme.blue)
            state.shinyClauseActive -> Triple("sparkle", "Cláusula Shiny · Captura activa", UiTheme.gold)
            state.routeLocked -> Triple("lock", "Ruta agotada · Solo Shiny", UiTheme.crimson)
            else -> Triple("unlock", "1er encuentro · Captura libre", UiTheme.accentHover)
        }
        val pill = Table().apply {
            background = game.skin.getDrawable("hud-pill")
            pad(6f, 12f, 6f, 12f)
        }
        UiTheme.iconImage(icon, color)?.let { pill.add(it).size(15f).padRight(8f) }
        pill.add(Label(text, game.skin, "tiny").apply { this.color = color })
        routeBadgeHolder.add(pill).right().row()

        val fieldChips = Table().apply { padTop(6f) }
        val weatherLabel = when (state.weather) {
            "sun" -> "Sol" to UiTheme.amber
            "rain" -> "Lluvia" to UiTheme.blue
            "sand" -> "Arena" to Color.valueOf("D97706")
            "hail" -> "Nieve" to Color.valueOf("67E8F9")
            else -> null
        }
        weatherLabel?.let { (lbl, col) ->
            fieldChips.add(Table().apply {
                background = UiTheme.pillDrawable(Color(col.r, col.g, col.b, 0.25f), col)
                pad(2f, 8f, 2f, 8f)
                add(Label(lbl, game.skin, "tiny").apply { this.color = col })
            }).padLeft(5f)
        }
        val terrainLabel = when (state.terrain) {
            "electric" -> "C. Eléctrico" to UiTheme.gold
            "grassy" -> "C. Hierba" to UiTheme.accentHover
            "psychic" -> "C. Psíquico" to UiTheme.violet
            "misty" -> "C. Niebla" to Color.valueOf("F472B6")
            else -> null
        }
        terrainLabel?.let { (lbl, col) ->
            fieldChips.add(Table().apply {
                background = UiTheme.pillDrawable(Color(col.r, col.g, col.b, 0.25f), col)
                pad(2f, 8f, 2f, 8f)
                add(Label(lbl, game.skin, "tiny").apply { this.color = col })
            }).padLeft(5f)
        }
        state.playerHazardsList.forEach { hz ->
            fieldChips.add(Table().apply {
                background = UiTheme.pillDrawable(Color(0.22f, 0.74f, 0.97f, 0.20f))
                pad(2f, 7f, 2f, 7f)
                add(Label("Tú: $hz", game.skin, "tiny").apply { this.color = UiTheme.blue })
            }).padLeft(5f)
        }
        state.opponentHazardsList.forEach { hz ->
            fieldChips.add(Table().apply {
                background = UiTheme.pillDrawable(Color(0.94f, 0.27f, 0.27f, 0.20f))
                pad(2f, 7f, 2f, 7f)
                add(Label("Rival: $hz", game.skin, "tiny").apply { this.color = UiTheme.crimson })
            }).padLeft(5f)
        }
        if (fieldChips.children.size > 0) {
            routeBadgeHolder.add(fieldChips).right()
        }
    }

    private fun rebuildPokemonCard(
        holder: Table,
        mon: Pokemno.PokemonView,
        isPlayer: Boolean,
        hpOverride: Int = mon.hp,
        maxHpOverride: Int = mon.maxHp,
        expOverride: Int = mon.exp,
        expMaxOverride: Int = mon.expToNext,
    ) {
        holder.clear()
        val state = displayedState ?: pendingFinalState
        val ribbon = Table().apply {
            background = game.skin.getDrawable(
                when {
                    mon.isShiny -> "card-gold"
                    mon.isMega -> "card-accent"
                    else -> "hud-pill"
                },
            )
            pad(7f, 13f, 7f, 13f)
        }

        val top = Table()
        // Dupes Clause caught Poké Ball badge on wild opponent
        if (!isPlayer && state != null && state.kind == Pokemno.BattleKind.BATTLE_KIND_WILD && state.alreadyCaught) {
            UiTheme.iconImage("pokeball", UiTheme.crimson)?.let { top.add(it).size(13f).padRight(6f) }
        }
        val nameTxt = if (isPlayer) mon.nickname.ifBlank { mon.name } else mon.name
        top.add(Label(nameTxt, game.skin, "outlined").apply {
            color = if (mon.isShiny) UiTheme.gold else Color.WHITE
        }).left()
        if (mon.gender == "male" || mon.gender == "female") {
            val gSym = if (mon.gender == "male") " ♂" else " ♀"
            val gCol = if (mon.gender == "male") UiTheme.blue else Color.valueOf("F472B6")
            top.add(Label(gSym, game.skin, "outlined-small").apply { color = gCol }).left()
        }
        if (mon.isShiny) {
            top.add(Label(" ★", game.skin, "tiny").apply { color = UiTheme.gold }).padLeft(2f)
        }
        if (mon.isMega) {
            UiTheme.iconImage("mega", UiTheme.violet)?.let { top.add(it).size(13f).padLeft(5f) }
        }
        UiTheme.statusBadge(mon.status)?.let { (code, col) ->
            val chip = Table().apply {
                background = UiTheme.pillDrawable(col)
                pad(1f, 5f, 1f, 5f)
                add(Label(code, game.skin, "tiny").apply { color = Color.WHITE })
            }
            top.add(chip).padLeft(6f)
        }
        if (isPlayer && mon.heldItemId.isNotBlank()) {
            UiTheme.itemIcon(mon.heldItemId)?.let { tex ->
                top.add(Image(tex).apply { setScaling(Scaling.fit) }).size(16f).padLeft(6f)
            }
        }
        top.add().expandX()
        top.add(Label("Nv. ${mon.level}", game.skin, "outlined-small")).right()
        ribbon.add(top).expandX().fillX().padBottom(4f).row()

        val maxH = maxHpOverride.coerceAtLeast(1)
        val curH = hpOverride.coerceIn(0, maxH)
        val ratio = (curH.toFloat() / maxH.toFloat()).coerceIn(0f, 1f)
        val barW = if (isPlayer) 262f else 242f

        val hpRow = Table()
        hpRow.add(Label("PS", game.skin, "tiny").apply { color = UiTheme.gold }).padRight(6f)
        hpRow.add(buildBar(ratio, UiTheme.hpColor(ratio), barW, 8f)).expandX().left().padRight(8f)
        val hpText = if (isPlayer) "$curH / $maxH" else "${(ratio * 100).toInt()}%"
        hpRow.add(Label(hpText, game.skin, "tiny").apply { color = Color.WHITE }).right()
        ribbon.add(hpRow).expandX().fillX().padBottom(3f).row()

        if (isPlayer && expMaxOverride > 0) {
            val expRatio = (expOverride.toFloat() / expMaxOverride.toFloat()).coerceIn(0f, 1f)
            val expRow = Table()
            expRow.add(Label("EXP", game.skin, "tiny").apply { color = UiTheme.textMuted }).padRight(6f)
            expRow.add(buildBar(expRatio, UiTheme.blue, 295f, 3f)).expandX().left()
            ribbon.add(expRow).expandX().fillX()
        } else {
            // Subtle type pills on opponent bar for clarity
            val typesRow = Table()
            mon.typesList.forEach { t ->
                val p = Table().apply {
                    background = UiTheme.pillDrawable(UiTheme.typeColor(t))
                    pad(1f, 6f, 1f, 6f)
                    add(Label(t, game.skin, "tiny").apply { color = Color.WHITE })
                }
                typesRow.add(p).padRight(4f)
            }
            typesRow.add().expandX()
            ribbon.add(typesRow).expandX().fillX()
        }

        holder.add(ribbon).expandX().fillX().row()

        // 6 mini party icons strip beneath the player HP ribbon (PokeMMO battle HUD hallmark)
        if (isPlayer && game.state.party.isNotEmpty()) {
            val strip = Table().apply { padTop(4f) }
            strip.add().expandX()
            for (i in 0 until 6) {
                val pm = game.state.party.getOrNull(i)
                val slot = Table().apply {
                    background = game.skin.getDrawable(if (pm?.id == mon.id) "hud-slot-hover" else "hud-slot")
                    pad(2f)
                }
                if (pm != null) {
                    val tex = game.loadPokemonSprite(pm.speciesId, "icon", pm.isShiny, pm.formId)
                    if (tex != null) {
                        slot.add(Image(tex).apply {
                            setScaling(Scaling.fit)
                            if (pm.hp <= 0) color = Color(0.35f, 0.35f, 0.35f, 0.65f)
                        }).size(20f)
                    } else {
                        slot.add(Label("●", game.skin, "tiny").apply {
                            color = if (pm.hp <= 0) UiTheme.crimson else UiTheme.accentHover
                        })
                    }
                } else {
                    slot.add(Label("·", game.skin, "tiny").apply { color = UiTheme.textMuted })
                }
                strip.add(slot).size(24f, 24f).padLeft(3f)
            }
            holder.add(strip).expandX().fillX()
        }
    }

    private fun buildBar(ratio: Float, color: Color, width: Float, height: Float): Table {
        val c = ratio.coerceIn(0f, 1f)
        val box = Table().apply { background = UiTheme.solidDrawable(Color(0.03f, 0.04f, 0.06f, 0.9f)) }
        box.add(Table().apply { background = UiTheme.solidDrawable(color) }).width(width * c).height(height)
        box.add().width(width * (1f - c)).height(height)
        return box
    }

    private fun rebuildSprite(holder: Group, mon: Pokemno.PokemonView, kind: String, size: Float) {
        holder.clearChildren()
        holder.setSize(size, size)
        val tex = game.loadPokemonSprite(mon.speciesId, kind, mon.isShiny, mon.formId)
            ?: game.loadPokemonSprite(mon.speciesId, "front", mon.isShiny, mon.formId)
        if (tex != null) {
            val img = Image(tex).apply {
                setScaling(Scaling.fit)
                setSize(size, size)
            }
            holder.addActor(img)
            if (kind == "front") opponentSpriteImg = img else playerSpriteImg = img
        } else {
            val fb = Label(mon.name, game.skin, "subtitle").apply {
                setSize(size, size)
                setAlignment(Align.center)
            }
            holder.addActor(fb)
            if (kind == "front") opponentSpriteImg = null else playerSpriteImg = null
        }
    }

    private fun isAnimating(): Boolean = currentBeat != null || beatQueue.isNotEmpty()

    private fun rebuildActions(state: Pokemno.BattleState, lockedByAnim: Boolean = isAnimating()) {
        tooltips.hide()
        actionsContainer.clear()
        if (lockedByAnim) {
            actionsContainer.add(Label("Resolviendo turno...", game.skin, "muted")).center()
            return
        }
        val ended = state.outcome != Pokemno.BattleOutcome.BATTLE_OUTCOME_ONGOING
        if (ended) {
            val title = when (state.outcome) {
                Pokemno.BattleOutcome.BATTLE_OUTCOME_CAUGHT -> "¡Pokémon capturado!"
                Pokemno.BattleOutcome.BATTLE_OUTCOME_WON -> "¡Victoria!"
                Pokemno.BattleOutcome.BATTLE_OUTCOME_FLED -> "Escapaste del combate"
                Pokemno.BattleOutcome.BATTLE_OUTCOME_LOST -> "Equipo debilitado"
                else -> "Fin del combate"
            }
            actionsContainer.add(Label(title, game.skin, "subtitle")).padBottom(10f).row()
            val backBtn = TextButton("Volver al mapa", game.skin, "primary")
            backBtn.addListener(click {
                tooltips.hide()
                while (deferredMovePrompts.isNotEmpty()) {
                    game.state.pendingEvents.add(deferredMovePrompts.removeFirst())
                }
                game.state.activeBattle = null
                game.showWorldScreen()
            })
            actionsContainer.add(backBtn).width(210f).height(38f)
            return
        }

        if (state.needsSwitch) {
            buildPartySwitchMenu(state, forced = true)
            return
        }

        when (subMenu) {
            "moves" -> buildMovesMenu(state)
            "party" -> buildPartySwitchMenu(state, forced = false)
            "bag", "balls" -> buildUnifiedBattleBag(state)
            else -> buildRootMenu(state)
        }
    }

    private fun buildRootMenu(state: Pokemno.BattleState) {
        val totalBalls = game.state.bag.filter { it.isBall && it.quantity > 0 }.sumOf { it.quantity }
        val totalMeds = game.state.bag.filter { it.usableInBattle && !it.isBall && it.quantity > 0 }.sumOf { it.quantity }
        val isPvp = state.kind == Pokemno.BattleKind.BATTLE_KIND_PVP
        val isWild = state.kind == Pokemno.BattleKind.BATTLE_KIND_WILD

        fun rootCmd(title: String, iconName: String, tint: Color, subtitle: String = "", disabled: Boolean = false, onTap: () -> Unit): Table {
            val cell = Table().apply {
                background = game.skin.getDrawable("battle-btn")
                pad(8f, 14f, 8f, 14f)
                touchable = if (disabled) Touchable.disabled else Touchable.enabled
            }
            UiTheme.iconImage(iconName, if (disabled) UiTheme.textMuted else tint)?.let { cell.add(it).size(22f).padRight(10f) }
            val textCol = Table()
            textCol.add(Label(title, game.skin, "medium").apply {
                color = if (disabled) UiTheme.textMuted else Color.WHITE
            }).left().row()
            if (subtitle.isNotBlank()) {
                textCol.add(Label(subtitle, game.skin, "tiny").apply { color = if (disabled) UiTheme.textMuted else tint }).left()
            }
            cell.add(textCol).expandX().left()
            if (!disabled) {
                cell.addListener(object : ClickListener() {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1) cell.background = game.skin.getDrawable("battle-btn-hover")
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                            cell.background = game.skin.getDrawable("battle-btn")
                        }
                    }
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        game.audio.playSfx("blip", 0.7f)
                        onTap()
                    }
                })
            }
            return cell
        }

        val grid = Table()
        val fightBtn = rootCmd("LUCHAR", "sword", UiTheme.accentHover, "Elegir movimiento") {
            subMenu = "moves"
            rebuildActions(state, false)
        }
        val bagSub = when {
            isPvp -> "No disponible en PvP"
            isWild -> "Balls x$totalBalls · Meds x$totalMeds"
            else -> "Medicina x$totalMeds"
        }
        val bagBtn = rootCmd("MOCHILA", "bag", UiTheme.amber, bagSub, disabled = isPvp) {
            battleBagTab = if (isWild && totalBalls > 0 && state.canCatch) "balls" else "medicine"
            subMenu = "bag"
            rebuildActions(state, false)
        }
        val partyBtn = rootCmd("POKÉMON", "party", UiTheme.blue, "${game.state.party.count { it.hp > 0 }}/${game.state.party.size} activos") {
            subMenu = "party"
            rebuildActions(state, false)
        }
        val runBtn = rootCmd(if (isPvp) "RENDIRSE" else "HUIR", "run", UiTheme.crimson, if (isPvp) "Terminar duelo" else "Escapar") {
            if (actionPending) return@rootCmd
            actionPending = true
            game.ws.sendRun(state.battleId)
            rebuildActions(state, true)
        }

        grid.add(fightBtn).expand().fill().pad(3f)
        grid.add(bagBtn).expand().fill().pad(3f).row()
        grid.add(partyBtn).expand().fill().pad(3f)
        grid.add(runBtn).expand().fill().pad(3f)

        if (state.playerMon.canMegaEvolve && !state.playerMon.isMega && !state.megaAlreadyUsed) {
            val wrap = Table()
            wrap.add(grid).expand().fill().padRight(8f)
            val megaBtn = TextButton(if (megaSelected) "MEGA\nLISTA" else "MEGA\nEVOL.", game.skin, if (megaSelected) "warning" else "mega")
            megaBtn.addListener(click {
                megaSelected = !megaSelected
                rebuildActions(state, false)
            })
            wrap.add(megaBtn).width(84f).expandY().fillY().pad(3f)
            actionsContainer.add(wrap).expand().fill()
        } else {
            actionsContainer.add(grid).expand().fill()
        }
    }

    private fun buildMoveTooltip(mv: Pokemno.MoveView, user: Pokemno.PokemonView): Table =
        FloatingTooltipOverlay.buildPaperCard(game.skin, 265f) { inner ->
            val top = Table()
            top.add(Label(mv.name, game.skin, "paper-bold")).expandX().left()
            val catEs = when (mv.category.lowercase()) {
                "physical" -> "Físico"
                "special" -> "Especial"
                else -> "Estado"
            }
            val catCol = when (mv.category.lowercase()) {
                "physical" -> Color.valueOf("DC2626")
                "special" -> Color.valueOf("2563EB")
                else -> Color.valueOf("475569")
            }
            val typePill = Table().apply {
                background = UiTheme.pillDrawable(UiTheme.typeColor(mv.moveType))
                pad(1f, 6f, 1f, 6f)
                add(Label(mv.moveType, game.skin, "tiny").apply { color = Color.WHITE })
            }
            val catPill = Table().apply {
                background = UiTheme.pillDrawable(catCol)
                pad(1f, 6f, 1f, 6f)
                add(Label(catEs, game.skin, "tiny").apply { color = Color.WHITE })
            }
            top.add(typePill).padRight(4f)
            top.add(catPill)
            inner.add(top).width(252f).padBottom(5f).row()
            inner.add(FloatingTooltipOverlay.paperSeparator(game.skin, 252f)).padBottom(5f).row()

            val statsRow = Table()
            val powTxt = if (mv.power > 0) "${mv.power}" else "—"
            val accTxt = if (mv.accuracy > 0) "${mv.accuracy}%" else "—"
            statsRow.add(Label("Potencia: $powTxt", game.skin, "paper-bold")).padRight(14f)
            statsRow.add(Label("Precisión: $accTxt", game.skin, "paper")).padRight(14f)
            statsRow.add(Label("PP: ${mv.pp}/${mv.maxPp}", game.skin, "paper"))
            inner.add(statsRow).left().padBottom(4f).row()

            val hasStab = !mv.category.equals("status", true) &&
                user.typesList.any { it.equals(mv.moveType, ignoreCase = true) }
            if (hasStab) {
                inner.add(Label("▸ Bonificación STAB (×1.5 de daño)", game.skin, "paper-bold").apply {
                    color = Color.valueOf("15803D")
                }).left().padBottom(3f).row()
            }
            if (mv.description.isNotBlank()) {
                inner.add(FloatingTooltipOverlay.paperSeparator(game.skin, 252f)).padBottom(4f).row()
                inner.add(Label(mv.description, game.skin, "paper").apply { setWrap(true) }).width(252f).left()
            }
        }

    private fun buildMovesMenu(state: Pokemno.BattleState) {
        val header = Table()
        val back = TextButton("◂ Volver", game.skin, "ghost")
        back.addListener(click { tooltips.hide(); subMenu = "root"; rebuildActions(state, false) })
        header.add(back).width(78f).height(24f).padRight(8f)
        header.add(Label("Selecciona un movimiento (pasa el cursor para detalles)", game.skin, "tiny").apply {
            color = UiTheme.textMuted
        }).expandX().left()
        if (state.playerMon.canMegaEvolve && !state.playerMon.isMega && !state.megaAlreadyUsed) {
            val megaBtn = TextButton(if (megaSelected) "Mega: ON" else "Mega", game.skin, if (megaSelected) "warning" else "mega")
            megaBtn.addListener(click { megaSelected = !megaSelected; rebuildActions(state, false) })
            header.add(megaBtn).width(84f).height(24f)
        }
        actionsContainer.add(header).expandX().fillX().padBottom(4f).row()

        val moves = state.playerMon.movesList
        val hasAnyPP = moves.any { it.pp > 0 }
        if (!hasAnyPP) {
            val struggleBtn = TextButton("Combate (Sin PP)", game.skin, "danger").apply {
                isDisabled = actionPending
            }
            struggleBtn.addListener(click {
                if (actionPending) return@click
                tooltips.hide()
                actionPending = true
                val useMega = megaSelected
                megaSelected = false
                game.ws.sendBattleMove(state.battleId, 0, useMega)
                rebuildActions(state, true)
            })
            actionsContainer.add(struggleBtn).expand().fill().height(54f).pad(4f)
            return
        }

        val grid = Table()
        for (i in 0 until 4) {
            if (i < moves.size) {
                val mv = moves[i]
                val disabled = actionPending || mv.pp <= 0
                val eff = TypeChartClient.badgeFor(mv.category, mv.moveType, state.opponentMon.typesList)
                val cell = Table().apply {
                    background = game.skin.getDrawable("battle-btn")
                    pad(5f, 10f, 5f, 10f)
                    touchable = Touchable.enabled
                }
                val topRow = Table()
                topRow.add(Label(mv.name, game.skin, "small").apply {
                    color = if (disabled) UiTheme.textMuted else Color.WHITE
                }).expandX().left()
                val typeChip = Table().apply {
                    background = UiTheme.pillDrawable(UiTheme.typeColor(mv.moveType))
                    pad(1f, 6f, 1f, 6f)
                    add(Label(mv.moveType, game.skin, "tiny").apply { color = Color.WHITE })
                }
                topRow.add(typeChip).right()
                cell.add(topRow).expandX().fillX().row()

                val botRow = Table().apply { padTop(2f) }
                botRow.add(Label(eff.label, game.skin, "tiny").apply { color = eff.color }).expandX().left()
                botRow.add(Label("PP ${mv.pp}/${mv.maxPp}", game.skin, "tiny").apply {
                    color = if (mv.pp <= 0) UiTheme.crimson else UiTheme.textSecondary
                }).right()
                cell.add(botRow).expandX().fillX()

                cell.addListener(object : ClickListener() {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1) {
                            if (!disabled) cell.background = game.skin.getDrawable("battle-btn-hover")
                            tooltips.showAbove(cell, buildMoveTooltip(mv, state.playerMon))
                        }
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                            cell.background = game.skin.getDrawable("battle-btn")
                            tooltips.hideIfAnchor(cell)
                        }
                    }
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        if (disabled) return
                        tooltips.hide()
                        game.audio.playSfx("blip", 0.7f)
                        actionPending = true
                        val useMega = megaSelected
                        megaSelected = false
                        game.ws.sendBattleMove(state.battleId, mv.slot, useMega)
                        rebuildActions(state, true)
                    }
                })
                grid.add(cell).expand().fill().height(42f).pad(2f)
            } else {
                grid.add().expand().fill().height(42f).pad(2f)
            }
            if (i % 2 == 1) grid.row()
        }
        actionsContainer.add(grid).expand().fill()
    }

    private fun buildUnifiedBattleBag(state: Pokemno.BattleState) {
        val isWild = state.kind == Pokemno.BattleKind.BATTLE_KIND_WILD
        val header = Table()
        val back = TextButton("◂ Volver", game.skin, "ghost")
        back.addListener(click { tooltips.hide(); subMenu = "root"; rebuildActions(state, false) })
        header.add(back).width(78f).height(24f).padRight(8f)

        val medsBtn = TextButton("Medicina", game.skin, if (battleBagTab == "medicine") "primary" else "ghost")
        medsBtn.addListener(click { battleBagTab = "medicine"; rebuildActions(state, false) })
        header.add(medsBtn).height(24f).padRight(6f)

        if (isWild) {
            val ballsBtn = TextButton(
                if (state.canCatch) "Poké Balls" else "Poké Balls (Bloq.)",
                game.skin,
                if (battleBagTab == "balls") "accent" else "ghost",
            )
            ballsBtn.addListener(click { battleBagTab = "balls"; rebuildActions(state, false) })
            header.add(ballsBtn).height(24f).padRight(6f)
        }
        header.add().expandX()
        actionsContainer.add(header).expandX().fillX().padBottom(4f).row()

        val items = if (battleBagTab == "balls" && isWild) {
            game.state.bag.filter { it.isBall && it.quantity > 0 }
        } else {
            game.state.bag.filter { it.usableInBattle && !it.isBall && it.quantity > 0 }
        }
        val grid = Table().apply { top().left() }
        if (items.isEmpty()) {
            grid.add(Label("No tienes objetos disponibles en esta pestaña.", game.skin, "muted")).pad(12f)
        } else {
            items.forEachIndexed { idx, it ->
                val cell = Table().apply {
                    background = game.skin.getDrawable("battle-btn")
                    pad(4f, 8f, 4f, 8f)
                    touchable = Touchable.enabled
                }
                UiTheme.itemIcon(it.itemId)?.let { tex ->
                    cell.add(Image(tex).apply { setScaling(Scaling.fit) }).size(22f).padRight(6f)
                }
                cell.add(Label(it.name, game.skin, "tiny")).expandX().left()
                cell.add(Label("x${it.quantity}", game.skin, "tiny").apply { color = UiTheme.gold }).right()
                cell.addListener(object : ClickListener() {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1) {
                            cell.background = game.skin.getDrawable("battle-btn-hover")
                            val tip = FloatingTooltipOverlay.buildPaperCard(game.skin, 235f) { inner ->
                                inner.add(Label(it.name, game.skin, "paper-bold")).row()
                                if (it.isBall && it.catchMult > 0f) {
                                    inner.add(Label("Ratio de captura: ${it.catchMult}×", game.skin, "paper-bold")).row()
                                }
                                if (it.description.isNotBlank()) {
                                    inner.add(Label(it.description, game.skin, "paper").apply { setWrap(true) }).width(222f)
                                }
                            }
                            tooltips.showAbove(cell, tip)
                        }
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                            cell.background = game.skin.getDrawable("battle-btn")
                            tooltips.hideIfAnchor(cell)
                        }
                    }
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        if (actionPending) return
                        tooltips.hide()
                        actionPending = true
                        subMenu = "root"
                        if (it.isBall) game.ws.sendThrowBall(state.battleId, it.itemId)
                        else game.ws.sendBattleItem(state.battleId, it.itemId)
                        rebuildActions(state, true)
                    }
                })
                grid.add(cell).width(240f).height(34f).padRight(6f).padBottom(4f)
                if (idx % 3 == 2) grid.row()
            }
        }
        actionsContainer.add(ScrollPane(grid, game.skin).apply { setScrollingDisabled(true, false) }).expand().fill()
    }

    private fun buildPartySwitchMenu(state: Pokemno.BattleState, forced: Boolean) {
        val header = Table()
        if (!forced) {
            val back = TextButton("◂ Volver", game.skin, "ghost")
            back.addListener(click { tooltips.hide(); subMenu = "root"; rebuildActions(state, false) })
            header.add(back).width(78f).height(24f).padRight(8f)
        }
        val title = if (forced) "Tu Pokémon se debilitó · Elige relevo" else "Cambiar Pokémon"
        header.add(Label(title, game.skin, "tiny").apply {
            if (forced) color = UiTheme.amber
        }).expandX().left()
        actionsContainer.add(header).expandX().fillX().padBottom(4f).row()

        val grid = Table().apply { top().left() }
        game.state.party.forEachIndexed { idx, mon ->
            val isCurrent = mon.id == state.playerMon.id
            val disabled = isCurrent || mon.hp <= 0 || actionPending
            val cell = Table().apply {
                background = game.skin.getDrawable(if (isCurrent) "slate-slot-hover" else "battle-btn")
                pad(4f, 8f, 4f, 8f)
                touchable = if (disabled) Touchable.disabled else Touchable.enabled
            }
            game.loadPokemonSprite(mon.speciesId, "icon", mon.isShiny, mon.formId)?.let { tex ->
                cell.add(Image(tex).apply {
                    setScaling(Scaling.fit)
                    if (mon.hp <= 0) color = Color(0.4f, 0.4f, 0.4f, 0.65f)
                }).size(26f).padRight(6f)
            }
            val info = Table()
            val statusTxt = UiTheme.statusBadge(mon.status)?.first?.let { " [$it]" } ?: ""
            info.add(Label("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}$statusTxt", game.skin, "tiny").apply {
                color = if (mon.hp <= 0) UiTheme.textMuted else Color.WHITE
            }).left().row()
            val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
            val barRow = Table()
            barRow.add(buildBar(hpRatio, UiTheme.hpColor(hpRatio), 88f, 4f)).padRight(5f)
            barRow.add(Label("${mon.hp}/${mon.maxHp}", game.skin, "tiny").apply { color = UiTheme.textMuted })
            info.add(barRow).left()
            cell.add(info).expandX().left()

            if (!disabled) {
                cell.addListener(object : ClickListener() {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1) cell.background = game.skin.getDrawable("battle-btn-hover")
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                            cell.background = game.skin.getDrawable("battle-btn")
                        }
                    }
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        tooltips.hide()
                        actionPending = true
                        subMenu = "root"
                        game.ws.sendSwitchPokemon(state.battleId, mon.id)
                        rebuildActions(state, true)
                    }
                })
            }
            grid.add(cell).expandX().fillX().height(38f).pad(2f)
            if (idx % 3 == 2) grid.row()
        }
        actionsContainer.add(grid).expand().fill()
    }

    override fun render(delta: Float) {
        animTime += delta
        if (introFadeAlpha > 0f) introFadeAlpha = (introFadeAlpha - delta * 2.8f).coerceAtLeast(0f)

        drainEvents()
        if (game.screen !== this) return

        // Keyboard fast-forward for battle text/beats
        if (isAnimating() && (Gdx.input.isKeyJustPressed(Input.Keys.SPACE) || Gdx.input.isKeyJustPressed(Input.Keys.ENTER) || Gdx.input.isKeyJustPressed(Input.Keys.E))) {
            fastForwardCurrentBeat()
        }

        if (currentBeat == null && beatQueue.isNotEmpty()) {
            startNextBeat()
        }
        updateCurrentBeat(delta)
        updateTypewriter(delta)

        // Compute dynamic sprite transforms (slide-in, breathing bob, lunge, hit shake, blink, faint drop)
        val slideOffsetOpp = (1f - introSlideProgress) * 240f
        val slideOffsetPl = -(1f - introSlideProgress) * 240f

        val opBob = if (faintDropOpponent > 0f) 0f else sin(animTime * 2.5f) * 3.5f
        val plBob = if (faintDropPlayer > 0f) 0f else sin(animTime * 2.2f + 1.2f) * 3f

        val opShake = if (shakeOpponent > 0f) {
            shakeOpponent = (shakeOpponent - delta).coerceAtLeast(0f)
            sin(animTime * 68f) * 11f
        } else 0f
        val plShake = if (shakePlayer > 0f) {
            shakePlayer = (shakePlayer - delta).coerceAtLeast(0f)
            sin(animTime * 68f) * 11f
        } else 0f

        val opLungeX = if (lungeOpponent > 0f) {
            lungeOpponent = (lungeOpponent - delta).coerceAtLeast(0f)
            -sin((lungeOpponent / 0.24f) * PI.toFloat()) * 42f
        } else 0f
        val plLungeX = if (lungePlayer > 0f) {
            lungePlayer = (lungePlayer - delta).coerceAtLeast(0f)
            sin((lungePlayer / 0.24f) * PI.toFloat()) * 42f
        } else 0f

        if (blinkOpponent > 0f) blinkOpponent = (blinkOpponent - delta).coerceAtLeast(0f)
        if (blinkPlayer > 0f) blinkPlayer = (blinkPlayer - delta).coerceAtLeast(0f)
        if (attackFxTimer > 0f) attackFxTimer = (attackFxTimer - delta).coerceAtLeast(0f)
        if (shinySparkleTimer > 0f) shinySparkleTimer = (shinySparkleTimer - delta).coerceAtLeast(0f)

        opponentSpriteImg?.let { img ->
            img.isVisible = !oppHiddenInBall && (blinkOpponent <= 0f || ((animTime * 28f).toInt() and 1) == 0)
            img.setPosition(slideOffsetOpp + opShake + opLungeX, opBob - faintDropOpponent * 140f)
            img.color = Color(1f, 1f, 1f, (1f - faintDropOpponent).coerceIn(0f, 1f))
        }
        playerSpriteImg?.let { img ->
            img.isVisible = blinkPlayer <= 0f || ((animTime * 28f).toInt() and 1) == 0
            img.setPosition(slideOffsetPl + plShake + plLungeX, plBob - faintDropPlayer * 140f)
            img.color = Color(1f, 1f, 1f, (1f - faintDropPlayer).coerceIn(0f, 1f))
        }

        Gdx.gl.glClearColor(0.03f, 0.05f, 0.08f, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)

        val bgTex = game.loadBattleBackground(game.state.battleEnv)
        val framed = game.state.showOverworldInBattle
        val bx = if (framed) 44f else 0f
        val by = if (framed) 144f else 144f
        val bw = if (framed) 1192f else 1280f
        val bh = if (framed) 552f else 576f

        game.batch.projectionMatrix = stage.camera.combined
        game.batch.begin()
        if (framed) {
            val mapVis = game.maps.getVisuals(game.state.mapId)
            if (mapVis != null) {
                val scale = 3.6f
                val mw = mapVis.ground.width * scale
                val mh = mapVis.ground.height * scale
                val ox = (1280f - mw) / 2f
                val oy = (720f - mh) / 2f
                game.batch.color = Color(0.24f, 0.28f, 0.34f, 1f)
                game.batch.draw(mapVis.ground, ox, oy, mw, mh)
                game.batch.draw(mapVis.overhead, ox, oy, mw, mh)
                game.batch.color = Color.WHITE
            }
        }
        if (bgTex != null) {
            game.batch.color = Color(0.92f, 0.95f, 0.97f, 1f)
            game.batch.draw(bgTex, bx, by, bw, bh)
            game.batch.color = Color.WHITE
        }
        game.batch.end()

        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = stage.camera.combined
        if (framed) {
            shapeRenderer.begin(ShapeRenderer.ShapeType.Line)
            shapeRenderer.color = Color(0.32f, 0.44f, 0.58f, 0.72f)
            shapeRenderer.rect(bx - 1f, by - 1f, bw + 2f, bh + 2f)
            shapeRenderer.end()
        }
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        shapeRenderer.rect(
            bx, by, bw, 92f,
            Color(0.03f, 0.04f, 0.06f, 0.65f), Color(0.03f, 0.04f, 0.06f, 0.65f),
            Color(0.03f, 0.04f, 0.06f, 0.0f), Color(0.03f, 0.04f, 0.06f, 0.0f),
        )
        shapeRenderer.rect(
            bx, by + bh - 110f, bw, 110f,
            Color(0.03f, 0.04f, 0.06f, 0.0f), Color(0.03f, 0.04f, 0.06f, 0.0f),
            Color(0.03f, 0.04f, 0.06f, 0.38f), Color(0.03f, 0.04f, 0.06f, 0.38f),
        )
        shapeRenderer.end()

        stage.act(delta)
        stage.draw()

        // Render Weather, Type Attack FX, Shiny Sparkles, and Multi-Shake Poké Ball Sequence
        renderBattleFx()

        if (flashAlpha > 0.01f) {
            flashAlpha = (flashAlpha - delta * 1.6f).coerceAtLeast(0f)
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = stage.camera.combined
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            shapeRenderer.color = Color(flashColor.r, flashColor.g, flashColor.b, flashAlpha)
            shapeRenderer.rect(0f, 0f, 1280f, 720f)
            shapeRenderer.end()
        }

        if (introFadeAlpha > 0.01f) {
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = stage.camera.combined
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            shapeRenderer.color = Color(0.02f, 0.03f, 0.05f, introFadeAlpha)
            shapeRenderer.rect(0f, 0f, 1280f, 720f)
            shapeRenderer.end()
        }
    }

    private fun renderBattleFx() {
        val activeCatch = currentBeat?.takeIf { it.kind == "catch" }
        val activeMega = currentBeat?.takeIf { it.kind == "mega" }
        if (currentWeather == "none" && attackFxTimer <= 0f && shinySparkleTimer <= 0f && activeCatch == null && activeMega == null) {
            return
        }

        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = stage.camera.combined
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)

        // 1) Weather particles
        when (currentWeather) {
            "rain" -> {
                shapeRenderer.color = Color(0.45f, 0.78f, 1f, 0.42f)
                for (i in 0 until 45) {
                    val rx = ((i * 97 + (animTime * 220f).toInt()) % 1280).toFloat()
                    val ry = (720f - ((i * 53 + (animTime * 640f).toInt()) % 560))
                    shapeRenderer.rectLine(rx, ry, rx - 6f, ry - 18f, 2f)
                }
            }
            "sand" -> {
                shapeRenderer.color = Color(0.86f, 0.70f, 0.40f, 0.35f)
                for (i in 0 until 55) {
                    val sx = ((i * 73 + (animTime * 480f).toInt()) % 1280).toFloat()
                    val sy = 180f + ((i * 41) % 520)
                    shapeRenderer.circle(sx, sy, 2.5f)
                }
            }
            "hail" -> {
                shapeRenderer.color = Color(0.85f, 0.96f, 1f, 0.65f)
                for (i in 0 until 40) {
                    val hx = ((i * 89 + (animTime * 90f).toInt()) % 1280).toFloat()
                    val hy = (720f - ((i * 61 + (animTime * 260f).toInt()) % 540))
                    shapeRenderer.circle(hx, hy, 3.2f)
                }
            }
            "sun" -> {
                shapeRenderer.color = Color(1f, 0.85f, 0.35f, 0.09f)
                shapeRenderer.rect(0f, 165f, 1280f, 555f)
            }
        }

        // 2) Type-colored attack visual (Physical slash/burst, Special beam/orb, Status aura)
        if (attackFxTimer > 0f) {
            val p = (1f - attackFxTimer / attackFxDuration.coerceAtLeast(0.05f)).coerceIn(0f, 1f)
            val fromX = if (attackFxTargetSide == "opponent") 310f else 975f
            val fromY = if (attackFxTargetSide == "opponent") 300f else 485f
            val toX = if (attackFxTargetSide == "opponent") 975f else 310f
            val toY = if (attackFxTargetSide == "opponent") 485f else 300f
            val col = attackFxColor
            when (attackFxCategory) {
                "special" -> {
                    val beamP = (p / 0.65f).coerceIn(0f, 1f)
                    val px = fromX + (toX - fromX) * beamP
                    val py = fromY + (toY - fromY) * beamP
                    shapeRenderer.color = Color(col.r, col.g, col.b, (1f - p) * 0.85f)
                    shapeRenderer.rectLine(fromX, fromY, px, py, 10f * (1f - p * 0.5f))
                    shapeRenderer.color = Color(1f, 1f, 1f, (1f - p) * 0.8f)
                    shapeRenderer.circle(px, py, 16f + p * 26f)
                    if (p > 0.5f) {
                        val bp = (p - 0.5f) / 0.5f
                        for (k in 0 until 8) {
                            val ang = k * (PI.toFloat() / 4f) + p * 2f
                            val rad = 18f + bp * 72f
                            shapeRenderer.color = Color(col.r, col.g, col.b, 1f - bp)
                            shapeRenderer.circle(toX + cos(ang) * rad, toY + sin(ang) * rad, 6f * (1f - bp * 0.4f))
                        }
                    }
                }
                "status" -> {
                    val cx = if (attackFxTargetSide == "opponent") 975f else 310f
                    val cy = if (attackFxTargetSide == "opponent") 485f else 300f
                    for (k in 0 until 10) {
                        val ang = k * (PI.toFloat() / 5f) + p * 4f
                        val rad = 35f + sin(p * PI.toFloat()) * 42f
                        val lift = p * 55f
                        shapeRenderer.color = Color(col.r, col.g, col.b, (1f - p) * 0.9f)
                        shapeRenderer.circle(cx + cos(ang) * rad, cy - 25f + lift + sin(ang) * 14f, 5.5f)
                    }
                }
                else -> {
                    // Physical slash cross + radial impact sparks
                    val a = (1f - p).coerceIn(0f, 1f)
                    val len = 25f + p * 68f
                    shapeRenderer.color = Color(col.r, col.g, col.b, a * 0.9f)
                    shapeRenderer.rectLine(toX - len, toY - len * 0.7f, toX + len, toY + len * 0.7f, 7f * a)
                    shapeRenderer.rectLine(toX - len * 0.7f, toY + len, toX + len * 0.7f, toY - len, 6f * a)
                    for (k in 0 until 8) {
                        val ang = k * (PI.toFloat() / 4f)
                        val r = 12f + p * 75f
                        shapeRenderer.color = Color(1f, 0.96f, 0.85f, a)
                        shapeRenderer.circle(toX + cos(ang) * r, toY + sin(ang) * r, 5f * a)
                    }
                }
            }
        }

        // 3) Mega Evolution pulsing aura
        if (activeMega != null) {
            val p = (beatElapsed / activeMega.duration).coerceIn(0f, 1f)
            val cx = if (activeMega.side == "opponent") 975f else 310f
            val cy = if (activeMega.side == "opponent") 485f else 300f
            for (k in 0 until 12) {
                val ang = k * (PI.toFloat() / 6f) + p * 6f
                val rad = 20f + sin(p * PI.toFloat()) * 110f
                val c = if (k % 3 == 0) UiTheme.violet else if (k % 3 == 1) UiTheme.blue else UiTheme.gold
                shapeRenderer.color = Color(c.r, c.g, c.b, (1f - p * 0.7f))
                shapeRenderer.circle(cx + cos(ang) * rad, cy + sin(ang) * rad, 8f * (1f - p * 0.4f))
            }
        }

        // 4) Shiny sparkle star ring
        if (shinySparkleTimer > 0f) {
            val p = 1f - (shinySparkleTimer / 0.85f).coerceIn(0f, 1f)
            val cx = if (shinySparkleSide == "opponent") 975f else 310f
            val cy = if (shinySparkleSide == "opponent") 485f else 300f
            for (k in 0 until 10) {
                val ang = k * (PI.toFloat() / 5f) + p * 3.5f
                val r = 30f + p * 85f
                shapeRenderer.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, 1f - p)
                shapeRenderer.circle(cx + cos(ang) * r, cy + sin(ang) * r, 6.5f * (1f - p * 0.5f))
            }
        }

        // 5) Authentic Multi-Shake Poké Ball capture sequence
        if (activeCatch != null) {
            val sc = speedScale()
            val throwEnd = 0.48f * sc
            val absorbEnd = 0.76f * sc
            val bounceEnd = 1.04f * sc
            val wobbleStep = 0.55f * sc
            val resultStart = bounceEnd + activeCatch.shakes * wobbleStep

            var bx = 975f
            var by = 465f
            var tilt = 0f

            when {
                beatElapsed < throwEnd -> {
                    val t = (beatElapsed / throwEnd).coerceIn(0f, 1f)
                    bx = 320f + (975f - 320f) * t
                    by = 280f + (505f - 280f) * t + sin(t * PI.toFloat()) * 160f
                }
                beatElapsed < absorbEnd -> {
                    bx = 975f
                    by = 505f
                }
                beatElapsed < bounceEnd -> {
                    val t = ((beatElapsed - absorbEnd) / (bounceEnd - absorbEnd)).coerceIn(0f, 1f)
                    bx = 975f
                    by = 445f + abs(sin(t * PI.toFloat() * 2f)) * 55f * (1f - t * 0.6f)
                }
                beatElapsed < resultStart -> {
                    val localT = ((beatElapsed - bounceEnd) % wobbleStep) / wobbleStep
                    val w = if (localT < 0.55f) sin((localT / 0.55f) * PI.toFloat() * 2f) * 14f else 0f
                    bx = 975f + w
                    by = 445f
                    tilt = w
                }
                else -> {
                    bx = 975f
                    by = 445f
                }
            }

            // Draw classic 2-tone Poké Ball (red top, white bottom, dark band, center button)
            val capturedDone = beatElapsed >= resultStart && activeCatch.caught
            val escapedDone = beatElapsed >= resultStart && !activeCatch.caught
            if (!escapedDone) {
                shapeRenderer.color = if (capturedDone) Color.valueOf("D97706") else Color.valueOf("DC2626")
                shapeRenderer.circle(bx, by, 16f)
                shapeRenderer.color = Color.WHITE
                shapeRenderer.arc(bx, by, 15.5f, 180f, 180f)
                shapeRenderer.color = Color(0.08f, 0.10f, 0.14f, 1f)
                shapeRenderer.rectLine(bx - 16f, by, bx + 16f, by, 3.2f)
                shapeRenderer.circle(bx + tilt * 0.15f, by, 5.5f)
                shapeRenderer.color = if (capturedDone) UiTheme.gold else Color.WHITE
                shapeRenderer.circle(bx + tilt * 0.15f, by, 3.2f)
            }
            if (capturedDone) {
                val sp = ((beatElapsed - resultStart) / (0.75f * sc)).coerceIn(0f, 1f)
                for (k in 0 until 6) {
                    val ang = k * (PI.toFloat() / 3f) + 0.4f
                    val dist = 18f + sp * 54f
                    shapeRenderer.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, 1f - sp)
                    shapeRenderer.circle(bx + cos(ang) * dist, by + sin(ang) * dist + sp * 18f, 5.5f * (1f - sp * 0.4f))
                }
            }
        }

        shapeRenderer.end()
    }

    private fun drainEvents() {
        while (true) {
            val ev = game.state.pendingEvents.poll() ?: break
            when (ev) {
                is GameEvent.BattleUpdated -> enqueueStateUpdate(ev.state)
                is GameEvent.MoveLearnPrompted -> {
                    deferredMovePrompts.addLast(ev)
                }
                is GameEvent.DialogReceived -> {
                    beatQueue.addLast(BattleBeat(kind = "message", text = ev.text, duration = 0.70f * speedScale()))
                }
                is GameEvent.ErrorReceived -> {
                    actionPending = false
                    startTypewriterText(ev.message)
                    (displayedState ?: game.state.activeBattle)?.let { rebuildActions(it, isAnimating()) }
                }
                is GameEvent.ConnectionChanged -> {
                    if (!ev.connected) {
                        actionPending = false
                        startTypewriterText("Conexión interrumpida: ${ev.detail}. Reconectando...")
                        (displayedState ?: game.state.activeBattle)?.let { rebuildActions(it, false) }
                    } else {
                        startTypewriterText("Conexión restablecida.")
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

    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }
}
