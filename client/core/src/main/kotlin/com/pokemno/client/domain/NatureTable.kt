package com.pokemno.client.domain

import com.badlogic.gdx.Gdx
import org.json.JSONArray
import java.util.Locale

data class NatureInfo(
    val displayName: String,
    val statUp: String,
    val statDown: String,
)

/**
 * Pure domain nature modifier lookup loaded from `pack/natures_es.json`.
 */
object NatureTable {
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
            ?: NatureInfo(
                natureIdOrName.removePrefix("NATURE_").lowercase().replaceFirstChar { it.uppercase() },
                "",
                "",
            )
    }
}
