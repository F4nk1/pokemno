package com.pokemno.client.ui

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.BitmapFont
import com.badlogic.gdx.graphics.g2d.NinePatch
import com.badlogic.gdx.graphics.g2d.TextureRegion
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
    private fun hex(rgb: String, alpha: Float = 1f): Color = Color.valueOf(rgb).also { it.a = alpha }

    // Two-color palette: matte slate charcoal + sober steel-teal accent. Green/amber/red are reserved for HP, status and danger.
    val bgDeep: Color = hex("161A1E")
    val panelGlass: Color = hex("1B2024", 0.94f)
    val panelSolid: Color = hex("232B30")
    val panelElevated: Color = hex("2B3238", 0.96f)
    val borderSubtle: Color = hex("4A5258", 0.70f)
    val borderStrong: Color = hex("68737C", 0.90f)

    val accent: Color = hex("478787")
    val accentHover: Color = hex("7FCECE")
    val accentDim: Color = hex("285767", 0.95f)
    val blue: Color = hex("478787")
    val amber: Color = hex("D49B38")
    val crimson: Color = hex("C94A4A")
    val violet: Color = Color.valueOf("A78BFA")
    val gold: Color = hex("DFC25A")

    val textPrimary: Color = hex("FDFDFD")
    val textSecondary: Color = hex("C8D1D8")
    val textMuted: Color = hex("8D99A4")
    val iconIdle: Color = Color.valueOf("C8D1D8")
    val iconActive: Color = Color.valueOf("FDFDFD")

    // PokeMMO-inspired dual visual language: cool matte slate chrome + crisp white paper tooltips + warm amber hover
    val slateWindow: Color = hex("3A3F42", 0.98f)
    val slateSlot: Color = hex("232B30", 0.96f)
    val steelHeader: Color = hex("285767", 0.98f)
    val hudDark: Color = hex("1B2024", 0.94f)
    val hudBorder: Color = hex("4E555B", 0.85f)
    val amberFocus: Color = hex("478787")
    val paperWhite: Color = Color(0.973f, 0.980f, 0.988f, 0.98f)    // #F8FAFC
    val paperBorder: Color = hex("285767")
    val paperText: Color = Color.valueOf("1E242B")
    val paperMuted: Color = Color.valueOf("52606D")

    private val ownedTextures = mutableListOf<Texture>()
    private val roundedPanelCache = HashMap<String, Drawable>()
    private var whitePixel: Texture? = null
    private val iconCache = HashMap<String, Texture>()
    private val typeIconCache = HashMap<String, Texture>()
    private val itemIconCache = HashMap<String, Texture>()
    private val badgeIconCache = HashMap<Int, TextureRegion>()
    private var hoennMapTexture: Texture? = null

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

        // Cozy pixel-art typography for Battle UI headers, HUD cards, and command decks (with NotoSans fallback).
        val pxRegular = generatePixelFont("fonts/PixelifySans-Regular.ttf", 15, "fonts/NotoSans-Regular.ttf")
        val pxSmall = generatePixelFont("fonts/PixelifySans-Regular.ttf", 13, "fonts/NotoSans-Regular.ttf")
        val pxTiny = generatePixelFont("fonts/PixelifySans-Regular.ttf", 11, "fonts/NotoSans-Medium.ttf")
        val pxBold = generatePixelFont("fonts/PixelifySans-Bold.ttf", 16, "fonts/NotoSans-Bold.ttf")
        val pxTitle = generatePixelFont("fonts/PixelifySans-Bold.ttf", 22, "fonts/NotoSans-Bold.ttf")
        val pxOutlined = generateOutlinedFont("fonts/PixelifySans-Bold.ttf", 16, 1.5f, nearest = true, fallbackPath = "fonts/NotoSans-Bold.ttf")
        val pxOutlinedSmall = generateOutlinedFont("fonts/PixelifySans-Bold.ttf", 13, 1.2f, nearest = true, fallbackPath = "fonts/NotoSans-Medium.ttf")
        val pxOutlinedTiny = generateOutlinedFont("fonts/PixelifySans-Bold.ttf", 12, 1.1f, nearest = true, fallbackPath = "fonts/NotoSans-Medium.ttf")
        val pxHoloHeader = generateOutlinedFont("fonts/PixelifySans-Bold.ttf", 17, 2.0f, nearest = true, fallbackPath = "fonts/NotoSans-Bold.ttf", outlineCol = Color.valueOf("1E2A78"))
        val pxHoloLog = generateOutlinedFont("fonts/PixelifySans-Regular.ttf", 12, 1.0f, nearest = true, fallbackPath = "fonts/NotoSans-Regular.ttf", outlineCol = Color.valueOf("1E293B"))

        skin.add("default-font", fontRegular)
        skin.add("small-font", fontSmall)
        skin.add("tiny-font", fontTiny)
        skin.add("medium-font", fontMedium)
        skin.add("subtitle-font", fontSubtitle)
        skin.add("title-font", fontTitle)
        skin.add("outlined-font", fontOutlined)
        skin.add("outlined-small-font", fontOutlinedSmall)
        skin.add("pixel-regular-font", pxRegular)
        skin.add("pixel-small-font", pxSmall)
        skin.add("pixel-tiny-font", pxTiny)
        skin.add("pixel-bold-font", pxBold)
        skin.add("pixel-title-font", pxTitle)
        skin.add("pixel-outlined-font", pxOutlined)
        skin.add("pixel-outlined-small-font", pxOutlinedSmall)
        skin.add("pixel-outlined-tiny-font", pxOutlinedTiny)
        skin.add("pixel-holo-header-font", pxHoloHeader)
        skin.add("pixel-holo-log-font", pxHoloLog)

        skin.add("panel", roundedPanel(panelGlass, borderSubtle, 6, 1), Drawable::class.java)
        skin.add("card", roundedPanel(panelElevated, borderSubtle, 6, 1), Drawable::class.java)
        skin.add("card-hover", roundedPanel(hex("2F3A42", 0.96f), borderStrong, 6, 1), Drawable::class.java)
        skin.add("card-accent", roundedPanel(panelElevated, hex("478787", 0.85f), 6, 1), Drawable::class.java)
        skin.add("card-gold", roundedPanel(hex("3A3426", 0.94f), hex("8A723A", 0.85f), 6, 1), Drawable::class.java)
        skin.add("card-crimson", roundedPanel(hex("3D2426", 0.94f), hex("8F4448", 0.85f), 6, 1), Drawable::class.java)

        // PokeMMO Dual-Theme Drawables
        skin.add("slate-window", roundedPanel(slateWindow, hex("161A1E", 0.95f), 6, 1), Drawable::class.java)
        skin.add("slate-slot", roundedPanel(slateSlot, hex("4A5258", 0.60f), 4, 1), Drawable::class.java)
        skin.add("slate-slot-hover", roundedPanel(hex("2F3A42"), hex("478787"), 4, 1), Drawable::class.java)
        skin.add("steel-header", roundedPanel(steelHeader, hex("161A1E", 0.95f), 4, 1), Drawable::class.java)
        skin.add("hud-pill", roundedPanel(hudDark, hudBorder, 6, 1), Drawable::class.java)
        skin.add("hud-slot", roundedPanel(hex("232B30", 0.90f), hex("4A5258", 0.60f), 5, 1), Drawable::class.java)
        skin.add("hud-slot-hover", roundedPanel(hex("2F3A42"), hex("478787"), 5, 1), Drawable::class.java)
        skin.add("popover-bg", roundedPanel(hudDark, hex("4E555B", 0.85f), 6, 1), Drawable::class.java)
        skin.add("paper-tooltip", roundedPanel(paperWhite, paperBorder, 6, 2), Drawable::class.java)
        skin.add("dark-tooltip", roundedPanel(hex("1B2024", 0.96f), hex("4E555B", 0.85f), 6, 1), Drawable::class.java)
        skin.add("comic-bubble", roundedPanel(Color(0.99f, 0.99f, 1f, 0.98f), Color(0.15f, 0.18f, 0.22f, 0.35f), 18, 2), Drawable::class.java)
        skin.add("dex-caught", roundedPanel(slateSlot, hex("478787", 0.85f), 5, 1), Drawable::class.java)
        skin.add("dex-shiny", roundedPanel(hex("3A3426", 0.95f), gold, 5, 1), Drawable::class.java)
        skin.add("dex-seen", roundedPanel(slateSlot, hex("68737C", 0.65f), 5, 1), Drawable::class.java)
        skin.add("tab-active", roundedPanel(steelHeader, accent, 4, 1), Drawable::class.java)
        skin.add("tab-idle", roundedPanel(hex("232B30", 0.92f), hex("4A5258", 0.70f), 4, 1), Drawable::class.java)
        skin.add("battle-btn", roundedPanel(hex("232B30", 0.92f), hex("4A5258"), 6, 1), Drawable::class.java)
        skin.add("battle-btn-hover", roundedPanel(hex("285767", 0.96f), hex("7FCECE"), 6, 1), Drawable::class.java)
        skin.add("keycap", roundedPanel(hex("2B3238", 0.95f), hex("4E555B", 0.85f), 4, 1), Drawable::class.java)

        skin.add("input-bg", roundedPanel(hex("161A1E", 0.95f), borderSubtle, 6, 1), Drawable::class.java)
        skin.add("input-focus", roundedPanel(hex("161A1E", 0.98f), hex("478787"), 6, 1), Drawable::class.java)
        skin.add("cursor", solidDrawable(hex("7FCECE")), Drawable::class.java)
        skin.add("selection", solidDrawable(hex("285767", 0.55f)), Drawable::class.java)
        skin.add("scroll-bg", solidDrawable(Color(0f, 0f, 0f, 0f)), Drawable::class.java)
        skin.add("scroll-knob", roundedPanel(Color(1f, 1f, 1f, 0.18f), Color(0f, 0f, 0f, 0f), 4, 0), Drawable::class.java)
        skin.add("divider", solidDrawable(borderSubtle), Drawable::class.java)
        skin.add("ghost-hover", roundedPanel(Color(1f, 1f, 1f, 0.09f), borderSubtle, 5, 1), Drawable::class.java)
        skin.add("ghost-down", roundedPanel(Color(1f, 1f, 1f, 0.15f), borderStrong, 5, 1), Drawable::class.java)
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
        skin.add("pixel-title", Label.LabelStyle(pxTitle, textPrimary))
        skin.add("pixel-medium", Label.LabelStyle(pxBold, textPrimary))
        skin.add("pixel-small", Label.LabelStyle(pxRegular, textPrimary))
        skin.add("pixel-tiny", Label.LabelStyle(pxTiny, textSecondary))
        skin.add("pixel-outlined", Label.LabelStyle(pxOutlined, Color.WHITE))
        skin.add("pixel-outlined-small", Label.LabelStyle(pxOutlinedSmall, Color.WHITE))
        skin.add("pixel-outlined-tiny", Label.LabelStyle(pxOutlinedTiny, Color.WHITE))
        skin.add("pixel-holo-header", Label.LabelStyle(pxHoloHeader, Color.WHITE))
        skin.add("pixel-holo-log", Label.LabelStyle(pxHoloLog, Color.WHITE))
        skin.add("pixel-dark", Label.LabelStyle(pxBold, Color.valueOf("1F2421")))
        skin.add("pixel-dark-small", Label.LabelStyle(pxSmall, Color.valueOf("3A403D")))
        skin.add("pixel-dark-tiny", Label.LabelStyle(pxTiny, Color.valueOf("4A524E")))

        skin.add("default", textButtonStyle(fontMedium, hex("2B3238"), hex("353E46"), hex("1F252A"), hex("4E555B"), textPrimary))
        skin.add("ghost", textButtonStyle(fontMedium, Color(0f, 0f, 0f, 0f), Color(1f, 1f, 1f, 0.08f), Color(1f, 1f, 1f, 0.14f), Color(0f, 0f, 0f, 0f), textPrimary))
        skin.add("popover-row", TextButton.TextButtonStyle().apply {
            font = fontMedium
            fontColor = textPrimary
            overFontColor = textPrimary
            downFontColor = textPrimary
            up = skin.getDrawable("transparent")
            over = roundedPanel(hex("285767"), hex("285767"), 4, 0)
            down = roundedPanel(hex("478787"), hex("478787"), 4, 0)
        })
        skin.add("primary", textButtonStyle(fontMedium, hex("285767"), hex("356F82"), hex("1F4552"), hex("478787"), textPrimary))
        skin.add("accent", textButtonStyle(fontMedium, hex("285767"), hex("356F82"), hex("1F4552"), hex("478787"), textPrimary))
        skin.add("warning", textButtonStyle(fontMedium, hex("3A3426"), hex("4D4430"), hex("2E2A1F"), hex("8A723A"), hex("E8D29B")))
        skin.add("danger", textButtonStyle(fontMedium, hex("3D2426"), hex("522D30"), hex("2F1C1E"), hex("8F4448"), hex("F2C6C6")))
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

    private fun generatePixelFont(path: String, sizePx: Int, fallbackPath: String): BitmapFont {
        val file = Gdx.files.internal(path)
        if (!file.exists()) return generateFont(fallbackPath, sizePx)
        return try {
            val gen = FreeTypeFontGenerator(file)
            val params = FreeTypeFontGenerator.FreeTypeFontParameter().apply {
                size = sizePx
                characters = SPANISH_CHARS
                magFilter = Texture.TextureFilter.Nearest
                minFilter = Texture.TextureFilter.Nearest
                hinting = FreeTypeFontGenerator.Hinting.Full
            }
            val font = gen.generateFont(params)
            gen.dispose()
            font
        } catch (_: Exception) {
            generateFont(fallbackPath, sizePx)
        }
    }

    private fun generateOutlinedFont(
        path: String,
        sizePx: Int,
        borderWidthPx: Float,
        nearest: Boolean = false,
        fallbackPath: String? = null,
        outlineCol: Color = Color(0.08f, 0.08f, 0.10f, 0.96f),
    ): BitmapFont {
        val file = Gdx.files.internal(path)
        if (!file.exists()) return generateFont(fallbackPath ?: path, sizePx)
        return try {
            val gen = FreeTypeFontGenerator(file)
            val filter = if (nearest) Texture.TextureFilter.Nearest else Texture.TextureFilter.Linear
            val params = FreeTypeFontGenerator.FreeTypeFontParameter().apply {
                size = sizePx
                characters = SPANISH_CHARS
                borderWidth = borderWidthPx
                borderColor = outlineCol
                shadowOffsetX = 1
                shadowOffsetY = 1
                shadowColor = Color(0f, 0f, 0f, 0.45f)
                magFilter = filter
                minFilter = filter
                hinting = if (nearest) FreeTypeFontGenerator.Hinting.Full else FreeTypeFontGenerator.Hinting.AutoMedium
            }
            val font = gen.generateFont(params)
            gen.dispose()
            font
        } catch (_: Exception) {
            generateFont(fallbackPath ?: path, sizePx)
        }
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
        up = roundedPanel(upCol, borderCol, 5, 1)
        over = roundedPanel(overCol, borderCol, 5, 1)
        down = roundedPanel(downCol, borderCol, 5, 1)
        disabled = roundedPanel(Color(1f, 1f, 1f, 0.02f), Color(1f, 1f, 1f, 0.05f), 5, 1)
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

    fun badgeIcon(badgeIndex: Int): TextureRegion? {
        if (badgeIndex !in 1..8) return null
        badgeIconCache[badgeIndex]?.let { return it }
        val f = Gdx.files.internal("pack/ui/badges/badge_$badgeIndex.png")
        if (!f.exists()) return null
        val tex = Texture(f).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        val reg = TextureRegion(tex)
        badgeIconCache[badgeIndex] = reg
        return reg
    }

    fun hoennRegionMap(): Texture? {
        hoennMapTexture?.let { return it }
        val f = Gdx.files.internal("pack/ui/region_map/hoenn.png")
        if (!f.exists()) return null
        val tex = Texture(f).apply { setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest) }
        hoennMapTexture = tex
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

    /** Returns (primaryHex, lightHex, darkHex) for pixel-styled SVG attack button templating. */
    fun typePalette(typeEs: String): Triple<String, String, String> = when (typeEs.lowercase(Locale.ROOT)) {
        "fuego" -> Triple("#EA580C", "#FDBA74", "#7C2D12")
        "agua" -> Triple("#2563EB", "#93C5FD", "#1E3A8A")
        "planta" -> Triple("#16A34A", "#86EFAC", "#14532D")
        "eléctrico", "electrico" -> Triple("#CA8A04", "#FDE047", "#713F12")
        "hielo" -> Triple("#0891B2", "#A5F3FC", "#164E63")
        "lucha" -> Triple("#B91C1C", "#FCA5A5", "#7F1D1D")
        "veneno" -> Triple("#9333EA", "#D8B4FE", "#581C87")
        "tierra" -> Triple("#A16207", "#FDE68A", "#713F12")
        "volador" -> Triple("#6366F1", "#C7D2FE", "#312E81")
        "psíquico", "psiquico" -> Triple("#DB2777", "#FBCFE8", "#831843")
        "bicho" -> Triple("#65A30D", "#D9F99D", "#365314")
        "roca" -> Triple("#78716C", "#D6D3D1", "#44403C")
        "fantasma" -> Triple("#5B21B6", "#DDD6FE", "#2E1065")
        "dragón", "dragon" -> Triple("#4F46E5", "#C7D2FE", "#1E1B4B")
        "siniestro" -> Triple("#334155", "#94A3B8", "#0F172A")
        "acero" -> Triple("#64748B", "#E2E8F0", "#334155")
        "hada" -> Triple("#EC4899", "#FBCFE8", "#831843")
        else -> Triple("#6B7280", "#E5E7EB", "#374151")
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
        badgeIconCache.values.forEach { it.texture.dispose() }
        badgeIconCache.clear()
        hoennMapTexture?.dispose()
        hoennMapTexture = null
    }
}
