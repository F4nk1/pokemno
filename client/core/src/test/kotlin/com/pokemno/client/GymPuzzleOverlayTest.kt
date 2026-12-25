package com.pokemno.client

import com.pokemno.client.domain.GameState
import com.pokemno.client.feature.world.MAUVILLE_GYM_MAP_ID
import com.pokemno.client.feature.world.SOOTOPOLIS_GYM_1F_MAP_ID
import com.pokemno.client.feature.world.parseGymPuzzleOverlay
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import pokemno.v1.Pokemno

class GymPuzzleOverlayTest {

    @Test
    fun parsesMauvilleBarriersAndSwitchesIgnoringMalformedAndOtherMapFlags() {
        val flags = setOf(
            "mauville_barrier:4,7",
            "mauville_barrier:5,7",
            "mauville_barrier:bad",
            "mauville_barrier:-1,3",
            "mauville_barrier:1,2,3",
            "mauville_switch:0,15:1",
            "mauville_switch:4,12:0",
            "mauville_switch:3,9:2",
            "mauville_switch:bad:1",
            "ice_cracked:8,19",
            "ice_stairs:0",
        )

        val overlay = parseGymPuzzleOverlay(MAUVILLE_GYM_MAP_ID, flags)
        assertEquals(setOf(4 to 7, 5 to 7), overlay.mauvilleActiveBarriers)
        assertEquals(mapOf((0 to 15) to true, (4 to 12) to false), overlay.mauvilleSwitches)
        assertTrue(overlay.sootopolisCrackedIce.isEmpty())
        assertTrue(overlay.sootopolisUnlockedStairs.isEmpty())
        assertFalse(overlay.isEmpty)

        // Unrelated map produces an empty overlay.
        assertTrue(parseGymPuzzleOverlay("MAP_LITTLEROOT_TOWN", flags).isEmpty)
    }

    @Test
    fun parsesSootopolisCrackedIceAndUnlockedStairsIgnoringInvalidTokens() {
        val flags = setOf(
            "ice_cracked:8,19",
            "ice_cracked:7,19",
            "ice_cracked:oops",
            "ice_cracked:8,-2",
            "ice_stairs:0",
            "ice_stairs:2",
            "ice_stairs:3",
            "ice_stairs:-1",
            "ice_stairs:abc",
            "mauville_barrier:4,7",
        )

        val overlay = parseGymPuzzleOverlay(SOOTOPOLIS_GYM_1F_MAP_ID, flags)
        assertEquals(setOf(8 to 19, 7 to 19), overlay.sootopolisCrackedIce)
        assertEquals(setOf(0, 2), overlay.sootopolisUnlockedStairs)
        assertTrue(overlay.mauvilleActiveBarriers.isEmpty())
        assertTrue(overlay.mauvilleSwitches.isEmpty())
    }

    @Test
    fun applyMoveAckReplacesHiddenFlagsWithinSameMap() {
        val gs = GameState("http://localhost:8080")
        gs.mapId = MAUVILLE_GYM_MAP_ID
        gs.hiddenFlags.addAll(listOf("mauville_barrier:4,7", "mauville_switch:0,15:0"))

        val ack = Pokemno.MoveAck.newBuilder()
            .setSeq(1)
            .setAccepted(true)
            .setMapId(MAUVILLE_GYM_MAP_ID)
            .setMapChanged(false)
            .setX(0)
            .setY(15)
            .addHiddenFlags("mauville_barrier:4,11")
            .addHiddenFlags("mauville_switch:0,15:1")
            .build()

        gs.applyMoveAck(ack)

        assertFalse("Old barrier flag should be replaced", gs.hiddenFlags.contains("mauville_barrier:4,7"))
        assertTrue("New barrier flag should be present", gs.hiddenFlags.contains("mauville_barrier:4,11"))
        assertTrue("Updated switch flag should be present", gs.hiddenFlags.contains("mauville_switch:0,15:1"))
    }
}
