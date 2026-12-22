package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.ScreenAdapter
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.OrthographicCamera
import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.utils.viewport.ExtendViewport
import com.pokemno.client.app.AssetStore
import com.pokemno.client.app.AutoLaunchConfig
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.avatar.AvatarRenderer
import com.pokemno.client.domain.GameState
import com.pokemno.client.net.ApiClient
import com.pokemno.client.net.WsProtobufClient
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.UiTheme
import java.util.concurrent.ExecutorService

/** Thin ScreenAdapter glue composing overworld renderer, cutscenes, HUD, input, modals, and event handling. */
class WorldScreen(
    batch: SpriteBatch,
    skin: Skin,
    private val state: GameState,
    api: ApiClient,
    ws: WsProtobufClient,
    maps: MapPack,
    avatars: AvatarRenderer,
    fieldFx: FieldEffectAssets,
    assets: AssetStore,
    audio: AudioManager,
    ioExecutor: ExecutorService,
    isMobile: Boolean,
    autoLaunch: AutoLaunchConfig?,
    demoPlayed: Boolean,
    onMarkDemoPlayed: () -> Unit,
    onEnterBattle: () -> Unit,
    onLogoutToAuth: () -> Unit,
) : ScreenAdapter() {
    private val worldViewport = ExtendViewport(1280f, 720f)
    private val worldCamera = worldViewport.camera as OrthographicCamera
    private val shapeRenderer = ShapeRenderer()
    private val hudStage = Stage(ExtendViewport(1280f, 720f), batch)
    private val tooltips = FloatingTooltipOverlay(hudStage)
    private var exited = false

    private val rt = WorldRuntimeState(state)
    private val cutscenes = WorldCutscenes(
        batch = batch,
        skin = skin,
        state = state,
        fieldFx = fieldFx,
        audio = audio,
        ws = ws,
        rt = rt,
        onEnterBattle = { exited = true; onEnterBattle() },
    )
    private val renderer = WorldRenderer(batch, skin, state, maps, avatars, fieldFx, assets, rt, cutscenes, worldCamera, shapeRenderer)

    private var hudRef: WorldHud? = null
    private var inputRef: WorldInputController? = null

    private val modals = WorldModalRouter(
        skin = skin, state = state, api = api, ws = ws, maps = maps, avatars = avatars,
        assets = assets, audio = audio, ioExecutor = ioExecutor, isMobile = isMobile,
        rt = rt, cutscenes = cutscenes, hudStage = hudStage, worldViewport = worldViewport,
        tileSize = renderer.tileSize, tooltips = tooltips,
        onClosePopover = { hudRef?.closePopover() },
        onShowToast = { msg, sec -> hudRef?.showToast(msg, sec) },
        onLogoutToAuth = { exited = true; onLogoutToAuth() },
    )

    private val hud: WorldHud
    private val input: WorldInputController
    private val events: WorldEventHandler

    init {
        Gdx.input.inputProcessor = hudStage
        hud = WorldHud(
            skin = skin, state = state, maps = maps, assets = assets, audio = audio, ws = ws,
            isMobile = isMobile, rt = rt, cutscenes = cutscenes, hudStage = hudStage,
            tooltips = tooltips, modals = modals,
            canMoveNow = { inputRef?.canMoveNow() == true },
            onSendStep = { dir -> inputRef?.sendStep(dir) },
        )
        hudRef = hud
        input = WorldInputController(state, ws, rt, cutscenes, hud, modals, autoLaunch, demoPlayed, onMarkDemoPlayed)
        inputRef = input
        events = WorldEventHandler(state, maps, audio, ws, rt, cutscenes, hud, modals) {
            exited = true
            onEnterBattle()
        }

        state.selfChar?.let { self ->
            rt.playerStep.snapTo(self.x, self.y)
            rt.prevAckX = self.x
            rt.prevAckY = self.y
            rt.snapFollowerBehind(self.x, self.y, self.facing)
        }
        hud.build()
        hud.refreshHud()
        audio.playMusicForMap(state.mapId, maps, state.musicId)

        val self = state.selfChar
        if (self != null && !self.hasStarter) {
            if (state.starterChoices.isNotEmpty()) modals.showStarterModal(state.starterChoices)
            else ws.sendRequestStarters()
        }
        input.setupDemoAutopilot()
    }

    override fun render(delta: Float) {
        hud.updateToast(delta)
        rt.updateGroundEffects(delta)
        if (cutscenes.update(delta) { msg, sec -> hud.showToast(msg, sec) } || exited) return
        if (events.drainEvents() || exited) return

        input.update(delta)
        rt.updateInterpolators(delta)

        val mapW = state.mapWidth.coerceAtLeast(1)
        val mapH = state.mapHeight.coerceAtLeast(1)
        val ts = renderer.tileSize
        worldCamera.position.set(rt.playerStep.renderX * ts + ts / 2f, (mapH - 1 - rt.playerStep.renderY) * ts + ts / 2f, 0f)
        worldCamera.update()

        Gdx.gl.glClearColor(UiTheme.bgDeep.r, UiTheme.bgDeep.g, UiTheme.bgDeep.b, 1f)
        Gdx.gl.glClear(GL20.GL_COLOR_BUFFER_BIT)

        val hudW = hudStage.viewport.worldWidth
        val hudH = hudStage.viewport.worldHeight
        renderer.renderWorld(mapW, mapH, hudStage.camera.combined, hudW, hudH)

        hudStage.act(delta)
        hudStage.draw()

        modals.activeComicBubble?.takeIf { it.stage != null }?.let { bubble ->
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudStage.camera.combined
            bubble.renderTail(shapeRenderer)
        }
        cutscenes.renderOverlays(shapeRenderer, hudStage.camera.combined, hudW, hudH)
    }

    override fun resize(width: Int, height: Int) {
        worldViewport.update(width, height, true)
        hudStage.viewport.update(width, height, true)
    }

    override fun dispose() {
        renderer.dispose()
        cutscenes.dispose()
        shapeRenderer.dispose()
        hudStage.dispose()
    }
}
