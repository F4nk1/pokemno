package com.pokemno.client.feature.world

import com.pokemno.client.domain.GameState
import pokemno.v1.Pokemno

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
    val groundEffects = mutableListOf<ActiveGroundFx>()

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
        fun oppositeFacingString(dir: Pokemno.Direction): String = when (dir) {
            Pokemno.Direction.DIRECTION_UP -> "down"
            Pokemno.Direction.DIRECTION_DOWN -> "up"
            Pokemno.Direction.DIRECTION_LEFT -> "right"
            Pokemno.Direction.DIRECTION_RIGHT -> "left"
            else -> "down"
        }
    }
}
