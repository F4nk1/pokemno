package com.pokemno.client.feature.battle

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.graphics.g2d.TextureRegion
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.math.Matrix4
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.pokemno.client.app.AssetStore
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState
import com.pokemno.client.feature.world.LightingProfile
import com.pokemno.client.feature.world.MapPack
import com.pokemno.client.ui.UiTheme
import pokemno.v1.Pokemno
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.cos
import kotlin.math.sin

/** Mutable visual FX timers and sprite motion parameters rendered by [BattleRenderer]. */
internal class BattleFxState {
    var animTime = 0f
    var introFadeAlpha = 0.95f
    var introSlideProgress = 0f
    var shakeOpponent = 0f
    var shakePlayer = 0f
    var blinkOpponent = 0f
    var blinkPlayer = 0f
    var lungeOpponent = 0f
    var lungePlayer = 0f
    var faintDropOpponent = 0f
    var faintDropPlayer = 0f
    var oppHiddenInBall = false
    var oppCatchShrink = 0f // 0 = normal, 1 = fully absorbed into open Poké Ball
    var shinySparkleTimer = 0f
    var shinySparkleSide = ""

    var attackFxTimer = 0f
    var attackFxDuration = 0.45f
    var attackFxColor: Color = Color.WHITE
    var attackFxCategory = "physical"
    var attackFxMoveType = ""
    var attackFxTargetSide = "opponent"

    var oppEntryTimer = 0f
    var oppEntryStyle = BattleAnimationProfile.Style.HOP_DOUBLE
    var playerEntryTimer = 0f
    var playerEntryStyle = BattleAnimationProfile.Style.SQUASH_STRETCH
    var trainerThrowTimer = 0f
    var oppAnimDrawables: Array<TextureRegionDrawable>? = null
    var lastOppAnimIdx = -1

    var flashAlpha = 0f
    var flashColor: Color = Color.WHITE
    var currentWeather = "none"
}

/** Renders battle backdrops, 2-frame sprite animations, species entry motions, trainer throw, native pixel-art FX, and 3-frame Poké Ball captures. */
internal class BattleRenderer(
    private val batch: SpriteBatch,
    private val state: GameState,
    private val maps: MapPack,
    private val assets: AssetStore,
) {
    fun bindOpponentAnimFrames(fx: BattleFxState, mon: Pokemno.PokemonView) {
        val frames = assets.loadPokemonAnimFrontFrames(mon.speciesId, mon.isShiny, mon.formId)
        fx.oppAnimDrawables = frames?.map { TextureRegionDrawable(it) }?.toTypedArray()
        fx.lastOppAnimIdx = -1
        fx.oppEntryStyle = BattleAnimationProfile.styleFor(mon.speciesId, mon.typesList)
    }

    fun bindPlayerEntryStyle(fx: BattleFxState, mon: Pokemno.PokemonView) {
        fx.playerEntryStyle = BattleAnimationProfile.styleFor(mon.speciesId, mon.typesList)
    }

    fun applyBeatFx(
        beat: BattleBeat,
        cur: Pokemno.BattleState?,
        pendingFinal: Pokemno.BattleState?,
        fx: BattleFxState,
        audio: AudioManager,
        speedScale: Float,
        onMegaRefresh: (Pokemno.BattleState) -> Unit,
        onSwitchRefresh: (String, Pokemno.BattleState) -> Unit,
    ) {
        when (beat.kind) {
            "intro" -> cur?.let {
                bindOpponentAnimFrames(fx, it.opponentMon)
                bindPlayerEntryStyle(fx, it.playerMon)
                fx.oppEntryTimer = 0.78f
                fx.playerEntryTimer = 0.72f
                fx.trainerThrowTimer = 0.70f
                if (it.opponentMon.speciesId > 0) audio.playCry(it.opponentMon.speciesId)
                if (it.opponentMon.isShiny) { fx.shinySparkleTimer = 0.90f; fx.shinySparkleSide = "opponent"; audio.playSfx("shiny") }
                else if (it.playerMon.isShiny) { fx.shinySparkleTimer = 0.90f; fx.shinySparkleSide = "player"; audio.playSfx("shiny") }
            }
            "damage" -> {
                if (beat.side == "opponent") { fx.lungePlayer = 0.24f; fx.shakeOpponent = 0.36f; fx.blinkOpponent = 0.36f }
                else { fx.lungeOpponent = 0.24f; fx.shakePlayer = 0.36f; fx.blinkPlayer = 0.36f }
                fx.attackFxTargetSide = beat.side.ifBlank { "opponent" }
                fx.attackFxCategory = beat.moveCategory.ifBlank { "physical" }
                fx.attackFxMoveType = beat.moveType
                fx.attackFxColor = BattleCards.typeColorFromConst(beat.moveType)
                fx.attackFxDuration = 0.44f * speedScale
                fx.attackFxTimer = fx.attackFxDuration
                when (beat.effectiveness) {
                    2 -> { audio.playSfx("super_effective"); fx.flashColor = Color(1f, 0.92f, 0.65f, 1f); fx.flashAlpha = 0.30f }
                    1 -> { audio.playSfx("not_effective"); fx.flashColor = Color(0.8f, 0.85f, 0.9f, 1f); fx.flashAlpha = 0.14f }
                    -1 -> audio.playSfx("blip")
                    else -> { audio.playSfx("hit"); fx.flashColor = Color(1f, 0.96f, 0.88f, 1f); fx.flashAlpha = 0.22f }
                }
            }
            "heal" -> { audio.playSfx("heal", 0.7f); fx.flashColor = UiTheme.accentHover; fx.flashAlpha = 0.16f }
            "status_move" -> {
                fx.attackFxTargetSide = beat.side.ifBlank { "player" }
                fx.attackFxCategory = "status"
                fx.attackFxMoveType = beat.moveType
                fx.attackFxColor = BattleCards.typeColorFromConst(beat.moveType)
                fx.attackFxDuration = 0.48f * speedScale
                fx.attackFxTimer = fx.attackFxDuration
                audio.playSfx("stat_up", 0.75f)
            }
            "status", "stat" -> audio.playSfx(
                when {
                    beat.text.contains("bajó", true) || beat.text.contains("redujo", true) -> "stat_down"
                    beat.text.contains("subió", true) || beat.text.contains("aumentó", true) -> "stat_up"
                    else -> "blip"
                },
                0.70f,
            )
            "catch" -> { audio.playSfx("ball"); fx.oppHiddenInBall = false; fx.oppCatchShrink = 0f }
            "faint" -> { audio.playSfx("faint"); if (beat.side == "opponent") fx.faintDropOpponent = 0.01f else fx.faintDropPlayer = 0.01f }
            "mega" -> {
                audio.playSfx("mega"); fx.flashColor = UiTheme.violet; fx.flashAlpha = 0.48f
                pendingFinal?.let { fs ->
                    onMegaRefresh(fs)
                    bindOpponentAnimFrames(fx, fs.opponentMon)
                    bindPlayerEntryStyle(fx, fs.playerMon)
                    if (beat.side == "player") fx.playerEntryTimer = 0.65f else fx.oppEntryTimer = 0.65f
                    audio.playCry(if (beat.side == "player") fs.playerMon.speciesId else fs.opponentMon.speciesId)
                }
            }
            "switch" -> {
                audio.playSfx("switch"); fx.faintDropOpponent = 0f; fx.faintDropPlayer = 0f; fx.oppHiddenInBall = false; fx.oppCatchShrink = 0f
                pendingFinal?.let { fs ->
                    onSwitchRefresh(beat.side, fs)
                    if (beat.side == "opponent") {
                        bindOpponentAnimFrames(fx, fs.opponentMon)
                        fx.oppEntryTimer = 0.75f
                    } else {
                        bindPlayerEntryStyle(fx, fs.playerMon)
                        fx.playerEntryTimer = 0.72f
                        fx.trainerThrowTimer = 0.65f
                    }
                    audio.playCry(if (beat.side == "opponent") fs.opponentMon.speciesId else fs.playerMon.speciesId)
                }
            }
            "level_up" -> { audio.playSfx("level_up"); fx.flashColor = UiTheme.blue; fx.flashAlpha = 0.30f }
            "exp_gain" -> audio.playSfx("exp", 0.75f)
            "badge" -> { audio.playSfx("badge"); fx.flashColor = UiTheme.gold; fx.flashAlpha = 0.32f }
            "flee" -> audio.playSfx("flee")
        }
    }

    fun updateSpriteTransforms(
        delta: Float,
        fx: BattleFxState,
        opponentSpriteImg: Image?,
        playerSpriteImg: Image?,
        currentBeat: BattleBeat? = null,
        beatElapsed: Float = 0f,
        speedScale: Float = 1f,
    ) {
        if (fx.oppEntryTimer > 0f) fx.oppEntryTimer = (fx.oppEntryTimer - delta).coerceAtLeast(0f)
        if (fx.playerEntryTimer > 0f) fx.playerEntryTimer = (fx.playerEntryTimer - delta).coerceAtLeast(0f)
        if (fx.trainerThrowTimer > 0f) fx.trainerThrowTimer = (fx.trainerThrowTimer - delta).coerceAtLeast(0f)

        // Compute catch absorption shrink during throwEnd..absorbEnd window
        val activeCatch = currentBeat?.takeIf { it.kind == "catch" }
        fx.oppCatchShrink = if (activeCatch != null && !fx.oppHiddenInBall) {
            val throwEnd = 0.48f * speedScale
            val absorbEnd = 0.76f * speedScale
            if (beatElapsed in throwEnd..absorbEnd) {
                ((beatElapsed - throwEnd) / (absorbEnd - throwEnd).coerceAtLeast(0.05f)).coerceIn(0f, 1f)
            } else 0f
        } else 0f

        val slideOffsetOpp = (1f - fx.introSlideProgress) * 240f
        val slideOffsetPl = -(1f - fx.introSlideProgress) * 240f
        val opBob = if (fx.faintDropOpponent > 0f) 0f else sin(fx.animTime * 2.5f) * 3.0f
        val plBob = if (fx.faintDropPlayer > 0f) 0f else sin(fx.animTime * 2.2f + 1.2f) * 2.5f

        val opShake = if (fx.shakeOpponent > 0f) {
            fx.shakeOpponent = (fx.shakeOpponent - delta).coerceAtLeast(0f)
            sin(fx.animTime * 68f) * 11f
        } else 0f
        val plShake = if (fx.shakePlayer > 0f) {
            fx.shakePlayer = (fx.shakePlayer - delta).coerceAtLeast(0f)
            sin(fx.animTime * 68f) * 11f
        } else 0f

        val opLungeX = if (fx.lungeOpponent > 0f) {
            fx.lungeOpponent = (fx.lungeOpponent - delta).coerceAtLeast(0f)
            -sin((fx.lungeOpponent / 0.24f) * PI.toFloat()) * 42f
        } else 0f
        val plLungeX = if (fx.lungePlayer > 0f) {
            fx.lungePlayer = (fx.lungePlayer - delta).coerceAtLeast(0f)
            sin((fx.lungePlayer / 0.24f) * PI.toFloat()) * 42f
        } else 0f

        if (fx.blinkOpponent > 0f) fx.blinkOpponent = (fx.blinkOpponent - delta).coerceAtLeast(0f)
        if (fx.blinkPlayer > 0f) fx.blinkPlayer = (fx.blinkPlayer - delta).coerceAtLeast(0f)
        if (fx.attackFxTimer > 0f) fx.attackFxTimer = (fx.attackFxTimer - delta).coerceAtLeast(0f)
        if (fx.shinySparkleTimer > 0f) fx.shinySparkleTimer = (fx.shinySparkleTimer - delta).coerceAtLeast(0f)

        val oppEntryP = if (fx.oppEntryTimer > 0f) (1f - fx.oppEntryTimer / 0.78f).coerceIn(0f, 1f) else 0f
        val oppEntry = BattleAnimationProfile.evaluateEntry(fx.oppEntryStyle, oppEntryP)
        val plEntryP = if (fx.playerEntryTimer > 0f) (1f - fx.playerEntryTimer / 0.72f).coerceIn(0f, 1f) else 0f
        val plEntry = BattleAnimationProfile.evaluateEntry(fx.playerEntryStyle, plEntryP)

        // Authentic Emerald 2-frame anim_front toggle during entry and periodic idle pulse
        val animArr = fx.oppAnimDrawables
        if (opponentSpriteImg != null && animArr != null && animArr.size >= 2 && fx.faintDropOpponent <= 0f) {
            val frameIdx = when {
                fx.oppEntryTimer > 0f -> ((fx.animTime * 7.5f).toInt() and 1)
                (fx.animTime % 3.6f) < 0.75f -> (((fx.animTime % 3.6f) * 6.0f).toInt() and 1)
                else -> 0
            }
            if (frameIdx != fx.lastOppAnimIdx) {
                fx.lastOppAnimIdx = frameIdx
                opponentSpriteImg.drawable = animArr[frameIdx]
            }
        }

        opponentSpriteImg?.let { img ->
            val shrink = fx.oppCatchShrink
            img.isVisible = !fx.oppHiddenInBall && (fx.blinkOpponent <= 0f || ((fx.animTime * 28f).toInt() and 1) == 0)
            img.setPosition(
                slideOffsetOpp + opShake + opLungeX + oppEntry.offsetX,
                opBob + oppEntry.offsetY + shrink * 36f - fx.faintDropOpponent * 140f,
            )
            val sFactor = (1f - shrink * 0.90f).coerceIn(0.08f, 1.3f)
            img.setScale(oppEntry.scaleX * sFactor, oppEntry.scaleY * sFactor)
            img.rotation = oppEntry.rotationDeg
            val alpha = (1f - fx.faintDropOpponent).coerceIn(0f, 1f)
            img.color = if (shrink > 0.02f) {
                Color(1f, 1f - shrink * 0.72f, 1f - shrink * 0.72f, alpha)
            } else {
                Color(1f, 1f, 1f, alpha)
            }
        }
        playerSpriteImg?.let { img ->
            // Hide player mon for the first half of trainer throw, then pop out!
            val emergeP = if (fx.trainerThrowTimer > 0f) {
                ((0.36f - fx.trainerThrowTimer) / 0.36f).coerceIn(0f, 1f)
            } else 1f
            img.isVisible = emergeP > 0.05f && (fx.blinkPlayer <= 0f || ((fx.animTime * 28f).toInt() and 1) == 0)
            img.setPosition(
                slideOffsetPl + plShake + plLungeX + plEntry.offsetX,
                plBob + plEntry.offsetY - fx.faintDropPlayer * 140f,
            )
            val s = (0.15f + 0.85f * emergeP).coerceIn(0.15f, 1.3f)
            img.setScale(plEntry.scaleX * s, plEntry.scaleY * s)
            img.rotation = plEntry.rotationDeg
            img.color = Color(1f, 1f, 1f, (1f - fx.faintDropPlayer).coerceIn(0f, 1f))
        }
    }

    private fun outdoorBattleTint(): Color {
        val mapType = maps.metas[state.mapId]?.mapType ?: return Color.WHITE
        if (!LightingProfile.isOutdoors(mapType)) return Color.WHITE
        val ambient = LightingProfile.resolveAmbientColor(mapType, state.dayPhase, 0f)
        return Color(Color.WHITE).lerp(ambient, 0.45f)
    }

    fun renderBackdrop(
        shapeRenderer: ShapeRenderer,
        projection: Matrix4,
        playerPlacement: SpritePlacement,
        opponentPlacement: SpritePlacement,
    ) {
        val bgTex = assets.loadBattleBackground(state.battleEnv)
        val vp = BattleViewportRect.forMode(state.showOverworldInBattle)

        batch.projectionMatrix = projection
        batch.begin()
        if (state.showOverworldInBattle) {
            maps.getVisuals(state.mapId)?.let { mapVis ->
                val scale = 3.6f
                val mw = mapVis.ground.width * scale
                val mh = mapVis.ground.height * scale
                val ox = (1280f - mw) / 2f
                val oy = (720f - mh) / 2f
                batch.color = Color(0.24f, 0.28f, 0.34f, 1f)
                batch.draw(mapVis.ground, ox, oy, mw, mh)
                batch.draw(mapVis.overhead, ox, oy, mw, mh)
                batch.color = Color.WHITE
            }
        }
        if (bgTex != null) {
            val tint = outdoorBattleTint()
            batch.color = Color(0.94f * tint.r, 0.96f * tint.g, 0.98f * tint.b, 1f)
            batch.draw(bgTex, vp.x, vp.y, vp.width, vp.height)
            batch.color = Color.WHITE
        }
        batch.end()

        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = projection
        if (state.showOverworldInBattle) {
            shapeRenderer.begin(ShapeRenderer.ShapeType.Line)
            shapeRenderer.color = Color(0.32f, 0.44f, 0.58f, 0.72f)
            shapeRenderer.rect(vp.x - 1f, vp.y - 1f, vp.width + 2f, vp.height + 2f)
            shapeRenderer.end()
        }
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        shapeRenderer.rect(
            vp.x, vp.y, vp.width, 84f,
            Color(0.03f, 0.04f, 0.06f, 0.52f), Color(0.03f, 0.04f, 0.06f, 0.52f),
            Color(0.03f, 0.04f, 0.06f, 0.0f), Color(0.03f, 0.04f, 0.06f, 0.0f),
        )
        shapeRenderer.rect(
            vp.x, vp.y + vp.height - 96f, vp.width, 96f,
            Color(0.03f, 0.04f, 0.06f, 0.0f), Color(0.03f, 0.04f, 0.06f, 0.0f),
            Color(0.03f, 0.04f, 0.06f, 0.34f), Color(0.03f, 0.04f, 0.06f, 0.34f),
        )
        // Grounded platform shadows synced with live calibrated sprite placements
        shapeRenderer.color = Color(0.08f, 0.12f, 0.10f, 0.34f)
        shapeRenderer.ellipse(
            playerPlacement.centerX - playerPlacement.shadowRadiusX,
            playerPlacement.shadowY - playerPlacement.shadowRadiusY,
            playerPlacement.shadowRadiusX * 2f,
            playerPlacement.shadowRadiusY * 2f,
        )
        shapeRenderer.ellipse(
            opponentPlacement.centerX - opponentPlacement.shadowRadiusX,
            opponentPlacement.shadowY - opponentPlacement.shadowRadiusY,
            opponentPlacement.shadowRadiusX * 2f,
            opponentPlacement.shadowRadiusY * 2f,
        )
        shapeRenderer.end()
    }

    private data class CatchBallPose(
        val x: Float,
        val y: Float,
        val tilt: Float,
        val rotationDeg: Float,
        val ballFrame: Int, // 0=closed, 1=half-open, 2=open
        val absorbAlpha: Float,
        val capturedDone: Boolean,
        val escapedDone: Boolean,
        val resultStart: Float,
    )

    private fun computeCatchBallPose(
        activeCatch: BattleBeat,
        beatElapsed: Float,
        sc: Float,
        p: SpritePlacement,
        o: SpritePlacement,
    ): CatchBallPose {
        val throwEnd = 0.48f * sc
        val absorbEnd = 0.76f * sc
        val bounceEnd = 1.04f * sc
        val wobbleStep = 0.55f * sc
        val resultStart = bounceEnd + activeCatch.shakes * wobbleStep

        val restY = o.shadowY + 14f
        val targetY = o.centerY + 20f
        var bx = o.centerX
        var by = restY
        var tilt = 0f
        var rotationDeg = 0f
        var ballFrame = 0
        var absorbAlpha = 0f

        when {
            beatElapsed < throwEnd -> {
                val t = (beatElapsed / throwEnd).coerceIn(0f, 1f)
                bx = p.centerX + (o.centerX - p.centerX) * t
                by = p.centerY + (targetY - p.centerY) * t + sin(t * PI.toFloat()) * 160f
                rotationDeg = -t * 720f
            }
            beatElapsed < absorbEnd -> {
                by = targetY
                val t = ((beatElapsed - throwEnd) / (absorbEnd - throwEnd).coerceAtLeast(0.05f)).coerceIn(0f, 1f)
                ballFrame = when {
                    t < 0.20f -> 1
                    t < 0.80f -> 2
                    else -> 1
                }
                absorbAlpha = sin(t * PI.toFloat()).coerceIn(0f, 1f)
            }
            beatElapsed < bounceEnd -> {
                val t = ((beatElapsed - absorbEnd) / (bounceEnd - absorbEnd)).coerceIn(0f, 1f)
                by = restY + abs(sin(t * PI.toFloat() * 2f)) * 55f * (1f - t * 0.6f)
            }
            beatElapsed < resultStart -> {
                val localT = ((beatElapsed - bounceEnd) % wobbleStep) / wobbleStep
                val w = if (localT < 0.55f) sin((localT / 0.55f) * PI.toFloat() * 2f) * 14f else 0f
                bx = o.centerX + w
                tilt = w
                rotationDeg = -w * 1.8f
            }
        }

        val capturedDone = beatElapsed >= resultStart && activeCatch.caught
        val escapedDone = beatElapsed >= resultStart && !activeCatch.caught
        return CatchBallPose(bx, by, tilt, rotationDeg, ballFrame, absorbAlpha, capturedDone, escapedDone, resultStart)
    }

    fun renderBattleFx(
        shapeRenderer: ShapeRenderer,
        projection: Matrix4,
        fx: BattleFxState,
        currentBeat: BattleBeat?,
        beatElapsed: Float,
        speedScale: Float,
        playerPlacement: SpritePlacement,
        opponentPlacement: SpritePlacement,
    ) {
        val activeCatch = currentBeat?.takeIf { it.kind == "catch" }
        val activeMega = currentBeat?.takeIf { it.kind == "mega" }
        if (fx.currentWeather == "none" &&
            fx.attackFxTimer <= 0f &&
            fx.shinySparkleTimer <= 0f &&
            fx.trainerThrowTimer <= 0f &&
            activeCatch == null &&
            activeMega == null
        ) {
            return
        }

        val catchPose = activeCatch?.let { computeCatchBallPose(it, beatElapsed, speedScale, playerPlacement, opponentPlacement) }

        // 1. Subtle ShapeRenderer overlays (weather + red absorption beam cone)
        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = projection
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        if (fx.currentWeather != "none") renderWeather(shapeRenderer, fx.currentWeather, fx.animTime)
        if (catchPose != null && catchPose.absorbAlpha > 0.02f) {
            shapeRenderer.color = Color(1f, 0.25f, 0.28f, 0.55f * catchPose.absorbAlpha)
            shapeRenderer.triangle(
                catchPose.x, catchPose.y,
                catchPose.x - 62f, catchPose.y - 86f,
                catchPose.x + 62f, catchPose.y - 86f,
            )
            shapeRenderer.color = Color(1f, 0.92f, 0.92f, 0.65f * catchPose.absorbAlpha)
            shapeRenderer.circle(catchPose.x, catchPose.y, 18f + catchPose.absorbAlpha * 18f)
        }
        shapeRenderer.end()

        // 2. Native PBH pixel-art SpriteBatch layer (trainer throw, attack sprites, shiny, mega, 3-frame Poké Ball, capture stars)
        batch.projectionMatrix = projection
        batch.begin()

        if (fx.trainerThrowTimer > 0f) {
            renderTrainerThrow(fx, playerPlacement)
        }
        if (fx.attackFxTimer > 0f) {
            renderPixelAttackFx(fx, playerPlacement, opponentPlacement)
        }
        if (activeMega != null) {
            renderPixelMegaAura(activeMega, beatElapsed, playerPlacement, opponentPlacement)
        }
        if (fx.shinySparkleTimer > 0f) {
            renderPixelShinySparkles(fx, playerPlacement, opponentPlacement)
        }
        if (catchPose != null && !catchPose.escapedDone) {
            val ballFrames = assets.loadBattleBallFrames(activeCatch.itemId.ifBlank { "ITEM_POKE_BALL" })
            val ballReg = ballFrames?.getOrNull(catchPose.ballFrame.coerceIn(0, ballFrames.lastIndex))
            if (ballReg != null) {
                val size = 46f
                batch.color = if (catchPose.capturedDone) Color(0.84f, 0.80f, 0.68f, 1f) else Color.WHITE
                batch.draw(
                    ballReg,
                    catchPose.x - size / 2f,
                    catchPose.y - size / 2f,
                    size / 2f,
                    size / 2f,
                    size,
                    size,
                    1f,
                    1f,
                    catchPose.rotationDeg,
                )
                batch.color = Color.WHITE
            }
            if (catchPose.capturedDone) {
                renderPixelCatchStars(catchPose, beatElapsed, speedScale)
            }
        }

        batch.color = Color.WHITE
        batch.end()
    }

    private fun renderTrainerThrow(fx: BattleFxState, p: SpritePlacement) {
        val frames = assets.loadTrainerBackFrames(state.selfAvatar.base) ?: return
        val pProg = (1f - fx.trainerThrowTimer / 0.70f).coerceIn(0f, 1f)
        val idx = (pProg * frames.size).toInt().coerceIn(0, frames.lastIndex)
        val reg = frames[idx]
        val slideOut = if (pProg > 0.35f) ((pProg - 0.35f) / 0.65f) * 260f else 0f
        val size = 200f
        batch.color = Color(1f, 1f, 1f, (1f - ((pProg - 0.55f) / 0.45f).coerceIn(0f, 1f)))
        batch.draw(reg, p.centerX - size / 2f - slideOut, p.shadowY, size, size)
        // Emergence sparkle at player mon position during release
        if (pProg in 0.32f..0.85f) {
            val spFrames = assets.loadBattleFxFrames("sparkle_1")
            if (spFrames != null && spFrames.isNotEmpty()) {
                val spP = ((pProg - 0.32f) / 0.53f).coerceIn(0f, 1f)
                val spReg = spFrames[(spP * spFrames.size).toInt().coerceIn(0, spFrames.lastIndex)]
                batch.color = Color(1f, 0.96f, 0.85f, 1f - spP * 0.7f)
                batch.draw(spReg, p.centerX - 64f, p.centerY - 64f, 128f, 128f)
            }
        }
        batch.color = Color.WHITE
    }

    private fun drawCenteredSprite(reg: TextureRegion, cx: Float, cy: Float, scale: Float, rotDeg: Float = 0f) {
        val w = reg.regionWidth * scale
        val h = reg.regionHeight * scale
        batch.draw(reg, cx - w / 2f, cy - h / 2f, w / 2f, h / 2f, w, h, 1f, 1f, rotDeg)
    }

    private fun renderPixelAttackFx(fx: BattleFxState, p: SpritePlacement, o: SpritePlacement) {
        val prog = (1f - fx.attackFxTimer / fx.attackFxDuration.coerceAtLeast(0.05f)).coerceIn(0f, 1f)
        val fromX = if (fx.attackFxTargetSide == "opponent") p.centerX else o.centerX
        val fromY = if (fx.attackFxTargetSide == "opponent") p.centerY else o.centerY
        val toX = if (fx.attackFxTargetSide == "opponent") o.centerX else p.centerX
        val toY = if (fx.attackFxTargetSide == "opponent") o.centerY else p.centerY
        val col = fx.attackFxColor
        val alpha = (1f - prog * 0.85f).coerceIn(0f, 1f)

        when (fx.attackFxCategory) {
            "special" -> {
                val key = BattleAnimationProfile.specialFxKeyForType(fx.attackFxMoveType)
                val frames = assets.loadBattleFxFrames(key) ?: assets.loadBattleFxFrames("colored_orbs") ?: return
                val fIdx = (prog * frames.size * 2f).toInt() % frames.size
                val reg = frames[fIdx]
                // Traveling projectile stream from caster to target
                val count = 5
                for (i in 0 until count) {
                    val tp = (prog * 1.25f - i * 0.11f).coerceIn(0f, 1f)
                    val px = fromX + (toX - fromX) * tp
                    val py = fromY + (toY - fromY) * tp + sin(tp * PI.toFloat() * 2f + i) * 16f
                    val a = (1f - abs(tp - 0.55f) * 1.3f).coerceIn(0.15f, 1f) * alpha
                    batch.color = Color(0.55f + 0.45f * col.r, 0.55f + 0.45f * col.g, 0.55f + 0.45f * col.b, a)
                    drawCenteredSprite(reg, px, py, 2.8f + tp * 1.1f, tp * 180f)
                }
                if (prog > 0.45f) {
                    val bp = ((prog - 0.45f) / 0.55f).coerceIn(0f, 1f)
                    val imp = assets.loadBattleFxFrames("impact")?.firstOrNull() ?: reg
                    batch.color = Color(col.r, col.g, col.b, 1f - bp)
                    drawCenteredSprite(imp, toX, toY, 2.8f + bp * 2.4f, bp * 90f)
                }
            }
            "status" -> {
                val cx = toX
                val cy = toY
                val ring = assets.loadBattleFxFrames("guard_ring")?.firstOrNull()
                if (ring != null) {
                    batch.color = Color(col.r, col.g, col.b, sin(prog * PI.toFloat()).coerceIn(0f, 1f))
                    drawCenteredSprite(ring, cx, cy - 18f + prog * 64f, 2.8f)
                }
                val sp = assets.loadBattleFxFrames("sparkle_1")
                if (sp != null && sp.isNotEmpty()) {
                    val reg = sp[(prog * sp.size).toInt().coerceIn(0, sp.lastIndex)]
                    for (k in 0 until 6) {
                        val ang = k * (PI.toFloat() / 3f) + prog * 3.5f
                        batch.color = Color(col.r, col.g, col.b, (1f - prog) * 0.95f)
                        drawCenteredSprite(reg, cx + cos(ang) * 58f, cy - 10f + prog * 52f + sin(ang) * 16f, 2.0f)
                    }
                }
            }
            else -> {
                val slashFrames = assets.loadBattleFxFrames("slash")
                if (slashFrames != null && slashFrames.isNotEmpty()) {
                    val reg = slashFrames[(prog * slashFrames.size).toInt().coerceIn(0, slashFrames.lastIndex)]
                    batch.color = Color(0.65f + 0.35f * col.r, 0.65f + 0.35f * col.g, 0.65f + 0.35f * col.b, alpha)
                    drawCenteredSprite(reg, toX, toY, 3.6f, -20f + prog * 35f)
                }
                val impactReg = assets.loadBattleFxFrames("cross_impact")?.firstOrNull()
                    ?: assets.loadBattleFxFrames("impact")?.firstOrNull()
                if (impactReg != null) {
                    batch.color = Color(1f, 0.96f, 0.85f, alpha)
                    drawCenteredSprite(impactReg, toX, toY, 2.2f + prog * 2.2f, prog * 45f)
                }
            }
        }
        batch.color = Color.WHITE
    }

    private fun renderPixelMegaAura(activeMega: BattleBeat, beatElapsed: Float, p: SpritePlacement, o: SpritePlacement) {
        val prog = (beatElapsed / activeMega.duration.coerceAtLeast(0.1f)).coerceIn(0f, 1f)
        val cx = if (activeMega.side == "opponent") o.centerX else p.centerX
        val cy = if (activeMega.side == "opponent") o.centerY else p.centerY
        val ring = assets.loadBattleFxFrames("dragon_pulse_ring")?.firstOrNull()
        if (ring != null) {
            batch.color = Color(UiTheme.violet.r, UiTheme.violet.g, UiTheme.violet.b, sin(prog * PI.toFloat()).coerceIn(0f, 1f))
            drawCenteredSprite(ring, cx, cy, 2.2f + prog * 4.5f, prog * 240f)
        }
        val sp = assets.loadBattleFxFrames("sparkle_1")
        if (sp != null && sp.isNotEmpty()) {
            val reg = sp[(prog * sp.size * 2f).toInt() % sp.size]
            for (k in 0 until 8) {
                val ang = k * (PI.toFloat() / 4f) + prog * 5f
                val rad = 24f + sin(prog * PI.toFloat()) * 110f
                val c = if (k % 3 == 0) UiTheme.violet else if (k % 3 == 1) UiTheme.blue else UiTheme.gold
                batch.color = Color(c.r, c.g, c.b, 1f - prog * 0.65f)
                drawCenteredSprite(reg, cx + cos(ang) * rad, cy + sin(ang) * rad, 2.3f)
            }
        }
        batch.color = Color.WHITE
    }

    private fun renderPixelShinySparkles(fx: BattleFxState, p: SpritePlacement, o: SpritePlacement) {
        val prog = 1f - (fx.shinySparkleTimer / 0.90f).coerceIn(0f, 1f)
        val cx = if (fx.shinySparkleSide == "opponent") o.centerX else p.centerX
        val cy = if (fx.shinySparkleSide == "opponent") o.centerY else p.centerY
        val star = assets.loadBattleFxFrames("gold_stars")?.firstOrNull()
        val sp = assets.loadBattleFxFrames("sparkle_1")
        for (k in 0 until 8) {
            val ang = k * (PI.toFloat() / 4f) + prog * 3.2f
            val r = 28f + prog * 92f
            val reg = if (k % 2 == 0 && star != null) star else sp?.getOrNull(((prog * sp.size).toInt() + k) % sp.size)
            if (reg != null) {
                batch.color = Color(1f, 0.96f, 0.68f, (1f - prog).coerceIn(0f, 1f))
                drawCenteredSprite(reg, cx + cos(ang) * r, cy + sin(ang) * r, if (k % 2 == 0) 2.5f else 1.8f, prog * 120f)
            }
        }
        batch.color = Color.WHITE
    }

    private fun renderPixelCatchStars(pose: CatchBallPose, beatElapsed: Float, sc: Float) {
        val sp = ((beatElapsed - pose.resultStart) / (0.75f * sc)).coerceIn(0f, 1f)
        val star = assets.loadBattleFxFrames("gold_stars")?.firstOrNull() ?: return
        for (k in 0 until 6) {
            val ang = k * (PI.toFloat() / 3f) + 0.45f
            val dist = 18f + sp * 60f
            batch.color = Color(1f, 0.95f, 0.55f, (1f - sp).coerceIn(0f, 1f))
            drawCenteredSprite(star, pose.x + cos(ang) * dist, pose.y + sin(ang) * dist + sp * 20f, 2.3f * (1f - sp * 0.35f), sp * 140f)
        }
        batch.color = Color.WHITE
    }

    fun renderScreenFlashes(shapeRenderer: ShapeRenderer, projection: Matrix4, fx: BattleFxState, delta: Float) {
        if (fx.flashAlpha > 0.01f) {
            fx.flashAlpha = (fx.flashAlpha - delta * 1.6f).coerceAtLeast(0f)
            drawFullScreenTint(shapeRenderer, projection, Color(fx.flashColor.r, fx.flashColor.g, fx.flashColor.b, fx.flashAlpha))
        }
        if (fx.introFadeAlpha > 0.01f) {
            drawFullScreenTint(shapeRenderer, projection, Color(0.02f, 0.03f, 0.05f, fx.introFadeAlpha))
        }
    }

    private fun drawFullScreenTint(shapeRenderer: ShapeRenderer, projection: Matrix4, color: Color) {
        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = projection
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        shapeRenderer.color = color
        shapeRenderer.rect(0f, 0f, 1280f, 720f)
        shapeRenderer.end()
    }

    private fun renderWeather(sr: ShapeRenderer, weather: String, animTime: Float) {
        when (weather) {
            "rain" -> {
                sr.color = Color(0.45f, 0.78f, 1f, 0.42f)
                for (i in 0 until 45) {
                    val rx = ((i * 97 + (animTime * 220f).toInt()) % 1280).toFloat()
                    val ry = 720f - ((i * 53 + (animTime * 640f).toInt()) % 560)
                    sr.rectLine(rx, ry, rx - 6f, ry - 18f, 2f)
                }
            }
            "sand" -> {
                sr.color = Color(0.86f, 0.70f, 0.40f, 0.35f)
                for (i in 0 until 55) {
                    val sx = ((i * 73 + (animTime * 480f).toInt()) % 1280).toFloat()
                    val sy = 180f + ((i * 41) % 520)
                    sr.circle(sx, sy, 2.5f)
                }
            }
            "hail" -> {
                sr.color = Color(0.85f, 0.96f, 1f, 0.65f)
                for (i in 0 until 40) {
                    val hx = ((i * 89 + (animTime * 90f).toInt()) % 1280).toFloat()
                    val hy = 720f - ((i * 61 + (animTime * 260f).toInt()) % 540)
                    sr.circle(hx, hy, 3.2f)
                }
            }
            "sun" -> {
                sr.color = Color(1f, 0.85f, 0.35f, 0.09f)
                sr.rect(0f, 165f, 1280f, 555f)
            }
        }
    }
}
