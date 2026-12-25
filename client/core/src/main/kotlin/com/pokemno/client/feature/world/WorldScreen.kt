package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.ScreenAdapter
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.OrthographicCamera
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.utils.viewport.ExtendViewport
import com.pokemno.client.app.AppServices
import com.pokemno.client.app.AutoLaunchConfig
import com.pokemno.client.ui.FloatingTooltipOverlay
import com.pokemno.client.ui.UiTheme

/** Thin ScreenAdapter glue composing overworld renderer, cutscenes, HUD, input, modals, and event handling. */
class WorldScreen(
    services: AppServices,
    autoLaunch: AutoLaunchConfig?,
    demoPlayed: Boolean,
    onMarkDemoPlayed: () -> Unit,
    onEnterBattle: () -> Unit,
    onLogoutToAuth: () -> Unit,
) : ScreenAdapter() {
    private val state = services.state
    private val worldViewport = ExtendViewport(1280f, 720f)
    private val worldCamera = worldViewport.camera as OrthographicCamera
    private val shapeRenderer = ShapeRenderer()
    private val hudStage = Stage(ExtendViewport(1280f, 720f), services.batch)
    private val tooltips = FloatingTooltipOverlay(hudStage)
    private val overlay = WorldOverlaySink(services.skin)
    private var exited = false

    private val rt = WorldRuntimeState(state)
    private val lightingRenderer = WorldLightingRenderer()
    private val weatherRenderer = WorldWeatherRenderer()
    private val cutscenes = WorldCutscenes(
        services = services,
        rt = rt,
        onEnterBattle = { exited = true; onEnterBattle() },
    )
    private val renderer = WorldRenderer(services, rt, cutscenes, worldCamera, worldViewport, lightingRenderer, weatherRenderer)
    private val modals = WorldModalRouter(
        services = services,
        rt = rt,
        cutscenes = cutscenes,
        hudStage = hudStage,
        worldViewport = worldViewport,
        tileSize = renderer.tileSize,
        tooltips = tooltips,
        overlay = overlay,
        onLogoutToAuth = { exited = true; onLogoutToAuth() },
    )
    private val hud = WorldHud(services, cutscenes, hudStage, tooltips, overlay, modals)
    private val input = WorldInputController(state, services.maps, services.ws, rt, cutscenes, hud, modals, autoLaunch, demoPlayed, onMarkDemoPlayed)
    private val events = WorldEventHandler(state, services.maps, services.audio, services.ws, rt, cutscenes, hud, modals) {
        exited = true
        onEnterBattle()
    }

    init {
        Gdx.input.inputProcessor = hudStage

        state.selfChar?.let { self ->
            rt.playerStep.snapTo(self.x, self.y)
            rt.prevAckX = self.x
            rt.prevAckY = self.y
            rt.snapFollowerBehind(self.x, self.y, self.facing)
        }
        modals.onHotbarChanged = { hud.refreshHotbar() }
        hud.build()
        hud.refreshHud()
        services.audio.playMusicForMap(state.mapId, services.maps, state.musicId)

        val self = state.selfChar
        if (self != null && !self.hasStarter) {
            if (state.starterChoices.isNotEmpty()) modals.showStarterModal(state.starterChoices)
            else services.ws.sendRequestStarters()
        }
        input.setupDemoAutopilot()
    }

    override fun render(delta: Float) {
        val dt = delta.coerceAtMost(0.05f)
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
        renderer.renderWorld(mapW, mapH)
        renderer.renderLighting(mapH, delta)
        renderer.renderWeather(delta)
        renderer.renderNameplates()

        hudStage.viewport.apply()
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
        lightingRenderer.resize(width, height)
    }

    override fun dispose() {
        renderer.dispose()
        lightingRenderer.dispose()
        weatherRenderer.dispose()
        cutscenes.dispose()
        shapeRenderer.dispose()
        hudStage.dispose()
    }
}
