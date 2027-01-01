package com.pokemno.client.focus

import com.pokemno.client.input.InputAction
import kotlin.math.abs

/**
 * Single focus navigation engine shared by every screen, list, grid, and modal popup.
 * Handles 1D, 2D, and spatial navigation, disabled-item skipping, scroll-to-focus notification,
 * and conflict-free mouse-hover <-> keyboard synchronization.
 */
class FocusNavigator {

    /**
     * Activates a scope, ensuring a valid item is focused immediately.
     * Returns the newly focused item ID (or null if scope has no enabled items).
     */
    fun enterScope(scope: FocusScope): String? {
        val target = scope.resolveInitialTarget()
        return focusItem(scope, target, notifyScroll = true)
    }

    /**
     * Suspends a scope when a popup/sub-menu opens above it, preserving `lastFocusedId`
     * while visually unfocusing the current item so two scopes never look focused at once.
     */
    fun suspendScope(scope: FocusScope) {
        val current = scope.currentFocused()
        if (current != null) {
            scope.lastFocusedId = current.focusId
            current.onFocusChanged(false)
        }
        scope.focusedId = null
    }

    /**
     * Synchronizes focus when the user hovers or taps an item with mouse/touch,
     * guaranteeing there is never a stale keyboard highlight competing with the pointer.
     */
    fun focusByPointer(scope: FocusScope, targetId: String): Boolean {
        val target = scope.findById(targetId) ?: return false
        if (!target.isFocusableEnabled || !target.isFocusableVisible) return false
        focusItem(scope, target, notifyScroll = false)
        return true
    }

    /**
     * Moves focus within `scope` according to its FocusPolicy.
     * Returns true if focus actually changed to another element.
     */
    fun move(scope: FocusScope, direction: InputAction): Boolean {
        require(direction.isDirectional) { "FocusNavigator.move requires a directional action, got $direction" }

        val current = scope.currentFocused()
        if (current == null || !current.isFocusableEnabled || !current.isFocusableVisible) {
            return enterScope(scope) != null
        }

        val next: Focusable? = when (val policy = scope.policy) {
            is FocusPolicy.LinearVertical -> when (direction) {
                InputAction.NAV_UP -> moveLinear(scope, current, -1, policy.wrap)
                InputAction.NAV_DOWN -> moveLinear(scope, current, +1, policy.wrap)
                else -> null
            }
            is FocusPolicy.LinearHorizontal -> when (direction) {
                InputAction.NAV_LEFT -> moveLinear(scope, current, -1, policy.wrap)
                InputAction.NAV_RIGHT -> moveLinear(scope, current, +1, policy.wrap)
                else -> null
            }
            is FocusPolicy.Grid2D -> moveGrid(scope, current, direction, policy)
            is FocusPolicy.SpatialFallback -> moveSpatial(scope, current, direction)
        }

        if (next == null || next.focusId == current.focusId) {
            return false
        }
        focusItem(scope, next, notifyScroll = true)
        return true
    }

    /** Activates the currently focused element in `scope`. Returns true if an item was activated. */
    fun activateCurrent(scope: FocusScope): Boolean {
        val current = scope.currentFocused() ?: return false
        if (!current.isFocusableEnabled || !current.isFocusableVisible) return false
        current.onActivate()
        return true
    }

    private fun focusItem(scope: FocusScope, target: Focusable?, notifyScroll: Boolean): String? {
        val previous = scope.currentFocused()
        if (previous != null && previous.focusId != target?.focusId) {
            previous.onFocusChanged(false)
        }
        if (target == null) {
            scope.focusedId = null
            return null
        }
        scope.focusedId = target.focusId
        scope.lastFocusedId = target.focusId
        target.onFocusChanged(true)
        if (notifyScroll) {
            scope.onEnsureVisible(target.focusId)
        }
        return target.focusId
    }

    private fun moveLinear(scope: FocusScope, current: Focusable, delta: Int, wrap: Boolean): Focusable? {
        val enabled = scope.enabledItems()
        if (enabled.size <= 1) return null
        val idx = enabled.indexOfFirst { it.focusId == current.focusId }
        if (idx == -1) return enabled.first()

        val rawNext = idx + delta
        val targetIdx = when {
            rawNext in enabled.indices -> rawNext
            wrap -> (rawNext + enabled.size) % enabled.size
            else -> return null
        }
        return enabled[targetIdx]
    }

    private fun moveGrid(
        scope: FocusScope,
        current: Focusable,
        direction: InputAction,
        policy: FocusPolicy.Grid2D,
    ): Focusable? {
        val items = scope.items
        if (items.isEmpty()) return null
        val idx = items.indexOfFirst { it.focusId == current.focusId }
        if (idx == -1) return scope.enabledItems().firstOrNull()

        val cols = policy.columns
        val rows = (items.size + cols - 1) / cols
        var row = idx / cols
        var col = idx % cols

        val maxSteps = when (direction) {
            InputAction.NAV_LEFT, InputAction.NAV_RIGHT -> cols
            InputAction.NAV_UP, InputAction.NAV_DOWN -> rows
            else -> 0
        }

        for (step in 1..maxSteps) {
            when (direction) {
                InputAction.NAV_LEFT -> {
                    col -= 1
                    if (col < 0) {
                        if (!policy.wrapHorizontal) return null
                        col = cols - 1
                    }
                }
                InputAction.NAV_RIGHT -> {
                    col += 1
                    if (col >= cols) {
                        if (!policy.wrapHorizontal) return null
                        col = 0
                    }
                }
                InputAction.NAV_UP -> {
                    row -= 1
                    if (row < 0) {
                        if (!policy.wrapVertical) return null
                        row = rows - 1
                    }
                }
                InputAction.NAV_DOWN -> {
                    row += 1
                    if (row >= rows) {
                        if (!policy.wrapVertical) return null
                        row = 0
                    }
                }
                else -> return null
            }

            val candidateIdx = row * cols + col
            if (candidateIdx in items.indices) {
                val candidate = items[candidateIdx]
                if (candidate.focusId != current.focusId && candidate.isFocusableEnabled && candidate.isFocusableVisible) {
                    return candidate
                }
            }
        }
        return null
    }

    private fun moveSpatial(scope: FocusScope, current: Focusable, direction: InputAction): Focusable? {
        val origin = current.focusBounds
        var best: Focusable? = null
        var bestScore = Float.POSITIVE_INFINITY

        for (candidate in scope.enabledItems()) {
            if (candidate.focusId == current.focusId) continue
            val b = candidate.focusBounds
            val dx = b.centerX - origin.centerX
            val dy = b.centerY - origin.centerY

            val primary: Float
            val secondary: Float
            when (direction) {
                InputAction.NAV_RIGHT -> {
                    if (dx <= 0.5f) continue
                    primary = dx
                    secondary = abs(dy)
                }
                InputAction.NAV_LEFT -> {
                    if (dx >= -0.5f) continue
                    primary = -dx
                    secondary = abs(dy)
                }
                InputAction.NAV_DOWN -> {
                    if (dy <= 0.5f) continue
                    primary = dy
                    secondary = abs(dx)
                }
                InputAction.NAV_UP -> {
                    if (dy >= -0.5f) continue
                    primary = -dy
                    secondary = abs(dx)
                }
                else -> continue
            }

            // Penalize off-axis drift so navigation stays aligned to rows/columns naturally.
            val score = primary + secondary * 2.5f
            if (score < bestScore) {
                bestScore = score
                best = candidate
            }
        }
        return best
    }
}
