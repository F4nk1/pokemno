package com.pokemno.client.gdx.input

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.Input
import com.badlogic.gdx.InputAdapter
import com.badlogic.gdx.controllers.Controller
import com.badlogic.gdx.controllers.ControllerAdapter
import com.badlogic.gdx.controllers.Controllers
import com.pokemno.client.input.GamepadButton
import com.pokemno.client.input.LogicalKey
import com.pokemno.client.overlay.InputRouter
import kotlin.math.abs

/**
 * Bridges LibGDX keyboard, Android Back button, and gdx-controllers gamepads
 * directly into core-logic's unified InputRouter.
 */
class GdxInputAdapter(
    private val router: InputRouter,
    private val axisDeadzone: Float = 0.55f,
) : InputAdapter() {

    private var activeHorizontalPadDir: GamepadButton? = null
    private var activeVerticalPadDir: GamepadButton? = null

    private val controllerListener = object : ControllerAdapter() {
        override fun buttonDown(controller: Controller, buttonIndex: Int): Boolean {
            val mapped = mapControllerButton(controller, buttonIndex) ?: return false
            return router.onGamepadButtonDown(mapped)
        }

        override fun buttonUp(controller: Controller, buttonIndex: Int): Boolean {
            val mapped = mapControllerButton(controller, buttonIndex) ?: return false
            router.onGamepadButtonUp(mapped)
            return true
        }

        override fun axisMoved(controller: Controller, axisIndex: Int, value: Float): Boolean {
            val mapping = controller.mapping ?: return false
            when (axisIndex) {
                mapping.axisLeftX -> {
                    val nextDir = when {
                        value < -axisDeadzone -> GamepadButton.DPAD_LEFT
                        value > axisDeadzone -> GamepadButton.DPAD_RIGHT
                        else -> null
                    }
                    if (nextDir != activeHorizontalPadDir) {
                        activeHorizontalPadDir?.let { router.onGamepadButtonUp(it) }
                        activeHorizontalPadDir = nextDir
                        nextDir?.let { router.onGamepadButtonDown(it) }
                    }
                    return abs(value) > axisDeadzone
                }
                mapping.axisLeftY -> {
                    val nextDir = when {
                        value < -axisDeadzone -> GamepadButton.DPAD_UP
                        value > axisDeadzone -> GamepadButton.DPAD_DOWN
                        else -> null
                    }
                    if (nextDir != activeVerticalPadDir) {
                        activeVerticalPadDir?.let { router.onGamepadButtonUp(it) }
                        activeVerticalPadDir = nextDir
                        nextDir?.let { router.onGamepadButtonDown(it) }
                    }
                    return abs(value) > axisDeadzone
                }
                else -> return false
            }
        }
    }

    fun attachControllers() {
        Gdx.input.setCatchKey(Input.Keys.BACK, true)
        runCatching { Controllers.addListener(controllerListener) }
    }

    fun detachControllers() {
        runCatching { Controllers.removeListener(controllerListener) }
    }

    override fun keyDown(keycode: Int): Boolean {
        val logical = mapGdxKey(keycode) ?: return false
        return router.onKeyDown(logical)
    }

    override fun keyUp(keycode: Int): Boolean {
        val logical = mapGdxKey(keycode) ?: return false
        router.onKeyUp(logical)
        return true
    }

    override fun keyTyped(character: Char): Boolean {
        if (character == '\u0000' || character == '\b' || character == '\r' || character == '\n' || character == '\u001b') {
            return false
        }
        return router.onCharTyped(character)
    }

    private fun mapControllerButton(controller: Controller, index: Int): GamepadButton? {
        val m = controller.mapping ?: return null
        return when (index) {
            m.buttonDpadUp -> GamepadButton.DPAD_UP
            m.buttonDpadDown -> GamepadButton.DPAD_DOWN
            m.buttonDpadLeft -> GamepadButton.DPAD_LEFT
            m.buttonDpadRight -> GamepadButton.DPAD_RIGHT
            m.buttonA -> GamepadButton.SOUTH
            m.buttonB -> GamepadButton.EAST
            m.buttonX -> GamepadButton.WEST
            m.buttonY -> GamepadButton.NORTH
            m.buttonL1 -> GamepadButton.L1
            m.buttonR1 -> GamepadButton.R1
            m.buttonStart -> GamepadButton.START
            m.buttonBack -> GamepadButton.SELECT
            else -> null
        }
    }

    companion object {
        fun mapGdxKey(keycode: Int): LogicalKey? = when (keycode) {
            Input.Keys.UP -> LogicalKey.UP
            Input.Keys.DOWN -> LogicalKey.DOWN
            Input.Keys.LEFT -> LogicalKey.LEFT
            Input.Keys.RIGHT -> LogicalKey.RIGHT
            Input.Keys.W -> LogicalKey.W
            Input.Keys.A -> LogicalKey.A
            Input.Keys.S -> LogicalKey.S
            Input.Keys.D -> LogicalKey.D
            Input.Keys.Z -> LogicalKey.Z
            Input.Keys.X -> LogicalKey.X
            Input.Keys.C -> LogicalKey.C
            Input.Keys.Q -> LogicalKey.Q
            Input.Keys.E -> LogicalKey.E
            Input.Keys.M -> LogicalKey.M
            Input.Keys.I -> LogicalKey.I
            Input.Keys.ENTER, Input.Keys.NUMPAD_ENTER -> LogicalKey.ENTER
            Input.Keys.SPACE -> LogicalKey.SPACE
            Input.Keys.ESCAPE -> LogicalKey.ESCAPE
            Input.Keys.BACKSPACE -> LogicalKey.BACKSPACE
            Input.Keys.TAB -> LogicalKey.TAB
            Input.Keys.SHIFT_LEFT -> LogicalKey.SHIFT_LEFT
            Input.Keys.SHIFT_RIGHT -> LogicalKey.SHIFT_RIGHT
            Input.Keys.NUM_1 -> LogicalKey.NUM_1
            Input.Keys.NUM_2 -> LogicalKey.NUM_2
            Input.Keys.NUM_3 -> LogicalKey.NUM_3
            Input.Keys.NUM_4 -> LogicalKey.NUM_4
            Input.Keys.F1 -> LogicalKey.F1
            Input.Keys.F2 -> LogicalKey.F2
            Input.Keys.F3 -> LogicalKey.F3
            Input.Keys.F4 -> LogicalKey.F4
            Input.Keys.BACK -> LogicalKey.ANDROID_BACK
            else -> null
        }
    }
}
