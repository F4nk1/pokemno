package com.pokemno.client.app

import com.badlogic.gdx.Game
import com.badlogic.gdx.graphics.g2d.SpriteBatch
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
import com.pokemno.client.ui.UiAssetRegistry
import com.pokemno.client.ui.UiTheme
import java.util.concurrent.Executors

data class AutoLaunchConfig(
    val username: String,
    val password: String,
    val roomName: String,
    val seed: String = "DEMO2026",
    val demoRole: Int = 0,
)

/**
 * Application composition root: owns lifecycle, [AppServices], and screen navigation.
 */
class PokemnoGame(
    private val defaultServerUrl: String,
    private val initialMuted: Boolean = false,
    private val autoLaunch: AutoLaunchConfig? = null,
) : Game() {
    private var autoLaunchConsumed: Boolean = false
    private var demoPlayed: Boolean = false

    private lateinit var services: AppServices

    override fun create() {
        val batch = SpriteBatch()
        val skin = UiTheme.createSkin()
        val state = GameState(defaultServerUrl)
        val api = ApiClient()
        val ioExecutor = Executors.newCachedThreadPool()
        val ws = WsProtobufClient(state, api, ioExecutor)
        val avatars = AvatarRenderer()
        val maps = MapPack()
        val fieldFx = FieldEffectAssets()
        val assets = AssetStore(maps)
        val uiAssets = UiAssetRegistry()
        val audio = AudioManager().apply { muted = initialMuted }
        ClientPrefs.loadInto(state, audio)
        if (initialMuted) audio.muted = true
        TypeChart.ensureLoaded()
        NatureTable.ensureLoaded()

        services = AppServices(
            batch = batch,
            skin = skin,
            state = state,
            api = api,
            ws = ws,
            avatars = avatars,
            maps = maps,
            fieldFx = fieldFx,
            assets = assets,
            uiAssets = uiAssets,
            audio = audio,
            ioExecutor = ioExecutor,
        )
        showAuthRoomScreen()
    }

    fun showAuthRoomScreen() {
        services.assets.flushPendingDisposals()
        val pendingAutoLaunch = if (!autoLaunchConsumed) autoLaunch else null
        setScreen(
            AuthRoomScreen(
                services = services,
                defaultServerUrl = defaultServerUrl,
                autoLaunch = pendingAutoLaunch,
                onConsumeAutoLaunch = { autoLaunchConsumed = true },
                onEnterWorld = ::showWorldScreen,
            ),
        )
    }

    fun showWorldScreen() {
        services.assets.flushPendingDisposals()
        setScreen(
            WorldScreen(
                services = services,
                autoLaunch = autoLaunch,
                demoPlayed = demoPlayed,
                onMarkDemoPlayed = { demoPlayed = true },
                onEnterBattle = ::showBattleScreen,
                onLogoutToAuth = ::showAuthRoomScreen,
            ),
        )
    }

    fun showBattleScreen() {
        services.assets.flushPendingDisposals()
        setScreen(
            BattleScreen(
                services = services,
                onExitToWorld = ::showWorldScreen,
            ),
        )
    }

    override fun dispose() {
        services.ws.disconnect()
        services.ioExecutor.shutdownNow()
        screen?.dispose()
        services.assets.dispose()
        services.uiAssets.dispose()
        services.avatars.dispose()
        services.maps.dispose()
        services.fieldFx.dispose()
        services.audio.dispose()
        UiTheme.disposeOwnedTextures()
        services.skin.dispose()
        services.batch.dispose()
    }
}
