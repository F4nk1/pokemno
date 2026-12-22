package com.pokemno.client.domain

import com.badlogic.gdx.Gdx
import org.json.JSONObject
import java.util.Locale

enum class EffectivenessTier {
    STATUS,
    IMMUNE,
    NOT_VERY_EFFECTIVE,
    NEUTRAL,
    SUPER_EFFECTIVE,
    ULTRA_EFFECTIVE,
}

/**
 * Pure domain type-effectiveness chart loaded from `pack/types_es.json`
 * (mirrored from vendor/Pokeemerald-Base-Hispana) — zero UI or OpenGL dependencies.
 */
object TypeChart {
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

    fun tierFor(category: String, moveType: String, defenderTypes: List<String>): EffectivenessTier {
        if (category.equals("status", ignoreCase = true)) return EffectivenessTier.STATUS
        val mult = effectiveness(moveType, defenderTypes)
        return when {
            mult == 0f -> EffectivenessTier.IMMUNE
            mult < 1f -> EffectivenessTier.NOT_VERY_EFFECTIVE
            mult >= 4f -> EffectivenessTier.ULTRA_EFFECTIVE
            mult >= 2f -> EffectivenessTier.SUPER_EFFECTIVE
            else -> EffectivenessTier.NEUTRAL
        }
    }
}
