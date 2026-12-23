package com.pokemno.client

import com.pokemno.client.domain.EffectivenessTier
import com.pokemno.client.domain.GameState
import com.pokemno.client.domain.NatureTable
import com.pokemno.client.domain.TypeChart
import com.pokemno.client.feature.party.BagModal
import com.pokemno.client.ui.EffBadge
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import pokemno.v1.Pokemno
import java.io.File

class UiDataWidgetsTest {

    @Before
    fun loadRealPackData() {
        val typesFile = listOf(
            File("../assets/pack/types_es.json"),
            File("client/assets/pack/types_es.json"),
            File("/home/f4nk1/Projects/pokemno/client/assets/pack/types_es.json"),
        ).first { it.exists() }
        TypeChart.loadFromJson(typesFile.readText(Charsets.UTF_8))

        val naturesFile = listOf(
            File("../assets/pack/natures_es.json"),
            File("client/assets/pack/natures_es.json"),
            File("/home/f4nk1/Projects/pokemno/client/assets/pack/natures_es.json"),
        ).first { it.exists() }
        NatureTable.loadFromJson(naturesFile.readText(Charsets.UTF_8))
    }

    @Test
    fun typeChartComputesExactMultipliersTiersAndVisualBadges() {
        assertEquals(2.0f, TypeChart.effectiveness("Agua", listOf("Fuego")), 0.001f)
        assertEquals(4.0f, TypeChart.effectiveness("Agua", listOf("Fuego", "Roca")), 0.001f)
        assertEquals(0.5f, TypeChart.effectiveness("Fuego", listOf("Agua")), 0.001f)
        assertEquals(0.0f, TypeChart.effectiveness("Normal", listOf("Fantasma")), 0.001f)
        assertEquals(0.0f, TypeChart.effectiveness("Eléctrico", listOf("Tierra")), 0.001f)
        assertEquals(2.0f, TypeChart.effectiveness("TYPE_WATER", listOf("TYPE_FIRE")), 0.001f)
        assertEquals(1.0f, TypeChart.effectiveness("UNKNOWN_TYPE", listOf("Fuego")), 0.001f)

        assertEquals(EffectivenessTier.SUPER_EFFECTIVE, TypeChart.tierFor("special", "Agua", listOf("Fuego")))
        assertEquals(EffectivenessTier.ULTRA_EFFECTIVE, TypeChart.tierFor("special", "Agua", listOf("Fuego", "Roca")))
        assertEquals(EffectivenessTier.NOT_VERY_EFFECTIVE, TypeChart.tierFor("physical", "Fuego", listOf("Agua")))
        assertEquals(EffectivenessTier.IMMUNE, TypeChart.tierFor("physical", "Normal", listOf("Fantasma")))
        assertEquals(EffectivenessTier.STATUS, TypeChart.tierFor("status", "Normal", listOf("Fantasma")))

        assertEquals("Muy eficaz", EffBadge.forMove("special", "Agua", listOf("Fuego")).label)
        assertEquals("Súper eficaz ×4", EffBadge.forMove("special", "Agua", listOf("Fuego", "Roca")).label)
        assertEquals("Poco eficaz", EffBadge.forMove("physical", "Fuego", listOf("Agua")).label)
        assertEquals("Inmune", EffBadge.forMove("physical", "Normal", listOf("Fantasma")).label)
        assertEquals("Estado", EffBadge.forMove("status", "Normal", listOf("Fantasma")).label)
    }

    @Test
    fun natureTableResolvesBoostsNeutralNaturesAndFallbacks() {
        val adamant = NatureTable.lookup("NATURE_ADAMANT")
        assertTrue(adamant.displayName.isNotBlank())
        assertEquals("Atq", adamant.statUp)
        assertEquals("AtE", adamant.statDown)

        val modest = NatureTable.lookup("NATURE_MODEST")
        assertEquals("AtE", modest.statUp)
        assertEquals("Atq", modest.statDown)

        val jolly = NatureTable.lookup("NATURE_JOLLY")
        assertEquals("Vel", jolly.statUp)
        assertEquals("AtE", jolly.statDown)

        val bold = NatureTable.lookup("NATURE_BOLD")
        assertEquals("Def", bold.statUp)
        assertEquals("Atq", bold.statDown)

        val calm = NatureTable.lookup("NATURE_CALM")
        assertEquals("DfE", calm.statUp)
        assertEquals("Atq", calm.statDown)

        val hardy = NatureTable.lookup("NATURE_HARDY")
        assertEquals("", hardy.statUp)
        assertEquals("", hardy.statDown)

        val fallback = NatureTable.lookup("NATURE_CUSTOM")
        assertEquals("Custom", fallback.displayName)
        assertEquals("", fallback.statUp)
        assertEquals("", fallback.statDown)
    }

    @Test
    fun hotbarSlotsDefaultEmptyAndBagRegistrabilityMatchesRules() {
        val state = GameState("http://localhost:8080")
        assertEquals(5, state.hotbarSlots.size)
        assertTrue(state.hotbarSlots.all { it.isEmpty() })

        val bike = Pokemno.ItemView.newBuilder().setItemId("ITEM_MACH_BIKE").setCategory("key").build()
        val townMap = Pokemno.ItemView.newBuilder().setItemId("ITEM_TOWN_MAP").setCategory("key").build()
        val superRod = Pokemno.ItemView.newBuilder().setItemId("ITEM_SUPER_ROD").setCategory("key").setUsableOverworld(true).build()
        val fullRestore = Pokemno.ItemView.newBuilder().setItemId("ITEM_FULL_RESTORE").setCategory("medicine").setUsableOverworld(true).build()
        val tm = Pokemno.ItemView.newBuilder().setItemId("ITEM_TM_SURF").setCategory("tm").setIsTm(true).setUsableOverworld(true).build()
        val ball = Pokemno.ItemView.newBuilder().setItemId("ITEM_ULTRA_BALL").setCategory("ball").setIsBall(true).build()
        val held = Pokemno.ItemView.newBuilder().setItemId("ITEM_LEFTOVERS").setCategory("held").setEquippable(true).build()

        assertTrue(BagModal.isHotbarRegistrable(bike))
        assertTrue(BagModal.isHotbarRegistrable(townMap))
        assertTrue(BagModal.isHotbarRegistrable(superRod))
        assertTrue(BagModal.isHotbarRegistrable(fullRestore))
        assertFalse(BagModal.isHotbarRegistrable(tm))
        assertFalse(BagModal.isHotbarRegistrable(ball))
        assertFalse(BagModal.isHotbarRegistrable(held))
    }
}
