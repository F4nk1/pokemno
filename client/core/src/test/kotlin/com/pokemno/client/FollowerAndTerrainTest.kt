package com.pokemno.client

import com.pokemno.client.feature.world.FollowerInteraction
import com.pokemno.client.feature.world.FollowerReactionAnim
import com.pokemno.client.feature.world.MapMeta
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import pokemno.v1.Pokemno

class FollowerAndTerrainTest {

    @Test
    fun mapMetaDetectsReflectiveWaterAndRichTerrainFx() {
        val behaviors = byteArrayOf(
            2,  // tall_grass
            3,  // long_grass
            36, // ash
            6,  // deep_sand
            22, // puddle (reflective + splash)
            32, // ice (reflective)
            40, // hot_springs
            0,  // normal
        )
        val meta = MapMeta(
            mapId = "MAP_TEST",
            name = "Test",
            music = "MUS_ROUTE119",
            mapType = "MAP_TYPE_ROUTE",
            width = 8,
            height = 1,
            hasWild = true,
            hasWater = true,
            isInterior = false,
            battleEnv = "tall_grass",
            connections = emptyList(),
            npcs = emptyList(),
            warps = emptyList(),
            behaviors = behaviors,
        )

        assertEquals("tall_grass", meta.groundFxAt(0, 0))
        assertEquals("long_grass", meta.groundFxAt(1, 0))
        assertEquals("ash", meta.groundFxAt(2, 0))
        assertEquals("deep_sand", meta.groundFxAt(3, 0))
        assertEquals("splash", meta.groundFxAt(4, 0))
        assertEquals("hot_springs", meta.groundFxAt(6, 0))

        assertTrue(meta.isReflectiveAt(4, 0))
        assertTrue(meta.isReflectiveAt(5, 0))
        assertFalse(meta.isReflectiveAt(0, 0))
        assertFalse(meta.isReflectiveAt(7, 0))
    }

    @Test
    fun followerReactionDanceSpinsAndHopsAndPoisonedReturnsPoisonedEmotion() {
        val dance = FollowerReactionAnim("dance", Pokemno.Direction.DIRECTION_UP, duration = 1.0f)
        val facings = mutableSetOf<Pokemno.Direction>()
        for (i in 0..4) {
            dance.timer = i * 0.2f
            facings.add(dance.currentFacing())
        }
        assertEquals(4, facings.size)

        val hop = FollowerReactionAnim("hop", Pokemno.Direction.DIRECTION_DOWN, duration = 1.0f)
        hop.timer = 0.25f
        assertTrue("Expected positive hop Y offset", hop.offsetPx().second > 10f)

        val poisonedMon = Pokemno.PokemonView.newBuilder()
            .setName("Treecko")
            .setNickname("Scepti")
            .setStatus("PSN")
            .setHp(20)
            .setMaxHp(40)
            .build()
        val res = FollowerInteraction.evaluate(poisonedMon, null, 0, 0, "day", roll = 5)
        assertEquals("poisoned", res.emotion)
        assertEquals("shiver", res.reaction)
        assertTrue(res.text.contains("Scepti"))
    }
}
