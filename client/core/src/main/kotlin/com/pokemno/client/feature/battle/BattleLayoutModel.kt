package com.pokemno.client.feature.battle

import pokemno.v1.Pokemno

enum class BattleFormat { SINGLES, DOUBLES, TRIPLES }

data class BattleViewportRect(
    val x: Float,
    val y: Float,
    val width: Float,
    val height: Float,
) {
    companion object {
        fun forMode(framed: Boolean): BattleViewportRect =
            if (framed) BattleViewportRect(44f, 144f, 1192f, 552f)
            else BattleViewportRect(0f, 144f, 1280f, 576f)
    }
}

data class CombatantSlot(
    val side: String, // "player" | "opponent"
    val index: Int,
    val mon: Pokemno.PokemonView,
    val normX: Float,
    val normY: Float,
    val baseSize: Float,
)

data class SpritePlacement(
    val x: Float,
    val y: Float,
    val size: Float,
    val centerX: Float,
    val centerY: Float,
    val shadowY: Float,
    val shadowRadiusX: Float,
    val shadowRadiusY: Float,
)

/**
 * Pure-JVM battle platform anchor & multi-slot layout calculator.
 * Maps normalized coordinates on PBH's 256x112 battle background ovals to live Stage coordinates
 * and applies user calibration transforms so BOTH sprite rendering AND attack/capture FX stay aligned.
 */
object BattleLayoutModel {
    private data class SlotAnchor(val normX: Float, val normY: Float, val baseSize: Float)

    // Calibrated against PBH 256x112 tall_grass / building / cave / pond_water oval platforms:
    // Player oval sits bottom-left (~0.245, ~0.03); Opponent oval sits mid-right (~0.685, ~0.355).
    private val playerAnchors = mapOf(
        BattleFormat.SINGLES to listOf(SlotAnchor(0.245f, 0.03f, 215f)),
        BattleFormat.DOUBLES to listOf(
            SlotAnchor(0.175f, 0.04f, 185f),
            SlotAnchor(0.325f, 0.09f, 175f),
        ),
        BattleFormat.TRIPLES to listOf(
            SlotAnchor(0.125f, 0.03f, 160f),
            SlotAnchor(0.255f, 0.08f, 155f),
            SlotAnchor(0.385f, 0.03f, 160f),
        ),
    )

    private val opponentAnchors = mapOf(
        BattleFormat.SINGLES to listOf(SlotAnchor(0.685f, 0.355f, 190f)),
        BattleFormat.DOUBLES to listOf(
            SlotAnchor(0.585f, 0.365f, 165f),
            SlotAnchor(0.755f, 0.325f, 170f),
        ),
        BattleFormat.TRIPLES to listOf(
            SlotAnchor(0.535f, 0.345f, 145f),
            SlotAnchor(0.680f, 0.390f, 150f),
            SlotAnchor(0.820f, 0.335f, 145f),
        ),
    )

    fun buildSlots(
        format: BattleFormat,
        side: String,
        mons: List<Pokemno.PokemonView>,
    ): List<CombatantSlot> {
        val anchors = (if (side == "player") playerAnchors else opponentAnchors)[format] ?: return emptyList()
        return mons.take(anchors.size).mapIndexed { idx, mon ->
            val a = anchors[idx]
            CombatantSlot(side = side, index = idx, mon = mon, normX = a.normX, normY = a.normY, baseSize = a.baseSize)
        }
    }

    fun computePlacement(
        viewport: BattleViewportRect,
        side: String,
        index: Int = 0,
        format: BattleFormat = BattleFormat.SINGLES,
        transform: UiElementTransform = UiElementTransform(),
    ): SpritePlacement {
        val list = (if (side == "player") playerAnchors else opponentAnchors)[format]
            ?: listOf(SlotAnchor(0.5f, 0.25f, 180f))
        val anchor = list[index.coerceIn(0, list.lastIndex)]
        val scale = transform.scale.coerceIn(0.75f, 1.35f)
        val size = anchor.baseSize * scale
        val anchorFootX = viewport.x + viewport.width * anchor.normX + transform.offsetX
        val anchorFootY = viewport.y + viewport.height * anchor.normY + transform.offsetY
        val spriteX = anchorFootX - size / 2f
        val spriteY = anchorFootY
        val centerX = anchorFootX
        val centerY = anchorFootY + size * 0.48f
        val shadowY = anchorFootY + size * 0.06f
        return SpritePlacement(
            x = spriteX,
            y = spriteY,
            size = size,
            centerX = centerX,
            centerY = centerY,
            shadowY = shadowY,
            shadowRadiusX = size * 0.34f,
            shadowRadiusY = size * 0.075f,
        )
    }

    fun computeSinglesPair(
        framed: Boolean,
        config: BattleUiConfig,
    ): Pair<SpritePlacement, SpritePlacement> {
        val vp = BattleViewportRect.forMode(framed)
        val player = computePlacement(vp, "player", 0, BattleFormat.SINGLES, config.transformFor(BattleUiConfig.KEY_PLAYER_SPRITE))
        val opponent = computePlacement(vp, "opponent", 0, BattleFormat.SINGLES, config.transformFor(BattleUiConfig.KEY_OPPONENT_SPRITE))
        return player to opponent
    }
}
