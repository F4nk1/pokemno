package com.pokemno.client.input

/**
 * Tracks physically held semantic actions and eliminates "stuck keys" whenever the host window
 * loses focus (Alt+Tab on PC, incoming call / app switch on Android).
 * Also implements accessible HOLD vs TOGGLE sprint behavior.
 */
class StuckKeyGuard(
    var runMode: RunInputMode = RunInputMode.HOLD,
) {
    private val heldActions = linkedSetOf<InputAction>()
    private var runToggledOn: Boolean = false

    fun press(action: InputAction): Boolean {
        val isFresh = heldActions.add(action)
        if (isFresh && action == InputAction.RUN && runMode == RunInputMode.TOGGLE) {
            runToggledOn = !runToggledOn
        }
        return isFresh
    }

    fun release(action: InputAction): Boolean = heldActions.remove(action)

    fun isHeld(action: InputAction): Boolean = action in heldActions

    fun isRunning(): Boolean = when (runMode) {
        RunInputMode.HOLD -> InputAction.RUN in heldActions
        RunInputMode.TOGGLE -> runToggledOn
    }

    fun activeDirection(): InputAction? =
        heldActions.lastOrNull { it.isDirectional }

    fun snapshotHeld(): Set<InputAction> = heldActions.toSet()

    /**
     * Purges every held key/touch state on window focus loss or app pause.
     * Returns the actions that were released so listeners can stop locomotion cleanly.
     */
    fun releaseAllOnFocusLost(): Set<InputAction> {
        val released = heldActions.toSet()
        heldActions.clear()
        return released
    }

    fun resetAll() {
        heldActions.clear()
        runToggledOn = false
    }
}
