package com.pokemno.client

import com.pokemno.client.feature.world.ActiveHealCenterAnim
import com.pokemno.client.feature.world.ActiveObstacleAnim
import com.pokemno.client.feature.world.ApproachingTrainerAnim
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class Phase3ScenesTest {

    @Test
    fun trainerApproachWaitsForExclamationThenWalksToPlayer() {
        val tr = ApproachingTrainerAnim(
            npcId = "TR_1",
            sprite = "youngster",
            startX = 5f,
            startY = 2f,
            targetX = 5f,
            targetY = 5f,
            facing = "down",
            walkStartDelay = 0.45f,
            walkDuration = 0.60f,
        )
        tr.timer = 0.20f
        assertEquals(2f, tr.renderPos().second, 0.001f)
        assertEquals(0, tr.walkPhase())

        tr.timer = 0.75f
        assertEquals(3.5f, tr.renderPos().second, 0.01f)
        assertTrue(tr.walkPhase() in 1..2)

        tr.timer = 1.15f
        assertEquals(5f, tr.renderPos().second, 0.001f)
        assertEquals(0, tr.walkPhase())
    }

    @Test
    fun healCenterPlacesBallsSequentiallyPulsesThenBows() {
        val heal = ActiveHealCenterAnim("NURSE_1", 7f, 2f, ballCount = 3, duration = 1.68f)
        assertEquals(0, heal.placedBalls())
        assertFalse(heal.isPulsing())
        assertFalse(heal.isBowing())

        heal.timer = 0.35f
        assertEquals(1, heal.placedBalls())

        heal.timer = 0.70f
        assertEquals(3, heal.placedBalls())
        assertTrue(heal.isPulsing())

        heal.timer = 1.45f
        assertTrue(heal.isBowing())
        assertFalse(heal.isFinished())

        heal.timer = 1.70f
        assertTrue(heal.isFinished())
    }

    @Test
    fun strengthObstacleAnimFinishesAtTargetDuration() {
        val obs = ActiveObstacleAnim("strength", 4f, 4f, 5f, 4f, duration = 0.65f)
        obs.timer = 0.30f
        assertFalse(obs.isFinished())
        obs.timer = 0.70f
        assertTrue(obs.isFinished())
    }
}
