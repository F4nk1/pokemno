package com.pokemno.client.app

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.TextureRegion
import com.pokemno.client.feature.world.MapPack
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
        spriteCache.values.forEach { it.dispose() }
        spriteCache.clear()
        missingSprites.clear()
    }
}
