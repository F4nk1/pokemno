package com.pokemno.client.feature.battle

import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.sin

internal data class EntryMotionTransform(
    val offsetX: Float = 0f,
    val offsetY: Float = 0f,
    val scaleX: Float = 1f,
    val scaleY: Float = 1f,
    val rotationDeg: Float = 0f,
)

/**
 * Species/type-authentic battle entry animations inspired by PBH src/pokemon_animation.c
 * (squash-stretch, double hop, fierce roar shake, swoop spin, spectral float, slam drop).
 */
internal object BattleAnimationProfile {
    enum class Style { HOP_DOUBLE, SQUASH_STRETCH, FIERCE_SHAKE, SWOOP_SPIN, FLOAT_PULSE, SLAM_DROP, ZIGZAG_DASH }

    fun styleFor(speciesId: Int, types: List<String>): Style {
        val t0 = types.firstOrNull()?.uppercase().orEmpty()
        return when {
            t0.contains("VOLADOR") || t0.contains("FLYING") || t0.contains("DRAG") -> Style.SWOOP_SPIN
            t0.contains("FANTASMA") || t0.contains("GHOST") || t0.contains("PSÍQUIC") || t0.contains("PSIQUIC") || t0.contains("PSYCHIC") || t0.contains("HADA") || t0.contains("FAIRY") -> Style.FLOAT_PULSE
            t0.contains("ROCA") || t0.contains("ROCK") || t0.contains("ACERO") || t0.contains("STEEL") || t0.contains("TIERRA") || t0.contains("GROUND") -> Style.SLAM_DROP
            t0.contains("ELÉCTRIC") || t0.contains("ELECTRIC") || t0.contains("BICHO") || t0.contains("BUG") -> Style.ZIGZAG_DASH
            t0.contains("FUEGO") || t0.contains("FIRE") || t0.contains("LUCHA") || t0.contains("FIGHTING") || t0.contains("SINIESTRO") || t0.contains("DARK") -> Style.FIERCE_SHAKE
            speciesId % 2 == 0 -> Style.HOP_DOUBLE
            else -> Style.SQUASH_STRETCH
        }
    }

    /** Evaluates entry transform for progress p in [0, 1]. Returns identity outside (0, 1). */
    fun evaluateEntry(style: Style, p: Float): EntryMotionTransform {
        if (p <= 0f || p >= 1f) return EntryMotionTransform()
        val decay = 1f - p
        return when (style) {
            Style.HOP_DOUBLE -> {
                val y = abs(sin(p * PI.toFloat() * 2f)) * 28f * (0.5f + 0.5f * decay)
                val stretch = 1f + sin(p * PI.toFloat() * 4f) * 0.10f * decay
                EntryMotionTransform(offsetY = y, scaleX = 2f - stretch, scaleY = stretch)
            }
            Style.SQUASH_STRETCH -> {
                val sy = 1f + sin(p * PI.toFloat() * 3f) * 0.18f * decay
                val sx = 1f - sin(p * PI.toFloat() * 3f) * 0.14f * decay
                EntryMotionTransform(scaleX = sx, scaleY = sy)
            }
            Style.FIERCE_SHAKE -> {
                val x = sin(p * PI.toFloat() * 10f) * 10f * decay
                val sy = 1f + sin(p * PI.toFloat() * 2f) * 0.12f * decay
                EntryMotionTransform(offsetX = x, scaleX = 1f + 0.08f * decay, scaleY = sy)
            }
            Style.SWOOP_SPIN -> {
                val y = sin(p * PI.toFloat()) * 34f
                val rot = sin(p * PI.toFloat() * 2f) * 18f * decay
                EntryMotionTransform(offsetY = y, rotationDeg = rot)
            }
            Style.FLOAT_PULSE -> {
                val y = sin(p * PI.toFloat() * 2f) * 18f
                val s = 1f + sin(p * PI.toFloat() * 3f) * 0.08f * decay
                EntryMotionTransform(offsetY = y, scaleX = s, scaleY = s)
            }
            Style.SLAM_DROP -> {
                val y = if (p < 0.45f) (1f - p / 0.45f) * 44f else 0f
                val squash = if (p in 0.45f..0.75f) sin(((p - 0.45f) / 0.30f) * PI.toFloat()) * 0.22f else 0f
                EntryMotionTransform(offsetY = y, scaleX = 1f + squash, scaleY = 1f - squash * 0.8f)
            }
            Style.ZIGZAG_DASH -> {
                val x = sin(p * PI.toFloat() * 4f) * 26f * decay
                val y = abs(sin(p * PI.toFloat() * 4f)) * 12f * decay
                EntryMotionTransform(offsetX = x, offsetY = y)
            }
        }
    }

    /** Maps a Pokémon move type to its authentic native PBH pixel-art battle FX sheet key. */
    /** Maps a Pokémon move type to its authentic native PBH pixel-art battle FX sheet key. */
    fun specialFxKeyForType(moveType: String): String {
        val up = moveType.uppercase()
        return when {
            up.contains("FIRE") || up.contains("FUEGO") -> "fire"
            up.contains("WATER") || up.contains("AGUA") -> "water_droplet"
            up.contains("GRASS") || up.contains("PLANTA") -> "leaf"
            up.contains("ICE") || up.contains("HIELO") -> "ice_chunk"
            up.contains("ELECTRIC") || up.contains("ELÉCTRIC") -> "lightning"
            up.contains("POISON") || up.contains("VENENO") -> "poison_bubble"
            up.contains("FLYING") || up.contains("VOLADOR") -> "whirlwind"
            up.contains("DRAGON") || up.contains("DRAGÓN") ||
                up.contains("PSYCHIC") || up.contains("PSÍQUIC") || up.contains("PSIQUIC") ||
                up.contains("GHOST") || up.contains("FANTASMA") ||
                up.contains("DARK") || up.contains("SINIESTRO") ||
                up.contains("FAIRY") || up.contains("HADA") -> "dragon_pulse_ring"
            else -> "colored_orbs"
        }
    }
}
