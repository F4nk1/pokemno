package com.pokemno.client.world

import kotlin.math.PI
import kotlin.math.sin

/**
 * Calibrated 60Hz Pokémon Emerald movement timings and linear tile-to-tile step interpolator.
 * Replaces exponential lerp with crisp constant-velocity grid steps and authentic 4-phase
 * sprite frame cycling (Left -> Neutral -> Right -> Neutral).
 */
object MovementTimings {
    const val WALK_SEC = 16f / 60f       // 266.7 ms (1 px/frame @ 60Hz)
    const val RUN_SEC = 8f / 60f         // 133.3 ms (2 px/frame @ 60Hz)
    const val SURF_SEC = 8f / 60f        // 133.3 ms (2 px/frame @ 60Hz)
    const val BIKE_SEC = 5f / 60f        // 83.3 ms  (Mach Bike fast cadence)
    const val LEDGE_JUMP_SEC = 20f / 60f // 333.3 ms (2-tile ledge arc)
    const val TURN_DELAY_SEC = 4f / 60f  // 66.7 ms  (turn-in-place grace window)
    const val BUMP_SEC = 16f / 60f       // 266.7 ms (wall bump walk-in-place)

    fun durationFor(running: Boolean, surfing: Boolean, biking: Boolean, jumping: Boolean): Float = when {
        jumping -> LEDGE_JUMP_SEC
        biking -> BIKE_SEC
        surfing -> SURF_SEC
        running -> RUN_SEC
        else -> WALK_SEC
    }
}

class StepInterpolator(startX: Int = 0, startY: Int = 0) {
    var fromX: Float = startX.toFloat()
        private set
    var fromY: Float = startY.toFloat()
        private set
    var toX: Float = startX.toFloat()
        private set
    var toY: Float = startY.toFloat()
        private set
    var renderX: Float = startX.toFloat()
        private set
    var renderY: Float = startY.toFloat()
        private set

    var elapsed: Float = 0f
        private set
    var duration: Float = MovementTimings.WALK_SEC
        private set
    var active: Boolean = false
        private set
    var running: Boolean = false
        private set
    var surfing: Boolean = false
        private set
    var biking: Boolean = false
        private set
    var jumping: Boolean = false
        private set
    var bumping: Boolean = false
        private set
    var stepParity: Int = 0
        private set

    fun snapTo(x: Int, y: Int) {
        fromX = x.toFloat()
        fromY = y.toFloat()
        toX = x.toFloat()
        toY = y.toFloat()
        renderX = x.toFloat()
        renderY = y.toFloat()
        elapsed = 0f
        active = false
        jumping = false
        bumping = false
    }

    fun startStep(
        targetX: Int,
        targetY: Int,
        running: Boolean,
        surfing: Boolean,
        biking: Boolean,
        jumping: Boolean = false,
    ) {
        // Carry over tiny remainder if chaining consecutive steps seamlessly
        val overflow = if (active && elapsed >= duration) (elapsed - duration).coerceIn(0f, 0.025f) else 0f
        fromX = renderX
        fromY = renderY
        toX = targetX.toFloat()
        toY = targetY.toFloat()
        this.running = running && !surfing && !biking
        this.surfing = surfing
        this.biking = biking
        this.jumping = jumping
        this.bumping = false
        duration = MovementTimings.durationFor(this.running, surfing, biking, jumping)
        elapsed = overflow
        active = true
        stepParity = (stepParity + 1) and 1
    }

    fun startBump(x: Int, y: Int) {
        fromX = x.toFloat()
        fromY = y.toFloat()
        toX = x.toFloat()
        toY = y.toFloat()
        renderX = x.toFloat()
        renderY = y.toFloat()
        running = false
        jumping = false
        bumping = true
        duration = MovementTimings.BUMP_SEC
        elapsed = 0f
        active = true
        stepParity = (stepParity + 1) and 1
    }

    fun update(delta: Float) {
        if (!active) return
        elapsed += delta
        val t = (elapsed / duration).coerceIn(0f, 1f)
        renderX = fromX + (toX - fromX) * t
        renderY = fromY + (toY - fromY) * t
        if (elapsed >= duration) {
            renderX = toX
            renderY = toY
            active = false
            jumping = false
            bumping = false
        }
    }

    val progress: Float
        get() = if (!active || duration <= 0f) 1f else (elapsed / duration).coerceIn(0f, 1f)

    /**
     * Authentic Pokémon Emerald 4-phase cycle:
     * - Walk/Bike: first 50% (8/16f) foot-out, second 50% (8/16f) neutral center frame (0)
     * - Run: first 62.5% (5/8f) stride-out, last 37.5% (3/8f) passing neutral frame (0)
     * - Wall bump: slow walk-in-place
     */
    fun spritePhase(): Int {
        if (!active) return 0
        val t = progress
        val strideCutoff = when {
            bumping -> 0.55f
            running -> 5f / 8f
            else -> 0.50f
        }
        return if (t < strideCutoff) 1 + stepParity else 0
    }

    /** Vertical pixel arc lift when jumping ledges or mounting Surf. */
    fun jumpArcPixels(peakPx: Float = 24f): Float {
        if (!active || !jumping) return 0f
        return sin(progress * PI.toFloat()) * peakPx
    }
}
