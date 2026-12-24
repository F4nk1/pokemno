package com.pokemno.client.feature.battle

import pokemno.v1.Pokemno
import kotlin.math.roundToInt

/** One sequenced animation step executed in order by [BattleTimeline]. */
data class BattleBeat(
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
    val itemId: String = "",
    val duration: Float = 0.70f,
    val targetExp: Int = -1,
    val targetExpMax: Int = -1,
    val commitState: Pokemno.BattleState? = null,
)

/** Listener notified by [BattleTimeline] so visual/audio adapters remain decoupled from queue logic. */
interface BattleTimelineListener {
    fun onLogTextChanged(text: String) {}
    fun onHintChanged(hint: String) {}
    fun onBeatStarted(beat: BattleBeat, currentState: Pokemno.BattleState?, pendingFinal: Pokemno.BattleState?) {}
    fun onIntroSlideProgress(progress: Float) {}
    fun onFaintProgress(side: String, progress: Float) {}
    fun onHpVisualUpdate(side: String, hpInt: Int, maxHp: Int) {}
    fun onExpVisualUpdate(expInt: Int, expMax: Int) {}
    fun onCatchAbsorb() {}
    fun onCatchWobble(wobbleIndex: Int) {}
    fun onCatchResult(caught: Boolean) {}
    fun onCommitFinalState(state: Pokemno.BattleState) {}
}

/**
 * Pure-JVM battle beat sequencer, typewriter pacing, fast-forward handler, and HP/EXP interpolator.
 * Requires zero OpenGL or LibGDX context and can be tested directly on the JVM.
 */
class BattleTimeline(
    private val animSpeedProvider: () -> String = { "classic" },
    private val textSpeedProvider: () -> String = { "fast" },
    private val listener: BattleTimelineListener = object : BattleTimelineListener {},
) {
    private val beatQueue = ArrayDeque<BattleBeat>()
    var currentBeat: BattleBeat? = null
        private set
    var beatElapsed: Float = 0f
        private set

    private var beatStartHp: Float = 0f
    private var beatStartExp: Float = 0f
    private var lastWobbleIndex: Int = 0
    private var catchAbsorbed: Boolean = false
    private var catchBurstPlayed: Boolean = false

    var displayedLogFull: String = ""
        private set
    var displayedLogText: String = ""
        private set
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

    val queuedCount: Int get() = beatQueue.size

    fun speedScale(): Float = if (animSpeedProvider() == "agile") 0.58f else 1.0f

    fun isAnimating(): Boolean = currentBeat != null || beatQueue.isNotEmpty()

    fun initializeState(state: Pokemno.BattleState) {
        displayedState = state
        pendingFinalState = state
        visPlayerHp = state.playerMon.hp.toFloat()
        visPlayerMaxHp = state.playerMon.maxHp.coerceAtLeast(1)
        visOppHp = state.opponentMon.hp.toFloat()
        visOppMaxHp = state.opponentMon.maxHp.coerceAtLeast(1)
        visPlayerExp = state.playerMon.exp.toFloat()
        visPlayerExpMax = state.playerMon.expToNext.coerceAtLeast(1)
        lastRenderedPlayerHpInt = state.playerMon.hp
        lastRenderedOppHpInt = state.opponentMon.hp
    }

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
        if (state.eventsList.isEmpty()) return false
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
            displayedLogText = displayedLogFull
            listener.onLogTextChanged(displayedLogText)
        }
        if (beat.kind != "catch") {
            beatElapsed = (beat.duration - 0.02f).coerceAtLeast(beatElapsed)
        }
    }

    fun startTypewriterText(text: String) {
        displayedLogFull = text
        displayedLogCharAcc = 0f
        if (textSpeedProvider() == "instant") {
            displayedLogChars = text.length
            displayedLogText = text
        } else {
            displayedLogChars = 0
            displayedLogText = ""
        }
        listener.onLogTextChanged(displayedLogText)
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
                beatQueue.addLast(BattleBeat(kind = "catch", text = ev.text, side = "opponent", caught = ev.caught, shakes = shakes, itemId = ev.itemId, duration = totalDur))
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
        catchAbsorbed = false
        catchBurstPlayed = false

        if (next == null) {
            listener.onHintChanged("")
            return
        }
        if (next.kind == "commit") {
            next.commitState?.let {
                initializeState(it)
                listener.onCommitFinalState(it)
            }
            currentBeat = null
            if (beatQueue.isNotEmpty()) startNextBeat()
            return
        }

        if (next.text.isNotBlank()) startTypewriterText(next.text)
        listener.onHintChanged("Espacio / Clic para acelerar ▸")

        when (next.kind) {
            "damage" -> {
                val isTargetOpp = next.side == "opponent"
                beatStartHp = if (isTargetOpp) visOppHp else visPlayerHp
                if (next.maxHp > 0) {
                    if (isTargetOpp) visOppMaxHp = next.maxHp else visPlayerMaxHp = next.maxHp
                }
            }
            "heal" -> beatStartHp = if (next.side == "opponent") visOppHp else visPlayerHp
            "exp_gain" -> {
                beatStartExp = visPlayerExp
                if (next.targetExpMax > 0) visPlayerExpMax = next.targetExpMax
            }
            "switch" -> {
                pendingFinalState?.let { fs ->
                    if (next.side == "opponent") {
                        visOppHp = fs.opponentMon.hp.toFloat()
                        visOppMaxHp = fs.opponentMon.maxHp.coerceAtLeast(1)
                    } else {
                        visPlayerHp = fs.playerMon.hp.toFloat()
                        visPlayerMaxHp = fs.playerMon.maxHp.coerceAtLeast(1)
                    }
                }
            }
        }
        listener.onBeatStarted(next, displayedState, pendingFinalState)
    }

    private fun updateCurrentBeat(delta: Float) {
        val beat = currentBeat ?: return
        beatElapsed += delta
        val p = (beatElapsed / beat.duration).coerceIn(0f, 1f)

        when (beat.kind) {
            "intro" -> listener.onIntroSlideProgress((p / 0.55f).coerceIn(0f, 1f))
            "damage", "heal" -> {
                if (beat.targetHp >= 0) {
                    val hpP = ((p - 0.22f) / 0.65f).coerceIn(0f, 1f)
                    val curVal = beatStartHp + (beat.targetHp.toFloat() - beatStartHp) * hpP
                    if (beat.side == "opponent") {
                        visOppHp = curVal
                        val hpInt = curVal.roundToInt().coerceIn(0, visOppMaxHp)
                        if (hpInt != lastRenderedOppHpInt) {
                            lastRenderedOppHpInt = hpInt
                            listener.onHpVisualUpdate("opponent", hpInt, visOppMaxHp)
                        }
                    } else if (beat.side == "player") {
                        visPlayerHp = curVal
                        val hpInt = curVal.roundToInt().coerceIn(0, visPlayerMaxHp)
                        if (hpInt != lastRenderedPlayerHpInt) {
                            lastRenderedPlayerHpInt = hpInt
                            listener.onHpVisualUpdate("player", hpInt, visPlayerMaxHp)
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
                        listener.onExpVisualUpdate(curExp.roundToInt(), visPlayerExpMax)
                    }
                }
            }
            "faint" -> listener.onFaintProgress(beat.side, p)
            "catch" -> updateCatchBeat(beat)
        }

        if (beatElapsed >= beat.duration) {
            if ((beat.kind == "damage" || beat.kind == "heal") && beat.targetHp >= 0) {
                if (beat.side == "opponent") visOppHp = beat.targetHp.toFloat()
                else if (beat.side == "player") visPlayerHp = beat.targetHp.toFloat()
            }
            if (beat.kind == "intro") listener.onIntroSlideProgress(1f)
            currentBeat = null
            if (beatQueue.isNotEmpty()) startNextBeat() else listener.onHintChanged("")
        }
    }

    private fun updateCatchBeat(beat: BattleBeat) {
        val sc = speedScale()
        val absorbTime = 0.48f * sc
        val wobbleStart = 1.04f * sc
        val wobbleStep = 0.55f * sc
        if (beatElapsed >= absorbTime && !catchAbsorbed && !catchBurstPlayed) {
            catchAbsorbed = true
            listener.onCatchAbsorb()
        }
        if (beatElapsed >= wobbleStart && beat.shakes > 0) {
            val idx = (((beatElapsed - wobbleStart) / wobbleStep).toInt() + 1).coerceAtMost(beat.shakes)
            if (idx > lastWobbleIndex) {
                lastWobbleIndex = idx
                listener.onCatchWobble(idx)
            }
        }
        val resultTime = wobbleStart + beat.shakes * wobbleStep
        if (beatElapsed >= resultTime && !catchBurstPlayed) {
            catchBurstPlayed = true
            listener.onCatchResult(beat.caught)
        }
    }

    private fun updateTypewriter(delta: Float) {
        if (displayedLogChars >= displayedLogFull.length) return
        val cps = when (textSpeedProvider()) {
            "medium" -> 38f
            "instant" -> 9999f
            else -> 76f
        }
        displayedLogCharAcc += delta * cps
        val add = displayedLogCharAcc.toInt()
        if (add > 0) {
            displayedLogCharAcc -= add
            displayedLogChars = (displayedLogChars + add).coerceAtMost(displayedLogFull.length)
            displayedLogText = displayedLogFull.substring(0, displayedLogChars)
            listener.onLogTextChanged(displayedLogText)
        }
    }
}
