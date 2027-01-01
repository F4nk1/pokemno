package com.pokemno.client.gamedata

import com.pokemno.client.constants.DifficultyLevel
import com.pokemno.client.constants.PokemonType
import com.pokemno.client.gamedata.catalog.CatalogOverride
import com.pokemno.client.gamedata.catalog.CatalogStore
import com.pokemno.client.gamedata.catalog.CatalogValidationException
import com.pokemno.client.gamedata.loader.CatalogLoadOptions
import com.pokemno.client.gamedata.loader.CatalogLoader
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import java.nio.file.Files
import java.nio.file.Path
import java.nio.file.Paths

class RealCatalogParityTest {

    private fun locateRealDataDir(): Path {
        val candidates = listOf(
            Paths.get("..", "..", "data"),
            Paths.get("..", "data"),
            Paths.get("data"),
        )
        return candidates.firstOrNull { Files.isRegularFile(it.resolve("manifest.json")) }
            ?: error("Could not locate real data/manifest.json from cwd=${Paths.get("").toAbsolutePath()}")
    }

    @Test
    fun loadsAll85RealJsonFilesStrictlyWithSha256AndCrossValidation() {
        val dataDir = locateRealDataDir()
        val loader = CatalogLoader()

        val snap = loader.loadFromDirectory(
            dataDir,
            CatalogLoadOptions(verifyChecksums = true),
        )

        assertEquals("1.0.0-pbh-74c8121ffd01", snap.version)
        assertEquals(84, snap.manifest.files.size)

        // Core catalogs
        assertTrue("Expected >1500 species, got ${snap.species.size}", snap.species.size > 1500)
        assertTrue("Expected >900 moves, got ${snap.moves.size}", snap.moves.size > 900)
        assertTrue("Expected moveEffects loaded", snap.moveEffects.isNotEmpty())
        assertTrue("Expected >300 abilities, got ${snap.abilities.size}", snap.abilities.size > 300)
        assertEquals(25, snap.natures.size)
        assertTrue("Expected >18 types, got ${snap.types.size}", snap.types.size > 18)

        // Spot-check Bulbasaur (#1)
        val bulbasaur = snap.species[1]
        assertNotNull(bulbasaur)
        assertEquals("Bulbasaur", bulbasaur!!.speciesName)
        assertEquals(listOf(PokemonType.GRASS.id, PokemonType.POISON.id), bulbasaur.types)
        assertTrue("Expected Bulbasaur level-up learnset", bulbasaur.levelUpLearnset.isNotEmpty())
        assertTrue("Expected Bulbasaur evolutions", bulbasaur.evolutions.isNotEmpty())

        // Items, berries, item_effects
        assertTrue("Expected >700 items, got ${snap.items.size}", snap.items.size > 700)
        assertEquals(72, snap.itemEffects.size)
        assertTrue("Expected berries loaded", snap.berries.size > 60)
        assertTrue("Expected holdEffects loaded", snap.holdEffects.isNotEmpty())

        // Trainers, world, frontier, contest, social
        val normalTrainers = snap.trainers[DifficultyLevel.NORMAL.id]
        assertNotNull(normalTrainers)
        assertTrue("Expected >=850 trainers, got ${normalTrainers!!.size}", normalTrainers.size >= 850)
        assertEquals(116, snap.trainerClasses.size)
        assertTrue("Expected >400 maps, got ${snap.maps.size}", snap.maps.size > 400)
        assertTrue("Expected >400 mapLayouts, got ${snap.mapLayouts.size}", snap.mapLayouts.size > 400)
        assertTrue("Expected >60 tilesets, got ${snap.tilesets.size}", snap.tilesets.size > 60)
        assertTrue("Expected wildEncounters loaded", snap.wildEncounters.isNotEmpty())
        assertTrue("Expected healLocations loaded", snap.healLocations.isNotEmpty())
        assertTrue("Expected trainerHill loaded", snap.trainerHill.isNotEmpty())
        assertTrue(
            "Expected trainerHill base64 metatile_data decodable",
            snap.trainerHill.first().floors.first().map.decodeMetatileData().isNotEmpty(),
        )
        assertTrue("Expected inGameTrades loaded", snap.inGameTrades.trades.isNotEmpty())
        assertTrue("Expected defaultContestWinners loaded", snap.defaultContestWinners.isNotEmpty())
        assertTrue("Expected frontierExchangeCorner decor1 loaded", snap.frontierExchangeCorner.decor1.isNotEmpty())
        assertTrue(
            "Expected all exchangeCorner decor1 IDs to exist in decorations",
            snap.frontierExchangeCorner.decor1.all { it in snap.decorations },
        )
        assertTrue("Expected scriptStrings loaded", snap.scriptStrings.isNotEmpty())

        // i18n Spanish UTF-8 strings
        assertTrue("Expected >5000 Spanish i18n entries, got ${snap.strings.size}", snap.strings.size > 5000)
        val missed = snap.strings["STRINGID_ATTACKMISSED"]
        assertNotNull(missed)
        assertTrue("Expected Spanish exclamation marks in battle string", missed!!.contains("¡"))

        // Cross-reference validation must produce 0 violations
        assertEquals(emptyList<String>(), snap.validate())
    }

    @Test
    fun appliesRfc7396OverridesAndRejectsInvalidSwapAtomically() {
        val dataDir = locateRealDataDir()
        val loader = CatalogLoader()

        val base = loader.loadFromDirectory(dataDir, CatalogLoadOptions(verifyChecksums = false))
        val store = CatalogStore(base)
        val originalPower = base.moves[1]!!.power

        val patched = loader.loadFromDirectory(
            dataDir,
            CatalogLoadOptions(
                verifyChecksums = false,
                overrides = listOf(
                    CatalogOverride(
                        entityType = "move",
                        entityId = "1",
                        patchJson = Json.parseToJsonElement("""{"power": 99}"""),
                        reason = "unit-test balance tweak",
                        active = true,
                        version = 1L,
                    ),
                    CatalogOverride(
                        entityType = "i18n",
                        entityId = "STRINGID_ATTACKMISSED",
                        patchJson = Json.parseToJsonElement(""""¡Falló el golpe!""""),
                        reason = "unit-test i18n tweak",
                        active = true,
                        version = 2L,
                    ),
                ),
            ),
        )

        assertEquals(99, patched.moves[1]!!.power)
        assertEquals(originalPower, base.moves[1]!!.power)
        assertEquals("¡Falló el golpe!", patched.strings["STRINGID_ATTACKMISSED"])
        assertEquals(2, patched.activeOverrides.size)

        store.swap(patched)
        assertEquals(99, store.current.moves[1]!!.power)

        // Attempt an invalid swap (unknown move reference on species 1) -> must reject and preserve previous snapshot
        val brokenSpecies = patched.species[1]!!.copy(teachableLearnset = listOf(999_999))
        val invalidSnapshot = patched.copy(species = patched.species + (1 to brokenSpecies))
        try {
            store.swap(invalidSnapshot)
            fail("Expected CatalogValidationException for broken move reference")
        } catch (ex: CatalogValidationException) {
            assertTrue(ex.violations.any { it.contains("999999") })
        }
        assertEquals(99, store.current.moves[1]!!.power)
    }
}
