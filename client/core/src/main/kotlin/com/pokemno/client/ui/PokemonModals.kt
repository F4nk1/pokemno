package com.pokemno.client.ui

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.ui.TextField
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.PokemnoGame
import pokemno.v1.Pokemno

/** Pokémon hover preview card and full tabbed Summary modal. */
object PokemonModals {
    fun buildPartyHoverCard(game: PokemnoGame, mon: Pokemno.PokemonView): Table {
        val card = Table().apply {
            background = game.skin.getDrawable("popover-bg")
            pad(12f, 14f, 10f, 14f)
            defaults().left()
        }
        val top = Table()
        game.loadPokemonSprite(mon.speciesId, "icon", mon.isShiny, mon.formId)?.let {
            val iconBg = Table().apply {
                background = game.skin.getDrawable("hud-slot")
                pad(3f)
                add(Image(it).apply { setScaling(Scaling.fit) }).size(34f)
            }
            top.add(iconBg).padRight(10f)
        }
        val nameCol = Table()
        val nameLine = Table()
        nameLine.add(Label(mon.nickname.ifBlank { mon.name }, game.skin, "medium").apply {
            color = if (mon.isShiny) UiTheme.gold else Color.WHITE
        }).left()
        if (mon.isShiny) nameLine.add(Label(" ★", game.skin, "tiny").apply { color = UiTheme.gold })
        nameCol.add(nameLine).left().row()
        nameCol.add(Label("Nv. ${mon.level}", game.skin, "tiny").apply { color = UiTheme.textMuted }).left()
        top.add(nameCol).expandX().left()
        card.add(top).width(248f).padBottom(8f).row()

        val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
        val hpRow = Table()
        hpRow.add(Label("PS", game.skin, "tiny").apply { color = UiTheme.textMuted }).width(28f).left()
        hpRow.add(ModalChrome.statBar(hpRatio, UiTheme.hpColor(hpRatio), 136f, 7f)).padRight(8f)
        hpRow.add(Label("${mon.hp} / ${mon.maxHp}", game.skin, "tiny").apply { color = Color.WHITE }).right().expandX()
        card.add(hpRow).width(248f).padBottom(4f).row()

        val expRatio = if (mon.expToNext > 0) (mon.exp.toFloat() / mon.expToNext.toFloat()).coerceIn(0f, 1f) else 0f
        val expRow = Table()
        expRow.add(Label("EXP", game.skin, "tiny").apply { color = UiTheme.textMuted }).width(28f).left()
        expRow.add(ModalChrome.statBar(expRatio, UiTheme.blue, 136f, 4f)).padRight(8f)
        expRow.add(Label("${(expRatio * 100).toInt()}%", game.skin, "tiny").apply { color = UiTheme.textSecondary }).right().expandX()
        card.add(expRow).width(248f).padBottom(8f).row()

        card.add(Table().apply { background = game.skin.getDrawable("divider") }).width(248f).height(1f).padBottom(6f).row()

        val mvHdr = Table()
        mvHdr.add(Label("MOVIMIENTOS", game.skin, "tiny").apply { color = UiTheme.textMuted }).left().expandX()
        mvHdr.add(Label("PP", game.skin, "tiny").apply { color = UiTheme.textMuted }).right()
        card.add(mvHdr).width(248f).padBottom(4f).row()

        mon.movesList.forEach { mv ->
            val mr = Table()
            UiTheme.typeBadgeTexture(mv.moveType)?.let { badge ->
                mr.add(Image(badge).apply { setScaling(Scaling.fit) }).size(42f, 16f).padRight(6f)
            }
            mr.add(Label(mv.name, game.skin, "small")).left().expandX()
            mr.add(Label("${mv.pp}/${mv.maxPp}", game.skin, "tiny").apply {
                color = if (mv.pp == 0) UiTheme.crimson else UiTheme.textSecondary
            }).right()
            card.add(mr).width(248f).padBottom(3f).row()
        }

        card.add(Table().apply { background = game.skin.getDrawable("divider") }).width(248f).height(1f).padTop(4f).padBottom(6f).row()

        val natInfo = NatureTableClient.lookup(mon.nature)
        val natRow = Table()
        natRow.add(Label("Nat. ", game.skin, "tiny").apply { color = UiTheme.textMuted })
        natRow.add(Label(natInfo.displayName, game.skin, "small")).expandX().left()
        if (natInfo.statUp.isNotBlank() && natInfo.statDown.isNotBlank()) {
            natRow.add(Label("+${natInfo.statUp}", game.skin, "tiny").apply { color = Color.valueOf("4ADE80") }).padRight(6f)
            natRow.add(Label("-${natInfo.statDown}", game.skin, "tiny").apply { color = UiTheme.crimson })
        }
        card.add(natRow).width(248f).padBottom(6f).row()

        val itemRow = Table()
        if (mon.heldItemId.isNotBlank()) {
            UiTheme.itemIcon(mon.heldItemId)?.let {
                itemRow.add(Image(it).apply { setScaling(Scaling.fit) }).size(22f).padRight(6f)
            }
            itemRow.add(Label(mon.heldItemName.ifBlank { mon.heldItemId }, game.skin, "small").apply { color = UiTheme.gold }).left()
        } else {
            itemRow.add(Label("Sin objeto equipado", game.skin, "tiny").apply { color = UiTheme.textMuted }).left()
        }
        card.add(itemRow).width(248f).padBottom(6f).row()
        card.add(Label("Clic: acciones · Clic der.: ficha", game.skin, "tiny").apply { color = UiTheme.textMuted }).left()
        return card
    }

    fun buildPokemonSummaryModal(
        game: PokemnoGame,
        mon: Pokemno.PokemonView,
        onRename: (String) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.slateWindow(
            game.skin,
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
            val leftCol = Table().apply {
                background = game.skin.getDrawable(if (mon.isShiny) "card-gold" else "slate-slot")
                pad(14f)
            }
            game.loadPokemonSprite(mon.speciesId, "front", mon.isShiny, mon.formId)?.let {
                leftCol.add(Image(it).apply { setScaling(Scaling.fit) }).size(136f).padBottom(8f).row()
            }
            val genderSym = when (mon.gender) {
                "male" -> " ♂"
                "female" -> " ♀"
                else -> ""
            }
            val shinyTag = if (mon.isShiny) " ★" else ""
            leftCol.add(Label("${mon.name}$genderSym$shinyTag", game.skin, "medium").apply {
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
            leftCol.add(Label("PS ${mon.hp} / ${mon.maxHp}", game.skin, "tiny")).padBottom(6f).row()
            if (mon.expToNext > 0) {
                val expRatio = (mon.exp.toFloat() / mon.expToNext.toFloat()).coerceIn(0f, 1f)
                leftCol.add(ModalChrome.statBar(expRatio, UiTheme.blue, 140f, 4f)).padBottom(2f).row()
                leftCol.add(Label("EXP ${mon.exp} / ${mon.expToNext}", game.skin, "tiny").apply { color = UiTheme.textMuted })
            }

            val rightCol = Table().apply { top().left().defaults().left() }
            when (activeTab) {
                "stats" -> renderStatsTab(game, mon, rightCol)
                "moves" -> renderMovesTab(game, mon, rightCol)
                else -> renderInfoTab(game, mon, rightCol, onRename, onClose)
            }
            cols.add(leftCol).top().padRight(18f)
            cols.add(rightCol).width(365f).top()
            bodyHolder.add(cols)
        }

        val tabBtns = mutableListOf<Pair<String, TextButton>>()
        for ((key, lbl) in listOf("info" to "Info", "stats" to "Stats / IV / EV", "moves" to "Movimientos")) {
            val b = TextButton(lbl, game.skin, if (key == activeTab) "accent" else "ghost")
            tabBtns.add(key to b)
            b.addListener(ModalChrome.click {
                activeTab = key
                tabBtns.forEach { (k, tb) ->
                    tb.style = game.skin.get(if (k == activeTab) "accent" else "ghost", TextButton.TextButtonStyle::class.java)
                }
                renderTab()
            })
            tabsRow.add(b).height(28f).padRight(8f)
        }
        win.add(tabsRow).expandX().left().padBottom(12f).row()
        win.add(bodyHolder).size(580f, 290f)
        renderTab()
        game.audio.playCry(mon.speciesId)
        return root
    }

    private fun renderStatsTab(game: PokemnoGame, mon: Pokemno.PokemonView, rightCol: Table) {
        val hdr = Table()
        hdr.add(Label("Stat", game.skin, "tiny")).width(68f).left()
        hdr.add(Label("Val", game.skin, "tiny")).width(40f).right()
        hdr.add(Label("Barra", game.skin, "tiny")).width(116f).center()
        hdr.add(Label("IV", game.skin, "tiny")).width(34f).right()
        hdr.add(Label("EV", game.skin, "tiny")).width(40f).right()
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
            r.add(Label(lbl, game.skin, "small")).width(68f).left()
            r.add(Label("$value", game.skin, "medium")).width(40f).right().padRight(8f)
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
            r.add(Label("${ivev.first}", game.skin, "tiny").apply { color = ivCol }).width(34f).right()
            r.add(Label("${ivev.second}", game.skin, "tiny").apply { color = UiTheme.textMuted }).width(40f).right()
            rightCol.add(r).padBottom(6f).row()
        }
        val totalEv = mon.evHp + mon.evAtk + mon.evDef + mon.evSpAtk + mon.evSpDef + mon.evSpd
        rightCol.add(Label("EVs totales: $totalEv / 510  ·  Amistad: ${mon.friendship}/255", game.skin, "tiny").apply {
            color = UiTheme.textMuted
        }).padTop(6f)
    }

    private fun renderMovesTab(game: PokemnoGame, mon: Pokemno.PokemonView, rightCol: Table) {
        mon.movesList.forEach { mv ->
            val card = Table().apply {
                background = game.skin.getDrawable("slate-slot")
                pad(8f, 10f, 8f, 10f)
            }
            val top = Table()
            UiTheme.typeBadgeTexture(mv.moveType)?.let { tex ->
                top.add(Image(tex).apply { setScaling(Scaling.fit) }).size(46f, 18f).padRight(6f)
            }
            top.add(Label(mv.name, game.skin, "medium")).expandX().left()
            val catLbl = when (mv.category) {
                "physical" -> "Físico"
                "special" -> "Especial"
                else -> "Estado"
            }
            val powStr = if (mv.power > 0) "Pot ${mv.power}" else catLbl
            val accStr = if (mv.accuracy > 0) "Prec ${mv.accuracy}%" else "—"
            top.add(Label("$powStr · $accStr · PP ${mv.pp}/${mv.maxPp}", game.skin, "tiny").apply { color = UiTheme.textMuted }).right()
            card.add(top).expandX().fillX().row()
            if (mv.description.isNotBlank()) {
                card.add(Label(mv.description, game.skin, "tiny").apply {
                    color = UiTheme.textSecondary
                    setWrap(true)
                }).width(330f).left().padTop(3f)
            }
            rightCol.add(card).width(355f).padBottom(6f).row()
        }
    }

    private fun renderInfoTab(
        game: PokemnoGame,
        mon: Pokemno.PokemonView,
        rightCol: Table,
        onRename: (String) -> Unit,
        onClose: () -> Unit,
    ) {
        val natInfo = NatureTableClient.lookup(mon.nature)
        val natMod = if (natInfo.statUp.isNotBlank()) " (+${natInfo.statUp} / -${natInfo.statDown})" else " (Neutra)"
        rightCol.add(Label("Naturaleza: ${natInfo.displayName}$natMod", game.skin, "medium")).padBottom(6f).row()
        rightCol.add(Label("Habilidad: ${mon.abilityName.ifBlank { "—" }}", game.skin, "medium").apply { color = UiTheme.accentHover }).padBottom(2f).row()
        if (mon.abilityDescription.isNotBlank()) {
            rightCol.add(Label(mon.abilityDescription, game.skin, "tiny").apply {
                color = UiTheme.textMuted
                setWrap(true)
            }).width(340f).padBottom(8f).row()
        }
        rightCol.add(Label("Objeto equipado: ${mon.heldItemName.ifBlank { "Ninguno" }}", game.skin, "small")).padBottom(6f).row()
        rightCol.add(Label("Lugar de captura: ${mon.caughtMapName.ifBlank { "Hoenn" }}", game.skin, "small").apply { color = UiTheme.textSecondary }).padBottom(10f).row()

        val renRow = Table()
        val nickField = TextField(mon.nickname.ifBlank { mon.name }, game.skin).apply { maxLength = 16 }
        val renBtn = TextButton("Renombrar", game.skin, "primary")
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
