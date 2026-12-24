package com.pokemno.client.feature.party

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState
import com.pokemno.client.state.ClientPrefs
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme
import kotlin.math.abs

/** Tabbed Settings modal and Escape Command Hub modal. */
object SettingsModal {
    fun buildEscapeMenu(
        skin: Skin,
        state: GameState,
        audio: AudioManager,
        onParty: () -> Unit,
        onBag: () -> Unit,
        onProfile: () -> Unit,
        onPokedex: () -> Unit,
        onAvatar: () -> Unit,
        onPokenav: () -> Unit,
        onPlayers: () -> Unit,
        onPc: () -> Unit,
        onSettings: () -> Unit,
        onUnstuck: () -> Unit,
        onLogout: () -> Unit,
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.60f))
        }
        val hub = Table().apply {
            background = uiSkin.getDrawable("popover-bg")
            pad(20f, 24f, 20f, 24f)
        }
        val top = Table()
        val locCol = Table()
        locCol.add(Label(state.mapName.ifBlank { state.mapId }, skin, "subtitle")).left().row()
        val phaseTxt = when (state.dayPhase) {
            "night" -> "Noche"
            "dusk" -> "Atardecer"
            else -> "Día"
        }
        locCol.add(Label("$phaseTxt  ·  ${state.onlineCount} en línea  ·  ${state.badges.size}/8 Medallas", skin, "tiny").apply {
            color = UiTheme.textMuted
        }).left()
        top.add(locCol).expandX().left()
        top.add(Label("$${state.money}", skin, "subtitle").apply { color = UiTheme.gold }).padRight(16f)
        val retBtn = TextButton("Volver [Esc]", skin, "default")
        retBtn.addListener(ModalChrome.click(onClose))
        top.add(retBtn).width(120f).height(34f)
        hub.add(top).expandX().fillX().padBottom(14f).row()
        hub.add(Table().apply { background = uiSkin.getDrawable("divider") }).expandX().fillX().height(1f).padBottom(14f).row()

        fun menuBtn(label: String, keycap: String, onTap: () -> Unit): Table {
            val row = Table().apply {
                background = uiSkin.getDrawable("hud-slot")
                pad(8f, 12f, 8f, 12f)
                touchable = Touchable.enabled
            }
            row.add(Label(label, uiSkin, "small")).expandX().left()
            if (keycap.isNotBlank()) {
                val cap = Table().apply {
                    background = uiSkin.getDrawable("keycap")
                    pad(1f, 6f, 1f, 6f)
                    add(Label(keycap, uiSkin, "tiny").apply { color = Color.WHITE })
                }
                row.add(cap).right()
            }
            row.addListener(object : ClickListener() {
                override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    row.background = uiSkin.getDrawable("hud-slot-hover")
                }
                override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    row.background = uiSkin.getDrawable("hud-slot")
                }
                override fun clicked(event: InputEvent?, x: Float, y: Float) {
                    audio.playSfx("blip", 0.7f)
                    onTap()
                }
            })
            return row
        }

        val cols = Table()
        val col1 = Table().apply { top().defaults().width(185f).padBottom(6f) }
        col1.add(Label("TÚ", skin, "tiny").apply { color = UiTheme.textMuted }).left().padBottom(6f).row()
        col1.add(menuBtn("Equipo Pokémon", "P", onParty)).row()
        col1.add(menuBtn("Mochila", "B", onBag)).row()
        col1.add(menuBtn("Tarjeta Entrenador", "C", onProfile)).row()
        col1.add(menuBtn("Pokédex", "N", onPokedex)).row()
        col1.add(menuBtn("Personalizar Avatar", "", onAvatar)).row()

        val col2 = Table().apply { top().defaults().width(185f).padBottom(6f) }
        col2.add(Label("EXPLORACIÓN", skin, "tiny").apply { color = UiTheme.textMuted }).left().padBottom(6f).row()
        col2.add(menuBtn("PokéNav / Vuelo", "M", onPokenav)).row()
        col2.add(menuBtn("PC de Almacenam.", "", onPc)).row()
        col2.add(menuBtn("Jugadores / PvP", "U", onPlayers)).row()

        val col3 = Table().apply { top().defaults().width(185f).padBottom(6f) }
        col3.add(Label("SISTEMA", skin, "tiny").apply { color = UiTheme.textMuted }).left().padBottom(6f).row()
        col3.add(menuBtn("Ajustes", "", onSettings)).row()
        col3.add(menuBtn("Desatascar (Centro)", "", onUnstuck)).row()
        val logoutBtn = TextButton("Cerrar sesión / Salas", skin, "danger")
        logoutBtn.addListener(ModalChrome.click(onLogout))
        col3.add(logoutBtn).width(185f).height(34f).padTop(16f).row()

        cols.add(col1).top().padRight(14f)
        cols.add(col2).top().padRight(14f)
        cols.add(col3).top()
        hub.add(cols)
        overlay.add(hub).center()
        return overlay
    }

    fun build(
        skin: Skin,
        state: GameState,
        audio: AudioManager,
        onUnstuck: () -> Unit = {},
        onOpenBattleConfig: (() -> Unit)? = null,
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        val (root, win) = ModalChrome.slateWindow(uiSkin, "Ajustes", "settings", onClose)
        var activeTab = "interface"
        val rail = Table().apply { top().left() }
        val contentHolder = Table().apply { top().left() }

        fun save() = ClientPrefs.saveFrom(state, audio)

        fun settingRow(title: String, control: Actor): Table {
            val r = Table()
            val lblBox = Table().apply {
                background = uiSkin.getDrawable("steel-header")
                pad(6f, 12f, 6f, 12f)
                add(Label(title, uiSkin, "small").apply { color = Color.WHITE }).left().expandX()
            }
            r.add(lblBox).width(210f).height(34f).padRight(10f)
            r.add(control).width(275f).height(34f).left()
            return r
        }

        fun toggleControl(current: () -> Boolean, setter: (Boolean) -> Unit): TextButton {
            val btn = TextButton(if (current()) "Activado" else "Desactivado", skin, if (current()) "primary" else "default")
            btn.addListener(ModalChrome.click {
                val next = !current()
                setter(next)
                save()
                btn.setText(if (next) "Activado" else "Desactivado")
                btn.style = skin.get(if (next) "primary" else "default", TextButton.TextButtonStyle::class.java)
                audio.playSfx("blip", 0.7f)
            })
            return btn
        }

        fun choiceControl(options: List<Pair<String, String>>, current: () -> String, setter: (String) -> Unit): Table {
            val row = Table()
            val btns = mutableListOf<Pair<String, TextButton>>()
            val w = (275f - (options.size - 1) * 5f) / options.size
            options.forEach { (key, lbl) ->
                val b = TextButton(lbl, skin, if (current() == key) "primary" else "default")
                btns.add(key to b)
                b.addListener(ModalChrome.click {
                    setter(key)
                    save()
                    btns.forEach { (k, tb) ->
                        tb.style = skin.get(if (k == key) "primary" else "default", TextButton.TextButtonStyle::class.java)
                    }
                    audio.playSfx("blip", 0.7f)
                })
                row.add(b).width(w).height(34f).padRight(5f)
            }
            return row
        }

        fun percentControl(steps: List<Float>, current: () -> Float, setter: (Float) -> Unit): Table {
            val row = Table()
            val btns = mutableListOf<Pair<Float, TextButton>>()
            val w = (275f - (steps.size - 1) * 4f) / steps.size
            steps.forEach { v ->
                val b = TextButton("${(v * 100).toInt()}%", skin, if (abs(current() - v) < 0.11f) "primary" else "default")
                btns.add(v to b)
                b.addListener(ModalChrome.click {
                    setter(v)
                    save()
                    btns.forEach { (bv, tb) ->
                        tb.style = skin.get(if (abs(bv - v) < 0.01f) "primary" else "default", TextButton.TextButtonStyle::class.java)
                    }
                    audio.playSfx("blip", 0.7f)
                })
                row.add(b).width(w).height(34f).padRight(4f)
            }
            return row
        }

        fun renderTab() {
            contentHolder.clear()
            val col = Table().apply { top().left().defaults().left().padBottom(8f) }
            when (activeTab) {
                "interface" -> {
                    col.add(settingRow("Opacidad HUD en reposo", percentControl(listOf(0.25f, 0.42f, 0.65f, 0.85f, 1.0f), { state.hudRestOpacity }) { state.hudRestOpacity = it })).row()
                    col.add(settingRow("Mostrar nombres en mapa", toggleControl({ state.showNames }) { state.showNames = it })).row()
                    col.add(settingRow("Mostrar tu propio nombre", toggleControl({ state.showOwnName }) { state.showOwnName = it })).row()
                    val fsBtn = TextButton(if (Gdx.graphics.isFullscreen) "Modo Ventana" else "Pantalla Completa", skin, "accent")
                    fsBtn.addListener(ModalChrome.click {
                        if (Gdx.graphics.isFullscreen) Gdx.graphics.setWindowedMode(1280, 720)
                        else Gdx.graphics.setFullscreenMode(Gdx.graphics.displayMode)
                        fsBtn.setText(if (Gdx.graphics.isFullscreen) "Modo Ventana" else "Pantalla Completa")
                    })
                    col.add(settingRow("Modo de Pantalla", fsBtn)).row()
                }
                "gameplay" -> {
                    col.add(settingRow("Velocidad de Texto", choiceControl(listOf("medium" to "Media", "fast" to "Rápida", "instant" to "Inst."), { state.textSpeed }) { state.textSpeed = it })).row()
                    col.add(settingRow("Alternar Correr (Shift)", toggleControl({ state.toggleRun }) { state.toggleRun = it })).row()
                    col.add(settingRow("Pokémon Seguidor", toggleControl({ state.showFollower }) { state.showFollower = it })).row()
                }
                "battle" -> {
                    col.add(settingRow("Ritmo de Combate", choiceControl(listOf("classic" to "Clásico", "agile" to "Ágil"), { state.battleAnimSpeed }) { state.battleAnimSpeed = it })).row()
                    col.add(settingRow("Mostrar mapa en combate", toggleControl({ state.showOverworldInBattle }) { state.showOverworldInBattle = it })).row()
                    if (onOpenBattleConfig != null) {
                        val customizeBtn = TextButton("Estilos, Sprites y Atajos...", skin, "accent")
                        customizeBtn.addListener(ModalChrome.click {
                            audio.playSfx("blip", 0.7f)
                            onOpenBattleConfig()
                        })
                        col.add(settingRow("Personalizar Interfaz", customizeBtn)).row()
                    }
                }
                "sound" -> {
                    col.add(settingRow("Volumen Música", percentControl(listOf(0f, 0.25f, 0.50f, 0.75f, 1f), { audio.musicVolume }) { audio.musicVolume = it })).row()
                    col.add(settingRow("Volumen SFX / Gritos", percentControl(listOf(0f, 0.25f, 0.50f, 0.75f, 1f), { audio.sfxVolume }) { audio.sfxVolume = it })).row()
                    col.add(settingRow("Silenciar Todo", toggleControl({ audio.muted }) { audio.muted = it })).row()
                }
                "social" -> {
                    col.add(settingRow("Auto-rechazar PvP", toggleControl({ state.autoDeclinePvp }) { state.autoDeclinePvp = it })).row()
                    col.add(settingRow("Auto-rechazar Interc.", toggleControl({ state.autoDeclineTrade }) { state.autoDeclineTrade = it })).row()
                }
                "utilities" -> {
                    val unstuckBtn = TextButton("Volver al Centro Pokémon", skin, "warning")
                    unstuckBtn.addListener(ModalChrome.click {
                        audio.playSfx("blip")
                        onUnstuck()
                        onClose()
                    })
                    col.add(settingRow("Desatascar (Unstuck)", unstuckBtn)).row()
                    col.add(
                        Label(
                            "Atajos: WASD Mover · Shift Correr · E Hablar/Surf · 1-5 Hotbar · M Vuelo · F Pescar · V Bici · P Equipo · B Mochila · N Pokédex · C Tarjeta · T Chat · Esc Menú",
                            skin,
                            "tiny",
                        ).apply {
                            color = UiTheme.textMuted
                            setWrap(true)
                        },
                    ).width(495f).padTop(10f)
                }
            }
            contentHolder.add(col).top().left()
        }

        val tabs = listOf("interface" to "Interfaz", "gameplay" to "Jugabilidad", "battle" to "Combate", "sound" to "Sonido", "social" to "Social", "utilities" to "Utilidades")
        fun rebuildRail() {
            rail.clear()
            tabs.forEach { (key, lbl) ->
                val isAct = key == activeTab
                val row = Table().apply {
                    touchable = Touchable.enabled
                    pad(6f, 0f, 6f, 8f)
                }
                val bar = Table().apply { background = UiTheme.solidDrawable(if (isAct) Color.WHITE else Color(0f, 0f, 0f, 0f)) }
                row.add(bar).width(3f).height(22f).padRight(10f)
                row.add(Label(lbl, skin, if (isAct) "medium" else "small").apply {
                    color = if (isAct) Color.WHITE else UiTheme.textMuted
                }).left().expandX()
                row.addListener(object : ClickListener() {
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        audio.playSfx("blip", 0.6f)
                        activeTab = key
                        rebuildRail()
                        renderTab()
                    }
                })
                rail.add(row).width(126f).left().padBottom(4f).row()
            }
        }

        val body = Table()
        body.add(rail).width(132f).top().padRight(14f)
        body.add(Table().apply { background = uiSkin.getDrawable("divider") }).width(1f).height(270f).padRight(14f)
        body.add(contentHolder).size(505f, 270f).top().left()
        win.add(body)

        rebuildRail()
        renderTab()
        return root
    }
}
