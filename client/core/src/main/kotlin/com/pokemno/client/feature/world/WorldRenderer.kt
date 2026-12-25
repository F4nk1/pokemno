package com.pokemno.client.feature.world

import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.OrthographicCamera
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.BitmapFont
import com.badlogic.gdx.graphics.g2d.GlyphLayout
import com.badlogic.gdx.utils.viewport.Viewport
import com.pokemno.client.app.AppServices
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno
import java.time.LocalTime
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.atan2
import kotlin.math.hypot
import kotlin.math.sin

/** Renders the Hoenn tilemap, connected maps, entities, followers, shadows, decals, nameplates, and daylight tint. */
internal class WorldRenderer(
    services: AppServices,
    private val rt: WorldRuntimeState,
    private val cutscenes: WorldCutscenes,
    private val worldCamera: OrthographicCamera,
    private val worldViewport: Viewport,
    private val lighting: WorldLightingRenderer,
    private val weather: WorldWeatherRenderer,
) {
    private val batch = services.batch
    private val state = services.state
    private val maps = services.maps
    private val avatars = services.avatars
    private val fieldFx = services.fieldFx
    private val assets = services.assets

    val mapScale = 3f
    val tileSize = 16f * mapScale

    private val worldFont: BitmapFont = services.skin.getFont("tiny-font")
    private val glyphLayout = GlyphLayout()
    private val pixelTex: Texture = Pixmap(1, 1, Pixmap.Format.RGBA8888).let { pm ->
        pm.setColor(Color.WHITE)
        pm.fill()
        Texture(pm).also { pm.dispose() }
    }

    private data class DrawableEntity(val sortY: Float, val draw: () -> Unit)
    private data class PendingNameplate(val text: String, val cx: Float, val y: Float, val color: Color)
    private data class MapPlacement(
        val mapId: String,
        val tileOffX: Int,
        val tileOffY: Int,
        val depth: Int,
    )

    private data class BorderSource(
        val mapId: String,
        val border: Texture,
        val minX: Float,
        val minY: Float,
        val maxX: Float,
        val maxY: Float,
    )

    private val nameplates = ArrayList<PendingNameplate>()
    private val ambient = Color(1f, 1f, 1f, 1f)
    private var ambientReady = false
    private var lastMapId: String = ""
    private var lastOutdoors: Boolean = true
    private var cachedNeighborhoodMapId: String = ""
    private var cachedNeighborhood: List<MapPlacement> = emptyList()
    private var doorGlow = 0f
    private val lights = ArrayList<WorldLight>()
    private val lightPool = ArrayList<WorldLight>()

    /** Draws ground, entities, followers and overhead. Nameplates are deferred to [renderNameplates]. */
    fun renderWorld(mapW: Int, mapH: Int) {
        maps.pumpPreloaded(1)
        val neighborhood = getNeighborhood(state.mapId)
        val camHalfW = worldCamera.viewportWidth / 2f + tileSize * 2f
        val camHalfH = worldCamera.viewportHeight / 2f + tileSize * 2f
        val camMinX = worldCamera.position.x - camHalfW
        val camMaxX = worldCamera.position.x + camHalfW
        val camMinY = worldCamera.position.y - camHalfH
        val camMaxY = worldCamera.position.y + camHalfH

        val loaded = ArrayList<Pair<MapPlacement, LoadedMapVisuals>>(neighborhood.size)
        for (p in neighborhood) {
            val v = maps.getVisuals(p.mapId) ?: continue
            loaded.add(p to v)
        }

        worldViewport.apply()
        batch.color = Color.WHITE
        batch.setBlendFunction(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        batch.projectionMatrix = worldCamera.combined
        batch.begin()

        // 1. Bordes deterministas por mapa más cercano (independiente de state.mapId, sin flips ni overdraw).
        val borderSources = ArrayList<BorderSource>(loaded.size)
        for ((p, vis) in loaded) {
            val bTex = vis.border ?: continue
            if (vis.meta.isBuilding) continue
            val pxX = p.tileOffX * tileSize
            val pxY = (mapH - (p.tileOffY + vis.meta.height)) * tileSize
            borderSources.add(
                BorderSource(
                    mapId = p.mapId,
                    border = bTex,
                    minX = pxX,
                    minY = pxY,
                    maxX = pxX + vis.meta.width * tileSize,
                    maxY = pxY + vis.meta.height * tileSize,
                ),
            )
        }
        if (borderSources.isNotEmpty()) {
            val bw = borderSources[0].border.width * mapScale
            val bh = borderSources[0].border.height * mapScale
            val gx0 = kotlin.math.floor(camMinX / bw).toInt()
            val gx1 = kotlin.math.ceil(camMaxX / bw).toInt() - 1
            val gy0 = kotlin.math.floor(camMinY / bh).toInt()
            val gy1 = kotlin.math.ceil(camMaxY / bh).toInt() - 1
            for (gy in gy0..gy1) {
                val cy = gy * bh + bh * 0.5f
                for (gx in gx0..gx1) {
                    val cx = gx * bw + bw * 0.5f
                    var best = borderSources[0]
                    var bestDistSq = Float.POSITIVE_INFINITY
                    for (s in borderSources) {
                        val dx = when {
                            cx < s.minX -> s.minX - cx
                            cx > s.maxX -> cx - s.maxX
                            else -> 0f
                        }
                        val dy = when {
                            cy < s.minY -> s.minY - cy
                            cy > s.maxY -> cy - s.maxY
                            else -> 0f
                        }
                        val dSq = dx * dx + dy * dy + if (dx > 0f) 1e9f else 0f
                        if (dSq < bestDistSq - 1f || (kotlin.math.abs(dSq - bestDistSq) <= 1f && s.mapId < best.mapId)) {
                            bestDistSq = dSq
                            best = s
                        }
                    }
                    batch.draw(best.border, gx * bw, gy * bh, bw, bh)
                }
            }
        }

        // 2. Capas ground de todos los mapas visibles en cámara.
        for ((p, vis) in loaded) {
            val pxX = p.tileOffX * tileSize
            val pxY = (mapH - (p.tileOffY + vis.meta.height)) * tileSize
            val mw = vis.meta.width * tileSize
            val mh = vis.meta.height * tileSize
            if (pxX + mw < camMinX || pxX > camMaxX || pxY + mh < camMinY || pxY > camMaxY) continue
            val mapAnimFrame = (rt.tileAnimTime / vis.meta.animFrameSec.coerceAtLeast(0.04f)).toInt()
            batch.draw(vis.groundFrames[mapAnimFrame % vis.groundFrames.size], pxX, pxY, mw, mh)
        }

        renderGroundDecals(mapH)
        renderGymPuzzleOverlay(mapH)
        renderWaterReflections(mapH)
        renderActiveDoor(mapH)

        // 3. Entidades (NPCs de todo el vecindario visible + jugadores + seguidor + efectos).
        val entities = mutableListOf<DrawableEntity>()
        nameplates.clear()
        for ((p, vis) in loaded) {
            val pxX = p.tileOffX * tileSize
            val pxY = (mapH - (p.tileOffY + vis.meta.height)) * tileSize
            val mw = vis.meta.width * tileSize
            val mh = vis.meta.height * tileSize
            if (pxX + mw < camMinX || pxX > camMaxX || pxY + mh < camMinY || pxY > camMaxY) continue
            collectNpcEntities(vis, mapH, p.tileOffX, p.tileOffY, entities, nameplates)
        }
        collectRemotePlayerEntities(mapH, entities, nameplates)
        collectSelfAndFollowerEntities(mapH, entities, nameplates)
        collectOverlayGroundEffects(mapH, entities)

        entities.sortBy { it.sortY }
        entities.forEach { it.draw() }

        // 4. Capas overhead de todos los mapas visibles.
        for ((p, vis) in loaded) {
            val pxX = p.tileOffX * tileSize
            val pxY = (mapH - (p.tileOffY + vis.meta.height)) * tileSize
            val mw = vis.meta.width * tileSize
            val mh = vis.meta.height * tileSize
            if (pxX + mw < camMinX || pxX > camMaxX || pxY + mh < camMinY || pxY > camMaxY) continue
            val mapAnimFrame = (rt.tileAnimTime / vis.meta.animFrameSec.coerceAtLeast(0.04f)).toInt()
            batch.draw(vis.overheadFrames[mapAnimFrame % vis.overheadFrames.size], pxX, pxY, mw, mh)
        }
        batch.end()
    }

    private fun obtainLight(i: Int): WorldLight {
        while (lightPool.size <= i) lightPool.add(WorldLight())
        return lightPool[i]
    }

    private fun phaseProgress(dayPhase: String): Float {
        val now = LocalTime.now()
        val hour = now.hour + now.minute / 60f + now.second / 3600f
        return when (dayPhase) {
            "dawn" -> if (hour in 5f..7f) (hour - 5f) / 2f else 0f
            "day" -> if (hour in 7f..18f) (hour - 7f) / 11f else 0f
            "dusk" -> if (hour in 18f..20f) (hour - 18f) / 2f else 0f
            "night" -> when {
                hour >= 20f -> ((hour - 20f) / 9f).coerceIn(0f, 1f)
                hour < 5f -> ((hour + 4f) / 9f).coerceIn(0f, 1f)
                else -> 0f
            }
            else -> 0f
        }
    }

    /** Resolves the ambient color/lights for the current map and runs lightmap + multiplicative composite. */
    fun renderLighting(mapH: Int, delta: Float) {
        val vis = maps.getVisuals(state.mapId)
        val meta = vis?.meta
        val mapType = meta?.mapType ?: "MAP_TYPE_TOWN"
        val weatherName = meta?.weather ?: "WEATHER_NONE"
        val outdoors = LightingProfile.isOutdoors(mapType)
        val isDewfordGym = LightingProfile.isDewfordGym(state.mapId)
        val dewfordLightLevel = if (isDewfordGym) LightingProfile.dewfordLightLevel(state.hiddenFlags) else LightingProfile.DEWFORD_MAX_LIGHT_LEVEL
        val dewfordDark = isDewfordGym && dewfordLightLevel < LightingProfile.DEWFORD_MAX_LIGHT_LEVEL
        val target = if (dewfordDark) {
            LightingProfile.dewfordAmbientColor(dewfordLightLevel)
        } else {
            LightingProfile.resolveAmbientColor(
                mapType,
                state.dayPhase,
                phaseProgress(state.dayPhase),
                LightingProfile.isDarkCave(state.mapId),
            )
        }
        val shade = weather.ambientScale(weatherName)
        target.r *= shade; target.g *= shade; target.b *= shade

        val glowTarget = if (outdoors) when (state.dayPhase) { "night" -> 1f; "dusk" -> 0.7f; else -> 0f } else 0f
        val mapChanged = state.mapId != lastMapId
        if (!ambientReady || (mapChanged && (outdoors != lastOutdoors || isDewfordGym))) {
            ambient.set(target)
            doorGlow = glowTarget
            ambientReady = true
        } else {
            LightingProfile.smooth(ambient, target, delta)
            doorGlow += (glowTarget - doorGlow) * (1f - kotlin.math.exp(-3f * delta.coerceAtLeast(0f)))
        }
        lastMapId = state.mapId
        lastOutdoors = outdoors

        lights.clear()
        var n = 0
        if (doorGlow > 0.02f) {
            val halfW = worldCamera.viewportWidth / 2f + tileSize * 4f
            val halfH = worldCamera.viewportHeight / 2f + tileSize * 4f
            for (p in getNeighborhood(state.mapId)) {
                val pm = maps.metas[p.mapId] ?: continue
                for (d in pm.doorLights) {
                    val lx = (p.tileOffX + d.x) * tileSize + tileSize / 2f
                    val ly = (mapH - 1 - (p.tileOffY + d.y)) * tileSize + tileSize / 2f
                    if (kotlin.math.abs(lx - worldCamera.position.x) > halfW || kotlin.math.abs(ly - worldCamera.position.y) > halfH) continue
                    val l = obtainLight(n++)
                    l.x = lx; l.y = ly; l.radius = tileSize * 3.2f
                    l.r = 1f; l.g = 0.82f; l.b = 0.52f; l.intensity = 0.85f * doorGlow
                    lights.add(l)
                }
            }
        }
        if (mapType == "MAP_TYPE_UNDERGROUND") {
            val dark = LightingProfile.isDarkCave(state.mapId)
            val l = obtainLight(n++)
            l.x = rt.playerStep.renderX * tileSize + tileSize / 2f
            l.y = (mapH - 1 - rt.playerStep.renderY) * tileSize + tileSize / 2f
            val baseRad = if (dark) 4.2f else 5.5f
            val boost = if (dark && rt.flashMapId == state.mapId) rt.flashLightBoost * 5.3f else 0f
            l.radius = tileSize * (baseRad + boost)
            l.r = 1f; l.g = 0.95f; l.b = 0.80f; l.intensity = if (dark) 0.95f else 0.6f
            lights.add(l)
        } else if (dewfordDark) {
            val l = obtainLight(n++)
            l.x = rt.playerStep.renderX * tileSize + tileSize / 2f
            l.y = (mapH - 1 - rt.playerStep.renderY) * tileSize + tileSize / 2f
            l.radius = tileSize * LightingProfile.dewfordLightRadiusTiles(dewfordLightLevel)
            l.r = 1f; l.g = 0.96f; l.b = 0.86f; l.intensity = 0.98f
            lights.add(l)
        }

        if (!outdoors && !dewfordDark && mapType != "MAP_TYPE_UNDERGROUND" && mapType != "MAP_TYPE_UNDERWATER" && lights.isEmpty()) return
        if (lights.isEmpty() && ambient.r > 0.99f && ambient.g > 0.99f && ambient.b > 0.99f) return
        lighting.renderLightmap(batch, worldCamera, ambient, lights)
        lighting.composite(batch, worldViewport)
    }

    private fun renderActiveDoor(mapH: Int) {
        val door = rt.activeDoor ?: return
        if (door.mapId != state.mapId) return
        val reg = maps.getDoorFrame(door.sprite, door.size, door.currentFrameIndex()) ?: return
        val dx = door.x * tileSize
        val dy = (mapH - 1 - door.y) * tileSize
        batch.draw(reg, dx, dy, door.size * tileSize, 2f * tileSize)
    }

    /** Weather particles; drawn after the lightmap so rain/ash/fog are not darkened. */
    fun renderWeather(delta: Float) {
        val w = maps.getVisuals(state.mapId)?.meta?.weather ?: "WEATHER_NONE"
        weather.render(batch, worldViewport, w, delta)
    }

    /** Nameplates are drawn after lighting so they are immune to darkness. */
    fun renderNameplates() {
        if (nameplates.isEmpty()) return
        worldViewport.apply()
        batch.projectionMatrix = worldCamera.combined
        batch.color = Color.WHITE
        batch.begin()
        nameplates.forEach { np -> drawNameplate(np.text, np.cx, np.y, np.color) }
        batch.end()
    }

    private fun drawOverlayLine(x1: Float, y1: Float, x2: Float, y2: Float, thickness: Float) {
        val dx = x2 - x1
        val dy = y2 - y1
        val len = hypot(dx, dy)
        if (len <= 0.01f) return
        val angleDeg = (atan2(dy.toDouble(), dx.toDouble()) * 180.0 / PI).toFloat()
        batch.draw(
            pixelTex,
            x1,
            y1 - thickness * 0.5f,
            0f,
            thickness * 0.5f,
            len,
            thickness,
            1f,
            1f,
            angleDeg,
            0,
            0,
            1,
            1,
            false,
            false,
        )
    }

    /** Renders lightweight visual cues for Mauville electric barriers/switches and Sootopolis 1F cracked ice/stairs. */
    private fun renderGymPuzzleOverlay(mapH: Int) {
        if (state.mapId != MAUVILLE_GYM_MAP_ID && state.mapId != SOOTOPOLIS_GYM_1F_MAP_ID) return
        val overlay = parseGymPuzzleOverlay(state.mapId, state.hiddenFlags)
        if (overlay.isEmpty) return

        val pulse = 0.5f + 0.5f * sin(rt.tileAnimTime * 9.0f)
        val slowPulse = 0.5f + 0.5f * sin(rt.tileAnimTime * 4.2f)

        // Mauville Gym: floor switches + pulsing electric barriers.
        for ((pos, pressed) in overlay.mauvilleSwitches) {
            val (tx, ty) = pos
            val x = tx * tileSize
            val y = (mapH - 1 - ty) * tileSize
            val pad = tileSize * 0.14f
            val border = tileSize * 0.07f
            if (pressed) {
                batch.setColor(0.20f, 0.92f, 0.48f, 0.22f + 0.12f * slowPulse)
            } else {
                batch.setColor(0.98f, 0.72f, 0.18f, 0.24f + 0.16f * slowPulse)
            }
            batch.draw(pixelTex, x + pad, y + pad, tileSize - pad * 2f, tileSize - pad * 2f)
            if (pressed) {
                batch.setColor(0.28f, 1.0f, 0.56f, 0.78f)
            } else {
                batch.setColor(1.0f, 0.82f, 0.26f, 0.85f)
            }
            batch.draw(pixelTex, x + pad, y + pad, tileSize - pad * 2f, border)
            batch.draw(pixelTex, x + pad, y + tileSize - pad - border, tileSize - pad * 2f, border)
            batch.draw(pixelTex, x + pad, y + pad, border, tileSize - pad * 2f)
            batch.draw(pixelTex, x + tileSize - pad - border, y + pad, border, tileSize - pad * 2f)
        }

        for (pos in overlay.mauvilleActiveBarriers) {
            val (tx, ty) = pos
            val x = tx * tileSize
            val y = (mapH - 1 - ty) * tileSize
            val hasVertNeighbor = (tx to (ty - 1)) in overlay.mauvilleActiveBarriers ||
                (tx to (ty + 1)) in overlay.mauvilleActiveBarriers
            val hasHorizNeighbor = ((tx - 1) to ty) in overlay.mauvilleActiveBarriers ||
                ((tx + 1) to ty) in overlay.mauvilleActiveBarriers
            val vertical = hasVertNeighbor && !hasHorizNeighbor
            val jitter = sin(rt.tileAnimTime * 24f + tx * 1.7f + ty * 2.3f) * (tileSize * 0.05f)

            if (vertical) {
                val glowW = tileSize * (0.44f + 0.12f * pulse)
                val coreW = tileSize * 0.14f
                batch.setColor(0.18f, 0.88f, 1.0f, 0.34f + 0.22f * pulse)
                batch.draw(pixelTex, x + (tileSize - glowW) * 0.5f, y, glowW, tileSize)
                batch.setColor(1.0f, 0.94f, 0.42f, 0.82f + 0.16f * pulse)
                batch.draw(pixelTex, x + (tileSize - coreW) * 0.5f + jitter * 0.5f, y, coreW, tileSize)
                batch.setColor(1.0f, 1.0f, 0.92f, 0.90f)
                drawOverlayLine(
                    x + tileSize * 0.5f - jitter,
                    y + tileSize * 0.12f,
                    x + tileSize * 0.5f + jitter,
                    y + tileSize * 0.88f,
                    tileSize * 0.055f,
                )
            } else {
                val glowH = tileSize * (0.44f + 0.12f * pulse)
                val coreH = tileSize * 0.14f
                batch.setColor(0.18f, 0.88f, 1.0f, 0.34f + 0.22f * pulse)
                batch.draw(pixelTex, x, y + (tileSize - glowH) * 0.5f, tileSize, glowH)
                batch.setColor(1.0f, 0.94f, 0.42f, 0.82f + 0.16f * pulse)
                batch.draw(pixelTex, x, y + (tileSize - coreH) * 0.5f + jitter * 0.5f, tileSize, coreH)
                batch.setColor(1.0f, 1.0f, 0.92f, 0.90f)
                drawOverlayLine(
                    x + tileSize * 0.12f,
                    y + tileSize * 0.5f - jitter,
                    x + tileSize * 0.88f,
                    y + tileSize * 0.5f + jitter,
                    tileSize * 0.055f,
                )
            }
        }

        // Sootopolis Gym 1F: cracked thin-ice tiles + unlocked stairway highlight.
        for ((tx, ty) in overlay.sootopolisCrackedIce) {
            val x = tx * tileSize
            val y = (mapH - 1 - ty) * tileSize
            val cx = x + tileSize * 0.5f
            val cy = y + tileSize * 0.5f

            batch.setColor(0.16f, 0.34f, 0.58f, 0.22f)
            batch.draw(pixelTex, x + 2f, y + 2f, tileSize - 4f, tileSize - 4f)

            val darkThick = tileSize * 0.065f
            val lightThick = tileSize * 0.032f
            val branches = arrayOf(
                floatArrayOf(x + tileSize * 0.14f, y + tileSize * 0.78f, cx - tileSize * 0.04f, cy + tileSize * 0.06f),
                floatArrayOf(cx - tileSize * 0.04f, cy + tileSize * 0.06f, x + tileSize * 0.84f, y + tileSize * 0.66f),
                floatArrayOf(cx - tileSize * 0.04f, cy + tileSize * 0.06f, x + tileSize * 0.22f, y + tileSize * 0.18f),
                floatArrayOf(cx + tileSize * 0.08f, cy - tileSize * 0.04f, x + tileSize * 0.78f, y + tileSize * 0.20f),
            )
            batch.setColor(0.08f, 0.20f, 0.44f, 0.88f)
            for (seg in branches) {
                drawOverlayLine(seg[0], seg[1], seg[2], seg[3], darkThick)
            }
            batch.setColor(0.92f, 0.98f, 1.0f, 0.78f)
            for (seg in branches) {
                drawOverlayLine(seg[0] + 1.5f, seg[1] + 1.5f, seg[2] + 1.5f, seg[3] + 1.5f, lightThick)
            }
        }

        for (secIdx in overlay.sootopolisUnlockedStairs) {
            val stairTiles = when (secIdx) {
                0 -> listOf(8 to 15, 8 to 16)
                1 -> listOf(8 to 10, 8 to 11)
                2 -> listOf(8 to 4, 8 to 5)
                else -> emptyList()
            }
            val bob = sin(rt.tileAnimTime * 4.2f) * (tileSize * 0.06f)
            for ((tx, ty) in stairTiles) {
                val x = tx * tileSize
                val y = (mapH - 1 - ty) * tileSize
                batch.setColor(0.42f, 0.92f, 1.0f, 0.22f + 0.14f * slowPulse)
                batch.draw(pixelTex, x + 2f, y + 2f, tileSize - 4f, tileSize - 4f)
                // Subtle upward chevron pointing toward the unlocked platform.
                batch.setColor(0.88f, 0.99f, 1.0f, 0.82f)
                val cx = x + tileSize * 0.5f
                val tipY = y + tileSize * 0.68f + bob
                val baseY = y + tileSize * 0.40f + bob
                val halfSpan = tileSize * 0.22f
                drawOverlayLine(cx - halfSpan, baseY, cx, tipY, tileSize * 0.06f)
                drawOverlayLine(cx, tipY, cx + halfSpan, baseY, tileSize * 0.06f)
            }
        }

        batch.color = Color.WHITE
    }

    private fun renderGroundDecals(mapH: Int) {
        rt.groundEffects.forEach { fx ->
            if (fx.kind in setOf("sand", "deep_sand", "sand_pile", "bike_sand", "ripple", "splash", "jump_small_splash", "jump_big_splash", "hot_springs", "dust")) {
                val p = (fx.age / fx.duration).coerceIn(0f, 1f)
                val (key, frameIdx, alpha) = when (fx.kind) {
                    "sand" -> Triple("sand_footprints", if (fx.facing == Pokemno.Direction.DIRECTION_LEFT || fx.facing == Pokemno.Direction.DIRECTION_RIGHT) 1 else 0, (1f - p).coerceIn(0f, 0.85f))
                    "deep_sand" -> Triple("deep_sand_footprints", if (fx.facing == Pokemno.Direction.DIRECTION_LEFT || fx.facing == Pokemno.Direction.DIRECTION_RIGHT) 1 else 0, (1f - p).coerceIn(0f, 0.90f))
                    "sand_pile" -> Triple("sand_pile", (p * fieldFx.frameCount("sand_pile")).toInt(), 1f - p * 0.4f)
                    "bike_sand" -> Triple("bike_tire_tracks", if (fx.facing == Pokemno.Direction.DIRECTION_LEFT || fx.facing == Pokemno.Direction.DIRECTION_RIGHT) 1 else 0, (1f - p).coerceIn(0f, 0.85f))
                    "ripple" -> Triple("ripple", (p * fieldFx.frameCount("ripple")).toInt(), 1f - p * 0.5f)
                    "splash" -> Triple("splash", (p * fieldFx.frameCount("splash")).toInt(), 1f - p * 0.35f)
                    "jump_small_splash" -> Triple("jump_small_splash", (p * fieldFx.frameCount("jump_small_splash")).toInt(), 1f - p * 0.35f)
                    "jump_big_splash" -> Triple("jump_big_splash", (p * fieldFx.frameCount("jump_big_splash")).toInt(), 1f - p * 0.30f)
                    "hot_springs" -> Triple("hot_springs_water", 0, (1f - p) * 0.75f)
                    else -> Triple("ground_impact_dust", (p * fieldFx.frameCount("ground_impact_dust")).toInt(), 1f - p * 0.4f)
                }
                fieldFx.getFrame(key, frameIdx)?.let { reg ->
                    val rw = reg.regionWidth * mapScale
                    val rh = reg.regionHeight * mapScale
                    batch.color = Color(1f, 1f, 1f, alpha)
                    val liftY = if (fx.kind == "hot_springs") p * 12f else 0f
                    batch.draw(reg, fx.tileX * tileSize + (tileSize - rw) / 2f, (mapH - 1f - fx.tileY) * tileSize + (tileSize - rh) / 2f + liftY, rw, rh)
                    batch.color = Color.WHITE
                }
            }
        }
    }

    /** Authentic PBH water/puddle/ice reflections rendered vertically inverted below entities. */
    private fun renderWaterReflections(mapH: Int) {
        val meta = maps.metas[state.mapId] ?: return
        if (meta.behaviors.isEmpty()) return
        val rippleWave = sin(rt.tileAnimTime * 5.2f) * 1.6f

        fun drawReflection(frame: com.badlogic.gdx.graphics.g2d.TextureRegion?, renderX: Float, renderY: Float, scale: Float, tintAlpha: Float = 0.36f) {
            if (frame == null) return
            val tx = kotlin.math.round(renderX).toInt()
            val ty = kotlin.math.round(renderY).toInt()
            if (!meta.isReflectiveAt(tx, ty + 1) && !meta.isReflectiveAt(tx, ty)) return
            val w = frame.regionWidth * scale
            val h = frame.regionHeight * scale
            val sx = renderX * tileSize - (w - tileSize) / 2f + rippleWave
            val baseY = (mapH - 1f - renderY) * tileSize
            batch.color = Color(0.58f, 0.78f, 1.0f, tintAlpha)
            // Negative height flips vertically across the feet baseline.
            batch.draw(frame, sx, baseY + 4f, w, -h * 0.85f)
            batch.color = Color.WHITE
        }

        if (!rt.playerHiddenInDoor) {
            state.selfChar?.let { self ->
                if (!state.surfing) {
                    val frame = avatars.getFrame(state.selfAvatar, self.facing, rt.playerStep.spritePhase(), rt.playerStep.active && rt.playerStep.running, false, state.biking, rt.playerStep.jumping)
                    drawReflection(frame, rt.playerStep.renderX, rt.playerStep.renderY, mapScale)
                }
            }
            if (state.showFollower && rt.followerVisible && state.party.isNotEmpty() && !state.surfing && !state.biking) {
                val lead = state.party.getOrNull(state.followerSlotIndex) ?: state.party.first()
                val fStep = if (rt.followerStepInterp.active) rt.followerStepInterp.stepParity else ((rt.tileAnimTime * 1.4f).toInt() and 1)
                val fFacing = rt.followerReaction?.currentFacing() ?: rt.followerFacing
                assets.loadFollowerFrame(lead.speciesId, lead.isShiny, fFacing, fStep)?.let { fFrame ->
                    val fScale = if (fFrame.regionWidth >= 48) mapScale * 0.68f else mapScale
                    drawReflection(fFrame, rt.followerStepInterp.renderX, rt.followerStepInterp.renderY, fScale, 0.32f)
                }
            }
        }
        state.remotePlayers.values.filter { it.mapId == state.mapId && !it.surfing }.forEach { rp ->
            val frame = avatars.getFrame(rp.avatar, rp.facing, rp.stepInterp.spritePhase(), rp.running && rp.stepInterp.active, false, rp.biking, rp.stepInterp.jumping)
            drawReflection(frame, rp.stepInterp.renderX, rp.stepInterp.renderY, mapScale, 0.32f)
        }
    }

    private fun shadowKeyForSpriteWidth(pixelWidth: Int): String = when {
        pixelWidth >= 60 -> "shadow_extra_large"
        pixelWidth >= 36 -> "shadow_large"
        pixelWidth <= 12 -> "shadow_small"
        else -> "shadow_medium"
    }

    private fun drawShadowAt(
        worldX: Float,
        worldY: Float,
        widthScale: Float = 1f,
        alpha: Float = 0.32f,
        sizeKey: String = "shadow_medium",
    ) {
        fieldFx.getShadowFrame(sizeKey)?.let { sh ->
            val shW = sh.regionWidth * mapScale * widthScale
            val shH = sh.regionHeight * mapScale * 0.85f
            batch.color = Color(1f, 1f, 1f, alpha)
            batch.draw(sh, worldX + (tileSize - shW) / 2f, worldY - 2f, shW, shH)
            batch.color = Color.WHITE
        }
    }

    private fun collectNpcEntities(
        vis: LoadedMapVisuals?,
        mapH: Int,
        tileOffX: Int,
        tileOffY: Int,
        entities: MutableList<DrawableEntity>,
        nameplates: MutableList<PendingNameplate>,
    ) {
        val selfTileX = rt.playerStep.renderX
        val selfTileY = rt.playerStep.renderY
        val selfFacing = state.selfChar?.facing ?: Pokemno.Direction.DIRECTION_DOWN
        val isCurrentMap = tileOffX == 0 && tileOffY == 0
        val nowMs = System.currentTimeMillis()
        val approachingId = if (isCurrentMap) rt.approachingTrainer?.npcId.orEmpty() else ""
        val activeHeal = if (isCurrentMap) rt.activeHeal else null
        vis?.meta?.npcs?.forEach { npc ->
            if (npc.flagKey.isNotBlank() && state.hiddenFlags.contains(npc.flagKey)) return@forEach
            if (approachingId.isNotBlank() && npc.id == approachingId) return@forEach
            val isTalking = isCurrentMap && rt.talkingNpcId.isNotBlank() && npc.id == rt.talkingNpcId
            val pose = NpcMotion.evaluate(
                npc = npc,
                nowMs = nowMs,
                playerFacingDir = selfFacing,
                isTalking = isTalking,
                talkingFacing = rt.talkingNpcFacing,
                talkingAnchorX = if (isTalking) rt.talkingNpcAnchorX else null,
                talkingAnchorY = if (isTalking) rt.talkingNpcAnchorY else null,
            )
            if (!pose.visible) return@forEach
            val gx = tileOffX + pose.renderX
            val gy = tileOffY + pose.renderY
            val isNurseBowing = activeHeal != null && activeHeal.npcId == npc.id && activeHeal.isBowing() && npc.sprite == "nurse"
            val frame = if (isNurseBowing) {
                maps.getNpcRawFrame("nurse", 3) ?: maps.getNpcFrame(npc.sprite, pose.facing, pose.walkPhase)
            } else {
                maps.getNpcFrame(npc.sprite, pose.facing, pose.walkPhase)
            } ?: return@forEach
            val w = frame.regionWidth * mapScale
            val h = frame.regionHeight * mapScale
            val sx = gx * tileSize - (w - tileSize) / 2f
            val sy = (mapH - 1f - gy) * tileSize
            val hasShadow = npc.action != "item_ball" && npc.action != "obstacle"
            val shKey = shadowKeyForSpriteWidth(frame.regionWidth)
            entities.add(DrawableEntity(gy) {
                if (hasShadow) drawShadowAt(gx * tileSize, sy, 0.88f, 0.28f, shKey)
                batch.draw(frame, sx, sy, w, h)
            })
            val distToSelf = abs(gx - selfTileX) + abs(gy - selfTileY)
            if (state.showNames && distToSelf <= 6.5f && npc.action in setOf("starter", "heal", "shop", "trainer", "ferry")) {
                val col = when (npc.action) {
                    "trainer" -> UiTheme.amber
                    "shop", "ferry" -> UiTheme.blue
                    else -> UiTheme.gold
                }
                nameplates.add(PendingNameplate(npc.name, gx * tileSize + tileSize / 2f, sy + h + 14f, col))
            }
        }
    }

    private fun collectRemotePlayerEntities(mapH: Int, entities: MutableList<DrawableEntity>, nameplates: MutableList<PendingNameplate>) {
        state.remotePlayers.values.filter { it.mapId == state.mapId }.forEach { rp ->
            if (state.showFollower && rp.followerVisible && rp.leadSpeciesId > 0 && !rp.surfing) {
                val rfStep = if (rp.followerInterp.active) rp.followerInterp.stepParity else ((rt.tileAnimTime * 1.4f).toInt() and 1)
                assets.loadFollowerFrame(rp.leadSpeciesId, rp.leadIsShiny, rp.followerFacing, rfStep)?.let { rfFrame ->
                    val isLarge = rfFrame.regionWidth >= 48
                    val fScale = if (isLarge) mapScale * 0.68f else mapScale
                    val fw = rfFrame.regionWidth * fScale
                    val fh = rfFrame.regionHeight * fScale
                    val fx = rp.followerInterp.renderX * tileSize - (fw - tileSize) / 2f
                    val fBaseY = (mapH - 1 - rp.followerInterp.renderY) * tileSize
                    val fShKey = shadowKeyForSpriteWidth(rfFrame.regionWidth)
                    entities.add(DrawableEntity(rp.followerInterp.renderY - 0.04f) {
                        drawShadowAt(rp.followerInterp.renderX * tileSize, fBaseY, if (isLarge) 0.92f else 0.90f, 0.28f, fShKey)
                        batch.draw(rfFrame, fx, fBaseY - (if (isLarge) 10f else 0f), fw, fh)
                    })
                }
            }
            val frame = avatars.getFrame(rp.avatar, rp.facing, rp.stepInterp.spritePhase(), rp.running && rp.stepInterp.active, rp.surfing, rp.biking, rp.stepInterp.jumping)
            val sx = rp.stepInterp.renderX * tileSize
            val baseY = (mapH - 1 - rp.stepInterp.renderY) * tileSize
            val surfBob = if (rp.surfing) sin(rt.tileAnimTime * 4.2f) * 2.5f else 0f
            val sy = baseY + rp.stepInterp.jumpArcPixels(24f) + surfBob
            entities.add(DrawableEntity(rp.stepInterp.renderY) {
                if (!rp.surfing) drawShadowAt(sx, baseY, 0.90f, if (rp.stepInterp.jumping) 0.55f else 0.30f)
                if (rp.surfing) {
                    fieldFx.getSurfBlob(rp.facing)?.let { blob ->
                        val bw = blob.regionWidth * mapScale
                        val bh = blob.regionHeight * mapScale
                        batch.draw(blob, sx - (bw - tileSize) / 2f, baseY + surfBob - 6f, bw, bh)
                    }
                }
                if (frame != null) {
                    val w = frame.regionWidth * mapScale
                    val h = frame.regionHeight * mapScale
                    batch.draw(frame, sx - (w - tileSize) / 2f, sy, w, h)
                }
                if (rp.inBattle) {
                    UiTheme.icon("pokeball")?.let { ballTex ->
                        batch.color = Color.WHITE
                        batch.draw(ballTex, sx + tileSize / 2f - 10f, sy + 28f * mapScale + 22f + sin(rt.tileAnimTime * 5.5f) * 3f, 20f, 20f)
                    }
                }
            })
            if (state.showNames) {
                nameplates.add(PendingNameplate(rp.username, sx + tileSize / 2f, sy + 28f * mapScale + 8f, UiTheme.blue))
            }
        }
    }

    private fun collectSelfAndFollowerEntities(mapH: Int, entities: MutableList<DrawableEntity>, nameplates: MutableList<PendingNameplate>) {
        val followerShouldRender = !rt.playerHiddenInDoor &&
            state.showFollower && rt.followerVisible &&
            state.party.isNotEmpty() && state.selfChar != null &&
            !state.surfing && !state.biking
        if (followerShouldRender != rt.lastFollowerRenderedVisible) {
            if (state.selfChar != null && state.party.isNotEmpty() && state.showFollower) {
                rt.emitFollowerBallFlash(rt.followerStepInterp.renderX, rt.followerStepInterp.renderY)
            }
            rt.lastFollowerRenderedVisible = followerShouldRender
        }
        if (rt.playerHiddenInDoor) return
        if (followerShouldRender) {
            val lead = state.party.getOrNull(state.followerSlotIndex) ?: state.party.first()
            val fStep = if (rt.followerStepInterp.active) rt.followerStepInterp.stepParity else ((rt.tileAnimTime * 1.4f).toInt() and 1)
            val react = rt.followerReaction
            val fFacing = react?.currentFacing() ?: rt.followerFacing
            val (rxOff, ryOff) = react?.offsetPx() ?: (0f to 0f)
            assets.loadFollowerFrame(lead.speciesId, lead.isShiny, fFacing, fStep)?.let { fFrame ->
                val isLarge = fFrame.regionWidth >= 48
                val fScale = if (isLarge) mapScale * 0.68f else mapScale
                val fw = fFrame.regionWidth * fScale
                val fh = fFrame.regionHeight * fScale
                val fx = rt.followerStepInterp.renderX * tileSize - (fw - tileSize) / 2f + rxOff
                val fBaseY = (mapH - 1 - rt.followerStepInterp.renderY) * tileSize
                val fShKey = shadowKeyForSpriteWidth(fFrame.regionWidth)
                entities.add(DrawableEntity(rt.followerStepInterp.renderY - 0.04f) {
                    drawShadowAt(rt.followerStepInterp.renderX * tileSize, fBaseY, if (isLarge) 0.92f else 0.90f, 0.28f, fShKey)
                    batch.draw(fFrame, fx, fBaseY - (if (isLarge) 10f else 0f) + ryOff, fw, fh)
                })
            }
        }

        state.selfChar?.let { self ->
            val sx = rt.playerStep.renderX * tileSize
            val baseY = (mapH - 1 - rt.playerStep.renderY) * tileSize
            val isUnderwater = maps.metas[state.mapId]?.mapType == "MAP_TYPE_UNDERWATER"
            val isAcroBike = state.biking && (state.useAcroBike || (state.itemCount("ITEM_ACRO_BIKE") > 0 && state.itemCount("ITEM_MACH_BIKE") == 0))
            val waterBob = if (state.surfing || isUnderwater) sin(rt.tileAnimTime * 4.2f) * 2.5f else 0f
            val bunnyHop = if (isAcroBike && rt.acroBunnyHopTimer > 0f) sin((rt.acroBunnyHopTimer / 0.24f) * PI.toFloat()) * 14f else 0f
            val flyLift = when (cutscenes.fieldSequenceKind) {
                "fly_out" -> if (cutscenes.fieldSequenceTimer > 0.30f) {
                    ((cutscenes.fieldSequenceTimer - 0.30f) / 0.45f).coerceIn(0f, 1f) * 220f
                } else 0f
                "fly_in" -> if (cutscenes.fieldSequenceTimer < 0.42f) {
                    (1f - (cutscenes.fieldSequenceTimer / 0.42f).coerceIn(0f, 1f)) * 220f
                } else 0f
                else -> 0f
            }
            val sy = baseY + rt.playerStep.jumpArcPixels(24f) + waterBob + bunnyHop + flyLift

            val walkPhase = if (rt.playerStep.active) rt.playerStep.spritePhase() else if (rt.turnDelayTimer > 0f) 1 else 0
            val frame = when (cutscenes.fieldSequenceKind) {
                "fishing_bite", "fishing_miss" -> {
                    val stage = if (cutscenes.fieldSequenceTimer < 0.28f) ((cutscenes.fieldSequenceTimer / 0.28f) * 3f).toInt().coerceIn(0, 3)
                    else if (cutscenes.fieldSequenceKind == "fishing_bite" && cutscenes.fieldSequenceTimer >= 1.15f) {
                        if (((rt.tileAnimTime * 12f).toInt() and 1) == 0) 2 else 3
                    } else 3
                    avatars.getFishingFrame(state.selfAvatar, self.facing, stage)
                }
                "hm_move", "hm_flash" -> avatars.getFieldMoveFrame(state.selfAvatar, ((cutscenes.fieldSequenceTimer * 8f).toInt() % 5))
                else -> avatars.getFrame(
                    style = state.selfAvatar,
                    facing = self.facing,
                    walkPhase = walkPhase,
                    running = rt.playerStep.active && rt.playerStep.running,
                    surfing = state.surfing && !isUnderwater,
                    biking = state.biking && !isUnderwater,
                    mountingSurf = rt.playerStep.jumping,
                    acroBike = isAcroBike,
                    wheelie = isAcroBike && rt.acroWheelie,
                    underwater = isUnderwater,
                )
            }

            entities.add(DrawableEntity(rt.playerStep.renderY) {
                if (!state.surfing && !isUnderwater) {
                    val shKey = if (state.biking) "shadow_large" else "shadow_medium"
                    drawShadowAt(sx, baseY, 0.92f, if (rt.playerStep.jumping || flyLift > 1f || bunnyHop > 1f) 0.55f else 0.30f, shKey)
                }
                if (state.surfing && !isUnderwater) {
                    fieldFx.getSurfBlob(self.facing)?.let { blob ->
                        val bw = blob.regionWidth * mapScale
                        val bh = blob.regionHeight * mapScale
                        batch.draw(blob, sx - (bw - tileSize) / 2f, baseY + waterBob - 6f, bw, bh)
                    }
                }
                if (frame != null) {
                    val w = frame.regionWidth * mapScale
                    val h = frame.regionHeight * mapScale
                    batch.draw(frame, sx - (w - tileSize) / 2f, sy, w, h)
                }
            })
            if (cutscenes.fieldSequenceKind != "ferry_sail" && state.showNames && state.showOwnName) {
                nameplates.add(PendingNameplate(self.username, sx + tileSize / 2f, sy + 28f * mapScale + 8f, UiTheme.accentHover))
            }
        }
    }

    private fun collectOverlayGroundEffects(mapH: Int, entities: MutableList<DrawableEntity>) {
        // Approaching trainer walking step-by-step toward player after exclamation mark
        rt.approachingTrainer?.let { tr ->
            val (tx, ty) = tr.renderPos()
            maps.getNpcFrame(tr.sprite, tr.facing, tr.walkPhase())?.let { frame ->
                val w = frame.regionWidth * mapScale
                val h = frame.regionHeight * mapScale
                val sx = tx * tileSize - (w - tileSize) / 2f
                val sy = (mapH - 1f - ty) * tileSize
                entities.add(DrawableEntity(ty) {
                    drawShadowAt(tx * tileSize, sy, 0.88f, 0.28f, shadowKeyForSpriteWidth(frame.regionWidth))
                    batch.draw(frame, sx, sy, w, h)
                })
            }
        }

        // Authentic 4-frame cuttable_tree / breakable_rock fracture and sliding pushable_boulder
        rt.activeObstacle?.let { obs ->
            val p = (obs.timer / obs.duration.coerceAtLeast(0.05f)).coerceIn(0f, 1f)
            val ox = obs.startX + (obs.endX - obs.startX) * p
            val oy = obs.startY + (obs.endY - obs.startY) * p
            val spriteName = when (obs.kind) {
                "cut" -> "cuttable_tree"
                "rock_smash" -> "breakable_rock"
                else -> "pushable_boulder"
            }
            val rawIdx = if (obs.kind == "strength") 0 else (p * 4f).toInt().coerceIn(0, 3)
            maps.getNpcRawFrame(spriteName, rawIdx)?.let { reg ->
                val rw = reg.regionWidth * mapScale
                val rh = reg.regionHeight * mapScale
                val sx = ox * tileSize + (tileSize - rw) / 2f
                val sy = (mapH - 1f - oy) * tileSize
                entities.add(DrawableEntity(oy + 0.1f) {
                    batch.color = Color(1f, 1f, 1f, if (obs.kind == "strength") (1f - p * 0.25f) else (1f - p * 0.65f))
                    batch.draw(reg, sx, sy, rw, rh)
                    batch.color = Color.WHITE
                })
            }
        }

        // Step-by-step Pokémon Center healing tray (balls placed 1-by-1, then glowing in rhythm)
        rt.activeHeal?.let { heal ->
            val placed = heal.placedBalls()
            if (placed > 0) {
                fieldFx.getFrame("pokeball_glow", 0)?.let { reg ->
                    val rw = reg.regionWidth * mapScale
                    val rh = reg.regionHeight * mapScale
                    val bx = (heal.x - 1.15f) * tileSize
                    val by = (mapH - 1f - heal.y) * tileSize + 24f
                    val pulse = if (heal.isPulsing()) 0.45f + 0.55f * abs(sin(heal.timer * 14f)) else 0.92f
                    entities.add(DrawableEntity(heal.y + 0.5f) {
                        batch.color = if (heal.isPulsing()) Color(1f, 0.95f, 0.45f, pulse) else Color(1f, 0.45f, 0.45f, pulse)
                        for (i in 0 until placed) {
                            batch.draw(reg, bx + (i % 2) * 14f, by + (i / 2) * 12f, rw, rh)
                        }
                        batch.color = Color.WHITE
                    })
                }
            }
        }

        val decalKinds = setOf("sand", "deep_sand", "sand_pile", "bike_sand", "ripple", "splash", "jump_small_splash", "jump_big_splash", "hot_springs", "dust")
        rt.groundEffects.forEach { fx ->
            if (fx.kind in decalKinds) return@forEach
            val p = (fx.age / fx.duration).coerceIn(0f, 1f)
            entities.add(DrawableEntity(fx.tileY + 0.6f) {
                val bx = fx.tileX * tileSize
                val by = (mapH - 1 - fx.tileY) * tileSize
                when (fx.kind) {
                    "tall_grass" -> {
                        val key = if (fieldFx.frameCount("tall_grass") > 0) "tall_grass" else "short_grass"
                        val cnt = fieldFx.frameCount(key).coerceAtLeast(1)
                        fieldFx.getFrame(key, (p * cnt).toInt().coerceIn(0, cnt - 1))?.let { reg ->
                            val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                            batch.draw(reg, bx + (tileSize - rw) / 2f, by, rw, rh)
                        }
                    }
                    "long_grass" -> {
                        val cnt = fieldFx.frameCount("long_grass").coerceAtLeast(1)
                        fieldFx.getFrame("long_grass", (p * cnt).toInt().coerceIn(0, cnt - 1))?.let { reg ->
                            val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                            batch.draw(reg, bx + (tileSize - rw) / 2f, by, rw, rh)
                        }
                    }
                    "jump_tall_grass", "jump_long_grass" -> {
                        val cnt = fieldFx.frameCount(fx.kind).coerceAtLeast(1)
                        fieldFx.getFrame(fx.kind, (p * cnt).toInt().coerceIn(0, cnt - 1))?.let { reg ->
                            val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                            batch.draw(reg, bx + (tileSize - rw) / 2f, by, rw, rh)
                        }
                    }
                    "ash", "ash_puff" -> {
                        val cnt = fieldFx.frameCount(fx.kind).coerceAtLeast(1)
                        fieldFx.getFrame(fx.kind, (p * cnt).toInt().coerceIn(0, cnt - 1))?.let { reg ->
                            val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                            batch.color = Color(1f, 1f, 1f, 1f - p * 0.45f)
                            batch.draw(reg, bx + (tileSize - rw) / 2f, by + (if (fx.kind == "ash_puff") p * 10f else 0f), rw, rh)
                            batch.color = Color.WHITE
                        }
                    }
                    "follower_emote" -> {
                        val fOff = if (((fx.age * 4.5f).toInt() and 1) == 0) 0 else 1
                        fieldFx.getFollowerEmoteFrame(fx.detail, fOff)?.let { reg ->
                            val pop = sin((p.coerceAtMost(0.25f) / 0.25f) * PI.toFloat()) * 10f
                            val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                            batch.color = Color(1f, 1f, 1f, if (p > 0.85f) (1f - p) / 0.15f else 1f)
                            batch.draw(reg, bx + (tileSize - rw) / 2f, by + tileSize + 24f + pop, rw, rh)
                            batch.color = Color.WHITE
                        }
                    }
                    "follower_ball_fx" -> fieldFx.getFrame("pokeball_glow", 0)?.let { reg ->
                        val rw = reg.regionWidth * mapScale * (1.2f - p * 0.5f)
                        val rh = reg.regionHeight * mapScale * (1.2f - p * 0.5f)
                        val rad = p * 22f
                        batch.color = Color(1f, 0.85f, 0.92f, (1f - p).coerceIn(0f, 1f))
                        for (k in 0 until 6) {
                            val ang = k * (PI.toFloat() / 3f) + p * 3f
                            val ox = kotlin.math.cos(ang) * rad
                            val oy = kotlin.math.sin(ang) * rad
                            batch.draw(reg, bx + tileSize / 2f - rw / 2f + ox, by + tileSize / 2f - rh / 2f + oy, rw, rh)
                        }
                        batch.color = Color.WHITE
                    }
                    "exclamation" -> fieldFx.getFrame("exclamation", 0)?.let { reg ->
                        val pop = sin((p.coerceAtMost(0.35f) / 0.35f) * PI.toFloat()) * 10f
                        val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                        batch.draw(reg, bx + (tileSize - rw) / 2f, by + tileSize + 28f + pop, rw, rh)
                    }
                    "cut", "rock_smash" -> fieldFx.getFrame("cut_grass", 0)?.let { reg ->
                        val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale; val spread = p * 26f
                        batch.color = Color(1f, if (fx.kind == "rock_smash") 0.78f else 1f, if (fx.kind == "rock_smash") 0.5f else 1f, 1f - p)
                        for (k in 0 until 4) {
                            val dx = if (k % 2 == 0) -spread else spread
                            val dy = if (k < 2) spread else -spread * 0.6f
                            batch.draw(reg, bx + tileSize / 2f - rw / 2f + dx, by + tileSize / 2f - rh / 2f + dy, rw, rh)
                        }
                        batch.color = Color.WHITE
                    }
                    "heal_ball" -> fieldFx.getFrame("pokeball_glow", 0)?.let { reg ->
                        val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                        batch.color = Color(1f, 0.95f, 0.4f, 0.45f + 0.55f * abs(sin(fx.age * 10f)))
                        for (i in 0 until state.party.size.coerceIn(1, 6)) {
                            batch.draw(reg, bx - 12f + (i % 3) * 18f, by + 26f + (i / 3) * 16f, rw, rh)
                        }
                        batch.color = Color.WHITE
                    }
                    "pc_turn_on" -> {
                        val flicker = 0.45f + 0.55f * abs(sin(fx.age * 24f))
                        batch.color = Color(0.32f, 0.86f, 1f, flicker * (1f - p * 0.4f))
                        batch.draw(pixelTex, bx + 8f, by + 18f, tileSize - 16f, tileSize * 0.52f)
                        batch.color = Color.WHITE
                    }
                    "bird", "bird_out", "bird_in" -> fieldFx.getFrame("bird", 0)?.let { reg ->
                        val isLanding = fx.kind == "bird_in"
                        val lift = if (isLanding) {
                            if (p < 0.58f) (1f - p / 0.58f) * 240f else ((p - 0.58f) / 0.42f) * 260f
                        } else {
                            if (p < 0.38f) (1f - p / 0.38f) * 210f else ((p - 0.38f) / 0.62f) * 250f
                        }
                        val scaleFactor = if (isLanding) {
                            if (p < 0.58f) 0.55f + (p / 0.58f) * 0.55f else 1.10f - ((p - 0.58f) / 0.42f) * 0.45f
                        } else {
                            if (p < 0.38f) 0.50f + (p / 0.38f) * 0.65f else 1.15f - ((p - 0.38f) / 0.62f) * 0.45f
                        }
                        val tiltDeg = sin(p * PI.toFloat() * 2f) * 14f
                        val rw = reg.regionWidth * mapScale * scaleFactor
                        val rh = reg.regionHeight * mapScale * scaleFactor
                        batch.draw(
                            reg,
                            bx + (tileSize - rw) / 2f,
                            by + 14f + lift,
                            rw / 2f,
                            rh / 2f,
                            rw,
                            rh,
                            1f,
                            1f,
                            tiltDeg,
                        )
                    }
                }
            })
        }
    }

    private fun drawNameplate(text: String, cx: Float, y: Float, color: Color) {
        glyphLayout.setText(worldFont, text)
        val padX = 7f; val padY = 4f
        val x = cx - glyphLayout.width / 2f
        batch.color = Color(0.04f, 0.06f, 0.10f, 0.72f)
        batch.draw(pixelTex, x - padX, y - glyphLayout.height - padY, glyphLayout.width + padX * 2f, glyphLayout.height + padY * 2f)
        batch.color = Color.WHITE
        worldFont.color = color
        worldFont.draw(batch, text, x, y)
    }

    fun dispose() {
        pixelTex.dispose()
    }

    private fun getNeighborhood(rootMapId: String): List<MapPlacement> {
        if (rootMapId == cachedNeighborhoodMapId && cachedNeighborhood.isNotEmpty()) {
            return cachedNeighborhood
        }
        val rootMeta = maps.metas[rootMapId] ?: return emptyList()
        val result = ArrayList<MapPlacement>()
        val rootPlacement = MapPlacement(rootMapId, 0, 0, 0)
        result.add(rootPlacement)
        if (rootMeta.isBuilding) {
            cachedNeighborhoodMapId = rootMapId
            cachedNeighborhood = result
            return result
        }
        val visited = HashSet<String>().apply { add(rootMapId) }
        val queue = ArrayDeque<MapPlacement>().apply { addLast(rootPlacement) }
        while (queue.isNotEmpty()) {
            val cur = queue.removeFirst()
            if (cur.depth >= 2) continue
            val curMeta = maps.metas[cur.mapId] ?: continue
            if (curMeta.isBuilding) continue
            for (conn in curMeta.connections) {
                if (conn.map in visited) continue
                val adjMeta = maps.metas[conn.map] ?: continue
                if (adjMeta.isBuilding) continue
                val (nx, ny) = when (conn.direction) {
                    "up" -> (cur.tileOffX + conn.offset) to (cur.tileOffY - adjMeta.height)
                    "down" -> (cur.tileOffX + conn.offset) to (cur.tileOffY + curMeta.height)
                    "left" -> (cur.tileOffX - adjMeta.width) to (cur.tileOffY + conn.offset)
                    "right" -> (cur.tileOffX + curMeta.width) to (cur.tileOffY + conn.offset)
                    else -> continue
                }
                visited.add(conn.map)
                val next = MapPlacement(conn.map, nx, ny, cur.depth + 1)
                result.add(next)
                queue.addLast(next)
            }
        }
        cachedNeighborhoodMapId = rootMapId
        cachedNeighborhood = result
        val prefetchIds = HashSet<String>()
        for (p in result) {
            if (p.depth < 2) continue
            val m = maps.metas[p.mapId] ?: continue
            for (c in m.connections) {
                if (c.map !in visited) prefetchIds.add(c.map)
            }
        }
        if (prefetchIds.isNotEmpty()) maps.prefetch(prefetchIds)
        return result
    }
}
