package com.pokemno.client.avatar

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.TextureRegion
import org.json.JSONObject
import pokemno.v1.Pokemno

/**
 * Renderiza sprites auténticos de Bruno y Aura aplicando paletas personalizadas
 * en tiempo real sobre los PNG indexados de Pokeemerald-Base-Hispana.
 * Usa métricas exactas por animación (`avatar_palettes.json`) para soportar
 * walking, running, surfing (32x32 exacto), mach_bike, fishing y field_move.
 */
object AvatarPalettePresets {
    val skinSwatches = listOf(
        Color.valueOf("FFC594"), // Claro (original)
        Color.valueOf("F2B88B"), // Cálido
        Color.valueOf("E09F70"), // Trigueño
        Color.valueOf("C68652"), // Moreno
        Color.valueOf("9C6238"), // Oscuro
        Color.valueOf("6F4226"), // Ébano
    )
    val hairSwatches = listOf(
        Color.valueOf("FFFFFF"), // Blanco (Bruno)
        Color.valueOf("334155"), // Grafito
        Color.valueOf("1E293B"), // Negro azabache
        Color.valueOf("7C4A2D"), // Castaño
        Color.valueOf("D97706"), // Rubio dorado
        Color.valueOf("DC2626"), // Carmesí
        Color.valueOf("2563EB"), // Azul cobalto
        Color.valueOf("7C3AED"), // Violeta
    )
    val outfitSwatches = listOf(
        Color.valueOf("EF4444"), // Rojo Hoenn
        Color.valueOf("10B981"), // Esmeralda
        Color.valueOf("3B82F6"), // Zafiro
        Color.valueOf("1E293B"), // Obsidiana
        Color.valueOf("F59E0B"), // Ámbar
        Color.valueOf("8B5CF6"), // Índigo
        Color.valueOf("EC4899"), // Coral rosa
        Color.valueOf("E2E8F0"), // Platino
    )
    val accentSwatches = listOf(
        Color.valueOf("22C55E"), // Verde Esmeralda
        Color.valueOf("38BDF8"), // Celeste
        Color.valueOf("FACC15"), // Oro
        Color.valueOf("F97316"), // Naranja
        Color.valueOf("F43F5E"), // Rubí
        Color.valueOf("A78BFA"), // Lavanda
        Color.valueOf("94A3B8"), // Plata
        Color.valueOf("0F172A"), // Carbón
    )
    val pantsSwatches = listOf(
        Color.valueOf("293962"), // Azul marino
        Color.valueOf("1E293B"), // Negro pizarra
        Color.valueOf("3F3F46"), // Gris oscuro
        Color.valueOf("4A3139"), // Café oscuro
        Color.valueOf("1E3A8A"), // Mezclilla
        Color.valueOf("064E3B"), // Verde bosque
        Color.valueOf("7F1D1D"), // Vino
        Color.valueOf("475569"), // Acero
    )

    fun defaultStyle(base: String = "brendan"): Pokemno.AvatarStyle =
        Pokemno.AvatarStyle.newBuilder()
            .setBase(if (base == "may") "may" else "brendan")
            .setSkin(0)
            .setHair(if (base == "may") 3 else 0)
            .setOutfit(0)
            .setAccent(0)
            .setPants(0)
            .build()
}

private data class AnimSpec(val frameWidth: Int, val frameHeight: Int, val frameCount: Int)

private data class BasePaletteDef(
    val paletteRgba: IntArray,
    val slots: Map<String, List<Int>>,
    val animSpecs: Map<String, AnimSpec>,
)

class AvatarRenderer {
    private val baseDefs = HashMap<String, BasePaletteDef>()
    private val animPixmaps = HashMap<String, HashMap<String, Pixmap>>()
    private val cachedSheets = LinkedHashMap<String, Texture>(48, 0.75f, true)
    private val cachedFrames = HashMap<String, Array<TextureRegion>>()

    init {
        loadMetadata()
    }

    private fun loadMetadata() {
        val metaFile = Gdx.files.internal("pack/sprites/avatars/avatar_palettes.json")
        if (!metaFile.exists()) return
        val root = JSONObject(metaFile.readString("UTF-8"))
        for (name in listOf("brendan", "may")) {
            val obj = root.optJSONObject(name) ?: continue
            val palArr = obj.getJSONArray("palette")
            val palRgba = IntArray(palArr.length()) { i ->
                val c = Color.valueOf(palArr.getString(i).removePrefix("#"))
                Color.rgba8888(c.r, c.g, c.b, 1f)
            }
            val slotsObj = obj.getJSONObject("slots")
            val slots = HashMap<String, List<Int>>()
            slotsObj.keys().forEach { key ->
                val arr = slotsObj.getJSONArray(key)
                slots[key] = List(arr.length()) { arr.getInt(it) }
            }
            val specs = HashMap<String, AnimSpec>()
            obj.optJSONObject("anims")?.let { animsObj ->
                animsObj.keys().forEach { aKey ->
                    val ao = animsObj.getJSONObject(aKey)
                    specs[aKey] = AnimSpec(
                        frameWidth = ao.optInt("frameWidth", 16),
                        frameHeight = ao.optInt("frameHeight", 32),
                        frameCount = ao.optInt("frameCount", 9),
                    )
                }
            }
            baseDefs[name] = BasePaletteDef(palRgba, slots, specs)

            val map = HashMap<String, Pixmap>()
            for (anim in listOf("walking", "running", "surfing", "mach_bike", "acro_bike", "fishing", "field_move", "underwater")) {
                val sheet = Gdx.files.internal("pack/sprites/avatars/${name}_${anim}.png")
                if (sheet.exists()) {
                    map[anim] = Pixmap(sheet)
                }
            }
            animPixmaps[name] = map
        }
    }

    fun styleKey(style: Pokemno.AvatarStyle?, mode: String = "walking"): String {
        val s = style ?: AvatarPalettePresets.defaultStyle()
        val base = if (s.base == "may") "may" else "brendan"
        return "$base:$mode:${s.skin}:${s.hair}:${s.outfit}:${s.accent}:${s.pants}"
    }

    fun getFrame(
        style: Pokemno.AvatarStyle?,
        facing: Pokemno.Direction,
        walkPhase: Int,
        running: Boolean = false,
        surfing: Boolean = false,
        biking: Boolean = false,
        mountingSurf: Boolean = false,
    ): TextureRegion? {
        val animName = when {
            surfing -> "surfing"
            biking -> "mach_bike"
            running -> "running"
            else -> "walking"
        }
        val frames = getOrBuildFrames(style, animName) ?: return null

        // Authentic Pokeemerald sPicTable_BrendanSurfing (6 frames of 32x32 -> +2 mirrored right = 8)
        if (animName == "surfing" && frames.size >= 8) {
            val jumpOff = if (mountingSurf) 1 else 0
            return when (facing) {
                Pokemno.Direction.DIRECTION_UP -> frames[2 + jumpOff]
                Pokemno.Direction.DIRECTION_LEFT -> frames[4 + jumpOff]
                Pokemno.Direction.DIRECTION_RIGHT -> frames[6 + jumpOff]
                else -> frames[0 + jumpOff]
            }
        }
        if (frames.size < 12) {
            return frames[0]
        }
        return when (facing) {
            Pokemno.Direction.DIRECTION_UP -> when (walkPhase % 3) {
                1 -> frames[5]; 2 -> frames[6]; else -> frames[1]
            }
            Pokemno.Direction.DIRECTION_LEFT -> when (walkPhase % 3) {
                1 -> frames[7]; 2 -> frames[8]; else -> frames[2]
            }
            Pokemno.Direction.DIRECTION_RIGHT -> when (walkPhase % 3) {
                1 -> frames[10]; 2 -> frames[11]; else -> frames[9]
            }
            else -> when (walkPhase % 3) {
                1 -> frames[3]; 2 -> frames[4]; else -> frames[0]
            }
        }
    }

    /**
     * Authentic Pokeemerald fishing sheet (12 frames of 32x32 + 4 mirrored East = 16):
     * stage 0..3 = cast animation (or 2<->3 hooked tug).
     */
    fun getFishingFrame(style: Pokemno.AvatarStyle?, facing: Pokemno.Direction, stage: Int): TextureRegion? {
        val frames = getOrBuildFrames(style, "fishing") ?: return getFrame(style, facing, 0)
        if (frames.size < 16) return getFrame(style, facing, 0)
        val s = stage.coerceIn(0, 3)
        return when (facing) {
            Pokemno.Direction.DIRECTION_LEFT -> frames[s]
            Pokemno.Direction.DIRECTION_UP -> frames[4 + s]
            Pokemno.Direction.DIRECTION_RIGHT -> frames[12 + s]
            else -> frames[8 + s]
        }
    }

    /** Authentic Pokeemerald field move pose (arm raised, 5 frames of 32x32). */
    fun getFieldMoveFrame(style: Pokemno.AvatarStyle?, stage: Int): TextureRegion? {
        val frames = getOrBuildFrames(style, "field_move") ?: return null
        if (frames.isEmpty()) return null
        return frames[stage.coerceIn(0, frames.lastIndex)]
    }

    private fun getOrBuildFrames(style: Pokemno.AvatarStyle?, animName: String): Array<TextureRegion>? {
        val key = styleKey(style, animName)
        return cachedFrames.getOrPut(key) { buildFrames(style, animName) ?: return null }
    }

    private fun buildFrames(style: Pokemno.AvatarStyle?, animName: String): Array<TextureRegion>? {
        val s = style ?: AvatarPalettePresets.defaultStyle()
        val base = if (s.base == "may") "may" else "brendan"
        val def = baseDefs[base] ?: return null
        val pmap = animPixmaps[base] ?: return null
        val src = pmap[animName] ?: pmap["walking"] ?: return null

        val colorMap = HashMap<Int, Int>()
        fun mapSlot(slotName: String, swatchList: List<Color>, idx: Int) {
            val palIndices = def.slots[slotName] ?: return
            if (palIndices.isEmpty()) return
            val target = swatchList[idx.coerceIn(0, swatchList.lastIndex)]
            val lums = palIndices.map { pi ->
                val c = Color(def.paletteRgba[pi])
                0.299f * c.r + 0.587f * c.g + 0.114f * c.b
            }
            val midLum = lums.average().toFloat().coerceAtLeast(0.08f)
            palIndices.forEachIndexed { i, pi ->
                val ratio = (lums[i] / midLum).coerceIn(0.45f, 1.35f)
                val r = (target.r * ratio).coerceIn(0f, 1f)
                val g = (target.g * ratio).coerceIn(0f, 1f)
                val b = (target.b * ratio).coerceIn(0f, 1f)
                val origPacked = rgb24(def.paletteRgba[pi])
                colorMap[origPacked] = Color.rgba8888(r, g, b, 1f)
            }
        }

        if (s.skin > 0) mapSlot("skin", AvatarPalettePresets.skinSwatches, s.skin)
        if (!(base == "brendan" && s.hair == 0) && !(base == "may" && s.hair == 3)) {
            mapSlot("hair", AvatarPalettePresets.hairSwatches, s.hair)
        }
        if (s.outfit > 0) mapSlot("outfit", AvatarPalettePresets.outfitSwatches, s.outfit)
        if (s.accent > 0) mapSlot("accent", AvatarPalettePresets.accentSwatches, s.accent)
        if (s.pants > 0) mapSlot("pants", AvatarPalettePresets.pantsSwatches, s.pants)

        val out = Pixmap(src.width, src.height, Pixmap.Format.RGBA8888)
        for (y in 0 until src.height) {
            for (x in 0 until src.width) {
                val px = src.getPixel(x, y)
                val alpha = px and 0xFF
                if (alpha == 0) {
                    out.drawPixel(x, y, 0)
                } else {
                    val mapped = colorMap[rgb24(px)]
                    out.drawPixel(x, y, mapped ?: px)
                }
            }
        }
        val tex = Texture(out)
        tex.setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
        out.dispose()

        val key = styleKey(s, animName)
        cachedSheets[key] = tex
        trimCache()

        val spec = def.animSpecs[animName]
        val fw = (spec?.frameWidth ?: if (animName in setOf("surfing", "mach_bike", "acro_bike", "fishing", "field_move", "underwater")) 32 else 16).coerceAtMost(src.width)
        val fh = (spec?.frameHeight ?: src.height.coerceAtMost(32)).coerceAtMost(src.height)
        val rawCount = (src.width / fw).coerceAtLeast(1)

        // Surfing: 6 raw 32x32 frames (0..1 Down, 2..3 Up, 4..5 Left) + 2 mirrored East (6..7)
        if (animName == "surfing" && rawCount >= 6) {
            return Array(8) { i ->
                if (i < 6) {
                    TextureRegion(tex, i * fw, 0, fw, fh)
                } else {
                    val mirrorIdx = if (i == 6) 4 else 5
                    TextureRegion(tex, mirrorIdx * fw, 0, fw, fh).apply { flip(true, false) }
                }
            }
        }

        // Fishing: 12 raw 32x32 frames (0..3 Left, 4..7 Up, 8..11 Down) + 4 mirrored East (12..15)
        if (animName == "fishing" && rawCount >= 12) {
            return Array(16) { i ->
                if (i < 12) {
                    TextureRegion(tex, i * fw, 0, fw, fh)
                } else {
                    val mirrorIdx = i - 12
                    TextureRegion(tex, mirrorIdx * fw, 0, fw, fh).apply { flip(true, false) }
                }
            }
        }

        // Field move / underwater / misc
        if (animName == "field_move" || animName == "underwater" || rawCount < 9) {
            return Array(rawCount) { i -> TextureRegion(tex, i * fw, 0, fw, fh) }
        }

        // Standard 9-frame walking/running/mach_bike + 3 mirrored Right frames
        return Array(12) { i ->
            if (i < 9) {
                TextureRegion(tex, i * fw, 0, fw, fh)
            } else {
                val mirrorIdx = when (i) {
                    9 -> 2; 10 -> 7; else -> 8
                }
                TextureRegion(tex, mirrorIdx * fw, 0, fw, fh).apply { flip(true, false) }
            }
        }
    }

    private fun rgb24(rgba: Int): Int = (rgba ushr 8) and 0xFFFFFF

    private fun trimCache() {
        while (cachedSheets.size > 48) {
            val it = cachedSheets.entries.iterator()
            if (!it.hasNext()) break
            val entry = it.next()
            cachedFrames.remove(entry.key)
            entry.value.dispose()
            it.remove()
        }
    }

    fun dispose() {
        cachedSheets.values.forEach { it.dispose() }
        cachedSheets.clear()
        cachedFrames.clear()
        animPixmaps.values.forEach { m -> m.values.forEach { it.dispose() } }
        animPixmaps.clear()
    }
}
