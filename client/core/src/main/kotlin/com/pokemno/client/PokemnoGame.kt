package com.pokemno.client

import com.badlogic.gdx.Game
import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.graphics.g2d.TextureRegion
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.avatar.AvatarRenderer
import com.pokemno.client.net.ApiClient
import com.pokemno.client.net.WsProtobufClient
import com.pokemno.client.screen.AuthRoomScreen
import com.pokemno.client.screen.BattleScreen
import com.pokemno.client.screen.WorldScreen
import com.pokemno.client.state.ClientPrefs
import com.pokemno.client.state.GameState
import com.pokemno.client.ui.NatureTableClient
import com.pokemno.client.ui.TypeChartClient
import com.pokemno.client.ui.UiTheme
import com.pokemno.client.world.FieldEffectAssets
import com.pokemno.client.world.MapPack
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors

data class AutoLaunchConfig(
    val username: String,
    val password: String,
    val roomName: String,
    val seed: String = "DEMO2026",
    val demoRole: Int = 0,
)

class PokemnoGame(
    val defaultServerUrl: String,
    val isMobile: Boolean,
    private val initialMuted: Boolean = false,
    val autoLaunch: AutoLaunchConfig? = null,
) : Game() {
    var autoLaunchConsumed: Boolean = false
    var demoPlayed: Boolean = false
    lateinit var batch: SpriteBatch
        private set
    lateinit var skin: Skin
        private set
    lateinit var state: GameState
        private set
    lateinit var api: ApiClient
        private set
    lateinit var ws: WsProtobufClient
        private set
    lateinit var avatars: AvatarRenderer
        private set
    lateinit var maps: MapPack
        private set
    lateinit var fieldFx: FieldEffectAssets
        private set
    lateinit var audio: AudioManager
        private set
    val ioExecutor: ExecutorService = Executors.newCachedThreadPool()

    private val spriteCache = LinkedHashMap<String, Texture>(96, 0.75f, true)
    private val followerTextures = HashMap<String, Texture>()
    private val followerCache = HashMap<String, Array<TextureRegion>>()
    private val missingSprites = HashSet<String>()
    private val maxCachedSprites = 128

    override fun create() {
        batch = SpriteBatch()
        skin = UiTheme.createSkin()
        state = GameState(defaultServerUrl)
        api = ApiClient()
        ws = WsProtobufClient(state, api, ioExecutor)
        avatars = AvatarRenderer()
        maps = MapPack()
        fieldFx = FieldEffectAssets()
        audio = AudioManager().apply { muted = initialMuted }
        ClientPrefs.loadInto(state, audio)
        if (initialMuted) audio.muted = true
        TypeChartClient.ensureLoaded()
        NatureTableClient.ensureLoaded()
        showAuthRoomScreen()
    }

    fun showAuthRoomScreen() {
        setScreen(AuthRoomScreen(this))
    }

    fun showWorldScreen() {
        setScreen(WorldScreen(this))
    }

    fun showBattleScreen() {
        setScreen(BattleScreen(this))
    }

    fun loadPokemonSprite(
        speciesId: Int,
        kind: String = "front",
        isShiny: Boolean = false,
        formId: String = "",
    ): Texture? {
        if (speciesId <= 0) return null
        if (formId.isNotBlank() && (kind == "front" || kind == "back")) {
            val megaPath = "pack/sprites/mega_$kind/$formId.png"
            loadCachedTexture(megaPath)?.let { return it }
        }
        if (isShiny && (kind == "front" || kind == "back")) {
            val shinyPath = "pack/sprites/shiny_$kind/$speciesId.png"
            loadCachedTexture(shinyPath)?.let { return it }
        }
        return loadCachedTexture("pack/sprites/$kind/$speciesId.png")
    }

    /**
     * Carga el fotograma del seguidor usando las métricas dinámicas (32×32 o 64×64) de
     * sprites_manifest.json y almacena sus texturas fuera del caché LRU para evitar
     * cualquier uso tras dispose en OpenGL.
     */
    fun loadFollowerFrame(
        speciesId: Int,
        isShiny: Boolean,
        facing: pokemno.v1.Pokemno.Direction,
        step: Int,
    ): TextureRegion? {
        if (speciesId <= 0) return null
        val key = if (isShiny) "s:$speciesId" else "n:$speciesId"
        val frames = followerCache.getOrPut(key) {
            val tex = loadFollowerTexture(speciesId, isShiny) ?: return null
            val metrics = maps.followerMetrics[speciesId]
            val fw = (metrics?.frameWidth ?: if (tex.height >= 64) 64 else 32).coerceIn(1, tex.width)
            val fh = (metrics?.frameHeight ?: tex.height.coerceAtMost(fw)).coerceIn(1, tex.height)
            val count = (tex.width / fw).coerceAtLeast(1)
            // 0,1 = down | 2,3 = up | 4,5 = left | 6,7 = right (mirrored)
            Array(8) { i ->
                if (i < 6) {
                    val idx = i.coerceAtMost(count - 1)
                    TextureRegion(tex, idx * fw, 0, fw, fh)
                } else {
                    val idx = (i - 2).coerceAtMost(count - 1)
                    TextureRegion(tex, idx * fw, 0, fw, fh).apply { flip(true, false) }
                }
            }
        }
        val s = step and 1
        return when (facing) {
            pokemno.v1.Pokemno.Direction.DIRECTION_UP -> frames[2 + s]
            pokemno.v1.Pokemno.Direction.DIRECTION_LEFT -> frames[4 + s]
            pokemno.v1.Pokemno.Direction.DIRECTION_RIGHT -> frames[6 + s]
            else -> frames[s]
        }
    }

    private fun loadFollowerTexture(speciesId: Int, isShiny: Boolean): Texture? {
        val candidates = if (isShiny) {
            listOf("pack/sprites/followers_shiny/$speciesId.png", "pack/sprites/followers/$speciesId.png")
        } else {
            listOf("pack/sprites/followers/$speciesId.png")
        }
        for (path in candidates) {
            followerTextures[path]?.let { return it }
            if (missingSprites.contains(path)) continue
            val file = Gdx.files.internal(path)
            if (!file.exists()) {
                missingSprites.add(path)
                continue
            }
            return try {
                val tex = Texture(file)
                tex.setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
                followerTextures[path] = tex
                tex
            } catch (_: Exception) {
                missingSprites.add(path)
                null
            }
        }
        return null
    }

    fun loadBattleBackground(envName: String): Texture? {
        val clean = envName.ifBlank { "tall_grass" }
        return loadCachedTexture("pack/battle_bg/$clean.png")
            ?: loadCachedTexture("pack/battle_bg/tall_grass.png")
    }

    private fun loadCachedTexture(path: String): Texture? {
        spriteCache[path]?.let { return it }
        if (missingSprites.contains(path)) return null
        val file = Gdx.files.internal(path)
        if (!file.exists()) {
            missingSprites.add(path)
            return null
        }
        return try {
            val tex = Texture(file)
            tex.setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
            spriteCache[path] = tex
            trimSpriteCache()
            tex
        } catch (_: Exception) {
            missingSprites.add(path)
            null
        }
    }

    private fun trimSpriteCache() {
        while (spriteCache.size > maxCachedSprites) {
            val eldest = spriteCache.entries.iterator()
            if (!eldest.hasNext()) break
            val entry = eldest.next()
            entry.value.dispose()
            eldest.remove()
        }
    }

    override fun dispose() {
        ws.disconnect()
        ioExecutor.shutdownNow()
        screen?.dispose()
        followerCache.clear()
        followerTextures.values.forEach { it.dispose() }
        followerTextures.clear()
        spriteCache.values.forEach { it.dispose() }
        spriteCache.clear()
        avatars.dispose()
        maps.dispose()
        fieldFx.dispose()
        audio.dispose()
        UiTheme.disposeOwnedTextures()
        skin.dispose()
        batch.dispose()
    }
}
