package com.pokemno.client.focus

/**
 * Directional traversal strategy attached to a FocusScope.
 */
sealed interface FocusPolicy {
    /** Vertical list (Bag, Shop, Options, Dialogue choices). */
    data class LinearVertical(val wrap: Boolean = true) : FocusPolicy

    /** Horizontal strip (Tabs, Action buttons row). */
    data class LinearHorizontal(val wrap: Boolean = true) : FocusPolicy

    /** Fixed-column 2D grid (2x2 Battle commands, 6x5 PC Box, Party grid). */
    data class Grid2D(
        val columns: Int,
        val wrapHorizontal: Boolean = true,
        val wrapVertical: Boolean = true,
    ) : FocusPolicy {
        init {
            require(columns > 0) { "Grid2D columns must be > 0, got $columns" }
        }
    }

    /** Geometric nearest-neighbor fallback weighted along the primary movement axis (gdx-controllerutils style). */
    data object SpatialFallback : FocusPolicy
}
