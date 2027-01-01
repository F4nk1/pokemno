package com.pokemno.client.overlay

import com.pokemno.client.focus.FocusScope
import com.pokemno.client.input.InputAction

/**
 * A stackable interactive layer (world gameplay, HUD, menu screen, modal popup, toast).
 */
class OverlayNode(
    val id: String,
    val layer: OverlayLayer,
    val focusScope: FocusScope? = null,
    /** When true, no input event can leak to layers beneath this node. */
    val capturesInput: Boolean = layer != OverlayLayer.SYSTEM_TOAST,
    /** When true, CANCEL (Esc / B / Android Back) pops this node cleanly. */
    val closeOnCancel: Boolean = layer == OverlayLayer.MODAL || layer == OverlayLayer.SCREEN,
    /** Custom action handler invoked before default FocusNavigator traversal; return true if consumed. */
    val onAction: (InputAction) -> Boolean = { false },
    /** Optional lifecycle callback when popped via CANCEL or explicit close. */
    val onClosed: () -> Unit = {},
)
