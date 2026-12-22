package com.pokemno.client.screen

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.Input
import com.badlogic.gdx.ScreenAdapter
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.OrthographicCamera
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.utils.viewport.ExtendViewport
import com.pokemno.client.PokemnoGame
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.UiTheme
import com.pokemno.client.world.MovementTimings
import pokemno.v1.Pokemno

class WorldScreen(private val game: PokemnoGame) : ScreenAdapter() {
    private val worldViewport = ExtendViewport(1280f, 720f)
    private val worldCamera = worldViewport.camera as OrthographicCamera
    private val shapeRenderer = ShapeRenderer()
    private val hudStage = Stage(ExtendViewport(1280f, 720f), game.batch)
    private val tooltips = FloatingTooltipOverlay(hudStage)

    private val rt = WorldRuntimeState(game)
    private val mapRenderer = WorldMapRenderer(game, rt, worldCamera, shapeRenderer)
    private var hudRef: WorldHudController? = null
    private val modals = WorldModalRouter(
        game = game,
        rt = rt,
        hudStage = hudStage,
        worldViewport = worldViewport,
        tileSize = mapRenderer.tileSize,
        tooltips = tooltips,
        onClosePopover = { hudRef?.closePopover() },
        onShowToast = { msg, sec -> hudRef?.showToast(msg, sec) },
    )
    private val hud: WorldHudController
    private val events: WorldEventHandler

    init {
        Gdx.input.inputProcessor = hudStage
        hud = WorldHudController(game, rt, hudStage, tooltips, modals, ::canMoveNow, ::sendStep)
        hudRef = hud
        events = WorldEventHandler(game, rt, hud, modals, tooltips, ::sendStep)

        game.state.selfChar?.let { self ->
            rt.playerStep.snapTo(self.x, self.y)
            rt.prevAckX = self.x
            rt.prevAckY = self.y
            rt.snapFollowerBehind(self.x, self.y, self.facing)
        }
        hud.build()
        hud.refreshHud()
        game.audio.playMusicForMap(game.state.mapId, game.maps, game.state.musicId)

        val self = game.state.selfChar
        if (self != null && !self.hasStarter) {
            if (game.state.starterChoices.isNotEmpty()) modals.showStarterModal(game.state.starterChoices)
            else game.ws.sendRequestStarters()
        }
        events.setupDemoAutopilot()
    }

    private fun canMoveNow(): Boolean =
        modals.activeModal == null && !hud.chatOpen && !rt.isSequenceRunning() && rt.stepCooldown <= 0f && rt.turnDelayTimer <= 0f && !rt.playerStep.active

    private fun sendStep(dir: Pokemno.Direction) {
        val shiftHeld = Gdx.input.isKeyPressed(Input.Keys.SHIFT_LEFT) || Gdx.input.isKeyPressed(Input.Keys.SHIFT_RIGHT)
        val run = if (game.state.toggleRun) rt.isRunning else (rt.isRunning || shiftHeld)
        val expectedDur = MovementTimings.durationFor(run, game.state.surfing, game.state.biking, false)
        rt.stepCooldown = (expectedDur - 0.014f).coerceAtLeast(0.055f)
        game.ws.sendMoveStep(dir, run)
    }

    private fun handleKeyboard(delta: Float) {
        if (rt.stepCooldown > 0f) rt.stepCooldown = (rt.stepCooldown - delta).coerceAtLeast(0f)
        if (rt.turnDelayTimer > 0f) rt.turnDelayTimer = (rt.turnDelayTimer - delta).coerceAtLeast(0f)
        if (hud.chatOpen) {
            if (Gdx.input.isKeyJustPressed(Input.Keys.ESCAPE)) hud.toggleChatBox()
            if (Gdx.input.isKeyJustPressed(Input.Keys.ENTER)) {
                val txt = hud.chatInputField?.text?.trim().orEmpty()
                if (txt.isNotEmpty()) {
                    game.ws.sendChat(txt)
                    hud.chatInputField?.text = ""
                }
            }
            return
        }
        if (rt.isSequenceRunning()) return
        if (game.state.toggleRun && (Gdx.input.isKeyJustPressed(Input.Keys.SHIFT_LEFT) || Gdx.input.isKeyJustPressed(Input.Keys.SHIFT_RIGHT))) {
            rt.isRunning = !rt.isRunning
            hud.showToast(if (rt.isRunning) "Correr: Activado" else "Correr: Desactivado", 1.3f)
        }
        if (modals.activeModal == null) {
            when {
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_1) -> { hud.triggerHotbarSlot(1); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_2) -> { hud.triggerHotbarSlot(2); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_3) -> { hud.triggerHotbarSlot(3); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_4) -> { hud.triggerHotbarSlot(4); return }
                Gdx.input.isKeyJustPressed(Input.Keys.NUM_5) -> { hud.triggerHotbarSlot(5); return }
            }
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.T) && modals.activeModal == null) return hud.toggleChatBox()
        if (Gdx.input.isKeyJustPressed(Input.Keys.P) && modals.activeModalKind != "starters") return modals.togglePartyModal()
        if (Gdx.input.isKeyJustPressed(Input.Keys.B) && modals.activeModalKind != "starters") return modals.toggleBagModal()
        if (Gdx.input.isKeyJustPressed(Input.Keys.M) && modals.activeModalKind != "starters") return modals.togglePokenavModal()
        if (Gdx.input.isKeyJustPressed(Input.Keys.N) && modals.activeModalKind != "starters") {
            if (modals.activeModalKind == "dex") modals.closeModal() else game.ws.sendRequestPokedex()
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.C) && modals.activeModalKind != "starters") {
            if (modals.activeModalKind == "profile") modals.closeModal() else game.ws.sendRequestProfile()
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.U) && modals.activeModalKind != "starters") {
            if (modals.activeModalKind == "players") modals.closeModal() else modals.openPlayersModal()
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.F) && modals.activeModal == null) {
            game.ws.sendFieldAction("fish"); return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.V) && modals.activeModal == null) {
            game.ws.sendFieldAction("bike"); return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.E) || Gdx.input.isKeyJustPressed(Input.Keys.SPACE)) {
            if (modals.activeModalKind == "dialog" || modals.activeModalKind == "ferry") {
                modals.activeComicBubble?.advanceOrComplete() ?: modals.closeModal()
            } else if (modals.activeModal == null) {
                game.ws.sendInteract(game.state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN)
            }
            return
        }
        if (Gdx.input.isKeyJustPressed(Input.Keys.ESCAPE)) {
            if (hud.activePopover != null) hud.closePopover()
            else if (modals.activeModal != null && modals.activeModalKind != "starters") {
                rt.talkingNpcId = ""; rt.talkingNpcFacing = ""; modals.closeModal()
            } else if (modals.activeModal == null) {
                modals.toggleEscapeMenu()
            }
            return
        }
        if (!canMoveNow()) return
        val dir = rt.heldTouchDir ?: when {
            Gdx.input.isKeyPressed(Input.Keys.W) || Gdx.input.isKeyPressed(Input.Keys.UP) -> Pokemno.Direction.DIRECTION_UP
            Gdx.input.isKeyPressed(Input.Keys.S) || Gdx.input.isKeyPressed(Input.Keys.DOWN) -> Pokemno.Direction.DIRECTION_DOWN
            Gdx.input.isKeyPressed(Input.Keys.A) || Gdx.input.isKeyPressed(Input.Keys.LEFT) -> Pokemno.Direction.DIRECTION_LEFT
            Gdx.input.isKeyPressed(Input.Keys.D) || Gdx.input.isKeyPressed(Input.Keys.RIGHT) -> Pokemno.Direction.DIRECTION_RIGHT
            else -> null
        }
        if (dir != null) {
            val self = game.state.selfChar
            if (self != null && !rt.playerStep.active && !game.state.biking && !game.state.surfing && self.facing != dir && rt.stepCooldown <= 0f) {
                val justPressed = Gdx.input.isKeyJustPressed(Input.Keys.W) || Gdx.input.isKeyJustPressed(Input.Keys.UP) ||
                    Gdx.input.isKeyJustPressed(Input.Keys.S) || Gdx.input.isKeyJustPressed(Input.Keys.DOWN) ||
                    Gdx.input.isKeyJustPressed(Input.Keys.A) || Gdx.input.isKeyJustPressed(Input.Keys.LEFT) ||
                    Gdx.input.isKeyJustPressed(Input.Keys.D) || Gdx.input.isKeyJustPressed(Input.Keys.RIGHT)
                if (justPressed) {
                    game.state.selfChar = self.toBuilder().setFacing(dir).build()
                    rt.turnDelayTimer = MovementTimings.TURN_DELAY_SEC
                    return
                }
            }
            sendStep(dir)
        }
    }

    override fun render(delta: Float) {
        hud.updateToast(delta)
        if (rt.updateSequencesAndEffects(delta) { msg, sec -> hud.showToast(msg, sec) }) return

        events.drainEvents()
        if (game.screen !== this) return
        events.updateDemo(delta)
        handleKeyboard(delta)
        rt.updateInterpolators(delta)

        val mapW = game.state.mapWidth.coerceAtLeast(1)
        val mapH = game.state.mapHeight.coerceAtLeast(1)
        val ts = mapRenderer.tileSize
        worldCamera.position.set(rt.playerStep.renderX * ts + ts / 2f, (mapH - 1 - rt.playerStep.renderY) * ts + ts / 2f, 0f)
        worldCamera.update()

        Gdx.gl.glClearColor(UiTheme.bgDeep.r, UiTheme.bgDeep.g, UiTheme.bgDeep.b, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)

        val hudW = hudStage.viewport.worldWidth
        val hudH = hudStage.viewport.worldHeight
        mapRenderer.renderWorld(mapW, mapH, hudStage.camera.combined, hudW, hudH)

        hudStage.act(delta)
        hudStage.draw()

        modals.activeComicBubble?.takeIf { it.stage != null }?.let { bubble ->
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudStage.camera.combined
            bubble.renderTail(shapeRenderer)
        }
        mapRenderer.renderScreenOverlays(hudStage.camera.combined, hudW, hudH)
    }

    override fun resize(width: Int, height: Int) {
        worldViewport.update(width, height, true)
        hudStage.viewport.update(width, height, true)
    }

    override fun dispose() {
        mapRenderer.dispose()
        shapeRenderer.dispose()
        hudStage.dispose()
    }
}
