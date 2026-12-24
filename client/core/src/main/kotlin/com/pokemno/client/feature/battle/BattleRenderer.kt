package com.pokemno.client.feature.battle

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.math.Matrix4
import com.badlogic.gdx.scenes.scene2d.ui.Image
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
    var shinySparkleTimer = 0f
    var shinySparkleSide = ""

    var attackFxTimer = 0f
    var attackFxDuration = 0.45f
    var attackFxColor: Color = Color.WHITE
    var attackFxCategory = "physical"
    var attackFxTargetSide = "opponent"

    var flashAlpha = 0f
    var flashColor: Color = Color.WHITE
    var currentWeather = "none"
}

/**
 * R06: Renders battle backdrops, grounded ellipse shadows, live platform-anchored FX
 * (zero hardcoded coordinates!), weather, Mega/Shiny auras, and Poké Ball captures.
 */
internal class BattleRenderer(
    private val batch: SpriteBatch,
    private val state: GameState,
    private val maps: MapPack,
    private val assets: AssetStore,
) {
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
                if (it.opponentMon.speciesId > 0) audio.playCry(it.opponentMon.speciesId)
                if (it.opponentMon.isShiny) { fx.shinySparkleTimer = 0.85f; fx.shinySparkleSide = "opponent"; audio.playSfx("shiny") }
                else if (it.playerMon.isShiny) { fx.shinySparkleTimer = 0.85f; fx.shinySparkleSide = "player"; audio.playSfx("shiny") }
            }
            "damage" -> {
                if (beat.side == "opponent") { fx.lungePlayer = 0.24f; fx.shakeOpponent = 0.36f; fx.blinkOpponent = 0.36f }
                else { fx.lungeOpponent = 0.24f; fx.shakePlayer = 0.36f; fx.blinkPlayer = 0.36f }
                fx.attackFxTargetSide = beat.side.ifBlank { "opponent" }
                fx.attackFxCategory = beat.moveCategory.ifBlank { "physical" }
                fx.attackFxColor = BattleCards.typeColorFromConst(beat.moveType)
                fx.attackFxDuration = 0.42f * speedScale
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
                fx.attackFxTargetSide = beat.side.ifBlank { "player" }; fx.attackFxCategory = "status"
                fx.attackFxColor = BattleCards.typeColorFromConst(beat.moveType)
                fx.attackFxDuration = 0.46f * speedScale; fx.attackFxTimer = fx.attackFxDuration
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
            "catch" -> { audio.playSfx("ball"); fx.oppHiddenInBall = false }
            "faint" -> { audio.playSfx("faint"); if (beat.side == "opponent") fx.faintDropOpponent = 0.01f else fx.faintDropPlayer = 0.01f }
            "mega" -> {
                audio.playSfx("mega"); fx.flashColor = UiTheme.violet; fx.flashAlpha = 0.48f
                pendingFinal?.let { fs ->
                    onMegaRefresh(fs)
                    audio.playCry(if (beat.side == "player") fs.playerMon.speciesId else fs.opponentMon.speciesId)
                }
            }
            "switch" -> {
                audio.playSfx("switch"); fx.faintDropOpponent = 0f; fx.faintDropPlayer = 0f; fx.oppHiddenInBall = false
                pendingFinal?.let { fs ->
                    onSwitchRefresh(beat.side, fs)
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
    ) {
        val slideOffsetOpp = (1f - fx.introSlideProgress) * 240f
        val slideOffsetPl = -(1f - fx.introSlideProgress) * 240f
        val opBob = if (fx.faintDropOpponent > 0f) 0f else sin(fx.animTime * 2.5f) * 3.5f
        val plBob = if (fx.faintDropPlayer > 0f) 0f else sin(fx.animTime * 2.2f + 1.2f) * 3f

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

        opponentSpriteImg?.let { img ->
            img.isVisible = !fx.oppHiddenInBall && (fx.blinkOpponent <= 0f || ((fx.animTime * 28f).toInt() and 1) == 0)
            img.setPosition(slideOffsetOpp + opShake + opLungeX, opBob - fx.faintDropOpponent * 140f)
            img.color = Color(1f, 1f, 1f, (1f - fx.faintDropOpponent).coerceIn(0f, 1f))
        }
        playerSpriteImg?.let { img ->
            img.isVisible = fx.blinkPlayer <= 0f || ((fx.animTime * 28f).toInt() and 1) == 0
            img.setPosition(slideOffsetPl + plShake + plLungeX, plBob - fx.faintDropPlayer * 140f)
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
        if (fx.currentWeather == "none" && fx.attackFxTimer <= 0f && fx.shinySparkleTimer <= 0f && activeCatch == null && activeMega == null) {
            return
        }

        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = projection
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)

        renderWeather(shapeRenderer, fx.currentWeather, fx.animTime)
        if (fx.attackFxTimer > 0f) renderAttackFx(shapeRenderer, fx, playerPlacement, opponentPlacement)
        if (activeMega != null) renderMegaAura(shapeRenderer, activeMega, beatElapsed, playerPlacement, opponentPlacement)
        if (fx.shinySparkleTimer > 0f) renderShinySparkles(shapeRenderer, fx, playerPlacement, opponentPlacement)
        if (activeCatch != null) renderCatchBall(shapeRenderer, activeCatch, beatElapsed, speedScale, playerPlacement, opponentPlacement)

        shapeRenderer.end()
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

    private fun renderAttackFx(sr: ShapeRenderer, fx: BattleFxState, p: SpritePlacement, o: SpritePlacement) {
        val prog = (1f - fx.attackFxTimer / fx.attackFxDuration.coerceAtLeast(0.05f)).coerceIn(0f, 1f)
        val fromX = if (fx.attackFxTargetSide == "opponent") p.centerX else o.centerX
        val fromY = if (fx.attackFxTargetSide == "opponent") p.centerY else o.centerY
        val toX = if (fx.attackFxTargetSide == "opponent") o.centerX else p.centerX
        val toY = if (fx.attackFxTargetSide == "opponent") o.centerY else p.centerY
        val col = fx.attackFxColor
        when (fx.attackFxCategory) {
            "special" -> {
                val beamP = (prog / 0.65f).coerceIn(0f, 1f)
                val px = fromX + (toX - fromX) * beamP
                val py = fromY + (toY - fromY) * beamP
                sr.color = Color(col.r, col.g, col.b, (1f - prog) * 0.85f)
                sr.rectLine(fromX, fromY, px, py, 10f * (1f - prog * 0.5f))
                sr.color = Color(1f, 1f, 1f, (1f - prog) * 0.8f)
                sr.circle(px, py, 16f + prog * 26f)
                if (prog > 0.5f) {
                    val bp = (prog - 0.5f) / 0.5f
                    for (k in 0 until 8) {
                        val ang = k * (PI.toFloat() / 4f) + prog * 2f
                        val rad = 18f + bp * 72f
                        sr.color = Color(col.r, col.g, col.b, 1f - bp)
                        sr.circle(toX + cos(ang) * rad, toY + sin(ang) * rad, 6f * (1f - bp * 0.4f))
                    }
                }
            }
            "status" -> {
                val cx = if (fx.attackFxTargetSide == "opponent") o.centerX else p.centerX
                val cy = if (fx.attackFxTargetSide == "opponent") o.centerY else p.centerY
                for (k in 0 until 10) {
                    val ang = k * (PI.toFloat() / 5f) + prog * 4f
                    val rad = 35f + sin(prog * PI.toFloat()) * 42f
                    val lift = prog * 55f
                    sr.color = Color(col.r, col.g, col.b, (1f - prog) * 0.9f)
                    sr.circle(cx + cos(ang) * rad, cy - 25f + lift + sin(ang) * 14f, 5.5f)
                }
            }
            else -> {
                val a = (1f - prog).coerceIn(0f, 1f)
                val len = 25f + prog * 68f
                sr.color = Color(col.r, col.g, col.b, a * 0.9f)
                sr.rectLine(toX - len, toY - len * 0.7f, toX + len, toY + len * 0.7f, 7f * a)
                sr.rectLine(toX - len * 0.7f, toY + len, toX + len * 0.7f, toY - len, 6f * a)
                for (k in 0 until 8) {
                    val ang = k * (PI.toFloat() / 4f)
                    val r = 12f + prog * 75f
                    sr.color = Color(1f, 0.96f, 0.85f, a)
                    sr.circle(toX + cos(ang) * r, toY + sin(ang) * r, 5f * a)
                }
            }
        }
    }

    private fun renderMegaAura(sr: ShapeRenderer, activeMega: BattleBeat, beatElapsed: Float, p: SpritePlacement, o: SpritePlacement) {
        val prog = (beatElapsed / activeMega.duration).coerceIn(0f, 1f)
        val cx = if (activeMega.side == "opponent") o.centerX else p.centerX
        val cy = if (activeMega.side == "opponent") o.centerY else p.centerY
        for (k in 0 until 12) {
            val ang = k * (PI.toFloat() / 6f) + prog * 6f
            val rad = 20f + sin(prog * PI.toFloat()) * 110f
            val c = if (k % 3 == 0) UiTheme.violet else if (k % 3 == 1) UiTheme.blue else UiTheme.gold
            sr.color = Color(c.r, c.g, c.b, 1f - prog * 0.7f)
            sr.circle(cx + cos(ang) * rad, cy + sin(ang) * rad, 8f * (1f - prog * 0.4f))
        }
    }

    private fun renderShinySparkles(sr: ShapeRenderer, fx: BattleFxState, p: SpritePlacement, o: SpritePlacement) {
        val prog = 1f - (fx.shinySparkleTimer / 0.85f).coerceIn(0f, 1f)
        val cx = if (fx.shinySparkleSide == "opponent") o.centerX else p.centerX
        val cy = if (fx.shinySparkleSide == "opponent") o.centerY else p.centerY
        for (k in 0 until 10) {
            val ang = k * (PI.toFloat() / 5f) + prog * 3.5f
            val r = 30f + prog * 85f
            sr.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, 1f - prog)
            sr.circle(cx + cos(ang) * r, cy + sin(ang) * r, 6.5f * (1f - prog * 0.5f))
        }
    }

    private fun renderCatchBall(sr: ShapeRenderer, activeCatch: BattleBeat, beatElapsed: Float, sc: Float, p: SpritePlacement, o: SpritePlacement) {
        val throwEnd = 0.48f * sc
        val absorbEnd = 0.76f * sc
        val bounceEnd = 1.04f * sc
        val wobbleStep = 0.55f * sc
        val resultStart = bounceEnd + activeCatch.shakes * wobbleStep

        val restY = o.shadowY + 14f
        var bx = o.centerX
        var by = restY
        var tilt = 0f

        when {
            beatElapsed < throwEnd -> {
                val t = (beatElapsed / throwEnd).coerceIn(0f, 1f)
                bx = p.centerX + (o.centerX - p.centerX) * t
                by = p.centerY + (o.centerY - p.centerY) * t + sin(t * PI.toFloat()) * 160f
            }
            beatElapsed < absorbEnd -> by = o.centerY
            beatElapsed < bounceEnd -> {
                val t = ((beatElapsed - absorbEnd) / (bounceEnd - absorbEnd)).coerceIn(0f, 1f)
                by = restY + abs(sin(t * PI.toFloat() * 2f)) * 55f * (1f - t * 0.6f)
            }
            beatElapsed < resultStart -> {
                val localT = ((beatElapsed - bounceEnd) % wobbleStep) / wobbleStep
                val w = if (localT < 0.55f) sin((localT / 0.55f) * PI.toFloat() * 2f) * 14f else 0f
                bx = o.centerX + w
                tilt = w
            }
        }

        val capturedDone = beatElapsed >= resultStart && activeCatch.caught
        val escapedDone = beatElapsed >= resultStart && !activeCatch.caught
        if (!escapedDone) {
            sr.color = if (capturedDone) Color.valueOf("D97706") else Color.valueOf("DC2626")
            sr.circle(bx, by, 16f)
            sr.color = Color.WHITE
            sr.arc(bx, by, 15.5f, 180f, 180f)
            sr.color = Color(0.08f, 0.10f, 0.14f, 1f)
            sr.rectLine(bx - 16f, by, bx + 16f, by, 3.2f)
            sr.circle(bx + tilt * 0.15f, by, 5.5f)
            sr.color = if (capturedDone) UiTheme.gold else Color.WHITE
            sr.circle(bx + tilt * 0.15f, by, 3.2f)
        }
        if (capturedDone) {
            val sp = ((beatElapsed - resultStart) / (0.75f * sc)).coerceIn(0f, 1f)
            for (k in 0 until 6) {
                val ang = k * (PI.toFloat() / 3f) + 0.4f
                val dist = 18f + sp * 54f
                sr.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, 1f - sp)
                sr.circle(bx + cos(ang) * dist, by + sin(ang) * dist + sp * 18f, 5.5f * (1f - sp * 0.4f))
            }
        }
    }
}
