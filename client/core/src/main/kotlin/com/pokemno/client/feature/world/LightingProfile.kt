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

    fun isOutdoors(mapType: String): Boolean =
        mapType == "MAP_TYPE_TOWN" || mapType == "MAP_TYPE_CITY" || mapType == "MAP_TYPE_ROUTE" || mapType == "MAP_TYPE_OCEAN_ROUTE"

    fun isDarkCave(mapId: String): Boolean = DARK_CAVE_MARKERS.any { mapId.contains(it) }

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
