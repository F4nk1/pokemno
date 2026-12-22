package com.pokemno.client.ui

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.math.Vector2
import com.badlogic.gdx.scenes.scene2d.Actor
import com.badlogic.gdx.scenes.scene2d.InputEvent
import com.badlogic.gdx.scenes.scene2d.Stage
import com.badlogic.gdx.scenes.scene2d.Touchable
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.Table
import com.badlogic.gdx.scenes.scene2d.utils.ClickListener
import com.pokemno.client.domain.EffectivenessTier
import com.pokemno.client.domain.TypeChart

/**
 * PokeMMO signature HUD container: rests pale & unobtrusive at `restOpacityProvider()` (~40%),
 * smoothly darkening to ~96% opacity over ~150ms when the pointer enters or when `forceActive()` is true.
 */
class FadeOnHoverContainer(
    private val restOpacityProvider: () -> Float,
    private val activeOpacity: Float = 0.96f,
    private val forceActive: () -> Boolean = { false },
) : Table() {

    private var hovered: Boolean = false
    private var currentAlpha: Float = restOpacityProvider().coerceIn(0.20f, 1f)
    private val tmpVec = Vector2()

    init {
        touchable = Touchable.enabled
        color.a = currentAlpha
        addListener(object : ClickListener() {
            override fun enter(event: InputEvent?, x: Float, y: Float, pointer: Int, fromActor: Actor?) {
                if (pointer == -1) hovered = true
            }

            override fun exit(event: InputEvent?, x: Float, y: Float, pointer: Int, toActor: Actor?) {
                if (pointer == -1 && (toActor == null || !toActor.isDescendantOf(this@FadeOnHoverContainer))) {
                    hovered = false
                }
            }
        })
    }

    override fun act(delta: Float) {
        super.act(delta)
        val st = stage
        if (st != null && isVisible) {
            tmpVec.set(Gdx.input.x.toFloat(), Gdx.input.y.toFloat())
            st.screenToStageCoordinates(tmpVec)
            stageToLocalCoordinates(tmpVec)
            hovered = tmpVec.x in 0f..width && tmpVec.y in 0f..height
        }
        val target = if (hovered || forceActive()) activeOpacity else restOpacityProvider().coerceIn(0.20f, 1f)
        val step = delta * 5.8f
        currentAlpha = when {
            currentAlpha < target -> (currentAlpha + step).coerceAtMost(target)
            currentAlpha > target -> (currentAlpha - step).coerceAtLeast(target)
            else -> target
        }
        color.a = currentAlpha
    }
}

/**
 * Stage-level floating tooltip manager supporting White Paper Tooltips and Dark Keybind Pills.
 * Automatically clamps within the live Stage viewport bounds.
 */
class FloatingTooltipOverlay(private val stage: Stage) {
    private var currentTip: Actor? = null
    private var anchorActor: Actor? = null
    private val tmpPos = Vector2()

    fun showAbove(anchor: Actor, content: Table, gapY: Float = 8f) {
        hide()
        content.touchable = Touchable.disabled
        content.pack()
        currentTip = content
        anchorActor = anchor
        stage.addActor(content)
        positionRelative(anchor, content, above = true, sideLeft = false, gap = gapY)
    }

    fun showBelow(anchor: Actor, content: Table, gapY: Float = 8f) {
        hide()
        content.touchable = Touchable.disabled
        content.pack()
        currentTip = content
        anchorActor = anchor
        stage.addActor(content)
        positionRelative(anchor, content, above = false, sideLeft = false, gap = gapY)
    }

    fun showLeftOf(anchor: Actor, content: Table, gapX: Float = 10f) {
        hide()
        content.touchable = Touchable.disabled
        content.pack()
        currentTip = content
        anchorActor = anchor
        stage.addActor(content)
        positionRelative(anchor, content, above = false, sideLeft = true, gap = gapX)
    }

    fun hideIfAnchor(anchor: Actor) {
        if (anchorActor === anchor) hide()
    }

    fun hide() {
        currentTip?.remove()
        currentTip = null
        anchorActor = null
    }

    fun toFront() {
        currentTip?.toFront()
    }

    private fun positionRelative(anchor: Actor, tip: Table, above: Boolean, sideLeft: Boolean, gap: Float) {
        tmpPos.set(0f, 0f)
        anchor.localToStageCoordinates(tmpPos)
        val vw = stage.viewport.worldWidth
        val vh = stage.viewport.worldHeight
        val pad = 10f

        var tx: Float
        var ty: Float
        if (sideLeft) {
            tx = tmpPos.x - tip.width - gap
            ty = tmpPos.y + anchor.height / 2f - tip.height / 2f
            if (tx < pad) tx = tmpPos.x + anchor.width + gap
        } else {
            tx = tmpPos.x + (anchor.width - tip.width) / 2f
            ty = if (above) tmpPos.y + anchor.height + gap else tmpPos.y - tip.height - gap
            if (above && ty + tip.height > vh - pad) ty = tmpPos.y - tip.height - gap
            if (!above && ty < pad) ty = tmpPos.y + anchor.height + gap
        }
        tx = tx.coerceIn(pad, (vw - tip.width - pad).coerceAtLeast(pad))
        ty = ty.coerceIn(pad, (vh - tip.height - pad).coerceAtLeast(pad))
        tip.setPosition(tx, ty)
        tip.toFront()
    }

    companion object {
        fun buildDarkKeybindPill(skin: Skin, title: String, keycap: String = "", subtitle: String = ""): Table {
            val uiSkin = skin
            val box = Table().apply {
                background = uiSkin.getDrawable("dark-tooltip")
                pad(7f, 12f, 7f, 12f)
            }
            val row = Table()
            row.add(Label(title, uiSkin, "medium")).left()
            if (keycap.isNotBlank()) {
                val cap = Table().apply {
                    background = uiSkin.getDrawable("keycap")
                    pad(1f, 6f, 1f, 6f)
                    add(Label(keycap, uiSkin, "tiny").apply { color = Color.WHITE })
                }
                row.add(cap).padLeft(8f)
            }
            box.add(row).left().row()
            if (subtitle.isNotBlank()) {
                box.add(Label(subtitle, uiSkin, "tiny").apply { color = UiTheme.textMuted }).left().padTop(2f)
            }
            return box
        }

        fun buildPaperCard(skin: Skin, width: Float = 260f, fill: (Table) -> Unit): Table {
            val uiSkin = skin
            val box = Table().apply {
                background = uiSkin.getDrawable("paper-tooltip")
                pad(10f, 12f, 10f, 12f)
            }
            val inner = Table().apply { defaults().left() }
            fill(inner)
            box.add(inner).width(width)
            return box
        }

        fun paperSeparator(skin: Skin, width: Float = 240f): Actor =
            Table().apply {
                background = UiTheme.solidDrawable(Color(0.29f, 0.45f, 0.62f, 0.28f))
                setSize(width, 1f)
            }
    }
}

/** Pure visual effectiveness badge mapping domain [EffectivenessTier] to label + tint. */
data class EffBadge(val label: String, val color: Color) {
    companion object {
        fun fromTier(tier: EffectivenessTier): EffBadge = when (tier) {
            EffectivenessTier.STATUS -> EffBadge("Estado", Color.valueOf("60A5FA"))
            EffectivenessTier.IMMUNE -> EffBadge("Inmune", UiTheme.crimson)
            EffectivenessTier.NOT_VERY_EFFECTIVE -> EffBadge("Poco eficaz", Color.valueOf("FB923C"))
            EffectivenessTier.ULTRA_EFFECTIVE -> EffBadge("Súper eficaz ×4", Color.valueOf("4ADE80"))
            EffectivenessTier.SUPER_EFFECTIVE -> EffBadge("Muy eficaz", Color.valueOf("4ADE80"))
            EffectivenessTier.NEUTRAL -> EffBadge("Eficaz", Color(0.80f, 0.85f, 0.90f, 0.90f))
        }

        fun forMove(category: String, moveType: String, defenderTypes: List<String>): EffBadge =
            fromTier(TypeChart.tierFor(category, moveType, defenderTypes))
    }
}
