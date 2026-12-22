package com.pokemno.client.screen

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.math.Matrix4
import com.pokemno.client.PokemnoGame
import com.pokemno.client.ui.UiTheme
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.cos
import kotlin.math.sin

/** Mutable visual FX timers and sprite motion parameters driven by BattleDirector and BattleScreen. */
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

/** Renders battle backgrounds, weather particles, type-colored attack FX, Mega/Shiny auras, and Poké Ball capture animation. */
internal object BattleFxRenderer {
    fun renderBackdrop(game: PokemnoGame, shapeRenderer: ShapeRenderer, projection: Matrix4) {
        val bgTex = game.loadBattleBackground(game.state.battleEnv)
        val framed = game.state.showOverworldInBattle
        val bx = if (framed) 44f else 0f
        val by = 144f
        val bw = if (framed) 1192f else 1280f
        val bh = if (framed) 552f else 576f

        game.batch.projectionMatrix = projection
        game.batch.begin()
        if (framed) {
            game.maps.getVisuals(game.state.mapId)?.let { mapVis ->
                val scale = 3.6f
                val mw = mapVis.ground.width * scale
                val mh = mapVis.ground.height * scale
                val ox = (1280f - mw) / 2f
                val oy = (720f - mh) / 2f
                game.batch.color = Color(0.24f, 0.28f, 0.34f, 1f)
                game.batch.draw(mapVis.ground, ox, oy, mw, mh)
                game.batch.draw(mapVis.overhead, ox, oy, mw, mh)
                game.batch.color = Color.WHITE
            }
        }
        if (bgTex != null) {
            game.batch.color = Color(0.92f, 0.95f, 0.97f, 1f)
            game.batch.draw(bgTex, bx, by, bw, bh)
            game.batch.color = Color.WHITE
        }
        game.batch.end()

        Gdx.gl.glEnable(GL20.GL_BLEND)
        Gdx.gl.glBlendFunc(GL20.GL_SRC_ALPHA, GL20.GL_ONE_MINUS_SRC_ALPHA)
        shapeRenderer.projectionMatrix = projection
        if (framed) {
            shapeRenderer.begin(ShapeRenderer.ShapeType.Line)
            shapeRenderer.color = Color(0.32f, 0.44f, 0.58f, 0.72f)
            shapeRenderer.rect(bx - 1f, by - 1f, bw + 2f, bh + 2f)
            shapeRenderer.end()
        }
        shapeRenderer.begin(ShapeRenderer.ShapeType.Filled)
        shapeRenderer.rect(
            bx, by, bw, 92f,
            Color(0.03f, 0.04f, 0.06f, 0.65f), Color(0.03f, 0.04f, 0.06f, 0.65f),
            Color(0.03f, 0.04f, 0.06f, 0.0f), Color(0.03f, 0.04f, 0.06f, 0.0f),
        )
        shapeRenderer.rect(
            bx, by + bh - 110f, bw, 110f,
            Color(0.03f, 0.04f, 0.06f, 0.0f), Color(0.03f, 0.04f, 0.06f, 0.0f),
            Color(0.03f, 0.04f, 0.06f, 0.38f), Color(0.03f, 0.04f, 0.06f, 0.38f),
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
        if (fx.attackFxTimer > 0f) renderAttackFx(shapeRenderer, fx)
        if (activeMega != null) renderMegaAura(shapeRenderer, activeMega, beatElapsed)
        if (fx.shinySparkleTimer > 0f) renderShinySparkles(shapeRenderer, fx)
        if (activeCatch != null) renderCatchBall(shapeRenderer, activeCatch, beatElapsed, speedScale)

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
                    val ry = (720f - ((i * 53 + (animTime * 640f).toInt()) % 560))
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
                    val hy = (720f - ((i * 61 + (animTime * 260f).toInt()) % 540))
                    sr.circle(hx, hy, 3.2f)
                }
            }
            "sun" -> {
                sr.color = Color(1f, 0.85f, 0.35f, 0.09f)
                sr.rect(0f, 165f, 1280f, 555f)
            }
        }
    }

    private fun renderAttackFx(sr: ShapeRenderer, fx: BattleFxState) {
        val p = (1f - fx.attackFxTimer / fx.attackFxDuration.coerceAtLeast(0.05f)).coerceIn(0f, 1f)
        val fromX = if (fx.attackFxTargetSide == "opponent") 310f else 975f
        val fromY = if (fx.attackFxTargetSide == "opponent") 300f else 485f
        val toX = if (fx.attackFxTargetSide == "opponent") 975f else 310f
        val toY = if (fx.attackFxTargetSide == "opponent") 485f else 300f
        val col = fx.attackFxColor
        when (fx.attackFxCategory) {
            "special" -> {
                val beamP = (p / 0.65f).coerceIn(0f, 1f)
                val px = fromX + (toX - fromX) * beamP
                val py = fromY + (toY - fromY) * beamP
                sr.color = Color(col.r, col.g, col.b, (1f - p) * 0.85f)
                sr.rectLine(fromX, fromY, px, py, 10f * (1f - p * 0.5f))
                sr.color = Color(1f, 1f, 1f, (1f - p) * 0.8f)
                sr.circle(px, py, 16f + p * 26f)
                if (p > 0.5f) {
                    val bp = (p - 0.5f) / 0.5f
                    for (k in 0 until 8) {
                        val ang = k * (PI.toFloat() / 4f) + p * 2f
                        val rad = 18f + bp * 72f
                        sr.color = Color(col.r, col.g, col.b, 1f - bp)
                        sr.circle(toX + cos(ang) * rad, toY + sin(ang) * rad, 6f * (1f - bp * 0.4f))
                    }
                }
            }
            "status" -> {
                val cx = if (fx.attackFxTargetSide == "opponent") 975f else 310f
                val cy = if (fx.attackFxTargetSide == "opponent") 485f else 300f
                for (k in 0 until 10) {
                    val ang = k * (PI.toFloat() / 5f) + p * 4f
                    val rad = 35f + sin(p * PI.toFloat()) * 42f
                    val lift = p * 55f
                    sr.color = Color(col.r, col.g, col.b, (1f - p) * 0.9f)
                    sr.circle(cx + cos(ang) * rad, cy - 25f + lift + sin(ang) * 14f, 5.5f)
                }
            }
            else -> {
                val a = (1f - p).coerceIn(0f, 1f)
                val len = 25f + p * 68f
                sr.color = Color(col.r, col.g, col.b, a * 0.9f)
                sr.rectLine(toX - len, toY - len * 0.7f, toX + len, toY + len * 0.7f, 7f * a)
                sr.rectLine(toX - len * 0.7f, toY + len, toX + len * 0.7f, toY - len, 6f * a)
                for (k in 0 until 8) {
                    val ang = k * (PI.toFloat() / 4f)
                    val r = 12f + p * 75f
                    sr.color = Color(1f, 0.96f, 0.85f, a)
                    sr.circle(toX + cos(ang) * r, toY + sin(ang) * r, 5f * a)
                }
            }
        }
    }

    private fun renderMegaAura(sr: ShapeRenderer, activeMega: BattleBeat, beatElapsed: Float) {
        val p = (beatElapsed / activeMega.duration).coerceIn(0f, 1f)
        val cx = if (activeMega.side == "opponent") 975f else 310f
        val cy = if (activeMega.side == "opponent") 485f else 300f
        for (k in 0 until 12) {
            val ang = k * (PI.toFloat() / 6f) + p * 6f
            val rad = 20f + sin(p * PI.toFloat()) * 110f
            val c = if (k % 3 == 0) UiTheme.violet else if (k % 3 == 1) UiTheme.blue else UiTheme.gold
            sr.color = Color(c.r, c.g, c.b, (1f - p * 0.7f))
            sr.circle(cx + cos(ang) * rad, cy + sin(ang) * rad, 8f * (1f - p * 0.4f))
        }
    }

    private fun renderShinySparkles(sr: ShapeRenderer, fx: BattleFxState) {
        val p = 1f - (fx.shinySparkleTimer / 0.85f).coerceIn(0f, 1f)
        val cx = if (fx.shinySparkleSide == "opponent") 975f else 310f
        val cy = if (fx.shinySparkleSide == "opponent") 485f else 300f
        for (k in 0 until 10) {
            val ang = k * (PI.toFloat() / 5f) + p * 3.5f
            val r = 30f + p * 85f
            sr.color = Color(UiTheme.gold.r, UiTheme.gold.g, UiTheme.gold.b, 1f - p)
            sr.circle(cx + cos(ang) * r, cy + sin(ang) * r, 6.5f * (1f - p * 0.5f))
        }
    }

    private fun renderCatchBall(sr: ShapeRenderer, activeCatch: BattleBeat, beatElapsed: Float, sc: Float) {
        val throwEnd = 0.48f * sc
        val absorbEnd = 0.76f * sc
        val bounceEnd = 1.04f * sc
        val wobbleStep = 0.55f * sc
        val resultStart = bounceEnd + activeCatch.shakes * wobbleStep

        var bx = 975f
        var by = 445f
        var tilt = 0f

        when {
            beatElapsed < throwEnd -> {
                val t = (beatElapsed / throwEnd).coerceIn(0f, 1f)
                bx = 320f + (975f - 320f) * t
                by = 280f + (505f - 280f) * t + sin(t * PI.toFloat()) * 160f
            }
            beatElapsed < absorbEnd -> {
                by = 505f
            }
            beatElapsed < bounceEnd -> {
                val t = ((beatElapsed - absorbEnd) / (bounceEnd - absorbEnd)).coerceIn(0f, 1f)
                by = 445f + abs(sin(t * PI.toFloat() * 2f)) * 55f * (1f - t * 0.6f)
            }
            beatElapsed < resultStart -> {
                val localT = ((beatElapsed - bounceEnd) % wobbleStep) / wobbleStep
                val w = if (localT < 0.55f) sin((localT / 0.55f) * PI.toFloat() * 2f) * 14f else 0f
                bx = 975f + w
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
