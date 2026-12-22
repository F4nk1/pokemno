package com.pokemno.client.ui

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
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.PokemnoGame
import pokemno.v1.Pokemno

/**
 * Modales limpios de progresión y multijugador (Tienda, PC/Cajas, Pokédex, Perfil/Medallas)
 * siguiendo el estilo oscuro moderno minimalista de PokeMMO.
 */
object SocialModals {
    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }

    private fun overlay(uiSkin: Skin, title: String, iconName: String, onClose: () -> Unit): Pair<Table, Table> {
        val root = Table(uiSkin).apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.78f))
        }
        val window = Table(uiSkin).apply {
            background = uiSkin.getDrawable("panel")
            pad(20f)
        }
        val header = Table()
        UiTheme.iconImage(iconName, UiTheme.accentHover)?.let { header.add(it).size(20f).padRight(8f) }
        header.add(Label(title, uiSkin, "subtitle")).expandX().left()
        val closeBtn = UiTheme.transparentIconButton(uiSkin, "close", UiTheme.textMuted)
        closeBtn.addListener(click(onClose))
        header.add(closeBtn).size(30f)
        window.add(header).expandX().fillX().padBottom(12f).row()
        root.add(window).center()
        return root to window
    }

    fun buildShopModal(
        game: PokemnoGame,
        shop: Pokemno.ShopOpened,
        onBuy: (String, Int) -> Unit,
        onSell: (String, Int) -> Unit = { _, _ -> },
        onClose: () -> Unit,
    ): Table {
        val (root, win) = overlay(game.skin, "${shop.shopName}  ·  $${shop.money}", "bag", onClose)
        var mode = "buy"
        val contentHolder = Table()
        val tabs = Table().apply { left() }

        fun renderList() {
            contentHolder.clear()
            val list = Table().apply { top().left() }
            if (mode == "buy") {
                shop.itemsList.forEach { item ->
                    val row = Table().apply {
                        background = game.skin.getDrawable("card")
                        pad(10f, 14f, 10f, 14f)
                    }
                    UiTheme.itemIcon(item.itemId)?.let { tex ->
                        row.add(Image(tex).apply { setScaling(Scaling.fit) }).size(32f).padRight(12f)
                    }
                    val info = Table()
                    info.add(Label(item.name, game.skin, "medium")).left().row()
                    info.add(Label("$${item.price} c/u", game.skin, "tiny")).left()
                    row.add(info).expandX().left()

                    val buy1 = TextButton("x1", game.skin, "primary")
                    val buy5 = TextButton("x5", game.skin, "ghost")
                    buy1.isDisabled = shop.money < item.price
                    buy5.isDisabled = shop.money < item.price * 5
                    buy1.addListener(click { onBuy(item.itemId, 1) })
                    buy5.addListener(click { onBuy(item.itemId, 5) })
                    row.add(buy1).width(56f).height(30f).padRight(6f)
                    row.add(buy5).width(56f).height(30f)
                    list.add(row).expandX().fillX().padBottom(8f).row()
                }
            } else {
                val sellable = game.state.bag.filter { it.sellPrice > 0 && it.category != "key" && it.quantity > 0 }
                if (sellable.isEmpty()) {
                    list.add(Label("No tienes objetos vendibles en la mochila.", game.skin, "muted")).pad(16f)
                } else {
                    sellable.forEach { it ->
                        val row = Table().apply {
                            background = game.skin.getDrawable("card")
                            pad(10f, 14f, 10f, 14f)
                        }
                        UiTheme.itemIcon(it.itemId)?.let { tex ->
                            row.add(Image(tex).apply { setScaling(Scaling.fit) }).size(32f).padRight(12f)
                        }
                        val info = Table()
                        info.add(Label("${it.name} (x${it.quantity})", game.skin, "medium")).left().row()
                        info.add(Label("Venta: $${it.sellPrice} c/u", game.skin, "tiny").apply { color = UiTheme.gold }).left()
                        row.add(info).expandX().left()

                        val s1 = TextButton("Vender x1", game.skin, "warning")
                        s1.addListener(click { onSell(it.itemId, 1) })
                        row.add(s1).width(96f).height(30f)
                        list.add(row).expandX().fillX().padBottom(8f).row()
                    }
                }
            }
            contentHolder.add(ScrollPane(list, game.skin).apply { setScrollingDisabled(true, false) }).size(520f, 320f)
        }

        val buyTab = TextButton("Comprar", game.skin, "primary")
        val sellTab = TextButton("Vender", game.skin, "ghost")
        buyTab.addListener(click {
            mode = "buy"
            buyTab.style = game.skin.get("primary", TextButton.TextButtonStyle::class.java)
            sellTab.style = game.skin.get("ghost", TextButton.TextButtonStyle::class.java)
            renderList()
        })
        sellTab.addListener(click {
            mode = "sell"
            sellTab.style = game.skin.get("primary", TextButton.TextButtonStyle::class.java)
            buyTab.style = game.skin.get("ghost", TextButton.TextButtonStyle::class.java)
            renderList()
        })
        tabs.add(buyTab).width(105f).height(30f).padRight(8f)
        tabs.add(sellTab).width(105f).height(30f)
        win.add(tabs).left().padBottom(10f).row()
        win.add(contentHolder)
        renderList()
        return root
    }

    fun buildPcModal(
        game: PokemnoGame,
        pc: Pokemno.PcState,
        onDeposit: (String) -> Unit,
        onWithdraw: (String) -> Unit,
        onRelease: (String) -> Unit = {},
        onSummary: (Pokemno.PokemonView) -> Unit = {},
        tooltips: FloatingTooltipOverlay? = null,
        onClose: () -> Unit,
    ): Table {
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.65f))
        }
        val win = Table().apply {
            background = game.skin.getDrawable("slate-window")
            pad(0f)
        }
        var searchQuery = ""
        val searchField = TextField("", game.skin).apply { messageText = "Buscar en PC..." }
        val header = Table().apply {
            background = game.skin.getDrawable("steel-header")
            pad(8f, 14f, 8f, 10f)
            UiTheme.iconImage("heal", Color.WHITE)?.let { add(it).size(18f).padRight(8f) }
            add(Label("PC de Almacenamiento", game.skin, "medium").apply { color = Color.WHITE }).expandX().left()
            add(searchField).width(175f).height(26f).padRight(10f)
            val closeBtn = UiTheme.transparentIconButton(game.skin, "close", Color.WHITE)
            closeBtn.addListener(click { tooltips?.hide(); onClose() })
            add(closeBtn).size(26f)
        }
        win.add(header).expandX().fillX().row()

        var boxPage = 0
        var showGraveyard = false
        var inspected: Pokemno.PokemonView? = pc.boxesList.firstOrNull() ?: pc.partyList.firstOrNull()
        var inspectedLocation = if (pc.boxesCount > 0) "pc" else "party"

        val inspectorHolder = Table()
        val centerHolder = Table()
        val partyColHolder = Table()

        fun buildPcTooltip(mon: Pokemno.PokemonView): Table = FloatingTooltipOverlay.buildPaperCard(game.skin, 210f) { inner ->
            val gSym = if (mon.gender == "male") " ♂" else if (mon.gender == "female") " ♀" else ""
            inner.add(Label("Nv. ${mon.level} ${mon.nickname.ifBlank { mon.name }}$gSym", game.skin, "paper-bold")).row()
            inner.add(Label("Tipos: ${mon.typesList.joinToString(" / ")}", game.skin, "paper")).row()
            inner.add(Label("PS: ${mon.hp} / ${mon.maxHp}", game.skin, "paper")).row()
            inner.add(Label("Hab.: ${mon.abilityName.ifBlank { "—" }}", game.skin, "paper")).row()
            inner.add(Label("Nat.: ${NatureTableClient.lookup(mon.nature).displayName}", game.skin, "paper")).row()
            inner.add(Label("IVs: ${mon.ivHp}/${mon.ivAtk}/${mon.ivDef}/${mon.ivSpAtk}/${mon.ivSpDef}/${mon.ivSpd}", game.skin, "paper-muted")).padTop(2f).row()
            if (mon.movesCount > 0) {
                inner.add(FloatingTooltipOverlay.paperSeparator(game.skin, 195f)).padTop(4f).padBottom(4f).row()
                mon.movesList.forEach { mv ->
                    inner.add(Label("· ${mv.name}", game.skin, "paper")).row()
                }
            }
        }

        fun renderInspector() {
            inspectorHolder.clear()
            val mon = inspected
            if (mon == null) {
                inspectorHolder.add(Label("Selecciona un Pokémon", game.skin, "muted")).center()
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
            game.loadPokemonSprite(mon.speciesId, "front", mon.isShiny, mon.formId)?.let {
                spriteBox.add(Image(it).apply { setScaling(Scaling.fit) }).size(104f).pad(2f).row()
            }
            val gSym = if (mon.gender == "male") " ♂" else if (mon.gender == "female") " ♀" else ""
            spriteBox.add(Label("Nv. ${mon.level} ${mon.nickname.ifBlank { mon.name }}$gSym", game.skin, "medium").apply {
                color = if (mon.isShiny) UiTheme.gold else Color.WHITE
            }).center()
            inspectorHolder.add(spriteBox).width(228f).padBottom(8f).row()

            fun kv(label: String, value: Actor) {
                val r = Table()
                val k = Table().apply {
                    background = game.skin.getDrawable("steel-header")
                    pad(2f, 6f, 2f, 6f)
                    add(Label(label, game.skin, "tiny").apply { color = Color.WHITE }).left()
                }
                r.add(k).width(64f).padRight(6f)
                r.add(value).expandX().left()
                inspectorHolder.add(r).width(228f).padBottom(4f).row()
            }

            kv("Stats", Label("${mon.maxHp}/${mon.statAtk}/${mon.statDef}/${mon.statSpAtk}/${mon.statSpDef}/${mon.statSpd}", game.skin, "tiny"))

            // Color-coded IVs: 0 in red, 31 in green (PokeMMO hallmark!)
            val ivRow = Table()
            val ivs = listOf(mon.ivHp, mon.ivAtk, mon.ivDef, mon.ivSpAtk, mon.ivSpDef, mon.ivSpd)
            ivs.forEachIndexed { idx, v ->
                val c = when {
                    v >= 31 -> Color.valueOf("4ADE80")
                    v == 0 -> UiTheme.crimson
                    else -> UiTheme.textPrimary
                }
                ivRow.add(Label("$v", game.skin, "tiny").apply { color = c })
                if (idx < ivs.lastIndex) ivRow.add(Label("/", game.skin, "tiny").apply { color = UiTheme.textMuted })
            }
            kv("IVs", ivRow)
            kv("EVs", Label("${mon.evHp}/${mon.evAtk}/${mon.evDef}/${mon.evSpAtk}/${mon.evSpDef}/${mon.evSpd}", game.skin, "tiny").apply { color = UiTheme.textMuted })
            val nat = NatureTableClient.lookup(mon.nature)
            kv("Nat.", Label(nat.displayName, game.skin, "tiny"))
            kv("Hab.", Label(mon.abilityName.ifBlank { "—" }, game.skin, "tiny"))
            kv("Obj.", Label(mon.heldItemName.ifBlank { "Ninguno" }, game.skin, "tiny").apply {
                color = if (mon.heldItemName.isNotBlank()) UiTheme.gold else UiTheme.textMuted
            })

            // Action buttons
            val btns = Table().apply { padTop(6f) }
            when (inspectedLocation) {
                "pc" -> {
                    val wd = TextButton("Sacar", game.skin, "primary").apply { isDisabled = pc.partyCount >= 6 }
                    wd.addListener(click { tooltips?.hide(); onWithdraw(mon.id) })
                    val info = TextButton("Ficha", game.skin, "default")
                    info.addListener(click { tooltips?.hide(); onSummary(mon) })
                    val rel = TextButton("Lib.", game.skin, "danger")
                    rel.addListener(click { tooltips?.hide(); onRelease(mon.id) })
                    btns.add(wd).width(78f).height(28f).padRight(4f)
                    btns.add(info).width(70f).height(28f).padRight(4f)
                    btns.add(rel).width(60f).height(28f)
                }
                "party" -> {
                    val dep = TextButton("Guardar en PC", game.skin, "accent").apply { isDisabled = pc.partyCount <= 1 }
                    dep.addListener(click { tooltips?.hide(); onDeposit(mon.id) })
                    val info = TextButton("Ficha", game.skin, "default")
                    info.addListener(click { tooltips?.hide(); onSummary(mon) })
                    btns.add(dep).width(142f).height(28f).padRight(6f)
                    btns.add(info).width(72f).height(28f)
                }
                "graveyard" -> {
                    btns.add(Label("Caído en combate (R.I.P.)", game.skin, "tiny").apply { color = UiTheme.crimson })
                }
            }
            inspectorHolder.add(btns).width(228f)
        }

        fun makeMonTile(mon: Pokemno.PokemonView, loc: String): Table {
            val isSel = inspected?.id == mon.id
            val tile = Table().apply {
                background = game.skin.getDrawable(if (isSel) "slate-slot-hover" else if (loc == "graveyard") "card-crimson" else "slate-slot")
                pad(4f)
                touchable = Touchable.enabled
            }
            game.loadPokemonSprite(mon.speciesId, "icon", mon.isShiny, mon.formId)?.let {
                tile.add(Image(it).apply { setScaling(Scaling.fit) }).size(36f).colspan(2).row()
            }
            val gSym = if (mon.gender == "male") "♂" else if (mon.gender == "female") "♀" else ""
            val gCol = if (mon.gender == "male") UiTheme.blue else Color.valueOf("F472B6")
            tile.add(Label(gSym, game.skin, "tiny").apply { color = gCol }).left().expandX()
            tile.add(Label("${mon.level}", game.skin, "tiny").apply { color = Color.WHITE }).right()
            tile.addListener(object : ClickListener() {
                override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        tile.background = game.skin.getDrawable("slate-slot-hover")
                        tooltips?.showAbove(tile, buildPcTooltip(mon))
                    }
                }
                override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(tile))) {
                        tile.background = game.skin.getDrawable(if (inspected?.id == mon.id) "slate-slot-hover" else if (loc == "graveyard") "card-crimson" else "slate-slot")
                        tooltips?.hideIfAnchor(tile)
                    }
                }
                override fun clicked(event: InputEvent?, x: Float, y: Float) {
                    game.audio.playSfx("blip", 0.55f)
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
                val active = !showGraveyard && boxPage == p
                val b = TextButton("C${p + 1}", game.skin, if (active) "accent" else "default")
                b.addListener(click { showGraveyard = false; boxPage = p; renderCenter() })
                tabs.add(b).width(44f).height(26f).padRight(5f)
            }
            val gBtn = TextButton("Cementerio (${pc.graveyardCount})", game.skin, if (showGraveyard) "danger" else "default")
            gBtn.addListener(click { showGraveyard = true; renderCenter() })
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
                grid.add(Label(if (showGraveyard) "Sin caídos en el cementerio." else "Caja vacía.", game.skin, "muted")).pad(20f)
            } else {
                val loc = if (showGraveyard) "graveyard" else "pc"
                sourceList.forEachIndexed { idx, mon ->
                    grid.add(makeMonTile(mon, loc)).size(62f, 60f).padRight(5f).padBottom(5f)
                    if ((idx + 1) % 6 == 0) grid.row()
                }
            }
            centerHolder.add(ScrollPane(grid, game.skin).apply { setScrollingDisabled(true, false) }).size(406f, 310f)
        }

        fun renderPartyCol() {
            partyColHolder.clear()
            partyColHolder.add(Label("Equipo (${pc.partyCount}/6)", game.skin, "tiny").apply { color = UiTheme.textMuted }).center().padBottom(6f).row()
            pc.partyList.forEach { mon ->
                partyColHolder.add(makeMonTile(mon, "party")).size(64f, 52f).padBottom(5f).row()
            }
        }

        searchField.setTextFieldListener { tf, _ ->
            searchQuery = tf.text
            renderCenter()
        }

        val body = Table().apply { pad(12f, 14f, 14f, 14f) }
        body.add(inspectorHolder).width(232f).top().padRight(14f)
        body.add(centerHolder).top().padRight(12f)
        body.add(partyColHolder).width(70f).top()
        win.add(body)
        overlay.add(win).center()

        renderInspector()
        renderCenter()
        renderPartyCol()
        return overlay
    }

    fun buildPokedexModal(
        game: PokemnoGame,
        dex: Pokemno.PokedexState,
        tooltips: FloatingTooltipOverlay? = null,
        onClose: () -> Unit,
    ): Table {
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.65f))
        }
        val win = Table().apply {
            background = game.skin.getDrawable("slate-window")
            pad(0f)
        }
        var searchQuery = ""
        var filterMode = "all" // all | caught | shiny
        val searchField = TextField("", game.skin).apply { messageText = "Buscar Pokémon..." }
        val header = Table().apply {
            background = game.skin.getDrawable("steel-header")
            pad(8f, 14f, 8f, 10f)
            UiTheme.iconImage("pokeball", UiTheme.amber)?.let { add(it).size(18f).padRight(8f) }
            add(Label("Pokédex Nacional", game.skin, "medium").apply { color = Color.WHITE }).expandX().left()
            add(searchField).width(190f).height(26f).padRight(10f)
            val closeBtn = UiTheme.transparentIconButton(game.skin, "close", Color.WHITE)
            closeBtn.addListener(click { tooltips?.hide(); onClose() })
            add(closeBtn).size(26f)
        }
        win.add(header).expandX().fillX().row()

        val body = Table().apply { pad(12f, 14f, 14f, 14f) }
        val filterRow = Table().apply { left().padBottom(8f) }
        val gridHolder = Table()

        fun renderDexGrid() {
            tooltips?.hide()
            gridHolder.clear()
            val q = searchQuery.trim().lowercase()
            val entries = dex.entriesList.filter { e ->
                val matchesQ = q.isEmpty() || e.name.lowercase().contains(q) || e.speciesId.toString().contains(q)
                val matchesF = when (filterMode) {
                    "caught" -> e.caught
                    "shiny" -> e.shinyCaught
                    else -> true
                }
                matchesQ && matchesF
            }
            val grid = Table().apply { top().left() }
            if (entries.isEmpty()) {
                grid.add(Label("No hay registros que coincidan.", game.skin, "muted")).pad(20f)
            } else {
                entries.forEachIndexed { idx, entry ->
                    val styleBg = when {
                        entry.shinyCaught -> "dex-shiny"
                        entry.caught -> "dex-caught"
                        else -> "dex-seen"
                    }
                    val tile = Table().apply {
                        background = game.skin.getDrawable(styleBg)
                        pad(4f)
                        touchable = Touchable.enabled
                    }
                    game.loadPokemonSprite(entry.speciesId, "icon", entry.shinyCaught)?.let {
                        tile.add(Image(it).apply { setScaling(Scaling.fit) }).size(36f).row()
                    }
                    tile.add(Label(entry.speciesId.toString().padStart(3, '0'), game.skin, "tiny").apply {
                        color = if (entry.shinyCaught) UiTheme.gold else Color.WHITE
                    })
                    tile.addListener(object : ClickListener() {
                        override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                            if (pointer == -1) {
                                val tip = FloatingTooltipOverlay.buildPaperCard(game.skin, 195f) { inner ->
                                    inner.add(Label("#${entry.speciesId.toString().padStart(3, '0')} ${entry.name}", game.skin, "paper-bold")).row()
                                    if (entry.typesCount > 0) {
                                        inner.add(Label(entry.typesList.joinToString(" / "), game.skin, "paper")).row()
                                    }
                                    val st = when {
                                        entry.shinyCaught -> "Capturado ★ Variocolor"
                                        entry.caught -> "Capturado"
                                        else -> "Visto"
                                    }
                                    inner.add(Label(st, game.skin, "paper-muted"))
                                }
                                tooltips?.showAbove(tile, tip)
                            }
                        }
                        override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                            if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(tile))) {
                                tooltips?.hideIfAnchor(tile)
                            }
                        }
                    })
                    grid.add(tile).size(62f, 58f).padRight(5f).padBottom(5f)
                    if ((idx + 1) % 9 == 0) grid.row()
                }
            }
            gridHolder.add(ScrollPane(grid, game.skin).apply { setScrollingDisabled(true, false) }).size(612f, 300f)
        }

        val fBtns = mutableListOf<Pair<String, TextButton>>()
        listOf("all" to "Todos (${dex.entriesCount})", "caught" to "Capturados (${dex.totalCaught})", "shiny" to "Shiny (${dex.totalShiny})").forEach { (k, lbl) ->
            val b = TextButton(lbl, game.skin, if (k == filterMode) "accent" else "default")
            fBtns.add(k to b)
            b.addListener(click {
                filterMode = k
                fBtns.forEach { (bk, tb) -> tb.style = game.skin.get(if (bk == filterMode) "accent" else "default", TextButton.TextButtonStyle::class.java) }
                renderDexGrid()
            })
            filterRow.add(b).height(26f).padRight(6f)
        }

        searchField.setTextFieldListener { tf, _ ->
            searchQuery = tf.text
            renderDexGrid()
        }

        body.add(filterRow).left().row()
        body.add(gridHolder).padBottom(10f).row()

        // Footer progress bars (PokeMMO style)
        val footer = Table()
        fun progBox(lbl: String, num: Int, maxVal: Int, col: Color): Table {
            val t = Table()
            t.add(Label("$lbl: $num / $maxVal", game.skin, "tiny").apply { color = UiTheme.textSecondary }).left().padBottom(3f).row()
            val ratio = (num.toFloat() / maxVal.coerceAtLeast(1).toFloat()).coerceIn(0f, 1f)
            val bar = Table().apply { background = UiTheme.solidDrawable(Color(0.06f, 0.08f, 0.11f, 0.9f)) }
            bar.add(Table().apply { background = UiTheme.solidDrawable(col) }).width(188f * ratio).height(6f)
            bar.add().width(188f * (1f - ratio)).height(6f)
            t.add(bar).left()
            return t
        }
        footer.add(progBox("Vistos", dex.totalSeen, 1025, Color.WHITE)).padRight(18f)
        footer.add(progBox("Capturados", dex.totalCaught, 1025, Color.valueOf("4ADE80"))).padRight(18f)
        footer.add(progBox("Shiny", dex.totalShiny, 1025, UiTheme.gold))
        body.add(footer).left()

        win.add(body)
        overlay.add(win).center()
        renderDexGrid()
        return overlay
    }

    fun buildProfileModal(
        game: PokemnoGame,
        profile: Pokemno.TrainerProfile,
        onClose: () -> Unit,
    ): Table {
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.65f))
        }
        val win = Table().apply {
            background = game.skin.getDrawable("slate-window")
            pad(0f)
        }
        val header = Table().apply {
            background = game.skin.getDrawable("steel-header")
            pad(10f, 16f, 10f, 12f)
            add(Label(profile.username, game.skin, "subtitle").apply { color = Color.WHITE }).expandX().left()
            add(Label("TARJETA DE ENTRENADOR · HOENN", game.skin, "tiny").apply { color = UiTheme.gold }).padRight(12f)
            val closeBtn = UiTheme.transparentIconButton(game.skin, "close", Color.WHITE)
            closeBtn.addListener(click(onClose))
            add(closeBtn).size(26f)
        }
        win.add(header).expandX().fillX().row()

        val body = Table().apply { pad(18f, 20f, 14f, 20f) }
        val avFrame = Table().apply {
            background = game.skin.getDrawable("slate-slot")
            pad(16f, 20f, 16f, 20f)
        }
        game.avatars.getFrame(profile.avatar, Pokemno.Direction.DIRECTION_DOWN, 0)?.let { frame ->
            avFrame.add(Image(TextureRegionDrawable(frame)).apply { setScaling(Scaling.fit) }).size(88f, 136f)
        }
        val info = Table().apply { defaults().left().padBottom(9f) }
        info.add(Label("Pokédex: ${profile.caughtCount} capturados (${profile.seenCount} vistos)", game.skin, "medium")).row()
        info.add(Label("Dinero: $${profile.money}", game.skin, "medium").apply { color = UiTheme.gold }).row()
        info.add(Label("Variocolor (Shiny): ${profile.shinyCount}", game.skin, "small").apply { color = UiTheme.amber }).row()
        val levelCaps = intArrayOf(15, 20, 24, 30, 34, 38, 45, 50, 100)
        val capLvl = levelCaps[profile.badgesCount.coerceIn(0, 8)]
        info.add(Label("Límite de Nivel (Obediencia): Nv. $capLvl", game.skin, "small").apply { color = UiTheme.accentHover }).row()
        info.add(Label("Medallas de Hoenn: ${profile.badgesCount} / 8", game.skin, "small").apply { color = UiTheme.textSecondary }).row()

        val topContent = Table()
        topContent.add(avFrame).padRight(22f)
        topContent.add(info).width(310f).top()
        body.add(topContent).padBottom(14f).row()

        // Physical 8-Badge Case strip along the bottom (PokeMMO style!)
        val badgeCase = Table().apply {
            background = game.skin.getDrawable("steel-header")
            pad(8f, 10f, 8f, 10f)
        }
        for (i in 0 until 8) {
            val badge = profile.badgesList.getOrNull(i)
            val slot = Table().apply {
                background = game.skin.getDrawable(if (badge != null) "dex-caught" else "slate-slot")
                pad(4f)
            }
            if (badge != null) {
                UiTheme.iconImage("sparkle", UiTheme.gold)?.let { slot.add(it).size(18f).row() }
                slot.add(Label(badge.name.removePrefix("Medalla ").take(7), game.skin, "tiny").apply { color = Color.WHITE })
            } else {
                slot.add(Label("—", game.skin, "tiny").apply { color = UiTheme.textMuted })
            }
            badgeCase.add(slot).size(52f, 44f).padRight(if (i < 7) 6f else 0f)
        }
        body.add(badgeCase).expandX().fillX()
        win.add(body)
        overlay.add(win).center()
        return overlay
    }

    fun buildPvpChallengeModal(
        skin: Skin,
        chal: Pokemno.PvpChallenge,
        onAccept: () -> Unit,
        onDecline: () -> Unit,
    ): Table {
        val (root, win) = overlay(skin, "Desafío PvP", "sword", onDecline)
        win.add(Label("${chal.fromUsername} te ha desafiado a un combate amistoso.", skin)).padBottom(16f).row()
        val row = Table()
        val noBtn = TextButton("Rechazar", skin, "ghost")
        val yesBtn = TextButton("Aceptar", skin, "primary")
        noBtn.addListener(click(onDecline))
        yesBtn.addListener(click(onAccept))
        row.add(noBtn).width(120f).height(36f).padRight(10f)
        row.add(yesBtn).width(120f).height(36f)
        win.add(row)
        return root
    }

    fun buildMoveLearnModal(
        game: PokemnoGame,
        prompt: Pokemno.MoveLearnPrompt,
        onChoose: (Int) -> Unit,
    ): Table {
        val (root, win) = overlay(
            game.skin,
            "${prompt.pokemonName} quiere aprender ${prompt.moveName}",
            "sparkle",
            onClose = { onChoose(-1) },
        )
        val infoRow = Table().apply { padBottom(12f) }
        UiTheme.typeBadgeTexture(prompt.moveType)?.let {
            infoRow.add(Image(it).apply { setScaling(Scaling.fit) }).size(56f, 24f).padRight(8f)
        }
        val pwrTxt = if (prompt.power > 0) "Potencia ${prompt.power}" else "Estado"
        infoRow.add(Label("${prompt.moveName}  ·  $pwrTxt", game.skin, "medium"))
        win.add(infoRow).left().row()
        win.add(Label("Elige qué movimiento reemplazar:", game.skin, "muted")).left().padBottom(10f).row()

        prompt.currentMovesList.forEach { mv ->
            val btn = TextButton("${mv.name}  (${mv.moveType} · PP ${mv.pp}/${mv.maxPp})", game.skin, "default")
            btn.addListener(click { onChoose(mv.slot) })
            win.add(btn).width(420f).height(38f).padBottom(6f).row()
        }
        val skip = TextButton("No aprender ${prompt.moveName}", game.skin, "ghost")
        skip.addListener(click { onChoose(-1) })
        win.add(skip).width(260f).height(34f).padTop(8f)
        return root
    }

    fun buildPartyPickerModal(
        game: PokemnoGame,
        title: String,
        actionLabel: String,
        onPick: (Pokemno.PokemonView) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val (root, win) = overlay(game.skin, title, "party", onClose)
        val list = Table().apply { top().left() }
        game.state.party.forEach { mon ->
            val row = Table(game.skin).apply {
                background = game.skin.getDrawable("card")
                pad(8f, 12f, 8f, 12f)
            }
            game.loadPokemonSprite(mon.speciesId, "icon")?.let {
                row.add(Image(it).apply { setScaling(Scaling.fit) }).size(40f).padRight(10f)
            }
            val held = if (mon.heldItemId.isNotBlank()) " · Equipado" else ""
            row.add(Label("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}$held", game.skin, "medium")).expandX().left()
            val pick = TextButton(actionLabel, game.skin, "primary")
            pick.addListener(click { onPick(mon) })
            row.add(pick).width(92f).height(30f)
            list.add(row).expandX().fillX().padBottom(6f).row()
        }
        win.add(ScrollPane(list, game.skin).apply { setScrollingDisabled(true, false) }).size(460f, 260f)
        return root
    }

    fun buildPlayersOnlineModal(
        game: PokemnoGame,
        onChallengePvp: (String) -> Unit,
        onTrade: (String) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val (root, win) = overlay(game.skin, "Entrenadores en el mapa", "users", onClose)
        val peers = game.state.remotePlayers.values.filter { it.mapId == game.state.mapId }
        val list = Table().apply { top().left() }
        if (peers.isEmpty()) {
            list.add(Label("No hay otros jugadores en este mapa ahora mismo.", game.skin, "muted")).pad(18f)
        } else {
            peers.forEach { rp ->
                val row = Table(game.skin).apply {
                    background = game.skin.getDrawable("card")
                    pad(10f, 14f, 10f, 14f)
                }
                game.avatars.getFrame(rp.avatar, Pokemno.Direction.DIRECTION_DOWN, 0)?.let { frame ->
                    row.add(Image(TextureRegionDrawable(frame)).apply { setScaling(Scaling.fit) }).size(34f, 48f).padRight(10f)
                }
                row.add(Label(rp.username, game.skin, "medium")).expandX().left()
                val pvpBtn = TextButton("PvP", game.skin, "warning")
                val trBtn = TextButton("Cambiar", game.skin, "primary")
                pvpBtn.addListener(click { onChallengePvp(rp.userId) })
                trBtn.addListener(click { onTrade(rp.userId) })
                row.add(pvpBtn).width(70f).height(30f).padRight(6f)
                row.add(trBtn).width(84f).height(30f)
                list.add(row).expandX().fillX().padBottom(8f).row()
            }
        }
        win.add(ScrollPane(list, game.skin).apply { setScrollingDisabled(true, false) }).size(480f, 260f)
        return root
    }

    fun buildTradeInviteModal(
        skin: Skin,
        inv: Pokemno.TradeInvite,
        onAccept: () -> Unit,
        onDecline: () -> Unit,
    ): Table {
        val (root, win) = overlay(skin, "Solicitud de intercambio", "refresh", onDecline)
        win.add(Label("${inv.fromUsername} quiere intercambiar Pokémon contigo.", skin)).padBottom(16f).row()
        val row = Table()
        val noBtn = TextButton("Rechazar", skin, "ghost")
        val yesBtn = TextButton("Aceptar", skin, "primary")
        noBtn.addListener(click(onDecline))
        yesBtn.addListener(click(onAccept))
        row.add(noBtn).width(120f).height(36f).padRight(10f)
        row.add(yesBtn).width(120f).height(36f)
        win.add(row)
        return root
    }

    fun buildTradeModal(
        game: PokemnoGame,
        tr: Pokemno.TradeState,
        onSelectMon: (String) -> Unit,
        onConfirm: () -> Unit,
        onCancel: () -> Unit,
    ): Table {
        val (root, win) = overlay(game.skin, "Intercambio con ${tr.partnerUsername}", "refresh", onCancel)
        val offersRow = Table()

        fun offerBox(title: String, mon: Pokemno.PokemonView?, confirmed: Boolean): Table {
            val box = Table(game.skin).apply {
                background = game.skin.getDrawable(if (confirmed) "card-accent" else "card")
                pad(14f)
            }
            box.add(Label(title, game.skin, "tiny")).padBottom(6f).row()
            if (mon != null && mon.speciesId > 0) {
                game.loadPokemonSprite(mon.speciesId, "front", mon.isShiny)?.let {
                    box.add(Image(it).apply { setScaling(Scaling.fit) }).size(88f).padBottom(6f).row()
                }
                box.add(Label("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}", game.skin, "medium")).row()
            } else {
                box.add(Label("Sin selección", game.skin, "muted")).height(106f).row()
            }
            val statusTxt = if (confirmed) "Confirmado" else "Esperando..."
            box.add(Label(statusTxt, game.skin, "tiny").apply {
                color = if (confirmed) UiTheme.accentHover else UiTheme.textMuted
            }).padTop(6f)
            return box
        }

        offersRow.add(offerBox("Tu oferta", if (tr.hasMyOffer()) tr.myOffer else null, tr.myConfirmed)).width(230f).padRight(16f)
        offersRow.add(offerBox("Oferta de ${tr.partnerUsername}", if (tr.hasPartnerOffer()) tr.partnerOffer else null, tr.partnerConfirmed)).width(230f)
        win.add(offersRow).padBottom(14f).row()

        win.add(Label("Elige un Pokémon de tu equipo para ofrecer:", game.skin, "muted")).left().padBottom(6f).row()
        val partyRow = Table()
        tr.myPartyList.forEach { mon ->
            val selected = tr.hasMyOffer() && tr.myOffer.id == mon.id
            val btn = TextButton("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}", game.skin, if (selected) "primary" else "ghost")
            btn.addListener(click { onSelectMon(mon.id) })
            partyRow.add(btn).height(30f).padRight(6f).padBottom(4f)
        }
        win.add(partyRow).left().padBottom(14f).row()

        val footer = Table()
        val cancelBtn = TextButton("Cancelar", game.skin, "danger")
        val confirmBtn = TextButton(if (tr.myConfirmed) "Confirmado" else "Confirmar", game.skin, "primary").apply {
            isDisabled = tr.myConfirmed || !tr.hasMyOffer() || !tr.hasPartnerOffer()
        }
        cancelBtn.addListener(click(onCancel))
        confirmBtn.addListener(click(onConfirm))
        footer.add(cancelBtn).width(120f).height(36f).padRight(10f)
        footer.add(confirmBtn).width(140f).height(36f)
        win.add(footer).right()
        return root
    }
}
