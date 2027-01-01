package com.pokemno.client.platform

/**
 * Pixel insets reported by the host OS for camera cutouts / notches, system bars,
 * and the on-screen virtual keyboard (IME).
 */
data class SafeAreaInsets(
    val topPx: Int = 0,
    val bottomPx: Int = 0,
    val leftPx: Int = 0,
    val rightPx: Int = 0,
    val imeBottomPx: Int = 0,
) {
    init {
        require(topPx >= 0) { "topPx must be >= 0, got $topPx" }
        require(bottomPx >= 0) { "bottomPx must be >= 0, got $bottomPx" }
        require(leftPx >= 0) { "leftPx must be >= 0, got $leftPx" }
        require(rightPx >= 0) { "rightPx must be >= 0, got $rightPx" }
        require(imeBottomPx >= 0) { "imeBottomPx must be >= 0, got $imeBottomPx" }
    }

    val effectiveBottomPx: Int
        get() = maxOf(bottomPx, imeBottomPx)

    val isImeVisible: Boolean
        get() = imeBottomPx > 0

    companion object {
        val ZERO = SafeAreaInsets()
    }
}
