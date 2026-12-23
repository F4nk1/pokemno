package com.pokemno.client.feature.world

import com.badlogic.gdx.Input
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Stack
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.ui.TextField
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.scenes.scene2d.utils.DragAndDrop
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.app.AppServices
import com.pokemno.client.feature.party.BagModal
import com.pokemno.client.feature.party.PartyModal
import com.pokemno.client.state.ClientPrefs
import com.pokemno.client.ui.FadeOnHoverContainer
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.ModalChrome
import com.pokemno.client.ui.UiTheme

/** Manages the overworld HUD: top-left info, fading hotbar 1-5, party strip, toasts, chat, and dock. */
internal class WorldHud(
    services: AppServices,
    private val cutscenes: WorldCutscenes,
    private val hudStage: Stage,
    private val tooltips: FloatingTooltipOverlay,
    private val overlay: WorldOverlaySink,
    private val modals: WorldModalRouter,
) {
    private val uiSkin = services.skin
    private val state = services.state
    private val maps = services.maps
    private val assets = services.assets
    private val audio = services.audio
    private val ws = services.ws

    private val mapNameLabel = Label("", uiSkin, "outlined")
    private val subInfoLabel = Label("", uiSkin, "outlined-small")
    private val moneyLabel = Label("", uiSkin, "outlined-small").apply { color = UiTheme.gold }
    private val routeIconImg = Image()
    private val routeTooltipLabel = Label("", uiSkin, "outlined-small")

    private val hotbarContent = Table()
    private val hotbarDnd = DragAndDrop().apply { dragTime = 120 }
    private val partyStripContent = Table()
    private val popovers = WorldPopovers(services, hudStage, tooltips, overlay, modals, ::refreshPartyStrip)

    val activePopover: Actor? get() = popovers.activePopover

    private val chatFeedBox = Table()
    private val chatLinesTable = Table().apply { top().left() }
    var chatOpen = false
        private set
    var chatInputField: TextField? = null
        private set

    fun closePopover() = popovers.close()

    fun build() {
        val root = Table().apply { setFillParent(true) }
        hudStage.addActor(root)

        hudStage.addListener(object : InputListener() {
            override fun touchDown(event: InputEvent?, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                val pop = popovers.activePopover
                if (pop != null && event?.target != null && !event.target.isDescendantOf(pop)) popovers.close()
                return false
            }
        })

        val topBar = Table().apply { pad(12f, 16f, 0f, 16f) }
        val topLeftInfo = Table().apply { left().top() }
        val titleLine = Table().apply { left() }
        routeIconImg.setScaling(Scaling.fit)
        titleLine.add(routeIconImg).size(15f).padRight(6f)
        titleLine.add(mapNameLabel).left()
        topLeftInfo.add(titleLine).left().row()
        topLeftInfo.add(subInfoLabel).left().padTop(1f).row()
        val statusLine = Table().apply { left() }
        statusLine.add(moneyLabel).left().padRight(10f)
        statusLine.add(routeTooltipLabel).left()
        topLeftInfo.add(statusLine).left().padTop(1f)

        val hotbarFade = FadeOnHoverContainer(
            restOpacityProvider = { state.hudRestOpacity },
            forceActive = { popovers.activePopoverKind.startsWith("hotbar") || hotbarDnd.isDragging },
        ).apply {
            background = uiSkin.getDrawable("hud-pill")
            pad(4f, 6f, 4f, 6f)
            add(hotbarContent)
        }
        topBar.add(topLeftInfo).width(340f).left().top()
        topBar.add(hotbarFade).expandX().center().top()
        topBar.add().width(340f)

        val middleRow = Table().apply { pad(0f, 16f, 0f, 14f) }
        middleRow.add().expand().fill()
        val partyFade = FadeOnHoverContainer(
            restOpacityProvider = { state.hudRestOpacity },
            forceActive = { popovers.activePopoverKind.startsWith("party_") },
        ).apply {
            background = uiSkin.getDrawable("hud-pill")
            pad(6f, 5f, 6f, 5f)
            add(partyStripContent)
        }
        middleRow.add(partyFade).right().center()

        val bottomBar = buildBottomBar()
        root.add(topBar).expandX().fillX().top().row()
        root.add(overlay.toastBox).top().center().padTop(6f).row()
        root.add(middleRow).expand().fill().row()
        root.add(bottomBar).expandX().fillX().bottom()

        buildChatBox()
        refreshChatLines()
        refreshHotbar()
        refreshPartyStrip()
    }

    private fun buildBottomBar(): Table {
        val bottomBar = Table().apply { pad(0f, 16f, 12f, 14f) }
        val chatFade = FadeOnHoverContainer(
            restOpacityProvider = { state.hudRestOpacity },
            forceActive = { chatOpen },
        ).apply {
            background = uiSkin.getDrawable("hud-pill")
            pad(4f, 10f, 4f, 10f)
            touchable = Touchable.enabled
            UiTheme.iconImage("chat", UiTheme.textPrimary)?.let { add(it).size(16f).padRight(6f) }
            add(Label("Chat [T]", uiSkin, "tiny").apply { color = Color.WHITE })
        }
        chatFade.addListener(object : ClickListener() {
            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                audio.playSfx("blip", 0.6f)
                toggleChatBox()
            }
        })
        bottomBar.add(chatFade).left().bottom().expandX()

        val dockFade = FadeOnHoverContainer(
            restOpacityProvider = { state.hudRestOpacity },
            forceActive = { popovers.activePopoverKind == "social" || popovers.activePopoverKind == "menu" },
        ).apply {
            background = uiSkin.getDrawable("hud-pill")
            pad(4f, 6f, 4f, 6f)
        }
        dockFade.add(dockIcon("bag", UiTheme.iconIdle, "Mochila", "B") { modals.toggleBagModal() }).size(38f).padRight(2f)
        dockFade.add(dockIcon("sparkle", UiTheme.iconIdle, "Tarjeta de Entrenador", "C") { ws.sendRequestProfile() }).size(38f).padRight(2f)
        dockFade.add(dockIcon("users", UiTheme.iconIdle, "Comunidad y Seguidor", "U") { popovers.toggleSocial(it) }).size(38f).padRight(2f)
        dockFade.add(dockIcon("pokeball", UiTheme.iconIdle, "Pokédex", "N") { ws.sendRequestPokedex() }).size(38f).padRight(2f)
        dockFade.add(dockIcon("settings", UiTheme.iconIdle, "Menú", "Esc") { popovers.toggleMenu(it) }).size(38f)
        bottomBar.add(dockFade).right().bottom()
        return bottomBar
    }

    private fun dockIcon(iconName: String, tint: Color, tipTitle: String, keycap: String, onTap: (Actor) -> Unit): Table {
        val cell = Table().apply {
            background = uiSkin.getDrawable("transparent")
            pad(6f)
            touchable = Touchable.enabled
        }
        val iconImg = UiTheme.iconImage(iconName, tint)
        iconImg?.let { cell.add(it).size(22f) }
        cell.addListener(object : ClickListener() {
            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1) {
                    cell.background = uiSkin.getDrawable("hud-slot-hover")
                    iconImg?.color = UiTheme.iconActive
                    tooltips.showAbove(cell, FloatingTooltipOverlay.buildDarkKeybindPill(uiSkin, tipTitle, keycap))
                }
            }
            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                    cell.background = uiSkin.getDrawable("transparent")
                    iconImg?.color = tint
                    tooltips.hideIfAnchor(cell)
                }
            }
            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                event?.stop()
                tooltips.hide()
                audio.playSfx("click")
                onTap(cell)
            }
        })
        return cell
    }

    private fun buildChatBox() {
        chatFeedBox.apply {
            background = uiSkin.getDrawable("popover-bg")
            pad(10f)
            isVisible = false
            setSize(380f, 190f)
            setPosition(16f, 54f)
        }
        val inputField = TextField("", uiSkin).apply { messageText = "Escribe un mensaje..." }
        chatInputField = inputField
        val sendBtn = TextButton("Enviar", uiSkin, "primary")
        sendBtn.addListener(click {
            val t = inputField.text.trim()
            if (t.isNotEmpty()) {
                ws.sendChat(t)
                inputField.text = ""
            }
        })
        chatFeedBox.add(ModalChrome.scrollable(chatLinesTable, uiSkin)).colspan(2).size(356f, 126f).padBottom(6f).row()
        chatFeedBox.add(inputField).expandX().fillX().height(32f).padRight(6f)
        chatFeedBox.add(sendBtn).width(72f).height(32f)
        hudStage.addActor(chatFeedBox)
    }

    fun updateToast(delta: Float) = overlay.updateToast(delta)

    fun showToast(text: String, seconds: Float = 3.2f) = overlay.showToast(text, seconds)

    fun toggleChatBox() {
        chatOpen = !chatOpen
        chatFeedBox.isVisible = chatOpen
        if (chatOpen) {
            refreshChatLines()
            chatInputField?.let { hudStage.keyboardFocus = it }
        } else {
            hudStage.keyboardFocus = null
        }
    }

    fun refreshChatLines() {
        chatLinesTable.clear()
        val combined = mutableListOf<Pair<String, Color>>()
        state.feedLog.takeLast(4).forEach { combined.add("[Feed] ${it.message}" to UiTheme.gold) }
        state.chatLog.takeLast(8).forEach { combined.add("${it.username}: ${it.text}" to UiTheme.textPrimary) }
        if (combined.isEmpty()) {
            chatLinesTable.add(Label("Sin mensajes todavía.", uiSkin, "tiny")).left()
            return
        }
        combined.forEach { (line, col) ->
            chatLinesTable.add(Label(line, uiSkin, "tiny").apply { color = col; setWrap(true) }).width(340f).left().padBottom(3f).row()
        }
    }

    fun refreshHud() {
        val displayName = state.mapName.ifBlank { maps.metas[state.mapId]?.name ?: state.mapId }
        val phaseTxt = when (state.dayPhase) {
            "night" -> "Noche"
            "dusk" -> "Atardecer"
            else -> "Día"
        }
        mapNameLabel.setText(displayName)
        subInfoLabel.setText("$phaseTxt  ·  ${state.onlineCount} en línea")
        moneyLabel.setText("$${state.money}")

        val meta = maps.metas[state.mapId]
        val isWild = state.isWildMap(maps)
        val isTownOrInterior = meta != null && (meta.isInterior || meta.mapType == "MAP_TYPE_TOWN" || meta.mapType == "MAP_TYPE_CITY")
        val (iconName, tint, labelText) = when {
            !isWild -> Triple("map", UiTheme.accentHover, "Zona segura")
            isTownOrInterior -> Triple("map", UiTheme.blue, "Ciudad · Pesca/Surf")
            state.routeLocked -> Triple("lock", UiTheme.crimson, "Solo Shiny")
            else -> Triple("unlock", UiTheme.blue, "Captura libre")
        }
        UiTheme.icon(iconName)?.let { routeIconImg.drawable = TextureRegionDrawable(it).tint(tint) }
        routeTooltipLabel.setText(labelText)
        routeTooltipLabel.color = tint
        refreshHotbar()
        refreshPartyStrip()
    }

    fun refreshHotbar() {
        if (!state.hotbarInitialized && state.bag.isNotEmpty() && state.hotbarSlots.all { it.isBlank() }) {
            val defaults = mutableListOf<String>()
            listOf("ITEM_MACH_BIKE", "ITEM_ACRO_BIKE")
                .firstOrNull { id -> state.bag.any { it.itemId == id && it.quantity > 0 } }
                ?.let { defaults.add(it) }
            if (state.bag.any { it.itemId == "ITEM_TOWN_MAP" && it.quantity > 0 }) {
                defaults.add("ITEM_TOWN_MAP")
            }
            listOf("ITEM_SUPER_ROD", "ITEM_GOOD_ROD", "ITEM_OLD_ROD")
                .firstOrNull { id -> state.bag.any { it.itemId == id && it.quantity > 0 } }
                ?.let { defaults.add(it) }
            defaults.take(state.hotbarSlots.size).forEachIndexed { idx, id ->
                state.hotbarSlots[idx] = id
            }
            state.hotbarInitialized = true
            ClientPrefs.saveFrom(state, audio)
        }

        hotbarDnd.clear()
        hotbarContent.clear()
        for (slotIndex in 0 until 5) {
            val slotItemId = state.hotbarSlots.getOrNull(slotIndex).orEmpty()
            val bagItem = if (slotItemId.isNotBlank()) state.bag.firstOrNull { it.itemId == slotItemId } else null
            val available = bagItem != null && bagItem.quantity > 0
            val isKeyItem = slotItemId in BagModal.FIELD_KEY_ITEMS ||
                bagItem?.category == "key" ||
                bagItem?.pocket == "POCKET_KEY_ITEMS"
            val isActive = state.biking && (slotItemId == "ITEM_MACH_BIKE" || slotItemId == "ITEM_ACRO_BIKE")
            val idleBg = if (isActive) "hud-slot-hover" else "hud-slot"

            val slotStack = Stack().apply { touchable = Touchable.enabled }

            // Capa 1: fondo + sprite pixel-art nativo centrado (nunca íconos vectoriales)
            val bgLayer = Table().apply {
                background = uiSkin.getDrawable(idleBg)
                center()
                touchable = Touchable.disabled
            }
            if (slotItemId.isNotBlank()) {
                UiTheme.itemIcon(slotItemId)?.let { tex ->
                    bgLayer.add(Image(tex).apply {
                        setScaling(Scaling.fit)
                        if (!available) color = Color(1f, 1f, 1f, 0.35f)
                    }).size(28f)
                }
            }
            slotStack.add(bgLayer)

            // Capa 2: número de tecla 1..5 en esquina superior izquierda
            val keyLayer = Table().apply {
                top().left()
                padTop(2f).padLeft(4f)
                touchable = Touchable.disabled
            }
            keyLayer.add(Label("${slotIndex + 1}", uiSkin, "tiny").apply { color = UiTheme.textMuted })
            slotStack.add(keyLayer)

            // Capa 3: badge de cantidad solo para consumibles con stock > 0
            if (slotItemId.isNotBlank() && available && !isKeyItem) {
                val qtyLayer = Table().apply {
                    bottom().right()
                    padBottom(2f).padRight(4f)
                    touchable = Touchable.disabled
                }
                qtyLayer.add(Label("x${bagItem.quantity}", uiSkin, "tiny").apply { color = Color.WHITE })
                slotStack.add(qtyLayer)
            }

            val tipTitle = when {
                slotItemId.isBlank() -> "Acceso rápido ${slotIndex + 1}"
                bagItem != null -> bagItem.name
                else -> formatItemIdFallback(slotItemId)
            }
            val tipSub = when {
                slotItemId.isBlank() -> "Registra un objeto desde la Mochila"
                available -> "Clic o tecla ${slotIndex + 1} para usar"
                else -> "Agotado"
            }

            slotStack.addListener(object : ClickListener() {
                override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        bgLayer.background = uiSkin.getDrawable("hud-slot-hover")
                        tooltips.showBelow(slotStack, FloatingTooltipOverlay.buildDarkKeybindPill(uiSkin, tipTitle, "${slotIndex + 1}", tipSub))
                    }
                }
                override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(slotStack))) {
                        bgLayer.background = uiSkin.getDrawable(idleBg)
                        tooltips.hideIfAnchor(slotStack)
                    }
                }
                override fun clicked(event: InputEvent?, x: Float, y: Float) {
                    if (hotbarDnd.isDragging) return
                    tooltips.hide()
                    triggerHotbarSlot(slotIndex + 1)
                }
            })

            if (slotItemId.isNotBlank()) {
                hotbarDnd.addSource(object : DragAndDrop.Source(slotStack) {
                    override fun dragStart(event: InputEvent, x: Float, y: Float, pointer: Int): DragAndDrop.Payload {
                        tooltips.hide()
                        return DragAndDrop.Payload().apply {
                            `object` = slotIndex
                            val tex = UiTheme.itemIcon(slotItemId)
                            dragActor = if (tex != null) {
                                Image(tex).apply {
                                    setScaling(Scaling.fit)
                                    setSize(32f, 32f)
                                }
                            } else {
                                Table().apply {
                                    background = uiSkin.getDrawable("hud-slot-hover")
                                    setSize(32f, 32f)
                                }
                            }
                        }
                    }
                })
            }

            hotbarDnd.addTarget(object : DragAndDrop.Target(slotStack) {
                override fun drag(
                    source: DragAndDrop.Source,
                    payload: DragAndDrop.Payload,
                    x: Float,
                    y: Float,
                    pointer: Int,
                ): Boolean {
                    val srcIdx = payload.`object` as? Int ?: return false
                    if (srcIdx != slotIndex) bgLayer.background = uiSkin.getDrawable("hud-slot-hover")
                    return true
                }

                override fun reset(source: DragAndDrop.Source, payload: DragAndDrop.Payload) {
                    bgLayer.background = uiSkin.getDrawable(idleBg)
                }

                override fun drop(
                    source: DragAndDrop.Source,
                    payload: DragAndDrop.Payload,
                    x: Float,
                    y: Float,
                    pointer: Int,
                ) {
                    val srcIdx = payload.`object` as? Int ?: return
                    if (srcIdx == slotIndex || srcIdx !in state.hotbarSlots.indices) return
                    val tmp = state.hotbarSlots[slotIndex]
                    state.hotbarSlots[slotIndex] = state.hotbarSlots[srcIdx]
                    state.hotbarSlots[srcIdx] = tmp
                    state.hotbarInitialized = true
                    ClientPrefs.saveFrom(state, audio)
                    audio.playSfx("click")
                    refreshHotbar()
                }
            })

            hotbarContent.add(slotStack).size(44f, 44f).padRight(if (slotIndex < 4) 4f else 0f)
        }
    }

    fun triggerHotbarSlot(slot: Int) {
        if (modals.activeModal != null || chatOpen || cutscenes.isRunning()) return
        val itemId = state.hotbarSlots.getOrNull(slot - 1).orEmpty()
        if (itemId.isBlank()) {
            showToast("Slot $slot vacío. Registra un objeto desde la Mochila.", 2.0f)
            return
        }
        val item = state.bag.firstOrNull { it.itemId == itemId && it.quantity > 0 }
        if (item == null) {
            showToast("No tienes más unidades de ese objeto.", 2.0f)
            return
        }
        audio.playSfx("blip", 0.7f)
        when {
            item.itemId == "ITEM_MACH_BIKE" || item.itemId == "ITEM_ACRO_BIKE" -> ws.sendFieldAction("bike")
            item.itemId == "ITEM_OLD_ROD" || item.itemId == "ITEM_GOOD_ROD" || item.itemId == "ITEM_SUPER_ROD" ->
                ws.sendUseOverworldItem(item.itemId, "")
            item.itemId == "ITEM_TOWN_MAP" -> modals.togglePokenavModal()
            item.category == "medicine" || item.category == "berries" || item.isEvoStone || item.isRevive -> {
                if (state.party.isEmpty()) showToast("No tienes Pokémon en tu equipo.", 2.0f)
                else modals.openItemTargetPicker(item)
            }
            else -> ws.sendUseOverworldItem(item.itemId, "")
        }
    }

    private fun formatItemIdFallback(itemId: String): String =
        itemId.removePrefix("ITEM_")
            .split('_')
            .filter { it.isNotBlank() }
            .joinToString(" ") { part -> part.lowercase().replaceFirstChar { it.uppercase() } }

    fun refreshPartyStrip() {
        partyStripContent.clear()
        val party = state.party
        if (state.followerSlotIndex >= party.size) state.followerSlotIndex = 0
        for (idx in 0 until 6) {
            val mon = party.getOrNull(idx)
            val isFollower = mon != null && state.showFollower && idx == state.followerSlotIndex
            val cell = Table().apply {
                background = uiSkin.getDrawable(if (isFollower) "hud-slot-hover" else "hud-slot")
                pad(3f)
                touchable = Touchable.enabled
            }
            if (mon != null) {
                val icon = assets.loadPokemonSprite(mon.speciesId, "icon", mon.isShiny, mon.formId)
                    ?: assets.loadPokemonSprite(mon.speciesId, "front", mon.isShiny, mon.formId)
                if (icon != null) cell.add(Image(icon).apply { setScaling(Scaling.fit) }).size(34f, 30f).row()
                else cell.add(Label("#${mon.speciesId}", uiSkin, "tiny")).height(30f).row()
                val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
                cell.add(ModalChrome.statBar(hpRatio, UiTheme.hpColor(hpRatio), 36f, 4f)).padTop(2f)
                cell.addListener(object : ClickListener(-1) {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1 && popovers.activePopover == null) {
                            cell.background = uiSkin.getDrawable("hud-slot-hover")
                            tooltips.showLeftOf(cell, PartyModal.buildHoverCard(uiSkin, assets, mon))
                        }
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                            cell.background = uiSkin.getDrawable(if (isFollower) "hud-slot-hover" else "hud-slot")
                            tooltips.hideIfAnchor(cell)
                        }
                    }
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        event?.stop()
                        tooltips.hide()
                        audio.playSfx("blip", 0.65f)
                        if (event?.button == Input.Buttons.RIGHT) modals.openPokemonSummary(mon)
                        else popovers.openPartySlot(cell, idx, mon)
                    }
                })
            } else {
                cell.add(Label("·", uiSkin, "tiny").apply { color = UiTheme.textMuted })
                cell.addListener(object : ClickListener() {
                    override fun clicked(event: InputEvent?, x: Float, y: Float) { modals.togglePartyModal() }
                })
            }
            partyStripContent.add(cell).size(44f, 44f).padBottom(if (idx < 5) 4f else 0f).row()
        }
    }

    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }
}
