package com.pokemno.client

import com.badlogic.gdx.Input
import com.pokemno.client.feature.battle.BattleBeat
import com.pokemno.client.feature.battle.BattleFormat
import com.pokemno.client.feature.battle.BattleInputAction
import com.pokemno.client.feature.battle.BattleKeybinds
import com.pokemno.client.feature.battle.BattleLayoutModel
import com.pokemno.client.feature.battle.BattleLogHistory
import com.pokemno.client.feature.battle.BattleUiConfig
import com.pokemno.client.feature.battle.BattleViewportRect
import com.pokemno.client.feature.battle.CombatLogDrawerAnimator
import com.pokemno.client.feature.battle.TwoStepSelectionState
import com.pokemno.client.feature.battle.UiElementTransform
import com.pokemno.client.ui.BattleThemeManifest
import com.pokemno.client.ui.SvgRasterizer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File

class BattleUiArchitectureTest {
    private fun locateAssetsDir(): File {
        val candidates = listOf(
            File("../assets"),
            File("client/assets"),
            File("assets"),
        )
        return candidates.firstOrNull { File(it, "ui/battle/themes.json").exists() }
            ?: error("Could not locate client/assets/ui/battle/themes.json from ${File(".").absolutePath}")
    }

    @Test
    fun battleLayoutModelComputesSinglesDoublesTriplesAndOffsets() {
        val vpFramed = BattleViewportRect.forMode(true)
        val vpFull = BattleViewportRect.forMode(false)
        assertTrue(vpFull.width > vpFramed.width)

        val cfg = BattleUiConfig()
        assertEquals("classic", cfg.unifiedThemeId)
        val (pBase, oBase) = BattleLayoutModel.computeSinglesPair(true, cfg)
        assertTrue(pBase.centerX < oBase.centerX)
        assertTrue(pBase.centerY < oBase.centerY)

        cfg.transformFor(BattleUiConfig.KEY_PLAYER_SPRITE).apply {
            offsetX = 40f
            offsetY = -20f
            scale = 1.1f
        }
        val (pShifted, _) = BattleLayoutModel.computeSinglesPair(true, cfg)
        assertEquals(pBase.centerX + 40f, pShifted.centerX, 0.01f)
        assertEquals(pBase.y - 20f, pShifted.y, 0.01f)
        assertTrue(pShifted.size > pBase.size)

        val d0 = BattleLayoutModel.computePlacement(vpFull, "opponent", 0, BattleFormat.DOUBLES, UiElementTransform())
        val d1 = BattleLayoutModel.computePlacement(vpFull, "opponent", 1, BattleFormat.DOUBLES, UiElementTransform())
        assertTrue(d1.centerX > d0.centerX + 80f)

        val t0 = BattleLayoutModel.computePlacement(vpFull, "player", 0, BattleFormat.TRIPLES, UiElementTransform())
        val t1 = BattleLayoutModel.computePlacement(vpFull, "player", 1, BattleFormat.TRIPLES, UiElementTransform())
        val t2 = BattleLayoutModel.computePlacement(vpFull, "player", 2, BattleFormat.TRIPLES, UiElementTransform())
        assertTrue(t0.centerX < t1.centerX && t1.centerX < t2.centerX)
    }

    @Test
    fun battleKeybindsSupportDualDefaultsRebindSwapAndReset() {
        val kb = BattleKeybinds()
        assertTrue(kb.matches(BattleInputAction.UP, Input.Keys.UP))
        assertTrue(kb.matches(BattleInputAction.UP, Input.Keys.W))
        assertTrue(kb.matches(BattleInputAction.BACK, Input.Keys.ESCAPE))
        assertTrue(kb.matches(BattleInputAction.BACK, Input.Keys.X))
        assertTrue(kb.matches(BattleInputAction.SLOT_1, Input.Keys.NUM_1))
        assertFalse(kb.matches(BattleInputAction.SLOT_1, Input.Keys.NUM_2))

        kb.rebind(BattleInputAction.SLOT_1, Input.Keys.NUM_2)
        assertEquals(Input.Keys.NUM_2, kb.primaryKey(BattleInputAction.SLOT_1))
        assertEquals(Input.Keys.NUM_1, kb.primaryKey(BattleInputAction.SLOT_2))

        kb.resetDefaults()
        assertEquals(Input.Keys.NUM_1, kb.primaryKey(BattleInputAction.SLOT_1))
        assertEquals(Input.Keys.NUM_2, kb.primaryKey(BattleInputAction.SLOT_2))
    }

    @Test
    fun combatLogRecordsTurnHeadersAndCapsHistory() {
        val log = BattleLogHistory(maxEntries = 6)
        log.recordBeat(BattleBeat(kind = "damage", side = "opponent", text = "Treecko usó Destructor."), currentTurn = 1)
        log.recordBeat(BattleBeat(kind = "damage", side = "player", text = "Zigzagoon usó Placaje."), currentTurn = 1)
        log.recordBeat(BattleBeat(kind = "damage", side = "opponent", text = "Treecko usó Absorber."), currentTurn = 2)
        val entries = log.allEntries()
        assertTrue(entries.any { it.text == "TURNO 01" })
        assertTrue(entries.any { it.text == "TURNO 02" })
        assertEquals(5, entries.size)

        repeat(10) { i -> log.recordSystem("Evento $i", turn = 3) }
        assertEquals(6, log.allEntries().size)
    }

    @Test
    fun combatLogDrawerPansSmoothlyLeftToFlushEdgeTab() {
        val anim = CombatLogDrawerAnimator(initialExpanded = true, durationSec = 0.22f)
        val w = 258f
        assertEquals(12f, anim.panelX(w, 12f), 0.01f)

        anim.toggle()
        assertFalse(anim.expanded)
        anim.update(0.11f)
        val midX = anim.panelX(w, 12f)
        assertTrue("Expected mid-slide between -$w and 12, got $midX", midX > -w && midX < 12f)

        anim.update(0.20f)
        assertEquals(-w, anim.panelX(w, 12f), 0.01f)
        assertEquals(0f, anim.tabX(w, 12f), 0.01f)

        anim.toggle()
        anim.update(0.30f)
        assertEquals(12f, anim.panelX(w, 12f), 0.01f)
    }

    @Test
    fun twoStepSelectionPreventsAccidentalPartySwitches() {
        val sel = TwoStepSelectionState()
        sel.reset(0)

        // 1st click on eligible mon arms it instead of confirming
        assertFalse(sel.onPrimaryInteract(1, eligible = true))
        assertEquals(1, sel.armedIndex)

        // Clicking a DIFFERENT eligible mon switches armed target instead of confirming
        assertFalse(sel.onPrimaryInteract(2, eligible = true))
        assertEquals(2, sel.armedIndex)

        // Back disarms first before closing overlay
        assertTrue(sel.onBack())
        assertNull(sel.armedIndex)
        assertFalse(sel.onBack())

        // Re-arm and confirm on 2nd click/Enter
        assertFalse(sel.onPrimaryInteract(2, eligible = true))
        assertTrue(sel.onPrimaryInteract(2, eligible = true))

        // Ineligible mon never confirms even if clicked twice
        assertFalse(sel.onPrimaryInteract(0, eligible = false))
        assertFalse(sel.onPrimaryInteract(0, eligible = false))

        // Moving arrows away disarms previous selection
        assertFalse(sel.onPrimaryInteract(1, eligible = true))
        sel.onArrowMove(1, itemCount = 4)
        assertEquals(2, sel.focusedIndex)
        assertNull(sel.armedIndex)
    }

    @Test
    fun themeManifestV2AndAllSvgAssetsRasterizeFastUnder500Ms() {
        val assetsDir = locateAssetsDir()
        val manifestFile = File(assetsDir, "ui/battle/themes.json")
        val manifest = BattleThemeManifest.parse(manifestFile.readText(Charsets.UTF_8))
        assertEquals(2, manifest.version)
        assertEquals(4, manifest.battleThemes.size)
        assertEquals(3, manifest.bagStyles.size)
        assertEquals("classic", manifest.battleThemes.first().id)
        assertEquals("gradient", manifest.themeById("cyberpunk").hpBarStyle)
        assertEquals("threshold", manifest.themeById("classic").hpBarStyle)

        manifest.battleThemes.forEach { t ->
            listOf(
                t.hudPlayerSvg, t.hudEnemySvg, t.partyTrayPlayerSvg, t.partyTrayEnemySvg,
                t.dialogBoxSvg, t.combatLogSvg, t.combatLogTabSvg,
                t.partyFrameSvg, t.partySlotSvg, t.partySlotHoverSvg, t.partySlotSelectedSvg,
                t.backBtnSvg, t.backBtnHoverSvg,
            ).forEach { rel ->
                assertTrue("Theme ${t.id} missing SVG $rel", File(assetsDir, rel).exists())
            }
        }
        manifest.bagStyles.forEach { b ->
            assertTrue("Missing bag svg ${b.bagSvg}", File(assetsDir, b.bagSvg).exists())
            assertEquals(4, b.pockets.size)
            b.pockets.forEach { p ->
                assertTrue("Missing pocket icon ${p.iconSvg}", File(assetsDir, p.iconSvg).exists())
            }
        }

        val svgFiles = File(assetsDir, "ui/battle").walkTopDown().filter { it.isFile && it.extension == "svg" }.toList()
        assertTrue("Expected >= 45 battle SVG files, found ${svgFiles.size}", svgFiles.size >= 45)

        val defaultTokens = mapOf(
            "TYPE_PRIMARY" to "#EA580C",
            "TYPE_LIGHT" to "#FDBA74",
            "TYPE_DARK" to "#7C2D12",
        )
        val startNs = System.nanoTime()
        for (f in svgFiles) {
            val img = SvgRasterizer.rasterizeToBufferedImage(f.readBytes(), 64, 64, defaultTokens, pixelCrisp = true)
            var opaquePixels = 0
            for (y in 0 until img.height) {
                for (x in 0 until img.width) {
                    if ((img.getRGB(x, y) ushr 24) > 0) opaquePixels++
                }
            }
            assertTrue("SVG ${f.path} rendered completely transparent!", opaquePixels > 10)
        }
        val elapsedMs = (System.nanoTime() - startNs) / 1_000_000
        val avgMs = elapsedMs.toDouble() / svgFiles.size.coerceAtLeast(1)
        assertTrue("Avg SVG rasterization took ${"%.2f".format(avgMs)}ms/file (must be < 20ms)", avgMs < 20.0)
        assertTrue("All ${svgFiles.size} SVGs combined took ${elapsedMs}ms (must be < 1500ms cold)", elapsedMs < 1500)

        // Single active theme (what a player loads when switching themes at runtime) must stay well under <500ms.
        val cyber = manifest.themeById("cyberpunk")
        val themePaths = listOf(
            cyber.hudPlayerSvg, cyber.hudEnemySvg, cyber.partyTrayPlayerSvg, cyber.partyTrayEnemySvg,
            cyber.dialogBoxSvg, cyber.combatLogSvg, cyber.combatLogTabSvg,
            cyber.partyFrameSvg, cyber.partySlotSvg, cyber.partySlotHoverSvg, cyber.partySlotSelectedSvg,
            cyber.backBtnSvg, cyber.backBtnHoverSvg,
        ).distinct()
        val themeStartNs = System.nanoTime()
        themePaths.forEach { rel ->
            SvgRasterizer.rasterizeToBufferedImage(File(assetsDir, rel).readBytes(), 64, 64, defaultTokens, pixelCrisp = true)
        }
        val themeElapsedMs = (System.nanoTime() - themeStartNs) / 1_000_000
        assertTrue("Single theme (cyberpunk) rasterization took ${themeElapsedMs}ms (must be < 500ms)", themeElapsedMs < 500)
    }
}
