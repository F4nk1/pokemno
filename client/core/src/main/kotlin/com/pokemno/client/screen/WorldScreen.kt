package com.pokemno.client.screen

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.Input
import com.badlogic.gdx.ScreenAdapter
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.OrthographicCamera
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.BitmapFont
import com.badlogic.gdx.graphics.g2d.GlyphLayout
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.math.Vector3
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
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Scaling
import com.badlogic.gdx.utils.viewport.ExtendViewport
import com.pokemno.client.PokemnoGame
import com.pokemno.client.state.ClientPrefs
import com.pokemno.client.state.GameEvent
import com.pokemno.client.ui.AvatarModal
import com.pokemno.client.ui.ComicSpeechBubble
import com.pokemno.client.ui.FadeOnHoverContainer
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.GameModals
import com.pokemno.client.ui.SocialModals
import com.pokemno.client.ui.UiTheme
import com.pokemno.client.world.ActiveGroundFx
import com.pokemno.client.world.MovementTimings
import com.pokemno.client.world.StepInterpolator
import pokemno.v1.Pokemno
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.sin

class WorldScreen(private val game: PokemnoGame) : ScreenAdapter() {
    private val worldViewport = ExtendViewport(1280f, 720f)
    private val worldCamera = worldViewport.camera as OrthographicCamera
    private val shapeRenderer = ShapeRenderer()
    private val hudStage = Stage(ExtendViewport(1280f, 720f), game.batch)
    private val tooltips = FloatingTooltipOverlay(hudStage)
    private val worldFont: BitmapFont = game.skin.getFont("tiny-font")
    private val glyphLayout = GlyphLayout()
    private val tmpVec3 = Vector3()
    private val tmpVec2 = Vector2()
    private val pixelTex: Texture = Pixmap(1, 1, Pixmap.Format.RGBA8888).let { pm ->
        pm.setColor(Color.WHITE)
        pm.fill()
        Texture(pm).also { pm.dispose() }
    }

    private val mapScale = 3f
    private val tileSize = 16f * mapScale // 48px nítidos

    private val playerStep = StepInterpolator(10, 9)
    private val followerStepInterp = StepInterpolator(10, 10)
    private var followerX = 10
    private var followerY = 10
    private var followerFacing = Pokemno.Direction.DIRECTION_DOWN
    private var followerLastPlayerX = 10
    private var followerLastPlayerY = 9
    private var followerVisible = false
    private var stepCooldown = 0f
    private var turnDelayTimer = 0f
    private var isRunning = false
    private var tileAnimTime = 0f
    private var warpFadeAlpha = 0.55f
    private var heldTouchDir: Pokemno.Direction? = null
    private var prevAckX = 10
    private var prevAckY = 9

    // Active NPC facing override while conversing
    private var talkingNpcId: String = ""
    private var talkingNpcFacing: String = ""
    private var activeComicBubble: ComicSpeechBubble? = null

    // Ground & world effects + timed overworld sequences (fishing, heal, HM, fly, trainer spot, sailing)
    private val groundEffects = mutableListOf<ActiveGroundFx>()
    private var fieldSequenceKind: String = "" // "" | "fishing_bite" | "fishing_miss" | "heal_center" | "hm_move" | "fly_out" | "trainer_spot" | "ferry_sail"
    private var fieldSequenceTimer: Float = 0f
    private var fieldSequenceDuration: Float = 0f
    private var fieldSequenceOnEnd: (() -> Unit)? = null
    private var fieldSequenceTargetX: Int = 0
    private var fieldSequenceTargetY: Int = 0
    private var sailingVessel: String = "boat"
    private var sailingDestName: String = ""
    private var battleWipeProgress: Float = 0f
    private var battleWipeActive: Boolean = false
    private var pendingBattleAfterWipe: Boolean = false
    private var lastFishingDotCount: Int = 0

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
    private var activePopover: Actor? = null
    private var activePopoverKind: String = ""

    private var activeModal: Actor? = null
    private var activeModalKind: String = ""
    private val chatFeedBox = Table()
    private val chatLinesTable = Table().apply { top().left() }
    private var chatOpen = false
    private var chatInputField: com.badlogic.gdx.scenes.scene2d.ui.TextField? = null
    private val demoQueue = ArrayDeque<Pair<Float, () -> Unit>>()
    private var demoTimer = 0f

    init {
        Gdx.input.inputProcessor = hudStage
        val self = game.state.selfChar
        if (self != null) {
            playerStep.snapTo(self.x, self.y)
            prevAckX = self.x
            prevAckY = self.y
            snapFollowerBehind(self.x, self.y, self.facing)
        }
        buildHud()
        refreshHud()
        game.audio.playMusicForMap(game.state.mapId, game.maps, game.state.musicId)

        if (self != null && !self.hasStarter) {
            if (game.state.starterChoices.isNotEmpty()) {
                showStarterModal(game.state.starterChoices)
            } else {
                game.ws.sendRequestStarters()
            }
        }
        setupDemoAutopilot()
    }

    private fun setupDemoAutopilot() {
        val role = game.autoLaunch?.demoRole ?: 0
        if (role !in 1..2 || game.demoPlayed) return
        game.demoPlayed = true
        if (role == 1) {
            demoQueue.add(0.8f to {
                if (game.state.selfChar?.hasStarter == false) game.ws.sendChooseStarter(0)
            })
            demoQueue.add(0.7f to {
                val style = Pokemno.AvatarStyle.newBuilder()
                    .setBase("brendan").setSkin(1).setHair(2).setOutfit(2).setAccent(1).setPants(1).build()
                game.state.selfAvatar = style
                game.ws.sendUpdateAvatar(style)
            })
            demoQueue.add(0.6f to { sendStep(Pokemno.Direction.DIRECTION_LEFT) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_LEFT) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_DOWN) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_RIGHT) })
            demoQueue.add(0.6f to {
                if (game.state.chatLog.none { it.text.contains("Ruta 101") }) {
                    game.ws.sendChat("¡Hola Jugador 2! ¿Vamos a explorar Hoenn?")
                }
            })
            demoQueue.add(0.5f to {
                refreshChatLines()
                showToast("Listo: WASD mover · M Vuelo · F Pescar · V Bici · P Equipo · B Mochila", 4.5f)
            })
        } else {
            demoQueue.add(1.0f to {
                if (game.state.selfChar?.hasStarter == false) game.ws.sendChooseStarter(1)
            })
            demoQueue.add(0.7f to {
                val style = Pokemno.AvatarStyle.newBuilder()
                    .setBase("may").setSkin(1).setHair(3).setOutfit(1).setAccent(2).setPants(2).build()
                game.state.selfAvatar = style
                game.ws.sendUpdateAvatar(style)
            })
            demoQueue.add(0.6f to { sendStep(Pokemno.Direction.DIRECTION_RIGHT) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_RIGHT) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_DOWN) })
            demoQueue.add(0.35f to { sendStep(Pokemno.Direction.DIRECTION_LEFT) })
            demoQueue.add(0.7f to {
                if (game.state.chatLog.none { it.text.contains("seguidores") }) {
                    game.ws.sendChat("¡Dale! Probemos seguidores, PvP e intercambio.")
                }
            })
            demoQueue.add(0.5f to {
                refreshChatLines()
                showToast("Listo: WASD mover · M Vuelo · F Pescar · V Bici · P Equipo · B Mochila", 4.5f)
            })
        }
    }

    private fun buildHud() {
        val root = Table().apply { setFillParent(true) }
        hudStage.addActor(root)

        // Dismiss open popovers when clicking empty stage area
        hudStage.addListener(object : InputListener() {
            override fun touchDown(event: InputEvent?, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                val pop = activePopover
                if (pop != null && event?.target != null && !event.target.isDescendantOf(pop)) {
                    closePopover()
                }
                return false
            }
        })

        // 1) Top Row: Frameless Outlined World Info (left) + Fading Hotbar 1-5 (center)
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
            forceActive = { activePopoverKind.startsWith("hotbar") },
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

        // 2) Center Row: Right-aligned Vertical Party Quick-Strip (FadeOnHover)
        val middleRow = Table().apply { pad(0f, 16f, 0f, 14f) }
        middleRow.add().expand().fill()
        val partyFade = FadeOnHoverContainer(
            restOpacityProvider = { game.state.hudRestOpacity },
            forceActive = { activePopoverKind.startsWith("party_") },
        ).apply {
            background = game.skin.getDrawable("hud-pill")
            pad(6f, 5f, 6f, 5f)
            add(partyStripContent)
        }
        middleRow.add(partyFade).right().center()

        // 3) Bottom Row: Fading Chat toggle (left) + Compact Fading Icon Dock (right)
        val bottomBar = Table().apply { pad(0f, 16f, 12f, 14f) }
        if (game.isMobile) {
            bottomBar.add(buildTouchPad()).left().bottom().expandX()
            val rightPad = Table()
            val chatMobBtn = TextButton("CHAT", game.skin, "ghost")
            chatMobBtn.addListener(click { toggleChatBox() })
            val runBtn = TextButton("RUN", game.skin, "ghost")
            runBtn.addListener(click {
                isRunning = !isRunning
                runBtn.style = game.skin.get(if (isRunning) "primary" else "ghost", TextButton.TextButtonStyle::class.java)
            })
            val aBtn = UiTheme.transparentIconButton(game.skin, "pokeball", UiTheme.accentHover).apply {
                style.up = game.skin.getDrawable("hud-pill")
            }
            aBtn.addListener(click {
                game.ws.sendInteract(game.state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
            })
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
                forceActive = { activePopoverKind == "social" || activePopoverKind == "menu" },
            ).apply {
                background = game.skin.getDrawable("hud-pill")
                pad(4f, 6f, 4f, 6f)
            }

            fun dockIcon(iconName: String, tint: Color, tipTitle: String, keycap: String, onTap: (Actor) -> Unit): Table {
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

            dockFade.add(dockIcon("bag", Color.WHITE, "Mochila", "B") { toggleBagModal() }).size(38f).padRight(2f)
            dockFade.add(dockIcon("sparkle", UiTheme.gold, "Tarjeta de Entrenador", "C") { game.ws.sendRequestProfile() }).size(38f).padRight(2f)
            dockFade.add(dockIcon("users", UiTheme.blue, "Comunidad y Seguidor", "U") { anchor -> toggleSocialPopover(anchor) }).size(38f).padRight(2f)
            dockFade.add(dockIcon("pokeball", UiTheme.amber, "Pokédex", "N") { game.ws.sendRequestPokedex() }).size(38f).padRight(2f)
            dockFade.add(dockIcon("settings", UiTheme.textPrimary, "Menú", "Esc") { anchor -> toggleMenuPopover(anchor) }).size(38f)

            bottomBar.add(dockFade).right().bottom()
        }

        root.add(topBar).expandX().fillX().top().row()
        root.add(toastBox).top().center().padTop(6f).row()
        root.add(middleRow).expand().fill().row()
        root.add(bottomBar).expandX().fillX().bottom()

        chatFeedBox.apply {
            background = game.skin.getDrawable("popover-bg")
            pad(10f)
            isVisible = false
            setSize(380f, 190f)
            setPosition(16f, 54f)
        }
        val inputField = com.badlogic.gdx.scenes.scene2d.ui.TextField("", game.skin).apply {
            messageText = "Escribe un mensaje..."
        }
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
        refreshChatLines()
        refreshHotbar()
        refreshPartyStrip()
    }

    private fun refreshHotbar() {
        hotbarContent.clear()
        val bestRod = listOf("ITEM_SUPER_ROD", "ITEM_GOOD_ROD", "ITEM_OLD_ROD")
            .firstOrNull { id -> game.state.bag.any { it.itemId == id && it.quantity > 0 } }
        val bikeItem = listOf("ITEM_MACH_BIKE", "ITEM_ACRO_BIKE")
            .firstOrNull { id -> game.state.bag.any { it.itemId == id && it.quantity > 0 } }
        val bestHeal = game.state.bag
            .filter { it.usableOverworld && !it.isEvoStone && !it.isRevive && it.quantity > 0 }
            .maxByOrNull { it.buyPrice }

        data class HotbarSlotSpec(
            val num: Int,
            val title: String,
            val sub: String,
            val itemId: String?,
            val fallbackIcon: String,
            val tint: Color,
            val count: Int = 0,
            val active: Boolean = false,
            val action: () -> Unit,
        )

        val slots = listOf(
            HotbarSlotSpec(1, if (game.state.biking) "Bajar de la Bici" else "Bicicleta", "Alternar bici", bikeItem, "run", UiTheme.accentHover, active = game.state.biking) {
                triggerHotbarSlot(1)
            },
            HotbarSlotSpec(2, "Mapa / Vuelo", "PokéNav de Hoenn", null, "map", UiTheme.blue) {
                triggerHotbarSlot(2)
            },
            HotbarSlotSpec(3, "Pescar", if (bestRod != null) "Usar caña" else "Caña de pescar", bestRod, "pokeball", UiTheme.blue) {
                triggerHotbarSlot(3)
            },
            HotbarSlotSpec(4, bestHeal?.name ?: "Curación Rápida", if (bestHeal != null) "Curar Pokémon herido" else "Abrir Mochila", bestHeal?.itemId, "heal", UiTheme.accentHover, count = bestHeal?.quantity ?: 0) {
                triggerHotbarSlot(4)
            },
            HotbarSlotSpec(5, "Interactuar / Surf", "Hablar o usar Surf", null, "sparkle", UiTheme.gold) {
                triggerHotbarSlot(5)
            },
        )

        slots.forEach { spec ->
            val cell = Table().apply {
                background = game.skin.getDrawable(if (spec.active) "hud-slot-hover" else "hud-slot")
                pad(3f)
                touchable = Touchable.enabled
            }
            val topNum = Label("${spec.num}", game.skin, "tiny").apply { color = UiTheme.textMuted }
            cell.add(topNum).left().expandX().row()
            val itemTex = spec.itemId?.let { UiTheme.itemIcon(it) }
            if (itemTex != null) {
                cell.add(Image(itemTex).apply { setScaling(Scaling.fit) }).size(22f).center().row()
            } else {
                UiTheme.iconImage(spec.fallbackIcon, spec.tint)?.let { cell.add(it).size(20f).center().row() }
            }
            if (spec.count > 0) {
                cell.add(Label("x${spec.count}", game.skin, "tiny").apply { color = Color.WHITE }).right()
            }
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
                    spec.action()
                }
            })
            hotbarContent.add(cell).size(42f, 44f).padRight(4f)
        }
    }

    private fun triggerHotbarSlot(slot: Int) {
        if (activeModal != null || chatOpen || isSequenceRunning()) return
        game.audio.playSfx("blip", 0.7f)
        when (slot) {
            1 -> game.ws.sendFieldAction("bike")
            2 -> togglePokenavModal()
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
                    toggleBagModal()
                }
            }
            5 -> game.ws.sendInteract(game.state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
        }
    }

    private fun refreshPartyStrip() {
        partyStripContent.clear()
        val party = game.state.party
        if (game.state.followerSlotIndex >= party.size) {
            game.state.followerSlotIndex = 0
        }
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
                if (icon != null) {
                    cell.add(Image(icon).apply { setScaling(Scaling.fit) }).size(34f, 30f).row()
                } else {
                    cell.add(Label("#${mon.speciesId}", game.skin, "tiny")).height(30f).row()
                }
                val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
                cell.add(buildBar(hpRatio, UiTheme.hpColor(hpRatio), 36f, 4f)).padTop(2f)

                cell.addListener(object : ClickListener(-1) {
                    override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                        if (pointer == -1 && activePopover == null) {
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
                        if (event?.button == Input.Buttons.RIGHT) {
                            showModal("summary", GameModals.buildPokemonSummaryModal(
                                game, mon,
                                onRename = { nick -> game.ws.sendRenamePokemon(mon.id, nick) },
                                onClose = { closeModal() },
                            ))
                        } else {
                            openPartySlotPopover(cell, idx, mon)
                        }
                    }
                })
            } else {
                cell.add(Label("·", game.skin, "tiny").apply { color = UiTheme.textMuted })
                cell.addListener(object : ClickListener() {
                    override fun clicked(event: InputEvent?, x: Float, y: Float) {
                        togglePartyModal()
                    }
                })
            }
            partyStripContent.add(cell).size(44f, 44f).padBottom(if (idx < 5) 4f else 0f).row()
        }
    }

    private fun closePopover() {
        activePopover?.remove()
        activePopover = null
        activePopoverKind = ""
    }

    private fun showAnchoredPopover(kind: String, anchor: Actor, content: Table, leftOf: Boolean = false) {
        if (activePopoverKind == kind) {
            closePopover()
            return
        }
        closePopover()
        tooltips.hide()
        content.pack()
        tmpVec2.set(0f, 0f)
        anchor.localToStageCoordinates(tmpVec2)
        val vw = hudStage.viewport.worldWidth
        val vh = hudStage.viewport.worldHeight
        val px = if (leftOf) {
            (tmpVec2.x - content.width - 10f).coerceIn(10f, vw - content.width - 10f)
        } else {
            (tmpVec2.x + anchor.width - content.width).coerceIn(10f, vw - content.width - 10f)
        }
        val py = if (leftOf) {
            (tmpVec2.y + anchor.height / 2f - content.height / 2f).coerceIn(10f, vh - content.height - 10f)
        } else {
            (tmpVec2.y + anchor.height + 10f).coerceIn(10f, vh - content.height - 10f)
        }
        content.setPosition(px, py)
        activePopover = content
        activePopoverKind = kind
        hudStage.addActor(content)
        content.toFront()
    }

    private fun popoverItem(label: String, action: () -> Unit): TextButton {
        val btn = TextButton(label, game.skin, "popover-row")
        btn.label.setAlignment(com.badlogic.gdx.utils.Align.left)
        btn.addListener(click {
            game.audio.playSfx("blip", 0.65f)
            action()
        })
        return btn
    }

    private fun openPartySlotPopover(anchor: Actor, idx: Int, mon: Pokemno.PokemonView) {
        val pop = Table().apply {
            background = game.skin.getDrawable("popover-bg")
            pad(8f)
            defaults().width(172f).height(30f).padBottom(3f)
        }
        pop.add(Label("${mon.nickname.ifBlank { mon.name }}  Nv.${mon.level}", game.skin, "tiny").apply {
            color = UiTheme.gold
        }).left().height(20f).padLeft(6f).row()
        pop.add(popoverItem("Ver ficha") {
            closePopover()
            showModal("summary", GameModals.buildPokemonSummaryModal(
                game, mon,
                onRename = { nick -> game.ws.sendRenamePokemon(mon.id, nick) },
                onClose = { closeModal() },
            ))
        }).row()
        if (idx > 0) {
            pop.add(popoverItem("Poner de líder") {
                closePopover()
                game.ws.sendReorderParty(idx, 0)
            }).row()
        }
        pop.add(popoverItem(if (game.state.followerSlotIndex == idx && game.state.showFollower) "Seguidor activo ✓" else "Elegir como seguidor") {
            game.state.followerSlotIndex = idx
            game.state.showFollower = true
            ClientPrefs.saveFrom(game.state, game.audio)
            refreshPartyStrip()
            closePopover()
            showToast("${mon.nickname.ifBlank { mon.name }} ahora te sigue.", 2.2f)
        }).row()
        val heal = game.state.bag.firstOrNull { it.usableOverworld && !it.isEvoStone && !it.isRevive && it.quantity > 0 }
        val revive = game.state.bag.firstOrNull { it.isRevive && it.quantity > 0 }
        if (mon.hp == 0 && revive != null) {
            pop.add(popoverItem("Revivir (${revive.name})") {
                closePopover()
                game.ws.sendUseOverworldItem(revive.itemId, mon.id)
            }).row()
        } else if (mon.hp in 1 until mon.maxHp && heal != null) {
            pop.add(popoverItem("Curar (${heal.name})") {
                closePopover()
                game.ws.sendUseOverworldItem(heal.itemId, mon.id)
            }).row()
        }
        pop.add(popoverItem("Abrir Equipo [P]") {
            closePopover()
            togglePartyModal()
        })
        showAnchoredPopover("party_$idx", anchor, pop, leftOf = true)
    }

    private fun toggleSocialPopover(anchor: Actor) {
        var pickingFollower = false
        val pop = Table().apply {
            background = game.skin.getDrawable("popover-bg")
            pad(8f)
        }
        fun rebuild() {
            pop.clear()
            pop.defaults().width(205f).height(30f).padBottom(3f)
            if (!pickingFollower) {
                pop.add(popoverItem("Jugadores en línea") {
                    closePopover()
                    openPlayersModal()
                }).row()
                pop.add(popoverItem("Elegir Seguidor ▸") {
                    pickingFollower = true
                    rebuild()
                    pop.pack()
                }).row()
                pop.add(popoverItem(if (game.state.showFollower) "Ocultar Seguidor" else "Mostrar Seguidor") {
                    game.state.showFollower = !game.state.showFollower
                    ClientPrefs.saveFrom(game.state, game.audio)
                    refreshPartyStrip()
                    closePopover()
                    showToast(if (game.state.showFollower) "Seguidor activado." else "Seguidor oculto.", 1.8f)
                }).row()
                pop.add(popoverItem("Sistema de PC / Cajas") {
                    closePopover()
                    game.ws.sendRequestPc()
                })
            } else {
                pop.add(popoverItem("◂ Volver") {
                    pickingFollower = false
                    rebuild()
                    pop.pack()
                }).row()
                game.state.party.forEachIndexed { idx, mon ->
                    val mark = if (idx == game.state.followerSlotIndex) " ✓" else ""
                    pop.add(popoverItem("${mon.nickname.ifBlank { mon.name }} Nv.${mon.level}$mark") {
                        game.state.followerSlotIndex = idx
                        game.state.showFollower = true
                        ClientPrefs.saveFrom(game.state, game.audio)
                        refreshPartyStrip()
                        closePopover()
                        showToast("${mon.nickname.ifBlank { mon.name }} ahora te sigue.", 2.0f)
                    }).row()
                }
            }
        }
        rebuild()
        showAnchoredPopover("social", anchor, pop, leftOf = false)
    }

    private fun toggleMenuPopover(anchor: Actor) {
        val pop = Table().apply {
            background = game.skin.getDrawable("popover-bg")
            pad(8f)
            defaults().width(196f).height(30f).padBottom(3f)
        }
        pop.add(popoverItem("Equipo [P]") { closePopover(); togglePartyModal() }).row()
        pop.add(popoverItem("Mapa / Vuelo [M]") { closePopover(); togglePokenavModal() }).row()
        pop.add(popoverItem("Personalizar Avatar") { closePopover(); toggleAvatarModal() }).row()
        pop.add(popoverItem("Ajustes") { closePopover(); toggleSettingsModal() }).row()
        pop.add(popoverItem("Desatascar (Centro)") { closePopover(); game.ws.sendFieldAction("unstuck") }).row()
        pop.add(popoverItem("Menú Principal [Esc]") { closePopover(); toggleEscapeMenu() }).row()
        pop.add(popoverItem("Salir de la Sala") { closePopover(); logoutToLobby() })
        showAnchoredPopover("menu", anchor, pop, leftOf = false)
    }

    private fun openPlayersModal() {
        showModal("players", SocialModals.buildPlayersOnlineModal(
            game,
            onChallengePvp = { uid -> game.ws.sendChallengePvp(uid); closeModal() },
            onTrade = { uid -> game.ws.sendTradeRequest(uid); closeModal() },
            onClose = { closeModal() },
        ))
    }

    private fun logoutToLobby() {
        val sess = game.state.session
        val url = game.state.serverUrl
        if (sess != null) {
            game.ioExecutor.submit { game.api.logout(url, sess.refreshToken) }
        }
        game.ws.disconnect()
        game.state.resetRoomState()
        game.showAuthRoomScreen()
    }

    private fun toggleEscapeMenu() {
        if (activeModalKind == "escape") return closeModal()
        if (activeModalKind == "starters") return
        showModal("escape", GameModals.buildEscapeMenuModal(
            game,
            onParty = { closeModal(); togglePartyModal() },
            onBag = { closeModal(); toggleBagModal() },
            onProfile = { closeModal(); game.ws.sendRequestProfile() },
            onPokedex = { closeModal(); game.ws.sendRequestPokedex() },
            onAvatar = { closeModal(); toggleAvatarModal() },
            onPokenav = { closeModal(); togglePokenavModal() },
            onPlayers = { closeModal(); openPlayersModal() },
            onPc = { closeModal(); game.ws.sendRequestPc() },
            onSettings = { closeModal(); toggleSettingsModal() },
            onUnstuck = { closeModal(); game.ws.sendFieldAction("unstuck") },
            onLogout = { closeModal(); logoutToLobby() },
            onClose = { closeModal() },
        ))
    }

    private fun buildTouchPad(): Table {
        val pad = Table()
        pad.add().size(52f)
        pad.add(makeTouchArrow("arrow_up", Pokemno.Direction.DIRECTION_UP)).size(52f).pad(3f)
        pad.add().size(52f).row()
        pad.add(makeTouchArrow("arrow_left", Pokemno.Direction.DIRECTION_LEFT)).size(52f).pad(3f)
        pad.add().size(52f)
        pad.add(makeTouchArrow("arrow_right", Pokemno.Direction.DIRECTION_RIGHT)).size(52f).pad(3f).row()
        pad.add().size(52f)
        pad.add(makeTouchArrow("arrow_down", Pokemno.Direction.DIRECTION_DOWN)).size(52f).pad(3f)
        pad.add().size(52f)
        return pad
    }

    private fun makeTouchArrow(iconName: String, dir: Pokemno.Direction): ImageButton {
        val btn = UiTheme.transparentIconButton(game.skin, iconName, Color(1f, 1f, 1f, 0.85f))
        btn.addListener(object : InputListener() {
            override fun touchDown(event: InputEvent?, x: Float, y: Float, pointer: Int, button: Int): Boolean {
                heldTouchDir = dir
                if (canMoveNow()) sendStep(dir)
                return true
            }

            override fun touchUp(event: InputEvent?, x: Float, y: Float, pointer: Int, button: Int) {
                if (heldTouchDir == dir) heldTouchDir = null
            }
        })
        return btn
    }

    private fun refreshHud() {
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
        UiTheme.icon(iconName)?.let {
            routeIconImg.drawable = TextureRegionDrawable(it).tint(tint)
        }
        routeTooltipLabel.setText(labelText)
        routeTooltipLabel.color = tint
        refreshHotbar()
        refreshPartyStrip()
    }

    private fun showToast(text: String, seconds: Float = 3.2f) {
        toastLabel.setText(text)
        toastBox.isVisible = true
        toastTimer = seconds
    }

    private fun closeModal() {
        tooltips.hide()
        closePopover()
        activeModal?.remove()
        activeModal = null
        activeModalKind = ""
        activeComicBubble = null
    }

    private fun showModal(kind: String, modal: Actor) {
        closeModal()
        activeModal = modal
        activeModalKind = kind
        hudStage.addActor(modal)
    }

    private fun showStarterModal(choices: List<Pokemno.StarterChoice>) {
        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.80f))
        }
        val window = Table().apply {
            background = game.skin.getDrawable("panel")
            pad(26f)
        }
        window.add(Label("Elige tu compañero inicial", game.skin, "title")).padBottom(4f).row()
        window.add(
            Label("Elige el Pokémon que iniciará tu aventura en Hoenn.", game.skin, "muted"),
        ).padBottom(20f).row()

        val row = Table()
        choices.forEach { choice ->
            val card = Table().apply {
                background = game.skin.getDrawable("card")
                pad(18f)
            }
            val tex = game.loadPokemonSprite(choice.speciesId, "front")
            if (tex != null) {
                card.add(Image(tex).apply { setScaling(Scaling.fit) }).size(116f).padBottom(10f).row()
            } else {
                card.add(Label("#${choice.speciesId}", game.skin, "subtitle")).height(116f).padBottom(10f).row()
            }
            card.add(Label(choice.name, game.skin, "subtitle")).padBottom(2f).row()
            card.add(Label("Nv. ${choice.level}  ·  BST ${choice.bst}", game.skin, "tiny")).padBottom(10f).row()

            val typesRow = Table()
            choice.typesList.forEach { t ->
                val bTex = UiTheme.typeBadgeTexture(t)
                if (bTex != null) {
                    typesRow.add(Image(bTex).apply { setScaling(Scaling.fit) }).size(56f, 24f).padRight(4f)
                } else {
                    val pill = Table().apply {
                        background = UiTheme.pillDrawable(UiTheme.typeColor(t))
                        pad(2f, 8f, 2f, 8f)
                        add(Label(t, game.skin, "tiny"))
                    }
                    typesRow.add(pill).padRight(4f)
                }
            }
            card.add(typesRow).padBottom(16f).row()

            val pickBtn = TextButton("Elegir", game.skin, "primary")
            pickBtn.addListener(click {
                game.ws.sendChooseStarter(choice.slot)
                closeModal()
            })
            card.add(pickBtn).width(150f).height(36f)
            row.add(card).width(220f).pad(8f)
        }
        window.add(row)
        overlay.add(window).center()
        showModal("starters", overlay)
    }

    private fun togglePartyModal() {
        if (activeModalKind == "party") return closeModal()
        if (activeModalKind == "starters") return

        val overlay = Table().apply {
            setFillParent(true)
            background = UiTheme.solidDrawable(Color(0.02f, 0.03f, 0.05f, 0.76f))
        }
        val window = Table().apply {
            background = game.skin.getDrawable("panel")
            pad(20f)
        }
        val header = Table()
        UiTheme.iconImage("party", UiTheme.accentHover)?.let { header.add(it).size(20f).padRight(8f) }
        header.add(Label("Equipo (${game.state.party.size}/6)", game.skin, "subtitle")).expandX().left()
        val followerBtn = TextButton(
            if (game.state.showFollower) "Seguidor: ON" else "Seguidor: OFF",
            game.skin,
            if (game.state.showFollower) "primary" else "ghost",
        )
        followerBtn.addListener(click {
            game.audio.playSfx("click")
            game.state.showFollower = !game.state.showFollower
            followerBtn.setText(if (game.state.showFollower) "Seguidor: ON" else "Seguidor: OFF")
            followerBtn.style = game.skin.get(
                if (game.state.showFollower) "primary" else "ghost",
                TextButton.TextButtonStyle::class.java,
            )
            showToast(if (game.state.showFollower) "Pokémon seguidor activado." else "Pokémon seguidor oculto.", 1.8f)
        })
        header.add(followerBtn).height(28f).padRight(8f)
        val closeBtn = UiTheme.transparentIconButton(game.skin, "close", UiTheme.textMuted)
        closeBtn.addListener(click { closeModal() })
        header.add(closeBtn).size(30f)
        window.add(header).expandX().fillX().padBottom(12f).row()

        val list = Table().apply { top().left() }
        if (game.state.party.isEmpty()) {
            list.add(Label("Aún no tienes Pokémon. Habla con el Prof. Abedul en su laboratorio.", game.skin, "muted")).pad(18f)
        } else {
            val healItem = game.state.bag.firstOrNull { it.usableOverworld && !it.isEvoStone && !it.isRevive && it.quantity > 0 }
            val reviveItem = game.state.bag.firstOrNull { it.isRevive && it.quantity > 0 }
            game.state.party.forEachIndexed { idx, mon ->
                val card = Table().apply {
                    background = game.skin.getDrawable(if (mon.isShiny) "card-gold" else "card")
                    pad(10f, 14f, 10f, 14f)
                }
                val icon = game.loadPokemonSprite(mon.speciesId, "icon") ?: game.loadPokemonSprite(mon.speciesId, "front")
                if (icon != null) {
                    card.add(Image(icon).apply { setScaling(Scaling.fit) }).size(52f).padRight(12f)
                }
                val info = Table()
                val titleRow = Table()
                titleRow.add(Label(mon.nickname.ifBlank { mon.name }, game.skin, "medium")).left()
                if (mon.isShiny) {
                    UiTheme.iconImage("sparkle", UiTheme.gold)?.let { titleRow.add(it).size(13f).padLeft(5f) }
                }
                UiTheme.statusBadge(mon.status)?.let { (code, col) ->
                    val chip = Table().apply {
                        background = UiTheme.pillDrawable(col)
                        pad(1f, 5f, 1f, 5f)
                        add(Label(code, game.skin, "tiny").apply { color = Color.WHITE })
                    }
                    titleRow.add(chip).padLeft(6f)
                }
                titleRow.add(Label("Nv. ${mon.level}", game.skin, "tiny")).padLeft(10f).left()
                info.add(titleRow).left().row()

                val hpRatio = if (mon.maxHp > 0) mon.hp.toFloat() / mon.maxHp.toFloat() else 0f
                val hpRow = Table()
                hpRow.add(buildBar(hpRatio, UiTheme.hpColor(hpRatio), 190f, 7f)).padRight(8f)
                hpRow.add(Label("${mon.hp}/${mon.maxHp} PS", game.skin, "tiny"))
                info.add(hpRow).left().padTop(4f).row()

                if (mon.expToNext > 0) {
                    val expRatio = (mon.exp.toFloat() / mon.expToNext.toFloat()).coerceIn(0f, 1f)
                    info.add(buildBar(expRatio, UiTheme.blue, 190f, 3f)).left().padTop(3f).row()
                }
                val metaParts = listOfNotNull(
                    mon.nature.takeIf { it.isNotBlank() },
                    mon.abilityName.takeIf { it.isNotBlank() },
                    mon.heldItemName.takeIf { it.isNotBlank() }?.let { "Objeto: $it" },
                ).joinToString(" · ")
                if (metaParts.isNotBlank()) {
                    info.add(Label(metaParts, game.skin, "tiny").apply { color = UiTheme.textMuted }).left().padTop(3f).row()
                }
                val movesSummary = mon.movesList.joinToString("  ·  ") { "${it.name} ${it.pp}/${it.maxPp}" }
                info.add(Label(movesSummary.ifBlank { "Sin movimientos" }, game.skin, "tiny")).left().padTop(3f)
                card.add(info).expandX().fillX().left()

                val actionsCol = Table().apply { defaults().padBottom(4f) }
                val summaryBtn = TextButton("Ficha", game.skin, "ghost")
                summaryBtn.addListener(click {
                    showModal("summary", GameModals.buildPokemonSummaryModal(
                        game, mon,
                        onRename = { nick -> game.ws.sendRenamePokemon(mon.id, nick) },
                        onClose = { closeModal() },
                    ))
                })
                actionsCol.add(summaryBtn).width(84f).height(26f).row()
                if (idx > 0) {
                    val leadBtn = TextButton("Líder", game.skin, "accent")
                    leadBtn.addListener(click {
                        game.ws.sendReorderParty(idx, 0)
                    })
                    actionsCol.add(leadBtn).width(84f).height(26f).row()
                }
                if (mon.heldItemId.isNotBlank()) {
                    val unequipBtn = TextButton("Quitar obj.", game.skin, "ghost")
                    unequipBtn.addListener(click {
                        game.ws.sendEquipItem("", mon.id)
                    })
                    actionsCol.add(unequipBtn).width(84f).height(26f).row()
                }
                if (mon.hp == 0 && reviveItem != null) {
                    val revBtn = TextButton("Revivir", game.skin, "warning")
                    revBtn.addListener(click { game.ws.sendUseOverworldItem(reviveItem.itemId, mon.id) })
                    actionsCol.add(revBtn).width(84f).height(26f).row()
                } else if (mon.hp in 1 until mon.maxHp && healItem != null) {
                    val healBtn = TextButton("Curar", game.skin, "primary")
                    healBtn.addListener(click { game.ws.sendUseOverworldItem(healItem.itemId, mon.id) })
                    actionsCol.add(healBtn).width(84f).height(26f).row()
                }
                card.add(actionsCol).padLeft(10f).right()

                list.add(card).expandX().fillX().padBottom(8f).row()
            }
        }
        window.add(ScrollPane(list, game.skin).apply { setScrollingDisabled(true, false) }).size(680f, 380f)
        overlay.add(window).center()
        showModal("party", overlay)
    }

    private fun togglePokenavModal() {
        if (activeModalKind == "pokenav") return closeModal()
        if (activeModalKind == "starters") return
        showModal("pokenav", GameModals.buildPokenavModal(
            game,
            onFly = { mid -> startFlySequence(mid) },
            onClose = { closeModal() },
        ))
    }

    private fun toggleSettingsModal() {
        if (activeModalKind == "settings") return closeModal()
        if (activeModalKind == "starters") return
        showModal("settings", GameModals.buildSettingsModal(
            game,
            onUnstuck = { game.ws.sendFieldAction("unstuck") },
            onClose = { closeModal() },
        ))
    }

    private fun toggleBagModal() {
        if (activeModalKind == "bag") return closeModal()
        if (activeModalKind == "starters") return
        showModal("bag", GameModals.buildBagModal(
            game,
            tooltips = tooltips,
            onUseItem = { it ->
                val isFieldKey = it.itemId in setOf("ITEM_OLD_ROD", "ITEM_GOOD_ROD", "ITEM_SUPER_ROD", "ITEM_MACH_BIKE", "ITEM_ACRO_BIKE")
                if (isFieldKey) {
                    game.ws.sendUseOverworldItem(it.itemId, "")
                    closeModal()
                } else {
                    val verb = when {
                        it.isTm || it.category == "tm" -> "Enseñar"
                        it.isEvoStone -> "Evoluc."
                        else -> "Usar"
                    }
                    showModal("picker", SocialModals.buildPartyPickerModal(
                        game, "$verb ${it.name}", verb,
                        onPick = { mon -> game.ws.sendUseOverworldItem(it.itemId, mon.id); closeModal() },
                        onClose = { closeModal() },
                    ))
                }
            },
            onEquipItem = { it ->
                showModal("picker", SocialModals.buildPartyPickerModal(
                    game, "Equipar ${it.name}", "Equipar",
                    onPick = { mon -> game.ws.sendEquipItem(it.itemId, mon.id); closeModal() },
                    onClose = { closeModal() },
                ))
            },
            onClose = { closeModal() },
        ))
    }

    private fun toggleAvatarModal() {
        if (activeModalKind == "avatar") return closeModal()
        if (activeModalKind == "starters") return
        val modal = AvatarModal(
            uiSkin = game.skin,
            renderer = game.avatars,
            initialStyle = game.state.selfAvatar,
            onSave = { style ->
                game.state.selfAvatar = style
                game.ws.sendUpdateAvatar(style)
                closeModal()
                showToast("Apariencia actualizada.")
            },
            onClose = { closeModal() },
        )
        showModal("avatar", modal)
    }

    private fun projectSpeakerToHud(npcId: String): Pair<Float, Float>? {
        val mapH = game.state.mapHeight.coerceAtLeast(1)
        val vis = game.maps.getVisuals(game.state.mapId)
        val npc = if (npcId.isNotBlank()) vis?.meta?.npcs?.firstOrNull { it.id == npcId } else null
        val wx: Float
        val wy: Float
        if (npc != null) {
            wx = npc.x * tileSize + tileSize / 2f
            wy = (mapH - 1 - npc.y) * tileSize + tileSize * 1.45f
        } else {
            return null
        }
        tmpVec3.set(wx, wy, 0f)
        worldViewport.project(tmpVec3)
        tmpVec2.set(tmpVec3.x, Gdx.graphics.height - tmpVec3.y)
        hudStage.screenToStageCoordinates(tmpVec2)
        return tmpVec2.x to tmpVec2.y
    }

    private fun showDialogModal(speaker: String, text: String, npcId: String = "") {
        if (npcId.isNotBlank()) {
            talkingNpcId = npcId
            talkingNpcFacing = oppositeFacingString(game.state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
        }
        val bubble = ComicSpeechBubble(
            game = game,
            speaker = speaker,
            fullText = text,
            speakerScreenProvider = { projectSpeakerToHud(npcId) },
        ) {
            talkingNpcId = ""
            talkingNpcFacing = ""
            activeComicBubble = null
            closeModal()
        }
        showModal("dialog", bubble)
        activeComicBubble = bubble
    }

    private fun oppositeFacingString(dir: Pokemno.Direction): String = when (dir) {
        Pokemno.Direction.DIRECTION_UP -> "down"
        Pokemno.Direction.DIRECTION_DOWN -> "up"
        Pokemno.Direction.DIRECTION_LEFT -> "right"
        Pokemno.Direction.DIRECTION_RIGHT -> "left"
        else -> "down"
    }

    private fun isSequenceRunning(): Boolean = fieldSequenceKind.isNotEmpty() || battleWipeActive

    private fun startSequence(kind: String, duration: Float, tx: Int = 0, ty: Int = 0, onEnd: () -> Unit) {
        fieldSequenceKind = kind
        fieldSequenceTimer = 0f
        fieldSequenceDuration = duration.coerceAtLeast(0.05f)
        fieldSequenceTargetX = tx
        fieldSequenceTargetY = ty
        fieldSequenceOnEnd = onEnd
        lastFishingDotCount = 0
    }

    private fun startBattleWipe() {
        battleWipeActive = true
        battleWipeProgress = 0f
        pendingBattleAfterWipe = true
        game.audio.playSfx("battle_start")
    }

    private fun startFlySequence(destMapId: String) {
        val self = game.state.selfChar ?: return game.ws.sendFlyToMap(destMapId)
        game.audio.playSfx("fly")
        groundEffects.add(ActiveGroundFx("bird", self.x.toFloat(), self.y.toFloat(), duration = 0.60f))
        startSequence("fly_out", 0.58f, self.x, self.y) {
            warpFadeAlpha = 1.0f
            game.ws.sendFlyToMap(destMapId)
        }
    }

    private fun buildBar(ratio: Float, color: Color, width: Float, height: Float): Table {
        val c = ratio.coerceIn(0f, 1f)
        val box = Table().apply { background = UiTheme.solidDrawable(Color(0.03f, 0.04f, 0.06f, 0.9f)) }
        box.add(Table().apply { background = UiTheme.solidDrawable(color) }).width(width * c).height(height)
        box.add().width(width * (1f - c)).height(height)
        return box
    }

    private fun canMoveNow(): Boolean = activeModal == null && !chatOpen && !isSequenceRunning() && stepCooldown <= 0f && turnDelayTimer <= 0f && !playerStep.active

    private fun toggleChatBox() {
        chatOpen = !chatOpen
        chatFeedBox.isVisible = chatOpen
        if (chatOpen) {
            refreshChatLines()
            chatInputField?.let { hudStage.keyboardFocus = it }
        } else {
            hudStage.keyboardFocus = null
        }
    }

    private fun refreshChatLines() {
        chatLinesTable.clear()
        val combined = mutableListOf<Pair<String, Color>>()
        game.state.feedLog.takeLast(4).forEach {
            combined.add("[Feed] ${it.message}" to UiTheme.gold)
        }
        game.state.chatLog.takeLast(8).forEach {
            combined.add("${it.username}: ${it.text}" to UiTheme.textPrimary)
        }
        if (combined.isEmpty()) {
            chatLinesTable.add(Label("Sin mensajes todavía.", game.skin, "tiny")).left()
            return
        }
        combined.forEach { (line, col) ->
            chatLinesTable.add(Label(line, game.skin, "tiny").apply {
                color = col
                setWrap(true)
            }).width(340f).left().padBottom(3f).row()
        }
    }

    private fun sendStep(dir: Pokemno.Direction) {
        val shiftHeld = Gdx.input.isKeyPressed(Input.Keys.SHIFT_LEFT) || Gdx.input.isKeyPressed(Input.Keys.SHIFT_RIGHT)
        val run = if (game.state.toggleRun) isRunning else (isRunning || shiftHeld)
        val expectedDur = MovementTimings.durationFor(run, game.state.surfing, game.state.biking, false)
        // Allow seamless chaining right when current tile completes (~1 frame grace)
        stepCooldown = (expectedDur - 0.014f).coerceAtLeast(0.055f)
        game.ws.sendMoveStep(dir, run)
    }

    private fun handleKeyboard(delta: Float) {
        if (stepCooldown > 0f) stepCooldown = (stepCooldown - delta).coerceAtLeast(0f)
        if (turnDelayTimer > 0f) turnDelayTimer = (turnDelayTimer - delta).coerceAtLeast(0f)
        if (chatOpen) {
            if (Gdx.input.isKeyJustPressed(Input.Keys.ESCAPE)) toggleChatBox()
            if (Gdx.input.isKeyJustPressed(Input.Keys.ENTER)) {
                val txt = chatInputField?.text?.trim().orEmpty()
                if (txt.isNotEmpty()) {
                    game.ws.sendChat(txt)
                    chatInputField?.text = ""
                }
            }
            return
        }
        if (isSequenceRunning()) return
        if (game.state.toggleRun && (Gdx.input.isKeyJustPressed(Input.Keys.SHIFT_LEFT) || Gdx.input.isKeyJustPressed(Input.Keys.SHIFT_RIGHT))) {
            isRunning = !isRunning
            showToast(if (isRunning) "Correr: Activado" else "Correr: Desactivado", 1.3f)
        }
        if (activeModal == null) {
            when {
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_1) -> { triggerHotbarSlot(1); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_2) -> { triggerHotbarSlot(2); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_3) -> { triggerHotbarSlot(3); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_4) -> { triggerHotbarSlot(4); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_5) -> { triggerHotbarSlot(5); return }
            }
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.T) && activeModal == null) return toggleChatBox()
        if (Gdx.input.isKeyJustPressed(Input.Keys.P) && activeModalKind != "starters") return togglePartyModal()
        if (Gdx.input.isKeyJustPressed(Input.Keys.B) && activeModalKind != "starters") return toggleBagModal()
        if (Gdx.input.isKeyJustPressed(Input.Keys.M) && activeModalKind != "starters") return togglePokenavModal()
        if (Gdx.input.isKeyJustPressed(Input.Keys.N) && activeModalKind != "starters") {
            if (activeModalKind == "dex") closeModal() else game.ws.sendRequestPokedex()
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.C) && activeModalKind != "starters") {
            if (activeModalKind == "profile") closeModal() else game.ws.sendRequestProfile()
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.U) && activeModalKind != "starters") {
            if (activeModalKind == "players") closeModal() else openPlayersModal()
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.F) && activeModal == null) {
            game.ws.sendFieldAction("fish")
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.V) && activeModal == null) {
            game.ws.sendFieldAction("bike")
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.E) || Gdx.input.isKeyJustPressed(Input.Keys.SPACE)) {
            if (activeModalKind == "dialog" || activeModalKind == "ferry") {
                activeComicBubble?.advanceOrComplete() ?: closeModal()
            } else if (activeModal == null) {
                game.ws.sendInteract(game.state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
            }
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.ESCAPE)) {
            if (activePopover != null) {
                closePopover()
            } else if (activeModal != null && activeModalKind != "starters") {
                talkingNpcId = ""
                talkingNpcFacing = ""
                activeComicBubble = null
                closeModal()
            } else if (activeModal == null) {
                toggleEscapeMenu()
            }
            return
        }
        if (!canMoveNow()) return
        val dir = heldTouchDir ?: when {
            Gdx.input.isKeyPressed(Input.Keys.W) || Gdx.input.isKeyPressed(Input.Keys.UP) -> Pokemno.Direction.DIRECTION_UP
            Gdx.input.isKeyPressed(Input.Keys.S) || Gdx.input.isKeyPressed(Input.Keys.DOWN) -> Pokemno.Direction.DIRECTION_DOWN
            Gdx.input.isKeyPressed(Input.Keys.A) || Gdx.input.isKeyPressed(Input.Keys.LEFT) -> Pokemno.Direction.DIRECTION_LEFT
            Gdx.input.isKeyPressed(Input.Keys.D) || Gdx.input.isKeyPressed(Input.Keys.RIGHT) -> Pokemno.Direction.DIRECTION_RIGHT
            else -> null
        }
        if (dir != null) {
            val self = game.state.selfChar
            // Classic GBA turn-in-place grace when idle and changing direction
            if (self != null && !playerStep.active && !game.state.biking && !game.state.surfing && self.facing != dir && stepCooldown <= 0f) {
                val justPressed = Gdx.input.isKeyJustPressed(Input.Keys.W) || Gdx.input.isKeyJustPressed(Input.Keys.UP) ||
                    Gdx.input.isKeyJustPressed(Input.Keys.S) || Gdx.input.isKeyJustPressed(Input.Keys.DOWN) ||
                    Gdx.input.isKeyJustPressed(Input.Keys.A) || Gdx.input.isKeyJustPressed(Input.Keys.LEFT) ||
                    Gdx.input.isKeyJustPressed(Input.Keys.D) || Gdx.input.isKeyJustPressed(Input.Keys.RIGHT)
                if (justPressed) {
                    game.state.selfChar = self.toBuilder().setFacing(dir).build()
                    turnDelayTimer = MovementTimings.TURN_DELAY_SEC
                    return
                }
            }
            sendStep(dir)
        }
    }

    override fun render(delta: Float) {
        tileAnimTime += delta
        if (warpFadeAlpha > 0f) {
            warpFadeAlpha = (warpFadeAlpha - delta * 2.6f).coerceAtLeast(0f)
        }
        if (toastTimer > 0f) {
            toastTimer -= delta
            if (toastTimer <= 0f) toastBox.isVisible = false
        }

        // Advance active overworld sequence (fishing, heal, HM, trainer spot, fly)
        if (fieldSequenceKind.isNotEmpty()) {
            fieldSequenceTimer += delta
            if (fieldSequenceKind == "fishing_bite" || fieldSequenceKind == "fishing_miss") {
                val dots = ((fieldSequenceTimer - 0.25f) / 0.28f).toInt().coerceIn(0, 4)
                if (dots > lastFishingDotCount && dots <= 3) {
                    lastFishingDotCount = dots
                    showToast("Pesca: " + "· ".repeat(dots).trim(), 0.5f)
                    game.audio.playSfx("blip", 0.5f)
                }
                if (fieldSequenceKind == "fishing_bite" && lastFishingDotCount == 3 && fieldSequenceTimer >= 1.15f) {
                    lastFishingDotCount = 4
                    val self = game.state.selfChar
                    if (self != null) {
                        groundEffects.add(ActiveGroundFx("exclamation", self.x.toFloat(), self.y.toFloat(), duration = 0.55f))
                    }
                    game.audio.playSfx("exclamation")
                    showToast("¡Oh! ¡Han picado!", 0.7f)
                }
            }
            if (fieldSequenceTimer >= fieldSequenceDuration) {
                val cb = fieldSequenceOnEnd
                fieldSequenceKind = ""
                fieldSequenceOnEnd = null
                cb?.invoke()
            }
        }

        // Advance battle transition shutter wipe
        if (battleWipeActive) {
            battleWipeProgress += delta / 0.52f
            if (battleWipeProgress >= 1f) {
                battleWipeActive = false
                battleWipeProgress = 0f
                if (pendingBattleAfterWipe) {
                    pendingBattleAfterWipe = false
                    game.showBattleScreen()
                    return
                }
            }
        }

        // Update transient ground/world effects
        val fxIt = groundEffects.iterator()
        while (fxIt.hasNext()) {
            val fx = fxIt.next()
            fx.age += delta
            if (fx.age >= fx.duration) fxIt.remove()
        }

        drainEvents()
        if (game.screen !== this) return
        if (demoQueue.isNotEmpty()) {
            demoTimer += delta
            if (demoTimer >= demoQueue.first().first) {
                demoTimer = 0f
                demoQueue.removeFirst().second.invoke()
            }
        }
        handleKeyboard(delta)

        // Update authentic linear GBA step interpolators
        playerStep.update(delta)
        followerStepInterp.update(delta)

        game.state.remotePlayers.values.forEach { rp ->
            rp.stepInterp.update(delta)
            rp.followerInterp.update(delta)
            rp.renderX = rp.stepInterp.renderX
            rp.renderY = rp.stepInterp.renderY
            rp.followerRenderX = rp.followerInterp.renderX
            rp.followerRenderY = rp.followerInterp.renderY
            if (rp.walkTimer > 0f) rp.walkTimer = (rp.walkTimer - delta).coerceAtLeast(0f)
            if (rp.followerAnimTimer > 0f) rp.followerAnimTimer = (rp.followerAnimTimer - delta).coerceAtLeast(0f)
        }

        val mapW = game.state.mapWidth.coerceAtLeast(1)
        val mapH = game.state.mapHeight.coerceAtLeast(1)
        val camX = playerStep.renderX * tileSize + tileSize / 2f
        val camY = (mapH - 1 - playerStep.renderY) * tileSize + tileSize / 2f
        worldCamera.position.set(camX, camY, 0f)
        worldCamera.update()

        Gdx.gl.glClearColor(UiTheme.bgDeep.r, UiTheme.bgDeep.g, UiTheme.bgDeep.b, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)

        renderRealWorld(mapW, mapH)

        hudStage.act(delta)
        hudStage.draw()

        // Comic speech bubble dynamic pointer tail connecting bubble to speaker NPC
        activeComicBubble?.takeIf { it.stage != null }?.let { bubble ->
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudStage.camera.combined
            bubble.renderTail(shapeRenderer)
        }

        val hudW = hudStage.viewport.worldWidth
        val hudH = hudStage.viewport.worldHeight

        if (fieldSequenceKind == "ferry_sail") {
            renderSailingCutscene(hudW, hudH)
        }

        if (warpFadeAlpha > 0.01f) {
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudStage.camera.combined
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            shapeRenderer.color = Color(0.03f, 0.04f, 0.06f, warpFadeAlpha)
            shapeRenderer.rect(0f, 0f, hudW, hudH)
            shapeRenderer.end()
        }

        // Authentic Emerald Battle Transition: 2 quick flashes + closing horizontal bars
        if (battleWipeActive) {
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudStage.camera.combined
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            val p = battleWipeProgress.coerceIn(0f, 1f)
            if (p < 0.35f) {
                val flashWave = sin((p / 0.35f) * PI.toFloat() * 4f)
                val a = (abs(flashWave) * 0.72f).coerceIn(0f, 0.72f)
                shapeRenderer.color = Color(1f, 1f, 1f, a)
                shapeRenderer.rect(0f, 0f, hudW, hudH)
            } else {
                val wp = ((p - 0.35f) / 0.65f).coerceIn(0f, 1f)
                val stripes = 8
                val stripeH = hudH / stripes
                shapeRenderer.color = Color(0.02f, 0.03f, 0.05f, 1f)
                for (i in 0 until stripes) {
                    val w = hudW * wp
                    if (i % 2 == 0) {
                        shapeRenderer.rect(0f, i * stripeH, w, stripeH + 1f)
                    } else {
                        shapeRenderer.rect(hudW - w, i * stripeH, w, stripeH + 1f)
                    }
                }
            }
            shapeRenderer.end()
        }
    }

    private fun renderSailingCutscene(hudW: Float, hudH: Float) {
        val p = (fieldSequenceTimer / fieldSequenceDuration.coerceAtLeast(0.1f)).coerceIn(0f, 1f)
        val fadeIn = (p / 0.14f).coerceIn(0f, 1f)
        val fadeOut = ((1f - p) / 0.14f).coerceIn(0f, 1f)
        val alpha = minOf(fadeIn, fadeOut)

        // 1) Scrolling Hoenn ocean backdrop + shimmering waves
        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = hudStage.camera.combined
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        // Sky band top + Deep Hoenn ocean bottom
        val horizonY = hudH * 0.62f
        val skyCol = if (sailingVessel == "submarine") Color(0.03f, 0.10f, 0.22f, alpha) else Color(0.22f, 0.56f, 0.88f, alpha)
        val seaCol = if (sailingVessel == "submarine") Color(0.02f, 0.14f, 0.28f, alpha) else Color(0.08f, 0.34f, 0.66f, alpha)
        shapeRenderer.rect(0f, horizonY, hudW, hudH - horizonY, skyCol, skyCol, Color(skyCol.r * 0.7f, skyCol.g * 0.8f, skyCol.b, alpha), Color(skyCol.r * 0.7f, skyCol.g * 0.8f, skyCol.b, alpha))
        shapeRenderer.rect(0f, 0f, hudW, horizonY, Color(seaCol.r * 0.7f, seaCol.g * 0.8f, seaCol.b, alpha), Color(seaCol.r * 0.7f, seaCol.g * 0.8f, seaCol.b, alpha), seaCol, seaCol)

        // Animated scrolling wave crests
        shapeRenderer.color = Color(0.60f, 0.88f, 1f, 0.35f * alpha)
        for (row in 0 until 7) {
            val wy = 40f + row * (horizonY - 60f) / 7f
            val scroll = ((tileAnimTime * (140f + row * 18f)) % 180f)
            var wx = -scroll
            while (wx < hudW + 180f) {
                shapeRenderer.rectLine(wx, wy, wx + 68f, wy, 3f)
                wx += 180f
            }
        }
        shapeRenderer.end()

        // 2) Authentic vendor boat/ship sprite gliding across ocean with wake ripples + banner
        val batch = game.batch
        batch.projectionMatrix = hudStage.camera.combined
        batch.begin()
        val vesselReg = if (sailingVessel == "boat") {
            game.fieldFx.getBoatRight()
        } else {
            game.fieldFx.getFrame("ss_tidal", 0) ?: game.fieldFx.getBoatRight()
        }
        val boatX = hudW * 0.12f + hudW * 0.72f * p
        val boatY = horizonY * 0.54f + sin(tileAnimTime * 6.5f) * 7f

        // Trailing wake ripples
        game.fieldFx.getFrame("ripple", ((tileAnimTime * 8f).toInt() % game.fieldFx.frameCount("ripple").coerceAtLeast(1)))?.let { rip ->
            batch.color = Color(1f, 1f, 1f, 0.75f * alpha)
            for (k in 1..3) {
                batch.draw(rip, boatX - k * 42f, boatY - 8f, 48f, 48f)
            }
        }
        if (vesselReg != null) {
            val scale = if (sailingVessel == "boat") 4.0f else 3.0f
            val vw = vesselReg.regionWidth * scale
            val vh = vesselReg.regionHeight * scale
            batch.color = Color(1f, 1f, 1f, alpha)
            batch.draw(vesselReg, boatX - vw / 2f, boatY, vw, vh)
        }
        // Banner pill at bottom
        val bannerText = if (sailingVessel == "submarine") {
            "Sumergiéndose hacia $sailingDestName..."
        } else {
            "Navegando hacia $sailingDestName..."
        }
        glyphLayout.setText(worldFont, bannerText)
        val bw = glyphLayout.width + 44f
        val bh = 38f
        val bx = (hudW - bw) / 2f
        val by = 64f
        batch.color = Color(0.03f, 0.05f, 0.09f, 0.82f * alpha)
        batch.draw(pixelTex, bx, by, bw, bh)
        batch.color = Color.WHITE
        worldFont.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, alpha)
        worldFont.draw(batch, bannerText, (hudW - glyphLayout.width) / 2f, by + (bh + glyphLayout.height) / 2f)
        batch.end()
    }

    private fun renderRealWorld(mapW: Int, mapH: Int) {
        val vis = game.maps.getVisuals(game.state.mapId)
        val batch = game.batch
        batch.projectionMatrix = worldCamera.combined
        batch.begin()

        val worldPxW = mapW * tileSize
        val worldPxH = mapH * tileSize
        val animFrame = (tileAnimTime / 0.26f).toInt()

        if (vis != null) {
            // 1) Borde exterior repetido en mapas exteriores
            if (!vis.meta.isInterior && vis.border != null) {
                val bw = vis.border.width * mapScale
                val bh = vis.border.height * mapScale
                val startX = worldCamera.position.x - 800f
                val endX = worldCamera.position.x + 800f
                val startY = worldCamera.position.y - 500f
                val endY = worldCamera.position.y + 500f
                val tx0 = kotlin.math.floor(startX / bw).toInt()
                val tx1 = kotlin.math.ceil(endX / bw).toInt()
                val ty0 = kotlin.math.floor(startY / bh).toInt()
                val ty1 = kotlin.math.ceil(endY / bh).toInt()
                for (gy in ty0..ty1) {
                    for (gx in tx0..tx1) {
                        batch.draw(vis.border, gx * bw, gy * bh, bw, bh)
                    }
                }
            }

            // 2) Mapas adyacentes conectados (salidas abiertas y continuas como en GBA/PokeMMO)
            if (!vis.meta.isInterior) {
                vis.meta.connections.forEach { conn ->
                    val adj = game.maps.getVisuals(conn.map) ?: return@forEach
                    val aw = adj.meta.width * tileSize
                    val ah = adj.meta.height * tileSize
                    val (ax, ay) = when (conn.direction) {
                        "up" -> (conn.offset * tileSize) to worldPxH
                        "down" -> (conn.offset * tileSize) to -ah
                        "left" -> -aw to (worldPxH - ah - conn.offset * tileSize)
                        "right" -> worldPxW to (worldPxH - ah - conn.offset * tileSize)
                        else -> return@forEach
                    }
                    batch.draw(adj.groundFrames[animFrame % adj.groundFrames.size], ax, ay, aw, ah)
                }
            }

            // 3) Suelo del mapa actual
            batch.draw(vis.groundFrames[animFrame % vis.groundFrames.size], 0f, 0f, worldPxW, worldPxH)
        }

        // 3b) Ground decals (sand footprints, bike tire tracks, ripples, landing dust) beneath characters
        groundEffects.forEach { fx ->
            if (fx.kind in setOf("sand", "bike_sand", "ripple", "dust")) {
                val p = (fx.age / fx.duration).coerceIn(0f, 1f)
                val (key, frameIdx, alpha) = when (fx.kind) {
                    "sand" -> Triple("sand_footprints", if (fx.facing == Pokemno.Direction.DIRECTION_LEFT || fx.facing == Pokemno.Direction.DIRECTION_RIGHT) 1 else 0, (1f - p).coerceIn(0f, 0.85f))
                    "bike_sand" -> Triple("bike_tire_tracks", if (fx.facing == Pokemno.Direction.DIRECTION_LEFT || fx.facing == Pokemno.Direction.DIRECTION_RIGHT) 1 else 0, (1f - p).coerceIn(0f, 0.85f))
                    "ripple" -> Triple("ripple", (p * game.fieldFx.frameCount("ripple")).toInt(), (1f - p * 0.5f))
                    else -> Triple("ground_impact_dust", (p * game.fieldFx.frameCount("ground_impact_dust")).toInt(), (1f - p * 0.4f))
                }
                val reg = game.fieldFx.getFrame(key, frameIdx)
                if (reg != null) {
                    val rw = reg.regionWidth * mapScale
                    val rh = reg.regionHeight * mapScale
                    val gx = fx.tileX * tileSize + (tileSize - rw) / 2f
                    val gy = (mapH - 1 - fx.tileY) * tileSize + (tileSize - rh) / 2f
                    batch.color = Color(1f, 1f, 1f, alpha)
                    batch.draw(reg, gx, gy, rw, rh)
                    batch.color = Color.WHITE
                }
            }
        }

        // Entidades ordenadas por profundidad Y + etiquetas diferidas a una capa superior
        data class DrawableEntity(val sortY: Float, val draw: () -> Unit)
        data class PendingNameplate(val text: String, val cx: Float, val y: Float, val color: Color)
        val entities = mutableListOf<DrawableEntity>()
        val nameplates = mutableListOf<PendingNameplate>()
        val selfTileX = playerStep.renderX
        val selfTileY = playerStep.renderY

        fun drawShadowAt(worldX: Float, worldY: Float, widthScale: Float = 1f, alpha: Float = 0.32f) {
            game.fieldFx.getFrame("shadow_medium", 0)?.let { sh ->
                val shW = sh.regionWidth * mapScale * widthScale
                val shH = sh.regionHeight * mapScale * 0.85f
                batch.color = Color(1f, 1f, 1f, alpha)
                batch.draw(sh, worldX + (tileSize - shW) / 2f, worldY - 2f, shW, shH)
                batch.color = Color.WHITE
            }
        }

        vis?.meta?.npcs?.forEach { npc ->
            if (npc.flagKey.isNotBlank() && game.state.hiddenFlags.contains(npc.flagKey)) {
                return@forEach
            }
            val npcFacing = if (talkingNpcId.isNotBlank() && npc.id == talkingNpcId && talkingNpcFacing.isNotBlank()) {
                talkingNpcFacing
            } else if (npc.movementType.contains("LOOK_AROUND") || npc.movementType.contains("WANDER")) {
                val hash = abs(npc.id.hashCode() + npc.x * 31 + npc.y * 17)
                val period = 2.2f + (hash % 23) * 0.12f
                val dirs = listOf("down", "left", "up", "right")
                dirs[(((tileAnimTime + (hash % 11) * 0.37f) / period).toInt() + hash) % 4]
            } else npc.facing
            val frame = game.maps.getNpcFrame(npc.sprite, npcFacing) ?: return@forEach
            val w = frame.regionWidth * mapScale
            val h = frame.regionHeight * mapScale
            val sx = npc.x * tileSize - (w - tileSize) / 2f
            val sy = (mapH - 1 - npc.y) * tileSize
            val hasShadow = npc.action != "item_ball" && npc.action != "obstacle"
            entities.add(DrawableEntity(npc.y.toFloat()) {
                if (hasShadow) drawShadowAt(npc.x * tileSize, sy, 0.88f, 0.28f)
                batch.draw(frame, sx, sy, w, h)
            })
            val distToSelf = abs(npc.x - selfTileX) + abs(npc.y - selfTileY)
            if (game.state.showNames && distToSelf <= 6.5f && (npc.action == "starter" || npc.action == "heal" || npc.action == "shop" || npc.action == "trainer" || npc.action == "ferry")) {
                val col = when (npc.action) {
                    "trainer" -> UiTheme.amber
                    "shop", "ferry" -> UiTheme.blue
                    else -> UiTheme.gold
                }
                nameplates.add(PendingNameplate(npc.name, npc.x * tileSize + tileSize / 2f, sy + h + 14f, col))
            }
        }

        game.state.remotePlayers.values.filter { it.mapId == game.state.mapId }.forEach { rp ->
            if (game.state.showFollower && rp.followerVisible && rp.leadSpeciesId > 0 && !rp.surfing) {
                val rfStep = if (rp.followerInterp.active) rp.followerInterp.stepParity else ((tileAnimTime * 1.4f).toInt() and 1)
                val rfFrame = game.loadFollowerFrame(rp.leadSpeciesId, rp.leadIsShiny, rp.followerFacing, rfStep)
                if (rfFrame != null) {
                    val isLarge = rfFrame.regionWidth >= 48
                    val fScale = if (isLarge) mapScale * 0.68f else mapScale
                    val fw = rfFrame.regionWidth * fScale
                    val fh = rfFrame.regionHeight * fScale
                    val fx = rp.followerInterp.renderX * tileSize - (fw - tileSize) / 2f
                    val fBaseY = (mapH - 1 - rp.followerInterp.renderY) * tileSize
                    val fy = fBaseY - (if (isLarge) 10f else 0f)
                    entities.add(DrawableEntity(rp.followerInterp.renderY - 0.04f) {
                        drawShadowAt(rp.followerInterp.renderX * tileSize, fBaseY, if (isLarge) 1.15f else 0.90f, 0.28f)
                        batch.draw(rfFrame, fx, fy, fw, fh)
                    })
                }
            }
            val phase = rp.stepInterp.spritePhase()
            val frame = game.avatars.getFrame(rp.avatar, rp.facing, phase, rp.running && rp.stepInterp.active, rp.surfing, rp.biking, rp.stepInterp.jumping)
            val sx = rp.stepInterp.renderX * tileSize
            val baseY = (mapH - 1 - rp.stepInterp.renderY) * tileSize
            val surfBob = if (rp.surfing) sin(tileAnimTime * 4.2f) * 2.5f else 0f
            val jumpLift = rp.stepInterp.jumpArcPixels(24f)
            val sy = baseY + jumpLift + surfBob
            entities.add(DrawableEntity(rp.stepInterp.renderY) {
                if (!rp.surfing) drawShadowAt(sx, baseY, 0.90f, if (rp.stepInterp.jumping) 0.55f else 0.30f)
                if (rp.surfing) {
                    game.fieldFx.getSurfBlob(rp.facing)?.let { blob ->
                        val bw = blob.regionWidth * mapScale
                        val bh = blob.regionHeight * mapScale
                        batch.draw(blob, sx - (bw - tileSize) / 2f, baseY + surfBob - 6f, bw, bh)
                    }
                }
                if (frame != null) {
                    val w = frame.regionWidth * mapScale
                    val h = frame.regionHeight * mapScale
                    batch.draw(frame, sx - (w - tileSize) / 2f, sy, w, h)
                }
                if (rp.inBattle) {
                    UiTheme.icon("pokeball")?.let { ballTex ->
                        val bob = sin(tileAnimTime * 5.5f) * 3f
                        batch.color = Color.WHITE
                        batch.draw(ballTex, sx + tileSize / 2f - 10f, sy + 28f * mapScale + 22f + bob, 20f, 20f)
                    }
                }
            })
            if (game.state.showNames) {
                nameplates.add(PendingNameplate(rp.username, sx + tileSize / 2f, sy + 28f * mapScale + 8f, UiTheme.blue))
            }
        }

        if (game.state.showFollower && followerVisible && game.state.party.isNotEmpty() && game.state.selfChar != null && !game.state.surfing) {
            val lead = game.state.party.getOrNull(game.state.followerSlotIndex) ?: game.state.party.first()
            val fStep = if (followerStepInterp.active) followerStepInterp.stepParity else ((tileAnimTime * 1.4f).toInt() and 1)
            val fFrame = game.loadFollowerFrame(lead.speciesId, lead.isShiny, followerFacing, fStep)
            if (fFrame != null) {
                val isLarge = fFrame.regionWidth >= 48
                val fScale = if (isLarge) mapScale * 0.68f else mapScale
                val fw = fFrame.regionWidth * fScale
                val fh = fFrame.regionHeight * fScale
                val fx = followerStepInterp.renderX * tileSize - (fw - tileSize) / 2f
                val fBaseY = (mapH - 1 - followerStepInterp.renderY) * tileSize
                val fy = fBaseY - (if (isLarge) 10f else 0f)
                entities.add(DrawableEntity(followerStepInterp.renderY - 0.04f) {
                    drawShadowAt(followerStepInterp.renderX * tileSize, fBaseY, if (isLarge) 1.15f else 0.90f, 0.28f)
                    batch.draw(fFrame, fx, fy, fw, fh)
                })
            }
        }

        game.state.selfChar?.let { self ->
            val sx = playerStep.renderX * tileSize
            val baseY = (mapH - 1 - playerStep.renderY) * tileSize
            val surfBob = if (game.state.surfing) sin(tileAnimTime * 4.2f) * 2.5f else 0f
            val jumpLift = playerStep.jumpArcPixels(24f)
            val flyLift = if (fieldSequenceKind == "fly_out" && fieldSequenceTimer > 0.25f) {
                ((fieldSequenceTimer - 0.25f) / 0.33f).coerceIn(0f, 1f) * 180f
            } else 0f
            val sy = baseY + jumpLift + surfBob + flyLift

            val frame = when (fieldSequenceKind) {
                "fishing_bite", "fishing_miss" -> {
                    val stage = if (fieldSequenceTimer < 0.28f) {
                        ((fieldSequenceTimer / 0.28f) * 3f).toInt().coerceIn(0, 3)
                    } else if (fieldSequenceKind == "fishing_bite" && fieldSequenceTimer >= 1.15f) {
                        if (((tileAnimTime * 12f).toInt() and 1) == 0) 2 else 3
                    } else 3
                    game.avatars.getFishingFrame(game.state.selfAvatar, self.facing, stage)
                }
                "hm_move" -> game.avatars.getFieldMoveFrame(game.state.selfAvatar, ((fieldSequenceTimer * 8f).toInt() % 5))
                else -> {
                    val phase = playerStep.spritePhase()
                    val runNow = playerStep.active && playerStep.running
                    game.avatars.getFrame(game.state.selfAvatar, self.facing, phase, runNow, game.state.surfing, game.state.biking, playerStep.jumping)
                }
            }

            entities.add(DrawableEntity(playerStep.renderY) {
                if (!game.state.surfing) {
                    drawShadowAt(sx, baseY, 0.92f, if (playerStep.jumping || flyLift > 1f) 0.55f else 0.30f)
                }
                if (game.state.surfing) {
                    game.fieldFx.getSurfBlob(self.facing)?.let { blob ->
                        val bw = blob.regionWidth * mapScale
                        val bh = blob.regionHeight * mapScale
                        batch.draw(blob, sx - (bw - tileSize) / 2f, baseY + surfBob - 6f, bw, bh)
                    }
                }
                if (frame != null) {
                    val w = frame.regionWidth * mapScale
                    val h = frame.regionHeight * mapScale
                    batch.draw(frame, sx - (w - tileSize) / 2f, sy, w, h)
                }
            })
            if (fieldSequenceKind != "ferry_sail" && game.state.showNames && game.state.showOwnName) {
                nameplates.add(PendingNameplate(self.username, sx + tileSize / 2f, sy + 28f * mapScale + 8f, UiTheme.accentHover))
            }
        }

        // Tall grass rustle & HM cut/heal/exclamation/bird overlays sorted above entities
        groundEffects.forEach { fx ->
            if (fx.kind !in setOf("sand", "bike_sand", "ripple", "dust")) {
                val p = (fx.age / fx.duration).coerceIn(0f, 1f)
                entities.add(DrawableEntity(fx.tileY + 0.6f) {
                    val bx = fx.tileX * tileSize
                    val by = (mapH - 1 - fx.tileY) * tileSize
                    when (fx.kind) {
                        "tall_grass" -> {
                            val reg = game.fieldFx.getFrame("short_grass", if (p < 0.5f) 0 else 1)
                            if (reg != null) {
                                val rw = reg.regionWidth * mapScale
                                val rh = reg.regionHeight * mapScale
                                batch.draw(reg, bx + (tileSize - rw) / 2f, by, rw, rh)
                            }
                        }
                        "exclamation" -> {
                            val reg = game.fieldFx.getFrame("exclamation", 0)
                            if (reg != null) {
                                val pop = sin((p.coerceAtMost(0.35f) / 0.35f) * PI.toFloat()) * 10f
                                val rw = reg.regionWidth * mapScale
                                val rh = reg.regionHeight * mapScale
                                batch.draw(reg, bx + (tileSize - rw) / 2f, by + tileSize + 28f + pop, rw, rh)
                            }
                        }
                        "cut", "rock_smash" -> {
                            val reg = game.fieldFx.getFrame("cut_grass", 0)
                            if (reg != null) {
                                val rw = reg.regionWidth * mapScale
                                val rh = reg.regionHeight * mapScale
                                val spread = p * 26f
                                batch.color = Color(1f, if (fx.kind == "rock_smash") 0.78f else 1f, if (fx.kind == "rock_smash") 0.5f else 1f, 1f - p)
                                for (k in 0 until 4) {
                                    val dx = if (k % 2 == 0) -spread else spread
                                    val dy = if (k < 2) spread else -spread * 0.6f
                                    batch.draw(reg, bx + tileSize / 2f - rw / 2f + dx, by + tileSize / 2f - rh / 2f + dy, rw, rh)
                                }
                                batch.color = Color.WHITE
                            }
                        }
                        "heal_ball" -> {
                            val reg = game.fieldFx.getFrame("pokeball_glow", 0)
                            if (reg != null) {
                                val rw = reg.regionWidth * mapScale
                                val rh = reg.regionHeight * mapScale
                                val pulse = 0.45f + 0.55f * abs(sin(fx.age * 10f))
                                batch.color = Color(1f, 0.95f, 0.4f, pulse)
                                val count = game.state.party.size.coerceIn(1, 6)
                                for (i in 0 until count) {
                                    val col = i % 3
                                    val row = i / 3
                                    batch.draw(reg, bx - 12f + col * 18f, by + 26f + row * 16f, rw, rh)
                                }
                                batch.color = Color.WHITE
                            }
                        }
                        "bird" -> {
                            val reg = game.fieldFx.getFrame("bird", 0)
                            if (reg != null) {
                                val rw = reg.regionWidth * mapScale
                                val rh = reg.regionHeight * mapScale
                                val lift = if (p < 0.4f) (1f - p / 0.4f) * 160f else ((p - 0.4f) / 0.6f) * 220f
                                batch.draw(reg, bx + (tileSize - rw) / 2f, by + 16f + lift, rw, rh)
                            }
                        }
                    }
                })
            }
        }

        entities.sortBy { it.sortY }
        entities.forEach { it.draw() }

        // Capa superior (techos, copas de árboles) para mapa actual y adyacentes
        if (vis != null) {
            if (!vis.meta.isInterior) {
                vis.meta.connections.forEach { conn ->
                    val adj = game.maps.getVisuals(conn.map) ?: return@forEach
                    val aw = adj.meta.width * tileSize
                    val ah = adj.meta.height * tileSize
                    val (ax, ay) = when (conn.direction) {
                        "up" -> (conn.offset * tileSize) to worldPxH
                        "down" -> (conn.offset * tileSize) to -ah
                        "left" -> -aw to (worldPxH - ah - conn.offset * tileSize)
                        "right" -> worldPxW to (worldPxH - ah - conn.offset * tileSize)
                        else -> return@forEach
                    }
                    batch.draw(adj.overhead, ax, ay, aw, ah)
                }
            }
            batch.draw(vis.overhead, 0f, 0f, worldPxW, worldPxH)
        }

        // Dedicated top pass for nameplates with translucent dark backing pills (never obscured by sprites/followers)
        nameplates.forEach { np ->
            drawNameplate(np.text, np.cx, np.y, np.color)
        }

        batch.end()

        // Subtle ambient Day / Dusk / Night overlay on exterior Hoenn maps (fills full extended viewport)
        if (vis != null && !vis.meta.isInterior && game.state.dayPhase != "day") {
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudStage.camera.combined
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            shapeRenderer.color = if (game.state.dayPhase == "night") {
                Color(0.04f, 0.08f, 0.20f, 0.28f)
            } else {
                Color(0.32f, 0.14f, 0.06f, 0.14f)
            }
            shapeRenderer.rect(0f, 0f, hudStage.viewport.worldWidth, hudStage.viewport.worldHeight)
            shapeRenderer.end()
        }
    }

    private fun drawNameplate(text: String, cx: Float, y: Float, color: Color) {
        glyphLayout.setText(worldFont, text)
        val padX = 7f
        val padY = 4f
        val boxW = glyphLayout.width + padX * 2f
        val boxH = glyphLayout.height + padY * 2f
        val x = cx - glyphLayout.width / 2f
        game.batch.color = Color(0.04f, 0.06f, 0.10f, 0.72f)
        game.batch.draw(pixelTex, x - padX, y - glyphLayout.height - padY, boxW, boxH)
        game.batch.color = Color.WHITE
        worldFont.color = color
        worldFont.draw(game.batch, text, x, y)
    }

    private fun showFerryModal(prompt: Pokemno.FerryPrompt) {
        if (prompt.npcId.isNotBlank()) {
            talkingNpcId = prompt.npcId
            talkingNpcFacing = oppositeFacingString(game.state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
        }
        val promptTxt = if (prompt.vessel == "submarine") {
            "¡Ahoy! El submarino está listo para sumergirse rumbo a ${prompt.destName}. ¿Embarcamos ahora?"
        } else {
            "¡Ahoy, marinero! ¡Viento en popa hacia ${prompt.destName}! ¿Listo para zarpar?"
        }
        val bubble = ComicSpeechBubble(
            game = game,
            speaker = prompt.captainName.ifBlank { "Sr. Arenque" },
            fullText = promptTxt,
            speakerScreenProvider = { projectSpeakerToHud(prompt.npcId) },
            choices = listOf(
                "Zarpar hacia ${prompt.destName}" to {
                    closeModal()
                    talkingNpcId = ""
                    talkingNpcFacing = ""
                    sailingVessel = prompt.vessel.ifBlank { "boat" }
                    sailingDestName = prompt.destName.ifBlank { prompt.destMapId }
                    game.audio.playSfx("sail")
                    game.audio.playMusicById("MUS_SAILING")
                    startSequence("ferry_sail", 1.85f) {
                        warpFadeAlpha = 1.0f
                        game.ws.sendConfirmFerry(prompt.npcId)
                    }
                },
                "Ahora no" to {
                    talkingNpcId = ""
                    talkingNpcFacing = ""
                    closeModal()
                },
            ),
            onFinished = {
                talkingNpcId = ""
                talkingNpcFacing = ""
                closeModal()
            },
        )
        showModal("ferry", bubble)
        activeComicBubble = bubble
    }

    private fun drainEvents() {
        while (true) {
            val ev = game.state.pendingEvents.poll() ?: break
            when (ev) {
                is GameEvent.MoveAckReceived -> {
                    refreshHud()
                    val ack = ev.ack
                    if (ack.warped) {
                        game.audio.playSfx("door")
                        game.audio.playMusicForMap(ack.mapId, game.maps, ack.musicId)
                        warpFadeAlpha = 0.95f
                        groundEffects.clear()
                        playerStep.snapTo(ack.x, ack.y)
                        prevAckX = ack.x
                        prevAckY = ack.y
                        snapFollowerBehind(ack.x, ack.y, ack.facing)
                        showToast(game.state.mapName, 2.2f)
                    } else if (ack.mapChanged) {
                        game.audio.playMusicForMap(ack.mapId, game.maps, ack.musicId)
                        groundEffects.clear()
                        playerStep.snapTo(ack.x, ack.y)
                        prevAckX = ack.x
                        prevAckY = ack.y
                        snapFollowerBehind(ack.x, ack.y, ack.facing)
                        showToast(game.state.mapName, 2.2f)
                    } else if (!ack.accepted && ack.groundFx == "bump") {
                        playerStep.startBump(ack.x, ack.y)
                        stepCooldown = MovementTimings.BUMP_SEC
                        game.audio.playSfx("bump", 0.85f)
                    } else if (ack.accepted) {
                        val movedDist = abs(ack.x - prevAckX) + abs(ack.y - prevAckY)
                        if (movedDist > 2) {
                            playerStep.snapTo(ack.x, ack.y)
                            snapFollowerBehind(ack.x, ack.y, ack.facing)
                        } else if (movedDist > 0) {
                            // Linear GBA step for player + follower
                            playerStep.startStep(ack.x, ack.y, ack.running, ack.surfing, ack.biking, ack.jumped)
                            if (ack.x != followerLastPlayerX || ack.y != followerLastPlayerY) {
                                val stepDx = ack.x - followerLastPlayerX
                                val stepDy = ack.y - followerLastPlayerY
                                followerX = followerLastPlayerX
                                followerY = followerLastPlayerY
                                followerFacing = when {
                                    stepDx > 0 -> Pokemno.Direction.DIRECTION_RIGHT
                                    stepDx < 0 -> Pokemno.Direction.DIRECTION_LEFT
                                    stepDy > 0 -> Pokemno.Direction.DIRECTION_DOWN
                                    stepDy < 0 -> Pokemno.Direction.DIRECTION_UP
                                    else -> ack.facing
                                }
                                followerStepInterp.startStep(followerX, followerY, ack.running, false, ack.biking, false)
                                followerVisible = true
                                followerLastPlayerX = ack.x
                                followerLastPlayerY = ack.y
                            }
                            if (ack.jumped) {
                                game.audio.playSfx(if (ack.surfing) "surf" else "jump")
                                groundEffects.add(ActiveGroundFx("dust", ack.x.toFloat(), ack.y.toFloat(), duration = 0.36f))
                            }
                            when (ack.groundFx) {
                                "tall_grass" -> {
                                    groundEffects.add(ActiveGroundFx("tall_grass", ack.x.toFloat(), ack.y.toFloat(), duration = 0.38f))
                                    game.audio.playSfx("grass", 0.65f)
                                }
                                "sand" -> groundEffects.add(ActiveGroundFx("sand", prevAckX.toFloat(), prevAckY.toFloat(), ack.facing, duration = 1.25f))
                                "bike_sand" -> groundEffects.add(ActiveGroundFx("bike_sand", prevAckX.toFloat(), prevAckY.toFloat(), ack.facing, duration = 1.40f))
                                "ripple" -> groundEffects.add(ActiveGroundFx("ripple", ack.x.toFloat(), ack.y.toFloat(), duration = 0.45f))
                            }
                        }
                        prevAckX = ack.x
                        prevAckY = ack.y
                        game.audio.playMusicForMap(ack.mapId, game.maps, ack.musicId)
                    }
                }
                is GameEvent.StarterOptionsReceived -> showStarterModal(ev.choices)
                is GameEvent.StarterChosen -> {
                    closeModal()
                    refreshHud()
                    showToast("${ev.mon.name} se unió a tu equipo. Sal al norte hacia Ruta 101.")
                }
                is GameEvent.BattleUpdated -> {
                    if (isSequenceRunning()) return
                    val st = ev.state
                    when (st.introFx) {
                        "fishing" -> {
                            startSequence("fishing_bite", 1.65f, st.introX, st.introY) {
                                startBattleWipe()
                            }
                        }
                        "trainer" -> {
                            groundEffects.add(ActiveGroundFx("exclamation", st.introX.toFloat(), st.introY.toFloat(), duration = 0.72f))
                            game.audio.playSfx("exclamation")
                            showToast("¡${st.trainerName} te vio!", 0.9f)
                            startSequence("trainer_spot", 0.72f, st.introX, st.introY) {
                                startBattleWipe()
                            }
                        }
                        "wild" -> startBattleWipe()
                        else -> {
                            game.showBattleScreen()
                            return
                        }
                    }
                    return
                }
                is GameEvent.DialogReceived -> {
                    when (ev.fxKind) {
                        "heal_center" -> {
                            game.audio.playSfx("heal")
                            if (ev.npcId.isNotBlank()) {
                                talkingNpcId = ev.npcId
                                talkingNpcFacing = "up" // Nurse turns toward healing machine
                            }
                            groundEffects.add(ActiveGroundFx("heal_ball", ev.fxX.toFloat(), ev.fxY.toFloat(), duration = 1.35f))
                            showToast("Curando a tus Pokémon...", 1.3f)
                            startSequence("heal_center", 1.35f, ev.fxX, ev.fxY) {
                                showDialogModal(ev.speaker, ev.text, ev.npcId)
                            }
                        }
                        "hm_cut", "hm_rock_smash", "hm_strength" -> {
                            game.audio.playSfx("cut")
                            val fxName = if (ev.fxKind == "hm_rock_smash") "rock_smash" else "cut"
                            groundEffects.add(ActiveGroundFx(fxName, ev.fxX.toFloat(), ev.fxY.toFloat(), duration = 0.55f))
                            startSequence("hm_move", 0.55f, ev.fxX, ev.fxY) {
                                showDialogModal(ev.speaker, ev.text, ev.npcId)
                            }
                        }
                        "fish_fail" -> {
                            startSequence("fishing_miss", 1.25f, ev.fxX, ev.fxY) {
                                showDialogModal(ev.speaker, ev.text, ev.npcId)
                            }
                        }
                        "item_found" -> {
                            game.audio.playSfx("caught", 0.75f)
                            showDialogModal(ev.speaker, ev.text, ev.npcId)
                        }
                        else -> {
                            if (ev.speaker.contains("Enfermera", ignoreCase = true) || ev.speaker.contains("Centro", ignoreCase = true)) {
                                game.audio.playSfx("heal")
                            }
                            showDialogModal(ev.speaker, ev.text, ev.npcId)
                        }
                    }
                }
                is GameEvent.InventoryUpdated -> {
                    refreshHud()
                    if (activeModalKind == "party") {
                        closeModal()
                        togglePartyModal()
                    } else if (activeModalKind == "bag") {
                        closeModal()
                        toggleBagModal()
                    }
                }
                is GameEvent.ShopOpened -> {
                    showModal("shop", SocialModals.buildShopModal(
                        game, ev.shop,
                        onBuy = { id, qty -> game.ws.sendBuyItem(id, qty) },
                        onSell = { id, qty -> game.ws.sendSellItem(id, qty) },
                        onClose = { closeModal() },
                    ))
                }
                is GameEvent.PcUpdated -> {
                    refreshPartyStrip()
                    showModal("pc", SocialModals.buildPcModal(
                        game, ev.pc,
                        onDeposit = { id -> game.ws.sendDepositPokemon(id) },
                        onWithdraw = { id -> game.ws.sendWithdrawPokemon(id) },
                        onRelease = { id -> game.ws.sendReleasePokemon(id) },
                        onSummary = { mon ->
                            showModal("summary", GameModals.buildPokemonSummaryModal(
                                game, mon,
                                onRename = { nick -> game.ws.sendRenamePokemon(mon.id, nick) },
                                onClose = { closeModal() },
                            ))
                        },
                        tooltips = tooltips,
                        onClose = { closeModal() },
                    ))
                }
                is GameEvent.PokedexUpdated -> {
                    showModal("dex", SocialModals.buildPokedexModal(game, ev.dex, tooltips) { closeModal() })
                }
                is GameEvent.ProfileUpdated -> {
                    showModal("profile", SocialModals.buildProfileModal(game, ev.profile) { closeModal() })
                }
                is GameEvent.ChatAdded -> refreshChatLines()
                is GameEvent.FeedAdded -> {
                    refreshChatLines()
                    showToast(ev.feed.message, 3.8f)
                }
                is GameEvent.PvpChallengeReceived -> {
                    if (game.state.autoDeclinePvp) {
                        game.ws.sendRespondPvp(ev.challenge.challengeId, false)
                        showToast("Duelo PvP de ${ev.challenge.fromUsername} auto-rechazado.", 2.4f)
                    } else {
                        showModal("pvp", SocialModals.buildPvpChallengeModal(
                            game.skin, ev.challenge,
                            onAccept = { game.ws.sendRespondPvp(ev.challenge.challengeId, true); closeModal() },
                            onDecline = { game.ws.sendRespondPvp(ev.challenge.challengeId, false); closeModal() },
                        ))
                    }
                }
                is GameEvent.MoveLearnPrompted -> {
                    showModal("movelearn", SocialModals.buildMoveLearnModal(game, ev.prompt) { slot ->
                        game.ws.sendLearnMoveChoice(ev.prompt.pokemonId, ev.prompt.moveId, slot)
                        closeModal()
                    })
                }
                is GameEvent.TradeInviteReceived -> {
                    if (game.state.autoDeclineTrade) {
                        game.ws.sendTradeRespond(ev.invite.tradeId, false)
                        showToast("Intercambio de ${ev.invite.fromUsername} auto-rechazado.", 2.4f)
                    } else {
                        showModal("trade_inv", SocialModals.buildTradeInviteModal(
                            game.skin, ev.invite,
                            onAccept = { game.ws.sendTradeRespond(ev.invite.tradeId, true); closeModal() },
                            onDecline = { game.ws.sendTradeRespond(ev.invite.tradeId, false); closeModal() },
                        ))
                    }
                }
                is GameEvent.TradeStateUpdated -> {
                    when (ev.trade.status) {
                        "completed" -> {
                            closeModal()
                            showToast("¡Intercambio completado con ${ev.trade.partnerUsername}!", 4f)
                        }
                        "cancelled" -> {
                            closeModal()
                            showToast("Intercambio cancelado.", 3f)
                        }
                        else -> showModal("trade", SocialModals.buildTradeModal(
                            game, ev.trade,
                            onSelectMon = { monId -> game.ws.sendTradeSelectMon(ev.trade.tradeId, monId) },
                            onConfirm = { game.ws.sendTradeConfirm(ev.trade.tradeId) },
                            onCancel = { game.ws.sendTradeCancel(ev.trade.tradeId) },
                        ))
                    }
                }
                is GameEvent.FerryPromptReceived -> showFerryModal(ev.prompt)
                is GameEvent.ErrorReceived -> showToast(ev.message, 4.5f)
                is GameEvent.ConnectionChanged -> {
                    if (!ev.connected) showToast("Desconectado: ${ev.detail} (reconectando...)", 5f)
                    else showToast("Reconectado al servidor.", 2.5f)
                }
                else -> Unit
            }
        }
    }

    override fun resize(width: Int, height: Int) {
        worldViewport.update(width, height, true)
        hudStage.viewport.update(width, height, true)
    }

    override fun dispose() {
        pixelTex.dispose()
        shapeRenderer.dispose()
        hudStage.dispose()
    }

    private fun snapFollowerBehind(px: Int, py: Int, facing: Pokemno.Direction) {
        // Park follower cleanly on player's tile (hidden until first step) so it NEVER spawns inside sofas/walls/water
        followerLastPlayerX = px
        followerLastPlayerY = py
        followerX = px
        followerY = py
        followerVisible = false
        followerStepInterp.snapTo(px, py)
        followerFacing = facing
    }

    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }
}
