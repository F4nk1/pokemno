package com.pokemno.client.feature.world

const val MAUVILLE_GYM_MAP_ID = "MAP_MAUVILLE_CITY_GYM"
const val SOOTOPOLIS_GYM_1F_MAP_ID = "MAP_SOOTOPOLIS_CITY_GYM_1F"

private const val MAUVILLE_BARRIER_PREFIX = "mauville_barrier:"
private const val MAUVILLE_SWITCH_PREFIX = "mauville_switch:"
private const val ICE_CRACKED_PREFIX = "ice_cracked:"
private const val ICE_STAIRS_PREFIX = "ice_stairs:"

/** Lightweight parsed representation of ephemeral gym puzzle overlays synced via hiddenFlags. */
data class GymPuzzleOverlay(
    val mauvilleActiveBarriers: Set<Pair<Int, Int>> = emptySet(),
    val mauvilleSwitches: Map<Pair<Int, Int>, Boolean> = emptyMap(),
    val sootopolisCrackedIce: Set<Pair<Int, Int>> = emptySet(),
    val sootopolisUnlockedStairs: Set<Int> = emptySet(),
) {
    val isEmpty: Boolean
        get() = mauvilleActiveBarriers.isEmpty() &&
            mauvilleSwitches.isEmpty() &&
            sootopolisCrackedIce.isEmpty() &&
            sootopolisUnlockedStairs.isEmpty()
}

private fun parseTilePair(raw: String): Pair<Int, Int>? {
    val comma = raw.indexOf(',')
    if (comma <= 0 || comma != raw.lastIndexOf(',')) return null
    val x = raw.substring(0, comma).toIntOrNull() ?: return null
    val y = raw.substring(comma + 1).toIntOrNull() ?: return null
    if (x < 0 || y < 0) return null
    return x to y
}

/** Pure parser for Mauville Gym electric barriers/switches and Sootopolis 1F cracked ice/stairs. */
fun parseGymPuzzleOverlay(mapId: String, hiddenFlags: Set<String>): GymPuzzleOverlay {
    if (hiddenFlags.isEmpty()) return GymPuzzleOverlay()
    return when (mapId) {
        MAUVILLE_GYM_MAP_ID -> {
            val barriers = LinkedHashSet<Pair<Int, Int>>()
            val switches = LinkedHashMap<Pair<Int, Int>, Boolean>()
            for (flag in hiddenFlags) {
                when {
                    flag.startsWith(MAUVILLE_BARRIER_PREFIX) -> {
                        parseTilePair(flag.removePrefix(MAUVILLE_BARRIER_PREFIX))?.let { barriers.add(it) }
                    }
                    flag.startsWith(MAUVILLE_SWITCH_PREFIX) -> {
                        val rest = flag.removePrefix(MAUVILLE_SWITCH_PREFIX)
                        val colon = rest.indexOf(':')
                        if (colon <= 0 || colon != rest.lastIndexOf(':')) continue
                        val pair = parseTilePair(rest.substring(0, colon)) ?: continue
                        val pressed = when (rest.substring(colon + 1)) {
                            "1" -> true
                            "0" -> false
                            else -> continue
                        }
                        switches[pair] = pressed
                    }
                }
            }
            GymPuzzleOverlay(
                mauvilleActiveBarriers = barriers,
                mauvilleSwitches = switches,
            )
        }

        SOOTOPOLIS_GYM_1F_MAP_ID -> {
            val cracked = LinkedHashSet<Pair<Int, Int>>()
            val stairs = LinkedHashSet<Int>()
            for (flag in hiddenFlags) {
                when {
                    flag.startsWith(ICE_CRACKED_PREFIX) -> {
                        parseTilePair(flag.removePrefix(ICE_CRACKED_PREFIX))?.let { cracked.add(it) }
                    }
                    flag.startsWith(ICE_STAIRS_PREFIX) -> {
                        val idx = flag.removePrefix(ICE_STAIRS_PREFIX).toIntOrNull() ?: continue
                        if (idx in 0..2) stairs.add(idx)
                    }
                }
            }
            GymPuzzleOverlay(
                sootopolisCrackedIce = cracked,
                sootopolisUnlockedStairs = stairs,
            )
        }

        else -> GymPuzzleOverlay()
    }
}
