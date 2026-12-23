package com.pokemno.client.feature.party

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Stack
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
    val FIELD_KEY_ITEMS: Set<String> = setOf(
        "ITEM_MACH_BIKE",
        "ITEM_ACRO_BIKE",
        "ITEM_OLD_ROD",
        "ITEM_GOOD_ROD",
        "ITEM_SUPER_ROD",
        "ITEM_TOWN_MAP",
    )

    fun isHotbarRegistrable(item: Pokemno.ItemView): Boolean =
        item.itemId in FIELD_KEY_ITEMS || (item.usableOverworld && !item.isTm && item.category != "tm")

    fun build(
        skin: Skin,
        state: GameState,
        audio: AudioManager,
        tooltips: FloatingTooltipOverlay,
        onUseItem: (Pokemno.ItemView) -> Unit,
        onEquipItem: (Pokemno.ItemView) -> Unit,
        onRegisterHotbar: (itemId: String, slotIndex: Int) -> Unit = { _, _ -> },
        onUnregisterHotbar: (slotIndex: Int) -> Unit = {},
        onClose: () -> Unit,
    ): Table {
        val uiSkin = skin
        var selectedTab = "items"
        var selectedItem: Pokemno.ItemView? = null
        var pickingHotbarSlot = false
        var searchQuery = ""
        var activeScrollPane: ScrollPane? = null
        var savedScrollY = 0f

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

        lateinit var renderGridFn: () -> Unit

        fun updateActionBar() {
            actionBar.clear()
            val it = selectedItem
            if (it == null) {
                actionBar.add(Label("Pasa el ratón para ver detalles · Haz clic en un objeto para usarlo, equiparlo o registrarlo.", uiSkin, "tiny").apply {
                    color = UiTheme.textMuted
                }).left().expandX()
                return
            }
            UiTheme.itemIcon(it.itemId)?.let { tex ->
                actionBar.add(Image(tex).apply { setScaling(Scaling.fit) }).size(28f).padRight(8f)
            }
            val regSlot = state.hotbarSlots.indexOf(it.itemId)
            val slotTag = if (regSlot >= 0) "  [${regSlot + 1}]" else ""
            val info = Table()
            val titleRow = Table().apply { left() }
            titleRow.add(Label("${it.name}  (x${it.quantity})", uiSkin, "medium")).left()
            if (slotTag.isNotEmpty()) {
                titleRow.add(Label(slotTag, uiSkin, "tiny").apply { color = UiTheme.accentHover }).padLeft(4f)
            }
            info.add(titleRow).left().row()
            val maxDesc = if (pickingHotbarSlot) 34 else 52
            val cleanDesc = it.description.replace('\n', ' ')
            val descTxt = if (cleanDesc.length > maxDesc) cleanDesc.take(maxDesc - 1) + "…" else cleanDesc
            info.add(Label(descTxt, uiSkin, "tiny").apply { color = UiTheme.textMuted }).left()
            actionBar.add(info).expandX().left().padRight(8f)

            val isFieldKey = it.itemId in FIELD_KEY_ITEMS
            if (!pickingHotbarSlot) {
                when {
                    isFieldKey -> {
                        val b = TextButton("Usar", uiSkin, "primary")
                        b.addListener(ModalChrome.click { tooltips.hide(); onUseItem(it) })
                        actionBar.add(b).width(78f).height(30f)
                    }
                    state.party.isNotEmpty() && (it.isTm || it.category == "tm") -> {
                        val b = TextButton("Enseñar", uiSkin, "accent")
                        b.addListener(ModalChrome.click { tooltips.hide(); onUseItem(it) })
                        actionBar.add(b).width(88f).height(30f)
                    }
                    state.party.isNotEmpty() && it.isEvoStone -> {
                        val b = TextButton("Evolucionar", uiSkin, "warning")
                        b.addListener(ModalChrome.click { tooltips.hide(); onUseItem(it) })
                        actionBar.add(b).width(98f).height(30f)
                    }
                    state.party.isNotEmpty() && it.usableOverworld -> {
                        val b = TextButton("Usar", uiSkin, "primary")
                        b.addListener(ModalChrome.click { tooltips.hide(); onUseItem(it) })
                        actionBar.add(b).width(78f).height(30f)
                    }
                    state.party.isNotEmpty() && (it.equippable || it.isMegaStone) -> {
                        val b = TextButton("Equipar", uiSkin, if (it.isMegaStone) "mega" else "accent")
                        b.addListener(ModalChrome.click { tooltips.hide(); onEquipItem(it) })
                        actionBar.add(b).width(88f).height(30f)
                    }
                }
            }

            if (isHotbarRegistrable(it)) {
                if (regSlot >= 0) {
                    val unregBtn = TextButton("Quitar [ ${regSlot + 1} ]", uiSkin, "default")
                    unregBtn.addListener(ModalChrome.click {
                        audio.playSfx("blip", 0.65f)
                        pickingHotbarSlot = false
                        onUnregisterHotbar(regSlot)
                        renderGridFn()
                        updateActionBar()
                    })
                    actionBar.add(unregBtn).width(102f).height(30f).padLeft(6f)
                } else if (!pickingHotbarSlot) {
                    val regBtn = TextButton("Registrar", uiSkin, "default")
                    regBtn.addListener(ModalChrome.click {
                        audio.playSfx("blip", 0.65f)
                        pickingHotbarSlot = true
                        updateActionBar()
                    })
                    actionBar.add(regBtn).width(88f).height(30f).padLeft(6f)
                } else {
                    actionBar.add(Label("Slot:", uiSkin, "tiny").apply { color = UiTheme.textSecondary }).padRight(4f)
                    for (s in 0 until 5) {
                        val occupied = state.hotbarSlots.getOrNull(s).orEmpty().isNotBlank()
                        val slotBtn = TextButton("${s + 1}", uiSkin, if (occupied) "accent" else "default")
                        slotBtn.addListener(ModalChrome.click {
                            audio.playSfx("click")
                            pickingHotbarSlot = false
                            onRegisterHotbar(it.itemId, s)
                            renderGridFn()
                            updateActionBar()
                        })
                        actionBar.add(slotBtn).width(28f).height(28f).padRight(3f)
                    }
                    val cancelBtn = TextButton("×", uiSkin, "ghost")
                    cancelBtn.addListener(ModalChrome.click {
                        pickingHotbarSlot = false
                        updateActionBar()
                    })
                    actionBar.add(cancelBtn).width(26f).height(28f)
                }
            }
        }

        fun buildItemTooltip(it: Pokemno.ItemView): Table = FloatingTooltipOverlay.buildPaperCard(uiSkin, 250f) { inner ->
            inner.add(Label(it.name, uiSkin, "paper-bold")).left().padBottom(4f).row()
            val regSlot = state.hotbarSlots.indexOf(it.itemId)
            if (regSlot >= 0) {
                inner.add(Label("Registrado en acceso rápido [${regSlot + 1}]", uiSkin, "paper-bold").apply {
                    color = UiTheme.paperBorder
                }).left().padBottom(4f).row()
            }
            inner.add(FloatingTooltipOverlay.paperSeparator(uiSkin, 240f)).padBottom(5f).row()
            if (it.buyPrice > 0) inner.add(Label("Precio: $${it.buyPrice}", uiSkin, "paper")).left().row()
            if (it.sellPrice > 0) inner.add(Label("Venta: $${it.sellPrice}", uiSkin, "paper")).left().row()
            if (it.isBall && it.catchMult > 0f) {
                inner.add(Label("Ratio de captura: ${it.catchMult}×", uiSkin, "paper-bold")).left().padTop(2f).row()
            }
            if (it.description.isNotBlank()) {
                inner.add(FloatingTooltipOverlay.paperSeparator(uiSkin, 240f)).padTop(4f).padBottom(5f).row()
                inner.add(Label(it.description, uiSkin, "paper").apply { setWrap(true) }).width(240f).left()
            }
        }

        fun renderGrid() {
            tooltips.hide()
            activeScrollPane?.let { savedScrollY = it.scrollY }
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
                content.add(Label("No hay objetos en esta sección.", uiSkin, "muted")).pad(20f)
            } else if (selectedTab == "tm") {
                val hms = filtered.filter { it.itemId.startsWith("ITEM_HM") }
                val tms = filtered.filter { !it.itemId.startsWith("ITEM_HM") }
                fun addDiscSection(title: String, items: List<Pokemno.ItemView>) {
                    if (items.isEmpty()) return
                    content.add(Label(title, uiSkin, "small").apply { color = UiTheme.textSecondary }).left().colspan(2).padTop(4f).padBottom(6f).row()
                    items.forEachIndexed { idx, it ->
                        val cell = Table().apply {
                            background = uiSkin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                            pad(6f, 10f, 6f, 10f)
                            touchable = Touchable.enabled
                        }
                        UiTheme.itemIcon(it.itemId)?.let { tex ->
                            cell.add(Image(tex).apply { setScaling(Scaling.fit) }).size(24f).padRight(8f)
                        }
                        cell.add(Label("${it.quantity}×  ${it.name}", uiSkin, "small")).expandX().left()
                        cell.addListener(object : ClickListener() {
                            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                                if (pointer == -1) {
                                    cell.background = uiSkin.getDrawable("slate-slot-hover")
                                    tooltips.showAbove(cell, buildItemTooltip(it))
                                }
                            }
                            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                                    cell.background = uiSkin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                                    tooltips.hideIfAnchor(cell)
                                }
                            }
                            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                                audio.playSfx("blip", 0.6f)
                                selectedItem = it
                                pickingHotbarSlot = false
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
                        content.add(Label(sectionTitle, uiSkin, "small").apply { color = UiTheme.textSecondary }).left().padTop(4f).padBottom(6f).row()
                    }
                    val grid = Table().apply { left() }
                    list.forEachIndexed { idx, it ->
                        val regSlot = state.hotbarSlots.indexOf(it.itemId)
                        val tileStack = Stack().apply { touchable = Touchable.enabled }
                        val tile = Table().apply {
                            background = uiSkin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                            pad(6f, 4f, 4f, 4f)
                            touchable = Touchable.disabled
                        }
                        val tex = UiTheme.itemIcon(it.itemId)
                        if (tex != null) tile.add(Image(tex).apply { setScaling(Scaling.fit) }).size(30f).row()
                        else UiTheme.iconImage("pokeball", UiTheme.textMuted)?.let { img -> tile.add(img).size(24f).row() }
                        tile.add(Label("x${it.quantity}", uiSkin, "tiny").apply { color = Color.WHITE }).padTop(2f)
                        tileStack.add(tile)
                        if (regSlot >= 0) {
                            val badgeLayer = Table().apply {
                                top().left()
                                padTop(2f).padLeft(4f)
                                touchable = Touchable.disabled
                            }
                            badgeLayer.add(Label("[${regSlot + 1}]", uiSkin, "tiny").apply { color = UiTheme.accentHover })
                            tileStack.add(badgeLayer)
                        }
                        tileStack.addListener(object : ClickListener() {
                            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                                if (pointer == -1) {
                                    tile.background = uiSkin.getDrawable("slate-slot-hover")
                                    tooltips.showAbove(tileStack, buildItemTooltip(it))
                                }
                            }
                            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(tileStack))) {
                                    tile.background = uiSkin.getDrawable(if (selectedItem?.itemId == it.itemId) "slate-slot-hover" else "slate-slot")
                                    tooltips.hideIfAnchor(tileStack)
                                }
                            }
                            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                                audio.playSfx("blip", 0.6f)
                                selectedItem = it
                                pickingHotbarSlot = false
                                renderGridFn()
                                updateActionBar()
                            }
                        })
                        grid.add(tileStack).size(56f, 58f).padRight(6f).padBottom(6f)
                        if ((idx + 1) % 9 == 0) grid.row()
                    }
                    content.add(grid).left().padBottom(8f).row()
                }
            }
            val sp = ScrollPane(content, uiSkin).apply { setScrollingDisabled(true, false) }
            gridHolder.add(sp).size(580f, 305f)
            sp.layout()
            sp.scrollY = savedScrollY
            sp.updateVisualScroll()
            activeScrollPane = sp
        }
        renderGridFn = ::renderGrid

        val tabs = listOf("items" to "Objetos", "medicine" to "Medicina", "ball" to "Balls", "tm" to "MT / MO", "key" to "Clave", "all" to "Todo")
        val tabBtns = mutableListOf<Pair<String, TextButton>>()
        tabs.forEach { (key, lbl) ->
            val btn = TextButton(lbl, uiSkin, if (key == selectedTab) "accent" else "ghost")
            tabBtns.add(key to btn)
            btn.addListener(ModalChrome.click {
                selectedTab = key
                selectedItem = null
                pickingHotbarSlot = false
                savedScrollY = 0f
                activeScrollPane = null
                tabBtns.forEach { (k, tb) ->
                    tb.style = uiSkin.get(if (k == selectedTab) "accent" else "ghost", TextButton.TextButtonStyle::class.java)
                }
                renderGrid()
                updateActionBar()
            })
            tabsRow.add(btn).height(28f).padRight(6f)
        }

        searchField.setTextFieldListener { tf, _ ->
            searchQuery = tf.text
            savedScrollY = 0f
            activeScrollPane = null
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
