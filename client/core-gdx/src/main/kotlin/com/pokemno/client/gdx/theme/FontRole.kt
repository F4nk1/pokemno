package com.pokemno.client.gdx.theme

/**
 * Compact desktop-MMO typographic scale extracted from the reference screenshots in Pictures/.
 * Minimum 12px for crisp legibility on small metadata, badges, and disabled labels.
 */
enum class FontRole(val basePixelSize: Int) {
    TITLE(14),
    UI_BODY(13),
    DIALOGUE(15),
    CHAT(12),
    STATS_MONO(12),
    CAPTION(12),
}
