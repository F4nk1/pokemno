package com.pokemno.client

import com.pokemno.client.feature.battle.BattleAnimationProfile
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class Phase4BattleVisualsTest {

    @Test
    fun speciesEntryProfileMapsTypesAndEvaluatesSmoothMotion() {
        assertEquals(BattleAnimationProfile.Style.SWOOP_SPIN, BattleAnimationProfile.styleFor(277, listOf("VOLADOR")))
        assertEquals(BattleAnimationProfile.Style.SLAM_DROP, BattleAnimationProfile.styleFor(306, listOf("ACERO", "ROCA")))
        assertEquals(BattleAnimationProfile.Style.FLOAT_PULSE, BattleAnimationProfile.styleFor(302, listOf("FANTASMA")))
        assertEquals(BattleAnimationProfile.Style.ZIGZAG_DASH, BattleAnimationProfile.styleFor(310, listOf("ELÉCTRICO")))
        assertEquals(BattleAnimationProfile.Style.HOP_DOUBLE, BattleAnimationProfile.styleFor(362, listOf("HIELO")))
        assertEquals(BattleAnimationProfile.Style.FLOAT_PULSE, BattleAnimationProfile.styleFor(282, listOf("PSÍQUICO")))
        val midHop = BattleAnimationProfile.evaluateEntry(BattleAnimationProfile.Style.HOP_DOUBLE, 0.25f)
        assertTrue("Expected positive hop offsetY, got ${midHop.offsetY}", midHop.offsetY > 10f)

        val done = BattleAnimationProfile.evaluateEntry(BattleAnimationProfile.Style.HOP_DOUBLE, 1.0f)
        assertEquals(0f, done.offsetY, 0.001f)
        assertEquals(1f, done.scaleX, 0.001f)
    }

    @Test
    fun specialFxKeysMapMoveTypesToNativeBattleAnimSheets() {
        assertEquals("fire", BattleAnimationProfile.specialFxKeyForType("TYPE_FIRE"))
        assertEquals("water_droplet", BattleAnimationProfile.specialFxKeyForType("TYPE_WATER"))
        assertEquals("leaf", BattleAnimationProfile.specialFxKeyForType("TYPE_GRASS"))
        assertEquals("lightning", BattleAnimationProfile.specialFxKeyForType("TYPE_ELECTRIC"))
        assertEquals("ice_chunk", BattleAnimationProfile.specialFxKeyForType("TYPE_ICE"))
        assertEquals("poison_bubble", BattleAnimationProfile.specialFxKeyForType("TYPE_POISON"))
        assertEquals("dragon_pulse_ring", BattleAnimationProfile.specialFxKeyForType("TYPE_DRAGON"))
        assertEquals("colored_orbs", BattleAnimationProfile.specialFxKeyForType("TYPE_NORMAL"))
        assertEquals("ice_chunk", BattleAnimationProfile.specialFxKeyForType("Hielo"))
        assertEquals("lightning", BattleAnimationProfile.specialFxKeyForType("Eléctrico"))
        assertEquals("dragon_pulse_ring", BattleAnimationProfile.specialFxKeyForType("Dragón"))
        assertEquals("dragon_pulse_ring", BattleAnimationProfile.specialFxKeyForType("Psíquico"))
        assertEquals("dragon_pulse_ring", BattleAnimationProfile.specialFxKeyForType("Fantasma"))
        assertEquals("dragon_pulse_ring", BattleAnimationProfile.specialFxKeyForType("Siniestro"))
        assertEquals("dragon_pulse_ring", BattleAnimationProfile.specialFxKeyForType("Hada"))
    }
}
