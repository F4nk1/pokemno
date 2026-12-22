package com.pokemno.client.feature.party

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.app.AssetStore
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState
import com.pokemno.client.domain.NatureTable
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** Party overview modal, compact hover preview card, and party member picker modal. */
object PartyModal {
    fun build(
        skin: Skin,
        state: GameState,
        assets: AssetStore,
        audio: AudioManager,
        onToggleFollower: (Boolean) -> Unit,
        onSummary: (Pokemno.PokemonView) -> Unit,
        onMakeLead: (Int) -> Unit,
        onUnequip: (String) -> Unit,
        onUseItem: (String, String) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.76f))
        }
        val window = Table().apply {
            background = uiSkin.getDrawable("panel")
            pad(20f)
        }
        val header = Table()
        UiTheme.iconImage("party", UiTheme.accentHover)?.let { header.add(it).size(20f).padRight(8f) }
        header.add(Label("Equipo (${state.party.size}/6)", skin, "subtitle")).expandX().left()
        val followerBtn = TextButton(
            if (state.showFollower) "Seguidor: ON" else "Seguidor: OFF",
            skin,
            if (state.showFollower) "primary" else "ghost",
        )
        followerBtn.addListener(ModalChrome.click {
            audio.playSfx("click")
            state.showFollower = !state.showFollower
            followerBtn.setText(if (state.showFollower) "Seguidor: ON" else "Seguidor: OFF")
            followerBtn.style = skin.get(if (state.showFollower) "primary" else "ghost", TextButton.TextButtonStyle::class.java)
            onToggleFollower(state.showFollower)
        })
        header.add(followerBtn).height(28f).padRight(8f)
        val closeBtn = UiTheme.transparentIconButton(skin, "close", UiTheme.textMuted)
        closeBtn.addListener(ModalChrome.click(onClose))
        header.add(closeBtn).size(30f)
        window.add(header).expandX().fillX().padBottom(12f).row()

        val list = Table().apply { top().left() }
        if (state.party.isEmpty()) {
            list.add(Label("Aún no tienes Pokémon. Habla con el Prof. Abedul en su laboratorio.", skin, "muted")).pad(18f)
        } else {
            val healItem = state.bag.firstOrNull { it.usableOverworld && !it.isEvoStone && !it.isRevive && it.quantity > 0 }
            val reviveItem = state.bag.firstOrNull { it.isRevive && it.quantity > 0 }
            state.party.forEachIndexed { idx, mon ->
                val card = Table().apply {
                    background = uiSkin.getDrawable(if (mon.isShiny) "card-gold" else "card")
                    pad(10f, 14f, 10f, 14f)
                }
                (assets.loadPokemonSprite(mon.speciesId, "icon") ?: assets.loadPokemonSprite(mon.speciesId, "front"))?.let { icon ->
                    card.add(Image(icon).apply { setScaling(Scaling.fit) }).size(52f).padRight(12f)
                }
                val info = Table()
                val titleRow = Table()
                titleRow.add(Label(mon.nickname.ifBlank { mon.name }, uiSkin, "medium")).left()
                if (mon.isShiny) UiTheme.iconImage("sparkle", UiTheme.gold)?.let { titleRow.add(it).size(13f).padLeft(5f) }
                UiTheme.statusBadge(mon.status)?.let { (code, col) ->
                    titleRow.add(Table().apply {
                        background = UiTheme.pillDrawable(col)
                        pad(1f, 5f, 1f, 5f)
                        add(Label(code, uiSkin, "tiny").apply { color = Color.WHITE })
                    }).padLeft(6f)
                }
                titleRow.add(Label("Nv. ${mon.level}", skin, "tiny")).padLeft(10f).left()
                info.add(titleRow).left().row()

                val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
                val hpRow = Table()
                hpRow.add(ModalChrome.statBar(hpRatio, UiTheme.hpColor(hpRatio), 190f, 7f)).padRight(8f)
                hpRow.add(Label("${mon.hp}/${mon.maxHp} PS", skin, "tiny"))
                info.add(hpRow).left().padTop(4f).row()

                if (mon.expToNext > 0) {
                    val expRatio = (mon.exp.toFloat() / mon.expToNext.toFloat()).coerceIn(0f, 1f)
                    info.add(ModalChrome.statBar(expRatio, UiTheme.blue, 190f, 3f)).left().padTop(3f).row()
                }
                val metaParts = listOfNotNull(
                    mon.nature.takeIf { it.isNotBlank() },
                    mon.abilityName.takeIf { it.isNotBlank() },
                    mon.heldItemName.takeIf { it.isNotBlank() }?.let { "Objeto: $it" },
                ).joinToString(" · ")
                if (metaParts.isNotBlank()) info.add(Label(metaParts, skin, "tiny").apply { color = UiTheme.textMuted }).left().padTop(3f).row()
                info.add(Label(mon.movesList.joinToString("  ·  ") { "${it.name} ${it.pp}/${it.maxPp}" }.ifBlank { "Sin movimientos" }, skin, "tiny")).left().padTop(3f)
                card.add(info).expandX().fillX().left()

                val actionsCol = Table().apply { defaults().padBottom(4f) }
                val summaryBtn = TextButton("Ficha", skin, "ghost")
                summaryBtn.addListener(ModalChrome.click { onSummary(mon) })
                actionsCol.add(summaryBtn).width(84f).height(26f).row()
                if (idx > 0) {
                    val leadBtn = TextButton("Líder", skin, "accent")
                    leadBtn.addListener(ModalChrome.click { onMakeLead(idx) })
                    actionsCol.add(leadBtn).width(84f).height(26f).row()
                }
                if (mon.heldItemId.isNotBlank()) {
                    val unequipBtn = TextButton("Quitar obj.", skin, "ghost")
                    unequipBtn.addListener(ModalChrome.click { onUnequip(mon.id) })
                    actionsCol.add(unequipBtn).width(84f).height(26f).row()
                }
                if (mon.hp == 0 && reviveItem != null) {
                    val revBtn = TextButton("Revivir", skin, "warning")
                    revBtn.addListener(ModalChrome.click { onUseItem(reviveItem.itemId, mon.id) })
                    actionsCol.add(revBtn).width(84f).height(26f).row()
                } else if (mon.hp in 1 until mon.maxHp && healItem != null) {
                    val healBtn = TextButton("Curar", skin, "primary")
                    healBtn.addListener(ModalChrome.click { onUseItem(healItem.itemId, mon.id) })
                    actionsCol.add(healBtn).width(84f).height(26f).row()
                }
                card.add(actionsCol).padLeft(10f).right()
                list.add(card).expandX().fillX().padBottom(8f).row()
            }
        }
        window.add(ScrollPane(list, skin).apply { setScrollingDisabled(true, false) }).size(680f, 380f)
        overlay.add(window).center()
        return overlay
    }

    fun buildHoverCard(skin: Skin, assets: AssetStore, mon: Pokemno.PokemonView): Table {
        val uiSkin = skin
        val card = Table().apply {
            background = uiSkin.getDrawable("popover-bg")
            pad(12f, 14f, 10f, 14f)
            defaults().left()
        }
        val top = Table()
        assets.loadPokemonSprite(mon.speciesId, "icon", mon.isShiny, mon.formId)?.let {
            val iconBg = Table().apply {
                background = uiSkin.getDrawable("hud-slot")
                pad(3f)
                add(Image(it).apply { setScaling(Scaling.fit) }).size(34f)
            }
            top.add(iconBg).padRight(10f)
        }
        val nameCol = Table()
        val nameLine = Table()
        nameLine.add(Label(mon.nickname.ifBlank { mon.name }, skin, "medium").apply {
            color = if (mon.isShiny) UiTheme.gold else Color.WHITE
        }).left()
        if (mon.isShiny) nameLine.add(Label(" ★", skin, "tiny").apply { color = UiTheme.gold })
        nameCol.add(nameLine).left().row()
        nameCol.add(Label("Nv. ${mon.level}", skin, "tiny").apply { color = UiTheme.textMuted }).left()
        top.add(nameCol).expandX().left()
        card.add(top).width(248f).padBottom(8f).row()

        val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
        val hpRow = Table()
        hpRow.add(Label("PS", skin, "tiny").apply { color = UiTheme.textMuted }).width(28f).left()
        hpRow.add(ModalChrome.statBar(hpRatio, UiTheme.hpColor(hpRatio), 136f, 7f)).padRight(8f)
        hpRow.add(Label("${mon.hp} / ${mon.maxHp}", skin, "tiny").apply { color = Color.WHITE }).right().expandX()
        card.add(hpRow).width(248f).padBottom(4f).row()

        val expRatio = if (mon.expToNext > 0) (mon.exp.toFloat() / mon.expToNext.toFloat()).coerceIn(0f, 1f) else 0f
        val expRow = Table()
        expRow.add(Label("EXP", skin, "tiny").apply { color = UiTheme.textMuted }).width(28f).left()
        expRow.add(ModalChrome.statBar(expRatio, UiTheme.blue, 136f, 4f)).padRight(8f)
        expRow.add(Label("${(expRatio * 100).toInt()}%", skin, "tiny").apply { color = UiTheme.textSecondary }).right().expandX()
        card.add(expRow).width(248f).padBottom(8f).row()

        card.add(Table().apply { background = uiSkin.getDrawable("divider") }).width(248f).height(1f).padBottom(6f).row()

        val mvHdr = Table()
        mvHdr.add(Label("MOVIMIENTOS", skin, "tiny").apply { color = UiTheme.textMuted }).left().expandX()
        mvHdr.add(Label("PP", skin, "tiny").apply { color = UiTheme.textMuted }).right()
        card.add(mvHdr).width(248f).padBottom(4f).row()

        mon.movesList.forEach { mv ->
            val mr = Table()
            UiTheme.typeBadgeTexture(mv.moveType)?.let { badge ->
                mr.add(Image(badge).apply { setScaling(Scaling.fit) }).size(42f, 16f).padRight(6f)
            }
            mr.add(Label(mv.name, skin, "small")).left().expandX()
            mr.add(Label("${mv.pp}/${mv.maxPp}", skin, "tiny").apply {
                color = if (mv.pp == 0) UiTheme.crimson else UiTheme.textSecondary
            }).right()
            card.add(mr).width(248f).padBottom(3f).row()
        }

        card.add(Table().apply { background = uiSkin.getDrawable("divider") }).width(248f).height(1f).padTop(4f).padBottom(6f).row()

        val natInfo = NatureTable.lookup(mon.nature)
        val natRow = Table()
        natRow.add(Label("Nat. ", skin, "tiny").apply { color = UiTheme.textMuted })
        natRow.add(Label(natInfo.displayName, skin, "small")).expandX().left()
        if (natInfo.statUp.isNotBlank() && natInfo.statDown.isNotBlank()) {
            natRow.add(Label("+${natInfo.statUp}", skin, "tiny").apply { color = Color.valueOf("4ADE80") }).padRight(6f)
            natRow.add(Label("-${natInfo.statDown}", skin, "tiny").apply { color = UiTheme.crimson })
        }
        card.add(natRow).width(248f).padBottom(6f).row()

        val itemRow = Table()
        if (mon.heldItemId.isNotBlank()) {
            UiTheme.itemIcon(mon.heldItemId)?.let {
                itemRow.add(Image(it).apply { setScaling(Scaling.fit) }).size(22f).padRight(6f)
            }
            itemRow.add(Label(mon.heldItemName.ifBlank { mon.heldItemId }, skin, "small").apply { color = UiTheme.gold }).left()
        } else {
            itemRow.add(Label("Sin objeto equipado", skin, "tiny").apply { color = UiTheme.textMuted }).left()
        }
        card.add(itemRow).width(248f).padBottom(6f).row()
        card.add(Label("Clic: acciones · Clic der.: ficha", skin, "tiny").apply { color = UiTheme.textMuted }).left()
        return card
    }

    fun buildPicker(
        skin: Skin,
        party: List<Pokemno.PokemonView>,
        assets: AssetStore,
        title: String,
        actionLabel: String,
        onPick: (Pokemno.PokemonView) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val (root, win) = ModalChrome.overlayWindow(skin, title, "party", onClose)
        val list = Table().apply { top().left() }
        party.forEach { mon ->
            val row = Table(skin).apply {
                background = skin.getDrawable("card")
                pad(8f, 12f, 8f, 12f)
            }
            assets.loadPokemonSprite(mon.speciesId, "icon")?.let {
                row.add(Image(it).apply { setScaling(Scaling.fit) }).size(40f).padRight(10f)
            }
            val held = if (mon.heldItemId.isNotBlank()) " · Equipado" else ""
            row.add(Label("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}$held", skin, "medium")).expandX().left()
            val pick = TextButton(actionLabel, skin, "primary")
            pick.addListener(ModalChrome.click { onPick(mon) })
            row.add(pick).width(92f).height(30f)
            list.add(row).expandX().fillX().padBottom(6f).row()
        }
        win.add(ScrollPane(list, skin).apply { setScrollingDisabled(true, false) }).size(460f, 260f)
        return root
    }
}
