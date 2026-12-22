package com.pokemno.client

import com.pokemno.client.ui.NatureTableClient
import com.pokemno.client.ui.TypeChartClient
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.io.File

class UiDataWidgetsTest {

    @Before
    fun loadRealPackData() {
        val typesFile = listOf(
            File("../assets/pack/types_es.json"),
            File("client/assets/pack/types_es.json"),
            File("/home/f4nk1/Projects/pokemno/client/assets/pack/types_es.json"),
        ).first { it.exists() }
        TypeChartClient.loadFromJson(typesFile.readText(Charsets.UTF_8))

        val naturesFile = listOf(
            File("../assets/pack/natures_es.json"),
            File("client/assets/pack/natures_es.json"),
            File("/home/f4nk1/Projects/pokemno/client/assets/pack/natures_es.json"),
        ).first { it.exists() }
        NatureTableClient.loadFromJson(naturesFile.readText(Charsets.UTF_8))
    }

    @Test
    fun typeChartComputesExactMultipliersAndLiveBadges() {
        assertEquals(2.0f, TypeChartClient.effectiveness("Agua", listOf("Fuego")), 0.001f)
        assertEquals(4.0f, TypeChartClient.effectiveness("Agua", listOf("Fuego", "Roca")), 0.001f)
        assertEquals(0.5f, TypeChartClient.effectiveness("Fuego", listOf("Agua")), 0.001f)
        assertEquals(0.0f, TypeChartClient.effectiveness("Normal", listOf("Fantasma")), 0.001f)
        assertEquals(0.0f, TypeChartClient.effectiveness("Eléctrico", listOf("Tierra")), 0.001f)

        val super2 = TypeChartClient.badgeFor("special", "Agua", listOf("Fuego"))
        assertEquals("Muy eficaz", super2.label)

        val super4 = TypeChartClient.badgeFor("special", "Agua", listOf("Fuego", "Roca"))
        assertEquals("Súper eficaz ×4", super4.label)

        val notEff = TypeChartClient.badgeFor("physical", "Fuego", listOf("Agua"))
        assertEquals("Poco eficaz", notEff.label)

        val immune = TypeChartClient.badgeFor("physical", "Normal", listOf("Fantasma"))
        assertEquals("Inmune", immune.label)

        val status = TypeChartClient.badgeFor("status", "Normal", listOf("Fantasma"))
        assertEquals("Estado", status.label)
    }

    @Test
    fun natureTableResolvesBoostsAndNeutralNatures() {
        val adamant = NatureTableClient.lookup("NATURE_ADAMANT")
        assertTrue(adamant.displayName.isNotBlank())
        assertEquals("Atq", adamant.statUp)
        assertEquals("AtE", adamant.statDown)

        val jolly = NatureTableClient.lookup("NATURE_JOLLY")
        assertEquals("Vel", jolly.statUp)
        assertEquals("AtE", jolly.statDown)

        val hardy = NatureTableClient.lookup("NATURE_HARDY")
        assertEquals("", hardy.statUp)
        assertEquals("", hardy.statDown)
    }
}
