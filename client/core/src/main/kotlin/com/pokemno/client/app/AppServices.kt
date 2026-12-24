package com.pokemno.client.app

import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.avatar.AvatarRenderer
import com.pokemno.client.domain.GameState
import com.pokemno.client.feature.world.FieldEffectAssets
import com.pokemno.client.feature.world.MapPack
import com.pokemno.client.net.ApiClient
import com.pokemno.client.net.WsProtobufClient
import com.pokemno.client.ui.UiAssetRegistry
import java.util.concurrent.ExecutorService

/** Shared application-scoped services composed once in [PokemnoGame.create] and injected into screens. */
data class AppServices(
    val batch: SpriteBatch,
    val skin: Skin,
    val state: GameState,
    val api: ApiClient,
    val ws: WsProtobufClient,
    val avatars: AvatarRenderer,
    val maps: MapPack,
    val fieldFx: FieldEffectAssets,
    val assets: AssetStore,
    val uiAssets: UiAssetRegistry,
    val audio: AudioManager,
    val ioExecutor: ExecutorService,
)
