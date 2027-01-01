package com.pokemno.client.input

import kotlinx.serialization.Serializable

/**
 * Active input modality detected dynamically at runtime.
 * Drives focus ring visibility, hover/focus synchronization, and on-screen button prompts.
 */
@Serializable
enum class InputMode {
    KEYBOARD,
    MOUSE,
    GAMEPAD,
    TOUCH,
}

@Serializable
enum class PromptGlyphStyle {
    AUTO,
    KEYBOARD,
    XBOX,
    PLAYSTATION,
    SWITCH,
    TOUCH,
}

@Serializable
enum class RunInputMode {
    HOLD,
    TOGGLE,
}

@Serializable
enum class MenuRepeatSpeed(
    val initialDelaySeconds: Float,
    val repeatIntervalSeconds: Float,
) {
    SLOW(initialDelaySeconds = 0.42f, repeatIntervalSeconds = 0.11f),
    NORMAL(initialDelaySeconds = 0.32f, repeatIntervalSeconds = 0.075f),
    FAST(initialDelaySeconds = 0.22f, repeatIntervalSeconds = 0.050f),
}
