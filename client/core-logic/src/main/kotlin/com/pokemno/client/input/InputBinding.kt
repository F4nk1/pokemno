package com.pokemno.client.input

import kotlinx.serialization.Serializable

/**
 * Platform-neutral logical key identifiers (mapped 1-to-1 in core-gdx's GdxInputAdapter).
 * Keeps core-logic 100% free of LibGDX Input.Keys dependencies.
 */
@Serializable
enum class LogicalKey {
    UP,
    DOWN,
    LEFT,
    RIGHT,
    W,
    A,
    S,
    D,
    Z,
    X,
    C,
    Q,
    E,
    M,
    I,
    ENTER,
    SPACE,
    ESCAPE,
    BACKSPACE,
    TAB,
    SHIFT_LEFT,
    SHIFT_RIGHT,
    NUM_1,
    NUM_2,
    NUM_3,
    NUM_4,
    F1,
    F2,
    F3,
    F4,
    ANDROID_BACK,
}

@Serializable
enum class GamepadButton {
    DPAD_UP,
    DPAD_DOWN,
    DPAD_LEFT,
    DPAD_RIGHT,
    SOUTH,
    EAST,
    WEST,
    NORTH,
    L1,
    R1,
    L2,
    R2,
    START,
    SELECT,
}

@Serializable
enum class InputPreset {
    ARROWS_ZX,
    WASD_ENTER,
}

@Serializable
data class ActionBinding(
    val keys: List<LogicalKey> = emptyList(),
    val gamepadButtons: List<GamepadButton> = emptyList(),
)

data class BindingConflict(
    val triggerName: String,
    val actions: List<InputAction>,
)

/**
 * Remappable action binding table with conflict detection and canonical presets.
 */
@Serializable
data class ActionMap(
    val bindings: Map<InputAction, ActionBinding>,
) {
    fun actionsForKey(key: LogicalKey): List<InputAction> =
        bindings.entries.filter { key in it.value.keys }.map { it.key }

    fun actionsForGamepad(button: GamepadButton): List<InputAction> =
        bindings.entries.filter { button in it.value.gamepadButtons }.map { it.key }

    fun rebindKey(action: InputAction, primaryKey: LogicalKey, keepSecondary: Boolean = true): ActionMap {
        val current = bindings[action] ?: ActionBinding()
        val updatedKeys = if (keepSecondary) {
            (listOf(primaryKey) + current.keys.filter { it != primaryKey }).take(2)
        } else {
            listOf(primaryKey)
        }
        return copy(bindings = bindings + (action to current.copy(keys = updatedKeys)))
    }

    fun rebindGamepad(action: InputAction, button: GamepadButton): ActionMap {
        val current = bindings[action] ?: ActionBinding()
        return copy(bindings = bindings + (action to current.copy(gamepadButtons = listOf(button))))
    }

    fun findConflicts(): List<BindingConflict> {
        val conflicts = mutableListOf<BindingConflict>()
        val keyOwners = mutableMapOf<LogicalKey, MutableList<InputAction>>()
        val padOwners = mutableMapOf<GamepadButton, MutableList<InputAction>>()

        for ((action, binding) in bindings) {
            for (k in binding.keys) {
                keyOwners.getOrPut(k) { mutableListOf() }.add(action)
            }
            for (b in binding.gamepadButtons) {
                padOwners.getOrPut(b) { mutableListOf() }.add(action)
            }
        }
        for ((k, actions) in keyOwners) {
            if (actions.size > 1) {
                conflicts += BindingConflict("KEY:${k.name}", actions)
            }
        }
        for ((b, actions) in padOwners) {
            if (actions.size > 1) {
                conflicts += BindingConflict("GAMEPAD:${b.name}", actions)
            }
        }
        return conflicts
    }

    companion object {
        fun fromPreset(preset: InputPreset): ActionMap = when (preset) {
            InputPreset.ARROWS_ZX -> ActionMap(
                mapOf(
                    InputAction.NAV_UP to ActionBinding(listOf(LogicalKey.UP, LogicalKey.W), listOf(GamepadButton.DPAD_UP)),
                    InputAction.NAV_DOWN to ActionBinding(listOf(LogicalKey.DOWN, LogicalKey.S), listOf(GamepadButton.DPAD_DOWN)),
                    InputAction.NAV_LEFT to ActionBinding(listOf(LogicalKey.LEFT, LogicalKey.A), listOf(GamepadButton.DPAD_LEFT)),
                    InputAction.NAV_RIGHT to ActionBinding(listOf(LogicalKey.RIGHT, LogicalKey.D), listOf(GamepadButton.DPAD_RIGHT)),
                    InputAction.CONFIRM to ActionBinding(listOf(LogicalKey.ENTER, LogicalKey.Z), listOf(GamepadButton.SOUTH)),
                    InputAction.CANCEL to ActionBinding(listOf(LogicalKey.ESCAPE, LogicalKey.X, LogicalKey.ANDROID_BACK), listOf(GamepadButton.EAST)),
                    InputAction.MENU to ActionBinding(listOf(LogicalKey.M, LogicalKey.I), listOf(GamepadButton.START)),
                    InputAction.SECONDARY to ActionBinding(listOf(LogicalKey.SPACE, LogicalKey.C), listOf(GamepadButton.WEST)),
                    InputAction.TAB_PREV to ActionBinding(listOf(LogicalKey.Q), listOf(GamepadButton.L1)),
                    InputAction.TAB_NEXT to ActionBinding(listOf(LogicalKey.E), listOf(GamepadButton.R1)),
                    InputAction.RUN to ActionBinding(listOf(LogicalKey.SHIFT_LEFT, LogicalKey.SHIFT_RIGHT), listOf(GamepadButton.NORTH)),
                    InputAction.QUICK_1 to ActionBinding(listOf(LogicalKey.NUM_1), emptyList()),
                    InputAction.QUICK_2 to ActionBinding(listOf(LogicalKey.NUM_2), emptyList()),
                    InputAction.QUICK_3 to ActionBinding(listOf(LogicalKey.NUM_3), emptyList()),
                    InputAction.QUICK_4 to ActionBinding(listOf(LogicalKey.NUM_4), emptyList()),
                ),
            )
            InputPreset.WASD_ENTER -> ActionMap(
                mapOf(
                    InputAction.NAV_UP to ActionBinding(listOf(LogicalKey.W, LogicalKey.UP), listOf(GamepadButton.DPAD_UP)),
                    InputAction.NAV_DOWN to ActionBinding(listOf(LogicalKey.S, LogicalKey.DOWN), listOf(GamepadButton.DPAD_DOWN)),
                    InputAction.NAV_LEFT to ActionBinding(listOf(LogicalKey.A, LogicalKey.LEFT), listOf(GamepadButton.DPAD_LEFT)),
                    InputAction.NAV_RIGHT to ActionBinding(listOf(LogicalKey.D, LogicalKey.RIGHT), listOf(GamepadButton.DPAD_RIGHT)),
                    InputAction.CONFIRM to ActionBinding(listOf(LogicalKey.ENTER, LogicalKey.SPACE), listOf(GamepadButton.SOUTH)),
                    InputAction.CANCEL to ActionBinding(listOf(LogicalKey.ESCAPE, LogicalKey.BACKSPACE, LogicalKey.ANDROID_BACK), listOf(GamepadButton.EAST)),
                    InputAction.MENU to ActionBinding(listOf(LogicalKey.TAB, LogicalKey.M), listOf(GamepadButton.START)),
                    InputAction.SECONDARY to ActionBinding(listOf(LogicalKey.C, LogicalKey.X), listOf(GamepadButton.WEST)),
                    InputAction.TAB_PREV to ActionBinding(listOf(LogicalKey.Q), listOf(GamepadButton.L1)),
                    InputAction.TAB_NEXT to ActionBinding(listOf(LogicalKey.E), listOf(GamepadButton.R1)),
                    InputAction.RUN to ActionBinding(listOf(LogicalKey.SHIFT_LEFT, LogicalKey.SHIFT_RIGHT), listOf(GamepadButton.NORTH)),
                    InputAction.QUICK_1 to ActionBinding(listOf(LogicalKey.NUM_1), emptyList()),
                    InputAction.QUICK_2 to ActionBinding(listOf(LogicalKey.NUM_2), emptyList()),
                    InputAction.QUICK_3 to ActionBinding(listOf(LogicalKey.NUM_3), emptyList()),
                    InputAction.QUICK_4 to ActionBinding(listOf(LogicalKey.NUM_4), emptyList()),
                ),
            )
        }
    }
}
