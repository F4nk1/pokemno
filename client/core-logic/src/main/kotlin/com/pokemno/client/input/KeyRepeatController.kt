package com.pokemno.client.input

/**
 * Deterministic GBA/DS-style DAS/ARR key repeat controller.
 * Ignores erratic OS key repeat; ONLY repeats actions where `action.allowsKeyRepeat == true`.
 * CONFIRM, CANCEL, MENU, etc. NEVER auto-repeat while held.
 */
class KeyRepeatController(
    var speed: MenuRepeatSpeed = MenuRepeatSpeed.NORMAL,
) {
    private var activeAction: InputAction? = null
    private var elapsed: Float = 0f
    private var hasStartedRepeating: Boolean = false

    fun onActionPressed(action: InputAction): Boolean {
        if (!action.allowsKeyRepeat) {
            return true
        }
        if (activeAction == action) {
            // Suppress duplicate OS keyDown floods while physically held.
            return false
        }
        activeAction = action
        elapsed = 0f
        hasStartedRepeating = false
        return true
    }

    fun onActionReleased(action: InputAction) {
        if (activeAction == action) {
            clear()
        }
    }

    fun update(deltaSeconds: Float): List<InputAction> {
        val action = activeAction ?: return emptyList()
        if (deltaSeconds <= 0f) return emptyList()

        val emitted = mutableListOf<InputAction>()
        elapsed += deltaSeconds

        if (!hasStartedRepeating) {
            if (elapsed >= speed.initialDelaySeconds) {
                elapsed -= speed.initialDelaySeconds
                hasStartedRepeating = true
                emitted += action
            }
        }
        if (hasStartedRepeating) {
            val interval = speed.repeatIntervalSeconds
            while (elapsed >= interval) {
                elapsed -= interval
                emitted += action
            }
        }
        return emitted
    }

    fun clear() {
        activeAction = null
        elapsed = 0f
        hasStartedRepeating = false
    }
}
