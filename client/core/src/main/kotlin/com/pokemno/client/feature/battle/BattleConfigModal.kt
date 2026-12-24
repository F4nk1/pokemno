package com.pokemno.client.feature.battle

import com.badlogic.gdx.Input
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState
import com.pokemno.client.state.ClientPrefs
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.NinePatchInsets
import com.pokemno.client.ui.UiAssetRegistry
import com.pokemno.client.ui.UiTheme
import kotlin.math.roundToInt

/**
 * R06, R10, R11, R13: Battle UI Configuration Modal supporting:
 * - **4 Unified Battle Themes** (`Clásico Hoenn` [default], `Cyberpunk Holo`, `Teléfono`, `Visor Techglass`)
 * - Optional per-part overrides for Party Selector, Combat Log, and Bag style
 * - Live Sprite X/Y/Scale calibration, Keybind rebinding, and Combat Log preferences
 */
object BattleConfigModal {
    fun build(
        skin: Skin,
        state: GameState,
        audio: AudioManager,
        uiAssets: UiAssetRegistry,
        onConfigChanged: () -> Unit = {},
        onWaitingRebindChanged: (BattleInputAction?) -> Unit = {},
        onClose: () -> Unit,
    ): Pair<Table, (Int) -> Boolean> {
        var activeTab = "styles"
        var waitingAction: BattleInputAction? = null

        val manifest = uiAssets.themeManifest()
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.36f))
        }
        val win = Table().apply {
            background = uiAssets.svgNinePatch("ui/battle/battle_dialog_box.svg", 64, 32, NinePatchInsets(10, 10, 10, 10))
                ?: skin.getDrawable("slate-window")
            pad(12f, 16f, 14f, 16f)
        }

        val header = Table()
        header.add(Label("CONFIGURACIÓN DE COMBATE", skin, "pixel-medium").apply { color = UiTheme.gold }).expandX().left()
        header.add(
            BattleTargetPicker.buildBackButton(uiAssets, audio, manifest.themeById(state.battleUiConfig.unifiedThemeId)) {
                onWaitingRebindChanged(null)
                onClose()
            },
        ).size(38f, 30f).padLeft(10f)
        win.add(header).expandX().fillX().padBottom(10f).row()

        val tabsRow = Table().apply { left() }
        val content = Table().apply { top().left() }

        fun save() {
            ClientPrefs.saveFrom(state, audio)
            onConfigChanged()
        }

        lateinit var renderContent: () -> Unit
        lateinit var renderTabs: () -> Unit

        renderTabs = {
            tabsRow.clear()
            val tabs = listOf(
                "styles" to "Estilos",
                "position" to "Posición",
                "controls" to "Controles",
                "log" to "Historial",
            )
            tabs.forEach { (id, lbl) ->
                val b = TextButton(lbl, skin, if (id == activeTab) "primary" else "ghost")
                b.addListener(ModalChrome.click {
                    waitingAction = null
                    onWaitingRebindChanged(null)
                    activeTab = id
                    audio.playSfx("blip", 0.6f)
                    renderTabs()
                    renderContent()
                })
                tabsRow.add(b).height(28f).padRight(6f)
            }
        }

        renderContent = {
            content.clear()
            when (activeTab) {
                "styles" -> {
                    content.add(Label("Tema de Combate Unificado (sincroniza todo):", skin, "pixel-small").apply { color = UiTheme.accentHover }).left().padBottom(6f).row()
                    val tRow = Table().apply { left() }
                    manifest.battleThemes.forEach { theme ->
                        val selected = state.battleUiConfig.unifiedThemeId == theme.id
                        val btn = TextButton(if (selected) "✓ ${theme.displayName}" else theme.displayName, skin, if (selected) "primary" else "default")
                        btn.addListener(ModalChrome.click {
                            state.battleUiConfig.unifiedThemeId = theme.id
                            audio.playSfx("click", 0.7f)
                            save()
                            renderContent()
                        })
                        tRow.add(btn).width(136f).height(34f).padRight(6f)
                    }
                    content.add(tRow).left().padBottom(10f).row()

                    // Optional per-part overrides
                    fun overrideRow(label: String, currentOverride: String, onPick: (String) -> Unit) {
                        val row = Table().apply { left() }
                        row.add(Label(label, skin, "pixel-tiny").apply { color = UiTheme.textSecondary }).width(120f).left()
                        val autoBtn = TextButton(if (currentOverride.isBlank()) "✓ Auto" else "Auto", skin, if (currentOverride.isBlank()) "accent" else "ghost")
                        autoBtn.addListener(ModalChrome.click { onPick(""); audio.playSfx("blip", 0.65f); save(); renderContent() })
                        row.add(autoBtn).height(24f).padRight(4f)
                        manifest.battleThemes.forEach { t ->
                            val isSel = currentOverride == t.id
                            val shortLbl = when (t.id) {
                                "cyberpunk" -> "Cyber"
                                "techglass" -> "Visor"
                                "classic" -> "Clásico"
                                else -> "Teléf."
                            }
                            val b = TextButton(if (isSel) "✓ $shortLbl" else shortLbl, skin, if (isSel) "primary" else "ghost")
                            b.addListener(ModalChrome.click { onPick(t.id); audio.playSfx("blip", 0.65f); save(); renderContent() })
                            row.add(b).height(24f).padRight(4f)
                        }
                        content.add(row).left().padBottom(5f).row()
                    }
                    overrideRow("Selector Equipo:", state.battleUiConfig.partyGadgetOverride) { state.battleUiConfig.partyGadgetOverride = it }
                    overrideRow("Historial (Log):", state.battleUiConfig.combatLogOverride) { state.battleUiConfig.combatLogOverride = it }

                    content.add(Label("Estilo de Mochila:", skin, "pixel-small").apply { color = UiTheme.gold }).left().padTop(6f).padBottom(5f).row()
                    val bRow = Table().apply { left() }
                    manifest.bagStyles.forEach { b ->
                        val selected = state.battleUiConfig.bagStyleId == b.id
                        val cell = Table().apply {
                            background = skin.getDrawable(if (selected) "battle-btn-hover" else "battle-btn")
                            pad(4f, 8f, 4f, 8f)
                        }
                        uiAssets.svgTexture(b.bagSvg, 32, 32)?.let { tex ->
                            cell.add(Image(tex).apply { setScaling(Scaling.fit) }).size(28f).padRight(6f)
                        }
                        val btn = TextButton(if (selected) "✓ ${b.displayName}" else b.displayName, skin, if (selected) "primary" else "ghost")
                        btn.addListener(ModalChrome.click {
                            state.battleUiConfig.bagStyleId = b.id
                            audio.playSfx("blip", 0.7f)
                            save()
                            renderContent()
                        })
                        cell.add(btn).height(24f)
                        bRow.add(cell).padRight(6f)
                    }
                    content.add(bRow).left()
                }
                "position" -> {
                    fun offsetSection(title: String, key: String) {
                        val t = state.battleUiConfig.transformFor(key)
                        content.add(Label("$title (X: ${t.offsetX.roundToInt()} Y: ${t.offsetY.roundToInt()} Escala: ${(t.scale * 100).roundToInt()}%)", skin, "pixel-small").apply {
                            color = UiTheme.gold
                        }).left().padBottom(4f).row()
                        val row = Table().apply { left() }
                        fun nudge(lbl: String, fn: () -> Unit) {
                            val b = TextButton(lbl, skin, "default")
                            b.addListener(ModalChrome.click { fn(); save(); renderContent() })
                            row.add(b).height(28f).padRight(4f)
                        }
                        nudge("X-10") { t.offsetX = (t.offsetX - 10f).coerceIn(-220f, 220f) }
                        nudge("X-2") { t.offsetX = (t.offsetX - 2f).coerceIn(-220f, 220f) }
                        nudge("X+2") { t.offsetX = (t.offsetX + 2f).coerceIn(-220f, 220f) }
                        nudge("X+10") { t.offsetX = (t.offsetX + 10f).coerceIn(-220f, 220f) }
                        row.add().width(10f)
                        nudge("Y-10") { t.offsetY = (t.offsetY - 10f).coerceIn(-160f, 160f) }
                        nudge("Y-2") { t.offsetY = (t.offsetY - 2f).coerceIn(-160f, 160f) }
                        nudge("Y+2") { t.offsetY = (t.offsetY + 2f).coerceIn(-160f, 160f) }
                        nudge("Y+10") { t.offsetY = (t.offsetY + 10f).coerceIn(-160f, 160f) }
                        row.add().width(10f)
                        nudge("Esc-") { t.scale = (t.scale - 0.05f).coerceIn(0.75f, 1.35f) }
                        nudge("Esc+") { t.scale = (t.scale + 0.05f).coerceIn(0.75f, 1.35f) }
                        content.add(row).left().padBottom(10f).row()
                    }
                    offsetSection("Sprite del Jugador", BattleUiConfig.KEY_PLAYER_SPRITE)
                    offsetSection("Sprite del Rival", BattleUiConfig.KEY_OPPONENT_SPRITE)
                    val resetBtn = TextButton("Restablecer posiciones", skin, "warning")
                    resetBtn.addListener(ModalChrome.click {
                        state.battleUiConfig.resetOffsets()
                        audio.playSfx("blip", 0.7f)
                        save()
                        renderContent()
                    })
                    content.add(resetBtn).width(210f).height(30f).left().padTop(6f)
                }
                "controls" -> {
                    val grid = Table().apply { top().left() }
                    BattleInputAction.values().forEachIndexed { idx, act ->
                        val isWait = waitingAction == act
                        grid.add(Label(act.labelEs, skin, "small")).width(165f).left().padBottom(4f)
                        val btn = TextButton(
                            if (isWait) "Pulsa una tecla..." else state.battleKeybinds.displayLabel(act),
                            skin,
                            if (isWait) "warning" else "default",
                        )
                        btn.addListener(ModalChrome.click {
                            waitingAction = if (isWait) null else act
                            onWaitingRebindChanged(waitingAction)
                            renderContent()
                        })
                        grid.add(btn).width(195f).height(26f).padRight(14f).padBottom(4f)
                        if (idx % 2 == 1) grid.row()
                    }
                    content.add(ModalChrome.scrollable(grid, skin)).size(560f, 185f).row()
                    val resetKeys = TextButton("Restablecer controles por defecto", skin, "warning")
                    resetKeys.addListener(ModalChrome.click {
                        waitingAction = null
                        onWaitingRebindChanged(null)
                        state.battleKeybinds.resetDefaults()
                        save()
                        renderContent()
                    })
                    content.add(resetKeys).width(250f).height(28f).left().padTop(6f)
                }
                "log" -> {
                    val openBtn = TextButton(
                        if (state.battleUiConfig.combatLogOpenByDefault) "Abierto por defecto: SÍ" else "Abierto por defecto: NO",
                        skin,
                        if (state.battleUiConfig.combatLogOpenByDefault) "primary" else "default",
                    )
                    openBtn.addListener(ModalChrome.click {
                        state.battleUiConfig.combatLogOpenByDefault = !state.battleUiConfig.combatLogOpenByDefault
                        save()
                        renderContent()
                    })
                    content.add(openBtn).width(240f).height(32f).left().padBottom(12f).row()

                    content.add(Label("Opacidad del panel izquierdo:", skin, "pixel-small")).left().padBottom(6f).row()
                    val opRow = Table().apply { left() }
                    listOf(0.55f, 0.75f, 0.90f, 0.98f).forEach { v ->
                        val active = kotlin.math.abs(state.battleUiConfig.combatLogOpacity - v) < 0.05f
                        val b = TextButton("${(v * 100).roundToInt()}%", skin, if (active) "primary" else "default")
                        b.addListener(ModalChrome.click {
                            state.battleUiConfig.combatLogOpacity = v
                            save()
                            renderContent()
                        })
                        opRow.add(b).width(78f).height(30f).padRight(6f)
                    }
                    content.add(opRow).left()
                }
            }
        }

        win.add(tabsRow).left().padBottom(10f).row()
        win.add(content).size(572f, 238f).top().left()
        overlay.add(win).center()

        renderTabs()
        renderContent()

        val keyConsumer: (Int) -> Boolean = { keyCode ->
            val act = waitingAction
            if (act != null) {
                if (keyCode != Input.Keys.UNKNOWN) {
                    state.battleKeybinds.rebind(act, keyCode)
                    waitingAction = null
                    onWaitingRebindChanged(null)
                    audio.playSfx("click", 0.7f)
                    save()
                    renderContent()
                }
                true
            } else {
                false
            }
        }

        return overlay to keyConsumer
    }
}
