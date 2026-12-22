package com.pokemno.client.ui

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.BitmapFont
import com.badlogic.gdx.graphics.g2d.NinePatch
import com.badlogic.gdx.graphics.g2d.freetype.FreeTypeFontGenerator
import com.badlogic.gdx.scenes.scene2d.ui.Image
import com.badlogic.gdx.scenes.scene2d.ui.ImageButton
import com.badlogic.gdx.scenes.scene2d.ui.Label
import com.badlogic.gdx.scenes.scene2d.ui.List
import com.badlogic.gdx.scenes.scene2d.ui.ScrollPane
import com.badlogic.gdx.scenes.scene2d.ui.Skin
import com.badlogic.gdx.scenes.scene2d.ui.TextButton
import com.badlogic.gdx.scenes.scene2d.ui.TextField
import com.badlogic.gdx.scenes.scene2d.ui.Window
import com.badlogic.gdx.scenes.scene2d.utils.Drawable
import com.badlogic.gdx.scenes.scene2d.utils.NinePatchDrawable
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import java.util.Locale

/**
 * Tema oscuro moderno minimalista estilo PokeMMO.
 * - Tipografía HD nítida via gdx-freetype (NotoSans Regular / Medium / Bold).
 * - Paneles carbón translúcidos cacheados (cero fugas de VRAM por recreación de Drawables).
 * - Un único pixel blanco compartido para todos los fondos sólidos tintados.
 */
object UiTheme {
    val bgDeep: Color = Color.valueOf("0A0E14")
    val panelGlass: Color = Color(0.06f, 0.08f, 0.11f, 0.88f)
    val panelSolid: Color = Color.valueOf("11161F")
    val panelElevated: Color = Color(0.10f, 0.13f, 0.18f, 0.92f)
    val borderSubtle: Color = Color(1f, 1f, 1f, 0.12f)
    val borderStrong: Color = Color(1f, 1f, 1f, 0.24f)

    val accent: Color = Color.valueOf("10B981")
    val accentHover: Color = Color.valueOf("34D399")
    val accentDim: Color = Color(0.06f, 0.72f, 0.50f, 0.18f)
    val blue: Color = Color.valueOf("38BDF8")
    val amber: Color = Color.valueOf("F59E0B")
    val crimson: Color = Color.valueOf("EF4444")
    val violet: Color = Color.valueOf("A78BFA")
    val gold: Color = Color.valueOf("FACC15")

    val textPrimary: Color = Color.valueOf("F1F5F9")
    val textSecondary: Color = Color.valueOf("CBD5E1")
    val textMuted: Color = Color.valueOf("7D8B9E")

    // PokeMMO-inspired dual visual language: cool matte slate chrome + crisp white paper tooltips + warm amber hover
    val slateWindow: Color = Color(0.204f, 0.227f, 0.251f, 0.96f)   // #343A40
    val slateSlot: Color = Color(0.165f, 0.188f, 0.212f, 0.95f)     // #2A3036
    val steelHeader: Color = Color(0.247f, 0.322f, 0.392f, 0.98f)   // #3F5264
    val hudDark: Color = Color(0.102f, 0.122f, 0.169f, 0.95f)       // #1A1F2B
    val hudBorder: Color = Color(0.32f, 0.38f, 0.48f, 0.55f)
    val amberFocus: Color = Color.valueOf("EAB844")
    val paperWhite: Color = Color(0.973f, 0.980f, 0.988f, 0.98f)    // #F8FAFC
    val paperBorder: Color = Color.valueOf("4B749F")
    val paperText: Color = Color.valueOf("1E242B")
    val paperMuted: Color = Color.valueOf("52606D")

    private val ownedTextures = mutableListOf<Texture>()
    private val roundedPanelCache = HashMap<String, Drawable>()
    private var whitePixel: Texture? = null
    private val iconCache = HashMap<String, Texture>()
    private val typeIconCache = HashMap<String, Texture>()
    private val itemIconCache = HashMap<String, Texture>()

    private const val SPANISH_CHARS = FreeTypeFontGenerator.DEFAULT_CHARS + "áéíóúüñÁÉÍÓÚÜÑ¡¿—·°ºª♂♀▼▸★×"

    fun createSkin(): Skin {
        val skin = Skin()

        val fontRegular = generateFont("fonts/NotoSans-Regular.ttf", 15)
        val fontSmall = generateFont("fonts/NotoSans-Regular.ttf", 13)
        val fontTiny = generateFont("fonts/NotoSans-Medium.ttf", 11)
        val fontMedium = generateFont("fonts/NotoSans-Medium.ttf", 15)
        val fontSubtitle = generateFont("fonts/NotoSans-Bold.ttf", 18)
        val fontTitle = generateFont("fonts/NotoSans-Bold.ttf", 26)
        val fontOutlined = generateOutlinedFont("fonts/NotoSans-Bold.ttf", 16, 1.5f)
        val fontOutlinedSmall = generateOutlinedFont("fonts/NotoSans-Medium.ttf", 13, 1.3f)

        skin.add("default-font", fontRegular)
        skin.add("small-font", fontSmall)
        skin.add("tiny-font", fontTiny)
        skin.add("medium-font", fontMedium)
        skin.add("subtitle-font", fontSubtitle)
        skin.add("title-font", fontTitle)
        skin.add("outlined-font", fontOutlined)
        skin.add("outlined-small-font", fontOutlinedSmall)

        skin.add("panel", roundedPanel(panelGlass, borderSubtle, 12, 1), Drawable::class.java)
        skin.add("card", roundedPanel(panelElevated, borderSubtle, 10, 1), Drawable::class.java)
        skin.add("card-hover", roundedPanel(Color(0.14f, 0.18f, 0.25f, 0.94f), borderStrong, 10, 1), Drawable::class.java)
        skin.add("card-accent", roundedPanel(panelElevated, Color(0.06f, 0.72f, 0.50f, 0.65f), 10, 1), Drawable::class.java)
        skin.add("card-gold", roundedPanel(Color(0.16f, 0.14f, 0.08f, 0.92f), Color(0.98f, 0.80f, 0.08f, 0.75f), 10, 1), Drawable::class.java)
        skin.add("card-crimson", roundedPanel(Color(0.18f, 0.08f, 0.09f, 0.92f), Color(0.94f, 0.27f, 0.27f, 0.55f), 10, 1), Drawable::class.java)

        // PokeMMO Dual-Theme Drawables
        skin.add("slate-window", roundedPanel(slateWindow, Color(0.10f, 0.12f, 0.15f, 0.95f), 8, 1), Drawable::class.java)
        skin.add("slate-slot", roundedPanel(slateSlot, Color(1f, 1f, 1f, 0.10f), 6, 1), Drawable::class.java)
        skin.add("slate-slot-hover", roundedPanel(Color(0.24f, 0.28f, 0.33f, 0.98f), Color(0.42f, 0.62f, 0.85f, 0.85f), 6, 1), Drawable::class.java)
        skin.add("steel-header", roundedPanel(steelHeader, Color(0.12f, 0.15f, 0.19f, 0.95f), 6, 1), Drawable::class.java)
        skin.add("hud-pill", roundedPanel(hudDark, hudBorder, 14, 1), Drawable::class.java)
        skin.add("hud-slot", roundedPanel(Color(0.13f, 0.16f, 0.22f, 0.88f), Color(1f, 1f, 1f, 0.12f), 8, 1), Drawable::class.java)
        skin.add("hud-slot-hover", roundedPanel(Color(0.26f, 0.31f, 0.40f, 0.95f), Color(0.75f, 0.82f, 0.92f, 0.65f), 8, 1), Drawable::class.java)
        skin.add("popover-bg", roundedPanel(hudDark, Color(0.30f, 0.36f, 0.46f, 0.70f), 12, 1), Drawable::class.java)
        skin.add("paper-tooltip", roundedPanel(paperWhite, paperBorder, 6, 2), Drawable::class.java)
        skin.add("dark-tooltip", roundedPanel(Color(0.09f, 0.11f, 0.15f, 0.96f), Color(0.32f, 0.38f, 0.48f, 0.70f), 10, 1), Drawable::class.java)
        skin.add("comic-bubble", roundedPanel(Color(0.99f, 0.99f, 1f, 0.98f), Color(0.15f, 0.18f, 0.22f, 0.35f), 18, 2), Drawable::class.java)
        skin.add("dex-caught", roundedPanel(slateSlot, Color.valueOf("4ADE80"), 6, 2), Drawable::class.java)
        skin.add("dex-shiny", roundedPanel(Color(0.20f, 0.17f, 0.10f, 0.95f), gold, 6, 2), Drawable::class.java)
        skin.add("dex-seen", roundedPanel(slateSlot, Color(1f, 1f, 1f, 0.18f), 6, 1), Drawable::class.java)
        skin.add("tab-active", roundedPanel(steelHeader, Color(0.45f, 0.62f, 0.78f, 0.70f), 6, 1), Drawable::class.java)
        skin.add("tab-idle", roundedPanel(Color(0.15f, 0.17f, 0.20f, 0.92f), Color(0.10f, 0.12f, 0.15f, 0.95f), 6, 1), Drawable::class.java)
        skin.add("battle-btn", roundedPanel(Color(0.12f, 0.15f, 0.20f, 0.78f), Color(1f, 1f, 1f, 0.22f), 6, 1), Drawable::class.java)
        skin.add("battle-btn-hover", roundedPanel(Color(0.18f, 0.22f, 0.30f, 0.94f), amberFocus, 6, 2), Drawable::class.java)
        skin.add("keycap", roundedPanel(Color(0.22f, 0.26f, 0.34f, 0.95f), Color(1f, 1f, 1f, 0.16f), 5, 1), Drawable::class.java)

        skin.add("input-bg", roundedPanel(Color(0.04f, 0.06f, 0.09f, 0.95f), borderSubtle, 8, 1), Drawable::class.java)
        skin.add("input-focus", roundedPanel(Color(0.05f, 0.07f, 0.11f, 0.98f), Color(0.20f, 0.83f, 0.60f, 0.85f), 8, 1), Drawable::class.java)
        skin.add("cursor", solidDrawable(accentHover), Drawable::class.java)
        skin.add("selection", solidDrawable(Color(0.06f, 0.72f, 0.50f, 0.28f)), Drawable::class.java)
        skin.add("scroll-bg", solidDrawable(Color(0f, 0f, 0f, 0f)), Drawable::class.java)
        skin.add("scroll-knob", roundedPanel(Color(1f, 1f, 1f, 0.18f), Color(0f, 0f, 0f, 0f), 4, 0), Drawable::class.java)
        skin.add("divider", solidDrawable(borderSubtle), Drawable::class.java)
        skin.add("ghost-hover", roundedPanel(Color(1f, 1f, 1f, 0.09f), borderSubtle, 8, 1), Drawable::class.java)
        skin.add("ghost-down", roundedPanel(Color(1f, 1f, 1f, 0.15f), borderStrong, 8, 1), Drawable::class.java)
        skin.add("transparent", solidDrawable(Color(0f, 0f, 0f, 0f)), Drawable::class.java)

        skin.add("default", Label.LabelStyle(fontRegular, textPrimary))
        skin.add("secondary", Label.LabelStyle(fontRegular, textSecondary))
        skin.add("muted", Label.LabelStyle(fontSmall, textMuted))
        skin.add("small", Label.LabelStyle(fontSmall, textPrimary))
        skin.add("tiny", Label.LabelStyle(fontTiny, textSecondary))
        skin.add("medium", Label.LabelStyle(fontMedium, textPrimary))
        skin.add("subtitle", Label.LabelStyle(fontSubtitle, textPrimary))
        skin.add("title", Label.LabelStyle(fontTitle, textPrimary))
        skin.add("accent-title", Label.LabelStyle(fontTitle, accentHover))
        skin.add("error", Label.LabelStyle(fontSmall, Color.valueOf("FCA5A5")))
        skin.add("gold", Label.LabelStyle(fontTiny, gold))
        skin.add("paper", Label.LabelStyle(fontSmall, paperText))
        skin.add("paper-bold", Label.LabelStyle(fontMedium, paperText))
        skin.add("paper-muted", Label.LabelStyle(fontTiny, paperMuted))
        skin.add("comic", Label.LabelStyle(fontSubtitle, paperText))
        skin.add("outlined", Label.LabelStyle(fontOutlined, Color.WHITE))
        skin.add("outlined-small", Label.LabelStyle(fontOutlinedSmall, Color.WHITE))

        skin.add("default", textButtonStyle(fontMedium, Color(1f, 1f, 1f, 0.05f), Color(1f, 1f, 1f, 0.11f), Color(1f, 1f, 1f, 0.18f), borderSubtle, textPrimary))
        skin.add("ghost", textButtonStyle(fontMedium, Color(0f, 0f, 0f, 0f), Color(1f, 1f, 1f, 0.08f), Color(1f, 1f, 1f, 0.14f), Color(0f, 0f, 0f, 0f), textPrimary))
        skin.add("popover-row", TextButton.TextButtonStyle().apply {
            font = fontMedium
            fontColor = textPrimary
            overFontColor = paperText
            downFontColor = paperText
            up = skin.getDrawable("transparent")
            over = roundedPanel(amberFocus, amberFocus, 8, 0)
            down = roundedPanel(amber, amber, 8, 0)
        })
        skin.add("primary", textButtonStyle(fontMedium, accentDim, Color(0.06f, 0.72f, 0.50f, 0.30f), Color(0.06f, 0.72f, 0.50f, 0.42f), Color(0.20f, 0.83f, 0.60f, 0.70f), accentHover))
        skin.add("accent", textButtonStyle(fontMedium, Color(0.22f, 0.74f, 0.97f, 0.14f), Color(0.22f, 0.74f, 0.97f, 0.25f), Color(0.22f, 0.74f, 0.97f, 0.36f), Color(0.22f, 0.74f, 0.97f, 0.55f), blue))
        skin.add("warning", textButtonStyle(fontMedium, Color(0.96f, 0.62f, 0.04f, 0.14f), Color(0.96f, 0.62f, 0.04f, 0.26f), Color(0.96f, 0.62f, 0.04f, 0.38f), Color(0.96f, 0.62f, 0.04f, 0.65f), amber))
        skin.add("danger", textButtonStyle(fontMedium, Color(0.94f, 0.27f, 0.27f, 0.12f), Color(0.94f, 0.27f, 0.27f, 0.24f), Color(0.94f, 0.27f, 0.27f, 0.36f), Color(0.94f, 0.27f, 0.27f, 0.55f), Color.valueOf("FCA5A5")))
        skin.add("mega", textButtonStyle(fontMedium, Color(0.65f, 0.55f, 0.98f, 0.16f), Color(0.65f, 0.55f, 0.98f, 0.30f), Color(0.65f, 0.55f, 0.98f, 0.44f), Color(0.65f, 0.55f, 0.98f, 0.75f), violet))

        skin.add(
            "default",
            TextField.TextFieldStyle().apply {
                font = fontRegular
                fontColor = textPrimary
                messageFont = fontSmall
                messageFontColor = textMuted
                background = skin.getDrawable("input-bg")
                focusedBackground = skin.getDrawable("input-focus")
                cursor = skin.getDrawable("cursor")
                selection = skin.getDrawable("selection")
            },
        )
        skin.add(
            "default",
            ScrollPane.ScrollPaneStyle().apply {
                background = skin.getDrawable("scroll-bg")
                vScrollKnob = skin.getDrawable("scroll-knob")
                vScroll = skin.getDrawable("scroll-bg")
            },
        )
        skin.add("default", Window.WindowStyle(fontSubtitle, textPrimary, skin.getDrawable("panel")))
        skin.add("default", List.ListStyle(fontRegular, textPrimary, textMuted, skin.getDrawable("selection")))

        return skin
    }

    private fun generateFont(path: String, sizePx: Int): BitmapFont {
        val file = Gdx.files.internal(path)
        if (!file.exists()) {
            return BitmapFont().apply {
                region.texture.setFilter(Texture.TextureFilter.Linear, Texture.TextureFilter.Linear)
                data.setScale(sizePx / 15f)
            }
        }
        val gen = FreeTypeFontGenerator(file)
        val params = FreeTypeFontGenerator.FreeTypeFontParameter().apply {
            size = sizePx
            characters = SPANISH_CHARS
            magFilter = Texture.TextureFilter.Linear
            minFilter = Texture.TextureFilter.Linear
            hinting = FreeTypeFontGenerator.Hinting.AutoMedium
        }
        val font = gen.generateFont(params)
        gen.dispose()
        return font
    }

    private fun generateOutlinedFont(path: String, sizePx: Int, borderWidthPx: Float): BitmapFont {
        val file = Gdx.files.internal(path)
        if (!file.exists()) return generateFont(path, sizePx)
        val gen = FreeTypeFontGenerator(file)
        val params = FreeTypeFontGenerator.FreeTypeFontParameter().apply {
            size = sizePx
            characters = SPANISH_CHARS
            borderWidth = borderWidthPx
            borderColor = Color(0.05f, 0.07f, 0.10f, 0.95f)
            shadowOffsetX = 1
            shadowOffsetY = 1
            shadowColor = Color(0f, 0f, 0f, 0.55f)
            magFilter = Texture.TextureFilter.Linear
            minFilter = Texture.TextureFilter.Linear
            hinting = FreeTypeFontGenerator.Hinting.AutoMedium
        }
        val font = gen.generateFont(params)
        gen.dispose()
        return font
    }

    fun textButtonStyle(
        font: BitmapFont,
        upCol: Color,
        overCol: Color,
        downCol: Color,
        borderCol: Color,
        txtColor: Color,
    ): TextButton.TextButtonStyle = TextButton.TextButtonStyle().apply {
        this.font = font
        fontColor = txtColor
        overFontColor = Color.WHITE
        downFontColor = Color.WHITE
        disabledFontColor = Color(0.49f, 0.55f, 0.62f, 0.45f)
        up = roundedPanel(upCol, borderCol, 8, 1)
        over = roundedPanel(overCol, borderCol, 8, 1)
        down = roundedPanel(downCol, borderCol, 8, 1)
        disabled = roundedPanel(Color(1f, 1f, 1f, 0.02f), Color(1f, 1f, 1f, 0.05f), 8, 1)
    }

    fun transparentIconButton(skin: Skin, iconName: String, tint: Color = textSecondary): ImageButton {
        val tex = icon(iconName)
        val iconDrawable = if (tex != null) TextureRegionDrawable(tex).tint(tint) else skin.getDrawable("transparent")
        val hoverDrawable = if (tex != null) TextureRegionDrawable(tex).tint(Color.WHITE) else skin.getDrawable("transparent")
        val style = ImageButton.ImageButtonStyle().apply {
            up = skin.getDrawable("transparent")
            over = skin.getDrawable("ghost-hover")
            down = skin.getDrawable("ghost-down")
            imageUp = iconDrawable
            imageOver = hoverDrawable
            imageDown = hoverDrawable
        }
        return ImageButton(style)
    }

    fun icon(name: String): Texture? {
        iconCache[name]?.let { return it }
        val f = Gdx.files.internal("pack/ui/icons/$name.png")
        if (!f.exists()) return null
        val tex = Texture(f).apply { setFilter(Texture.TextureFilter.Linear, Texture.TextureFilter.Linear) }
        iconCache[name] = tex
        return tex
    }

    fun iconImage(name: String, tint: Color = textPrimary): Image? {
        val tex = icon(name) ?: return null
        return Image(tex).apply { color = tint }
    }

    fun typeBadgeTexture(typeEs: String): Texture? {
        val key = when (typeEs.lowercase(Locale.ROOT)) {
            "normal" -> "normal"
            "fuego" -> "fire"
            "agua" -> "water"
            "planta" -> "grass"
            "eléctrico", "electrico" -> "electric"
            "hielo" -> "ice"
            "lucha" -> "fighting"
            "veneno" -> "poison"
            "tierra" -> "ground"
            "volador" -> "flying"
            "psíquico", "psiquico" -> "psychic"
            "bicho" -> "bug"
            "roca" -> "rock"
            "fantasma" -> "ghost"
            "dragón", "dragon" -> "dragon"
            "siniestro" -> "dark"
            "acero" -> "steel"
            "hada" -> "fairy"
            else -> "normal"
        }
        typeIconCache[key]?.let { return it }
        val f = Gdx.files.internal("pack/ui/types/$key.png")
        if (!f.exists()) return null
        val tex = Texture(f).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        typeIconCache[key] = tex
        return tex
    }

    fun itemIcon(itemId: String): Texture? {
        val stem = itemId.removePrefix("ITEM_").lowercase(Locale.ROOT)
        itemIconCache[stem]?.let { return it }
        val f = Gdx.files.internal("pack/ui/items/$stem.png")
        if (!f.exists()) return null
        val tex = Texture(f).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        itemIconCache[stem] = tex
        return tex
    }

    /** Dibuja y cachea un rectángulo redondeado anti-aliased en NinePatch sin fugas de VRAM. */
    fun roundedPanel(fill: Color, border: Color, radius: Int, borderPx: Int): Drawable {
        val key = "${fill.toIntBits()}:${border.toIntBits()}:$radius:$borderPx"
        roundedPanelCache[key]?.let { return it }

        val r = radius.coerceAtLeast(2)
        val size = r * 2 + 6
        val pm = Pixmap(size, size, Pixmap.Format.RGBA8888)
        pm.blending = Pixmap.Blending.None
        pm.setColor(0f, 0f, 0f, 0f)
        pm.fill()

        fun distToRounded(px: Float, py: Float, inset: Float, rad: Float): Float {
            val halfW = size / 2f - inset - rad
            val dx = maxOf(kotlin.math.abs(px - size / 2f) - halfW, 0f)
            val dy = maxOf(kotlin.math.abs(py - size / 2f) - halfW, 0f)
            return kotlin.math.sqrt(dx * dx + dy * dy) - rad
        }

        val hasBorder = borderPx > 0 && border.a > 0f
        for (y in 0 until size) {
            for (x in 0 until size) {
                val px = x + 0.5f
                val py = y + 0.5f
                val dOuter = distToRounded(px, py, 0f, r.toFloat())
                if (dOuter > 0.7f) continue
                val outerAlpha = (0.7f - dOuter).coerceIn(0f, 1f)
                val outCol = if (hasBorder) {
                    val dInner = distToRounded(px, py, borderPx.toFloat(), (r - borderPx).coerceAtLeast(1).toFloat())
                    val t = (dInner + 0.5f).coerceIn(0f, 1f)
                    Color(
                        fill.r + (border.r - fill.r) * t,
                        fill.g + (border.g - fill.g) * t,
                        fill.b + (border.b - fill.b) * t,
                        (fill.a + (border.a - fill.a) * t) * outerAlpha,
                    )
                } else {
                    Color(fill.r, fill.g, fill.b, fill.a * outerAlpha)
                }
                pm.setColor(outCol)
                pm.drawPixel(x, y)
            }
        }
        val tex = Texture(pm)
        tex.setFilter(Texture.TextureFilter.Linear, Texture.TextureFilter.Linear)
        ownedTextures.add(tex)
        pm.dispose()
        val pad = r + 1
        val drawable = NinePatchDrawable(NinePatch(tex, pad, pad, pad, pad))
        roundedPanelCache[key] = drawable
        return drawable
    }

    /** Reutiliza un único pixel blanco 1×1 tintado (0 texturas GPU creadas por llamada). */
    fun solidDrawable(color: Color): Drawable {
        val tex = whitePixel ?: run {
            val pm = Pixmap(1, 1, Pixmap.Format.RGBA8888)
            pm.setColor(Color.WHITE)
            pm.fill()
            val created = Texture(pm)
            pm.dispose()
            whitePixel = created
            created
        }
        return TextureRegionDrawable(tex).tint(color)
    }

    fun pillDrawable(fill: Color, border: Color = Color(1f, 1f, 1f, 0.14f)): Drawable =
        roundedPanel(fill, border, 10, 1)

    fun hpColor(ratio: Float): Color = when {
        ratio > 0.5f -> accent
        ratio > 0.2f -> amber
        else -> crimson
    }

    /** Devuelve (etiqueta ES, color fondo) para chips de estado alterado, o null si no aplica. */
    fun statusBadge(status: String): Pair<String, Color>? = when (status.lowercase(Locale.ROOT)) {
        "par" -> "PAR" to Color.valueOf("CA8A04")
        "brn" -> "QUE" to Color.valueOf("DC2626")
        "psn" -> "ENV" to Color.valueOf("9333EA")
        "tox" -> "TOX" to Color.valueOf("7E22CE")
        "slp" -> "DOR" to Color.valueOf("475569")
        "frz" -> "CON" to Color.valueOf("0891B2")
        else -> null
    }

    fun typeColor(typeEs: String): Color = when (typeEs.lowercase(Locale.ROOT)) {
        "fuego" -> Color.valueOf("EA580C")
        "agua" -> Color.valueOf("2563EB")
        "planta" -> Color.valueOf("16A34A")
        "eléctrico", "electrico" -> Color.valueOf("CA8A04")
        "hielo" -> Color.valueOf("0891B2")
        "lucha" -> Color.valueOf("B91C1C")
        "veneno" -> Color.valueOf("9333EA")
        "tierra" -> Color.valueOf("A16207")
        "volador" -> Color.valueOf("6366F1")
        "psíquico", "psiquico" -> Color.valueOf("DB2777")
        "bicho" -> Color.valueOf("65A30D")
        "roca" -> Color.valueOf("78716C")
        "fantasma" -> Color.valueOf("5B21B6")
        "dragón", "dragon" -> Color.valueOf("4F46E5")
        "siniestro" -> Color.valueOf("334155")
        "acero" -> Color.valueOf("64748B")
        "hada" -> Color.valueOf("EC4899")
        else -> Color.valueOf("6B7280")
    }

    fun disposeOwnedTextures() {
        ownedTextures.forEach { it.dispose() }
        ownedTextures.clear()
        roundedPanelCache.clear()
        whitePixel?.dispose()
        whitePixel = null
        iconCache.values.forEach { it.dispose() }
        iconCache.clear()
        typeIconCache.values.forEach { it.dispose() }
        typeIconCache.clear()
        itemIconCache.values.forEach { it.dispose() }
        itemIconCache.clear()
    }
}
