package com.pokemno.client.feature.world

import com.pokemno.client.domain.GameState
import pokemno.v1.Pokemno

internal data class ActiveDoorAnim(
    val mapId: String,
    val x: Int,
    val y: Int,
    val sprite: String,
    val size: Int,
    var opening: Boolean,
    var timer: Float = 0f,
    val frameDur: Float = 0.06f,
    var holdOpen: Boolean = false,
) {
    fun currentFrameIndex(): Int {
        val step = (timer / frameDur).toInt().coerceIn(0, 2)
        return if (opening) step else (2 - step)
    }

    fun startClosing() {
        opening = false
        holdOpen = false
        timer = 0f
    }

    fun isFinished(): Boolean = !holdOpen && timer >= frameDur * 3f
}

internal data class ApproachingTrainerAnim(
    val npcId: String,
    val sprite: String,
    val startX: Float,
    val startY: Float,
    val targetX: Float,
    val targetY: Float,
    val facing: String,
    val walkStartDelay: Float = 0.45f,
    val walkDuration: Float = 0.50f,
    var timer: Float = 0f,
) {
    fun renderPos(): Pair<Float, Float> {
        if (timer <= walkStartDelay || walkDuration <= 0.01f) return startX to startY
        val p = ((timer - walkStartDelay) / walkDuration).coerceIn(0f, 1f)
        return (startX + (targetX - startX) * p) to (startY + (targetY - startY) * p)
    }

    fun walkPhase(): Int {
        if (timer <= walkStartDelay || timer >= walkStartDelay + walkDuration) return 0
        val stepTick = ((timer - walkStartDelay) / 0.135f).toInt()
        return if ((stepTick and 1) == 0) 1 else 2
    }
}

internal data class ActiveObstacleAnim(
    val kind: String, // "cut" | "rock_smash" | "strength"
    val startX: Float,
    val startY: Float,
    val endX: Float,
    val endY: Float,
    var timer: Float = 0f,
    val duration: Float = 0.55f,
) {
    fun isFinished(): Boolean = timer >= duration
}

internal data class ActiveHealCenterAnim(
    val npcId: String,
    val x: Float,
    val y: Float,
    val ballCount: Int,
    var timer: Float = 0f,
    val duration: Float = 1.95f,
    var lastBallSfxIdx: Int = -1,
    var healJinglePlayed: Boolean = false,
) {
    fun placedBalls(): Int = ((timer - 0.18f) / 0.14f).toInt().coerceIn(0, ballCount)
    fun isPulsing(): Boolean = timer >= 0.18f + ballCount * 0.14f && timer < duration - 0.35f
    fun isBowing(): Boolean = timer >= duration - 0.35f
    fun isFinished(): Boolean = timer >= duration
}

/** Shared mutable overworld movement, follower, talking-NPC, and transient ground FX state. */
internal class WorldRuntimeState(private val state: GameState) {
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
    var prevAckX = 10
    var prevAckY = 9

    var talkingNpcId: String = ""
    var talkingNpcFacing: String = ""
    var talkingNpcAnchorX: Float? = null
    var talkingNpcAnchorY: Float? = null
    val groundEffects = mutableListOf<ActiveGroundFx>()
    var activeDoor: ActiveDoorAnim? = null
    var playerHiddenInDoor: Boolean = false
    var doorEnterInFlight: Boolean = false
    var followerReaction: FollowerReactionAnim? = null
    var followerInteractRoll: Int = 1
    var lastFollowerRenderedVisible: Boolean = false
    var acroWheelie: Boolean = false
    var acroBunnyHopTimer: Float = 0f
    var flyLandingPending: Boolean = false
    var flashLightBoost: Float = 0f
    var flashTargetBoost: Float = 0f
    var flashMapId: String = ""
    var approachingTrainer: ApproachingTrainerAnim? = null
    var activeObstacle: ActiveObstacleAnim? = null
    var activeHeal: ActiveHealCenterAnim? = null

    fun emitFollowerBallFlash(tileX: Float, tileY: Float) {
        groundEffects.add(ActiveGroundFx("follower_ball_fx", tileX, tileY, duration = 0.36f))
    }

    fun snapFollowerBehind(px: Int, py: Int, facing: Pokemno.Direction) {
        followerLastPlayerX = px
        followerLastPlayerY = py
        followerX = px
        followerY = py
        followerVisible = false
        followerStepInterp.snapTo(px, py)
        followerFacing = facing
    }

    fun rebaseAcrossBorder(shiftX: Int, shiftY: Int) {
        playerStep.rebase(shiftX, shiftY)
        followerStepInterp.rebase(shiftX, shiftY)
        followerX += shiftX
        followerY += shiftY
        followerLastPlayerX += shiftX
        followerLastPlayerY += shiftY
        prevAckX += shiftX
        prevAckY += shiftY
        for (i in groundEffects.indices) {
            val fx = groundEffects[i]
            groundEffects[i] = fx.copy(tileX = fx.tileX + shiftX, tileY = fx.tileY + shiftY)
        }
    }

    fun updateGroundEffects(delta: Float) {
        tileAnimTime += delta
        val fxIt = groundEffects.iterator()
        activeDoor?.let { door ->
            door.timer += delta
            if (door.isFinished()) activeDoor = null
        }
        followerReaction?.let { react ->
            react.timer += delta
            if (react.isFinished()) followerReaction = null
        }
        if (acroBunnyHopTimer > 0f) acroBunnyHopTimer = (acroBunnyHopTimer - delta).coerceAtLeast(0f)
        if (flashMapId != state.mapId) {
            flashLightBoost = 0f
            flashTargetBoost = 0f
            flashMapId = state.mapId
        } else if (flashLightBoost < flashTargetBoost) {
            flashLightBoost = (flashLightBoost + delta * 1.4f).coerceAtMost(flashTargetBoost)
        }
        approachingTrainer?.let { it.timer += delta }
        activeObstacle?.let { obs ->
            obs.timer += delta
            if (obs.isFinished()) activeObstacle = null
        }
        activeHeal?.let { heal ->
            heal.timer += delta
            if (heal.isFinished()) activeHeal = null
        }
        while (fxIt.hasNext()) {
            val fx = fxIt.next()
            fx.age += delta
            if (fx.age >= fx.duration) fxIt.remove()
        }
    }

    fun updateInterpolators(delta: Float) {
        playerStep.update(delta)
        followerStepInterp.update(delta)
        state.remotePlayers.values.forEach { rp ->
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
        fun oppositeFacingDir(dir: Pokemno.Direction): Pokemno.Direction = when (dir) {
            Pokemno.Direction.DIRECTION_UP -> Pokemno.Direction.DIRECTION_DOWN
            Pokemno.Direction.DIRECTION_DOWN -> Pokemno.Direction.DIRECTION_UP
            Pokemno.Direction.DIRECTION_LEFT -> Pokemno.Direction.DIRECTION_RIGHT
            else -> Pokemno.Direction.DIRECTION_LEFT
        }

        fun oppositeFacingString(dir: Pokemno.Direction): String = when (dir) {
            Pokemno.Direction.DIRECTION_UP -> "down"
            Pokemno.Direction.DIRECTION_DOWN -> "up"
            Pokemno.Direction.DIRECTION_LEFT -> "right"
            Pokemno.Direction.DIRECTION_RIGHT -> "left"
            else -> "down"
        }
    }
}
