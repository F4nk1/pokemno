package com.pokemno.client.ui

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.pokemno.client.PokemnoGame
import com.pokemno.client.state.ClientPrefs
import kotlin.math.abs

/** Escape Command Hub, PokéNav Fly Map, and Tabbed Settings modals. */
object SystemModals {
    fun buildEscapeMenuModal(
        game: PokemnoGame,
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
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.60f))
        }
        val hub = Table().apply {
            background = game.skin.getDrawable("popover-bg")
            pad(20f, 24f, 20f, 24f)
        }
        val top = Table()
        val locCol = Table()
        locCol.add(Label(game.state.mapName.ifBlank { game.state.mapId }, game.skin, "subtitle")).left().row()
        val phaseTxt = when (game.state.dayPhase) {
            "night" -> "Noche"
            "dusk" -> "Atardecer"
            else -> "Día"
        }
        locCol.add(Label("$phaseTxt  ·  ${game.state.onlineCount} en línea  ·  ${game.state.badges.size}/8 Medallas", game.skin, "tiny").apply {
            color = UiTheme.textMuted
        }).left()
        top.add(locCol).expandX().left()
        top.add(Label("$${game.state.money}", game.skin, "subtitle").apply { color = UiTheme.gold }).padRight(16f)
        val retBtn = TextButton("Volver [Esc]", game.skin, "default")
        retBtn.addListener(ModalChrome.click(onClose))
        top.add(retBtn).width(120f).height(34f)
        hub.add(top).expandX().fillX().padBottom(14f).row()
        hub.add(Table().apply { background = game.skin.getDrawable("divider") }).expandX().fillX().height(1f).padBottom(14f).row()

        fun menuBtn(label: String, keycap: String, onTap: () -> Unit): Table {
            val row = Table().apply {
                background = game.skin.getDrawable("hud-slot")
                pad(8f, 12f, 8f, 12f)
                touchable = Touchable.enabled
            }
            row.add(Label(label, game.skin, "small")).expandX().left()
            if (keycap.isNotBlank()) {
                val cap = Table().apply {
                    background = game.skin.getDrawable("keycap")
                    pad(1f, 6f, 1f, 6f)
                    add(Label(keycap, game.skin, "tiny").apply { color = Color.WHITE })
                }
                row.add(cap).right()
            }
            row.addListener(object : ClickListener() {
                override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    row.background = game.skin.getDrawable("hud-slot-hover")
                }
                override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    row.background = game.skin.getDrawable("hud-slot")
                }
                override fun clicked(event: InputEvent?, x: Float, y: Float) {
                    game.audio.playSfx("blip", 0.7f)
                    onTap()
                }
            })
            return row
        }

        val cols = Table()
        val col1 = Table().apply { top().defaults().width(185f).padBottom(6f) }
        col1.add(Label("TÚ", game.skin, "tiny").apply { color = UiTheme.textMuted }).left().padBottom(6f).row()
        col1.add(menuBtn("Equipo Pokémon", "P", onParty)).row()
        col1.add(menuBtn("Mochila", "B", onBag)).row()
        col1.add(menuBtn("Tarjeta Entrenador", "C", onProfile)).row()
        col1.add(menuBtn("Pokédex", "N", onPokedex)).row()
        col1.add(menuBtn("Personalizar Avatar", "", onAvatar)).row()

        val col2 = Table().apply { top().defaults().width(185f).padBottom(6f) }
        col2.add(Label("EXPLORACIÓN", game.skin, "tiny").apply { color = UiTheme.textMuted }).left().padBottom(6f).row()
        col2.add(menuBtn("PokéNav / Vuelo", "M", onPokenav)).row()
        col2.add(menuBtn("PC de Almacenam.", "", onPc)).row()
        col2.add(menuBtn("Jugadores / PvP", "U", onPlayers)).row()

        val col3 = Table().apply { top().defaults().width(185f).padBottom(6f) }
        col3.add(Label("SISTEMA", game.skin, "tiny").apply { color = UiTheme.textMuted }).left().padBottom(6f).row()
        col3.add(menuBtn("Ajustes", "", onSettings)).row()
        col3.add(menuBtn("Desatascar (Centro)", "", onUnstuck)).row()
        val logoutBtn = TextButton("Cerrar sesión / Salas", game.skin, "danger")
        logoutBtn.addListener(ModalChrome.click(onLogout))
        col3.add(logoutBtn).width(185f).height(34f).padTop(16f).row()

        cols.add(col1).top().padRight(14f)
        cols.add(col2).top().padRight(14f)
        cols.add(col3).top()
        hub.add(cols)
        overlay.add(hub).center()
        return overlay
    }

    fun buildPokenavModal(game: PokemnoGame, onFly: (String) -> Unit, onClose: () -> Unit): Table {
        val (root, win) = ModalChrome.slateWindow(game.skin, "PokéNav · Mapa de Hoenn (${game.state.badges.size}/8 Medallas)", "map", onClose)

        val currentLabel = Label(
            "Ubicación actual: ${game.state.mapName}  ·  Hora: ${
                when (game.state.dayPhase) {
                    "night" -> "Noche"
                    "dusk" -> "Atardecer"
                    else -> "Día"
                }
            }",
            game.skin,
            "muted",
        )
        win.add(currentLabel).left().padBottom(10f).row()

        val flyCities = game.maps.metas.values.filter { it.flySpot != null }.sortedBy { it.name }
        val list = Table().apply { top().left() }
        flyCities.forEach { meta ->
            val visited = meta.mapId == "MAP_LITTLEROOT_TOWN" || game.state.visitedMaps.contains(meta.mapId)
            val isHere = meta.mapId == game.state.mapId
            val row = Table().apply {
                background = game.skin.getDrawable(if (isHere) "card-accent" else "slate-slot")
                pad(8f, 14f, 8f, 14f)
            }
            val info = Table()
            info.add(Label(meta.name, game.skin, "medium")).left().row()
            val sub = when {
                isHere -> "Estás aquí"
                visited -> "Visitada · Disponible para Vuelo"
                else -> "Sin visitar"
            }
            info.add(Label(sub, game.skin, "tiny").apply {
                color = if (isHere) UiTheme.accentHover else if (visited) UiTheme.blue else UiTheme.textMuted
            }).left()
            row.add(info).expandX().left()

            val flyBtn = TextButton("Volar", game.skin, if (visited && !isHere) "primary" else "ghost").apply {
                isDisabled = !visited || isHere
            }
            flyBtn.addListener(ModalChrome.click {
                onFly(meta.mapId)
                onClose()
            })
            row.add(flyBtn).width(84f).height(30f)
            list.add(row).expandX().fillX().padBottom(6f).row()
        }
        win.add(ScrollPane(list, game.skin).apply { setScrollingDisabled(true, false) }).size(520f, 350f)
        return root
    }

    fun buildSettingsModal(game: PokemnoGame, onUnstuck: () -> Unit = {}, onClose: () -> Unit): Table {
        val (root, win) = ModalChrome.slateWindow(game.skin, "Ajustes", "settings", onClose)
        var activeTab = "interface"
        val rail = Table().apply { top().left() }
        val contentHolder = Table().apply { top().left() }

        fun save() = ClientPrefs.saveFrom(game.state, game.audio)

        fun settingRow(title: String, control: Actor): Table {
            val r = Table()
            val lblBox = Table().apply {
                background = game.skin.getDrawable("steel-header")
                pad(6f, 12f, 6f, 12f)
                add(Label(title, game.skin, "small").apply { color = Color.WHITE }).left().expandX()
            }
            r.add(lblBox).width(210f).height(34f).padRight(10f)
            r.add(control).width(275f).height(34f).left()
            return r
        }

        fun toggleControl(current: () -> Boolean, setter: (Boolean) -> Unit): TextButton {
            val btn = TextButton(if (current()) "Activado" else "Desactivado", game.skin, if (current()) "primary" else "default")
            btn.addListener(ModalChrome.click {
                val next = !current()
                setter(next)
                save()
                btn.setText(if (next) "Activado" else "Desactivado")
                btn.style = game.skin.get(if (next) "primary" else "default", TextButton.TextButtonStyle::class.java)
                game.audio.playSfx("blip", 0.7f)
            })
            return btn
        }

        fun choiceControl(options: List<Pair<String, String>>, current: () -> String, setter: (String) -> Unit): Table {
            val row = Table()
            val btns = mutableListOf<Pair<String, TextButton>>()
            val w = (275f - (options.size - 1) * 5f) / options.size
            options.forEach { (key, lbl) ->
                val b = TextButton(lbl, game.skin, if (current() == key) "primary" else "default")
                btns.add(key to b)
                b.addListener(ModalChrome.click {
                    setter(key)
                    save()
                    btns.forEach { (k, tb) ->
                        tb.style = game.skin.get(if (k == key) "primary" else "default", TextButton.TextButtonStyle::class.java)
                    }
                    game.audio.playSfx("blip", 0.7f)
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
                val b = TextButton("${(v * 100).toInt()}%", game.skin, if (abs(current() - v) < 0.11f) "primary" else "default")
                btns.add(v to b)
                b.addListener(ModalChrome.click {
                    setter(v)
                    save()
                    btns.forEach { (bv, tb) ->
                        tb.style = game.skin.get(if (abs(bv - v) < 0.01f) "primary" else "default", TextButton.TextButtonStyle::class.java)
                    }
                    game.audio.playSfx("blip", 0.7f)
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
                    col.add(settingRow("Opacidad HUD en reposo", percentControl(listOf(0.25f, 0.42f, 0.65f, 0.85f, 1.0f), { game.state.hudRestOpacity }) { game.state.hudRestOpacity = it })).row()
                    col.add(settingRow("Mostrar nombres en mapa", toggleControl({ game.state.showNames }) { game.state.showNames = it })).row()
                    col.add(settingRow("Mostrar tu propio nombre", toggleControl({ game.state.showOwnName }) { game.state.showOwnName = it })).row()
                    if (!game.isMobile) {
                        val fsBtn = TextButton(if (Gdx.graphics.isFullscreen) "Modo Ventana" else "Pantalla Completa", game.skin, "accent")
                        fsBtn.addListener(ModalChrome.click {
                            if (Gdx.graphics.isFullscreen) Gdx.graphics.setWindowedMode(1280, 720)
                            else Gdx.graphics.setFullscreenMode(Gdx.graphics.displayMode)
                            fsBtn.setText(if (Gdx.graphics.isFullscreen) "Modo Ventana" else "Pantalla Completa")
                        })
                        col.add(settingRow("Modo de Pantalla", fsBtn)).row()
                    }
                }
                "gameplay" -> {
                    col.add(settingRow("Velocidad de Texto", choiceControl(listOf("medium" to "Media", "fast" to "Rápida", "instant" to "Inst."), { game.state.textSpeed }) { game.state.textSpeed = it })).row()
                    col.add(settingRow("Alternar Correr (Shift)", toggleControl({ game.state.toggleRun }) { game.state.toggleRun = it })).row()
                    col.add(settingRow("Pokémon Seguidor", toggleControl({ game.state.showFollower }) { game.state.showFollower = it })).row()
                }
                "battle" -> {
                    col.add(settingRow("Ritmo de Combate", choiceControl(listOf("classic" to "Clásico", "agile" to "Ágil"), { game.state.battleAnimSpeed }) { game.state.battleAnimSpeed = it })).row()
                    col.add(settingRow("Mostrar mapa en combate", toggleControl({ game.state.showOverworldInBattle }) { game.state.showOverworldInBattle = it })).row()
                }
                "sound" -> {
                    col.add(settingRow("Volumen Música", percentControl(listOf(0f, 0.25f, 0.50f, 0.75f, 1f), { game.audio.musicVolume }) { game.audio.musicVolume = it })).row()
                    col.add(settingRow("Volumen SFX / Gritos", percentControl(listOf(0f, 0.25f, 0.50f, 0.75f, 1f), { game.audio.sfxVolume }) { game.audio.sfxVolume = it })).row()
                    col.add(settingRow("Silenciar Todo", toggleControl({ game.audio.muted }) { game.audio.muted = it })).row()
                }
                "social" -> {
                    col.add(settingRow("Auto-rechazar PvP", toggleControl({ game.state.autoDeclinePvp }) { game.state.autoDeclinePvp = it })).row()
                    col.add(settingRow("Auto-rechazar Interc.", toggleControl({ game.state.autoDeclineTrade }) { game.state.autoDeclineTrade = it })).row()
                }
                "utilities" -> {
                    val unstuckBtn = TextButton("Volver al Centro Pokémon", game.skin, "warning")
                    unstuckBtn.addListener(ModalChrome.click {
                        game.audio.playSfx("blip")
                        onUnstuck()
                        onClose()
                    })
                    col.add(settingRow("Desatascar (Unstuck)", unstuckBtn)).row()
                    col.add(
                        Label(
                            "Atajos: WASD Mover · Shift Correr · E Hablar/Surf · 1-5 Hotbar · M Vuelo · F Pescar · V Bici · P Equipo · B Mochila · N Pokédex · C Tarjeta · T Chat · Esc Menú",
                            game.skin,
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
                row.add(Label(lbl, game.skin, if (isAct) "medium" else "small").apply {
                    color = if (isAct) Color.WHITE else UiTheme.textMuted
                }).left().expandX()
                row.addListener(object : ClickListener() {
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        game.audio.playSfx("blip", 0.6f)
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
        body.add(Table().apply { background = game.skin.getDrawable("divider") }).width(1f).height(270f).padRight(14f)
        body.add(contentHolder).size(505f, 270f).top().left()
        win.add(body)

        rebuildRail()
        renderTab()
        return root
    }
}
