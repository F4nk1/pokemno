package com.pokemno.client.feature.world

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.GL20
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.BitmapFont
import com.badlogic.gdx.graphics.g2d.GlyphLayout
import com.badlogic.gdx.graphics.g2d.SpriteBatch
import com.badlogic.gdx.graphics.glutils.ShapeRenderer
import com.badlogic.gdx.math.Matrix4
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.pokemno.client.audio.AudioManager
import com.pokemno.client.domain.GameState
import com.pokemno.client.net.WsProtobufClient
import com.pokemno.client.ui.UiTheme
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.sin

/** Manages overworld timed cutscenes (ferry sailing, Fly takeoff, fishing, HM moves, battle wipe, warp fades). */
internal class WorldCutscenes(
    private val batch: SpriteBatch,
    skin: Skin,
    private val state: GameState,
    private val fieldFx: FieldEffectAssets,
    private val audio: AudioManager,
    private val ws: WsProtobufClient,
    private val rt: WorldRuntimeState,
    private val onEnterBattle: () -> Unit,
) {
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
    private var pendingBattleAfterWipe: Boolean = false
    private var lastFishingDotCount: Int = 0

    private val worldFont: BitmapFont = skin.getFont("tiny-font")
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

    fun startBattleWipe() {
        battleWipeActive = true
        battleWipeProgress = 0f
        pendingBattleAfterWipe = true
        audio.playSfx("battle_start")
    }

    fun startFlySequence(destMapId: String) {
        val self = state.selfChar ?: return ws.sendFlyToMap(destMapId)
        audio.playSfx("fly")
        rt.groundEffects.add(ActiveGroundFx("bird", self.x.toFloat(), self.y.toFloat(), duration = 0.60f))
        startSequence("fly_out", 0.58f) {
            warpFadeAlpha = 1.0f
            ws.sendFlyToMap(destMapId)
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

    fun update(delta: Float, showToast: (String, Float) -> Unit): Boolean {
        if (warpFadeAlpha > 0f) warpFadeAlpha = (warpFadeAlpha - delta * 2.6f).coerceAtLeast(0f)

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
