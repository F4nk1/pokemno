package com.pokemno.client.feature.party

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Group
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.domain.GameState
import com.pokemno.client.feature.world.MapMeta
import com.pokemno.client.feature.world.MapPack
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme

/** PokéNav interactive Hoenn Region Map and Fly destination selector modal. */
object PokenavModal {
    private const val GRID_W = 28
    private const val GRID_H = 15
    private const val CELL_PX = 16f

    fun build(
        skin: Skin,
        state: GameState,
        maps: MapPack,
        tooltips: FloatingTooltipOverlay? = null,
        onFly: (String) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        val (root, win) = ModalChrome.slateWindow(
            uiSkin,
            "PokéNav · Mapa de Hoenn (${state.badges.size}/8 Medallas)",
            "map",
            { tooltips?.hide(); onClose() },
        )

        val phase = when (state.dayPhase) {
            "night" -> "Noche"
            "dusk" -> "Atardecer"
            else -> "Día"
        }
        win.add(Label("Ubicación actual: ${state.mapName}  ·  Hora: $phase", uiSkin, "muted")).left().padBottom(10f).row()

        val flyCities = maps.metas.values.filter { it.flySpot != null }.sortedBy { it.name }
        val hoennTex = UiTheme.hoennRegionMap()
        if (hoennTex == null || flyCities.none { it.regionMapX >= 0 && it.regionMapY >= 0 }) {
            // Fallback compact list when region map asset is not generated yet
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
                    color = if (isHere) UiTheme.accentHover else if (visited) UiTheme.accent else UiTheme.textMuted
                }).left()
                row.add(info).expandX().left()

                val flyBtn = TextButton("Volar", uiSkin, if (visited && !isHere) "primary" else "ghost").apply {
                    isDisabled = !visited || isHere
                }
                flyBtn.addListener(ModalChrome.click {
                    tooltips?.hide()
                    onFly(meta.mapId)
                    onClose()
                })
                row.add(flyBtn).width(84f).height(30f)
                list.add(row).expandX().fillX().padBottom(6f).row()
            }
            win.add(ModalChrome.scrollable(list, uiSkin)).size(520f, 350f)
            return root
        }

        val curMeta = maps.metas[state.mapId]
        var selectedCity: MapMeta? = flyCities.firstOrNull { it.mapId == state.mapId }
            ?: flyCities.firstOrNull { it.mapId == "MAP_LITTLEROOT_TOWN" || state.visitedMaps.contains(it.mapId) }
            ?: flyCities.firstOrNull()

        val mapW = GRID_W * CELL_PX
        val mapH = GRID_H * CELL_PX
        val mapGroup = Group().apply { setSize(mapW, mapH) }
        val mapImg = Image(hoennTex).apply {
            setScaling(Scaling.stretch)
            setBounds(0f, 0f, mapW, mapH)
        }
        mapGroup.addActor(mapImg)

        val pinHereDrawable = UiTheme.roundedPanel(UiTheme.accentHover, Color.WHITE, 3, 2)
        val pinSelectedDrawable = UiTheme.roundedPanel(UiTheme.accent, Color.WHITE, 3, 2)
        val pinVisitedDrawable = UiTheme.roundedPanel(UiTheme.steelHeader, UiTheme.accentHover, 3, 1)
        val pinUnvisitedDrawable = UiTheme.roundedPanel(Color(0.24f, 0.27f, 0.30f, 0.90f), Color(0.45f, 0.49f, 0.53f, 0.85f), 3, 1)
        val playerDotDrawable = UiTheme.roundedPanel(Color.WHITE, UiTheme.steelHeader, 4, 2)

        val detailCard = Table().apply {
            background = uiSkin.getDrawable("slate-slot")
            pad(10f, 12f, 10f, 12f)
            top().left()
        }
        val pinViews = mutableListOf<Pair<MapMeta, Table>>()

        fun isVisited(meta: MapMeta): Boolean = meta.mapId == "MAP_LITTLEROOT_TOWN" || state.visitedMaps.contains(meta.mapId)
        fun isCurrentCity(meta: MapMeta): Boolean = meta.mapId == state.mapId

        fun refreshPins() {
            pinViews.forEach { (meta, dot) ->
                dot.background = when {
                    isCurrentCity(meta) -> pinHereDrawable
                    selectedCity?.mapId == meta.mapId -> pinSelectedDrawable
                    isVisited(meta) -> pinVisitedDrawable
                    else -> pinUnvisitedDrawable
                }
            }
        }

        fun refreshDetail() {
            detailCard.clear()
            val sel = selectedCity
            if (sel == null) {
                detailCard.add(Label("Selecciona una ciudad en el mapa.", uiSkin, "muted")).left()
                return
            }
            val visited = isVisited(sel)
            val isHere = isCurrentCity(sel)
            detailCard.add(Label("DESTINO SELECCIONADO", uiSkin, "tiny").apply { color = UiTheme.textMuted }).left().padBottom(3f).row()
            detailCard.add(Label(sel.name, uiSkin, "medium").apply { color = UiTheme.textPrimary }).left().padBottom(3f).row()
            val statusTxt = when {
                isHere -> "Estás aquí"
                visited -> "Visitada · Disponible para Vuelo"
                else -> "Sin visitar"
            }
            detailCard.add(Label(statusTxt, uiSkin, "tiny").apply {
                color = when {
                    isHere -> UiTheme.accentHover
                    visited -> UiTheme.textSecondary
                    else -> UiTheme.textMuted
                }
            }).left().padBottom(10f).row()

            val canFly = visited && !isHere
            val flyBtn = TextButton("Volar", uiSkin, if (canFly) "primary" else "ghost").apply {
                isDisabled = !canFly
            }
            flyBtn.addListener(ModalChrome.click {
                if (!canFly) return@click
                tooltips?.hide()
                onFly(sel.mapId)
                onClose()
            })
            detailCard.add(flyBtn).expandX().fillX().height(32f)
        }

        // Interactive city pins on the 28x15 Hoenn grid
        flyCities.filter { it.regionMapX in 0 until GRID_W && it.regionMapY in 0 until GRID_H }.forEach { meta ->
            val visited = isVisited(meta)
            val isHere = isCurrentCity(meta)
            val cx = (meta.regionMapX + 0.5f) * CELL_PX
            val cy = mapH - (meta.regionMapY + 0.5f) * CELL_PX
            val hitSize = 18f
            val dotSize = if (isHere) 12f else 10f
            val dot = Table().apply { touchable = Touchable.disabled }
            val pinHit = Table().apply {
                touchable = Touchable.enabled
                center()
                setBounds(cx - hitSize / 2f, cy - hitSize / 2f, hitSize, hitSize)
                add(dot).size(dotSize)
            }
            pinViews.add(meta to dot)
            val tipSub = when {
                isHere -> "Estás aquí"
                visited -> "Clic para seleccionar · Vuelo disponible"
                else -> "Sin visitar"
            }
            pinHit.addListener(object : ClickListener() {
                override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        if (visited || isHere) dot.background = pinSelectedDrawable
                        tooltips?.showAbove(pinHit, FloatingTooltipOverlay.buildDarkKeybindPill(uiSkin, meta.name, "", tipSub))
                    }
                }

                override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(pinHit))) {
                        refreshPins()
                        tooltips?.hideIfAnchor(pinHit)
                    }
                }

                override fun clicked(event: InputEvent?, x: Float, y: Float) {
                    if (!visited && !isHere) return
                    if (selectedCity?.mapId == meta.mapId && visited && !isHere) {
                        tooltips?.hide()
                        onFly(meta.mapId)
                        onClose()
                        return
                    }
                    selectedCity = meta
                    refreshPins()
                    refreshDetail()
                }
            })
            mapGroup.addActor(pinHit)
        }

        // Current location indicator when standing on a route/cave/interior not directly matching a fly city pin
        if (curMeta != null && curMeta.regionMapX in 0 until GRID_W && curMeta.regionMapY in 0 until GRID_H &&
            flyCities.none { it.mapId == state.mapId }
        ) {
            val px = (curMeta.regionMapX + 0.5f) * CELL_PX
            val py = mapH - (curMeta.regionMapY + 0.5f) * CELL_PX
            val marker = Table().apply {
                background = playerDotDrawable
                setBounds(px - 4f, py - 4f, 8f, 8f)
                touchable = Touchable.disabled
            }
            mapGroup.addActor(marker)
        }

        val mapFrame = Table().apply {
            background = uiSkin.getDrawable("slate-slot")
            pad(6f)
            add(mapGroup).size(mapW, mapH)
        }

        // Right column: selected city card + compact visited quick list
        val rightCol = Table().apply { top().left() }
        rightCol.add(detailCard).width(226f).padBottom(8f).row()

        val visitedList = Table().apply { top().left() }
        flyCities.filter { isVisited(it) }.forEach { meta ->
            val here = isCurrentCity(meta)
            val btn = TextButton(if (here) "• ${meta.name}" else meta.name, uiSkin, if (here) "accent" else "default")
            btn.addListener(ModalChrome.click {
                selectedCity = meta
                refreshPins()
                refreshDetail()
            })
            visitedList.add(btn).expandX().fillX().height(26f).padBottom(4f).row()
        }
        val listWrap = Table().apply {
            background = uiSkin.getDrawable("slate-slot")
            pad(6f)
            add(Label("CIUDADES VISITADAS", uiSkin, "tiny").apply { color = UiTheme.textMuted }).left().padBottom(4f).row()
            add(ModalChrome.scrollable(visitedList, uiSkin)).size(214f, 114f)
        }
        rightCol.add(listWrap).width(226f)

        val contentRow = Table()
        contentRow.add(mapFrame).top().padRight(12f)
        contentRow.add(rightCol).top()
        win.add(contentRow).row()

        val legend = Table().apply { left().padTop(8f) }
        fun legendChip(drawable: com.badlogic.gdx.scenes.scene2d.utils.Drawable, text: String) {
            legend.add(Table().apply { background = drawable }).size(10f).padRight(5f)
            legend.add(Label(text, uiSkin, "tiny").apply { color = UiTheme.textMuted }).padRight(14f)
        }
        legendChip(pinHereDrawable, "Actual")
        legendChip(pinVisitedDrawable, "Visitada")
        legendChip(pinUnvisitedDrawable, "Sin visitar")
        win.add(legend).left()

        refreshPins()
        refreshDetail()
        return root
    }
}
