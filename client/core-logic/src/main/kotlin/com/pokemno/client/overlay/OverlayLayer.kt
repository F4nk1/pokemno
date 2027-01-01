package com.pokemno.client.overlay

/**
 * Strict 5-layer UI hierarchy preventing input leaks and z-order conflicts.
 * Higher priority layers always sit visually and interactively above lower layers.
 */
enum class OverlayLayer(val priority: Int) {
    WORLD(1),
    HUD(2),
    SCREEN(3),
    MODAL(4),
    SYSTEM_TOAST(5),
}
