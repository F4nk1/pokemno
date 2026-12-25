package com.pokemno.client

import com.badlogic.gdx.math.GridPoint2
import com.pokemno.client.feature.world.ActiveDoorAnim
import com.pokemno.client.feature.world.NpcInfo
import com.pokemno.client.feature.world.NpcMotion
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import pokemno.v1.Pokemno

class NpcMotionAndDoorTest {

    @Test
    fun patrolNpcInterpolatesAndCyclesStrideFrames() {
        val npc = NpcInfo(
            id = "NPC_WALK",
            sprite = "youngster",
            name = "Joven",
            x = 5,
            y = 5,
            facing = "down",
            movementType = "MOVEMENT_TYPE_WALK_UP_AND_DOWN",
            action = "dialog",
            patrolPath = listOf(GridPoint2(5, 5), GridPoint2(5, 4)),
            patrolStepMs = 267,
            patrolPauseMs = 0,
            patrolPhaseMs = 0,
        )

        val midUp = NpcMotion.evaluate(npc, 100L, Pokemno.Direction.DIRECTION_DOWN, isTalking = false, talkingFacing = "")
        assertTrue(midUp.visible)
        assertEquals("up", midUp.facing)
        assertEquals(5f, midUp.renderX, 0.001f)
        assertTrue("Expected interpolated Y between 4 and 5, got ${midUp.renderY}", midUp.renderY in 4.0f..5.0f)
        assertTrue("Expected stride phase during first half of step", midUp.walkPhase in 1..2)

        val midDown = NpcMotion.evaluate(npc, 350L, Pokemno.Direction.DIRECTION_DOWN, isTalking = false, talkingFacing = "")
        assertEquals("down", midDown.facing)
        assertTrue(midDown.walkPhase in 1..2)
    }

    @Test
    fun invisibleAndInPlaceAndCopyPlayerMovementTypesBehaveAuthentically() {
        val invis = NpcInfo("K", "kecleon", "Kecleon", 2, 2, "down", "MOVEMENT_TYPE_INVISIBLE", "dialog")
        assertFalse(NpcMotion.evaluate(invis, 0L, Pokemno.Direction.DIRECTION_DOWN, false, "").visible)

        val jogger = NpcInfo("J", "runner_m", "Corredor", 3, 3, "left", "MOVEMENT_TYPE_JOG_IN_PLACE_LEFT", "dialog")
        val phases = (0..3).map { NpcMotion.evaluate(jogger, it * 133L, Pokemno.Direction.DIRECTION_DOWN, false, "").walkPhase }.toSet()
        assertEquals(setOf(0, 1, 2), phases)

        val mirror = NpcInfo("M", "boy_1", "Espejo", 4, 4, "down", "MOVEMENT_TYPE_COPY_PLAYER_OPPOSITE_IN_GRASS", "dialog")
        val pose = NpcMotion.evaluate(mirror, 0L, Pokemno.Direction.DIRECTION_LEFT, false, "")
        assertEquals("right", pose.facing)
    }

    @Test
    fun doorAnimationOpensHoldsAndClosesCleanly() {
        val door = ActiveDoorAnim("MAP_LITTLEROOT_TOWN", 5, 8, "littleroot", size = 1, opening = true, frameDur = 0.06f, holdOpen = true)
        assertEquals(0, door.currentFrameIndex())
        door.timer = 0.13f
        assertEquals(2, door.currentFrameIndex())
        assertFalse(door.isFinished())

        door.startClosing()
        assertFalse(door.opening)
        assertEquals(2, door.currentFrameIndex())
        door.timer = 0.13f
        assertEquals(0, door.currentFrameIndex())
        door.timer = 0.20f
        assertTrue(door.isFinished())
    }
}
