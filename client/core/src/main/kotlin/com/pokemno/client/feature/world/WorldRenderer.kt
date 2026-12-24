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

        val animFrame = (rt.tileAnimTime / 0.26f).toInt()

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
            batch.draw(vis.groundFrames[animFrame % vis.groundFrames.size], pxX, pxY, mw, mh)
        }

        renderGroundDecals(mapH)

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
            batch.draw(vis.overhead, pxX, pxY, mw, mh)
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
        val target = LightingProfile.resolveAmbientColor(
            mapType,
            state.dayPhase,
            phaseProgress(state.dayPhase),
            LightingProfile.isDarkCave(state.mapId),
        )
        val shade = weather.ambientScale(weatherName)
        target.r *= shade; target.g *= shade; target.b *= shade

        val glowTarget = if (outdoors) when (state.dayPhase) { "night" -> 1f; "dusk" -> 0.7f; else -> 0f } else 0f
        val mapChanged = state.mapId != lastMapId
        if (!ambientReady || (mapChanged && outdoors != lastOutdoors)) {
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
            l.radius = tileSize * (if (dark) 4.2f else 5.5f)
            l.r = 1f; l.g = 0.95f; l.b = 0.80f; l.intensity = if (dark) 0.95f else 0.6f
            lights.add(l)
        }

        if (!outdoors && mapType != "MAP_TYPE_UNDERGROUND" && mapType != "MAP_TYPE_UNDERWATER" && lights.isEmpty()) return
        if (lights.isEmpty() && ambient.r > 0.99f && ambient.g > 0.99f && ambient.b > 0.99f) return
        lighting.renderLightmap(batch, worldCamera, ambient, lights)
        lighting.composite(batch, worldViewport)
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

    private fun renderGroundDecals(mapH: Int) {
        rt.groundEffects.forEach { fx ->
            if (fx.kind in setOf("sand", "bike_sand", "ripple", "dust")) {
                val p = (fx.age / fx.duration).coerceIn(0f, 1f)
                val (key, frameIdx, alpha) = when (fx.kind) {
                    "sand" -> Triple("sand_footprints", if (fx.facing == Pokemno.Direction.DIRECTION_LEFT || fx.facing == Pokemno.Direction.DIRECTION_RIGHT) 1 else 0, (1f - p).coerceIn(0f, 0.85f))
                    "bike_sand" -> Triple("bike_tire_tracks", if (fx.facing == Pokemno.Direction.DIRECTION_LEFT || fx.facing == Pokemno.Direction.DIRECTION_RIGHT) 1 else 0, (1f - p).coerceIn(0f, 0.85f))
                    "ripple" -> Triple("ripple", (p * fieldFx.frameCount("ripple")).toInt(), 1f - p * 0.5f)
                    else -> Triple("ground_impact_dust", (p * fieldFx.frameCount("ground_impact_dust")).toInt(), 1f - p * 0.4f)
                }
                fieldFx.getFrame(key, frameIdx)?.let { reg ->
                    val rw = reg.regionWidth * mapScale
                    val rh = reg.regionHeight * mapScale
                    batch.color = Color(1f, 1f, 1f, alpha)
                    batch.draw(reg, fx.tileX * tileSize + (tileSize - rw) / 2f, (mapH - 1 - fx.tileY) * tileSize + (tileSize - rh) / 2f, rw, rh)
                    batch.color = Color.WHITE
                }
            }
        }
    }

    private fun drawShadowAt(worldX: Float, worldY: Float, widthScale: Float = 1f, alpha: Float = 0.32f) {
        fieldFx.getFrame("shadow_medium", 0)?.let { sh ->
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
        val isCurrentMap = tileOffX == 0 && tileOffY == 0
        vis?.meta?.npcs?.forEach { npc ->
            if (npc.flagKey.isNotBlank() && state.hiddenFlags.contains(npc.flagKey)) return@forEach
            val gx = tileOffX + npc.x
            val gy = tileOffY + npc.y
            val npcFacing = if (isCurrentMap && rt.talkingNpcId.isNotBlank() && npc.id == rt.talkingNpcId && rt.talkingNpcFacing.isNotBlank()) {
                rt.talkingNpcFacing
            } else if (npc.movementType.contains("LOOK_AROUND") || npc.movementType.contains("WANDER")) {
                val hash = abs(npc.id.hashCode() + npc.x * 31 + npc.y * 17)
                val period = 2.2f + (hash % 23) * 0.12f
                listOf("down", "left", "up", "right")[(((rt.tileAnimTime + (hash % 11) * 0.37f) / period).toInt() + hash) % 4]
            } else npc.facing
            val frame = maps.getNpcFrame(npc.sprite, npcFacing) ?: return@forEach
            val w = frame.regionWidth * mapScale
            val h = frame.regionHeight * mapScale
            val sx = gx * tileSize - (w - tileSize) / 2f
            val sy = (mapH - 1 - gy) * tileSize
            val hasShadow = npc.action != "item_ball" && npc.action != "obstacle"
            entities.add(DrawableEntity(gy.toFloat()) {
                if (hasShadow) drawShadowAt(gx * tileSize, sy, 0.88f, 0.28f)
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
                    entities.add(DrawableEntity(rp.followerInterp.renderY - 0.04f) {
                        drawShadowAt(rp.followerInterp.renderX * tileSize, fBaseY, if (isLarge) 1.15f else 0.90f, 0.28f)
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
        if (state.showFollower && rt.followerVisible && state.party.isNotEmpty() && state.selfChar != null && !state.surfing) {
            val lead = state.party.getOrNull(state.followerSlotIndex) ?: state.party.first()
            val fStep = if (rt.followerStepInterp.active) rt.followerStepInterp.stepParity else ((rt.tileAnimTime * 1.4f).toInt() and 1)
            assets.loadFollowerFrame(lead.speciesId, lead.isShiny, rt.followerFacing, fStep)?.let { fFrame ->
                val isLarge = fFrame.regionWidth >= 48
                val fScale = if (isLarge) mapScale * 0.68f else mapScale
                val fw = fFrame.regionWidth * fScale
                val fh = fFrame.regionHeight * fScale
                val fx = rt.followerStepInterp.renderX * tileSize - (fw - tileSize) / 2f
                val fBaseY = (mapH - 1 - rt.followerStepInterp.renderY) * tileSize
                entities.add(DrawableEntity(rt.followerStepInterp.renderY - 0.04f) {
                    drawShadowAt(rt.followerStepInterp.renderX * tileSize, fBaseY, if (isLarge) 1.15f else 0.90f, 0.28f)
                    batch.draw(fFrame, fx, fBaseY - (if (isLarge) 10f else 0f), fw, fh)
                })
            }
        }

        state.selfChar?.let { self ->
            val sx = rt.playerStep.renderX * tileSize
            val baseY = (mapH - 1 - rt.playerStep.renderY) * tileSize
            val surfBob = if (state.surfing) sin(rt.tileAnimTime * 4.2f) * 2.5f else 0f
            val flyLift = if (cutscenes.fieldSequenceKind == "fly_out" && cutscenes.fieldSequenceTimer > 0.25f) {
                ((cutscenes.fieldSequenceTimer - 0.25f) / 0.33f).coerceIn(0f, 1f) * 180f
            } else 0f
            val sy = baseY + rt.playerStep.jumpArcPixels(24f) + surfBob + flyLift

            val frame = when (cutscenes.fieldSequenceKind) {
                "fishing_bite", "fishing_miss" -> {
                    val stage = if (cutscenes.fieldSequenceTimer < 0.28f) ((cutscenes.fieldSequenceTimer / 0.28f) * 3f).toInt().coerceIn(0, 3)
                    else if (cutscenes.fieldSequenceKind == "fishing_bite" && cutscenes.fieldSequenceTimer >= 1.15f) {
                        if (((rt.tileAnimTime * 12f).toInt() and 1) == 0) 2 else 3
                    } else 3
                    avatars.getFishingFrame(state.selfAvatar, self.facing, stage)
                }
                "hm_move" -> avatars.getFieldMoveFrame(state.selfAvatar, ((cutscenes.fieldSequenceTimer * 8f).toInt() % 5))
                else -> avatars.getFrame(state.selfAvatar, self.facing, rt.playerStep.spritePhase(), rt.playerStep.active && rt.playerStep.running, state.surfing, state.biking, rt.playerStep.jumping)
            }

            entities.add(DrawableEntity(rt.playerStep.renderY) {
                if (!state.surfing) drawShadowAt(sx, baseY, 0.92f, if (rt.playerStep.jumping || flyLift > 1f) 0.55f else 0.30f)
                if (state.surfing) {
                    fieldFx.getSurfBlob(self.facing)?.let { blob ->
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
            })
            if (cutscenes.fieldSequenceKind != "ferry_sail" && state.showNames && state.showOwnName) {
                nameplates.add(PendingNameplate(self.username, sx + tileSize / 2f, sy + 28f * mapScale + 8f, UiTheme.accentHover))
            }
        }
    }

    private fun collectOverlayGroundEffects(mapH: Int, entities: MutableList<DrawableEntity>) {
        rt.groundEffects.forEach { fx ->
            if (fx.kind in setOf("sand", "bike_sand", "ripple", "dust")) return@forEach
            val p = (fx.age / fx.duration).coerceIn(0f, 1f)
            entities.add(DrawableEntity(fx.tileY + 0.6f) {
                val bx = fx.tileX * tileSize
                val by = (mapH - 1 - fx.tileY) * tileSize
                when (fx.kind) {
                    "tall_grass" -> fieldFx.getFrame("short_grass", if (p < 0.5f) 0 else 1)?.let { reg ->
                        val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                        batch.draw(reg, bx + (tileSize - rw) / 2f, by, rw, rh)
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
                    "bird" -> fieldFx.getFrame("bird", 0)?.let { reg ->
                        val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                        val lift = if (p < 0.4f) (1f - p / 0.4f) * 160f else ((p - 0.4f) / 0.6f) * 220f
                        batch.draw(reg, bx + (tileSize - rw) / 2f, by + 16f + lift, rw, rh)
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
