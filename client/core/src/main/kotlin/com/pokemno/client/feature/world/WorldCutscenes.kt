package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.BitmapFont
import com.badlogic.gdx.graphics.g2d.GlyphLayout
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.math.Matrix4
import com.pokemno.client.app.AppServices
import com.pokemno.client.ui.UiTheme
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.sin

/** Manages overworld timed cutscenes (ferry sailing, Fly takeoff, fishing, HM moves, battle wipe, warp fades). */
internal class WorldCutscenes(
    services: AppServices,
    private val rt: WorldRuntimeState,
    private val onEnterBattle: () -> Unit,
) {
    private val batch = services.batch
    private val state = services.state
    private val fieldFx = services.fieldFx
    private val assets = services.assets
    private val audio = services.audio
    private val ws = services.ws
    var fieldSequenceKind: String = ""
        private set
    var fieldSequenceTimer: Float = 0f
        private set
    var fieldSequenceDuration: Float = 0f
        private set
    private var fieldSequenceOnEnd: (() -> Unit)? = null
    var sailingVessel: String = "boat"
    var sailingDestName: String = ""
    var warpFadeAlpha: Float = 0.55f
    var battleWipeProgress: Float = 0f
        private set
    var battleWipeActive: Boolean = false
        private set
    private var battleWipeStyle: String = "stripes"
    private var battleWipeVariantCounter: Int = 0
    private var pendingBattleAfterWipe: Boolean = false
    private var lastFishingDotCount: Int = 0
    private var doorStepStarted: Boolean = false
    private var doorCloseStarted: Boolean = false
    private var doorTargetX: Int = 0
    private var doorTargetY: Int = 0
    private var doorExitLandX: Int = 0
    private var doorExitLandY: Int = 0
    private var fieldMoveBannerTimer: Float = 0f
    private var fieldMoveBannerDuration: Float = 0.85f
    private var fieldMoveBannerSpeciesId: Int = 0
    private var fieldMoveBannerIsShiny: Boolean = false
    private var fieldMoveBannerText: String = ""
    private var flashScreenAlpha: Float = 0f

    private val worldFont: BitmapFont = services.skin.getFont("tiny-font")
    private val glyphLayout = GlyphLayout()
    private val pixelTex: Texture = Pixmap(1, 1, Pixmap.Format.RGBA8888).let { pm ->
        pm.setColor(Color.WHITE)
        pm.fill()
        Texture(pm).also { pm.dispose() }
    }

    fun isRunning(): Boolean = fieldSequenceKind.isNotEmpty() || battleWipeActive

    fun startSequence(kind: String, duration: Float, onEnd: () -> Unit) {
        fieldSequenceKind = kind
        fieldSequenceTimer = 0f
        fieldSequenceDuration = duration.coerceAtLeast(0.05f)
        fieldSequenceOnEnd = onEnd
        lastFishingDotCount = 0
    }

    fun startBattleWipe(kind: String = "wild", trainerName: String = "") {
        battleWipeActive = true
        battleWipeProgress = 0f
        pendingBattleAfterWipe = true
        battleWipeVariantCounter++
        val isBoss = trainerName.contains("Líder", true) ||
            trainerName.contains("Alto Mando", true) ||
            trainerName.contains("Campeón", true) ||
            trainerName.contains("Magno", true) ||
            trainerName.contains("Aquiles", true)
        battleWipeStyle = when {
            isBoss -> "boss_slice"
            kind == "trainer" -> "pokeball"
            kind == "fishing" || kind == "water" || state.surfing -> "wave"
            (battleWipeVariantCounter and 1) == 0 -> "curtain"
            else -> "stripes"
        }
        audio.playSfx("battle_start")
    }

    fun showFieldMoveBanner(moveLabel: String) {
        val mon = state.party.firstOrNull { it.hp > 0 } ?: state.party.firstOrNull() ?: return
        fieldMoveBannerSpeciesId = mon.speciesId
        fieldMoveBannerIsShiny = mon.isShiny
        val monName = mon.nickname.ifBlank { mon.name }.ifBlank { "Pokémon" }
        fieldMoveBannerText = "¡$monName usó $moveLabel!"
        fieldMoveBannerDuration = 0.88f
        fieldMoveBannerTimer = 0.001f
        if (mon.speciesId > 0) audio.playCry(mon.speciesId)
    }

    fun startFlySequence(destMapId: String) {
        val self = state.selfChar ?: return ws.sendFlyToMap(destMapId)
        showFieldMoveBanner("Vuelo")
        audio.playSfx("fly")
        rt.groundEffects.add(ActiveGroundFx("bird_out", self.x.toFloat(), self.y.toFloat(), duration = 0.80f))
        startSequence("fly_out", 0.78f) {
            warpFadeAlpha = 1.0f
            rt.flyLandingPending = true
            ws.sendFlyToMap(destMapId)
        }
    }

    fun startFlyLandSequence(landX: Int, landY: Int) {
        rt.flyLandingPending = false
        audio.playSfx("fly", 0.85f)
        rt.groundEffects.add(ActiveGroundFx("bird_in", landX.toFloat(), landY.toFloat(), duration = 0.70f))
        startSequence("fly_in", 0.68f) {
            rt.playerStep.snapTo(landX, landY)
            rt.snapFollowerBehind(landX, landY, pokemno.v1.Pokemno.Direction.DIRECTION_DOWN)
        }
    }

    fun startTrainerApproachSequence(
        npcId: String,
        sprite: String,
        trainerX: Int,
        trainerY: Int,
        playerX: Int,
        playerY: Int,
        onEnd: () -> Unit,
    ) {
        val dx = playerX - trainerX
        val dy = playerY - trainerY
        val dist = abs(dx) + abs(dy)
        val facing = when {
            abs(dx) >= abs(dy) && dx > 0 -> "right"
            abs(dx) >= abs(dy) && dx < 0 -> "left"
            dy > 0 -> "down"
            else -> "up"
        }
        val stepX = dx.coerceIn(-1, 1)
        val stepY = dy.coerceIn(-1, 1)
        val stopX = if (dist > 1) playerX - stepX else trainerX
        val stopY = if (dist > 1) playerY - stepY else trainerY
        val walkSteps = (dist - 1).coerceAtLeast(0)
        val walkDur = walkSteps * 0.22f
        val totalDur = 0.45f + walkDur + 0.22f
        // Player faces the spotting trainer
        state.selfChar?.let { self ->
            val pFace = when (facing) {
                "right" -> pokemno.v1.Pokemno.Direction.DIRECTION_LEFT
                "left" -> pokemno.v1.Pokemno.Direction.DIRECTION_RIGHT
                "down" -> pokemno.v1.Pokemno.Direction.DIRECTION_UP
                else -> pokemno.v1.Pokemno.Direction.DIRECTION_DOWN
            }
            state.selfChar = self.toBuilder().setFacing(pFace).build()
        }
        rt.approachingTrainer = ApproachingTrainerAnim(
            npcId = npcId,
            sprite = sprite,
            startX = trainerX.toFloat(),
            startY = trainerY.toFloat(),
            targetX = stopX.toFloat(),
            targetY = stopY.toFloat(),
            facing = facing,
            walkStartDelay = 0.45f,
            walkDuration = walkDur,
        )
        startSequence("trainer_spot", totalDur) {
            rt.approachingTrainer = null
            onEnd()
        }
    }

    fun startHealCenterSequence(npcId: String, fxX: Int, fxY: Int, partySize: Int, onEnd: () -> Unit) {
        val balls = partySize.coerceIn(1, 6)
        val dur = 0.18f + balls * 0.14f + 0.72f + 0.36f
        rt.activeHeal = ActiveHealCenterAnim(npcId, fxX.toFloat(), fxY.toFloat(), balls, duration = dur)
        if (npcId.isNotBlank()) {
            rt.talkingNpcId = npcId
            rt.talkingNpcFacing = "left"
        }
        startSequence("heal_center", dur) {
            rt.activeHeal = null
            if (npcId.isNotBlank()) rt.talkingNpcFacing = "down"
            onEnd()
        }
    }

    fun startFlashSequence(onEnd: () -> Unit) {
        showFieldMoveBanner("Destello")
        flashScreenAlpha = 0.92f
        rt.flashMapId = state.mapId
        rt.flashTargetBoost = 1f
        audio.playSfx("shiny", 0.9f)
        startSequence("hm_flash", 0.75f) {
            onEnd()
        }
    }

    fun startFerrySail(vessel: String, destName: String, npcId: String) {
        sailingVessel = vessel.ifBlank { "boat" }
        sailingDestName = destName
        audio.playSfx("sail")
        audio.playMusicById("MUS_SAILING")
        startSequence("ferry_sail", 1.85f) {
            warpFadeAlpha = 1.0f
            ws.sendConfirmFerry(npcId)
        }
    }

    fun doorSfxName(sound: String): String = when (sound) {
        "sliding" -> "sliding_door"
        "arena" -> "arena_door"
        else -> "door"
    }

    fun startDoorEnterSequence(door: DoorInfo, dir: pokemno.v1.Pokemno.Direction, run: Boolean) {
        val self = state.selfChar ?: return ws.sendMoveStep(dir, run)
        state.selfChar = self.toBuilder().setFacing(dir).build()
        audio.playSfx(doorSfxName(door.sound))
        rt.activeDoor = ActiveDoorAnim(
            mapId = state.mapId,
            x = door.x,
            y = door.y,
            sprite = door.sprite,
            size = door.size,
            opening = true,
            frameDur = 0.06f,
            holdOpen = true,
        )
        rt.playerHiddenInDoor = false
        doorStepStarted = false
        doorCloseStarted = false
        doorTargetX = door.x
        doorTargetY = door.y
        startSequence("door_enter", 0.54f) {
            warpFadeAlpha = 0.95f
            rt.playerHiddenInDoor = true
            rt.doorEnterInFlight = true
            ws.sendMoveStep(dir, run)
        }
    }

    fun startDoorExitSequence(door: DoorInfo, landX: Int, landY: Int) {
        audio.playSfx(doorSfxName(door.sound))
        rt.activeDoor = ActiveDoorAnim(
            mapId = state.mapId,
            x = door.x,
            y = door.y,
            sprite = door.sprite,
            size = door.size,
            opening = true,
            frameDur = 0.055f,
            holdOpen = true,
        )
        rt.playerStep.snapTo(door.x, door.y)
        rt.playerHiddenInDoor = true
        doorStepStarted = false
        doorCloseStarted = false
        doorExitLandX = landX
        doorExitLandY = landY
        startSequence("door_exit", 0.54f) {
            rt.playerHiddenInDoor = false
            rt.playerStep.snapTo(landX, landY)
            rt.snapFollowerBehind(landX, landY, pokemno.v1.Pokemno.Direction.DIRECTION_DOWN)
        }
    }

    fun update(delta: Float, showToast: (String, Float) -> Unit): Boolean {
        if (warpFadeAlpha > 0f) warpFadeAlpha = (warpFadeAlpha - delta * 2.6f).coerceAtLeast(0f)
        if (flashScreenAlpha > 0f) flashScreenAlpha = (flashScreenAlpha - delta * 1.9f).coerceAtLeast(0f)
        if (fieldMoveBannerTimer > 0f) {
            fieldMoveBannerTimer += delta
            if (fieldMoveBannerTimer >= fieldMoveBannerDuration) fieldMoveBannerTimer = 0f
        }
        rt.activeHeal?.let { heal ->
            val placed = heal.placedBalls()
            if (placed > 0 && placed - 1 > heal.lastBallSfxIdx) {
                heal.lastBallSfxIdx = placed - 1
                audio.playSfx("blip", 0.8f)
            }
            if (heal.isPulsing() && !heal.healJinglePlayed) {
                heal.healJinglePlayed = true
                audio.playSfx("heal")
            }
            if (heal.isBowing() && heal.npcId.isNotBlank()) {
                rt.talkingNpcFacing = "down"
            }
        }

        if (fieldSequenceKind.isNotEmpty()) {
            fieldSequenceTimer += delta
            if (fieldSequenceKind == "fishing_bite" || fieldSequenceKind == "fishing_miss") {
                val dots = ((fieldSequenceTimer - 0.25f) / 0.28f).toInt().coerceIn(0, 4)
                if (dots > lastFishingDotCount && dots <= 3) {
                    lastFishingDotCount = dots
                    showToast("Pesca: " + "· ".repeat(dots).trim(), 0.5f)
                    audio.playSfx("blip", 0.5f)
                }
                if (fieldSequenceKind == "fishing_bite" && lastFishingDotCount == 3 && fieldSequenceTimer >= 1.15f) {
                    lastFishingDotCount = 4
                    state.selfChar?.let { self ->
                        rt.groundEffects.add(ActiveGroundFx("exclamation", self.x.toFloat(), self.y.toFloat(), duration = 0.55f))
                    }
                    audio.playSfx("exclamation")
                    showToast("¡Oh! ¡Han picado!", 0.7f)
                }
            }
            if (fieldSequenceKind == "door_enter") {
                if (!doorStepStarted && fieldSequenceTimer >= 0.18f) {
                    doorStepStarted = true
                    rt.playerStep.startStep(doorTargetX, doorTargetY, running = false, surfing = false, biking = state.biking, jumping = false)
                }
                if (!doorCloseStarted && fieldSequenceTimer >= 0.36f) {
                    doorCloseStarted = true
                    rt.playerHiddenInDoor = true
                    rt.activeDoor?.startClosing()
                }
                if (fieldSequenceTimer >= 0.46f) {
                    warpFadeAlpha = maxOf(warpFadeAlpha, ((fieldSequenceTimer - 0.46f) / 0.08f).coerceIn(0f, 1f) * 0.95f)
                }
            }
            if (fieldSequenceKind == "door_exit") {
                if (!doorStepStarted && fieldSequenceTimer >= 0.16f) {
                    doorStepStarted = true
                    rt.playerHiddenInDoor = false
                    if (doorExitLandX != rt.playerStep.toX.toInt() || doorExitLandY != rt.playerStep.toY.toInt()) {
                        rt.playerStep.startStep(doorExitLandX, doorExitLandY, running = false, surfing = false, biking = false, jumping = false)
                    }
                }
                if (!doorCloseStarted && fieldSequenceTimer >= 0.36f) {
                    doorCloseStarted = true
                    rt.activeDoor?.startClosing()
                }
            }
            if (fieldSequenceTimer >= fieldSequenceDuration) {
                val cb = fieldSequenceOnEnd
                fieldSequenceKind = ""
                fieldSequenceOnEnd = null
                cb?.invoke()
            }
        }

        if (battleWipeActive) {
            battleWipeProgress += delta / 0.52f
            if (battleWipeProgress >= 1f) {
                battleWipeActive = false
                battleWipeProgress = 0f
                if (pendingBattleAfterWipe) {
                    pendingBattleAfterWipe = false
                    onEnterBattle()
                    return true
                }
            }
        }
        return false
    }

    fun renderOverlays(shapeRenderer: ShapeRenderer, hudProjection: Matrix4, hudW: Float, hudH: Float) {
        if (fieldSequenceKind == "ferry_sail") {
            renderSailingCutscene(shapeRenderer, hudProjection, hudW, hudH)
        }
        if (fieldMoveBannerTimer > 0f) {
            renderFieldMoveBanner(shapeRenderer, hudProjection, hudW, hudH)
        }
        if (flashScreenAlpha > 0.01f) {
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudProjection
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            shapeRenderer.color = Color(1f, 0.99f, 0.90f, flashScreenAlpha)
            shapeRenderer.rect(0f, 0f, hudW, hudH)
            shapeRenderer.end()
        }
        if (warpFadeAlpha > 0.01f) {
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudProjection
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            shapeRenderer.color = Color(0.03f, 0.04f, 0.06f, warpFadeAlpha)
            shapeRenderer.rect(0f, 0f, hudW, hudH)
            shapeRenderer.end()
        }
        if (battleWipeActive) {
            Gdx.gl.glEnable(GL20.GL_BLEND)
            Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
            shapeRenderer.projectionMatrix = hudProjection
            shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
            val p = battleWipeProgress.coerceIn(0f, 1f)
            if (p < 0.32f) {
                val a = (abs(sin((p / 0.32f) * PI.toFloat() * 4f)) * 0.72f).coerceIn(0f, 0.72f)
                shapeRenderer.color = if (battleWipeStyle == "boss_slice") Color(1f, 0.92f, 0.55f, a) else Color(1f, 1f, 1f, a)
                shapeRenderer.rect(0f, 0f, hudW, hudH)
            } else {
                val wp = ((p - 0.32f) / 0.68f).coerceIn(0f, 1f)
                when (battleWipeStyle) {
                    "pokeball" -> {
                        val maxR = kotlin.math.hypot(hudW.toDouble(), hudH.toDouble()).toFloat() * 0.65f
                        val r = maxR * wp
                        shapeRenderer.color = Color(0.02f, 0.03f, 0.05f, 1f)
                        shapeRenderer.circle(hudW / 2f, hudH / 2f, r, 48)
                        shapeRenderer.color = Color(0.75f, 0.14f, 0.18f, 0.85f * (1f - wp * 0.7f))
                        shapeRenderer.arc(hudW / 2f, hudH / 2f, r * 0.92f, 0f, 180f, 36)
                        shapeRenderer.color = Color(0.02f, 0.03f, 0.05f, 1f)
                        shapeRenderer.rect(hudW / 2f - r, hudH / 2f - 10f, r * 2f, 20f)
                        shapeRenderer.color = Color(0.95f, 0.96f, 0.98f, 0.9f * (1f - wp * 0.8f))
                        shapeRenderer.circle(hudW / 2f, hudH / 2f, (r * 0.16f).coerceAtLeast(8f), 24)
                    }
                    "wave" -> {
                        val bands = 16
                        val bandH = hudH / bands
                        shapeRenderer.color = Color(0.02f, 0.06f, 0.14f, 1f)
                        for (i in 0 until bands) {
                            val lag = (sin(i * 0.7f + wp * 5f) * 0.14f)
                            val w = hudW * (wp * 1.2f + lag).coerceIn(0f, 1f)
                            shapeRenderer.rect(0f, i * bandH, w, bandH + 1f)
                        }
                    }
                    "curtain" -> {
                        val cols = 12
                        val colW = hudW / cols
                        shapeRenderer.color = Color(0.02f, 0.03f, 0.05f, 1f)
                        for (i in 0 until cols) {
                            val h = hudH * wp
                            if (i % 2 == 0) shapeRenderer.rect(i * colW, 0f, colW + 1f, h)
                            else shapeRenderer.rect(i * colW, hudH - h, colW + 1f, h)
                        }
                    }
                    "boss_slice" -> {
                        val topH = hudH * 0.52f * wp
                        shapeRenderer.color = Color(0.03f, 0.03f, 0.05f, 1f)
                        shapeRenderer.rect(0f, 0f, hudW, topH)
                        shapeRenderer.rect(0f, hudH - topH, hudW, topH)
                        shapeRenderer.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, 0.9f * (1f - wp * 0.6f))
                        shapeRenderer.rect(0f, topH - 4f, hudW, 5f)
                        shapeRenderer.rect(0f, hudH - topH - 1f, hudW, 5f)
                    }
                    else -> {
                        val stripes = 8
                        val stripeH = hudH / stripes
                        shapeRenderer.color = Color(0.02f, 0.03f, 0.05f, 1f)
                        for (i in 0 until stripes) {
                            val w = hudW * wp
                            if (i % 2 == 0) shapeRenderer.rect(0f, i * stripeH, w, stripeH + 1f)
                            else shapeRenderer.rect(hudW - w, i * stripeH, w, stripeH + 1f)
                        }
                    }
                }
            }
            shapeRenderer.end()
        }
    }

    /** Classic GBA Emerald FLDEFF_FIELD_MOVE_SHOW_MON horizontal ribbon with Pokémon sprite. */
    private fun renderFieldMoveBanner(shapeRenderer: ShapeRenderer, hudProjection: Matrix4, hudW: Float, hudH: Float) {
        val p = (fieldMoveBannerTimer / fieldMoveBannerDuration.coerceAtLeast(0.1f)).coerceIn(0f, 1f)
        val env = when {
            p < 0.16f -> p / 0.16f
            p > 0.80f -> (1f - p) / 0.20f
            else -> 1f
        }.coerceIn(0f, 1f)
        val bandH = 126f * env
        val bandY = hudH * 0.50f - bandH / 2f

        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = hudProjection
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        shapeRenderer.rect(
            0f, bandY, hudW, bandH,
            Color(0.06f, 0.22f, 0.36f, 0.88f * env), Color(0.09f, 0.38f, 0.52f, 0.88f * env),
            Color(0.14f, 0.52f, 0.64f, 0.88f * env), Color(0.08f, 0.28f, 0.44f, 0.88f * env),
        )
        shapeRenderer.color = Color(0.75f, 0.95f, 1f, 0.85f * env)
        shapeRenderer.rect(0f, bandY, hudW, 3f)
        shapeRenderer.rect(0f, bandY + bandH - 3f, hudW, 3f)
        // Diagonal speed lines
        shapeRenderer.color = Color(0.70f, 0.94f, 1f, 0.24f * env)
        val shift = (fieldMoveBannerTimer * 780f) % 220f
        var lx = -shift
        while (lx < hudW + 220f) {
            shapeRenderer.rect(lx, bandY + bandH * 0.24f, 92f, 4f)
            shapeRenderer.rect(lx + 65f, bandY + bandH * 0.70f, 70f, 3f)
            lx += 220f
        }
        shapeRenderer.end()

        batch.projectionMatrix = hudProjection
        batch.begin()
        val slideX = hudW * (0.72f - 0.44f * p)
        assets.loadPokemonSprite(fieldMoveBannerSpeciesId, "front", fieldMoveBannerIsShiny)?.let { spr ->
            val sw = spr.width * 2.5f
            val sh = spr.height * 2.5f
            batch.color = Color(1f, 1f, 1f, env)
            batch.draw(spr, slideX - sw / 2f, hudH * 0.50f - sh / 2f, sw, sh)
        }
        if (fieldMoveBannerText.isNotBlank()) {
            glyphLayout.setText(worldFont, fieldMoveBannerText)
            worldFont.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, env)
            worldFont.draw(batch, fieldMoveBannerText, hudW * 0.50f - glyphLayout.width / 2f, bandY + 26f)
        }
        batch.color = Color.WHITE
        batch.end()
    }

    private fun renderSailingCutscene(shapeRenderer: ShapeRenderer, hudProjection: Matrix4, hudW: Float, hudH: Float) {
        val p = (fieldSequenceTimer / fieldSequenceDuration.coerceAtLeast(0.1f)).coerceIn(0f, 1f)
        val alpha = minOf((p / 0.14f).coerceIn(0f, 1f), ((1f - p) / 0.14f).coerceIn(0f, 1f))
        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = hudProjection
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        val horizonY = hudH * 0.62f
        val skyCol = if (sailingVessel == "submarine") Color(0.03f, 0.10f, 0.22f, alpha) else Color(0.22f, 0.56f, 0.88f, alpha)
        val seaCol = if (sailingVessel == "submarine") Color(0.02f, 0.14f, 0.28f, alpha) else Color(0.08f, 0.34f, 0.66f, alpha)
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

        batch.projectionMatrix = hudProjection
        batch.begin()
        val vesselReg = if (sailingVessel == "boat") fieldFx.getBoatRight() else (fieldFx.getFrame("ss_tidal", 0) ?: fieldFx.getBoatRight())
        val boatX = hudW * 0.12f + hudW * 0.72f * p
        val boatY = horizonY * 0.54f + sin(rt.tileAnimTime * 6.5f) * 7f
        fieldFx.getFrame("ripple", ((rt.tileAnimTime * 8f).toInt() % fieldFx.frameCount("ripple").coerceAtLeast(1)))?.let { rip ->
            batch.color = Color(1f, 1f, 1f, 0.75f * alpha)
            for (k in 1..3) batch.draw(rip, boatX - k * 42f, boatY - 8f, 48f, 48f)
        }
        if (vesselReg != null) {
            val scale = if (sailingVessel == "boat") 4.0f else 3.0f
            val vw = vesselReg.regionWidth * scale; val vh = vesselReg.regionHeight * scale
            batch.color = Color(1f, 1f, 1f, alpha)
            batch.draw(vesselReg, boatX - vw / 2f, boatY, vw, vh)
        }
        val bannerText = if (sailingVessel == "submarine") "Sumergiéndose hacia $sailingDestName..." else "Navegando hacia $sailingDestName..."
        glyphLayout.setText(worldFont, bannerText)
        val bw = glyphLayout.width + 44f; val bh = 38f
        batch.color = Color(0.03f, 0.05f, 0.09f, 0.82f * alpha)
        batch.draw(pixelTex, (hudW - bw) / 2f, 64f, bw, bh)
        batch.color = Color.WHITE
        worldFont.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, alpha)
        worldFont.draw(batch, bannerText, (hudW - glyphLayout.width) / 2f, 64f + (bh + glyphLayout.height) / 2f)
        batch.end()
    }

    fun dispose() {
        pixelTex.dispose()
    }
}
