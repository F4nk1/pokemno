package com.pokemno.client.overlay

import com.pokemno.client.focus.FocusNavigator

/**
 * Manages the active stack of OverlayNodes sorted by OverlayLayer priority.
 * Automatically suspends underlying focus when a modal/screen is pushed and restores exact
 * previous focus when popped.
 */
class OverlayStack(
    private val navigator: FocusNavigator = FocusNavigator(),
    private val onStackChanged: () -> Unit = {},
) {
    private val nodes = mutableListOf<OverlayNode>()

    val size: Int
        get() = nodes.size

    fun allNodes(): List<OverlayNode> = nodes.toList()

    /** Returns the highest-priority node that captures input (ignoring non-blocking toasts). */
    fun activeInputOwner(): OverlayNode? =
        nodes.lastOrNull { it.capturesInput }

    fun push(node: OverlayNode) {
        require(nodes.none { it.id == node.id }) { "OverlayNode '${node.id}' is already on the stack" }

        val previousOwner = activeInputOwner()
        // Insert at the end of nodes with priority <= node.layer.priority to keep layer ordering strict.
        val insertIndex = nodes.indexOfLast { it.layer.priority <= node.layer.priority } + 1
        nodes.add(insertIndex, node)

        val newOwner = activeInputOwner()
        if (previousOwner != null && previousOwner.id != newOwner?.id) {
            previousOwner.focusScope?.let { navigator.suspendScope(it) }
        }
        if (newOwner != null && newOwner.id == node.id) {
            node.focusScope?.let { navigator.enterScope(it) }
        }
        onStackChanged()
    }

    fun pop(nodeId: String? = null): OverlayNode? {
        val targetIndex = if (nodeId == null) {
            nodes.lastIndex
        } else {
            nodes.indexOfFirst { it.id == nodeId }
        }
        if (targetIndex < 0) return null

        val previousOwner = activeInputOwner()
        val removed = nodes.removeAt(targetIndex)
        removed.focusScope?.let { navigator.suspendScope(it) }
        removed.onClosed()

        val nextOwner = activeInputOwner()
        if (nextOwner != null && nextOwner.id != previousOwner?.id) {
            nextOwner.focusScope?.let { navigator.enterScope(it) }
        }
        onStackChanged()
        return removed
    }

    fun replaceTopInLayer(node: OverlayNode) {
        val existingTop = nodes.lastOrNull { it.layer == node.layer }
        if (existingTop != null) {
            pop(existingTop.id)
        }
        push(node)
    }

    fun contains(nodeId: String): Boolean = nodes.any { it.id == nodeId }

    fun clear() {
        while (nodes.isNotEmpty()) {
            pop()
        }
    }
}
