package com.pokemno.client

import com.pokemno.client.feature.world.LightingProfile
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class DewfordLightingTest {

    @Test
    fun dewfordLightLevelParsesHiddenFlagsAndExpandsRadiusProgressively() {
        assertEquals(0, LightingProfile.dewfordLightLevel(emptyList()))
        assertEquals(3, LightingProfile.dewfordLightLevel(listOf("some_flag", "dewford_light:3")))
        assertEquals(7, LightingProfile.dewfordLightLevel(listOf("dewford_light:7")))

        val r0 = LightingProfile.dewfordLightRadiusTiles(0)
        val r3 = LightingProfile.dewfordLightRadiusTiles(3)
        val r6 = LightingProfile.dewfordLightRadiusTiles(6)
        assertTrue("Expected light radius to grow with defeated trainers ($r0 < $r3 < $r6)", r0 < r3 && r3 < r6)

        val amb0 = LightingProfile.dewfordAmbientColor(0)
        val amb6 = LightingProfile.dewfordAmbientColor(6)
        val amb7 = LightingProfile.dewfordAmbientColor(7)
        assertTrue("Expected ambient brightness to increase progressively", amb0.r < amb6.r && amb6.r < amb7.r)
        assertTrue("Expected full brightness once Brawly is defeated", amb7.r >= 0.99f)
    }
}
