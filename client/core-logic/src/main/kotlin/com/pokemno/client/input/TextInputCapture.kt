package com.pokemno.client.input

/**
 * Suspends global game/UI shortcuts (WASD, M, I, Space, etc.) while a text field
 * (chat, login, Pokemon nickname) has active editing focus.
 */
interface TextInputTarget {
    val fieldId: String
    fun onCharacterTyped(ch: Char)
    fun onBackspace()
    fun onSubmit()
    fun onCancelEdit()
}

class TextInputCapture {
    var activeTarget: TextInputTarget? = null
        private set

    val isCapturing: Boolean
        get() = activeTarget != null

    fun beginCapture(target: TextInputTarget) {
        activeTarget = target
    }

    fun endCapture(fieldId: String? = null) {
        if (fieldId == null || activeTarget?.fieldId == fieldId) {
            activeTarget = null
        }
    }

    fun dispatchChar(ch: Char): Boolean {
        val target = activeTarget ?: return false
        target.onCharacterTyped(ch)
        return true
    }

    /**
     * Intercepts control keys during text editing.
     * Returns true whenever a text field owns input (preventing gameplay/menu leaks).
     */
    fun dispatchKeyDown(key: LogicalKey): Boolean {
        val target = activeTarget ?: return false
        when (key) {
            LogicalKey.BACKSPACE -> target.onBackspace()
            LogicalKey.ENTER -> target.onSubmit()
            LogicalKey.ESCAPE, LogicalKey.ANDROID_BACK -> {
                target.onCancelEdit()
                activeTarget = null
            }
            else -> {
                // Swallow all other gameplay/menu keys while typing (e.g., W/A/S/D/M/I).
            }
        }
        return true
    }
}
