package com.pokemno.client.screen

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.OrthographicCamera
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.BitmapFont
import com.badlogic.gdx.graphics.g2d.GlyphLayout
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.math.Matrix4
import com.pokemno.client.PokemnoGame
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.sin

/** Renders the Hoenn tilemap, connected maps, entities, followers, ground decals, nameplates, weather/daylight, and transitions. */
internal class WorldMapRenderer(
    private val game: PokemnoGame,
    private val rt: WorldRuntimeState,
    private val worldCamera: OrthographicCamera,
    private val shapeRenderer: ShapeRenderer,
) {
    val mapScale = 3f
    val tileSize = 16f * mapScale

    private val worldFont: BitmapFont = game.skin.getFont("tiny-font")
    private val glyphLayout = GlyphLayout()
    private val pixelTex: Texture = Pixmap(1, 1, Pixmap.Format.RGBA8888).let { pm ->
        pm.setColor(Color.WHITE)
        pm.fill()
        Texture(pm).also { pm.dispose() }
    }

    private data class DrawableEntity(val sortY: Float, val draw: () -> Unit)
    private data class PendingNameplate(val text: String, val cx: Float, val y: Float, val color: Color)

    fun renderWorld(mapW: Int, mapH: Int, hudProjection: Matrix4, hudW: Float, hudH: Float) {
        val vis = game.maps.getVisuals(game.state.mapId)
        val batch = game.batch
        batch.projectionMatrix = worldCamera.combined
        batch.begin()

        val worldPxW = mapW * tileSize
        val worldPxH = mapH * tileSize
        val animFrame = (rt.tileAnimTime / 0.26f).toInt()

        if (vis != null) {
            renderBordersAndConnections(vis, worldPxW, worldPxH, animFrame)
            batch.draw(vis.groundFrames[animFrame % vis.groundFrames.size], 0f, 0f, worldPxW, worldPxH)
        }

        renderGroundDecals(mapH)

        val entities = mutableListOf<DrawableEntity>()
        val nameplates = mutableListOf<PendingNameplate>()
        collectNpcEntities(vis, mapH, entities, nameplates)
        collectRemotePlayerEntities(mapH, entities, nameplates)
        collectSelfAndFollowerEntities(mapH, entities, nameplates)
        collectOverlayGroundEffects(mapH, entities)

        entities.sortBy { it.sortY }
        entities.forEach { it.draw() }

        if (vis != null) {
            if (!vis.meta.isInterior) {
                vis.meta.connections.forEach { conn ->
                    val adj = game.maps.getVisuals(conn.map) ?: return@forEach
                    val aw = adj.meta.width * tileSize
                    val ah = adj.meta.height * tileSize
                    val (ax, ay) = when (conn.direction) {
                        "up" -> (conn.offset * tileSize) to worldPxH
                        "down" -> (conn.offset * tileSize) to -ah
                        "left" -> -aw to (worldPxH - ah - conn.offset * tileSize)
                        "right" -> worldPxW to (worldPxH - ah - conn.offset * tileSize)
                        else -> return@forEach
                    }
                    batch.draw(adj.overhead, ax, ay, aw, ah)
                }
            }
            batch.draw(vis.overhead, 0f, 0f, worldPxW, worldPxH)
        }

        nameplates.forEach { np -> drawNameplate(np.text, np.cx, np.y, np.color) }
        batch.end()

        if (vis != null && !vis.meta.isInterior && game.state.dayPhase != "day") {
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudProjection
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            shapeRenderer.color = if (game.state.dayPhase == "night") Color(0.04f, 0.08f, 0.20f, 0.28f) else Color(0.32f, 0.14f, 0.06f, 0.14f)
            shapeRenderer.rect(0f, 0f, hudW, hudH)
            shapeRenderer.end()
        }
    }

    fun renderScreenOverlays(hudProjection: Matrix4, hudW: Float, hudH: Float) {
        if (rt.fieldSequenceKind == "ferry_sail") {
            renderSailingCutscene(hudProjection, hudW, hudH)
        }
        if (rt.warpFadeAlpha > 0.01f) {
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudProjection
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            shapeRenderer.color = Color(0.03f, 0.04f, 0.06f, rt.warpFadeAlpha)
            shapeRenderer.rect(0f, 0f, hudW, hudH)
            shapeRenderer.end()
        }
        if (rt.battleWipeActive) {
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudProjection
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            val p = rt.battleWipeProgress.coerceIn(0f, 1f)
            if (p < 0.35f) {
                val a = (abs(sin((p / 0.35f) * PI.toFloat() * 4f)) * 0.72f).coerceIn(0f, 0.72f)
                shapeRenderer.color = Color(1f, 1f, 1f, a)
                shapeRenderer.rect(0f, 0f, hudW, hudH)
            } else {
                val wp = ((p - 0.35f) / 0.65f).coerceIn(0f, 1f)
                val stripes = 8
                val stripeH = hudH / stripes
                shapeRenderer.color = Color(0.02f, 0.03f, 0.05f, 1f)
                for (i in 0 until stripes) {
                    val w = hudW * wp
                    if (i % 2 == 0) shapeRenderer.rect(0f, i * stripeH, w, stripeH + 1f)
                    else shapeRenderer.rect(hudW - w, i * stripeH, w, stripeH + 1f)
                }
            }
            shapeRenderer.end()
        }
    }

    private fun renderBordersAndConnections(vis: com.pokemno.client.world.LoadedMapVisuals, worldPxW: Float, worldPxH: Float, animFrame: Int) {
        val batch = game.batch
        if (!vis.meta.isInterior && vis.border != null) {
            val bw = vis.border.width * mapScale
            val bh = vis.border.height * mapScale
            val tx0 = kotlin.math.floor((worldCamera.position.x - 800f) / bw).toInt()
            val tx1 = kotlin.math.ceil((worldCamera.position.x + 800f) / bw).toInt()
            val ty0 = kotlin.math.floor((worldCamera.position.y - 500f) / bh).toInt()
            val ty1 = kotlin.math.ceil((worldCamera.position.y + 500f) / bh).toInt()
            for (gy in ty0..ty1) {
                for (gx in tx0..tx1) {
                    batch.draw(vis.border, gx * bw, gy * bh, bw, bh)
                }
            }
        }
        if (!vis.meta.isInterior) {
            vis.meta.connections.forEach { conn ->
                val adj = game.maps.getVisuals(conn.map) ?: return@forEach
                val aw = adj.meta.width * tileSize
                val ah = adj.meta.height * tileSize
                val (ax, ay) = when (conn.direction) {
                    "up" -> (conn.offset * tileSize) to worldPxH
                    "down" -> (conn.offset * tileSize) to -ah
                    "left" -> -aw to (worldPxH - ah - conn.offset * tileSize)
                    "right" -> worldPxW to (worldPxH - ah - conn.offset * tileSize)
                    else -> return@forEach
                }
                batch.draw(adj.groundFrames[animFrame % adj.groundFrames.size], ax, ay, aw, ah)
            }
        }
    }

    private fun renderGroundDecals(mapH: Int) {
        val batch = game.batch
        rt.groundEffects.forEach { fx ->
            if (fx.kind in setOf("sand", "bike_sand", "ripple", "dust")) {
                val p = (fx.age / fx.duration).coerceIn(0f, 1f)
                val (key, frameIdx, alpha) = when (fx.kind) {
                    "sand" -> Triple("sand_footprints", if (fx.facing == Pokemno.Direction.DIRECTION_LEFT || fx.facing == Pokemno.Direction.DIRECTION_RIGHT) 1 else 0, (1f - p).coerceIn(0f, 0.85f))
                    "bike_sand" -> Triple("bike_tire_tracks", if (fx.facing == Pokemno.Direction.DIRECTION_LEFT || fx.facing == Pokemno.Direction.DIRECTION_RIGHT) 1 else 0, (1f - p).coerceIn(0f, 0.85f))
                    "ripple" -> Triple("ripple", (p * game.fieldFx.frameCount("ripple")).toInt(), (1f - p * 0.5f))
                    else -> Triple("ground_impact_dust", (p * game.fieldFx.frameCount("ground_impact_dust")).toInt(), (1f - p * 0.4f))
                }
                game.fieldFx.getFrame(key, frameIdx)?.let { reg ->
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
        val batch = game.batch
        game.fieldFx.getFrame("shadow_medium", 0)?.let { sh ->
            val shW = sh.regionWidth * mapScale * widthScale
            val shH = sh.regionHeight * mapScale * 0.85f
            batch.color = Color(1f, 1f, 1f, alpha)
            batch.draw(sh, worldX + (tileSize - shW) / 2f, worldY - 2f, shW, shH)
            batch.color = Color.WHITE
        }
    }

    private fun collectNpcEntities(
        vis: com.pokemno.client.world.LoadedMapVisuals?,
        mapH: Int,
        entities: MutableList<DrawableEntity>,
        nameplates: MutableList<PendingNameplate>,
    ) {
        val selfTileX = rt.playerStep.renderX
        val selfTileY = rt.playerStep.renderY
        vis?.meta?.npcs?.forEach { npc ->
            if (npc.flagKey.isNotBlank() && game.state.hiddenFlags.contains(npc.flagKey)) return@forEach
            val npcFacing = if (rt.talkingNpcId.isNotBlank() && npc.id == rt.talkingNpcId && rt.talkingNpcFacing.isNotBlank()) {
                rt.talkingNpcFacing
            } else if (npc.movementType.contains("LOOK_AROUND") || npc.movementType.contains("WANDER")) {
                val hash = abs(npc.id.hashCode() + npc.x * 31 + npc.y * 17)
                val period = 2.2f + (hash % 23) * 0.12f
                listOf("down", "left", "up", "right")[(((rt.tileAnimTime + (hash % 11) * 0.37f) / period).toInt() + hash) % 4]
            } else npc.facing
            val frame = game.maps.getNpcFrame(npc.sprite, npcFacing) ?: return@forEach
            val w = frame.regionWidth * mapScale
            val h = frame.regionHeight * mapScale
            val sx = npc.x * tileSize - (w - tileSize) / 2f
            val sy = (mapH - 1 - npc.y) * tileSize
            val hasShadow = npc.action != "item_ball" && npc.action != "obstacle"
            entities.add(DrawableEntity(npc.y.toFloat()) {
                if (hasShadow) drawShadowAt(npc.x * tileSize, sy, 0.88f, 0.28f)
                game.batch.draw(frame, sx, sy, w, h)
            })
            val distToSelf = abs(npc.x - selfTileX) + abs(npc.y - selfTileY)
            if (game.state.showNames && distToSelf <= 6.5f && npc.action in setOf("starter", "heal", "shop", "trainer", "ferry")) {
                val col = when (npc.action) {
                    "trainer" -> UiTheme.amber
                    "shop", "ferry" -> UiTheme.blue
                    else -> UiTheme.gold
                }
                nameplates.add(PendingNameplate(npc.name, npc.x * tileSize + tileSize / 2f, sy + h + 14f, col))
            }
        }
    }

    private fun collectRemotePlayerEntities(mapH: Int, entities: MutableList<DrawableEntity>, nameplates: MutableList<PendingNameplate>) {
        val batch = game.batch
        game.state.remotePlayers.values.filter { it.mapId == game.state.mapId }.forEach { rp ->
            if (game.state.showFollower && rp.followerVisible && rp.leadSpeciesId > 0 && !rp.surfing) {
                val rfStep = if (rp.followerInterp.active) rp.followerInterp.stepParity else ((rt.tileAnimTime * 1.4f).toInt() and 1)
                game.loadFollowerFrame(rp.leadSpeciesId, rp.leadIsShiny, rp.followerFacing, rfStep)?.let { rfFrame ->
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
            val frame = game.avatars.getFrame(rp.avatar, rp.facing, rp.stepInterp.spritePhase(), rp.running && rp.stepInterp.active, rp.surfing, rp.biking, rp.stepInterp.jumping)
            val sx = rp.stepInterp.renderX * tileSize
            val baseY = (mapH - 1 - rp.stepInterp.renderY) * tileSize
            val surfBob = if (rp.surfing) sin(rt.tileAnimTime * 4.2f) * 2.5f else 0f
            val sy = baseY + rp.stepInterp.jumpArcPixels(24f) + surfBob
            entities.add(DrawableEntity(rp.stepInterp.renderY) {
                if (!rp.surfing) drawShadowAt(sx, baseY, 0.90f, if (rp.stepInterp.jumping) 0.55f else 0.30f)
                if (rp.surfing) {
                    game.fieldFx.getSurfBlob(rp.facing)?.let { blob ->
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
            if (game.state.showNames) {
                nameplates.add(PendingNameplate(rp.username, sx + tileSize / 2f, sy + 28f * mapScale + 8f, UiTheme.blue))
            }
        }
    }

    private fun collectSelfAndFollowerEntities(mapH: Int, entities: MutableList<DrawableEntity>, nameplates: MutableList<PendingNameplate>) {
        val batch = game.batch
        if (game.state.showFollower && rt.followerVisible && game.state.party.isNotEmpty() && game.state.selfChar != null && !game.state.surfing) {
            val lead = game.state.party.getOrNull(game.state.followerSlotIndex) ?: game.state.party.first()
            val fStep = if (rt.followerStepInterp.active) rt.followerStepInterp.stepParity else ((rt.tileAnimTime * 1.4f).toInt() and 1)
            game.loadFollowerFrame(lead.speciesId, lead.isShiny, rt.followerFacing, fStep)?.let { fFrame ->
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

        game.state.selfChar?.let { self ->
            val sx = rt.playerStep.renderX * tileSize
            val baseY = (mapH - 1 - rt.playerStep.renderY) * tileSize
            val surfBob = if (game.state.surfing) sin(rt.tileAnimTime * 4.2f) * 2.5f else 0f
            val flyLift = if (rt.fieldSequenceKind == "fly_out" && rt.fieldSequenceTimer > 0.25f) {
                ((rt.fieldSequenceTimer - 0.25f) / 0.33f).coerceIn(0f, 1f) * 180f
            } else 0f
            val sy = baseY + rt.playerStep.jumpArcPixels(24f) + surfBob + flyLift

            val frame = when (rt.fieldSequenceKind) {
                "fishing_bite", "fishing_miss" -> {
                    val stage = if (rt.fieldSequenceTimer < 0.28f) ((rt.fieldSequenceTimer / 0.28f) * 3f).toInt().coerceIn(0, 3)
                    else if (rt.fieldSequenceKind == "fishing_bite" && rt.fieldSequenceTimer >= 1.15f) {
                        if (((rt.tileAnimTime * 12f).toInt() and 1) == 0) 2 else 3
                    } else 3
                    game.avatars.getFishingFrame(game.state.selfAvatar, self.facing, stage)
                }
                "hm_move" -> game.avatars.getFieldMoveFrame(game.state.selfAvatar, ((rt.fieldSequenceTimer * 8f).toInt() % 5))
                else -> game.avatars.getFrame(game.state.selfAvatar, self.facing, rt.playerStep.spritePhase(), rt.playerStep.active && rt.playerStep.running, game.state.surfing, game.state.biking, rt.playerStep.jumping)
            }

            entities.add(DrawableEntity(rt.playerStep.renderY) {
                if (!game.state.surfing) drawShadowAt(sx, baseY, 0.92f, if (rt.playerStep.jumping || flyLift > 1f) 0.55f else 0.30f)
                if (game.state.surfing) {
                    game.fieldFx.getSurfBlob(self.facing)?.let { blob ->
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
            if (rt.fieldSequenceKind != "ferry_sail" && game.state.showNames && game.state.showOwnName) {
                nameplates.add(PendingNameplate(self.username, sx + tileSize / 2f, sy + 28f * mapScale + 8f, UiTheme.accentHover))
            }
        }
    }

    private fun collectOverlayGroundEffects(mapH: Int, entities: MutableList<DrawableEntity>) {
        val batch = game.batch
        rt.groundEffects.forEach { fx ->
            if (fx.kind in setOf("sand", "bike_sand", "ripple", "dust")) return@forEach
            val p = (fx.age / fx.duration).coerceIn(0f, 1f)
            entities.add(DrawableEntity(fx.tileY + 0.6f) {
                val bx = fx.tileX * tileSize
                val by = (mapH - 1 - fx.tileY) * tileSize
                when (fx.kind) {
                    "tall_grass" -> game.fieldFx.getFrame("short_grass", if (p < 0.5f) 0 else 1)?.let { reg ->
                        val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                        batch.draw(reg, bx + (tileSize - rw) / 2f, by, rw, rh)
                    }
                    "exclamation" -> game.fieldFx.getFrame("exclamation", 0)?.let { reg ->
                        val pop = sin((p.coerceAtMost(0.35f) / 0.35f) * PI.toFloat()) * 10f
                        val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                        batch.draw(reg, bx + (tileSize - rw) / 2f, by + tileSize + 28f + pop, rw, rh)
                    }
                    "cut", "rock_smash" -> game.fieldFx.getFrame("cut_grass", 0)?.let { reg ->
                        val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale; val spread = p * 26f
                        batch.color = Color(1f, if (fx.kind == "rock_smash") 0.78f else 1f, if (fx.kind == "rock_smash") 0.5f else 1f, 1f - p)
                        for (k in 0 until 4) {
                            val dx = if (k % 2 == 0) -spread else spread
                            val dy = if (k < 2) spread else -spread * 0.6f
                            batch.draw(reg, bx + tileSize / 2f - rw / 2f + dx, by + tileSize / 2f - rh / 2f + dy, rw, rh)
                        }
                        batch.color = Color.WHITE
                    }
                    "heal_ball" -> game.fieldFx.getFrame("pokeball_glow", 0)?.let { reg ->
                        val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                        batch.color = Color(1f, 0.95f, 0.4f, 0.45f + 0.55f * abs(sin(fx.age * 10f)))
                        for (i in 0 until game.state.party.size.coerceIn(1, 6)) {
                            batch.draw(reg, bx - 12f + (i % 3) * 18f, by + 26f + (i / 3) * 16f, rw, rh)
                        }
                        batch.color = Color.WHITE
                    }
                    "bird" -> game.fieldFx.getFrame("bird", 0)?.let { reg ->
                        val rw = reg.regionWidth * mapScale; val rh = reg.regionHeight * mapScale
                        val lift = if (p < 0.4f) (1f - p / 0.4f) * 160f else ((p - 0.4f) / 0.6f) * 220f
                        batch.draw(reg, bx + (tileSize - rw) / 2f, by + 16f + lift, rw, rh)
                    }
                }
            })
        }
    }

    private fun renderSailingCutscene(hudProjection: Matrix4, hudW: Float, hudH: Float) {
        val p = (rt.fieldSequenceTimer / rt.fieldSequenceDuration.coerceAtLeast(0.1f)).coerceIn(0f, 1f)
        val alpha = minOf((p / 0.14f).coerceIn(0f, 1f), ((1f - p) / 0.14f).coerceIn(0f, 1f))
        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = hudProjection
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        val horizonY = hudH * 0.62f
        val skyCol = if (rt.sailingVessel == "submarine") Color(0.03f, 0.10f, 0.22f, alpha) else Color(0.22f, 0.56f, 0.88f, alpha)
        val seaCol = if (rt.sailingVessel == "submarine") Color(0.02f, 0.14f, 0.28f, alpha) else Color(0.08f, 0.34f, 0.66f, alpha)
        shapeRenderer.rect(0f, horizonY, hudW, hudH - horizonY, skyCol, skyCol, Color(skyCol.r * 0.7f, skyCol.g * 0.8f, skyCol.b, alpha), Color(skyCol.r * 0.7f, skyCol.g * 0.8f, skyCol.b, alpha))
        shapeRenderer.rect(0f, 0f, hudW, horizonY, Color(seaCol.r * 0.7f, seaCol.g * 0.8f, seaCol.b, alpha), Color(seaCol.r * 0.7f, seaCol.g * 0.8f, seaCol.b, alpha), seaCol, seaCol)
        shapeRenderer.color = Color(0.60f, 0.88f, 1f, 0.35f * alpha)
        for (row in 0 until 7) {
            val wy = 40f + row * (horizonY - 60f) / 7f
            var wx = -((rt.tileAnimTime * (140f + row * 18f)) % 180f)
            while (wx < hudW + 180f) {
                shapeRenderer.rectLine(wx, wy, wx + 68f, wy, 3f)
                wx += 180f
            }
        }
        shapeRenderer.end()

        val batch = game.batch
        batch.projectionMatrix = hudProjection
        batch.begin()
        val vesselReg = if (rt.sailingVessel == "boat") game.fieldFx.getBoatRight() else (game.fieldFx.getFrame("ss_tidal", 0) ?: game.fieldFx.getBoatRight())
        val boatX = hudW * 0.12f + hudW * 0.72f * p
        val boatY = horizonY * 0.54f + sin(rt.tileAnimTime * 6.5f) * 7f
        game.fieldFx.getFrame("ripple", ((rt.tileAnimTime * 8f).toInt() % game.fieldFx.frameCount("ripple").coerceAtLeast(1)))?.let { rip ->
            batch.color = Color(1f, 1f, 1f, 0.75f * alpha)
            for (k in 1..3) batch.draw(rip, boatX - k * 42f, boatY - 8f, 48f, 48f)
        }
        if (vesselReg != null) {
            val scale = if (rt.sailingVessel == "boat") 4.0f else 3.0f
            val vw = vesselReg.regionWidth * scale; val vh = vesselReg.regionHeight * scale
            batch.color = Color(1f, 1f, 1f, alpha)
            batch.draw(vesselReg, boatX - vw / 2f, boatY, vw, vh)
        }
        val bannerText = if (rt.sailingVessel == "submarine") "Sumergiéndose hacia ${rt.sailingDestName}..." else "Navegando hacia ${rt.sailingDestName}..."
        glyphLayout.setText(worldFont, bannerText)
        val bw = glyphLayout.width + 44f; val bh = 38f
        batch.color = Color(0.03f, 0.05f, 0.09f, 0.82f * alpha)
        batch.draw(pixelTex, (hudW - bw) / 2f, 64f, bw, bh)
        batch.color = Color.WHITE
        worldFont.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, alpha)
        worldFont.draw(batch, bannerText, (hudW - glyphLayout.width) / 2f, 64f + (bh + glyphLayout.height) / 2f)
        batch.end()
    }

    private fun drawNameplate(text: String, cx: Float, y: Float, color: Color) {
        glyphLayout.setText(worldFont, text)
        val padX = 7f; val padY = 4f
        val x = cx - glyphLayout.width / 2f
        game.batch.color = Color(0.04f, 0.06f, 0.10f, 0.72f)
        game.batch.draw(pixelTex, x - padX, y - glyphLayout.height - padY, glyphLayout.width + padX * 2f, glyphLayout.height + padY * 2f)
        game.batch.color = Color.WHITE
        worldFont.color = color
        worldFont.draw(game.batch, text, x, y)
    }

    fun dispose() {
        pixelTex.dispose()
    }
}
