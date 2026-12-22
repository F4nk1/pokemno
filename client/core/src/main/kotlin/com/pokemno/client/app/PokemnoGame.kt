package com.pokemno.client.app

import com.badlogic.gdx.Game
import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.avatar.AvatarRenderer
import com.pokemno.client.domain.GameState
import com.pokemno.client.domain.NatureTable
import com.pokemno.client.domain.TypeChart
import com.pokemno.client.feature.auth.AuthRoomScreen
import com.pokemno.client.feature.battle.BattleScreen
import com.pokemno.client.feature.world.FieldEffectAssets
import com.pokemno.client.feature.world.MapPack
import com.pokemno.client.feature.world.WorldScreen
import com.pokemno.client.net.ApiClient
import com.pokemno.client.net.WsProtobufClient
import com.pokemno.client.state.ClientPrefs
import com.pokemno.client.ui.UiTheme
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors

data class AutoLaunchConfig(
    val username: String,
    val password: String,
    val roomName: String,
    val seed: String = "DEMO2026",
    val demoRole: Int = 0,
)

/**
 * Application composition root: owns lifecycle, top-level singletons, and screen navigation.
 * Feature screens receive only the dependencies they need via constructor injection.
 */
class PokemnoGame(
    private val defaultServerUrl: String,
    private val isMobile: Boolean,
    private val initialMuted: Boolean = false,
    private val autoLaunch: AutoLaunchConfig? = null,
) : Game() {
    private var autoLaunchConsumed: Boolean = false
    private var demoPlayed: Boolean = false

    private lateinit var batch: SpriteBatch
    private lateinit var skin: Skin
    private lateinit var state: GameState
    private lateinit var api: ApiClient
    private lateinit var ws: WsProtobufClient
    private lateinit var avatars: AvatarRenderer
    private lateinit var maps: MapPack
    private lateinit var fieldFx: FieldEffectAssets
    private lateinit var assets: AssetStore
    private lateinit var audio: AudioManager
    private val ioExecutor: ExecutorService = Executors.newCachedThreadPool()

    override fun create() {
        batch = SpriteBatch()
        skin = UiTheme.createSkin()
        state = GameState(defaultServerUrl)
        api = ApiClient()
        ws = WsProtobufClient(state, api, ioExecutor)
        avatars = AvatarRenderer()
        maps = MapPack()
        fieldFx = FieldEffectAssets()
        assets = AssetStore(maps)
        audio = AudioManager().apply { muted = initialMuted }
        ClientPrefs.loadInto(state, audio)
        if (initialMuted) audio.muted = true
        TypeChart.ensureLoaded()
        NatureTable.ensureLoaded()
        showAuthRoomScreen()
    }

    fun showAuthRoomScreen() {
        val pendingAutoLaunch = if (!autoLaunchConsumed) autoLaunch else null
        setScreen(
            AuthRoomScreen(
                batch = batch,
                skin = skin,
                state = state,
                api = api,
                ws = ws,
                maps = maps,
                ioExecutor = ioExecutor,
                defaultServerUrl = defaultServerUrl,
                autoLaunch = pendingAutoLaunch,
                onConsumeAutoLaunch = { autoLaunchConsumed = true },
                onEnterWorld = ::showWorldScreen,
            ),
        )
    }

    fun showWorldScreen() {
        setScreen(
            WorldScreen(
                batch = batch,
                skin = skin,
                state = state,
                api = api,
                ws = ws,
                maps = maps,
                avatars = avatars,
                fieldFx = fieldFx,
                assets = assets,
                audio = audio,
                ioExecutor = ioExecutor,
                isMobile = isMobile,
                autoLaunch = autoLaunch,
                demoPlayed = demoPlayed,
                onMarkDemoPlayed = { demoPlayed = true },
                onEnterBattle = ::showBattleScreen,
                onLogoutToAuth = ::showAuthRoomScreen,
            ),
        )
    }

    fun showBattleScreen() {
        setScreen(
            BattleScreen(
                batch = batch,
                skin = skin,
                state = state,
                ws = ws,
                maps = maps,
                assets = assets,
                audio = audio,
                onExitToWorld = ::showWorldScreen,
            ),
        )
    }

    override fun dispose() {
        ws.disconnect()
        ioExecutor.shutdownNow()
        screen?.dispose()
        assets.dispose()
        avatars.dispose()
        maps.dispose()
        fieldFx.dispose()
        audio.dispose()
        UiTheme.disposeOwnedTextures()
        skin.dispose()
        batch.dispose()
    }
}
