package com.pokemno.client.gdx.viewport

import com.badlogic.gdx.Gdx

/**
 * Isolates logic/UI updates and rendering with clamped delta time so window dragging,
 * app switching, or an unexpected UI error can never freeze or crash the OpenGL render loop.
 */
class RenderSafetyLoop(
    val maxDeltaSeconds: Float = 0.1f,
) {
    var lastError: Throwable? = null
        private set

    inline fun step(rawDeltaSeconds: Float, updateBlock: (Float) -> Unit, renderBlock: () -> Unit) {
        val clampedDelta = rawDeltaSeconds.coerceIn(0f, maxDeltaSeconds)
        try {
            updateBlock(clampedDelta)
        } catch (t: Throwable) {
            recordError("update", t)
        }
        try {
            renderBlock()
        } catch (t: Throwable) {
            recordError("render", t)
        }
    }

    fun recordError(phase: String, throwable: Throwable) {
        lastError = throwable
        Gdx.app?.error("RenderSafetyLoop", "Isolated error during $phase: ${throwable.message}", throwable)
    }

    fun clearError() {
        lastError = null
    }
}
