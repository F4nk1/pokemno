package com.pokemno.client.i18n

/**
 * Immutable key -> UTF-8 string table loaded from data/i18n/<lang>/.
 * Mirrors backend/internal/gamedata/text.StringTable.
 */
class TextCatalog(
    entries: Map<String, String>,
) {
    private val map: Map<String, String> = entries.toMap()

    val size: Int
        get() = map.size

    operator fun get(key: String): String? = map[key]

    fun getOrDefault(key: String, fallback: String = key): String = map[key] ?: fallback

    fun containsKey(key: String): Boolean = key in map

    fun keys(): Set<String> = map.keys

    companion object {
        val EMPTY = TextCatalog(emptyMap())
    }
}
