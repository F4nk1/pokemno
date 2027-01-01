package com.pokemno.client.focus

/**
 * Focus container owned by a screen, panel, or modal popup.
 * Guarantees an initial focus target and remembers the last focused item across sub-menu push/pop.
 */
class FocusScope(
    val scopeId: String,
    val policy: FocusPolicy = FocusPolicy.LinearVertical(),
    items: List<Focusable> = emptyList(),
    var defaultFocusId: String? = null,
    val onEnsureVisible: (String) -> Unit = {},
) {
    private val _items = items.toMutableList()
    val items: List<Focusable>
        get() = _items

    var focusedId: String? = null
        internal set

    /** Remembered when this scope is suspended by a modal/context menu above it. */
    var lastFocusedId: String? = null
        internal set

    fun setItems(newItems: List<Focusable>) {
        _items.clear()
        _items.addAll(newItems)
    }

    fun addItem(item: Focusable) {
        _items.add(item)
    }

    fun findById(id: String?): Focusable? =
        if (id == null) null else _items.firstOrNull { it.focusId == id }

    fun enabledItems(): List<Focusable> =
        _items.filter { it.isFocusableEnabled && it.isFocusableVisible }

    fun currentFocused(): Focusable? = findById(focusedId)

    /**
     * Resolves the best target to focus when entering or restoring this scope:
     * 1) remembered lastFocusedId (if still enabled & visible)
     * 2) explicit defaultFocusId (if enabled & visible)
     * 3) first enabled & visible element
     */
    fun resolveInitialTarget(): Focusable? {
        val candidates = listOfNotNull(
            findById(lastFocusedId),
            findById(focusedId),
            findById(defaultFocusId),
        )
        return candidates.firstOrNull { it.isFocusableEnabled && it.isFocusableVisible }
            ?: enabledItems().firstOrNull()
    }
}
