package com.pokemno.client.overlay

import com.pokemno.client.focus.FocusNavigator
import com.pokemno.client.input.ActionMap
import com.pokemno.client.input.GamepadButton
import com.pokemno.client.input.InputAction
import com.pokemno.client.input.InputBuffer
import com.pokemno.client.input.InputMode
import com.pokemno.client.input.InputPreset
import com.pokemno.client.input.KeyRepeatController
import com.pokemno.client.input.LogicalKey
import com.pokemno.client.input.StuckKeyGuard
import com.pokemno.client.input.TextInputCapture
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

enum class UiFeedbackEvent {
    FOCUS_MOVED,
    CONFIRMED,
    CANCELED,
    BLOCKED_OR_ERROR,
}

fun interface UiFeedbackListener {
    fun onFeedback(event: UiFeedbackEvent)
}

/**
 * Single centralized input router for the entire client.
 * Pipeline order:
 * 1) TextInputCapture (suspends global shortcuts while typing)
 * 2) StuckKeyGuard & KeyRepeatController (resilience + GBA/DS repeat)
 * 3) TransitionGate (blocks accidental double-confirm across modal/screen switches)
 * 4) Top capturing OverlayNode (custom handler -> FocusNavigator -> closeOnCancel)
 */
class InputRouter(
    var actionMap: ActionMap = ActionMap.fromPreset(InputPreset.ARROWS_ZX),
    val navigator: FocusNavigator = FocusNavigator(),
    val stuckKeyGuard: StuckKeyGuard = StuckKeyGuard(),
    val keyRepeat: KeyRepeatController = KeyRepeatController(),
    val inputBuffer: InputBuffer = InputBuffer(),
    val textCapture: TextInputCapture = TextInputCapture(),
    val transitionGate: TransitionGate = TransitionGate(),
    var feedbackListener: UiFeedbackListener = UiFeedbackListener {},
) {
    val overlayStack: OverlayStack = OverlayStack(
        navigator = navigator,
        onStackChanged = {
            keyRepeat.clear()
            transitionGate.arm()
        },
    )

    private val _inputMode = MutableStateFlow(InputMode.KEYBOARD)
    val inputMode: StateFlow<InputMode> = _inputMode.asStateFlow()

    val isFocusRingVisible: Boolean
        get() = _inputMode.value == InputMode.KEYBOARD || _inputMode.value == InputMode.GAMEPAD

    fun onKeyDown(key: LogicalKey): Boolean {
        _inputMode.value = InputMode.KEYBOARD
        if (textCapture.dispatchKeyDown(key)) {
            return true
        }
        val actions = actionMap.actionsForKey(key)
        if (actions.isEmpty()) return false
        var handled = false
        for (action in actions) {
            if (dispatchActionDown(action)) handled = true
        }
        return handled
    }

    fun onKeyUp(key: LogicalKey) {
        if (textCapture.isCapturing) return
        for (action in actionMap.actionsForKey(key)) {
            dispatchActionUp(action)
        }
    }

    fun onCharTyped(ch: Char): Boolean = textCapture.dispatchChar(ch)

    fun onGamepadButtonDown(button: GamepadButton): Boolean {
        _inputMode.value = InputMode.GAMEPAD
        if (textCapture.isCapturing) {
            if (button == GamepadButton.EAST) {
                textCapture.dispatchKeyDown(LogicalKey.ESCAPE)
            }
            return true
        }
        val actions = actionMap.actionsForGamepad(button)
        if (actions.isEmpty()) return false
        var handled = false
        for (action in actions) {
            if (dispatchActionDown(action)) handled = true
        }
        return handled
    }

    fun onGamepadButtonUp(button: GamepadButton) {
        if (textCapture.isCapturing) return
        for (action in actionMap.actionsForGamepad(button)) {
            dispatchActionUp(action)
        }
    }

    /** Called by virtual D-Pad / touch buttons on mobile. */
    fun onTouchActionDown(action: InputAction): Boolean {
        _inputMode.value = InputMode.TOUCH
        return dispatchActionDown(action)
    }

    fun onTouchActionUp(action: InputAction) {
        dispatchActionUp(action)
    }

    /** Called when mouse hovers over a Focusable in the active owner scope. */
    fun onPointerHover(targetId: String): Boolean {
        _inputMode.value = InputMode.MOUSE
        val scope = overlayStack.activeInputOwner()?.focusScope ?: return false
        return navigator.focusByPointer(scope, targetId)
    }

    /** Called when mouse clicks or finger taps a Focusable directly. */
    fun onPointerActivate(targetId: String, isTouch: Boolean): Boolean {
        _inputMode.value = if (isTouch) InputMode.TOUCH else InputMode.MOUSE
        val scope = overlayStack.activeInputOwner()?.focusScope ?: return false
        if (!navigator.focusByPointer(scope, targetId)) return false
        if (transitionGate.shouldBlock(InputAction.CONFIRM)) return true
        val activated = navigator.activateCurrent(scope)
        if (activated) {
            feedbackListener.onFeedback(UiFeedbackEvent.CONFIRMED)
        }
        return activated
    }

    /** Must be wired to PlatformBridge.windowFocused changes and LibGDX pause(). */
    fun onWindowFocusLost() {
        stuckKeyGuard.releaseAllOnFocusLost()
        keyRepeat.clear()
        inputBuffer.clear()
    }

    fun update(deltaSeconds: Float) {
        if (deltaSeconds <= 0f) return
        transitionGate.update(deltaSeconds)
        inputBuffer.update(deltaSeconds)
        for (repeated in keyRepeat.update(deltaSeconds)) {
            routeSemanticAction(repeated)
        }
    }

    fun dispatchActionDown(action: InputAction): Boolean {
        val isFresh = stuckKeyGuard.press(action)
        if (!isFresh) {
            // Suppress OS key-repeat floods for non-repeatable actions like CONFIRM/CANCEL.
            return true
        }
        if (!keyRepeat.onActionPressed(action)) {
            return true
        }
        return routeSemanticAction(action)
    }

    fun dispatchActionUp(action: InputAction) {
        stuckKeyGuard.release(action)
        keyRepeat.onActionReleased(action)
    }

    private fun routeSemanticAction(action: InputAction): Boolean {
        if (transitionGate.shouldBlock(action)) {
            return true
        }
        val owner = overlayStack.activeInputOwner() ?: return false

        // 1. Custom handler on the top capturing overlay
        if (owner.onAction(action)) {
            return true
        }

        // 2. FocusScope navigation & activation
        val scope = owner.focusScope
        if (scope != null) {
            when {
                action.isDirectional -> {
                    val moved = navigator.move(scope, action)
                    feedbackListener.onFeedback(
                        if (moved) UiFeedbackEvent.FOCUS_MOVED else UiFeedbackEvent.BLOCKED_OR_ERROR,
                    )
                    return true
                }
                action == InputAction.CONFIRM -> {
                    val activated = navigator.activateCurrent(scope)
                    feedbackListener.onFeedback(
                        if (activated) UiFeedbackEvent.CONFIRMED else UiFeedbackEvent.BLOCKED_OR_ERROR,
                    )
                    return activated
                }
            }
        }

        // 3. Unified Cancel / Back popping the top cancelable overlay
        if (action == InputAction.CANCEL && owner.closeOnCancel) {
            overlayStack.pop(owner.id)
            feedbackListener.onFeedback(UiFeedbackEvent.CANCELED)
            return true
        }

        // 4. Hermetic isolation: never leak unhandled input beneath a capturing overlay
        return owner.capturesInput
    }
}
