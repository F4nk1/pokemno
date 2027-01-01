package com.pokemno.client.input

/**
 * Short-lived input buffer (e.g. 120 ms) so directional steps or confirmations pressed
 * moments before a tile step or animation completes feel instantaneous instead of dropped.
 */
class InputBuffer(
    private val defaultTtlSeconds: Float = 0.12f,
) {
    private data class BufferedEntry(
        val action: InputAction,
        var remainingSeconds: Float,
    )

    private val queue = ArrayDeque<BufferedEntry>()

    fun enqueue(action: InputAction, ttlSeconds: Float = defaultTtlSeconds) {
        require(ttlSeconds > 0f) { "ttlSeconds must be > 0" }
        // Keep queue small and avoid flooding identical actions.
        if (queue.lastOrNull()?.action == action) {
            queue.last().remainingSeconds = ttlSeconds
            return
        }
        queue.addLast(BufferedEntry(action, ttlSeconds))
    }

    fun update(deltaSeconds: Float) {
        if (deltaSeconds <= 0f || queue.isEmpty()) return
        val iter = queue.iterator()
        while (iter.hasNext()) {
            val entry = iter.next()
            entry.remainingSeconds -= deltaSeconds
            if (entry.remainingSeconds <= 0f) {
                iter.remove()
            }
        }
    }

    fun consumeFirst(predicate: (InputAction) -> Boolean = { true }): InputAction? {
        val iter = queue.iterator()
        while (iter.hasNext()) {
            val entry = iter.next()
            if (predicate(entry.action)) {
                iter.remove()
                return entry.action
            }
        }
        return null
    }

    fun peek(): InputAction? = queue.firstOrNull()?.action

    fun clear() {
        queue.clear()
    }

    val size: Int
        get() = queue.size
}
