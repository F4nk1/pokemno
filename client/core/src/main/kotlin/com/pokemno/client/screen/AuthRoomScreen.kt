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
import kotlin.random.Random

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

    // Reglas configurables al crear sala
    private var ruleRandomize = true
    private var rulePermadeath = false
    private var ruleLevelCap = true
    private var ruleMega = true
    private var ruleMaxGen = 9

    private val statusLabel = Label("Listo para conectar.", game.skin, "muted")
    private val sessionLabel = Label("Sin sesión activa", game.skin, "tiny")
    private val roomsListTable = Table().apply { top().left() }

    private var rooms: List<RoomInfo> = emptyList()
    private var connectingRoom = false
    private var animTime = 0f

    init {
        Gdx.input.inputProcessor = stage
        root.setFillParent(true)
        root.pad(28f, 44f, 22f, 44f)
        stage.addActor(root)
        buildLayout()

        if (game.state.session != null) {
            sessionLabel.setText("Conectado como ${game.state.session!!.username}")
            refreshRoomsAsync()
        } else if (game.autoLaunch != null && !game.autoLaunchConsumed) {
            game.autoLaunchConsumed = true
            startAutoLaunch(game.autoLaunch)
        }
    }

    private fun startAutoLaunch(cfg: com.pokemno.client.AutoLaunchConfig) {
        val url = game.defaultServerUrl
        userField.text = cfg.username
        roomNameField.text = cfg.roomName
        roomSeedField.text = cfg.seed
        connectingRoom = true
        setStatus("Auto-conectando como ${cfg.username}...", false)
        game.ioExecutor.submit {
            try {
                val session = try {
                    game.api.login(url, cfg.username, cfg.password)
                } catch (_: Exception) {
                    game.api.register(url, cfg.username, cfg.password)
                }
                val list = game.api.listRooms(url, session.accessToken)
                val target = list.firstOrNull { it.name.equals(cfg.roomName, ignoreCase = true) }
                    ?: game.api.createRoom(url, session.accessToken, cfg.roomName, cfg.seed)
                val joined = game.api.joinRoom(url, session.accessToken, target.id)
                Gdx.app.postRunnable {
                    game.state.session = session
                    sessionLabel.setText("Conectado como ${session.username}")
                    game.state.resetRoomState()
                    game.state.currentRoom = joined
                    game.ws.connect(url, session.accessToken, joined.id)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable {
                    connectingRoom = false
                    setStatus("Error en auto-inicio: ${e.message}", true)
                }
            }
        }
    }

    private fun buildLayout() {
        val header = Table().apply { left() }
        val brandRow = Table()
        UiTheme.iconImage("pokeball", UiTheme.accentHover)?.let {
            brandRow.add(it).size(28f).padRight(10f)
        }
        brandRow.add(Label("POKEMNO", game.skin, "title"))
        header.add(brandRow).left().row()
        header.add(Label("Hoenn  ·  Gen 1–9  ·  Megaevolución  ·  Randomlocke & Canónico", game.skin, "muted"))
            .left().padTop(2f)

        val content = Table()

        // Panel izquierdo: Acceso (estilo ventana pizarra con cabecera azul acero)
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
        healthBtn.addListener(click { checkHealthAsync() })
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
        authBtns.add(loginBtn).expandX().fillX().height(40f).padRight(8f)
        authBtns.add(registerBtn).expandX().fillX().height(40f)
        authBody.add(authBtns).padBottom(12f).row()

        authBody.add(Table().apply { background = game.skin.getDrawable("divider") }).height(1f).padBottom(8f).row()
        authBody.add(sessionLabel).left()
        authCard.add(authBody).expand().fill()

        // Panel derecho: Salas
        val roomsCard = Table().apply {
            background = game.skin.getDrawable("slate-window")
            defaults().left().fillX()
        }
        val roomsHead = Table().apply {
            background = game.skin.getDrawable("steel-header")
            pad(8f, 16f, 8f, 12f)
        }
        UiTheme.iconImage("users", Color.WHITE)?.let {
            roomsHead.add(it).size(17f).padRight(8f)
        }
        roomsHead.add(Label("Salas Multijugador", game.skin, "medium").apply { color = Color.WHITE }).expandX().left()
        roomsHead.add(joinCodeField).width(116f).height(28f).padRight(6f)
        val joinCodeBtn = TextButton("Código", game.skin, "accent")
        joinCodeBtn.addListener(click { joinRoomByCodeAsync() })
        roomsHead.add(joinCodeBtn).width(74f).height(28f).padRight(8f)
        val refreshBtn = UiTheme.transparentIconButton(game.skin, "refresh", Color.WHITE)
        refreshBtn.addListener(click { refreshRoomsAsync() })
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
        createRow.add(createBtn).width(88f).height(36f)
        roomsBody.add(createRow).padBottom(8f).row()

        // Barra compacta de reglas (RoomRules dinámicas)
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
        rulesRow.add(makeRuleToggle({ if (ruleRandomize) "Randomlocke" else "Hoenn Clásico" }, { ruleRandomize }) {
            ruleRandomize = !ruleRandomize
        }).height(26f).padRight(6f)
        rulesRow.add(makeRuleToggle({ if (rulePermadeath) "Muerte Perm: ON" else "Muerte Perm: OFF" }, { rulePermadeath }) {
            rulePermadeath = !rulePermadeath
        }).height(26f).padRight(6f)
        rulesRow.add(makeRuleToggle({ if (ruleLevelCap) "Tope Nv: ON" else "Tope Nv: OFF" }, { ruleLevelCap }) {
            ruleLevelCap = !ruleLevelCap
        }).height(26f).padRight(6f)
        rulesRow.add(makeRuleToggle({ if (ruleMega) "Mega: ON" else "Mega: OFF" }, { ruleMega }) {
            ruleMega = !ruleMega
        }).height(26f).padRight(6f)
        rulesRow.add(makeRuleToggle({ "Gen 1–$ruleMaxGen" }, { ruleMaxGen == 9 }) {
            ruleMaxGen = if (ruleMaxGen == 9) 3 else 9
        }).height(26f)
        roomsBody.add(rulesRow).padBottom(12f).row()

        val scroll = ScrollPane(roomsListTable, game.skin).apply {
            setFadeScrollBars(false)
            setScrollingDisabled(true, false)
        }
        roomsBody.add(scroll).expand().fill().minHeight(240f).row()
        roomsCard.add(roomsBody).expand().fill()

        content.add(authCard).width(380f).top().fillY().padRight(20f)
        content.add(roomsCard).expand().fill().top()

        val statusBar = Table().apply {
            pad(6f, 2f, 0f, 2f)
            add(statusLabel).expandX().fillX().left()
            add(Label("Villa Raíz  ·  Petalia  ·  Azuliza  ·  Portual  ·  Malvalona  ·  Seguidores", game.skin, "tiny"))
                .right()
        }

        root.add(header).expandX().fillX().padBottom(18f).row()
        root.add(content).expand().fill().padBottom(10f).row()
        root.add(statusBar).expandX().fillX()

        loginBtn.addListener(click { submitAuth(isRegister = false) })
        registerBtn.addListener(click { submitAuth(isRegister = true) })
        createBtn.addListener(click { createRoomAsync() })

        renderRoomsList()
    }

    private fun checkHealthAsync() {
        val url = serverField.text.trim()
        game.state.serverUrl = url
        setStatus("Comprobando servidor...", isError = false)
        game.ioExecutor.submit {
            val ok = game.api.checkHealth(url)
            Gdx.app.postRunnable {
                if (ok) {
                    setStatus("Servidor y base de datos PokeData en línea.", isError = false)
                } else {
                    setStatus("Sin respuesta en $url/health.", isError = true)
                }
            }
        }
    }

    private fun submitAuth(isRegister: Boolean) {
        val url = serverField.text.trim()
        val username = userField.text.trim()
        val password = passField.text
        game.state.serverUrl = url

        if (username.length < 3) {
            setStatus("El usuario debe tener entre 3 y 24 caracteres.", isError = true)
            return
        }
        if (password.length < 6) {
            setStatus("La contraseña debe tener al menos 6 caracteres.", isError = true)
            return
        }

        setStatus(if (isRegister) "Registrando entrenador..." else "Iniciando sesión...", isError = false)
        game.ioExecutor.submit {
            try {
                val session = if (isRegister) {
                    game.api.register(url, username, password)
                } else {
                    game.api.login(url, username, password)
                }
                val list = game.api.listRooms(url, session.accessToken)
                Gdx.app.postRunnable {
                    game.state.session = session
                    sessionLabel.setText("Conectado como ${session.username}")
                    rooms = list
                    renderRoomsList()
                    setStatus("Bienvenido, ${session.username}.", isError = false)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable {
                    setStatus("Error: ${e.message}", isError = true)
                }
            }
        }
    }

    private fun refreshRoomsAsync() {
        val session = game.state.session ?: return setStatus("Inicia sesión para consultar las salas.", true)
        val url = serverField.text.trim()
        game.state.serverUrl = url
        game.ioExecutor.submit {
            try {
                val list = game.api.listRooms(url, session.accessToken)
                Gdx.app.postRunnable {
                    rooms = list
                    renderRoomsList()
                    setStatus("${list.size} sala(s) disponible(s).", isError = false)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable { setStatus("Error al listar salas: ${e.message}", true) }
            }
        }
    }

    private fun createRoomAsync() {
        val session = game.state.session ?: return setStatus("Inicia sesión antes de crear una sala.", true)
        val name = roomNameField.text.trim()
        if (name.length < 2) return setStatus("Nombre de sala demasiado corto.", true)
        val seed = roomSeedField.text.trim().ifBlank { "HOENN-${Random.nextInt(10000, 99999)}" }
        val url = serverField.text.trim()
        game.state.serverUrl = url
        val rules = RoomRulesInput(
            maxGeneration = ruleMaxGen,
            megaEnabled = ruleMega,
            permadeath = rulePermadeath,
            levelCapByBadge = ruleLevelCap,
            firstEncounterOnly = ruleRandomize,
            dupesClause = ruleRandomize,
            shinyClause = true,
            uniqueStarters = ruleRandomize,
            randomizeStarters = ruleRandomize,
            randomizeWild = ruleRandomize,
            randomizeTrainers = ruleRandomize,
            randomizeItems = ruleRandomize,
        )
        setStatus("Creando sala...", false)
        game.ioExecutor.submit {
            try {
                val created = game.api.createRoom(url, session.accessToken, name, seed, rules = rules)
                val list = game.api.listRooms(url, session.accessToken)
                Gdx.app.postRunnable {
                    rooms = list
                    renderRoomsList()
                    setStatus("Sala '${created.name}' creada (código ${created.code}).", false)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable { setStatus("Error al crear sala: ${e.message}", true) }
            }
        }
    }

    private fun joinRoomByCodeAsync() {
        val session = game.state.session ?: return setStatus("Inicia sesión antes de unirte por código.", true)
        val code = joinCodeField.text.trim()
        if (code.length < 3) return setStatus("Introduce un código de sala válido.", true)
        if (connectingRoom) return
        connectingRoom = true
        val url = serverField.text.trim()
        game.state.serverUrl = url
        setStatus("Buscando sala $code...", false)
        game.ioExecutor.submit {
            try {
                val joined = game.api.joinRoomByCode(url, session.accessToken, code)
                Gdx.app.postRunnable {
                    game.state.resetRoomState()
                    game.state.currentRoom = joined
                    game.ws.connect(url, session.accessToken, joined.id)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable {
                    connectingRoom = false
                    setStatus("Error al unir por código: ${e.message}", true)
                }
            }
        }
    }

    private fun joinRoomAsync(room: RoomInfo) {
        val session = game.state.session ?: return
        if (connectingRoom) return
        connectingRoom = true
        val url = serverField.text.trim()
        game.state.serverUrl = url
        setStatus("Entrando en ${room.name}...", false)
        game.ioExecutor.submit {
            try {
                val joined = game.api.joinRoom(url, session.accessToken, room.id)
                Gdx.app.postRunnable {
                    game.state.resetRoomState()
                    game.state.currentRoom = joined
                    game.ws.connect(url, session.accessToken, joined.id)
                }
            } catch (e: Exception) {
                Gdx.app.postRunnable {
                    connectingRoom = false
                    setStatus("Error al entrar: ${e.message}", true)
                }
            }
        }
    }

    private fun renderRoomsList() {
        roomsListTable.clear()
        if (rooms.isEmpty()) {
            val msg = if (game.state.session == null) {
                "Inicia sesión para ver las salas abiertas."
            } else {
                "No hay salas activas. Crea una arriba."
            }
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
            joinBtn.addListener(click { joinRoomAsync(room) })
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
                    connectingRoom = false
                    game.showWorldScreen()
                    return
                }
                is GameEvent.ConnectionChanged -> {
                    if (!ev.connected && connectingRoom) {
                        connectingRoom = false
                        setStatus("WebSocket falló: ${ev.detail}", true)
                    }
                }
                is GameEvent.ErrorReceived -> {
                    connectingRoom = false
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
