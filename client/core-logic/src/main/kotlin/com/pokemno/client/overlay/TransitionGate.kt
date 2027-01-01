package com.pokemno.client.overlay

import com.pokemno.client.input.InputAction

/**
 * Prevents accidental double-confirm or stale key bleed across screen/modal transitions.
 * Blocks CONFIRM/CANCEL briefly after a stack transition (default 150 ms).
 */
class TransitionGate(
    private val defaultBlockSeconds: Float = 0.15f,
) {
    private var remainingSeconds: Float = 0f

    val isBlocking: Boolean
        get() = remainingSeconds > 0f

    fun arm(durationSeconds: Float = defaultBlockSeconds) {
        if (durationSeconds > remainingSeconds) {
            remainingSeconds = durationSeconds
        }
    }

    fun update(deltaSeconds: Float) {
        if (deltaSeconds <= 0f || remainingSeconds <= 0f) return
        remainingSeconds = (remainingSeconds - deltaSeconds).coerceAtLeast(0f)
    }

    fun shouldBlock(action: InputAction): Boolean =
        remainingSeconds > 0f && (action == InputAction.CONFIRM || action == InputAction.CANCEL)

    fun reset() {
        remainingSeconds = 0f
    }
}
