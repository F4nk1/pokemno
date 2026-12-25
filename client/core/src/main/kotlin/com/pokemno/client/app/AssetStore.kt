package com.pokemno.client.app

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.TextureRegion
import com.pokemno.client.feature.world.MapPack
import org.json.JSONObject
import pokemno.v1.Pokemno

/**
 * Manages GPU texture caches for Pokémon sprites, follower sheets, and battle backgrounds.
 * Keeps follower textures outside the LRU sprite cache and defers OpenGL texture disposal of
 * evicted sprites until safe screen transitions so active Scene2D Images never draw freed textures.
 */
class AssetStore(private val maps: MapPack) {
    private val spriteCache = LinkedHashMap<String, Texture>(256, 0.75f, true)
    private val pendingDispose = ArrayList<Texture>()
    private val followerTextures = HashMap<String, Texture>()
    private val followerCache = HashMap<String, Array<TextureRegion>>()
    private val battleTextures = HashMap<String, Texture>()
    private val battleBallCache = HashMap<String, Array<TextureRegion>>()
    private val trainerBackCache = HashMap<String, Array<TextureRegion>>()
    private val battleFxCache = HashMap<String, Array<TextureRegion>>()
    private var battleFxLoaded = false
    private val missingSprites = HashSet<String>()
    private val maxCachedSprites = 256

    fun loadPokemonSprite(
        speciesId: Int,
        kind: String = "front",
        isShiny: Boolean = false,
        formId: String = "",
    ): Texture? {
        if (speciesId <= 0) return null
        if (formId.isNotBlank() && (kind == "front" || kind == "back")) {
            if (isShiny) {
                loadCachedTexture("pack/sprites/mega_shiny_$kind/$formId.png")?.let { return it }
            }
            loadCachedTexture("pack/sprites/mega_$kind/$formId.png")?.let { return it }
        }
        if (isShiny && (kind == "front" || kind == "back")) {
            loadCachedTexture("pack/sprites/shiny_$kind/$speciesId.png")?.let { return it }
        }
        return loadCachedTexture("pack/sprites/$kind/$speciesId.png")
    }

    fun loadFollowerFrame(
        speciesId: Int,
        isShiny: Boolean,
        facing: Pokemno.Direction,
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
            Pokemno.Direction.DIRECTION_UP -> frames[2 + s]
            Pokemno.Direction.DIRECTION_LEFT -> frames[4 + s]
            Pokemno.Direction.DIRECTION_RIGHT -> frames[6 + s]
            else -> frames[s]
        }
    }

    fun loadPokemonAnimFrontFrames(
        speciesId: Int,
        isShiny: Boolean = false,
        formId: String = "",
    ): Array<TextureRegion>? {
        if (speciesId <= 0 || formId.isNotBlank()) return null
        val tex = (if (isShiny) loadCachedTexture("pack/sprites/shiny_anim_front/$speciesId.png") else null)
            ?: loadCachedTexture("pack/sprites/anim_front/$speciesId.png")
            ?: return null
        if (tex.height < tex.width * 2) {
            return arrayOf(TextureRegion(tex))
        }
        val fh = tex.width
        return arrayOf(
            TextureRegion(tex, 0, 0, tex.width, fh),
            TextureRegion(tex, 0, fh, tex.width, fh.coerceAtMost(tex.height - fh)),
        )
    }

    /** Loads authentic 3-frame vertical PBH Poké Ball strip (0=closed, 1=half-open, 2=open). */
    fun loadBattleBallFrames(itemId: String): Array<TextureRegion>? {
        val slug = itemId.removePrefix("ITEM_").removeSuffix("_BALL").lowercase().ifBlank { "poke" }
        val key = if (slug == "pokeball") "poke" else slug
        battleBallCache[key]?.let { return it }
        val candidates = listOf("pack/sprites/battle_balls/$key.png", "pack/sprites/battle_balls/poke.png")
        for (path in candidates) {
            if (missingSprites.contains(path)) continue
            val f = Gdx.files.internal(path)
            if (!f.exists()) {
                missingSprites.add(path)
                continue
            }
            val tex = battleTextures.getOrPut(path) {
                Texture(f).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
            }
            val fw = tex.width.coerceAtLeast(1)
            val fh = (tex.height / 3).coerceAtLeast(1)
            val arr = Array(3) { i -> TextureRegion(tex, 0, i * fh, fw, fh.coerceAtMost(tex.height - i * fh)) }
            battleBallCache[key] = arr
            return arr
        }
        return null
    }

    /** Loads 4-frame vertical player trainer back-throw sprite (64x64 each). */
    fun loadTrainerBackFrames(avatarBase: String): Array<TextureRegion>? {
        val base = if (avatarBase == "may") "may" else "brendan"
        trainerBackCache[base]?.let { return it }
        val path = "pack/sprites/battle_trainers/${base}_back.png"
        if (missingSprites.contains(path)) return null
        val f = Gdx.files.internal(path)
        if (!f.exists()) {
            missingSprites.add(path)
            return null
        }
        val tex = battleTextures.getOrPut(path) {
            Texture(f).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        }
        val fw = tex.width.coerceAtLeast(1)
        val count = (tex.height / fw).coerceIn(1, 5)
        val arr = Array(count) { i -> TextureRegion(tex, 0, i * fw, fw, fw.coerceAtMost(tex.height - i * fw)) }
        trainerBackCache[base] = arr
        return arr
    }

    /** Loads native pixel-art battle FX frames from graphics/battle_anims/sprites/. */
    fun loadBattleFxFrames(key: String): Array<TextureRegion>? {
        if (!battleFxLoaded) {
            battleFxLoaded = true
            val mf = Gdx.files.internal("pack/sprites/battle_fx/battle_fx_manifest.json")
            if (mf.exists()) {
                try {
                    val root = JSONObject(mf.readString("UTF-8"))
                    root.keys().forEach { fxKey ->
                        val p = "pack/sprites/battle_fx/$fxKey.png"
                        val f = Gdx.files.internal(p)
                        if (!f.exists()) return@forEach
                        val obj = root.getJSONObject(fxKey)
                        val fw = obj.optInt("frameWidth", 16).coerceAtLeast(1)
                        val fh = obj.optInt("frameHeight", 16).coerceAtLeast(1)
                        val cnt = obj.optInt("frameCount", 1).coerceAtLeast(1)
                        val tex = battleTextures.getOrPut(p) {
                            Texture(f).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
                        }
                        battleFxCache[fxKey] = Array(cnt) { i ->
                            TextureRegion(tex, 0, i * fh, fw.coerceAtMost(tex.width), fh.coerceAtMost(tex.height - i * fh))
                        }
                    }
                } catch (_: Exception) {
                }
            }
        }
        return battleFxCache[key]
    }

    fun loadBattleBackground(envName: String): Texture? {
        val clean = envName.ifBlank { "tall_grass" }
        return loadCachedTexture("pack/battle_bg/$clean.png")
            ?: loadCachedTexture("pack/battle_bg/tall_grass.png")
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
                Texture(file).also {
                    it.setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
                    followerTextures[path] = it
                }
            } catch (_: Exception) {
                missingSprites.add(path)
                null
            }
        }
        return null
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
            // Defer GPU disposal until screen change so active UI actors never reference a disposed Texture.
            pendingDispose.add(eldest.next().value)
            eldest.remove()
        }
    }

    /** Safely frees deferred textures on screen transitions when previous Scene2D actors have been disposed. */
    fun flushPendingDisposals() {
        if (pendingDispose.isEmpty()) return
        pendingDispose.forEach { it.dispose() }
        pendingDispose.clear()
    }

    fun dispose() {
        flushPendingDisposals()
        followerCache.clear()
        followerTextures.values.forEach { it.dispose() }
        followerTextures.clear()
        battleBallCache.clear()
        trainerBackCache.clear()
        battleFxCache.clear()
        battleFxLoaded = false
        battleTextures.values.forEach { it.dispose() }
        battleTextures.clear()
        spriteCache.values.forEach { it.dispose() }
        spriteCache.clear()
        missingSprites.clear()
    }
}
