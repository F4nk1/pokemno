package com.pokemno.client.input

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class InputAndResilienceTest {

    @Test
    fun presetsHaveNoConflictsAndRebindingDetectsConflicts() {
        val arrows = ActionMap.fromPreset(InputPreset.ARROWS_ZX)
        assertTrue("ARROWS_ZX preset should have zero conflicts", arrows.findConflicts().isEmpty())

        val wasd = ActionMap.fromPreset(InputPreset.WASD_ENTER)
        assertTrue("WASD_ENTER preset should have zero conflicts", wasd.findConflicts().isEmpty())

        val conflicted = arrows.rebindKey(InputAction.MENU, LogicalKey.ENTER, keepSecondary = false)
        val conflicts = conflicted.findConflicts()
        assertEquals(1, conflicts.size)
        assertEquals("KEY:ENTER", conflicts.first().triggerName)
        assertTrue(InputAction.CONFIRM in conflicts.first().actions)
        assertTrue(InputAction.MENU in conflicts.first().actions)
    }

    @Test
    fun keyRepeatRepeatsNavigationAfterDasArrAndNeverRepeatsConfirmOrCancel() {
        val repeat = KeyRepeatController(MenuRepeatSpeed.NORMAL)

        // Initial press of NAV_DOWN succeeds; duplicate OS keyDown while held is suppressed
        assertTrue(repeat.onActionPressed(InputAction.NAV_DOWN))
        assertFalse(repeat.onActionPressed(InputAction.NAV_DOWN))

        // Before initial delay (0.32s): no repeat
        assertEquals(emptyList<InputAction>(), repeat.update(0.20f))

        // Crossing initial delay emits 1 repeat
        assertEquals(listOf(InputAction.NAV_DOWN), repeat.update(0.15f))

        // Advancing 0.15s more at 0.075s interval emits 2 repeats
        assertEquals(listOf(InputAction.NAV_DOWN, InputAction.NAV_DOWN), repeat.update(0.15f))

        // Releasing stops repeats
        repeat.onActionReleased(InputAction.NAV_DOWN)
        assertEquals(emptyList<InputAction>(), repeat.update(0.50f))

        // CONFIRM and CANCEL must NEVER repeat while held
        assertTrue(repeat.onActionPressed(InputAction.CONFIRM))
        assertEquals(emptyList<InputAction>(), repeat.update(2.0f))

        assertTrue(repeat.onActionPressed(InputAction.CANCEL))
        assertEquals(emptyList<InputAction>(), repeat.update(2.0f))
    }

    @Test
    fun inputBufferRetainsWithinWindowAndExpiresCleanly() {
        val buffer = InputBuffer(defaultTtlSeconds = 0.12f)
        buffer.enqueue(InputAction.NAV_RIGHT)
        buffer.update(0.08f)
        assertEquals(InputAction.NAV_RIGHT, buffer.consumeFirst { it.isDirectional })
        assertEquals(0, buffer.size)

        buffer.enqueue(InputAction.NAV_UP)
        buffer.update(0.15f)
        assertNull(buffer.consumeFirst())
    }

    @Test
    fun stuckKeyGuardPurgesHeldKeysOnFocusLossAndSupportsToggleRun() {
        val guard = StuckKeyGuard(RunInputMode.HOLD)
        assertTrue(guard.press(InputAction.NAV_RIGHT))
        assertTrue(guard.press(InputAction.RUN))
        assertTrue(guard.isRunning())
        assertEquals(InputAction.NAV_RIGHT, guard.activeDirection())

        val released = guard.releaseAllOnFocusLost()
        assertEquals(setOf(InputAction.NAV_RIGHT, InputAction.RUN), released)
        assertTrue(guard.snapshotHeld().isEmpty())
        assertFalse(guard.isRunning())
        assertNull(guard.activeDirection())

        // Accessible TOGGLE run mode
        guard.runMode = RunInputMode.TOGGLE
        guard.press(InputAction.RUN)
        guard.release(InputAction.RUN)
        assertTrue("Toggle run should stay active after release", guard.isRunning())
        guard.press(InputAction.RUN)
        guard.release(InputAction.RUN)
        assertFalse("Second tap should turn toggle run off", guard.isRunning())
    }

    @Test
    fun textInputCaptureSwallowsGameplayKeysUntilSubmitOrCancel() {
        val capture = TextInputCapture()
        val typed = StringBuilder()
        var submitted = false
        var canceled = false

        val target = object : TextInputTarget {
            override val fieldId: String = "chat-input"
            override fun onCharacterTyped(ch: Char) { typed.append(ch) }
            override fun onBackspace() { if (typed.isNotEmpty()) typed.deleteCharAt(typed.lastIndex) }
            override fun onSubmit() { submitted = true }
            override fun onCancelEdit() { canceled = true }
        }

        capture.beginCapture(target)
        assertTrue(capture.isCapturing)

        // Pressing W or M while typing is swallowed (never leaks to movement or menu)
        assertTrue(capture.dispatchKeyDown(LogicalKey.W))
        assertTrue(capture.dispatchKeyDown(LogicalKey.M))
        assertTrue(capture.dispatchChar('H'))
        assertTrue(capture.dispatchChar('o'))
        assertTrue(capture.dispatchChar('l'))
        assertTrue(capture.dispatchChar('a'))
        assertTrue(capture.dispatchKeyDown(LogicalKey.BACKSPACE))
        assertEquals("Hol", typed.toString())

        assertTrue(capture.dispatchKeyDown(LogicalKey.ENTER))
        assertTrue(submitted)

        assertTrue(capture.dispatchKeyDown(LogicalKey.ANDROID_BACK))
        assertTrue(canceled)
        assertFalse(capture.isCapturing)
    }
}
