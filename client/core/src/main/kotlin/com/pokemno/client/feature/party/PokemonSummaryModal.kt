package com.pokemno.client.feature.party

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.ui.TextField
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.app.AssetStore
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.NatureTable
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** Tabbed Pokémon summary modal (Info / Stats+IV+EV / Moves) and Move-Learn replacement dialog. */
object PokemonSummaryModal {
    fun build(
        skin: Skin,
        assets: AssetStore,
        audio: AudioManager,
        mon: Pokemno.PokemonView,
        onRename: (String) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.slateWindow(
            skin,
            "${mon.nickname.ifBlank { mon.name }}  ·  Nv. ${mon.level}",
            "party",
            onClose,
        )
        var activeTab = "info"
        val bodyHolder = Table()
        val tabsRow = Table().apply { left() }

        fun renderTab() {
            bodyHolder.clear()
            val cols = Table()
            val uiSkin = skin
            val leftCol = Table().apply {
                background = uiSkin.getDrawable(if (mon.isShiny) "card-gold" else "slate-slot")
                pad(14f)
            }
            assets.loadPokemonSprite(mon.speciesId, "front", mon.isShiny, mon.formId)?.let {
                leftCol.add(Image(it).apply { setScaling(Scaling.fit) }).size(136f).padBottom(8f).row()
            }
            val genderSym = when (mon.gender) {
                "male" -> " ♂"
                "female" -> " ♀"
                else -> ""
            }
            val shinyTag = if (mon.isShiny) " ★" else ""
            leftCol.add(Label("${mon.name}$genderSym$shinyTag", skin, "medium").apply {
                if (mon.isShiny) color = UiTheme.gold
            }).padBottom(6f).row()

            val typesRow = Table()
            mon.typesList.forEach { t ->
                UiTheme.typeBadgeTexture(t)?.let { tex ->
                    typesRow.add(Image(tex).apply { setScaling(Scaling.fit) }).size(52f, 22f).padRight(4f)
                }
            }
            leftCol.add(typesRow).padBottom(8f).row()
            val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
            leftCol.add(ModalChrome.statBar(hpRatio, UiTheme.hpColor(hpRatio), 140f, 8f)).padBottom(4f).row()
            leftCol.add(Label("PS ${mon.hp} / ${mon.maxHp}", skin, "tiny")).padBottom(6f).row()
            if (mon.expToNext > 0) {
                val expRatio = (mon.exp.toFloat() / mon.expToNext.toFloat()).coerceIn(0f, 1f)
                leftCol.add(ModalChrome.statBar(expRatio, UiTheme.blue, 140f, 4f)).padBottom(2f).row()
                leftCol.add(Label("EXP ${mon.exp} / ${mon.expToNext}", skin, "tiny").apply { color = UiTheme.textMuted })
            }

            val rightCol = Table().apply { top().left().defaults().left() }
            when (activeTab) {
                "stats" -> renderStatsTab(skin, mon, rightCol)
                "moves" -> renderMovesTab(skin, mon, rightCol)
                else -> renderInfoTab(skin, mon, rightCol, onRename, onClose)
            }
            cols.add(leftCol).top().padRight(18f)
            cols.add(rightCol).width(365f).top()
            bodyHolder.add(cols)
        }

        val tabBtns = mutableListOf<Pair<String, TextButton>>()
        for ((key, lbl) in listOf("info" to "Info", "stats" to "Stats / IV / EV", "moves" to "Movimientos")) {
            val b = TextButton(lbl, skin, if (key == activeTab) "accent" else "ghost")
            tabBtns.add(key to b)
            b.addListener(ModalChrome.click {
                activeTab = key
                tabBtns.forEach { (k, tb) ->
                    tb.style = skin.get(if (k == activeTab) "accent" else "ghost", TextButton.TextButtonStyle::class.java)
                }
                renderTab()
            })
            tabsRow.add(b).height(28f).padRight(8f)
        }
        win.add(tabsRow).expandX().left().padBottom(12f).row()
        win.add(bodyHolder).size(580f, 290f)
        renderTab()
        audio.playCry(mon.speciesId)
        return root
    }

    fun buildMoveLearnModal(skin: Skin, prompt: Pokemno.MoveLearnPrompt, onChoose: (Int) -> Unit): Table {
        val (root, win) = ModalChrome.overlayWindow(
            skin,
            "${prompt.pokemonName} quiere aprender ${prompt.moveName}",
            "sparkle",
            onClose = { onChoose(-1) },
        )
        val infoRow = Table().apply { padBottom(12f) }
        UiTheme.typeBadgeTexture(prompt.moveType)?.let {
            infoRow.add(Image(it).apply { setScaling(Scaling.fit) }).size(56f, 24f).padRight(8f)
        }
        val pwrTxt = if (prompt.power > 0) "Potencia ${prompt.power}" else "Estado"
        infoRow.add(Label("${prompt.moveName}  ·  $pwrTxt", skin, "medium"))
        win.add(infoRow).left().row()
        win.add(Label("Elige qué movimiento reemplazar:", skin, "muted")).left().padBottom(10f).row()

        prompt.currentMovesList.forEach { mv ->
            val btn = TextButton("${mv.name}  (${mv.moveType} · PP ${mv.pp}/${mv.maxPp})", skin, "default")
            btn.addListener(ModalChrome.click { onChoose(mv.slot) })
            win.add(btn).width(420f).height(38f).padBottom(6f).row()
        }
        val skip = TextButton("No aprender ${prompt.moveName}", skin, "ghost")
        skip.addListener(ModalChrome.click { onChoose(-1) })
        win.add(skip).width(260f).height(34f).padTop(8f)
        return root
    }

    private fun renderStatsTab(skin: Skin, mon: Pokemno.PokemonView, rightCol: Table) {
        val hdr = Table()
        hdr.add(Label("Stat", skin, "tiny")).width(68f).left()
        hdr.add(Label("Val", skin, "tiny")).width(40f).right()
        hdr.add(Label("Barra", skin, "tiny")).width(116f).center()
        hdr.add(Label("IV", skin, "tiny")).width(34f).right()
        hdr.add(Label("EV", skin, "tiny")).width(40f).right()
        rightCol.add(hdr).padBottom(6f).row()

        val rows = listOf(
            Triple("PS", mon.maxHp, Pair(mon.ivHp, mon.evHp)),
            Triple("Ataque", mon.statAtk, Pair(mon.ivAtk, mon.evAtk)),
            Triple("Defensa", mon.statDef, Pair(mon.ivDef, mon.evDef)),
            Triple("At. Esp", mon.statSpAtk, Pair(mon.ivSpAtk, mon.evSpAtk)),
            Triple("Def. Esp", mon.statSpDef, Pair(mon.ivSpDef, mon.evSpDef)),
            Triple("Veloc.", mon.statSpd, Pair(mon.ivSpd, mon.evSpd)),
        )
        rows.forEach { (lbl, value, ivev) ->
            val r = Table()
            r.add(Label(lbl, skin, "small")).width(68f).left()
            r.add(Label("$value", skin, "medium")).width(40f).right().padRight(8f)
            val barCol = when {
                value >= 160 -> UiTheme.accentHover
                value >= 100 -> UiTheme.blue
                else -> UiTheme.amber
            }
            r.add(ModalChrome.statBar(value / 260f, barCol, 108f, 7f)).padRight(8f)
            val ivCol = when {
                ivev.first >= 31 -> Color.valueOf("4ADE80")
                ivev.first == 0 -> UiTheme.crimson
                else -> UiTheme.textSecondary
            }
            r.add(Label("${ivev.first}", skin, "tiny").apply { color = ivCol }).width(34f).right()
            r.add(Label("${ivev.second}", skin, "tiny").apply { color = UiTheme.textMuted }).width(40f).right()
            rightCol.add(r).padBottom(6f).row()
        }
        val totalEv = mon.evHp + mon.evAtk + mon.evDef + mon.evSpAtk + mon.evSpDef + mon.evSpd
        rightCol.add(Label("EVs totales: $totalEv / 510  ·  Amistad: ${mon.friendship}/255", skin, "tiny").apply {
            color = UiTheme.textMuted
        }).padTop(6f)
    }

    private fun renderMovesTab(skin: Skin, mon: Pokemno.PokemonView, rightCol: Table) {
        val uiSkin = skin
        mon.movesList.forEach { mv ->
            val card = Table().apply {
                background = uiSkin.getDrawable("slate-slot")
                pad(8f, 10f, 8f, 10f)
            }
            val top = Table()
            UiTheme.typeBadgeTexture(mv.moveType)?.let { tex ->
                top.add(Image(tex).apply { setScaling(Scaling.fit) }).size(46f, 18f).padRight(6f)
            }
            top.add(Label(mv.name, skin, "medium")).expandX().left()
            val catLbl = when (mv.category) {
                "physical" -> "Físico"
                "special" -> "Especial"
                else -> "Estado"
            }
            val powStr = if (mv.power > 0) "Pot ${mv.power}" else catLbl
            val accStr = if (mv.accuracy > 0) "Prec ${mv.accuracy}%" else "—"
            top.add(Label("$powStr · $accStr · PP ${mv.pp}/${mv.maxPp}", skin, "tiny").apply { color = UiTheme.textMuted }).right()
            card.add(top).expandX().fillX().row()
            if (mv.description.isNotBlank()) {
                card.add(Label(mv.description, skin, "tiny").apply {
                    color = UiTheme.textSecondary
                    setWrap(true)
                }).width(330f).left().padTop(3f)
            }
            rightCol.add(card).width(355f).padBottom(6f).row()
        }
    }

    private fun renderInfoTab(
        skin: Skin,
        mon: Pokemno.PokemonView,
        rightCol: Table,
        onRename: (String) -> Unit,
        onClose: () -> Unit,
    ) {
        val natInfo = NatureTable.lookup(mon.nature)
        val natMod = if (natInfo.statUp.isNotBlank()) " (+${natInfo.statUp} / -${natInfo.statDown})" else " (Neutra)"
        rightCol.add(Label("Naturaleza: ${natInfo.displayName}$natMod", skin, "medium")).padBottom(6f).row()
        rightCol.add(Label("Habilidad: ${mon.abilityName.ifBlank { "—" }}", skin, "medium").apply { color = UiTheme.accentHover }).padBottom(2f).row()
        if (mon.abilityDescription.isNotBlank()) {
            rightCol.add(Label(mon.abilityDescription, skin, "tiny").apply {
                color = UiTheme.textMuted
                setWrap(true)
            }).width(340f).padBottom(8f).row()
        }
        rightCol.add(Label("Objeto equipado: ${mon.heldItemName.ifBlank { "Ninguno" }}", skin, "small")).padBottom(6f).row()
        rightCol.add(Label("Lugar de captura: ${mon.caughtMapName.ifBlank { "Hoenn" }}", skin, "small").apply { color = UiTheme.textSecondary }).padBottom(10f).row()

        val renRow = Table()
        val nickField = TextField(mon.nickname.ifBlank { mon.name }, skin).apply { maxLength = 16 }
        val renBtn = TextButton("Renombrar", skin, "primary")
        renBtn.addListener(ModalChrome.click {
            val nv = nickField.text.trim()
            if (nv.isNotEmpty()) {
                onRename(nv)
                onClose()
            }
        })
        renRow.add(nickField).width(190f).height(32f).padRight(8f)
        renRow.add(renBtn).width(104f).height(32f)
        rightCol.add(renRow)
    }
}
