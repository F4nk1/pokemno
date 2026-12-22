package com.pokemno.client

import com.pokemno.client.feature.world.MovementTimings
import com.pokemno.client.feature.world.StepInterpolator
import com.pokemno.client.ui.TypewriterDialogBox
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class MovementAndDialogTest {

    @Test
    fun walkStepCyclesThroughFootOutAndNeutralFrameLinearly() {
        val interp = StepInterpolator(5, 5)
        interp.startStep(6, 5, running = false, surfing = false, biking = false)
        assertTrue(interp.active)
        assertEquals(MovementTimings.WALK_SEC, interp.duration, 0.0001f)

        // First 25% of step -> foot-out frame (1 or 2), exact linear position 5.25
        interp.update(MovementTimings.WALK_SEC * 0.25f)
        assertEquals(5.25f, interp.renderX, 0.01f)
        assertTrue("First half of walk step must show foot-out frame", interp.spritePhase() in 1..2)
        val firstFoot = interp.spritePhase()

        // At 75% of step -> neutral center frame (0!), exact linear position 5.75
        interp.update(MovementTimings.WALK_SEC * 0.50f)
        assertEquals(5.75f, interp.renderX, 0.01f)
        assertEquals("Second half of walk step must return to neutral frame 0", 0, interp.spritePhase())

        // Complete step 1
        interp.update(MovementTimings.WALK_SEC * 0.30f)
        assertFalse(interp.active)
        assertEquals(6f, interp.renderX, 0.001f)

        // Step 2 must alternate to the opposite foot
        interp.startStep(7, 5, running = false, surfing = false, biking = false)
        interp.update(MovementTimings.WALK_SEC * 0.20f)
        val secondFoot = interp.spritePhase()
        assertTrue(secondFoot in 1..2 && secondFoot != firstFoot)
    }

    @Test
    fun runStepUsesAsymmetricFiveEighthsStrideToNeutralRatio() {
        val interp = StepInterpolator(0, 0)
        interp.startStep(0, 1, running = true, surfing = false, biking = false)
        assertEquals(MovementTimings.RUN_SEC, interp.duration, 0.0001f)

        // At 55% (< 5/8 = 62.5%) -> still in stride
        interp.update(MovementTimings.RUN_SEC * 0.55f)
        assertTrue(interp.spritePhase() in 1..2)

        // At 75% (> 62.5%) -> neutral passing frame
        interp.update(MovementTimings.RUN_SEC * 0.20f)
        assertEquals(0, interp.spritePhase())
    }

    @Test
    fun ledgeJumpProducesSymmetricParabolicArcAndWallBumpStaysOnTile() {
        val interp = StepInterpolator(4, 4)
        interp.startStep(4, 6, running = false, surfing = false, biking = false, jumping = true)
        interp.update(MovementTimings.LEDGE_JUMP_SEC * 0.5f)
        assertEquals(5f, interp.renderY, 0.01f)
        assertEquals(24f, interp.jumpArcPixels(24f), 0.5f)
        interp.update(MovementTimings.LEDGE_JUMP_SEC * 0.6f)
        assertEquals(0f, interp.jumpArcPixels(24f), 0.01f)

        interp.startBump(4, 6)
        assertTrue(interp.bumping)
        interp.update(MovementTimings.BUMP_SEC * 0.3f)
        assertEquals(4f, interp.renderX, 0.001f)
        assertEquals(6f, interp.renderY, 0.001f)
        assertTrue(interp.spritePhase() in 1..2)
    }

    @Test
    fun dialogPaginationSplitsLongTextCleanlyAtWordBoundaries() {
        val text = "Bienvenidos al Centro Pokémon de Ciudad Portual. " +
            "Aquí recuperamos por completo la vitalidad de todos tus compañeros para que sigas tu aventura por Hoenn sin problemas."
        val pages = TypewriterDialogBox.paginate(text, 70)
        assertTrue("Expected at least 2 pages, got ${pages.size}", pages.size >= 2)
        pages.forEach { p -> assertTrue("Page exceeded limit: '${p}'", p.length <= 70) }
        assertEquals(text, pages.joinToString(" "))
    }
}
