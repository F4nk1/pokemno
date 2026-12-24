package com.pokemno.client.ui

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.NinePatch
import com.badlogic.gdx.scenes.scene2d.utils.Drawable
import com.badlogic.gdx.scenes.scene2d.utils.NinePatchDrawable
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import org.json.JSONObject
import java.util.Locale

data class NinePatchInsets(val left: Int, val right: Int, val top: Int, val bottom: Int)

/**
 * Schema v2 unified battle theme synchronizing HUD health cards, party trays,
 * dialog box, left combat log drawer, party selector gadget, and back buttons.
 */
data class BattleThemeSpec(
    val id: String,
    val displayName: String,
    val description: String,
    val hudPlayerSvg: String,
    val hudEnemySvg: String,
    val partyTrayPlayerSvg: String,
    val partyTrayEnemySvg: String,
    val dialogBoxSvg: String,
    val combatLogSvg: String,
    val combatLogTabSvg: String,
    val partyFrameSvg: String,
    val partySlotSvg: String,
    val partySlotHoverSvg: String,
    val partySlotSelectedSvg: String,
    val backBtnSvg: String,
    val backBtnHoverSvg: String,
    val hpBarStyle: String = "threshold", // "gradient" | "threshold"
    val isLightHud: Boolean = true,
    val isLightLog: Boolean = false,
    val isLightParty: Boolean = true,
    val accentHex: String = "52B788",
    val headerTextHex: String = "FFFDF4",
    val headerOutlineHex: String = "1D2B24",
    val bodyTextHex: String = "1F2421",
    val mutedTextHex: String = "4A524E",
    val playerLogHex: String = "9BF2CA",
    val enemyLogHex: String = "FFB4A2",
    val fieldLogHex: String = "E2ECE6",
    val frameInsets: NinePatchInsets = NinePatchInsets(12, 12, 14, 14),
    val slotInsets: NinePatchInsets = NinePatchInsets(6, 6, 6, 6),
    val unlockItemId: String = "",
)

data class BagPocketSpec(
    val id: String,
    val label: String,
    val iconSvg: String,
)

data class BagStyleSpec(
    val id: String,
    val displayName: String,
    val description: String,
    val bagSvg: String,
    val accentHex: String,
    val textHex: String,
    val panelBgHex: String,
    val unlockItemId: String = "",
    val pockets: List<BagPocketSpec>,
)

data class BattleThemeManifest(
    val version: Int,
    val battleThemes: List<BattleThemeSpec>,
    val bagStyles: List<BagStyleSpec>,
) {
    /** Backwards-compatible view over [battleThemes]. */
    val partyGadgets: List<BattleThemeSpec> get() = battleThemes

    fun themeById(id: String): BattleThemeSpec =
        battleThemes.firstOrNull { it.id == id }
            ?: battleThemes.firstOrNull { it.id == "classic" }
            ?: battleThemes.first()

    fun gadgetById(id: String): BattleThemeSpec = themeById(id)

    fun bagById(id: String): BagStyleSpec =
        bagStyles.firstOrNull { it.id == id } ?: bagStyles.first()

    companion object {
        fun parse(jsonText: String): BattleThemeManifest {
            val root = JSONObject(jsonText)
            val version = root.optInt("version", 1)

            val themesArr = root.optJSONArray("battleThemes") ?: root.getJSONArray("partyGadgets")
            val themes = (0 until themesArr.length()).map { i ->
                val o = themesArr.getJSONObject(i)
                val frameSvg = o.optString("partyFrameSvg", o.optString("frameSvg", "ui/battle/gadgets/classic_frame.svg"))
                val slotSvg = o.optString("partySlotSvg", o.optString("slotSvg", "ui/battle/gadgets/classic_slot.svg"))
                BattleThemeSpec(
                    id = o.getString("id"),
                    displayName = o.getString("displayName"),
                    description = o.optString("description", ""),
                    hudPlayerSvg = o.optString("hudPlayerSvg", "ui/battle/player_ui_health_bar.svg"),
                    hudEnemySvg = o.optString("hudEnemySvg", "ui/battle/enemy_ui_health_bar.svg"),
                    partyTrayPlayerSvg = o.optString("partyTrayPlayerSvg", "ui/battle/player_ui_party_tray.svg"),
                    partyTrayEnemySvg = o.optString("partyTrayEnemySvg", "ui/battle/enemy_ui_party_tray.svg"),
                    dialogBoxSvg = o.optString("dialogBoxSvg", "ui/battle/battle_dialog_box.svg"),
                    combatLogSvg = o.optString("combatLogSvg", "ui/battle/battle_log_panel.svg"),
                    combatLogTabSvg = o.optString("combatLogTabSvg", "ui/battle/themes/classic/combat_log_tab.svg"),
                    partyFrameSvg = frameSvg,
                    partySlotSvg = slotSvg,
                    partySlotHoverSvg = o.optString("partySlotHoverSvg", slotSvg),
                    partySlotSelectedSvg = o.optString("partySlotSelectedSvg", slotSvg),
                    backBtnSvg = o.optString("backBtnSvg", "ui/battle/battle_btn_back.svg"),
                    backBtnHoverSvg = o.optString("backBtnHoverSvg", "ui/battle/battle_btn_back_hover.svg"),
                    hpBarStyle = o.optString("hpBarStyle", "threshold"),
                    isLightHud = o.optBoolean("isLightHud", true),
                    isLightLog = o.optBoolean("isLightLog", false),
                    isLightParty = o.optBoolean("isLightParty", true),
                    accentHex = o.optString("accentHex", "52B788"),
                    headerTextHex = o.optString("headerTextHex", "FFFDF4"),
                    headerOutlineHex = o.optString("headerOutlineHex", "1D2B24"),
                    bodyTextHex = o.optString("bodyTextHex", o.optString("textHex", "1F2421")),
                    mutedTextHex = o.optString("mutedTextHex", o.optString("mutedHex", "4A524E")),
                    playerLogHex = o.optString("playerLogHex", "8BE0E0"),
                    enemyLogHex = o.optString("enemyLogHex", "F5A58C"),
                    fieldLogHex = o.optString("fieldLogHex", "CBD5E1"),
                    frameInsets = parseInsets(o.optJSONObject("frameInsets"), 12),
                    slotInsets = parseInsets(o.optJSONObject("slotInsets"), 6),
                    unlockItemId = o.optString("unlockItemId", ""),
                )
            }

            val bagsArr = root.getJSONArray("bagStyles")
            val bags = (0 until bagsArr.length()).map { i ->
                val o = bagsArr.getJSONObject(i)
                val pocketsArr = o.getJSONArray("pockets")
                val pockets = (0 until pocketsArr.length()).map { j ->
                    val p = pocketsArr.getJSONObject(j)
                    BagPocketSpec(
                        id = p.getString("id"),
                        label = p.getString("label"),
                        iconSvg = p.getString("iconSvg"),
                    )
                }
                BagStyleSpec(
                    id = o.getString("id"),
                    displayName = o.getString("displayName"),
                    description = o.optString("description", ""),
                    bagSvg = o.getString("bagSvg"),
                    accentHex = o.optString("accentHex", "D99A3B"),
                    textHex = o.optString("textHex", "FFF8EB"),
                    panelBgHex = o.optString("panelBgHex", "2A2118"),
                    unlockItemId = o.optString("unlockItemId", ""),
                    pockets = pockets,
                )
            }

            return BattleThemeManifest(version = version, battleThemes = themes, bagStyles = bags)
        }

        private fun parseInsets(obj: JSONObject?, defaultVal: Int): NinePatchInsets {
            if (obj == null) return NinePatchInsets(defaultVal, defaultVal, defaultVal, defaultVal)
            return NinePatchInsets(
                left = obj.optInt("left", defaultVal),
                right = obj.optInt("right", defaultVal),
                top = obj.optInt("top", defaultVal),
                bottom = obj.optInt("bottom", defaultVal),
            )
        }
    }
}

/**
 * Centralized GPU-cached registry for pixel-styled `.svg` UI assets, hover variants,
 * gradient HP texture, PBH battle category icons, and the drop-in `ui/battle/themes.json` manifest.
 */
class UiAssetRegistry {
    private val svgTextures = HashMap<String, Texture>()
    private val svgNinePatches = HashMap<String, Drawable>()
    private val categoryIcons = HashMap<String, Texture>()
    private val missing = HashSet<String>()
    private var cachedManifest: BattleThemeManifest? = null
    private var hpGradTex: Texture? = null

    fun themeManifest(): BattleThemeManifest {
        cachedManifest?.let { return it }
        val file = Gdx.files.internal("ui/battle/themes.json")
        val manifest = BattleThemeManifest.parse(file.readString("UTF-8"))
        cachedManifest = manifest
        return manifest
    }

    /** Cached 128x8 horizontal red -> gold -> mint -> emerald HP gradient matching references/UI.png. */
    fun hpGradientTexture(): Texture? {
        hpGradTex?.let { return it }
        return try {
            val w = 128
            val h = 8
            val pm = Pixmap(w, h, Pixmap.Format.RGBA8888)
            val cStart = Color.valueOf("EE4A4A")
            val cMid = Color.valueOf("7CE3B5")
            val cEnd = Color.valueOf("29D97F")
            for (x in 0 until w) {
                val t = x.toFloat() / (w - 1).toFloat()
                val col = if (t < 0.52f) {
                    Color(cStart).lerp(cMid, t / 0.52f)
                } else {
                    Color(cMid).lerp(cEnd, (t - 0.52f) / 0.48f)
                }
                for (y in 0 until h) {
                    val shaded = when (y) {
                        0, 1 -> Color(col.r + (1f - col.r) * 0.22f, col.g + (1f - col.g) * 0.22f, col.b + (1f - col.b) * 0.22f, 1f)
                        h - 1 -> Color(col.r * 0.78f, col.g * 0.78f, col.b * 0.78f, 1f)
                        else -> col
                    }
                    pm.setColor(shaded)
                    pm.drawPixel(x, y)
                }
            }
            val tex = Texture(pm).apply {
                setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
            }
            pm.dispose()
            hpGradTex = tex
            tex
        } catch (_: Throwable) {
            null
        }
    }

    fun svgTexture(
        relativePath: String,
        width: Int,
        height: Int,
        colorTokens: Map<String, String> = emptyMap(),
        pixelCrisp: Boolean = true,
    ): Texture? {
        val tokenKey = if (colorTokens.isEmpty()) "" else colorTokens.entries.sortedBy { it.key }.joinToString(",") { "${it.key}=${it.value}" }
        val cacheKey = "$relativePath|${width}x$height|$pixelCrisp|$tokenKey"
        svgTextures[cacheKey]?.let { return it }
        if (missing.contains(cacheKey)) return null
        val file = Gdx.files.internal(relativePath)
        if (!file.exists()) {
            missing.add(cacheKey)
            return null
        }
        val tex = SvgRasterizer.rasterizeToTexture(file.readBytes(), width, height, colorTokens, pixelCrisp)
        if (tex != null) svgTextures[cacheKey] = tex else missing.add(cacheKey)
        return tex
    }

    fun svgDrawable(
        relativePath: String,
        width: Int,
        height: Int,
        colorTokens: Map<String, String> = emptyMap(),
        pixelCrisp: Boolean = true,
    ): Drawable? = svgTexture(relativePath, width, height, colorTokens, pixelCrisp)?.let { TextureRegionDrawable(it) }

    fun svgNinePatch(
        relativePath: String,
        width: Int,
        height: Int,
        insets: NinePatchInsets,
        colorTokens: Map<String, String> = emptyMap(),
        pixelCrisp: Boolean = true,
    ): Drawable? {
        val tokenKey = if (colorTokens.isEmpty()) "" else colorTokens.entries.sortedBy { it.key }.joinToString(",") { "${it.key}=${it.value}" }
        val cacheKey = "9p:$relativePath|${width}x$height|${insets.left},${insets.right},${insets.top},${insets.bottom}|$pixelCrisp|$tokenKey"
        svgNinePatches[cacheKey]?.let { return it }
        val tex = svgTexture(relativePath, width, height, colorTokens, pixelCrisp) ?: return null
        val l = insets.left.coerceIn(0, tex.width / 2 - 1)
        val r = insets.right.coerceIn(0, tex.width / 2 - 1)
        val t = insets.top.coerceIn(0, tex.height / 2 - 1)
        val b = insets.bottom.coerceIn(0, tex.height / 2 - 1)
        val patch = NinePatchDrawable(NinePatch(tex, l, r, t, b))
        svgNinePatches[cacheKey] = patch
        return patch
    }

    fun categoryIcon(category: String): Texture? {
        val key = when (category.lowercase(Locale.ROOT)) {
            "physical" -> "physical"
            "special" -> "special"
            else -> "status"
        }
        categoryIcons[key]?.let { return it }
        if (missing.contains("cat:$key")) return null
        val f = Gdx.files.internal("pack/ui/categories/$key.png")
        if (!f.exists()) {
            missing.add("cat:$key")
            return null
        }
        val tex = Texture(f).apply {
            setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
        }
        categoryIcons[key] = tex
        return tex
    }

    fun dispose() {
        hpGradTex?.dispose()
        hpGradTex = null
        svgNinePatches.clear()
        svgTextures.values.forEach { it.dispose() }
        svgTextures.clear()
        categoryIcons.values.forEach { it.dispose() }
        categoryIcons.clear()
        missing.clear()
        cachedManifest = null
    }
}
