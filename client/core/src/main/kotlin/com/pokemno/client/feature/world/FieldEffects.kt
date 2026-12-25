package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.TextureRegion
import org.json.JSONObject
import pokemno.v1.Pokemno

/**
 * Loads and caches authentic overworld field effect sprite sheets exported from
 * vendor/Pokeemerald-Base-Hispana/graphics/field_effects/pics/.
 */
class FieldEffectAssets {
    private val textures = HashMap<String, Texture>()
    private val frames = HashMap<String, Array<TextureRegion>>()
    private var surfBlobRight: TextureRegion? = null
    private var brineyBoatRight: TextureRegion? = null

    init {
        loadAll()
    }

    private fun loadAll() {
        val manifestFile = Gdx.files.internal("pack/sprites/fx/fx_manifest.json")
        if (!manifestFile.exists()) return
        val root = JSONObject(manifestFile.readString("UTF-8"))
        root.keys().forEach { key ->
            val png = Gdx.files.internal("pack/sprites/fx/$key.png")
            if (!png.exists()) return@forEach
            val obj = root.getJSONObject(key)
            val fw = obj.optInt("frameWidth", 16).coerceAtLeast(1)
            val fh = obj.optInt("frameHeight", 16).coerceAtLeast(1)
            val count = obj.optInt("frameCount", 1).coerceAtLeast(1)
            val tex = Texture(png).apply {
                setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
            }
            textures[key] = tex
            val arr = Array(count) { i ->
                TextureRegion(tex, i * fw, 0, fw.coerceAtMost(tex.width - i * fw), fh.coerceAtMost(tex.height))
            }
            frames[key] = arr
            if (key == "surf_blob" && arr.size >= 3) {
                surfBlobRight = TextureRegion(arr[2]).apply { flip(true, false) }
            }
            if (key == "mr_brineys_boat" && arr.size >= 3) {
                brineyBoatRight = TextureRegion(arr[2]).apply { flip(true, false) }
            }
        }
    }

    fun getFrame(key: String, index: Int): TextureRegion? {
        val arr = frames[key] ?: return null
        if (arr.isEmpty()) return null
        return arr[index.coerceIn(0, arr.lastIndex)]
    }

    fun frameCount(key: String): Int = frames[key]?.size ?: 0

    fun getSurfBlob(facing: Pokemno.Direction): TextureRegion? {
        val arr = frames["surf_blob"] ?: return null
        return when (facing) {
            Pokemno.Direction.DIRECTION_UP -> arr.getOrNull(1) ?: arr[0]
            Pokemno.Direction.DIRECTION_LEFT -> arr.getOrNull(2) ?: arr[0]
            Pokemno.Direction.DIRECTION_RIGHT -> surfBlobRight ?: arr.getOrNull(2) ?: arr[0]
            else -> arr[0]
        }
    }

    fun getBoatRight(): TextureRegion? = brineyBoatRight ?: getFrame("mr_brineys_boat", 2)

    fun getShadowFrame(sizeKey: String): TextureRegion? =
        getFrame(sizeKey, 0) ?: getFrame("shadow_medium", 0)

    /** Returns frame 0 or 1 of the 11-emotion PBH follower emote strip (2 frames per emotion). */
    fun getFollowerEmoteFrame(emotion: String, frameOffset: Int): TextureRegion? {
        val base = when (emotion.lowercase()) {
            "happy" -> 0
            "neutral" -> 2
            "sad" -> 4
            "upset" -> 6
            "angry" -> 8
            "pensive" -> 10
            "love" -> 12
            "surprise" -> 14
            "curious" -> 16
            "music" -> 18
            "poisoned" -> 20
            else -> 0
        }
        return getFrame("follower_emotes", base + (frameOffset and 1))
            ?: getFrame("emote_heart", 0)
            ?: getFrame("exclamation", 0)
    }

    fun dispose() {
        textures.values.forEach { it.dispose() }
        textures.clear()
        frames.clear()
        surfBlobRight = null
        brineyBoatRight = null
    }
}

/** Transient animated ground/world particle placed at a tile coordinate. */
data class ActiveGroundFx(
    val kind: String,
    val tileX: Float,
    val tileY: Float,
    val facing: Pokemno.Direction = Pokemno.Direction.DIRECTION_DOWN,
    var age: Float = 0f,
    val duration: Float = 0.45f,
    val offsetX: Float = 0f,
    val offsetY: Float = 0f,
    val detail: String = "",
)
