package com.pokemno.client.screen

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.pokemno.client.PokemnoGame
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno
import kotlin.math.roundToInt

/** One sequenced animation step executed in order by BattleDirector. */
internal data class BattleBeat(
    val kind: String,
    val text: String = "",
    val side: String = "",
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

/** Sequences battle animation beats, typewriter log output, and smooth HP/EXP interpolation. */
internal class BattleDirector(
    private val game: PokemnoGame,
    private val fx: BattleFxState,
    private val logLabel: Label,
    private val logHintLabel: Label,
    private val onCommitFinalState: (Pokemno.BattleState) -> Unit,
    private val onHpVisualUpdate: (side: String, hpInt: Int, maxHp: Int) -> Unit,
    private val onExpVisualUpdate: (expInt: Int, expMax: Int) -> Unit,
    private val onMegaSpritesRefresh: (Pokemno.BattleState) -> Unit,
    private val onSwitchRefresh: (side: String, Pokemno.BattleState) -> Unit,
) {
    private val beatQueue = ArrayDeque<BattleBeat>()
    var currentBeat: BattleBeat? = null
        private set
    var beatElapsed: Float = 0f
        private set

    private var beatStartHp: Float = 0f
    private var beatStartExp: Float = 0f
    private var lastWobbleIndex: Int = 0
    private var catchBurstPlayed: Boolean = false
    private var displayedLogFull: String = ""
    private var displayedLogChars: Int = 0
    private var displayedLogCharAcc: Float = 0f

    var displayedState: Pokemno.BattleState? = null
    var pendingFinalState: Pokemno.BattleState? = null
    var visPlayerHp: Float = 1f
    var visPlayerMaxHp: Int = 1
    var visOppHp: Float = 1f
    var visOppMaxHp: Int = 1
    var visPlayerExp: Float = 0f
    var visPlayerExpMax: Int = 1
    var lastRenderedPlayerHpInt: Int = -1
    var lastRenderedOppHpInt: Int = -1
    var lastRenderedExpPct: Int = -1

    fun speedScale(): Float = if (game.state.battleAnimSpeed == "agile") 0.58f else 1.0f

    fun isAnimating(): Boolean = currentBeat != null || beatQueue.isNotEmpty()

    fun enqueueIntro(state: Pokemno.BattleState) {
        val sc = speedScale()
        val introText = state.eventsList.firstOrNull { it.kind == "intro" }?.text ?: "¡Comienza el combate!"
        beatQueue.addLast(BattleBeat(kind = "intro", text = introText, duration = 1.05f * sc))
        state.eventsList.filter { it.kind != "intro" }.forEach { enqueueServerEvent(it) }
        beatQueue.addLast(BattleBeat(kind = "commit", duration = 0.01f, commitState = state))
    }

    fun enqueueStateUpdate(state: Pokemno.BattleState): Boolean {
        val prev = pendingFinalState ?: displayedState
        pendingFinalState = state
        if (state.eventsList.isEmpty()) {
            return false
        }
        state.eventsList.forEach { enqueueServerEvent(it) }
        if (prev != null && prev.playerMon.id == state.playerMon.id &&
            (state.playerMon.exp > prev.playerMon.exp || state.playerMon.level > prev.playerMon.level)
        ) {
            val sc = speedScale()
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
        return true
    }

    fun enqueueMessage(text: String) {
        beatQueue.addLast(BattleBeat(kind = "message", text = text, duration = 0.70f * speedScale()))
    }

    fun update(delta: Float) {
        if (currentBeat == null && beatQueue.isNotEmpty()) {
            startNextBeat()
        }
        updateCurrentBeat(delta)
        updateTypewriter(delta)
    }

    fun fastForwardCurrentBeat() {
        val beat = currentBeat ?: return
        if (displayedLogChars < displayedLogFull.length) {
            displayedLogChars = displayedLogFull.length
            logLabel.setText(displayedLogFull)
        }
        if (beat.kind != "catch") {
            beatElapsed = (beat.duration - 0.02f).coerceAtLeast(beatElapsed)
        }
    }

    fun startTypewriterText(text: String) {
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

    private fun enqueueServerEvent(ev: Pokemno.BattleEvent) {
        val sc = speedScale()
        when (ev.kind) {
            "damage" -> {
                val dur = (if (ev.effectiveness == 2) 0.98f else 0.85f) * sc
                beatQueue.addLast(
                    BattleBeat(
                        kind = "damage", text = ev.text, side = ev.side,
                        targetHp = ev.hpAfter, maxHp = ev.maxHp,
                        moveType = ev.moveType, moveCategory = ev.moveCategory,
                        effectiveness = ev.effectiveness, duration = dur,
                    ),
                )
            }
            "heal" -> beatQueue.addLast(BattleBeat(kind = "heal", text = ev.text, side = ev.side, targetHp = ev.hpAfter, maxHp = ev.maxHp, duration = 0.72f * sc))
            "catch_attempt" -> {
                val shakes = ev.shakes.coerceIn(0, 3)
                val totalDur = (1.04f + shakes * 0.55f + 0.75f) * sc
                beatQueue.addLast(BattleBeat(kind = "catch", text = ev.text, side = "opponent", caught = ev.caught, shakes = shakes, duration = totalDur))
            }
            "faint" -> beatQueue.addLast(BattleBeat(kind = "faint", text = ev.text, side = ev.side, duration = 0.75f * sc))
            "mega_evolve" -> beatQueue.addLast(BattleBeat(kind = "mega", text = ev.text, side = ev.side, duration = 1.05f * sc))
            "switch", "send_out" -> beatQueue.addLast(BattleBeat(kind = "switch", text = ev.text, side = ev.side, duration = 0.70f * sc))
            "level_up", "evolve" -> beatQueue.addLast(BattleBeat(kind = "level_up", text = ev.text, side = "player", duration = 0.90f * sc))
            "badge" -> beatQueue.addLast(BattleBeat(kind = "badge", text = ev.text, duration = 1.10f * sc))
            "status_move" -> beatQueue.addLast(BattleBeat(kind = "status_move", text = ev.text, side = ev.side, moveType = ev.moveType, duration = 0.72f * sc))
            else -> beatQueue.addLast(
                BattleBeat(
                    kind = ev.kind.ifBlank { "message" }, text = ev.text, side = ev.side,
                    targetHp = if (ev.hpAfter > 0) ev.hpAfter else -1, duration = 0.68f * sc,
                ),
            )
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
            next.commitState?.let { onCommitFinalState(it) }
            currentBeat = null
            if (beatQueue.isNotEmpty()) startNextBeat()
            return
        }

        if (next.text.isNotBlank()) startTypewriterText(next.text)
        logHintLabel.setText("Espacio / Clic para acelerar ▸")

        val state = displayedState ?: pendingFinalState
        when (next.kind) {
            "intro" -> {
                if (state != null) {
                    if (state.opponentMon.speciesId > 0) game.audio.playCry(state.opponentMon.speciesId)
                    if (state.opponentMon.isShiny) {
                        fx.shinySparkleTimer = 0.85f
                        fx.shinySparkleSide = "opponent"
                        game.audio.playSfx("shiny")
                    } else if (state.playerMon.isShiny) {
                        fx.shinySparkleTimer = 0.85f
                        fx.shinySparkleSide = "player"
                        game.audio.playSfx("shiny")
                    }
                }
            }
            "damage" -> triggerDamageBeat(next)
            "heal" -> {
                beatStartHp = if (next.side == "opponent") visOppHp else visPlayerHp
                game.audio.playSfx("heal", 0.7f)
                fx.flashColor = UiTheme.accentHover
                fx.flashAlpha = 0.16f
            }
            "status_move" -> {
                fx.attackFxTargetSide = next.side.ifBlank { "player" }
                fx.attackFxCategory = "status"
                fx.attackFxColor = BattleHudWidgets.typeColorFromConst(next.moveType)
                fx.attackFxDuration = 0.46f * speedScale()
                fx.attackFxTimer = fx.attackFxDuration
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
                fx.oppHiddenInBall = false
            }
            "faint" -> {
                game.audio.playSfx("faint")
                if (next.side == "opponent") fx.faintDropOpponent = 0.01f else fx.faintDropPlayer = 0.01f
            }
            "mega" -> {
                game.audio.playSfx("mega")
                fx.flashColor = UiTheme.violet
                fx.flashAlpha = 0.48f
                pendingFinalState?.let { fs ->
                    onMegaSpritesRefresh(fs)
                    if (next.side == "player") game.audio.playCry(fs.playerMon.speciesId)
                    else game.audio.playCry(fs.opponentMon.speciesId)
                }
            }
            "switch" -> {
                game.audio.playSfx("switch")
                fx.faintDropOpponent = 0f
                fx.faintDropPlayer = 0f
                fx.oppHiddenInBall = false
                pendingFinalState?.let { fs ->
                    if (next.side == "opponent") {
                        visOppHp = fs.opponentMon.hp.toFloat()
                        visOppMaxHp = fs.opponentMon.maxHp.coerceAtLeast(1)
                        onSwitchRefresh("opponent", fs)
                        game.audio.playCry(fs.opponentMon.speciesId)
                    } else {
                        visPlayerHp = fs.playerMon.hp.toFloat()
                        visPlayerMaxHp = fs.playerMon.maxHp.coerceAtLeast(1)
                        onSwitchRefresh("player", fs)
                        game.audio.playCry(fs.playerMon.speciesId)
                    }
                }
            }
            "level_up" -> {
                game.audio.playSfx("level_up")
                fx.flashColor = UiTheme.blue
                fx.flashAlpha = 0.30f
            }
            "exp_gain" -> {
                beatStartExp = visPlayerExp
                if (next.targetExpMax > 0) visPlayerExpMax = next.targetExpMax
                game.audio.playSfx("exp", 0.75f)
            }
            "badge" -> {
                game.audio.playSfx("badge")
                fx.flashColor = UiTheme.gold
                fx.flashAlpha = 0.32f
            }
            "flee" -> game.audio.playSfx("flee")
        }
    }

    private fun triggerDamageBeat(next: BattleBeat) {
        val isTargetOpp = next.side == "opponent"
        beatStartHp = if (isTargetOpp) visOppHp else visPlayerHp
        if (next.maxHp > 0) {
            if (isTargetOpp) visOppMaxHp = next.maxHp else visPlayerMaxHp = next.maxHp
        }
        if (isTargetOpp) {
            fx.lungePlayer = 0.24f
            fx.shakeOpponent = 0.36f
            fx.blinkOpponent = 0.36f
        } else {
            fx.lungeOpponent = 0.24f
            fx.shakePlayer = 0.36f
            fx.blinkPlayer = 0.36f
        }
        fx.attackFxTargetSide = next.side.ifBlank { "opponent" }
        fx.attackFxCategory = next.moveCategory.ifBlank { "physical" }
        fx.attackFxColor = BattleHudWidgets.typeColorFromConst(next.moveType)
        fx.attackFxDuration = 0.42f * speedScale()
        fx.attackFxTimer = fx.attackFxDuration

        when (next.effectiveness) {
            2 -> {
                game.audio.playSfx("super_effective")
                fx.flashColor = Color(1f, 0.92f, 0.65f, 1f)
                fx.flashAlpha = 0.30f
            }
            1 -> {
                game.audio.playSfx("not_effective")
                fx.flashColor = Color(0.8f, 0.85f, 0.9f, 1f)
                fx.flashAlpha = 0.14f
            }
            -1 -> game.audio.playSfx("blip")
            else -> {
                game.audio.playSfx("hit")
                fx.flashColor = Color(1f, 0.96f, 0.88f, 1f)
                fx.flashAlpha = 0.22f
            }
        }
    }

    private fun updateCurrentBeat(delta: Float) {
        val beat = currentBeat ?: return
        beatElapsed += delta
        val p = (beatElapsed / beat.duration).coerceIn(0f, 1f)

        when (beat.kind) {
            "intro" -> fx.introSlideProgress = (p / 0.55f).coerceIn(0f, 1f)
            "damage", "heal" -> {
                if (beat.targetHp >= 0) {
                    val hpP = ((p - 0.22f) / 0.65f).coerceIn(0f, 1f)
                    val curVal = beatStartHp + (beat.targetHp.toFloat() - beatStartHp) * hpP
                    if (beat.side == "opponent") {
                        visOppHp = curVal
                        val hpInt = curVal.roundToInt().coerceIn(0, visOppMaxHp)
                        if (hpInt != lastRenderedOppHpInt) {
                            lastRenderedOppHpInt = hpInt
                            onHpVisualUpdate("opponent", hpInt, visOppMaxHp)
                        }
                    } else if (beat.side == "player") {
                        visPlayerHp = curVal
                        val hpInt = curVal.roundToInt().coerceIn(0, visPlayerMaxHp)
                        if (hpInt != lastRenderedPlayerHpInt) {
                            lastRenderedPlayerHpInt = hpInt
                            onHpVisualUpdate("player", hpInt, visPlayerMaxHp)
                        }
                    }
                }
            }
            "exp_gain" -> {
                if (beat.targetExp >= 0) {
                    val curExp = beatStartExp + (beat.targetExp.toFloat() - beatStartExp) * p
                    visPlayerExp = curExp
                    val pct = ((curExp / visPlayerExpMax.coerceAtLeast(1)) * 100f).toInt()
                    if (pct != lastRenderedExpPct) {
                        lastRenderedExpPct = pct
                        onExpVisualUpdate(curExp.roundToInt(), visPlayerExpMax)
                    }
                }
            }
            "faint" -> if (beat.side == "opponent") fx.faintDropOpponent = p else fx.faintDropPlayer = p
            "catch" -> updateCatchBeat(beat)
        }

        if (beatElapsed >= beat.duration) {
            if ((beat.kind == "damage" || beat.kind == "heal") && beat.targetHp >= 0) {
                if (beat.side == "opponent") visOppHp = beat.targetHp.toFloat()
                else if (beat.side == "player") visPlayerHp = beat.targetHp.toFloat()
            }
            if (beat.kind == "intro") fx.introSlideProgress = 1f
            currentBeat = null
            if (beatQueue.isNotEmpty()) startNextBeat() else logHintLabel.setText("")
        }
    }

    private fun updateCatchBeat(beat: BattleBeat) {
        val sc = speedScale()
        val absorbTime = 0.48f * sc
        val wobbleStart = 1.04f * sc
        val wobbleStep = 0.55f * sc
        if (beatElapsed >= absorbTime && !fx.oppHiddenInBall && !catchBurstPlayed) {
            fx.oppHiddenInBall = true
            fx.flashColor = Color(1f, 0.92f, 0.85f, 1f)
            fx.flashAlpha = 0.25f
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
                fx.flashColor = UiTheme.gold
                fx.flashAlpha = 0.38f
            } else {
                fx.oppHiddenInBall = false
                game.audio.playSfx("switch")
                fx.flashColor = Color.WHITE
                fx.flashAlpha = 0.28f
            }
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
}
