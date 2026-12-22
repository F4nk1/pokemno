package com.pokemno.client.screen

import com.badlogic.gdx.Input
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.InputListener
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.ImageButton
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.ui.TextField
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Scaling
import com.pokemno.client.PokemnoGame
import com.pokemno.client.ui.FadeOnHoverContainer
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.GameModals
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno

/** Manages the overworld HUD: top-left info, fading hotbar 1-5, party quick-strip, chat, and dock. */
internal class WorldHudController(
    private val game: PokemnoGame,
    private val rt: WorldRuntimeState,
    private val hudStage: Stage,
    private val tooltips: FloatingTooltipOverlay,
    private val modals: WorldModalRouter,
    private val canMoveNow: () -> Boolean,
    private val onSendStep: (Pokemno.Direction) -> Unit,
) {
    private val mapNameLabel = Label("", game.skin, "outlined")
    private val subInfoLabel = Label("", game.skin, "outlined-small")
    private val moneyLabel = Label("", game.skin, "outlined-small").apply { color = UiTheme.gold }
    private val routeIconImg = Image()
    private val routeTooltipLabel = Label("", game.skin, "outlined-small")
    private val toastLabel = Label("", game.skin, "small")
    private val toastBox = Table()
    private var toastTimer = 0f

    private val hotbarContent = Table()
    private val partyStripContent = Table()
    private val popovers = WorldPopovers(game, hudStage, tooltips, modals, ::refreshPartyStrip, ::showToast)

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
            restOpacityProvider = { game.state.hudRestOpacity },
            forceActive = { popovers.activePopoverKind.startsWith("hotbar") },
        ).apply {
            background = game.skin.getDrawable("hud-pill")
            pad(4f, 6f, 4f, 6f)
            add(hotbarContent)
        }
        topBar.add(topLeftInfo).width(340f).left().top()
        topBar.add(hotbarFade).expandX().center().top()
        topBar.add().width(340f)

        toastBox.apply {
            background = game.skin.getDrawable("popover-bg")
            pad(7f, 16f, 7f, 16f)
            isVisible = false
            add(toastLabel)
        }

        val middleRow = Table().apply { pad(0f, 16f, 0f, 14f) }
        middleRow.add().expand().fill()
        val partyFade = FadeOnHoverContainer(
            restOpacityProvider = { game.state.hudRestOpacity },
            forceActive = { popovers.activePopoverKind.startsWith("party_") },
        ).apply {
            background = game.skin.getDrawable("hud-pill")
            pad(6f, 5f, 6f, 5f)
            add(partyStripContent)
        }
        middleRow.add(partyFade).right().center()

        val bottomBar = buildBottomBar()
        root.add(topBar).expandX().fillX().top().row()
        root.add(toastBox).top().center().padTop(6f).row()
        root.add(middleRow).expand().fill().row()
        root.add(bottomBar).expandX().fillX().bottom()

        buildChatBox()
        refreshChatLines()
        refreshHotbar()
        refreshPartyStrip()
    }

    private fun buildBottomBar(): Table {
        val bottomBar = Table().apply { pad(0f, 16f, 12f, 14f) }
        if (game.isMobile) {
            bottomBar.add(buildTouchPad()).left().bottom().expandX()
            val rightPad = Table()
            val chatMobBtn = TextButton("CHAT", game.skin, "ghost")
            chatMobBtn.addListener(click { toggleChatBox() })
            val runBtn = TextButton("RUN", game.skin, "ghost")
            runBtn.addListener(click {
                rt.isRunning = !rt.isRunning
                runBtn.style = game.skin.get(if (rt.isRunning) "primary" else "ghost", TextButton.TextButtonStyle::class.java)
            })
            val aBtn = UiTheme.transparentIconButton(game.skin, "pokeball", UiTheme.accentHover).apply {
                style.up = game.skin.getDrawable("hud-pill")
            }
            aBtn.addListener(click { game.ws.sendInteract(game.state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN) })
            rightPad.add(chatMobBtn).width(64f).height(36f).padRight(8f)
            rightPad.add(runBtn).width(60f).height(36f).padRight(10f)
            rightPad.add(aBtn).size(64f)
            bottomBar.add(rightPad).right().bottom().pad(6f)
        } else {
            val chatFade = FadeOnHoverContainer(
                restOpacityProvider = { game.state.hudRestOpacity },
                forceActive = { chatOpen },
            ).apply {
                background = game.skin.getDrawable("hud-pill")
                pad(4f, 10f, 4f, 10f)
                touchable = Touchable.enabled
                UiTheme.iconImage("chat", UiTheme.textPrimary)?.let { add(it).size(16f).padRight(6f) }
                add(Label("Chat [T]", game.skin, "tiny").apply { color = Color.WHITE })
            }
            chatFade.addListener(object : ClickListener() {
                override fun clicked(event: InputEvent?, x: Float, y: Float) {
                    game.audio.playSfx("blip", 0.6f)
                    toggleChatBox()
                }
            })
            bottomBar.add(chatFade).left().bottom().expandX()

            val dockFade = FadeOnHoverContainer(
                restOpacityProvider = { game.state.hudRestOpacity },
                forceActive = { popovers.activePopoverKind == "social" || popovers.activePopoverKind == "menu" },
            ).apply {
                background = game.skin.getDrawable("hud-pill")
                pad(4f, 6f, 4f, 6f)
            }
            dockFade.add(dockIcon("bag", Color.WHITE, "Mochila", "B") { modals.toggleBagModal() }).size(38f).padRight(2f)
            dockFade.add(dockIcon("sparkle", UiTheme.gold, "Tarjeta de Entrenador", "C") { game.ws.sendRequestProfile() }).size(38f).padRight(2f)
            dockFade.add(dockIcon("users", UiTheme.blue, "Comunidad y Seguidor", "U") { popovers.toggleSocial(it) }).size(38f).padRight(2f)
            dockFade.add(dockIcon("pokeball", UiTheme.amber, "Pokédex", "N") { game.ws.sendRequestPokedex() }).size(38f).padRight(2f)
            dockFade.add(dockIcon("settings", UiTheme.textPrimary, "Menú", "Esc") { popovers.toggleMenu(it) }).size(38f)
            bottomBar.add(dockFade).right().bottom()
        }
        return bottomBar
    }

    private fun dockIcon(iconName: String, tint: Color, tipTitle: String, keycap: String, onTap: (Actor) -> Unit): Table {
        val cell = Table().apply {
            background = game.skin.getDrawable("transparent")
            pad(6f)
            touchable = Touchable.enabled
        }
        UiTheme.iconImage(iconName, tint)?.let { cell.add(it).size(22f) }
        cell.addListener(object : ClickListener() {
            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1) {
                    cell.background = game.skin.getDrawable("hud-slot-hover")
                    tooltips.showAbove(cell, FloatingTooltipOverlay.buildDarkKeybindPill(game.skin, tipTitle, keycap))
                }
            }
            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                    cell.background = game.skin.getDrawable("transparent")
                    tooltips.hideIfAnchor(cell)
                }
            }
            override fun clicked(event: InputEvent?, x: Float, y: Float) {
                event?.stop()
                tooltips.hide()
                game.audio.playSfx("click")
                onTap(cell)
            }
        })
        return cell
    }

    private fun buildChatBox() {
        chatFeedBox.apply {
            background = game.skin.getDrawable("popover-bg")
            pad(10f)
            isVisible = false
            setSize(380f, 190f)
            setPosition(16f, 54f)
        }
        val inputField = TextField("", game.skin).apply { messageText = "Escribe un mensaje..." }
        chatInputField = inputField
        val sendBtn = TextButton("Enviar", game.skin, "primary")
        sendBtn.addListener(click {
            val t = inputField.text.trim()
            if (t.isNotEmpty()) {
                game.ws.sendChat(t)
                inputField.text = ""
            }
        })
        chatFeedBox.add(ScrollPane(chatLinesTable, game.skin).apply { setScrollingDisabled(true, false) }).colspan(2).size(356f, 126f).padBottom(6f).row()
        chatFeedBox.add(inputField).expandX().fillX().height(32f).padRight(6f)
        chatFeedBox.add(sendBtn).width(72f).height(32f)
        hudStage.addActor(chatFeedBox)
    }

    fun updateToast(delta: Float) {
        if (toastTimer > 0f) {
            toastTimer -= delta
            if (toastTimer <= 0f) toastBox.isVisible = false
        }
    }

    fun showToast(text: String, seconds: Float = 3.2f) {
        toastLabel.setText(text)
        toastBox.isVisible = true
        toastTimer = seconds
    }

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
        game.state.feedLog.takeLast(4).forEach { combined.add("[Feed] ${it.message}" to UiTheme.gold) }
        game.state.chatLog.takeLast(8).forEach { combined.add("${it.username}: ${it.text}" to UiTheme.textPrimary) }
        if (combined.isEmpty()) {
            chatLinesTable.add(Label("Sin mensajes todavía.", game.skin, "tiny")).left()
            return
        }
        combined.forEach { (line, col) ->
            chatLinesTable.add(Label(line, game.skin, "tiny").apply { color = col; setWrap(true) }).width(340f).left().padBottom(3f).row()
        }
    }

    fun refreshHud() {
        val st = game.state
        val displayName = st.mapName.ifBlank { game.maps.metas[st.mapId]?.name ?: st.mapId }
        val phaseTxt = when (st.dayPhase) {
            "night" -> "Noche"
            "dusk" -> "Atardecer"
            else -> "Día"
        }
        mapNameLabel.setText(displayName)
        subInfoLabel.setText("$phaseTxt  ·  ${st.onlineCount} en línea")
        moneyLabel.setText("$${st.money}")

        val meta = game.maps.metas[st.mapId]
        val isWild = st.isWildMap(game.maps)
        val isTownOrInterior = meta != null && (meta.isInterior || meta.mapType == "MAP_TYPE_TOWN" || meta.mapType == "MAP_TYPE_CITY")
        val (iconName, tint, labelText) = when {
            !isWild -> Triple("map", UiTheme.accentHover, "Zona segura")
            isTownOrInterior -> Triple("map", UiTheme.blue, "Ciudad · Pesca/Surf")
            st.routeLocked -> Triple("lock", UiTheme.crimson, "Solo Shiny")
            else -> Triple("unlock", UiTheme.blue, "Captura libre")
        }
        UiTheme.icon(iconName)?.let { routeIconImg.drawable = TextureRegionDrawable(it).tint(tint) }
        routeTooltipLabel.setText(labelText)
        routeTooltipLabel.color = tint
        refreshHotbar()
        refreshPartyStrip()
    }

    fun refreshHotbar() {
        hotbarContent.clear()
        val bestRod = listOf("ITEM_SUPER_ROD", "ITEM_GOOD_ROD", "ITEM_OLD_ROD").firstOrNull { id -> game.state.bag.any { it.itemId == id && it.quantity > 0 } }
        val bikeItem = listOf("ITEM_MACH_BIKE", "ITEM_ACRO_BIKE").firstOrNull { id -> game.state.bag.any { it.itemId == id && it.quantity > 0 } }
        val bestHeal = game.state.bag.filter { it.usableOverworld && !it.isEvoStone && !it.isRevive && it.quantity > 0 }.maxByOrNull { it.buyPrice }

        data class Spec(val num: Int, val title: String, val sub: String, val itemId: String?, val icon: String, val tint: Color, val count: Int = 0, val active: Boolean = false)
        val slots = listOf(
            Spec(1, if (game.state.biking) "Bajar de la Bici" else "Bicicleta", "Alternar bici", bikeItem, "run", UiTheme.accentHover, active = game.state.biking),
            Spec(2, "Mapa / Vuelo", "PokéNav de Hoenn", null, "map", UiTheme.blue),
            Spec(3, "Pescar", if (bestRod != null) "Usar caña" else "Caña de pescar", bestRod, "pokeball", UiTheme.blue),
            Spec(4, bestHeal?.name ?: "Curación Rápida", if (bestHeal != null) "Curar Pokémon herido" else "Abrir Mochila", bestHeal?.itemId, "heal", UiTheme.accentHover, count = bestHeal?.quantity ?: 0),
            Spec(5, "Interactuar / Surf", "Hablar o usar Surf", null, "sparkle", UiTheme.gold),
        )
        slots.forEach { spec ->
            val cell = Table().apply {
                background = game.skin.getDrawable(if (spec.active) "hud-slot-hover" else "hud-slot")
                pad(3f)
                touchable = Touchable.enabled
            }
            cell.add(Label("${spec.num}", game.skin, "tiny").apply { color = UiTheme.textMuted }).left().expandX().row()
            val itemTex = spec.itemId?.let { UiTheme.itemIcon(it) }
            if (itemTex != null) cell.add(Image(itemTex).apply { setScaling(Scaling.fit) }).size(22f).center().row()
            else UiTheme.iconImage(spec.icon, spec.tint)?.let { cell.add(it).size(20f).center().row() }
            if (spec.count > 0) cell.add(Label("x${spec.count}", game.skin, "tiny").apply { color = Color.WHITE }).right()
            cell.addListener(object : ClickListener() {
                override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                    if (pointer == -1) {
                        cell.background = game.skin.getDrawable("hud-slot-hover")
                        tooltips.showBelow(cell, FloatingTooltipOverlay.buildDarkKeybindPill(game.skin, spec.title, "${spec.num}", spec.sub))
                    }
                }
                override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                    if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                        cell.background = game.skin.getDrawable(if (spec.active) "hud-slot-hover" else "hud-slot")
                        tooltips.hideIfAnchor(cell)
                    }
                }
                override fun clicked(event: InputEvent?, x: Float, y: Float) {
                    tooltips.hide()
                    triggerHotbarSlot(spec.num)
                }
            })
            hotbarContent.add(cell).size(42f, 44f).padRight(4f)
        }
    }

    fun triggerHotbarSlot(slot: Int) {
        if (modals.activeModal != null || chatOpen || rt.isSequenceRunning()) return
        game.audio.playSfx("blip", 0.7f)
        when (slot) {
            1 -> game.ws.sendFieldAction("bike")
            2 -> modals.togglePokenavModal()
            3 -> game.ws.sendFieldAction("fish")
            4 -> {
                val injured = game.state.party.filter { it.hp in 1 until it.maxHp }.minByOrNull { it.hp.toFloat() / it.maxHp.coerceAtLeast(1) }
                val heal = game.state.bag.filter { it.usableOverworld && !it.isEvoStone && !it.isRevive && it.quantity > 0 }.maxByOrNull { it.buyPrice }
                if (injured != null && heal != null) {
                    game.ws.sendUseOverworldItem(heal.itemId, injured.id)
                    showToast("Usando ${heal.name} en ${injured.nickname.ifBlank { injured.name }}...", 2.0f)
                } else if (injured == null) {
                    showToast("¡Todo tu equipo tiene los PS al máximo!", 2.0f)
                } else {
                    modals.toggleBagModal()
                }
            }
            5 -> game.ws.sendInteract(game.state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
        }
    }

    fun refreshPartyStrip() {
        partyStripContent.clear()
        val party = game.state.party
        if (game.state.followerSlotIndex >= party.size) game.state.followerSlotIndex = 0
        for (idx in 0 until 6) {
            val mon = party.getOrNull(idx)
            val isFollower = mon != null && game.state.showFollower && idx == game.state.followerSlotIndex
            val cell = Table().apply {
                background = game.skin.getDrawable(if (isFollower) "hud-slot-hover" else "hud-slot")
                pad(3f)
                touchable = Touchable.enabled
            }
            if (mon != null) {
                val icon = game.loadPokemonSprite(mon.speciesId, "icon", mon.isShiny, mon.formId)
                    ?: game.loadPokemonSprite(mon.speciesId, "front", mon.isShiny, mon.formId)
                if (icon != null) cell.add(Image(icon).apply { setScaling(Scaling.fit) }).size(34f, 30f).row()
                else cell.add(Label("#${mon.speciesId}", game.skin, "tiny")).height(30f).row()
                val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
                cell.add(BattleHudWidgets.buildBar(hpRatio, UiTheme.hpColor(hpRatio), 36f, 4f)).padTop(2f)
                cell.addListener(object : ClickListener(-1) {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1 && popovers.activePopover == null) {
                            cell.background = game.skin.getDrawable("hud-slot-hover")
                            tooltips.showLeftOf(cell, GameModals.buildPartyHoverCard(game, mon))
                        }
                    }
                    override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                        if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(cell))) {
                            cell.background = game.skin.getDrawable(if (isFollower) "hud-slot-hover" else "hud-slot")
                            tooltips.hideIfAnchor(cell)
                        }
                    }
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        event?.stop()
                        tooltips.hide()
                        game.audio.playSfx("blip", 0.65f)
                        if (event?.button == Input.Buttons.RIGHT) modals.openPokemonSummary(mon)
                        else popovers.openPartySlot(cell, idx, mon)
                    }
                })
            } else {
                cell.add(Label("·", game.skin, "tiny").apply { color = UiTheme.textMuted })
                cell.addListener(object : ClickListener() {
                    override fun clicked(event: InputEvent?, x: Float, y: Float) { modals.togglePartyModal() }
                })
            }
            partyStripContent.add(cell).size(44f, 44f).padBottom(if (idx < 5) 4f else 0f).row()
        }
    }

    private fun buildTouchPad(): Table {
        val pad = Table()
        pad.add().size(52f); pad.add(makeTouchArrow("arrow_up", Pokemno.Direction.DIRECTION_UP)).size(52f).pad(3f); pad.add().size(52f).row()
        pad.add(makeTouchArrow("arrow_left", Pokemno.Direction.DIRECTION_LEFT)).size(52f).pad(3f); pad.add().size(52f)
        pad.add(makeTouchArrow("arrow_right", Pokemno.Direction.DIRECTION_RIGHT)).size(52f).pad(3f).row()
        pad.add().size(52f); pad.add(makeTouchArrow("arrow_down", Pokemno.Direction.DIRECTION_DOWN)).size(52f).pad(3f); pad.add().size(52f)
        return pad
    }

    private fun makeTouchArrow(iconName: String, dir: Pokemno.Direction): ImageButton =
        UiTheme.transparentIconButton(game.skin, iconName, Color(1f, 1f, 1f, 0.85f)).apply {
            addListener(object : InputListener() {
                override fun touchDown(event: InputEvent?, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                    rt.heldTouchDir = dir
                    if (canMoveNow()) onSendStep(dir)
                    return true
                }
                override fun touchUp(event: InputEvent?, x: Float, y: Float, pointer: Int, button: Int) {
                    if (rt.heldTouchDir == dir) rt.heldTouchDir = null
                }
            })
        }

    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }
}
