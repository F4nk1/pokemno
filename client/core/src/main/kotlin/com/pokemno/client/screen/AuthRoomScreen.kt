package com.pokemno.client.screen

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.ScreenAdapter
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.ui.TextField
import com.badlogic.gdx.scenes.scene2d.utils.ChangeListener
import com.badlogic.gdx.utils.viewport.FitViewport
import com.pokemno.client.PokemnoGame
import com.pokemno.client.net.RoomRulesInput
import com.pokemno.client.state.GameEvent
import com.pokemno.client.state.RoomInfo
import com.pokemno.client.ui.UiTheme

class AuthRoomScreen(private val game: PokemnoGame) : ScreenAdapter() {
    private val stage = Stage(FitViewport(1280f, 720f), game.batch)
    private val shapeRenderer = ShapeRenderer()
    private val root = Table()

    private val serverField = TextField(game.state.serverUrl, game.skin)
    private val userField = TextField("", game.skin).apply { messageText = "Usuario (3-24 caracteres)" }
    private val passField = TextField("", game.skin).apply {
        messageText = "Contraseña (mínimo 6 caracteres)"
        isPasswordMode = true
        setPasswordCharacter('*')
    }

    private val roomNameField = TextField("Hoenn Randomlocke", game.skin)
    private val roomSeedField = TextField("", game.skin).apply { messageText = "Semilla (opcional)" }
    private val joinCodeField = TextField("", game.skin).apply { messageText = "Código sala" }

    private var ruleRandomize = true
    private var rulePermadeath = false
    private var ruleLevelCap = true
    private var ruleMega = true
    private var ruleMaxGen = 9

    private val statusLabel = Label("Listo para conectar.", game.skin, "muted")
    private val sessionLabel = Label("Sin sesión activa", game.skin, "tiny")
    private val roomsListTable = Table().apply { top().left() }

    private var rooms: List<RoomInfo> = emptyList()
    private var animTime = 0f

    private val controller = AuthRoomController(
        game = game,
        onStatus = ::setStatus,
        onSession = { sessionLabel.setText("Conectado como ${it.username}") },
        onRoomsLoaded = { list -> rooms = list; renderRoomsList() },
        onConnectDone = {},
    )

    init {
        Gdx.input.inputProcessor = stage
        root.setFillParent(true)
        root.pad(28f, 44f, 22f, 44f)
        stage.addActor(root)
        buildLayout()

        if (game.state.session != null) {
            sessionLabel.setText("Conectado como ${game.state.session!!.username}")
            controller.refreshRooms(serverField.text.trim())
        } else if (game.autoLaunch != null && !game.autoLaunchConsumed) {
            game.autoLaunchConsumed = true
            userField.text = game.autoLaunch.username
            roomNameField.text = game.autoLaunch.roomName
            roomSeedField.text = game.autoLaunch.seed
            controller.startAutoLaunch(game.autoLaunch)
        }
    }

    private fun buildLayout() {
        val header = Table().apply { left() }
        val brandRow = Table()
        UiTheme.iconImage("pokeball", UiTheme.accentHover)?.let { brandRow.add(it).size(28f).padRight(10f) }
        brandRow.add(Label("POKEMNO", game.skin, "title"))
        header.add(brandRow).left().row()
        header.add(Label("Hoenn  ·  Gen 1–9  ·  Megaevolución  ·  Randomlocke & Canónico", game.skin, "muted")).left().padTop(2f)

        val content = Table()
        val authCard = buildAuthCard()
        val roomsCard = buildRoomsCard()

        content.add(authCard).width(380f).top().fillY().padRight(20f)
        content.add(roomsCard).expand().fill().top()

        val statusBar = Table().apply {
            pad(6f, 2f, 0f, 2f)
            add(statusLabel).expandX().fillX().left()
            add(Label("Villa Raíz  ·  Petalia  ·  Azuliza  ·  Portual  ·  Malvalona  ·  Seguidores", game.skin, "tiny")).right()
        }

        root.add(header).expandX().fillX().padBottom(18f).row()
        root.add(content).expand().fill().padBottom(10f).row()
        root.add(statusBar).expandX().fillX()
        renderRoomsList()
    }

    private fun buildAuthCard(): Table {
        val authCard = Table().apply {
            background = game.skin.getDrawable("slate-window")
            top().left()
        }
        val authHead = Table().apply {
            background = game.skin.getDrawable("steel-header")
            pad(9f, 16f, 9f, 12f)
        }
        UiTheme.iconImage("avatar", Color.WHITE)?.let { authHead.add(it).size(17f).padRight(8f) }
        authHead.add(Label("Entrenador", game.skin, "medium").apply { color = Color.WHITE }).expandX().left()
        val healthBtn = UiTheme.transparentIconButton(game.skin, "refresh", Color.WHITE)
        healthBtn.addListener(click { controller.checkHealth(serverField.text.trim()) })
        authHead.add(healthBtn).size(26f)
        authCard.add(authHead).expandX().fillX().row()

        val authBody = Table().apply {
            pad(18f, 20f, 18f, 20f)
            top().left()
            defaults().left().fillX().padBottom(8f)
        }
        authBody.add(Label("SERVIDOR", game.skin, "tiny")).padBottom(2f).row()
        authBody.add(serverField).height(38f).padBottom(10f).row()
        authBody.add(Label("USUARIO", game.skin, "tiny")).padBottom(2f).row()
        authBody.add(userField).height(38f).padBottom(10f).row()
        authBody.add(Label("CONTRASEÑA", game.skin, "tiny")).padBottom(2f).row()
        authBody.add(passField).height(38f).padBottom(16f).row()

        val authBtns = Table()
        val loginBtn = TextButton("Entrar", game.skin, "primary")
        val registerBtn = TextButton("Crear cuenta", game.skin, "ghost")
        loginBtn.addListener(click { controller.submitAuth(serverField.text.trim(), userField.text.trim(), passField.text, false) })
        registerBtn.addListener(click { controller.submitAuth(serverField.text.trim(), userField.text.trim(), passField.text, true) })
        authBtns.add(loginBtn).expandX().fillX().height(40f).padRight(8f)
        authBtns.add(registerBtn).expandX().fillX().height(40f)
        authBody.add(authBtns).padBottom(12f).row()

        authBody.add(Table().apply { background = game.skin.getDrawable("divider") }).height(1f).padBottom(8f).row()
        authBody.add(sessionLabel).left()
        authCard.add(authBody).expand().fill()
        return authCard
    }

    private fun buildRoomsCard(): Table {
        val roomsCard = Table().apply {
            background = game.skin.getDrawable("slate-window")
            defaults().left().fillX()
        }
        val roomsHead = Table().apply {
            background = game.skin.getDrawable("steel-header")
            pad(8f, 16f, 8f, 12f)
        }
        UiTheme.iconImage("users", Color.WHITE)?.let { roomsHead.add(it).size(17f).padRight(8f) }
        roomsHead.add(Label("Salas Multijugador", game.skin, "medium").apply { color = Color.WHITE }).expandX().left()
        roomsHead.add(joinCodeField).width(116f).height(28f).padRight(6f)
        val joinCodeBtn = TextButton("Código", game.skin, "accent")
        joinCodeBtn.addListener(click { controller.joinRoomByCode(serverField.text.trim(), joinCodeField.text.trim()) })
        roomsHead.add(joinCodeBtn).width(74f).height(28f).padRight(8f)
        val refreshBtn = UiTheme.transparentIconButton(game.skin, "refresh", Color.WHITE)
        refreshBtn.addListener(click { controller.refreshRooms(serverField.text.trim()) })
        roomsHead.add(refreshBtn).size(26f)
        roomsCard.add(roomsHead).expandX().fillX().row()

        val roomsBody = Table().apply {
            pad(16f, 18f, 16f, 18f)
            defaults().left().fillX()
        }
        val createRow = Table()
        createRow.add(roomNameField).expandX().fillX().height(36f).padRight(8f)
        createRow.add(roomSeedField).width(155f).height(36f).padRight(8f)
        val createBtn = TextButton("Crear", game.skin, "primary")
        createBtn.addListener(click {
            controller.createRoom(serverField.text.trim(), roomNameField.text.trim(), roomSeedField.text.trim(), currentRules())
        })
        createRow.add(createBtn).width(88f).height(36f)
        roomsBody.add(createRow).padBottom(8f).row()

        val rulesRow = Table().apply { left() }
        fun makeRuleToggle(label: () -> String, active: () -> Boolean, onToggle: () -> Unit): TextButton {
            lateinit var btn: TextButton
            btn = TextButton(label(), game.skin, if (active()) "primary" else "ghost")
            btn.addListener(click {
                onToggle()
                btn.setText(label())
                btn.style = game.skin.get(if (active()) "primary" else "ghost", TextButton.TextButtonStyle::class.java)
            })
            return btn
        }
        rulesRow.add(makeRuleToggle({ if (ruleRandomize) "Randomlocke" else "Hoenn Clásico" }, { ruleRandomize }) { ruleRandomize = !ruleRandomize }).height(26f).padRight(6f)
        rulesRow.add(makeRuleToggle({ if (rulePermadeath) "Muerte Perm: ON" else "Muerte Perm: OFF" }, { rulePermadeath }) { rulePermadeath = !rulePermadeath }).height(26f).padRight(6f)
        rulesRow.add(makeRuleToggle({ if (ruleLevelCap) "Tope Nv: ON" else "Tope Nv: OFF" }, { ruleLevelCap }) { ruleLevelCap = !ruleLevelCap }).height(26f).padRight(6f)
        rulesRow.add(makeRuleToggle({ if (ruleMega) "Mega: ON" else "Mega: OFF" }, { ruleMega }) { ruleMega = !ruleMega }).height(26f).padRight(6f)
        rulesRow.add(makeRuleToggle({ "Gen 1–$ruleMaxGen" }, { ruleMaxGen == 9 }) { ruleMaxGen = if (ruleMaxGen == 9) 3 else 9 }).height(26f)
        roomsBody.add(rulesRow).padBottom(12f).row()

        val scroll = ScrollPane(roomsListTable, game.skin).apply {
            setFadeScrollBars(false)
            setScrollingDisabled(true, false)
        }
        roomsBody.add(scroll).expand().fill().minHeight(240f).row()
        roomsCard.add(roomsBody).expand().fill()
        return roomsCard
    }

    private fun currentRules() = RoomRulesInput(
        maxGeneration = ruleMaxGen, megaEnabled = ruleMega, permadeath = rulePermadeath,
        levelCapByBadge = ruleLevelCap, firstEncounterOnly = ruleRandomize, dupesClause = ruleRandomize,
        shinyClause = true, uniqueStarters = ruleRandomize, randomizeStarters = ruleRandomize,
        randomizeWild = ruleRandomize, randomizeTrainers = ruleRandomize, randomizeItems = ruleRandomize,
    )

    private fun renderRoomsList() {
        roomsListTable.clear()
        if (rooms.isEmpty()) {
            val msg = if (game.state.session == null) "Inicia sesión para ver las salas abiertas." else "No hay salas activas. Crea una arriba."
            roomsListTable.add(Label(msg, game.skin, "muted")).pad(20f).left().row()
            return
        }
        rooms.forEach { room ->
            val card = Table().apply {
                background = game.skin.getDrawable("slate-slot")
                pad(12f, 16f, 12f, 14f)
            }
            val info = Table()
            val titleTxt = if (room.code.isNotBlank()) "${room.name}  [${room.code}]" else room.name
            info.add(Label(titleTxt, game.skin, "medium")).left().row()
            val details = buildString {
                append(if (room.randomizeWild) "Randomlocke" else "Hoenn Clásico")
                append("  ·  Semilla ${room.seed.ifBlank { "-" }}  ·  Gen 1–${room.maxGeneration}")
                if (room.megaEnabled) append("  ·  Mega")
                if (room.permadeath) append("  ·  Muerte Perm.")
                if (room.levelCapByBadge) append("  ·  Tope Nv.")
            }
            info.add(Label(details, game.skin, "tiny")).left().padTop(2f)

            val joinBtn = TextButton("Entrar", game.skin, "primary")
            joinBtn.addListener(click { controller.joinRoom(serverField.text.trim(), room) })
            card.add(info).expandX().fillX().left().padRight(12f)
            card.add(joinBtn).width(88f).height(34f).right()
            roomsListTable.add(card).expandX().fillX().padBottom(8f).row()
        }
    }

    private fun setStatus(text: String, isError: Boolean) {
        statusLabel.setText(text)
        statusLabel.color = if (isError) UiTheme.crimson else UiTheme.textMuted
    }

    override fun render(delta: Float) {
        animTime += delta
        drainEvents()
        if (game.screen !== this) return

        Gdx.gl.glClearColor(UiTheme.bgDeep.r, UiTheme.bgDeep.g, UiTheme.bgDeep.b, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)

        val mapVis = game.maps.getVisuals("MAP_LITTLEROOT_TOWN")
        if (mapVis != null) {
            val scale = 4.2f
            val mw = mapVis.ground.width * scale
            val mh = mapVis.ground.height * scale
            val driftX = kotlin.math.sin(animTime * 0.08f) * 40f
            val ox = (1280f - mw) / 2f + driftX
            val oy = (720f - mh) / 2f
            game.batch.projectionMatrix = stage.camera.combined
            game.batch.begin()
            game.batch.color = Color(0.28f, 0.34f, 0.42f, 1f)
            game.batch.draw(mapVis.ground, ox, oy, mw, mh)
            game.batch.draw(mapVis.overhead, ox, oy, mw, mh)
            game.batch.color = Color.WHITE
            game.batch.end()

            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = stage.camera.combined
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            shapeRenderer.rect(
                0f, 0f, 1280f, 720f,
                Color(0.03f, 0.04f, 0.07f, 0.72f), Color(0.03f, 0.04f, 0.07f, 0.72f),
                Color(0.03f, 0.05f, 0.08f, 0.56f), Color(0.03f, 0.05f, 0.08f, 0.56f),
            )
            shapeRenderer.end()
        }

        stage.act(delta)
        stage.draw()
    }

    private fun drainEvents() {
        while (true) {
            val ev = game.state.pendingEvents.poll() ?: break
            when (ev) {
                is GameEvent.WelcomeReceived -> {
                    controller.connectingRoom = false
                    game.showWorldScreen()
                    return
                }
                is GameEvent.ConnectionChanged -> {
                    if (!ev.connected && controller.connectingRoom) {
                        controller.connectingRoom = false
                        setStatus("WebSocket falló: ${ev.detail}", true)
                    }
                }
                is GameEvent.ErrorReceived -> {
                    controller.connectingRoom = false
                    setStatus(ev.message, true)
                }
                else -> Unit
            }
        }
    }

    override fun resize(width: Int, height: Int) {
        stage.viewport.update(width, height, true)
    }

    override fun dispose() {
        shapeRenderer.dispose()
        stage.dispose()
    }

    private fun click(action: () -> Unit) = object : ChangeListener() {
        override fun changed(event: ChangeEvent?, actor: Actor?) = action()
    }
}
