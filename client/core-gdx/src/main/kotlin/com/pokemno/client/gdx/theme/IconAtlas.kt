package com.pokemno.client.gdx.theme

import com.badlogic.gdx.Gdx
import com.badlogic.gdx.graphics.Color
import com.badlogic.gdx.graphics.Pixmap
import com.badlogic.gdx.graphics.Texture
import com.badlogic.gdx.graphics.g2d.TextureRegion
import com.badlogic.gdx.scenes.scene2d.utils.Drawable
import com.badlogic.gdx.scenes.scene2d.utils.TextureRegionDrawable
import com.badlogic.gdx.utils.Disposable

enum class UiIcon {
    CLOSE_X,
    CHECKMARK,
    CARET_RIGHT,
    CARET_LEFT,
    CARET_DOWN,
    CARET_UP,
    SORT_ARROWS,
    CHAT,
    LOCK,
    UNLOCK,
    GEAR,
    SOUND_ON,
    SOUND_OFF,
    MINIMIZE,
    SEARCH,
    BAG,
    POKEBALL,
    MEDICINE,
    BERRY,
    KEY_ITEM,
    LINK,
    PLUS,
    MINUS,
    INFO,
    LIST,
    SUN,
    COIN,
    PAW,
    HELD_ITEM,
    TRAINER_CARD,
    COMMUNITY,
    PVP,
    POKEDEX,
    EGG,
    GLOBE,
    MAIL,
    GIFT,
    MENU_HAMBURGER,
    REORDER_GRID,
    REORDER_STACK,
    LOGOUT,
    POWER,
    HELP,
    CUSTOMIZE,
    LEAF,
    GENDER_MALE,
    GENDER_FEMALE,
}

/**
 * Crisp pixel-art UI icon atlas (Nearest filtering, zero emojis, zero missing Unicode glyphs).
 * Also loads original 24x24 PBH pixel-art item icons from bundled resources at crisp Nearest scale.
 */
class IconAtlas : Disposable {

    private val uiTextures = mutableMapOf<UiIcon, Texture>()
    private val itemTextures = mutableMapOf<String, Texture>()
    private val itemDesatTextures = mutableMapOf<String, Texture>()
    private val itemLoadFailed = mutableSetOf<String>()
    private val pokemonTextures = mutableMapOf<String, Texture>()
    private val pokemonLoadFailed = mutableSetOf<String>()
    private val typeTextures = mutableMapOf<String, Texture>()
    private val typeLoadFailed = mutableSetOf<String>()
    private val statusTextures = mutableMapOf<String, Texture>()
    private val statusLoadFailed = mutableSetOf<String>()
    private val battleBackTextures = mutableMapOf<String, Texture>()
    private val battleBackFailed = mutableSetOf<String>()
    private val battleFrontTextures = mutableMapOf<String, Texture>()
    private val battleFrontFailed = mutableSetOf<String>()
    private val battleCatTextures = mutableMapOf<String, Texture>()
    private val battleCatFailed = mutableSetOf<String>()

    init {
        for (icon in UiIcon.entries) {
            uiTextures[icon] = bakeUiIcon(icon)
        }
    }

    fun drawable(icon: UiIcon, tint: Color = Color.WHITE): Drawable =
        TextureRegionDrawable(TextureRegion(uiTextures.getValue(icon))).tint(tint)

    fun itemDrawable(itemKey: String, tint: Color = Color.WHITE): Drawable? {
        val tex = itemTextures[itemKey] ?: loadItemTexture(itemKey) ?: return null
        val base = TextureRegionDrawable(TextureRegion(tex))
        return if (tint == Color.WHITE) base else base.tint(tint)
    }

    fun itemDrawableDesaturated(itemKey: String): Drawable? {
        val tex = itemDesatTextures[itemKey] ?: loadDesaturatedItemTexture(itemKey) ?: return null
        return TextureRegionDrawable(TextureRegion(tex))
    }

    fun pokemonDrawable(speciesKey: String, tint: Color = Color.WHITE): Drawable? {
        val tex = pokemonTextures[speciesKey] ?: loadPokemonTexture(speciesKey) ?: return null
        val base = TextureRegionDrawable(TextureRegion(tex))
        return if (tint == Color.WHITE) base else base.tint(tint)
    }

    fun typeDrawable(typeKey: String): Drawable? {
        val key = typeKey.lowercase()
        val tex = typeTextures[key] ?: loadCachedNearest("icons/types/$key.png", key, typeTextures, typeLoadFailed) ?: return null
        return TextureRegionDrawable(TextureRegion(tex))
    }

    fun statusDrawable(statusKey: String): Drawable? {
        val key = statusKey.lowercase()
        val tex = statusTextures[key] ?: loadCachedNearest("icons/status/$key.png", key, statusTextures, statusLoadFailed) ?: return null
        return TextureRegionDrawable(TextureRegion(tex))
    }

    fun battleBackDrawable(speciesKey: String): Drawable? {
        val key = speciesKey.lowercase()
        val tex = battleBackTextures[key] ?: loadCachedNearest("icons/battle/back/$key.png", key, battleBackTextures, battleBackFailed) ?: return null
        return TextureRegionDrawable(TextureRegion(tex))
    }

    fun battleFrontDrawable(speciesKey: String): Drawable? {
        val key = speciesKey.lowercase()
        val tex = battleFrontTextures[key] ?: loadCachedNearest("icons/battle/front/$key.png", key, battleFrontTextures, battleFrontFailed) ?: return null
        return TextureRegionDrawable(TextureRegion(tex))
    }

    fun battleCategoryDrawable(categoryKey: String): Drawable? {
        val key = categoryKey.lowercase()
        val tex = battleCatTextures[key] ?: loadCachedNearest("icons/battle/cat_$key.png", key, battleCatTextures, battleCatFailed) ?: return null
        return TextureRegionDrawable(TextureRegion(tex))
    }

    private fun loadCachedNearest(
        path: String,
        key: String,
        cache: MutableMap<String, Texture>,
        failed: MutableSet<String>,
    ): Texture? {
        if (key in failed) return null
        val handle = Gdx.files.internal(path).takeIf { it.exists() }
            ?: Gdx.files.classpath(path).takeIf { it.exists() }
        if (handle == null) {
            failed += key
            return null
        }
        val tex = Texture(handle).apply {
            setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
        }
        cache[key] = tex
        return tex
    }

    private fun loadPokemonTexture(speciesKey: String): Texture? {
        if (speciesKey in pokemonLoadFailed) return null
        val path = "icons/pokemon/$speciesKey.png"
        val handle = Gdx.files.internal(path).takeIf { it.exists() }
            ?: Gdx.files.classpath(path).takeIf { it.exists() }
        if (handle == null) {
            pokemonLoadFailed += speciesKey
            return null
        }
        val tex = Texture(handle).apply {
            setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
        }
        pokemonTextures[speciesKey] = tex
        return tex
    }

    private fun loadItemTexture(itemKey: String): Texture? {
        if (itemKey in itemLoadFailed) return null
        val path = "icons/items/$itemKey.png"
        val handle = Gdx.files.internal(path).takeIf { it.exists() }
            ?: Gdx.files.classpath(path).takeIf { it.exists() }
        if (handle == null) {
            itemLoadFailed += itemKey
            return null
        }
        val tex = Texture(handle).apply {
            setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
        }
        itemTextures[itemKey] = tex
        return tex
    }

    private fun loadDesaturatedItemTexture(itemKey: String): Texture? {
        if (itemKey in itemLoadFailed) return null
        val path = "icons/items/$itemKey.png"
        val handle = Gdx.files.internal(path).takeIf { it.exists() }
            ?: Gdx.files.classpath(path).takeIf { it.exists() }
        if (handle == null) {
            itemLoadFailed += itemKey
            return null
        }
        val src = Pixmap(handle)
        val dst = Pixmap(src.width, src.height, Pixmap.Format.RGBA8888)
        dst.blending = Pixmap.Blending.None
        val c = Color()
        for (y in 0 until src.height) {
            for (x in 0 until src.width) {
                Color.rgba8888ToColor(c, src.getPixel(x, y))
                if (c.a <= 0.01f) {
                    dst.setColor(0f, 0f, 0f, 0f)
                } else {
                    val luma = (0.299f * c.r + 0.587f * c.g + 0.114f * c.b) * 0.90f
                    dst.setColor(luma, luma, luma, c.a)
                }
                dst.drawPixel(x, y)
            }
        }
        src.dispose()
        val tex = Texture(dst).apply {
            setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
        }
        dst.dispose()
        itemDesatTextures[itemKey] = tex
        return tex
    }

    override fun dispose() {
        uiTextures.values.forEach { it.dispose() }
        uiTextures.clear()
        itemTextures.values.forEach { it.dispose() }
        itemTextures.clear()
        itemDesatTextures.values.forEach { it.dispose() }
        itemDesatTextures.clear()
        pokemonTextures.values.forEach { it.dispose() }
        pokemonTextures.clear()
        typeTextures.values.forEach { it.dispose() }
        typeTextures.clear()
        statusTextures.values.forEach { it.dispose() }
        statusTextures.clear()
        battleBackTextures.values.forEach { it.dispose() }
        battleBackTextures.clear()
        battleFrontTextures.values.forEach { it.dispose() }
        battleFrontTextures.clear()
        battleCatTextures.values.forEach { it.dispose() }
        battleCatTextures.clear()
    }

    companion object {
        private fun bakeUiIcon(icon: UiIcon): Texture {
            val pattern: List<String> = when (icon) {
                UiIcon.CLOSE_X -> listOf(
                    "............",
                    "..##....##..",
                    "..###..###..",
                    "...######...",
                    "....####....",
                    "....####....",
                    "...######...",
                    "..###..###..",
                    "..##....##..",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.CHECKMARK -> listOf(
                    "............",
                    "..........#.",
                    ".........##.",
                    "........###.",
                    ".#.....###..",
                    ".##...###...",
                    "..##.###....",
                    "...####.....",
                    "....##......",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.CARET_RIGHT -> listOf(
                    "............",
                    "...#........",
                    "...##.......",
                    "...###......",
                    "...####.....",
                    "...#####....",
                    "...####.....",
                    "...###......",
                    "...##.......",
                    "...#........",
                    "............",
                    "............",
                )
                UiIcon.CARET_LEFT -> listOf(
                    "............",
                    "........#...",
                    ".......##...",
                    "......###...",
                    ".....####...",
                    "....#####...",
                    ".....####...",
                    "......###...",
                    ".......##...",
                    "........#...",
                    "............",
                    "............",
                )
                UiIcon.CARET_DOWN -> listOf(
                    "............",
                    "............",
                    "............",
                    "..########..",
                    "...######...",
                    "....####....",
                    ".....##.....",
                    "............",
                    "............",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.CARET_UP -> listOf(
                    "............",
                    "............",
                    "............",
                    ".....##.....",
                    "....####....",
                    "...######...",
                    "..########..",
                    "............",
                    "............",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.SORT_ARROWS -> listOf(
                    "............",
                    ".....##.....",
                    "....####....",
                    "...######...",
                    "............",
                    "............",
                    "............",
                    "...######...",
                    "....####....",
                    ".....##.....",
                    "............",
                    "............",
                )
                UiIcon.CHAT -> listOf(
                    "............",
                    ".##########.",
                    "#..........#",
                    "#..######..#",
                    "#..........#",
                    "#..####....#",
                    "#..........#",
                    ".###.######.",
                    "..##........",
                    "..#.........",
                    "............",
                    "............",
                )
                UiIcon.LOCK -> listOf(
                    "............",
                    "....####....",
                    "...#....#...",
                    "...#....#...",
                    "..########..",
                    "..########..",
                    "..###..###..",
                    "..###..###..",
                    "..########..",
                    "..########..",
                    "............",
                    "............",
                )
                UiIcon.UNLOCK -> listOf(
                    "............",
                    "....####....",
                    "........#...",
                    "........#...",
                    "..########..",
                    "..########..",
                    "..###..###..",
                    "..###..###..",
                    "..########..",
                    "..########..",
                    "............",
                    "............",
                )
                UiIcon.GEAR -> listOf(
                    ".....##.....",
                    "..#..##..#..",
                    ".#########..",
                    "..##....##..",
                    "###......###",
                    "###..##..###",
                    "###..##..###",
                    "###......###",
                    "..##....##..",
                    ".#########..",
                    "..#..##..#..",
                    ".....##.....",
                )
                UiIcon.SOUND_ON -> listOf(
                    "............",
                    ".....#...#..",
                    "....##....#.",
                    "..####..#.#.",
                    "..####...##.",
                    "..####...##.",
                    "..####..#.#.",
                    "....##....#.",
                    ".....#...#..",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.SOUND_OFF -> listOf(
                    "............",
                    ".....#......",
                    "....##......",
                    "..####.#..#.",
                    "..####..##..",
                    "..####..##..",
                    "..####.#..#.",
                    "....##......",
                    ".....#......",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.MINIMIZE -> listOf(
                    "............",
                    "............",
                    ".....##.....",
                    ".....##.....",
                    ".....##.....",
                    "..########..",
                    "...######...",
                    "....####....",
                    ".....##.....",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.SEARCH -> listOf(
                    "............",
                    "...####.....",
                    "..#....#....",
                    ".#......#...",
                    ".#......#...",
                    "..#....#....",
                    "...#####....",
                    ".......##...",
                    "........##..",
                    ".........##.",
                    "............",
                    "............",
                )
                UiIcon.BAG -> listOf(
                    "............",
                    "....####....",
                    "...#....#...",
                    "..########..",
                    ".##########.",
                    ".####..####.",
                    ".##########.",
                    ".##########.",
                    ".##########.",
                    "..########..",
                    "............",
                    "............",
                )
                UiIcon.POKEBALL -> listOf(
                    "............",
                    "...######...",
                    "..########..",
                    ".##########.",
                    ".####..####.",
                    ".###.##.###.",
                    ".#...##...#.",
                    ".#........#.",
                    "..#......#..",
                    "...######...",
                    "............",
                    "............",
                )
                UiIcon.MEDICINE -> listOf(
                    "............",
                    "....####....",
                    "....####....",
                    "....####....",
                    ".##########.",
                    ".##########.",
                    ".##########.",
                    "....####....",
                    "....####....",
                    "....####....",
                    "............",
                    "............",
                )
                UiIcon.BERRY -> listOf(
                    ".....##.....",
                    "....####....",
                    "...#.##.#...",
                    "..########..",
                    ".##########.",
                    ".###.######.",
                    ".##########.",
                    "..########..",
                    "...######...",
                    "....####....",
                    "............",
                    "............",
                )
                UiIcon.KEY_ITEM -> listOf(
                    "............",
                    "..####......",
                    ".#....#.....",
                    ".#....#####.",
                    "..####...#.#",
                    ".........#.#",
                    "............",
                    "............",
                    "............",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.LINK -> listOf(
                    "............",
                    "............",
                    "..###..###..",
                    ".#...##...#.",
                    ".#.######.#.",
                    ".#...##...#.",
                    "..###..###..",
                    "............",
                    "............",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.PLUS -> listOf(
                    "............",
                    ".....##.....",
                    ".....##.....",
                    ".....##.....",
                    "..########..",
                    "..########..",
                    ".....##.....",
                    ".....##.....",
                    ".....##.....",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.MINUS -> listOf(
                    "............",
                    "............",
                    "............",
                    "............",
                    "..########..",
                    "..########..",
                    "............",
                    "............",
                    "............",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.INFO -> listOf(
                    "............",
                    ".....##.....",
                    ".....##.....",
                    "............",
                    "....###.....",
                    ".....##.....",
                    ".....##.....",
                    ".....##.....",
                    "....####....",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.LIST -> listOf(
                    "............",
                    ".##..######.",
                    "............",
                    ".##..######.",
                    "............",
                    ".##..######.",
                    "............",
                    ".##..######.",
                    "............",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.SUN -> listOf(
                    ".....##.....",
                    "..#......#..",
                    "....####....",
                    "...######...",
                    ".#.######.#.",
                    ".#.######.#.",
                    "...######...",
                    "....####....",
                    "..#......#..",
                    ".....##.....",
                    "............",
                    "............",
                )
                UiIcon.COIN -> listOf(
                    "............",
                    "...######...",
                    "..##....##..",
                    ".##..##..##.",
                    ".##.#..#.##.",
                    ".##.#..#.##.",
                    ".##..##..##.",
                    "..##....##..",
                    "...######...",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.PAW -> listOf(
                    "............",
                    "..##....##..",
                    "..##....##..",
                    "....#..#....",
                    ".#..####..#.",
                    ".#.######.#.",
                    "...######...",
                    "..########..",
                    "...######...",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.HELD_ITEM -> listOf(
                    "............",
                    "............",
                    "...######...",
                    "...#....#...",
                    "...######...",
                    "...######...",
                    "...######...",
                    "...#....#...",
                    "...######...",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.TRAINER_CARD -> listOf(
                    "............",
                    ".##########.",
                    "#..........#",
                    "#.##..####.#",
                    "#.##.......#",
                    "#.##..###..#",
                    "#....#####.#",
                    "#..........#",
                    ".##########.",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.COMMUNITY -> listOf(
                    "............",
                    "..##....##..",
                    ".####..####.",
                    "..##....##..",
                    "............",
                    ".####..####.",
                    "#####..#####",
                    "#####..#####",
                    "............",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.PVP -> listOf(
                    "............",
                    "..#..##..#..",
                    ".###.##.###.",
                    "..#.#..#.#..",
                    ".....##.....",
                    ".###.##.###.",
                    "###..##..###",
                    "###..#...###",
                    "............",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.POKEDEX -> listOf(
                    "............",
                    "..########..",
                    "..#......#..",
                    "..#.####.#..",
                    "..#.#..#.#..",
                    "..#.####.#..",
                    "..#......#..",
                    "..#.####.#..",
                    "..#......#..",
                    "..########..",
                    "............",
                    "............",
                )
                UiIcon.EGG -> listOf(
                    "............",
                    "....####....",
                    "...#....#...",
                    "..#..##..#..",
                    "..#......#..",
                    ".#..####..#.",
                    ".#.#....#.#.",
                    ".#........#.",
                    "..#......#..",
                    "...######...",
                    "............",
                    "............",
                )
                UiIcon.GLOBE -> listOf(
                    "............",
                    "...######...",
                    "..#..##..#..",
                    ".#.#.##.#.#.",
                    ".##########.",
                    ".#.#.##.#.#.",
                    ".##########.",
                    ".#.#.##.#.#.",
                    "..#..##..#..",
                    "...######...",
                    "............",
                    "............",
                )
                UiIcon.MAIL -> listOf(
                    "............",
                    "............",
                    ".##########.",
                    "##........##",
                    "#.##....##.#",
                    "#...####...#",
                    "#..........#",
                    "#..........#",
                    ".##########.",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.GIFT -> listOf(
                    "............",
                    "..###..###..",
                    "...######...",
                    ".##########.",
                    ".####..####.",
                    "..###..###..",
                    "..###..###..",
                    "..###..###..",
                    "..########..",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.MENU_HAMBURGER -> listOf(
                    "............",
                    "............",
                    ".##########.",
                    ".##########.",
                    "............",
                    ".##########.",
                    ".##########.",
                    "............",
                    ".##########.",
                    ".##########.",
                    "............",
                    "............",
                )
                UiIcon.REORDER_GRID -> listOf(
                    "............",
                    "...##..##...",
                    "...##..##...",
                    "............",
                    "...##..##...",
                    "...##..##...",
                    "............",
                    "...##..##...",
                    "...##..##...",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.REORDER_STACK -> listOf(
                    "............",
                    "...######...",
                    "............",
                    "...######...",
                    "............",
                    "...######...",
                    "............",
                    "...######...",
                    "............",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.LOGOUT -> listOf(
                    "............",
                    ".#####......",
                    ".#...#..#...",
                    ".#.......#..",
                    ".#..######..",
                    ".#..######..",
                    ".#.......#..",
                    ".#...#..#...",
                    ".#####......",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.POWER -> listOf(
                    "............",
                    ".....##.....",
                    "..#..##..#..",
                    ".#...##...#.",
                    ".#...##...#.",
                    ".#........#.",
                    ".#........#.",
                    "..#......#..",
                    "...######...",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.HELP -> listOf(
                    "............",
                    "...######...",
                    "..#......#..",
                    "..#....##...",
                    ".....###....",
                    ".....##.....",
                    "............",
                    ".....##.....",
                    "............",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.CUSTOMIZE -> listOf(
                    "............",
                    ".###....###.",
                    "####.##.####",
                    "############",
                    "..########..",
                    "..########..",
                    "..########..",
                    "..########..",
                    "..########..",
                    "............",
                    "............",
                    "............",
                )
                UiIcon.LEAF -> listOf(
                    "............",
                    ".......####.",
                    ".....######.",
                    "....#######.",
                    "...####.###.",
                    "..####..##..",
                    "..###.##....",
                    ".######.....",
                    "..####......",
                    ".##.........",
                    "............",
                    "............",
                )
                UiIcon.GENDER_MALE -> listOf(
                    "............",
                    "......#####.",
                    "........###.",
                    ".......##.#.",
                    "..####.##...",
                    ".##..###....",
                    ".#....#.....",
                    ".#....#.....",
                    ".##..##.....",
                    "..####......",
                    "............",
                    "............",
                )
                UiIcon.GENDER_FEMALE -> listOf(
                    "............",
                    "....####....",
                    "...##..##...",
                    "...#....#...",
                    "...#....#...",
                    "...##..##...",
                    "....####....",
                    ".....##.....",
                    "...######...",
                    ".....##.....",
                    ".....##.....",
                    "............",
                )
            }

            val h = pattern.size
            val w = pattern.first().length
            val pm = Pixmap(w, h, Pixmap.Format.RGBA8888)
            pm.blending = Pixmap.Blending.None
            pm.setColor(0f, 0f, 0f, 0f)
            pm.fill()
            pm.setColor(Color.WHITE)
            for (y in 0 until h) {
                val row = pattern[y]
                for (x in 0 until w) {
                    if (row[x] == '#') {
                        pm.drawPixel(x, y)
                    }
                }
            }
            return Texture(pm).apply {
                setFilter(Texture.TextureFilter.Nearest, Texture.TextureFilter.Nearest)
            }.also { pm.dispose() }
        }
    }
}
