package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.TextureRegion
import com.badlogic.gdx.math.GridPoint2
import com.badlogic.gdx.graphics.Pixmap
import org.json.JSONObject
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.Executors

data class NpcInfo(
    val id: String,
    val sprite: String,
    val name: String,
    val x: Int,
    val y: Int,
    val facing: String,
    val movementType: String = "",
    val action: String,
    val flagKey: String = "",
)

data class WarpInfo(
    val x: Int,
    val y: Int,
    val destMap: String,
)

data class ConnectionInfo(
    val map: String,
    val offset: Int,
    val direction: String,
)

data class FlySpotInfo(
    val x: Int,
    val y: Int,
)

data class SpriteMetrics(
    val frameWidth: Int,
    val frameHeight: Int,
    val frameCount: Int,
)

data class MapMeta(
    val mapId: String,
    val name: String,
    val music: String,
    val mapType: String,
    val width: Int,
    val height: Int,
    val hasWild: Boolean,
    val hasWater: Boolean,
    val isInterior: Boolean,
    val battleEnv: String,
    val connections: List<ConnectionInfo>,
    val npcs: List<NpcInfo>,
    val warps: List<WarpInfo>,
    val flySpot: FlySpotInfo? = null,
    val weather: String = "WEATHER_NONE",
    /** Exterior door tiles leading to MAP_TYPE_INDOOR maps; warm night lights are placed here. */
    val doorLights: List<GridPoint2> = emptyList(),
    val regionMapX: Int = -1,
    val regionMapY: Int = -1,
) {
    /** Real building maps (no borders/connections). Underground/underwater maps keep connection rendering. */
    val isBuilding: Boolean get() = mapType == "MAP_TYPE_INDOOR" || mapType == "MAP_TYPE_SECRET_BASE"
}

data class LoadedMapVisuals(
    val meta: MapMeta,
    val ground: Texture,
    val groundFrames: List<Texture>,
    val overhead: Texture,
    val border: Texture?,
)

class MapPack {
    private data class DecodedMapPixmaps(
        val groundFrames: List<Pixmap>,
        val overhead: Pixmap,
        val border: Pixmap?,
    ) {
        fun dispose() {
            groundFrames.forEach { it.dispose() }
            overhead.dispose()
            border?.dispose()
        }
    }

    val metas = HashMap<String, MapMeta>()
    val npcMetrics = HashMap<String, SpriteMetrics>()
    val followerMetrics = HashMap<Int, SpriteMetrics>()
    private val mapTextures = LinkedHashMap<String, LoadedMapVisuals>(24, 0.75f, true)
    private val maxLoadedMaps = 64
    private val npcTextures = HashMap<String, Texture>()
    private val npcFrames = HashMap<String, TextureRegion>()

    private val decodedQueue = ConcurrentHashMap<String, DecodedMapPixmaps>()
    private val inflightLoads = ConcurrentHashMap.newKeySet<String>()
    private val ioExecutor = Executors.newSingleThreadExecutor { r ->
        Thread(r, "pokemno-map-prefetch").apply { isDaemon = true }
    }

    init {
        loadMeta()
        loadSpriteManifest()
    }

    private fun loadMeta() {
        val f = Gdx.files.internal("pack/maps/maps_meta.json")
        if (!f.exists()) return
        val root = JSONObject(f.readString("UTF-8"))
        root.keys().forEach { mapId ->
            val obj = root.getJSONObject(mapId)
            val npcsArr = obj.optJSONArray("npcs")
            val npcs = mutableListOf<NpcInfo>()
            if (npcsArr != null) {
                for (i in 0 until npcsArr.length()) {
                    val n = npcsArr.getJSONObject(i)
                    npcs.add(
                        NpcInfo(
                            id = n.optString("id", "npc_$i"),
                            sprite = n.optString("sprite", "boy_1"),
                            name = n.optString("name", "Aldeano"),
                            x = n.optInt("x", 0),
                            y = n.optInt("y", 0),
                            facing = n.optString("facing", "down"),
                            movementType = n.optString("movementType", ""),
                            action = n.optString("action", "dialog"),
                            flagKey = n.optString("flagKey", ""),
                        ),
                    )
                }
            }
            val warpsArr = obj.optJSONArray("warps")
            val warps = mutableListOf<WarpInfo>()
            if (warpsArr != null) {
                for (i in 0 until warpsArr.length()) {
                    val w = warpsArr.getJSONObject(i)
                    warps.add(WarpInfo(w.optInt("x", 0), w.optInt("y", 0), w.optString("destMap", "")))
                }
            }
            val connArr = obj.optJSONArray("connections")
            val conns = mutableListOf<ConnectionInfo>()
            if (connArr != null) {
                for (i in 0 until connArr.length()) {
                    val c = connArr.getJSONObject(i)
                    conns.add(ConnectionInfo(c.optString("map", ""), c.optInt("offset", 0), c.optString("direction", "")))
                }
            }
            val flyObj = obj.optJSONObject("flySpot")
            val flySpot = if (flyObj != null) FlySpotInfo(flyObj.optInt("x", 0), flyObj.optInt("y", 0)) else null
            val interiorFlag = obj.optBoolean("isInterior", false)
            val doorArr = obj.optJSONArray("doorLights")
            val doorLights = mutableListOf<GridPoint2>()
            if (doorArr != null) {
                for (i in 0 until doorArr.length()) {
                    val d = doorArr.getJSONObject(i)
                    doorLights.add(GridPoint2(d.optInt("x", 0), d.optInt("y", 0)))
                }
            }
            metas[mapId] = MapMeta(
                mapId = mapId,
                name = obj.optString("name", mapId),
                music = obj.optString("music", ""),
                mapType = obj.optString("mapType", if (interiorFlag) "MAP_TYPE_INDOOR" else "MAP_TYPE_TOWN"),
                width = obj.optInt("width", 20),
                height = obj.optInt("height", 20),
                hasWild = obj.optBoolean("hasWild", false),
                hasWater = obj.optBoolean("hasWater", false),
                isInterior = obj.optBoolean("isInterior", false),
                battleEnv = obj.optString("battleEnv", "tall_grass"),
                connections = conns,
                npcs = npcs,
                warps = warps,
                flySpot = flySpot,
                weather = obj.optString("weather", "WEATHER_NONE"),
                doorLights = doorLights,
                regionMapX = obj.optInt("regionMapX", -1),
                regionMapY = obj.optInt("regionMapY", -1),
            )
        }
    }

    private fun loadSpriteManifest() {
        val f = Gdx.files.internal("pack/sprites/sprites_manifest.json")
        if (!f.exists()) return
        val root = JSONObject(f.readString("UTF-8"))
        root.optJSONObject("npcs")?.let { npcsObj ->
            npcsObj.keys().forEach { stem ->
                val m = npcsObj.getJSONObject(stem)
                npcMetrics[stem] = SpriteMetrics(m.optInt("frameWidth", 16), m.optInt("frameHeight", 32), m.optInt("frameCount", 1))
            }
        }
        root.optJSONObject("followers")?.let { folObj ->
            folObj.keys().forEach { key ->
                val dexId = key.toIntOrNull() ?: return@forEach
                val m = folObj.getJSONObject(key)
                followerMetrics[dexId] = SpriteMetrics(m.optInt("frameWidth", 32), m.optInt("frameHeight", 32), m.optInt("frameCount", 6))
            }
        }
    }

    fun prefetch(mapIds: Collection<String>) {
        for (mapId in mapIds) {
            if (mapTextures.containsKey(mapId) || decodedQueue.containsKey(mapId)) continue
            if (!metas.containsKey(mapId)) continue
            if (!inflightLoads.add(mapId)) continue
            ioExecutor.submit {
                try {
                    val gFile = Gdx.files.internal("pack/maps/$mapId/ground.png")
                    val oFile = Gdx.files.internal("pack/maps/$mapId/overhead.png")
                    if (!gFile.exists() || !oFile.exists()) return@submit
                    val frames = mutableListOf(Pixmap(gFile))
                    for (fi in 1..3) {
                        val af = Gdx.files.internal("pack/maps/$mapId/ground_f$fi.png")
                        if (af.exists()) frames.add(Pixmap(af))
                    }
                    val overhead = Pixmap(oFile)
                    val bFile = Gdx.files.internal("pack/maps/$mapId/border.png")
                    val border = if (bFile.exists()) Pixmap(bFile) else null
                    decodedQueue[mapId] = DecodedMapPixmaps(frames, overhead, border)
                } catch (_: Exception) {
                } finally {
                    inflightLoads.remove(mapId)
                }
            }
        }
    }

    /** Sube a GPU como máximo [maxPerFrame] mapas ya decodificados para evitar picos de frame. */
    fun pumpPreloaded(maxPerFrame: Int = 1) {
        var uploaded = 0
        val it = decodedQueue.keys.iterator()
        while (uploaded < maxPerFrame && it.hasNext()) {
            val mapId = it.next()
            val decoded = decodedQueue.remove(mapId) ?: continue
            if (mapTextures.containsKey(mapId)) {
                decoded.dispose()
                continue
            }
            val meta = metas[mapId]
            if (meta == null) {
                decoded.dispose()
                continue
            }
            uploadDecoded(mapId, meta, decoded)
            uploaded++
        }
    }

    private fun uploadDecoded(mapId: String, meta: MapMeta, decoded: DecodedMapPixmaps): LoadedMapVisuals {
        val frames = decoded.groundFrames.map { pm ->
            Texture(pm).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        }
        val overhead = Texture(decoded.overhead).apply {
            setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
        }
        val border = decoded.border?.let { pm ->
            Texture(pm).apply {
                setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
                setWrap(Texture.TextureWrap.Repeat, Texture.TextureWrap.Repeat)
            }
        }
        decoded.dispose()
        val loaded = LoadedMapVisuals(meta, frames.first(), frames, overhead, border)
        mapTextures[mapId] = loaded
        trimMapCache(mapId)
        return loaded
    }

    fun getVisuals(mapId: String): LoadedMapVisuals? {
        mapTextures[mapId]?.let { return it }
        val meta = metas[mapId] ?: return null
        decodedQueue.remove(mapId)?.let { return uploadDecoded(mapId, meta, it) }
        val gFile = Gdx.files.internal("pack/maps/$mapId/ground.png")
        val oFile = Gdx.files.internal("pack/maps/$mapId/overhead.png")
        if (!gFile.exists() || !oFile.exists()) return null

        val ground = Texture(gFile).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        val frames = mutableListOf(ground)
        for (fi in 1..3) {
            val af = Gdx.files.internal("pack/maps/$mapId/ground_f$fi.png")
            if (af.exists()) {
                frames.add(Texture(af).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) })
            }
        }
        val overhead = Texture(oFile).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        val bFile = Gdx.files.internal("pack/maps/$mapId/border.png")
        val border = if (bFile.exists()) {
            Texture(bFile).apply {
                setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
                setWrap(Texture.TextureWrap.Repeat, Texture.TextureWrap.Repeat)
            }
        } else null

        val loaded = LoadedMapVisuals(meta, ground, frames, overhead, border)
        mapTextures[mapId] = loaded
        trimMapCache(mapId)
        return loaded
    }

    private fun trimMapCache(keepMapId: String) {
        while (mapTextures.size > maxLoadedMaps) {
            val it = mapTextures.entries.iterator()
            if (!it.hasNext()) break
            val entry = it.next()
            if (entry.key == keepMapId) break
            entry.value.groundFrames.forEach { t -> t.dispose() }
            entry.value.overhead.dispose()
            entry.value.border?.dispose()
            it.remove()
        }
    }

    fun getNpcTexture(spriteName: String): Texture? {
        npcTextures[spriteName]?.let { return it }
        val f = Gdx.files.internal("pack/sprites/npcs/$spriteName.png")
        if (!f.exists()) return null
        val tex = Texture(f).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        npcTextures[spriteName] = tex
        return tex
    }

    fun getNpcFrame(spriteName: String, facing: String): TextureRegion? {
        val key = "$spriteName:$facing"
        npcFrames[key]?.let { return it }
        val tex = getNpcTexture(spriteName) ?: return null
        val metrics = npcMetrics[spriteName]
        val frameW = (metrics?.frameWidth ?: 16).coerceIn(1, tex.width)
        val frameH = (metrics?.frameHeight ?: tex.height.coerceAtMost(32)).coerceIn(1, tex.height)
        val count = (tex.width / frameW).coerceAtLeast(1)
        val idx = when (facing) {
            "up" -> if (count > 1) 1 else 0
            "left", "right" -> if (count > 2) 2 else 0
            else -> 0
        }
        val region = TextureRegion(tex, idx * frameW, 0, frameW, frameH)
        if (facing == "right" && count > 2) region.flip(true, false)
        npcFrames[key] = region
        return region
    }

    fun dispose() {
        mapTextures.values.forEach { mv ->
            mv.groundFrames.forEach { it.dispose() }
            mv.overhead.dispose()
            mv.border?.dispose()
        }
        mapTextures.clear()
        npcFrames.clear()
        npcTextures.values.forEach { it.dispose() }
        npcTextures.clear()
        ioExecutor.shutdownNow()
        decodedQueue.values.forEach { it.dispose() }
        decodedQueue.clear()
        inflightLoads.clear()
    }
}
