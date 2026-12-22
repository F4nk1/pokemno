package com.pokemno.client.feature.party

import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.pokemno.client.domain.GameState
import com.pokemno.client.feature.world.MapPack
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme

/** PokéNav Hoenn map and Fly destination selector modal. */
object PokenavModal {
    fun build(
        skin: Skin,
        state: GameState,
        maps: MapPack,
        onFly: (String) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        val (root, win) = ModalChrome.slateWindow(uiSkin, "PokéNav · Mapa de Hoenn (${state.badges.size}/8 Medallas)", "map", onClose)

        val phase = when (state.dayPhase) {
            "night" -> "Noche"
            "dusk" -> "Atardecer"
            else -> "Día"
        }
        win.add(Label("Ubicación actual: ${state.mapName}  ·  Hora: $phase", uiSkin, "muted")).left().padBottom(10f).row()

        val flyCities = maps.metas.values.filter { it.flySpot != null }.sortedBy { it.name }
        val list = Table().apply { top().left() }
        flyCities.forEach { meta ->
            val visited = meta.mapId == "MAP_LITTLEROOT_TOWN" || state.visitedMaps.contains(meta.mapId)
            val isHere = meta.mapId == state.mapId
            val row = Table().apply {
                background = uiSkin.getDrawable(if (isHere) "card-accent" else "slate-slot")
                pad(8f, 14f, 8f, 14f)
            }
            val info = Table()
            info.add(Label(meta.name, uiSkin, "medium")).left().row()
            val sub = when {
                isHere -> "Estás aquí"
                visited -> "Visitada · Disponible para Vuelo"
                else -> "Sin visitar"
            }
            info.add(Label(sub, uiSkin, "tiny").apply {
                color = if (isHere) UiTheme.accentHover else if (visited) UiTheme.blue else UiTheme.textMuted
            }).left()
            row.add(info).expandX().left()

            val flyBtn = TextButton("Volar", uiSkin, if (visited && !isHere) "primary" else "ghost").apply {
                isDisabled = !visited || isHere
            }
            flyBtn.addListener(ModalChrome.click {
                onFly(meta.mapId)
                onClose()
            })
            row.add(flyBtn).width(84f).height(30f)
            list.add(row).expandX().fillX().padBottom(6f).row()
        }
        win.add(ScrollPane(list, uiSkin).apply { setScrollingDisabled(true, false) }).size(520f, 350f)
        return root
    }
}
