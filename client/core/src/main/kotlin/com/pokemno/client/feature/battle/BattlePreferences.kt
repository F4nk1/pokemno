package com.pokemno.client.feature.battle

import com.badlogic.gdx.Input

/** User calibration transform for positioned battle UI elements (sprites, extendable to HUD/log). */
data class UiElementTransform(
    var offsetX: Float = 0f,
    var offsetY: Float = 0f,
    var scale: Float = 1f,
) {
    fun copyOf(): UiElementTransform = UiElementTransform(offsetX, offsetY, scale)
    fun reset() {
        offsetX = 0f
        offsetY = 0f
        scale = 1f
    }
}

/** Persistent Battle UI visual configuration (unified theme, optional overrides, bag style, log, calibration). */
class BattleUiConfig(
    var unifiedThemeId: String = "classic",
    var partyGadgetOverride: String = "",
    var combatLogOverride: String = "",
    var bagStyleId: String = "hoenn_backpack",
    var combatLogOpenByDefault: Boolean = true,
    var combatLogOpacity: Float = 0.90f,
    val elementOffsets: MutableMap<String, UiElementTransform> = mutableMapOf(
        KEY_PLAYER_SPRITE to UiElementTransform(),
        KEY_OPPONENT_SPRITE to UiElementTransform(),
    ),
) {
    /** Effective theme ID for the Party Selector (override or follow unified theme). */
    fun effectivePartyThemeId(): String = partyGadgetOverride.ifBlank { unifiedThemeId }

    /** Effective theme ID for the Left Combat Log (override or follow unified theme). */
    fun effectiveCombatLogThemeId(): String = combatLogOverride.ifBlank { unifiedThemeId }

    /** Backwards-compatible alias mapping to [partyGadgetOverride]/[unifiedThemeId]. */
    var partyGadgetThemeId: String
        get() = effectivePartyThemeId()
        set(value) { partyGadgetOverride = if (value == unifiedThemeId) "" else value }

    fun transformFor(elementKey: String): UiElementTransform =
        elementOffsets.getOrPut(elementKey) { UiElementTransform() }

    fun resetOffsets() {
        elementOffsets.values.forEach { it.reset() }
        elementOffsets.getOrPut(KEY_PLAYER_SPRITE) { UiElementTransform() }
        elementOffsets.getOrPut(KEY_OPPONENT_SPRITE) { UiElementTransform() }
    }

    companion object {
        const val KEY_PLAYER_SPRITE = "player_sprite"
        const val KEY_OPPONENT_SPRITE = "opponent_sprite"
    }
}

/**
 * Pure-JVM two-step selection model preventing accidental misclicks/confirmations in the Party Selector.
 * 1st click / 1st Enter arms a Pokémon and pins its Move Scout panel;
 * 2nd click on that same Pokémon / 2nd Enter confirms sending it out or applying an item.
 */
class TwoStepSelectionState(
    var focusedIndex: Int = 0,
    var armedIndex: Int? = null,
) {
    fun reset(initialFocus: Int = 0) {
        focusedIndex = initialFocus.coerceAtLeast(0)
        armedIndex = null
    }

    fun onHover(index: Int) {
        focusedIndex = index.coerceAtLeast(0)
    }

    fun onArrowMove(delta: Int, itemCount: Int) {
        if (itemCount <= 0) return
        focusedIndex = ((focusedIndex + delta) % itemCount + itemCount) % itemCount
        if (armedIndex != null && armedIndex != focusedIndex) {
            armedIndex = null
        }
    }

    /** Returns true ONLY when the user confirms an already-armed eligible slot. */
    fun onPrimaryInteract(index: Int, eligible: Boolean): Boolean {
        focusedIndex = index.coerceAtLeast(0)
        if (!eligible) {
            if (armedIndex != index) armedIndex = null
            return false
        }
        return if (armedIndex == index) {
            true
        } else {
            armedIndex = index
            false
        }
    }

    /** Disarms first before letting the caller close the overlay. Returns true if consumed. */
    fun onBack(): Boolean = if (armedIndex != null) {
        armedIndex = null
        true
    } else {
        false
    }
}

/** Abstract battle input actions shared between keyboard and future controller bindings. */
enum class BattleInputAction(val labelEs: String, val isPrimaryNav: Boolean = false) {
    UP("Arriba", true),
    DOWN("Abajo", true),
    LEFT("Izquierda", true),
    RIGHT("Derecha", true),
    CONFIRM("Confirmar"),
    BACK("Volver / Cerrar"),
    SLOT_1("Opción 1 / Mov. 1"),
    SLOT_2("Opción 2 / Mov. 2"),
    SLOT_3("Opción 3 / Mov. 3"),
    SLOT_4("Opción 4 / Mov. 4"),
    MEGA("Alternar Mega Evol."),
    TOGGLE_LOG("Mostrar/Ocultar Log"),
    CONFIG("Configuración UI"),
}

/** Dual-navigation rebindable battle keybinds (WASD/Arrows + Enter/Z + Esc/X + 1-4 + M + L + F2). */
class BattleKeybinds {
    private val primary: MutableMap<BattleInputAction, Int> = mutableMapOf()
    private val secondary: MutableMap<BattleInputAction, List<Int>> = mutableMapOf()

    init {
        resetDefaults()
    }

    fun resetDefaults() {
        primary.clear()
        secondary.clear()
        primary[BattleInputAction.UP] = Input.Keys.UP
        secondary[BattleInputAction.UP] = listOf(Input.Keys.W)

        primary[BattleInputAction.DOWN] = Input.Keys.DOWN
        secondary[BattleInputAction.DOWN] = listOf(Input.Keys.S)

        primary[BattleInputAction.LEFT] = Input.Keys.LEFT
        secondary[BattleInputAction.LEFT] = listOf(Input.Keys.A)

        primary[BattleInputAction.RIGHT] = Input.Keys.RIGHT
        secondary[BattleInputAction.RIGHT] = listOf(Input.Keys.D)

        primary[BattleInputAction.CONFIRM] = Input.Keys.ENTER
        secondary[BattleInputAction.CONFIRM] = listOf(Input.Keys.Z, Input.Keys.SPACE)

        primary[BattleInputAction.BACK] = Input.Keys.ESCAPE
        secondary[BattleInputAction.BACK] = listOf(Input.Keys.X, Input.Keys.BACKSPACE)

        primary[BattleInputAction.SLOT_1] = Input.Keys.NUM_1
        primary[BattleInputAction.SLOT_2] = Input.Keys.NUM_2
        primary[BattleInputAction.SLOT_3] = Input.Keys.NUM_3
        primary[BattleInputAction.SLOT_4] = Input.Keys.NUM_4

        primary[BattleInputAction.MEGA] = Input.Keys.M
        primary[BattleInputAction.TOGGLE_LOG] = Input.Keys.L
        primary[BattleInputAction.CONFIG] = Input.Keys.F2
    }

    fun primaryKey(action: BattleInputAction): Int = primary[action] ?: Input.Keys.UNKNOWN

    fun allKeysFor(action: BattleInputAction): List<Int> {
        val out = mutableListOf<Int>()
        primary[action]?.let { if (it != Input.Keys.UNKNOWN) out.add(it) }
        secondary[action]?.forEach { if (it != Input.Keys.UNKNOWN && it !in out) out.add(it) }
        return out
    }

    fun matches(action: BattleInputAction, keyCode: Int): Boolean {
        if (keyCode == Input.Keys.UNKNOWN) return false
        if (primary[action] == keyCode) return true
        return secondary[action]?.contains(keyCode) == true
    }

    /** Rebinds [action]'s primary key; if another action had [newKeyCode] as primary, swaps them safely. */
    fun rebind(action: BattleInputAction, newKeyCode: Int) {
        if (newKeyCode == Input.Keys.UNKNOWN) return
        val oldKey = primary[action] ?: Input.Keys.UNKNOWN
        val conflict = primary.entries.firstOrNull { it.key != action && it.value == newKeyCode }?.key
        primary[action] = newKeyCode
        if (conflict != null) {
            primary[conflict] = oldKey
        }
        // Remove newKeyCode from secondary lists of other actions so a rebind doesn't trigger two actions at once.
        secondary.keys.toList().forEach { other ->
            if (other != action) {
                val filtered = secondary[other].orEmpty().filter { it != newKeyCode }
                secondary[other] = filtered
            }
        }
    }

    fun setRawPrimary(action: BattleInputAction, keyCode: Int) {
        if (keyCode != Input.Keys.UNKNOWN) primary[action] = keyCode
    }

    fun displayLabel(action: BattleInputAction): String {
        val pName = Input.Keys.toString(primaryKey(action))
        val secs = secondary[action].orEmpty().filter { it != Input.Keys.UNKNOWN && it != primaryKey(action) }
        return if (secs.isEmpty()) pName else "$pName / ${secs.joinToString("/") { Input.Keys.toString(it) }}"
    }

    fun shortKeycap(action: BattleInputAction): String =
        Input.Keys.toString(primaryKey(action))
            .replace("NUM_", "")
            .replace("Escape", "Esc")
            .replace("Backspace", "Bksp")
}
