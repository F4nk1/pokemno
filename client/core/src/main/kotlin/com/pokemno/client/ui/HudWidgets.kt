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
import org.json.JSONArray
import org.json.JSONObject
import java.util.Locale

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
        // Robust bounds hit-check prevents flicker when crossing between child actors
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
 * Stage-level floating tooltip manager supporting both:
 * - White Paper Tooltips (Item specs, Move specs, PC/Pokédex hover details)
 * - Dark Keybind Pills (Dock / Hotbar icons)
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
            val box = Table().apply {
                background = skin.getDrawable("dark-tooltip")
                pad(7f, 12f, 7f, 12f)
            }
            val row = Table()
            row.add(Label(title, skin, "medium")).left()
            if (keycap.isNotBlank()) {
                val cap = Table().apply {
                    background = skin.getDrawable("keycap")
                    pad(1f, 6f, 1f, 6f)
                    add(Label(keycap, skin, "tiny").apply { color = Color.WHITE })
                }
                row.add(cap).padLeft(8f)
            }
            box.add(row).left().row()
            if (subtitle.isNotBlank()) {
                box.add(Label(subtitle, skin, "tiny").apply { color = UiTheme.textMuted }).left().padTop(2f)
            }
            return box
        }

        fun buildPaperCard(skin: Skin, width: Float = 260f, fill: (Table) -> Unit): Table {
            val box = Table().apply {
                background = skin.getDrawable("paper-tooltip")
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

/**
 * Dynamic client-side type effectiveness calculator loaded directly from `pack/types_es.json`
 * (mirrored from vendor/Pokeemerald-Base-Hispana) — zero hardcoded type tables.
 */
object TypeChartClient {
    private val esToConst = HashMap<String, String>()
    private val chart = HashMap<String, Map<String, Float>>()
    private var loaded = false

    fun ensureLoaded() {
        if (loaded) return
        loaded = true
        try {
            val f = Gdx.files?.internal("pack/types_es.json") ?: return
            if (f.exists()) loadFromJson(f.readString("UTF-8"))
        } catch (_: Exception) {
        }
    }

    fun loadFromJson(raw: String) {
        esToConst.clear()
        chart.clear()
        val root = JSONObject(raw)
        val names = root.optJSONObject("names")
        if (names != null) {
            names.keys().forEach { constKey ->
                val esName = names.getString(constKey)
                esToConst[esName.lowercase(Locale.ROOT)] = constKey
                esToConst[constKey.lowercase(Locale.ROOT)] = constKey
                esToConst[constKey.removePrefix("TYPE_").lowercase(Locale.ROOT)] = constKey
            }
        }
        val ch = root.optJSONObject("chart")
        if (ch != null) {
            ch.keys().forEach { atk ->
                val sub = ch.getJSONObject(atk)
                val map = HashMap<String, Float>()
                sub.keys().forEach { def ->
                    map[def] = sub.getDouble(def).toFloat()
                }
                chart[atk] = map
            }
        }
        loaded = true
    }

    fun effectiveness(moveTypeEsOrConst: String, defenderTypesEsOrConst: List<String>): Float {
        ensureLoaded()
        val atk = esToConst[moveTypeEsOrConst.trim().lowercase(Locale.ROOT)] ?: return 1f
        val row = chart[atk] ?: return 1f
        var mult = 1f
        for (defRaw in defenderTypesEsOrConst) {
            val def = esToConst[defRaw.trim().lowercase(Locale.ROOT)] ?: continue
            mult *= (row[def] ?: 1f)
        }
        return mult
    }

    data class EffBadge(val label: String, val color: Color)

    fun badgeFor(category: String, moveType: String, defenderTypes: List<String>): EffBadge {
        if (category.equals("status", ignoreCase = true)) {
            return EffBadge("Estado", Color.valueOf("60A5FA"))
        }
        val mult = effectiveness(moveType, defenderTypes)
        return when {
            mult == 0f -> EffBadge("Inmune", UiTheme.crimson)
            mult < 1f -> EffBadge("Poco eficaz", Color.valueOf("FB923C"))
            mult >= 2f -> EffBadge(if (mult >= 4f) "Súper eficaz ×4" else "Muy eficaz", Color.valueOf("4ADE80"))
            else -> EffBadge("Eficaz", Color(0.80f, 0.85f, 0.90f, 0.90f))
        }
    }
}

/**
 * Dynamic client-side nature modifier lookup loaded from `pack/natures_es.json`
 * so the compact Pokémon hover card shows `+Def` (green) / `-Vel` (red) accurately.
 */
object NatureTableClient {
    data class NatureInfo(val displayName: String, val statUp: String, val statDown: String)

    private val byKey = HashMap<String, NatureInfo>()
    private var loaded = false

    fun ensureLoaded() {
        if (loaded) return
        loaded = true
        try {
            val f = Gdx.files?.internal("pack/natures_es.json") ?: return
            if (f.exists()) loadFromJson(f.readString("UTF-8"))
        } catch (_: Exception) {
        }
    }

    fun loadFromJson(raw: String) {
        byKey.clear()
        val arr = JSONArray(raw)
        for (i in 0 until arr.length()) {
            val o = arr.getJSONObject(i)
            val id = o.optString("id", "")
            val name = o.optString("name", id)
            val up = shortStat(o.optString("statUp", ""))
            val down = shortStat(o.optString("statDown", ""))
            val info = NatureInfo(name, up, down)
            if (id.isNotBlank()) byKey[id.lowercase(Locale.ROOT)] = info
            if (name.isNotBlank()) byKey[name.lowercase(Locale.ROOT)] = info
        }
        loaded = true
    }

    private fun shortStat(code: String): String = when (code) {
        "atk" -> "Atq"
        "def" -> "Def"
        "spAtk" -> "AtE"
        "spDef" -> "DfE"
        "spd" -> "Vel"
        else -> ""
    }

    fun lookup(natureIdOrName: String): NatureInfo {
        ensureLoaded()
        return byKey[natureIdOrName.trim().lowercase(Locale.ROOT)]
            ?: NatureInfo(natureIdOrName.removePrefix("NATURE_").lowercase().replaceFirstChar { it.uppercase() }, "", "")
    }
}
