package com.pokemno.client.focus

/**
 * Pure logical bounding box for spatial focus fallback (origin top-left, Y increases downward).
 */
data class FocusRect(
    val x: Float = 0f,
    val y: Float = 0f,
    val width: Float = 0f,
    val height: Float = 0f,
) {
    val centerX: Float get() = x + width * 0.5f
    val centerY: Float get() = y + height * 0.5f
}

/**
 * Universal contract implemented by every interactive UI widget across the entire game
 * (battle moves, bag items, PC slots, dialog choices, settings rows, tabs, modal buttons).
 * Fixing focus/keyboard/gamepad behavior here fixes every screen at once.
 */
interface Focusable {
    val focusId: String
    val isFocusableEnabled: Boolean
    val isFocusableVisible: Boolean
    val focusBounds: FocusRect

    fun onFocusChanged(focused: Boolean)
    fun onActivate()
}

/**
 * Lightweight default implementation useful for headless logic, screen models, and tests.
 */
open class SimpleFocusable(
    override val focusId: String,
    override var isFocusableEnabled: Boolean = true,
    override var isFocusableVisible: Boolean = true,
    override var focusBounds: FocusRect = FocusRect(),
    private val onActivateHandler: () -> Unit = {},
) : Focusable {
    var isFocused: Boolean = false
        private set

    val canReceiveFocus: Boolean
        get() = isFocusableEnabled && isFocusableVisible

    override fun onFocusChanged(focused: Boolean) {
        isFocused = focused
    }

    override fun onActivate() {
        if (canReceiveFocus) {
            onActivateHandler()
        }
    }
}
