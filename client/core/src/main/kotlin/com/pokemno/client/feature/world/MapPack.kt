package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.TextureRegion
import com.badlogic.gdx.math.GridPoint2
import com.badlogic.gdx.graphics.Pixmap
import org.json.JSONObject
import java.util.Base64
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
    val patrolPath: List<GridPoint2> = emptyList(),
    val patrolStepMs: Int = 267,
    val patrolPauseMs: Int = 0,
    val patrolPhaseMs: Int = 0,
)

data class WarpInfo(
    val x: Int,
    val y: Int,
    val destMap: String,
)

data class DoorInfo(
    val x: Int,
    val y: Int,
    val sprite: String,
    val size: Int = 1,
    val sound: String = "normal",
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
    val animFrameSec: Float = 0.26f,
    val behaviors: ByteArray = ByteArray(0),
    /** Exterior door tiles leading to MAP_TYPE_INDOOR maps; warm night lights are placed here. */
    val doorLights: List<GridPoint2> = emptyList(),
    val doors: List<DoorInfo> = emptyList(),
    val regionMapX: Int = -1,
    val regionMapY: Int = -1,
) {
    /** Real building maps (no borders/connections). Underground/underwater maps keep connection rendering. */
    val isBuilding: Boolean get() = mapType == "MAP_TYPE_INDOOR" || mapType == "MAP_TYPE_SECRET_BASE"

    fun behaviorAt(x: Int, y: Int): Int {
        if (x < 0 || y < 0 || x >= width || y >= height) return 0
        val idx = y * width + x
        return if (idx in behaviors.indices) (behaviors[idx].toInt() and 0xFF) else 0
    }

    fun hasNearBehavior(cx: Int, cy: Int, mb: Int, radius: Int): Boolean {
        val r = radius.coerceIn(1, 6)
        for (dy in -r..r) {
            for (dx in -r..r) {
                if (behaviorAt(cx + dx, cy + dy) == mb) return true
            }
        }
        return false
    }

    /** True for water, puddles, ice, and under-bridge reflective tiles (PBH reflection behaviors). */
    fun isReflectiveAt(x: Int, y: Int): Boolean = when (behaviorAt(x, y)) {
        16, 18, 20, 21, 22, 23, 32, 38, 43 -> true
        else -> false
    }

    /** Ground FX key for a walking entity (used for follower terrain effects). */
    fun groundFxAt(x: Int, y: Int): String = when (behaviorAt(x, y)) {
        3, 9 -> "long_grass"
        2 -> "tall_grass"
        36 -> "ash"
        6 -> "deep_sand"
        33 -> "sand"
        22, 23 -> "splash"
        40 -> "hot_springs"
        else -> ""
    }
}

data class LoadedMapVisuals(
    val meta: MapMeta,
    val ground: Texture,
    val groundFrames: List<Texture>,
    val overhead: Texture,
    val overheadFrames: List<Texture>,
    val border: Texture?,
)

class MapPack {
    private data class DecodedMapPixmaps(
        val groundFrames: List<Pixmap>,
        val overheadFrames: List<Pixmap>,
        val border: Pixmap?,
    ) {
        fun dispose() {
            groundFrames.forEach { it.dispose() }
            overheadFrames.forEach { it.dispose() }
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
    private val doorTextures = HashMap<String, Texture>()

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
                    val patrolArr = n.optJSONArray("patrolPath")
                    val patrol = if (patrolArr != null && patrolArr.length() >= 2) {
                        List(patrolArr.length()) { pi ->
                            val pt = patrolArr.getJSONArray(pi)
                            GridPoint2(pt.getInt(0), pt.getInt(1))
                        }
                    } else emptyList()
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
                            patrolPath = patrol,
                            patrolStepMs = n.optInt("patrolStepMs", 267),
                            patrolPauseMs = n.optInt("patrolPauseMs", 0),
                            patrolPhaseMs = n.optInt("patrolPhaseMs", 0),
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
            val doorsArr = obj.optJSONArray("doors")
            val doors = mutableListOf<DoorInfo>()
            if (doorsArr != null) {
                for (i in 0 until doorsArr.length()) {
                    val d = doorsArr.getJSONObject(i)
                    doors.add(
                        DoorInfo(
                            x = d.optInt("x", 0),
                            y = d.optInt("y", 0),
                            sprite = d.optString("sprite", ""),
                            size = d.optInt("size", 1).coerceIn(1, 2),
                            sound = d.optString("sound", "normal"),
                        ),
                    )
                }
            }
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
                animFrameSec = obj.optDouble("animFrameSec", 0.26).toFloat().coerceIn(0.04f, 0.50f),
                behaviors = obj.optString("behaviorsB64", "").let { b64 ->
                    if (b64.isBlank()) ByteArray(0) else try {
                        Base64.getDecoder().decode(b64)
                    } catch (_: Exception) {
                        ByteArray(0)
                    }
                },
                doorLights = doorLights,
                doors = doors,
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
                    for (fi in 1..7) {
                        val af = Gdx.files.internal("pack/maps/$mapId/ground_f$fi.png")
                        if (!af.exists()) break
                        frames.add(Pixmap(af))
                    }
                    val overheadFrames = mutableListOf(Pixmap(oFile))
                    for (fi in 1..7) {
                        val of = Gdx.files.internal("pack/maps/$mapId/overhead_f$fi.png")
                        if (!of.exists()) break
                        overheadFrames.add(Pixmap(of))
                    }
                    val bFile = Gdx.files.internal("pack/maps/$mapId/border.png")
                    val border = if (bFile.exists()) Pixmap(bFile) else null
                    decodedQueue[mapId] = DecodedMapPixmaps(frames, overheadFrames, border)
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
        val overheadFrames = decoded.overheadFrames.map { pm ->
            Texture(pm).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        }
        val border = decoded.border?.let { pm ->
            Texture(pm).apply {
                setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
                setWrap(Texture.TextureWrap.Repeat, Texture.TextureWrap.Repeat)
            }
        }
        decoded.dispose()
        val loaded = LoadedMapVisuals(meta, frames.first(), frames, overheadFrames.first(), overheadFrames, border)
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
        for (fi in 1..7) {
            val af = Gdx.files.internal("pack/maps/$mapId/ground_f$fi.png")
            if (!af.exists()) break
            frames.add(Texture(af).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) })
        }
        val overhead = Texture(oFile).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        val overheadFrames = mutableListOf(overhead)
        for (fi in 1..7) {
            val of = Gdx.files.internal("pack/maps/$mapId/overhead_f$fi.png")
            if (!of.exists()) break
            overheadFrames.add(Texture(of).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) })
        }
        val bFile = Gdx.files.internal("pack/maps/$mapId/border.png")
        val border = if (bFile.exists()) {
            Texture(bFile).apply {
                setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
                setWrap(Texture.TextureWrap.Repeat, Texture.TextureWrap.Repeat)
            }
        } else null

        val loaded = LoadedMapVisuals(meta, ground, frames, overhead, overheadFrames, border)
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
            entry.value.overheadFrames.forEach { t -> t.dispose() }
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

    fun getNpcFrame(spriteName: String, facing: String, walkPhase: Int = 0): TextureRegion? {
        val phase = walkPhase.coerceIn(0, 2)
        val key = "$spriteName:$facing:$phase"
        npcFrames[key]?.let { return it }
        val tex = getNpcTexture(spriteName) ?: return null
        val metrics = npcMetrics[spriteName]
        val frameW = (metrics?.frameWidth ?: 16).coerceIn(1, tex.width)
        val frameH = (metrics?.frameHeight ?: tex.height.coerceAtMost(32)).coerceIn(1, tex.height)
        val count = (tex.width / frameW).coerceAtLeast(1)

        var flipX = false
        val idx = when {
            count >= 9 -> {
                when (facing) {
                    "up" -> when (phase) { 1 -> 5; 2 -> 6; else -> 1 }
                    "left" -> when (phase) { 1 -> 7; 2 -> 8; else -> 2 }
                    "right" -> {
                        flipX = true
                        when (phase) { 1 -> 7; 2 -> 8; else -> 2 }
                    }
                    else -> when (phase) { 1 -> 3; 2 -> 4; else -> 0 }
                }
            }
            count == 6 -> {
                val step = if (phase > 0) 1 else 0
                when (facing) {
                    "up" -> 2 + step
                    "left" -> 4 + step
                    "right" -> { flipX = true; 4 + step }
                    else -> step
                }
            }
            count == 4 && spriteName in setOf("groudon", "kyogre") -> {
                if (phase > 0) 1 else 0
            }
            else -> {
                when (facing) {
                    "up" -> if (count > 1) 1 else 0
                    "left" -> if (count > 2) 2 else 0
                    "right" -> {
                        if (count > 2) { flipX = true; 2 } else 0
                    }
                    else -> 0
                }
            }
        }
        val region = TextureRegion(tex, idx.coerceIn(0, count - 1) * frameW, 0, frameW, frameH)
        if (flipX) region.flip(true, false)
        npcFrames[key] = region
        return region
    }

    /** Returns an exact raw frame index from an NPC/object sheet (e.g. cuttable_tree 0..3, breakable_rock 0..3, nurse bow 3). */
    fun getNpcRawFrame(spriteName: String, rawIndex: Int): TextureRegion? {
        val key = "$spriteName:raw:$rawIndex"
        npcFrames[key]?.let { return it }
        val tex = getNpcTexture(spriteName) ?: return null
        val metrics = npcMetrics[spriteName]
        val frameW = (metrics?.frameWidth ?: 16).coerceIn(1, tex.width)
        val frameH = (metrics?.frameHeight ?: tex.height.coerceAtMost(32)).coerceIn(1, tex.height)
        val count = (tex.width / frameW).coerceAtLeast(1)
        val idx = rawIndex.coerceIn(0, count - 1)
        val region = TextureRegion(tex, idx * frameW, 0, frameW, frameH)
        npcFrames[key] = region
        return region
    }

    fun getDoorFrame(spriteName: String, size: Int, frameIdx: Int): TextureRegion? {
        if (spriteName.isBlank()) return null
        val tex = doorTextures.getOrPut(spriteName) {
            val f = Gdx.files.internal("pack/sprites/doors/$spriteName.png")
            if (!f.exists()) return null
            Texture(f).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        }
        val frameW = (16 * size).coerceIn(1, tex.width)
        val count = (tex.width / frameW).coerceAtLeast(1)
        val idx = frameIdx.coerceIn(0, count - 1)
        return TextureRegion(tex, idx * frameW, 0, frameW, tex.height)
    }

    fun dispose() {
        mapTextures.values.forEach { mv ->
            mv.groundFrames.forEach { it.dispose() }
            mv.overheadFrames.forEach { it.dispose() }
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
        doorTextures.values.forEach { it.dispose() }
        doorTextures.clear()
    }
}
