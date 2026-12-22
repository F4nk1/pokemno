package com.pokemno.client.screen

import com.pokemno.client.PokemnoGame
import com.pokemno.client.world.ActiveGroundFx
import com.pokemno.client.world.StepInterpolator
import pokemno.v1.Pokemno

/** Shared mutable runtime state for overworld movement, follower, FX, and timed sequences. */
internal class WorldRuntimeState(private val game: PokemnoGame) {
    val playerStep = StepInterpolator(10, 9)
    val followerStepInterp = StepInterpolator(10, 10)
    var followerX = 10
    var followerY = 10
    var followerFacing = Pokemno.Direction.DIRECTION_DOWN
    var followerLastPlayerX = 10
    var followerLastPlayerY = 9
    var followerVisible = false

    var stepCooldown = 0f
    var turnDelayTimer = 0f
    var isRunning = false
    var tileAnimTime = 0f
    var warpFadeAlpha = 0.55f
    var heldTouchDir: Pokemno.Direction? = null
    var prevAckX = 10
    var prevAckY = 9

    var talkingNpcId: String = ""
    var talkingNpcFacing: String = ""

    val groundEffects = mutableListOf<ActiveGroundFx>()
    var fieldSequenceKind: String = ""
    var fieldSequenceTimer: Float = 0f
    var fieldSequenceDuration: Float = 0f
    var fieldSequenceOnEnd: (() -> Unit)? = null
    var fieldSequenceTargetX: Int = 0
    var fieldSequenceTargetY: Int = 0
    var sailingVessel: String = "boat"
    var sailingDestName: String = ""
    var battleWipeProgress: Float = 0f
    var battleWipeActive: Boolean = false
    var pendingBattleAfterWipe: Boolean = false
    var lastFishingDotCount: Int = 0

    fun isSequenceRunning(): Boolean = fieldSequenceKind.isNotEmpty() || battleWipeActive

    fun snapFollowerBehind(px: Int, py: Int, facing: Pokemno.Direction) {
        followerLastPlayerX = px
        followerLastPlayerY = py
        followerX = px
        followerY = py
        followerVisible = false
        followerStepInterp.snapTo(px, py)
        followerFacing = facing
    }

    fun startSequence(kind: String, duration: Float, tx: Int = 0, ty: Int = 0, onEnd: () -> Unit) {
        fieldSequenceKind = kind
        fieldSequenceTimer = 0f
        fieldSequenceDuration = duration.coerceAtLeast(0.05f)
        fieldSequenceTargetX = tx
        fieldSequenceTargetY = ty
        fieldSequenceOnEnd = onEnd
        lastFishingDotCount = 0
    }

    fun startBattleWipe() {
        battleWipeActive = true
        battleWipeProgress = 0f
        pendingBattleAfterWipe = true
        game.audio.playSfx("battle_start")
    }

    fun startFlySequence(destMapId: String) {
        val self = game.state.selfChar ?: return game.ws.sendFlyToMap(destMapId)
        game.audio.playSfx("fly")
        groundEffects.add(ActiveGroundFx("bird", self.x.toFloat(), self.y.toFloat(), duration = 0.60f))
        startSequence("fly_out", 0.58f, self.x, self.y) {
            warpFadeAlpha = 1.0f
            game.ws.sendFlyToMap(destMapId)
        }
    }

    fun updateSequencesAndEffects(delta: Float, showToast: (String, Float) -> Unit): Boolean {
        tileAnimTime += delta
        if (warpFadeAlpha > 0f) warpFadeAlpha = (warpFadeAlpha - delta * 2.6f).coerceAtLeast(0f)

        if (fieldSequenceKind.isNotEmpty()) {
            fieldSequenceTimer += delta
            if (fieldSequenceKind == "fishing_bite" || fieldSequenceKind == "fishing_miss") {
                val dots = ((fieldSequenceTimer - 0.25f) / 0.28f).toInt().coerceIn(0, 4)
                if (dots > lastFishingDotCount && dots <= 3) {
                    lastFishingDotCount = dots
                    showToast("Pesca: " + "· ".repeat(dots).trim(), 0.5f)
                    game.audio.playSfx("blip", 0.5f)
                }
                if (fieldSequenceKind == "fishing_bite" && lastFishingDotCount == 3 && fieldSequenceTimer >= 1.15f) {
                    lastFishingDotCount = 4
                    game.state.selfChar?.let { self ->
                        groundEffects.add(ActiveGroundFx("exclamation", self.x.toFloat(), self.y.toFloat(), duration = 0.55f))
                    }
                    game.audio.playSfx("exclamation")
                    showToast("¡Oh! ¡Han picado!", 0.7f)
                }
            }
            if (fieldSequenceTimer >= fieldSequenceDuration) {
                val cb = fieldSequenceOnEnd
                fieldSequenceKind = ""
                fieldSequenceOnEnd = null
                cb?.invoke()
            }
        }

        if (battleWipeActive) {
            battleWipeProgress += delta / 0.52f
            if (battleWipeProgress >= 1f) {
                battleWipeActive = false
                battleWipeProgress = 0f
                if (pendingBattleAfterWipe) {
                    pendingBattleAfterWipe = false
                    game.showBattleScreen()
                    return true
                }
            }
        }

        val fxIt = groundEffects.iterator()
        while (fxIt.hasNext()) {
            val fx = fxIt.next()
            fx.age += delta
            if (fx.age >= fx.duration) fxIt.remove()
        }
        return false
    }

    fun updateInterpolators(delta: Float) {
        playerStep.update(delta)
        followerStepInterp.update(delta)
        game.state.remotePlayers.values.forEach { rp ->
            rp.stepInterp.update(delta)
            rp.followerInterp.update(delta)
            rp.renderX = rp.stepInterp.renderX
            rp.renderY = rp.stepInterp.renderY
            rp.followerRenderX = rp.followerInterp.renderX
            rp.followerRenderY = rp.followerInterp.renderY
            if (rp.walkTimer > 0f) rp.walkTimer = (rp.walkTimer - delta).coerceAtLeast(0f)
            if (rp.followerAnimTimer > 0f) rp.followerAnimTimer = (rp.followerAnimTimer - delta).coerceAtLeast(0f)
        }
    }

    companion object {
        fun oppositeFacingString(dir: Pokemno.Direction): String = when (dir) {
            Pokemno.Direction.DIRECTION_UP -> "down"
            Pokemno.Direction.DIRECTION_DOWN -> "up"
            Pokemno.Direction.DIRECTION_LEFT -> "right"
            Pokemno.Direction.DIRECTION_RIGHT -> "left"
            else -> "down"
        }
    }
}
