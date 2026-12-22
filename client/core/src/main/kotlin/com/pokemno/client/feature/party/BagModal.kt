package com.pokemno.client.feature.party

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
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** Bag modal with folder tabs, search bar, compact icon grids, and white paper tooltips. */
object BagModal {
    fun build(
        skin: Skin,
        state: GameState,
        audio: AudioManager,
        tooltips: FloatingTooltipOverlay,
        onUseItem: (Pokemno.ItemView) -> Unit,
        onEquipItem: (Pokemno.ItemView) -> Unit,
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        var selectedTab = "items"
        var selectedItem: Pokemno.ItemView? = null
        var searchQuery = ""

        val searchField = TextField("", uiSkin).apply { messageText = "Buscar objeto..." }
        val (root, win) = ModalChrome.slateWindow(uiSkin, "Mochila  ·  $${state.money}", "bag", {
            tooltips.hide()
            onClose()
        }, headerRight = Table().apply { add(searchField).width(190f).height(26f) })

        val tabsRow = Table().apply { left() }
        val gridHolder = Table()
        val actionBar = Table().apply {
            background = uiSkin.getDrawable("slate-slot")
            pad(8f, 12f, 8f, 12f)
        }

        fun updateActionBar() {
            actionBar.clear()
            val it = selectedItem
            if (it == null) {
                actionBar.add(Label("Pasa el ratón para ver detalles · Haz clic en un objeto para usarlo o equiparlo.", skin, "tiny").apply {
                    color = UiTheme.textMuted
                }).left().expandX()
                return
            }
            UiTheme.itemIcon(it.itemId)?.let { tex ->
                actionBar.add(Image(tex).apply { setScaling(Scaling.fit) }).size(28f).padRight(8f)
            }
            val info = Table()
            info.add(Label("${it.name}  (x${it.quantity})", skin, "medium")).left().row()
            info.add(Label(it.description.take(78), skin, "tiny").apply { color = UiTheme.textMuted }).left()
            actionBar.add(info).expandX().left().padRight(10f)

            val isFieldKey = it.itemId in setOf("ITEM_OLD_ROD", "ITEM_GOOD_ROD", "ITEM_SUPER_ROD", "ITEM_MACH_BIKE", "ITEM_ACRO_BIKE")
            when {
                isFieldKey -> {
                    val b = TextButton("Usar", skin, "primary")
                    b.addListener(ModalChrome.click { tooltips.hide(); onUseItem(it) })
                    actionBar.add(b).width(92f).height(30f)
                }
                state.party.isNotEmpty() && (it.isTm || it.category == "tm") -> {
                    val b = TextButton("Enseñar", skin, "accent")
                    b.addListener(ModalChrome.click { tooltips.hide(); onUseItem(it) })
                    actionBar.add(b).width(96f).height(30f)
                }
                state.party.isNotEmpty() && it.isEvoStone -> {
                    val b = TextButton("Evolucionar", skin, "warning")
                    b.addListener(ModalChrome.click { tooltips.hide(); onUseItem(it) })
                    actionBar.add(b).width(108f).height(30f)
                }
                state.party.isNotEmpty() && it.usableOverworld -> {
                    val b = TextButton("Usar", skin, "primary")
                    b.addListener(ModalChrome.click { tooltips.hide(); onUseItem(it) })
                    actionBar.add(b).width(92f).height(30f)
                }
                state.party.isNotEmpty() && (it.equippable || it.isMegaStone) -> {
                    val b = TextButton("Equipar", skin, if (it.isMegaStone) "mega" else "accent")
                    b.addListener(ModalChrome.click { tooltips.hide(); onEquipItem(it) })
                    actionBar.add(b).width(96f).height(30f)
                }
            }
        }

        fun buildItemTooltip(it: Pokemno.ItemView): Table = FloatingTooltipOverlay.buildPaperCard(skin, 250f) { inner ->
            inner.add(Label(it.name, skin, "paper-bold")).left().padBottom(4f).row()
            inner.add(FloatingTooltipOverlay.paperSeparator(skin, 240f)).padBottom(5f).row()
            if (it.buyPrice > 0) inner.add(Label("Precio: $${it.buyPrice}", skin, "paper")).left().row()
            if (it.sellPrice > 0) inner.add(Label("Venta: $${it.sellPrice}", skin, "paper")).left().row()
            if (it.isBall && it.catchMult > 0f) {
                inner.add(Label("Ratio de captura: ${it.catchMult}×", skin, "paper-bold")).left().padTop(2f).row()
            }
            if (it.description.isNotBlank()) {
                inner.add(FloatingTooltipOverlay.paperSeparator(skin, 240f)).padTop(4f).padBottom(5f).row()
                inner.add(Label(it.description, skin, "paper").apply { setWrap(true) }).width(240f).left()
            }
        }

        fun renderGrid() {
            tooltips.hide()
            gridHolder.clear()
            val q = searchQuery.trim().lowercase()
            val all = state.bag.filter { q.isEmpty() || it.name.lowercase().contains(q) || it.itemId.lowercase().contains(q) }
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
                content.add(Label("No hay objetos en esta sección.", skin, "muted")).pad(20f)
            } else if (selectedTab == "tm") {
                val hms = filtered.filter { it.itemId.startsWith("ITEM_HM") }
                val tms = filtered.filter { !it.itemId.startsWith("ITEM_HM") }
                fun addDiscSection(title: String, items: List<Pokemno.ItemView>) {
                    if (items.isEmpty()) return
                    content.add(Label(title, skin, "small").apply { color = UiTheme.textSecondary }).left().colspan(2).padTop(4f).padBottom(6f).row()
                    items.forEachIndexed { idx, it ->
                        val cell = Table().apply {
                            background = uiSkin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                            pad(6f, 10f, 6f, 10f)
                            touchable = Touchable.enabled
                        }
                        UiTheme.itemIcon(it.itemId)?.let { tex ->
                            cell.add(Image(tex).apply { setScaling(Scaling.fit) }).size(24f).padRight(8f)
                        }
                        cell.add(Label("${it.quantity}×  ${it.name}", skin, "small")).expandX().left()
                        cell.addListener(object : ClickListener() {
                            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                                if (pointer == -1) {
                                    cell.background = skin.getDrawable("slate-slot-hover")
                                    tooltips.showAbove(cell, buildItemTooltip(it))
                                }
                            }
                            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                                    cell.background = skin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                                    tooltips.hideIfAnchor(cell)
                                }
                            }
                            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                                audio.playSfx("blip", 0.6f)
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
                        content.add(Label(sectionTitle, skin, "small").apply { color = UiTheme.textSecondary }).left().padTop(4f).padBottom(6f).row()
                    }
                    val grid = Table().apply { left() }
                    list.forEachIndexed { idx, it ->
                        val tile = Table().apply {
                            background = uiSkin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                            pad(6f, 4f, 4f, 4f)
                            touchable = Touchable.enabled
                        }
                        val tex = UiTheme.itemIcon(it.itemId)
                        if (tex != null) tile.add(Image(tex).apply { setScaling(Scaling.fit) }).size(30f).row()
                        else UiTheme.iconImage("pokeball", UiTheme.textMuted)?.let { img -> tile.add(img).size(24f).row() }
                        tile.add(Label("x${it.quantity}", skin, "tiny").apply { color = Color.WHITE }).padTop(2f)
                        tile.addListener(object : ClickListener() {
                            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                                if (pointer == -1) {
                                    tile.background = skin.getDrawable("slate-slot-hover")
                                    tooltips.showAbove(tile, buildItemTooltip(it))
                                }
                            }
                            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(tile))) {
                                    tile.background = skin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                                    tooltips.hideIfAnchor(tile)
                                }
                            }
                            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                                audio.playSfx("blip", 0.6f)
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
            gridHolder.add(ScrollPane(content, skin).apply { setScrollingDisabled(true, false) }).size(580f, 305f)
        }

        val tabs = listOf("items" to "Objetos", "medicine" to "Medicina", "ball" to "Balls", "tm" to "MT / MO", "key" to "Clave", "all" to "Todo")
        val tabBtns = mutableListOf<Pair<String, TextButton>>()
        tabs.forEach { (key, lbl) ->
            val btn = TextButton(lbl, skin, if (key == selectedTab) "accent" else "ghost")
            tabBtns.add(key to btn)
            btn.addListener(ModalChrome.click {
                selectedTab = key
                selectedItem = null
                tabBtns.forEach { (k, tb) ->
                    tb.style = skin.get(if (k == selectedTab) "accent" else "ghost", TextButton.TextButtonStyle::class.java)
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
}
