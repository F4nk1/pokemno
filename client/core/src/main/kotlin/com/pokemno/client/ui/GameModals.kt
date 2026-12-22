package com.pokemno.client.ui

import com.badlogic.gdx.Gdx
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
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.PokemnoGame
import com.pokemno.client.state.ClientPrefs
import pokemno.v1.Pokemno
import kotlin.math.abs

/**
 * PokeMMO-inspired modals for Pokémon Summary, Compact Party Hover Card, Grid Bag with
 * White Paper Tooltips, PokéNav Fly Map, Escape Command Hub, and Tabbed Settings.
 */
object GameModals {
    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }

    private fun slateWindow(skin: Skin, title: String, iconName: String, onClose: () -> Unit, headerRight: Actor? = null): Pair<Table, Table> {
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.65f))
        }
        val win = Table().apply {
            background = skin.getDrawable("slate-window")
            pad(0f)
        }
        val header = Table().apply {
            background = skin.getDrawable("steel-header")
            pad(8f, 14f, 8f, 10f)
        }
        UiTheme.iconImage(iconName, Color.WHITE)?.let { header.add(it).size(18f).padRight(8f) }
        header.add(Label(title, skin, "medium").apply { color = Color.WHITE }).expandX().left()
        if (headerRight != null) {
            header.add(headerRight).padRight(10f)
        }
        val closeBtn = UiTheme.transparentIconButton(skin, "close", Color.WHITE)
        closeBtn.addListener(click(onClose))
        header.add(closeBtn).size(26f)
        win.add(header).expandX().fillX().row()

        val body = Table().apply { pad(14f, 16f, 16f, 16f) }
        win.add(body).expand().fill()
        overlay.add(win).center()
        return overlay to body
    }

    private fun statBar(ratio: Float, color: Color, width: Float, height: Float = 8f): Table {
        val c = ratio.coerceIn(0f, 1f)
        val box = Table().apply { background = UiTheme.solidDrawable(Color(0.05f, 0.07f, 0.10f, 0.92f)) }
        box.add(Table().apply { background = UiTheme.solidDrawable(color) }).width(width * c).height(height)
        box.add().width(width * (1f - c)).height(height)
        return box
    }

    /** Compact PokeMMO-style Pokémon hover preview card displayed to the left of the Party Strip. */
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

        // HP + EXP rows
        val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
        val hpRow = Table()
        hpRow.add(Label("PS", game.skin, "tiny").apply { color = UiTheme.textMuted }).width(28f).left()
        hpRow.add(statBar(hpRatio, UiTheme.hpColor(hpRatio), 136f, 7f)).padRight(8f)
        hpRow.add(Label("${mon.hp} / ${mon.maxHp}", game.skin, "tiny").apply { color = Color.WHITE }).right().expandX()
        card.add(hpRow).width(248f).padBottom(4f).row()

        val expRatio = if (mon.expToNext > 0) (mon.exp.toFloat() / mon.expToNext.toFloat()).coerceIn(0f, 1f) else 0f
        val expRow = Table()
        expRow.add(Label("EXP", game.skin, "tiny").apply { color = UiTheme.textMuted }).width(28f).left()
        expRow.add(statBar(expRatio, UiTheme.blue, 136f, 4f)).padRight(8f)
        expRow.add(Label("${(expRatio * 100).toInt()}%", game.skin, "tiny").apply { color = UiTheme.textSecondary }).right().expandX()
        card.add(expRow).width(248f).padBottom(8f).row()

        card.add(Table().apply { background = game.skin.getDrawable("divider") }).width(248f).height(1f).padBottom(6f).row()

        // Moves list
        val mvHdr = Table()
        mvHdr.add(Label("MOVIMIENTOS", game.skin, "tiny").apply { color = UiTheme.textMuted }).left().expandX()
        mvHdr.add(Label("PP", game.skin, "tiny").apply { color = UiTheme.textMuted }).right()
        card.add(mvHdr).width(248f).padBottom(4f).row()

        mon.movesList.forEach { mv ->
            val mr = Table()
            val badge = UiTheme.typeBadgeTexture(mv.moveType)
            if (badge != null) {
                mr.add(Image(badge).apply { setScaling(Scaling.fit) }).size(42f, 16f).padRight(6f)
            }
            mr.add(Label(mv.name, game.skin, "small")).left().expandX()
            mr.add(Label("${mv.pp}/${mv.maxPp}", game.skin, "tiny").apply {
                color = if (mv.pp == 0) UiTheme.crimson else UiTheme.textSecondary
            }).right()
            card.add(mr).width(248f).padBottom(3f).row()
        }

        card.add(Table().apply { background = game.skin.getDrawable("divider") }).width(248f).height(1f).padTop(4f).padBottom(6f).row()

        // Nature with +Stat (green) / -Stat (red)
        val natInfo = NatureTableClient.lookup(mon.nature)
        val natRow = Table()
        natRow.add(Label("Nat. ", game.skin, "tiny").apply { color = UiTheme.textMuted })
        natRow.add(Label(natInfo.displayName, game.skin, "small")).expandX().left()
        if (natInfo.statUp.isNotBlank() && natInfo.statDown.isNotBlank()) {
            natRow.add(Label("+${natInfo.statUp}", game.skin, "tiny").apply { color = Color.valueOf("4ADE80") }).padRight(6f)
            natRow.add(Label("-${natInfo.statDown}", game.skin, "tiny").apply { color = UiTheme.crimson })
        }
        card.add(natRow).width(248f).padBottom(6f).row()

        // Held item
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

        card.add(Label("Clic: acciones · Clic der.: ficha", game.skin, "tiny").apply {
            color = UiTheme.textMuted
        }).left()
        return card
    }

    /** PokeMMO-style Bag with folder tabs, search bar, compact icon grids, and white paper tooltips. */
    fun buildBagModal(
        game: PokemnoGame,
        tooltips: FloatingTooltipOverlay,
        onUseItem: (Pokemno.ItemView) -> Unit,
        onEquipItem: (Pokemno.ItemView) -> Unit,
        onClose: () -> Unit,
    ): Table {
        var selectedTab = "items"
        var selectedItem: Pokemno.ItemView? = null
        var searchQuery = ""

        val searchField = TextField("", game.skin).apply {
            messageText = "Buscar objeto..."
        }
        val (root, win) = slateWindow(game.skin, "Mochila  ·  $${game.state.money}", "bag", {
            tooltips.hide()
            onClose()
        }, headerRight = Table().apply { add(searchField).width(190f).height(26f) })

        val tabsRow = Table().apply { left() }
        val gridHolder = Table()
        val actionBar = Table().apply {
            background = game.skin.getDrawable("slate-slot")
            pad(8f, 12f, 8f, 12f)
        }

        fun updateActionBar() {
            actionBar.clear()
            val it = selectedItem
            if (it == null) {
                actionBar.add(Label("Pasa el ratón para ver detalles · Haz clic en un objeto para usarlo o equiparlo.", game.skin, "tiny").apply {
                    color = UiTheme.textMuted
                }).left().expandX()
                return
            }
            UiTheme.itemIcon(it.itemId)?.let { tex ->
                actionBar.add(Image(tex).apply { setScaling(Scaling.fit) }).size(28f).padRight(8f)
            }
            val info = Table()
            info.add(Label("${it.name}  (x${it.quantity})", game.skin, "medium")).left().row()
            info.add(Label(it.description.take(78), game.skin, "tiny").apply { color = UiTheme.textMuted }).left()
            actionBar.add(info).expandX().left().padRight(10f)

            val isFieldKey = it.itemId in setOf("ITEM_OLD_ROD", "ITEM_GOOD_ROD", "ITEM_SUPER_ROD", "ITEM_MACH_BIKE", "ITEM_ACRO_BIKE")
            when {
                isFieldKey -> {
                    val b = TextButton("Usar", game.skin, "primary")
                    b.addListener(click { tooltips.hide(); onUseItem(it) })
                    actionBar.add(b).width(92f).height(30f)
                }
                game.state.party.isNotEmpty() && (it.isTm || it.category == "tm") -> {
                    val b = TextButton("Enseñar", game.skin, "accent")
                    b.addListener(click { tooltips.hide(); onUseItem(it) })
                    actionBar.add(b).width(96f).height(30f)
                }
                game.state.party.isNotEmpty() && it.isEvoStone -> {
                    val b = TextButton("Evolucionar", game.skin, "warning")
                    b.addListener(click { tooltips.hide(); onUseItem(it) })
                    actionBar.add(b).width(108f).height(30f)
                }
                game.state.party.isNotEmpty() && it.usableOverworld -> {
                    val b = TextButton("Usar", game.skin, "primary")
                    b.addListener(click { tooltips.hide(); onUseItem(it) })
                    actionBar.add(b).width(92f).height(30f)
                }
                game.state.party.isNotEmpty() && (it.equippable || it.isMegaStone) -> {
                    val b = TextButton("Equipar", game.skin, if (it.isMegaStone) "mega" else "accent")
                    b.addListener(click { tooltips.hide(); onEquipItem(it) })
                    actionBar.add(b).width(96f).height(30f)
                }
            }
        }

        fun buildItemTooltip(it: Pokemno.ItemView): Table = FloatingTooltipOverlay.buildPaperCard(game.skin, 250f) { inner ->
            inner.add(Label(it.name, game.skin, "paper-bold")).left().padBottom(4f).row()
            inner.add(FloatingTooltipOverlay.paperSeparator(game.skin, 240f)).padBottom(5f).row()
            if (it.buyPrice > 0) {
                inner.add(Label("Precio: $${it.buyPrice}", game.skin, "paper")).left().row()
            }
            if (it.sellPrice > 0) {
                inner.add(Label("Venta: $${it.sellPrice}", game.skin, "paper")).left().row()
            }
            if (it.isBall && it.catchMult > 0f) {
                inner.add(Label("Ratio de captura: ${it.catchMult}×", game.skin, "paper-bold")).left().padTop(2f).row()
            }
            if (it.description.isNotBlank()) {
                inner.add(FloatingTooltipOverlay.paperSeparator(game.skin, 240f)).padTop(4f).padBottom(5f).row()
                inner.add(Label(it.description, game.skin, "paper").apply { setWrap(true) }).width(240f).left()
            }
        }

        fun renderGrid() {
            tooltips.hide()
            gridHolder.clear()
            val q = searchQuery.trim().lowercase()
            val all = game.state.bag.filter { q.isEmpty() || it.name.lowercase().contains(q) || it.itemId.lowercase().contains(q) }
            val filtered = when (selectedTab) {
                "medicine" -> all.filter { it.category == "medicine" || it.category == "berries" }
                "ball" -> all.filter { it.isBall }
                "tm" -> all.filter { it.isTm || it.category == "tm" }
                "key" -> all.filter { it.category == "key" }
                "items" -> all.filter { !it.isBall && !it.isTm && it.category != "tm" && it.category != "medicine" && it.category != "key" }
                else -> all
            }

            val content = Table().apply { top().left() }
            if (filtered.isEmpty()) {
                content.add(Label("No hay objetos en esta sección.", game.skin, "muted")).pad(20f)
            } else if (selectedTab == "tm") {
                // 2-column compact disc grid (Utility HMs first, then TMs)
                val hms = filtered.filter { it.itemId.startsWith("ITEM_HM") }
                val tms = filtered.filter { !it.itemId.startsWith("ITEM_HM") }
                fun addDiscSection(title: String, items: List<Pokemno.ItemView>) {
                    if (items.isEmpty()) return
                    content.add(Label(title, game.skin, "small").apply { color = UiTheme.textSecondary }).left().colspan(2).padTop(4f).padBottom(6f).row()
                    items.forEachIndexed { idx, it ->
                        val cell = Table().apply {
                            background = game.skin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                            pad(6f, 10f, 6f, 10f)
                            touchable = Touchable.enabled
                        }
                        UiTheme.itemIcon(it.itemId)?.let { tex ->
                            cell.add(Image(tex).apply { setScaling(Scaling.fit) }).size(24f).padRight(8f)
                        }
                        cell.add(Label("${it.quantity}×  ${it.name}", game.skin, "small")).expandX().left()
                        cell.addListener(object : ClickListener() {
                            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                                if (pointer == -1) {
                                    cell.background = game.skin.getDrawable("slate-slot-hover")
                                    tooltips.showAbove(cell, buildItemTooltip(it))
                                }
                            }
                            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                                    cell.background = game.skin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                                    tooltips.hideIfAnchor(cell)
                                }
                            }
                            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                                game.audio.playSfx("blip", 0.6f)
                                selectedItem = it
                                updateActionBar()
                            }
                        })
                        content.add(cell).width(276f).height(38f).padRight(8f).padBottom(6f)
                        if (idx % 2 == 1) content.row()
                    }
                    if (items.size % 2 == 1) content.row()
                }
                addDiscSection("Máquinas Ocultas (MO):", hms)
                addDiscSection("Máquinas Técnicas (MT):", tms)
            } else {
                // Grouped compact icon grids (PokeMMO style: 9 icons per row)
                val groups: List<Pair<String, List<Pokemno.ItemView>>> = when (selectedTab) {
                    "items" -> listOf(
                        "Megapiedras:" to filtered.filter { it.isMegaStone },
                        "Piedras Evolutivas:" to filtered.filter { it.isEvoStone },
                        "Objetos Equipables:" to filtered.filter { it.equippable && !it.isMegaStone && !it.isEvoStone },
                        "Otros Objetos:" to filtered.filter { !it.equippable && !it.isMegaStone && !it.isEvoStone },
                    )
                    "medicine" -> listOf(
                        "Curación y Estado:" to filtered.filter { it.category == "medicine" },
                        "Bayas:" to filtered.filter { it.category == "berries" },
                    )
                    else -> listOf("" to filtered)
                }
                groups.forEach { (sectionTitle, list) ->
                    if (list.isEmpty()) return@forEach
                    if (sectionTitle.isNotBlank()) {
                        content.add(Label(sectionTitle, game.skin, "small").apply { color = UiTheme.textSecondary }).left().padTop(4f).padBottom(6f).row()
                    }
                    val grid = Table().apply { left() }
                    list.forEachIndexed { idx, it ->
                        val tile = Table().apply {
                            background = game.skin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                            pad(6f, 4f, 4f, 4f)
                            touchable = Touchable.enabled
                        }
                        val tex = UiTheme.itemIcon(it.itemId)
                        if (tex != null) {
                            tile.add(Image(tex).apply { setScaling(Scaling.fit) }).size(30f).row()
                        } else {
                            UiTheme.iconImage("pokeball", UiTheme.textMuted)?.let { img -> tile.add(img).size(24f).row() }
                        }
                        tile.add(Label("x${it.quantity}", game.skin, "tiny").apply { color = Color.WHITE }).padTop(2f)
                        tile.addListener(object : ClickListener() {
                            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                                if (pointer == -1) {
                                    tile.background = game.skin.getDrawable("slate-slot-hover")
                                    tooltips.showAbove(tile, buildItemTooltip(it))
                                }
                            }
                            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(tile))) {
                                    tile.background = game.skin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                                    tooltips.hideIfAnchor(tile)
                                }
                            }
                            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                                game.audio.playSfx("blip", 0.6f)
                                selectedItem = it
                                updateActionBar()
                            }
                        })
                        grid.add(tile).size(56f, 58f).padRight(6f).padBottom(6f)
                        if ((idx + 1) % 9 == 0) grid.row()
                    }
                    content.add(grid).left().padBottom(8f).row()
                }
            }
            gridHolder.add(ScrollPane(content, game.skin).apply { setScrollingDisabled(true, false) }).size(580f, 305f)
        }

        val tabs = listOf(
            "items" to "Objetos",
            "medicine" to "Medicina",
            "ball" to "Balls",
            "tm" to "MT / MO",
            "key" to "Clave",
            "all" to "Todo",
        )
        val tabBtns = mutableListOf<Pair<String, TextButton>>()
        tabs.forEach { (key, lbl) ->
            val btn = TextButton(lbl, game.skin, if (key == selectedTab) "accent" else "ghost")
            tabBtns.add(key to btn)
            btn.addListener(click {
                selectedTab = key
                selectedItem = null
                tabBtns.forEach { (k, tb) ->
                    tb.style = game.skin.get(if (k == selectedTab) "accent" else "ghost", TextButton.TextButtonStyle::class.java)
                }
                renderGrid()
                updateActionBar()
            })
            tabsRow.add(btn).height(28f).padRight(6f)
        }

        searchField.setTextFieldListener { tf, _ ->
            searchQuery = tf.text
            renderGrid()
        }

        win.add(tabsRow).left().padBottom(10f).row()
        win.add(gridHolder).padBottom(10f).row()
        win.add(actionBar).expandX().fillX().height(48f)
        renderGrid()
        updateActionBar()
        return root
    }

    /** PokeMMO-style Escape Command Hub (4-column translucent pause dashboard). */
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
        retBtn.addListener(click(onClose))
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
        logoutBtn.addListener(click(onLogout))
        col3.add(logoutBtn).width(185f).height(34f).padTop(16f).row()

        cols.add(col1).top().padRight(14f)
        cols.add(col2).top().padRight(14f)
        cols.add(col3).top()
        hub.add(cols)
        overlay.add(hub).center()
        return overlay
    }

    /** Full tabbed Pokémon Summary Modal (Info | Stats / IV / EV | Movimientos). */
    fun buildPokemonSummaryModal(
        game: PokemnoGame,
        mon: Pokemno.PokemonView,
        onRename: (String) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val (root, win) = slateWindow(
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
            leftCol.add(statBar(hpRatio, UiTheme.hpColor(hpRatio), 140f, 8f)).padBottom(4f).row()
            leftCol.add(Label("PS ${mon.hp} / ${mon.maxHp}", game.skin, "tiny")).padBottom(6f).row()
            if (mon.expToNext > 0) {
                val expRatio = (mon.exp.toFloat() / mon.expToNext.toFloat()).coerceIn(0f, 1f)
                leftCol.add(statBar(expRatio, UiTheme.blue, 140f, 4f)).padBottom(2f).row()
                leftCol.add(Label("EXP ${mon.exp} / ${mon.expToNext}", game.skin, "tiny").apply { color = UiTheme.textMuted })
            }

            val rightCol = Table().apply { top().left().defaults().left() }
            when (activeTab) {
                "stats" -> {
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
                        r.add(statBar(value / 260f, barCol, 108f, 7f)).padRight(8f)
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
                "moves" -> {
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
                else -> {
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
                    renBtn.addListener(click {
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
            cols.add(leftCol).top().padRight(18f)
            cols.add(rightCol).width(365f).top()
            bodyHolder.add(cols)
        }

        val tabBtns = mutableListOf<Pair<String, TextButton>>()
        for ((key, lbl) in listOf("info" to "Info", "stats" to "Stats / IV / EV", "moves" to "Movimientos")) {
            val b = TextButton(lbl, game.skin, if (key == activeTab) "accent" else "ghost")
            tabBtns.add(key to b)
            b.addListener(click {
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

    fun buildPokenavModal(
        game: PokemnoGame,
        onFly: (String) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val (root, win) = slateWindow(game.skin, "PokéNav · Mapa de Hoenn (${game.state.badges.size}/8 Medallas)", "map", onClose)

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

        val flyCities = game.maps.metas.values
            .filter { it.flySpot != null }
            .sortedBy { it.name }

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
            flyBtn.addListener(click {
                onFly(meta.mapId)
                onClose()
            })
            row.add(flyBtn).width(84f).height(30f)
            list.add(row).expandX().fillX().padBottom(6f).row()
        }
        win.add(ScrollPane(list, game.skin).apply { setScrollingDisabled(true, false) }).size(520f, 350f)
        return root
    }

    /** PokeMMO-style left-rail Tabbed Settings with ClientPrefs persistence & Unstuck utility. */
    fun buildSettingsModal(
        game: PokemnoGame,
        onUnstuck: () -> Unit = {},
        onClose: () -> Unit,
    ): Table {
        val (root, win) = slateWindow(game.skin, "Ajustes", "settings", onClose)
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
            btn.addListener(click {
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
                val active = current() == key
                val b = TextButton(lbl, game.skin, if (active) "primary" else "default")
                btns.add(key to b)
                b.addListener(click {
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
                val active = abs(current() - v) < 0.11f
                val b = TextButton("${(v * 100).toInt()}%", game.skin, if (active) "primary" else "default")
                btns.add(v to b)
                b.addListener(click {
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
                        fsBtn.addListener(click {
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
                    unstuckBtn.addListener(click {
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

        val tabs = listOf(
            "interface" to "Interfaz",
            "gameplay" to "Jugabilidad",
            "battle" to "Combate",
            "sound" to "Sonido",
            "social" to "Social",
            "utilities" to "Utilidades",
        )
        fun rebuildRail() {
            rail.clear()
            tabs.forEach { (key, lbl) ->
                val isAct = key == activeTab
                val row = Table().apply {
                    touchable = Touchable.enabled
                    pad(6f, 0f, 6f, 8f)
                }
                val bar = Table().apply {
                    background = UiTheme.solidDrawable(if (isAct) Color.WHITE else Color(0f, 0f, 0f, 0f))
                }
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
