package com.pokemno.client.feature.social

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.ui.TextField
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.app.AssetStore
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.NatureTable
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** PC storage box, graveyard, and party management modal with live inspector and IV coloring. */
object PcModal {
    fun build(
        skin: Skin,
        assets: AssetStore,
        audio: AudioManager,
        pc: Pokemno.PcState,
        onDeposit: (String) -> Unit,
        onWithdraw: (String) -> Unit,
        onRelease: (String) -> Unit = {},
        onSummary: (Pokemno.PokemonView) -> Unit = {},
        tooltips: FloatingTooltipOverlay? = null,
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        var searchQuery = ""
        val searchField = TextField("", uiSkin).apply { messageText = "Buscar en PC..." }
        val (overlay, body) = ModalChrome.slateWindow(
            skin,
            "PC de Almacenamiento",
            "heal",
            { tooltips?.hide(); onClose() },
            headerRight = Table().apply { add(searchField).width(175f).height(26f) },
        )

        var boxPage = 0
        var showGraveyard = false
        var inspected: Pokemno.PokemonView? = pc.boxesList.firstOrNull() ?: pc.partyList.firstOrNull()
        var inspectedLocation = if (pc.boxesCount > 0) "pc" else "party"

        val inspectorHolder = Table()
        val centerHolder = Table()
        val partyColHolder = Table()

        fun buildPcTooltip(mon: Pokemno.PokemonView): Table = FloatingTooltipOverlay.buildPaperCard(skin, 210f) { inner ->
            val gSym = if (mon.gender == "male") " ♂" else if (mon.gender == "female") " ♀" else ""
            inner.add(Label("Nv. ${mon.level} ${mon.nickname.ifBlank { mon.name }}$gSym", skin, "paper-bold")).row()
            inner.add(Label("Tipos: ${mon.typesList.joinToString(" / ")}", skin, "paper")).row()
            inner.add(Label("PS: ${mon.hp} / ${mon.maxHp}", skin, "paper")).row()
            inner.add(Label("Hab.: ${mon.abilityName.ifBlank { "—" }}", skin, "paper")).row()
            inner.add(Label("Nat.: ${NatureTable.lookup(mon.nature).displayName}", skin, "paper")).row()
            inner.add(Label("IVs: ${mon.ivHp}/${mon.ivAtk}/${mon.ivDef}/${mon.ivSpAtk}/${mon.ivSpDef}/${mon.ivSpd}", skin, "paper-muted")).padTop(2f).row()
            if (mon.movesCount > 0) {
                inner.add(FloatingTooltipOverlay.paperSeparator(skin, 195f)).padTop(4f).padBottom(4f).row()
                mon.movesList.forEach { mv -> inner.add(Label("· ${mv.name}", skin, "paper")).row() }
            }
        }

        fun renderInspector() {
            inspectorHolder.clear()
            val mon = inspected
            if (mon == null) {
                inspectorHolder.add(Label("Selecciona un Pokémon", skin, "muted")).center()
                return
            }
            val primaryColor = mon.typesList.firstOrNull()?.let { UiTheme.typeColor(it) } ?: UiTheme.steelHeader
            val spriteBox = Table().apply {
                background = UiTheme.roundedPanel(
                    Color(primaryColor.r * 0.22f, primaryColor.g * 0.22f, primaryColor.b * 0.22f, 0.92f),
                    Color(primaryColor.r, primaryColor.g, primaryColor.b, 0.45f),
                    8, 1,
                )
                pad(10f)
            }
            val typeRow = Table()
            mon.typesList.forEach { t ->
                UiTheme.typeBadgeTexture(t)?.let { tex ->
                    typeRow.add(Image(tex).apply { setScaling(Scaling.fit) }).size(46f, 18f).padLeft(3f)
                }
            }
            spriteBox.add(typeRow).right().expandX().row()
            assets.loadPokemonSprite(mon.speciesId, "front", mon.isShiny, mon.formId)?.let {
                spriteBox.add(Image(it).apply { setScaling(Scaling.fit) }).size(104f).pad(2f).row()
            }
            val gSym = if (mon.gender == "male") " ♂" else if (mon.gender == "female") " ♀" else ""
            spriteBox.add(Label("Nv. ${mon.level} ${mon.nickname.ifBlank { mon.name }}$gSym", skin, "medium").apply {
                color = if (mon.isShiny) UiTheme.gold else Color.WHITE
            }).center()
            inspectorHolder.add(spriteBox).width(228f).padBottom(8f).row()

            fun kv(label: String, value: Actor) {
                val r = Table()
                val k = Table().apply {
                    background = uiSkin.getDrawable("steel-header")
                    pad(2f, 6f, 2f, 6f)
                    add(Label(label, uiSkin, "tiny").apply { color = Color.WHITE }).left()
                }
                r.add(k).width(64f).padRight(6f)
                r.add(value).expandX().left()
                inspectorHolder.add(r).width(228f).padBottom(4f).row()
            }

            kv("Stats", Label("${mon.maxHp}/${mon.statAtk}/${mon.statDef}/${mon.statSpAtk}/${mon.statSpDef}/${mon.statSpd}", skin, "tiny"))
            val ivRow = Table()
            val ivs = listOf(mon.ivHp, mon.ivAtk, mon.ivDef, mon.ivSpAtk, mon.ivSpDef, mon.ivSpd)
            ivs.forEachIndexed { idx, v ->
                val c = when {
                    v >= 31 -> Color.valueOf("4ADE80")
                    v == 0 -> UiTheme.crimson
                    else -> UiTheme.textPrimary
                }
                ivRow.add(Label("$v", skin, "tiny").apply { color = c })
                if (idx < ivs.lastIndex) ivRow.add(Label("/", skin, "tiny").apply { color = UiTheme.textMuted })
            }
            kv("IVs", ivRow)
            kv("EVs", Label("${mon.evHp}/${mon.evAtk}/${mon.evDef}/${mon.evSpAtk}/${mon.evSpDef}/${mon.evSpd}", skin, "tiny").apply { color = UiTheme.textMuted })
            kv("Nat.", Label(NatureTable.lookup(mon.nature).displayName, skin, "tiny"))
            kv("Hab.", Label(mon.abilityName.ifBlank { "—" }, skin, "tiny"))
            kv("Obj.", Label(mon.heldItemName.ifBlank { "Ninguno" }, skin, "tiny").apply {
                color = if (mon.heldItemName.isNotBlank()) UiTheme.gold else UiTheme.textMuted
            })

            val btns = Table().apply { padTop(6f) }
            when (inspectedLocation) {
                "pc" -> {
                    val wd = TextButton("Sacar", skin, "primary").apply { isDisabled = pc.partyCount >= 6 }
                    wd.addListener(ModalChrome.click { tooltips?.hide(); onWithdraw(mon.id) })
                    val info = TextButton("Ficha", skin, "default")
                    info.addListener(ModalChrome.click { tooltips?.hide(); onSummary(mon) })
                    val rel = TextButton("Lib.", skin, "danger")
                    rel.addListener(ModalChrome.click { tooltips?.hide(); onRelease(mon.id) })
                    btns.add(wd).width(78f).height(28f).padRight(4f)
                    btns.add(info).width(70f).height(28f).padRight(4f)
                    btns.add(rel).width(60f).height(28f)
                }
                "party" -> {
                    val dep = TextButton("Guardar en PC", skin, "accent").apply { isDisabled = pc.partyCount <= 1 }
                    dep.addListener(ModalChrome.click { tooltips?.hide(); onDeposit(mon.id) })
                    val info = TextButton("Ficha", skin, "default")
                    info.addListener(ModalChrome.click { tooltips?.hide(); onSummary(mon) })
                    btns.add(dep).width(142f).height(28f).padRight(6f)
                    btns.add(info).width(72f).height(28f)
                }
                "graveyard" -> {
                    btns.add(Label("Caído en combate (R.I.P.)", skin, "tiny").apply { color = UiTheme.crimson })
                }
            }
            inspectorHolder.add(btns).width(228f)
        }

        fun makeMonTile(mon: Pokemno.PokemonView, loc: String): Table {
            val tile = Table().apply {
                background = uiSkin.getDrawable(if (inspected?.id == mon.id) "slate-slot-hover" else if (loc == "graveyard") "card-crimson" else "slate-slot")
                pad(4f)
                touchable = Touchable.enabled
            }
            assets.loadPokemonSprite(mon.speciesId, "icon", mon.isShiny, mon.formId)?.let {
                tile.add(Image(it).apply { setScaling(Scaling.fit) }).size(36f).colspan(2).row()
            }
            val gSym = if (mon.gender == "male") "♂" else if (mon.gender == "female") "♀" else ""
            val gCol = if (mon.gender == "male") UiTheme.blue else Color.valueOf("F472B6")
            tile.add(Label(gSym, skin, "tiny").apply { color = gCol }).left().expandX()
            tile.add(Label("${mon.level}", skin, "tiny").apply { color = Color.WHITE }).right()
            tile.addListener(object : ClickListener() {
                override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        tile.background = skin.getDrawable("slate-slot-hover")
                        tooltips?.showAbove(tile, buildPcTooltip(mon))
                    }
                }
                override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(tile))) {
                        tile.background = skin.getDrawable(if (inspected?.id == mon.id) "slate-slot-hover" else if (loc == "graveyard") "card-crimson" else "slate-slot")
                        tooltips?.hideIfAnchor(tile)
                    }
                }
                override fun clicked(event: InputEvent?, x: Float, y: Float) {
                    audio.playSfx("blip", 0.55f)
                    inspected = mon
                    inspectedLocation = loc
                    renderInspector()
                }
            })
            return tile
        }

        fun renderCenter() {
            centerHolder.clear()
            val q = searchQuery.trim().lowercase()
            val tabs = Table().apply { left().padBottom(8f) }
            val totalPages = ((pc.boxesCount - 1).coerceAtLeast(0) / 24) + 1
            for (p in 0 until totalPages.coerceAtLeast(2)) {
                val b = TextButton("C${p + 1}", skin, if (!showGraveyard && boxPage == p) "accent" else "default")
                b.addListener(ModalChrome.click { showGraveyard = false; boxPage = p; renderCenter() })
                tabs.add(b).width(44f).height(26f).padRight(5f)
            }
            val gBtn = TextButton("Cementerio (${pc.graveyardCount})", skin, if (showGraveyard) "danger" else "default")
            gBtn.addListener(ModalChrome.click { showGraveyard = true; renderCenter() })
            tabs.add(gBtn).height(26f)
            centerHolder.add(tabs).left().row()

            val grid = Table().apply { top().left() }
            val sourceList = if (showGraveyard) {
                pc.graveyardList.filter { q.isEmpty() || it.name.lowercase().contains(q) || it.nickname.lowercase().contains(q) }
            } else {
                val filtered = pc.boxesList.filter { q.isEmpty() || it.name.lowercase().contains(q) || it.nickname.lowercase().contains(q) }
                if (q.isNotEmpty()) filtered.take(24) else filtered.drop(boxPage * 24).take(24)
            }
            if (sourceList.isEmpty()) {
                grid.add(Label(if (showGraveyard) "Sin caídos en el cementerio." else "Caja vacía.", skin, "muted")).pad(20f)
            } else {
                val loc = if (showGraveyard) "graveyard" else "pc"
                sourceList.forEachIndexed { idx, mon ->
                    grid.add(makeMonTile(mon, loc)).size(62f, 60f).padRight(5f).padBottom(5f)
                    if ((idx + 1) % 6 == 0) grid.row()
                }
            }
            centerHolder.add(ScrollPane(grid, skin).apply { setScrollingDisabled(true, false) }).size(406f, 310f)
        }

        fun renderPartyCol() {
            partyColHolder.clear()
            partyColHolder.add(Label("Equipo (${pc.partyCount}/6)", skin, "tiny").apply { color = UiTheme.textMuted }).center().padBottom(6f).row()
            pc.partyList.forEach { mon ->
                partyColHolder.add(makeMonTile(mon, "party")).size(64f, 52f).padBottom(5f).row()
            }
        }

        searchField.setTextFieldListener { tf, _ ->
            searchQuery = tf.text
            renderCenter()
        }

        body.pad(12f, 14f, 14f, 14f)
        body.add(inspectorHolder).width(232f).top().padRight(14f)
        body.add(centerHolder).top().padRight(12f)
        body.add(partyColHolder).width(70f).top()

        renderInspector()
        renderCenter()
        renderPartyCol()
        return overlay
    }
}
