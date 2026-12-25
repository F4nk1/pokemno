package com.pokemno.client.feature.world

import com.badlogic.gdx.graphics.Color
import kotlin.math.exp

/** Ambient light profiles per PBH map type, mirroring pokeemerald's IsMapTypeOutdoors split. */
object LightingProfile {
    private val DAWN = Color(0.95f, 0.78f, 0.68f, 1f)
    private val DAY = Color(1f, 1f, 1f, 1f)
    private val DUSK = Color(0.92f, 0.60f, 0.42f, 1f)
    private val NIGHT = Color(0.24f, 0.30f, 0.50f, 1f)
    private val INDOOR_WARM = Color(1f, 0.98f, 0.95f, 1f)
    private val CAVE = Color(0.55f, 0.60f, 0.70f, 1f)
    private val CAVE_DARK = Color(0.22f, 0.25f, 0.34f, 1f)
    private val UNDERWATER = Color(0.48f, 0.78f, 0.88f, 1f)

    /** Cave maps that need Flash in vanilla; they get the darker ambient. */
    private val DARK_CAVE_MARKERS = listOf("GRANITE_CAVE_B", "SEAFLOOR_CAVERN", "SHOAL_CAVE", "CAVE_OF_ORIGIN", "VICTORY_ROAD_B", "ABANDONED_SHIP_ROOMS_B1F", "ABANDONED_SHIP_CORRIDORS_B1F")

    const val DEWFORD_GYM_MAP_ID = "MAP_DEWFORD_TOWN_GYM"
    const val DEWFORD_LIGHT_FLAG_PREFIX = "dewford_light:"
    const val DEWFORD_MAX_LIGHT_LEVEL = 7

    fun isOutdoors(mapType: String): Boolean =
        mapType == "MAP_TYPE_TOWN" || mapType == "MAP_TYPE_CITY" || mapType == "MAP_TYPE_ROUTE" || mapType == "MAP_TYPE_OCEAN_ROUTE"

    fun isDarkCave(mapId: String): Boolean = DARK_CAVE_MARKERS.any { mapId.contains(it) }

    fun isDewfordGym(mapId: String): Boolean = mapId == DEWFORD_GYM_MAP_ID

    /** Extracts the progressive Dewford Gym visibility level (0..7) synced via hiddenFlags. */
    fun dewfordLightLevel(hiddenFlags: Collection<String>): Int {
        var best = 0
        for (flag in hiddenFlags) {
            if (flag.startsWith(DEWFORD_LIGHT_FLAG_PREFIX)) {
                val parsed = flag.removePrefix(DEWFORD_LIGHT_FLAG_PREFIX).toIntOrNull() ?: continue
                if (parsed > best) best = parsed
            }
        }
        return best.coerceIn(0, DEWFORD_MAX_LIGHT_LEVEL)
    }

    /** Ambient darkness in Dewford Gym: very dark at 0 defeated trainers, full indoor light at level 7 (Brawly defeated). */
    fun dewfordAmbientColor(lightLevel: Int): Color {
        val lvl = lightLevel.coerceIn(0, DEWFORD_MAX_LIGHT_LEVEL)
        if (lvl >= DEWFORD_MAX_LIGHT_LEVEL) return Color(INDOOR_WARM)
        val t = lvl / 6f
        return Color(
            0.07f + t * 0.38f,
            0.08f + t * 0.38f,
            0.13f + t * 0.39f,
            1f,
        )
    }

    /** Radial light cone radius (in tiles) centered on the player inside Dewford Gym. */
    fun dewfordLightRadiusTiles(lightLevel: Int): Float {
        val lvl = lightLevel.coerceIn(0, DEWFORD_MAX_LIGHT_LEVEL)
        return 2.6f + lvl * 1.15f
    }

    private fun phaseColor(dayPhase: String): Color = when (dayPhase) {
        "dawn" -> DAWN
        "dusk" -> DUSK
        "night" -> NIGHT
        else -> DAY
    }

    private fun nextPhaseColor(dayPhase: String): Color = when (dayPhase) {
        "dawn" -> DAY
        "day" -> DUSK
        "dusk" -> NIGHT
        "night" -> DAWN
        else -> DAY
    }

    /**
     * Target ambient color for the map and phase. [timeOfDayProgress] is the progress through the current
     * phase in 0..1 (use 0 when unknown); the last 30% blends towards the next phase.
     */
    fun resolveAmbientColor(mapType: String, dayPhase: String, timeOfDayProgress: Float, darkCave: Boolean = false): Color = when {
        isOutdoors(mapType) -> {
            val from = phaseColor(dayPhase)
            val blend = ((timeOfDayProgress - 0.7f) / 0.3f).coerceIn(0f, 1f)
            Color(from).lerp(nextPhaseColor(dayPhase), blend)
        }
        mapType == "MAP_TYPE_UNDERGROUND" -> Color(if (darkCave) CAVE_DARK else CAVE)
        mapType == "MAP_TYPE_UNDERWATER" -> Color(UNDERWATER)
        // INDOOR, SECRET_BASE and unknown types: fixed warm light, never night-tinted.
        else -> Color(INDOOR_WARM)
    }

    /** Frame-rate independent exponential smoothing of [current] towards [target]. */
    fun smooth(current: Color, target: Color, delta: Float, speed: Float = 3.5f) {
        val t = 1f - exp(-speed * delta.coerceAtLeast(0f))
        current.lerp(target, t)
    }
}
