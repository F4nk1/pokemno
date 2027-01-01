package com.pokemno.client.input

/**
 * Semantic game and UI actions decoupled from physical keys, mouse clicks, gamepad buttons, or touch widgets.
 */
enum class InputAction(
    val isDirectional: Boolean = false,
    val allowsKeyRepeat: Boolean = false,
) {
    NAV_UP(isDirectional = true, allowsKeyRepeat = true),
    NAV_DOWN(isDirectional = true, allowsKeyRepeat = true),
    NAV_LEFT(isDirectional = true, allowsKeyRepeat = true),
    NAV_RIGHT(isDirectional = true, allowsKeyRepeat = true),

    /** Primary confirm (Enter / Z / Gamepad South). NEVER auto-repeats while held to prevent accidental double actions. */
    CONFIRM(isDirectional = false, allowsKeyRepeat = false),

    /** Cancel / Back (Esc / X / Gamepad East / Android Back). NEVER auto-repeats while held. */
    CANCEL(isDirectional = false, allowsKeyRepeat = false),

    /** Open/close main menu (M / Start). */
    MENU(isDirectional = false, allowsKeyRepeat = false),

    /** Secondary contextual action (Space / Y / Context menu). */
    SECONDARY(isDirectional = false, allowsKeyRepeat = false),

    /** Switch tabs / PC boxes / bag pockets. */
    TAB_PREV(isDirectional = false, allowsKeyRepeat = true),
    TAB_NEXT(isDirectional = false, allowsKeyRepeat = true),

    /** Sprint / Bike modifier (Shift / B) — supports HOLD or accessible TOGGLE mode. */
    RUN(isDirectional = false, allowsKeyRepeat = false),

    /** Quick-access registered item / hotbar slots. */
    QUICK_1(isDirectional = false, allowsKeyRepeat = false),
    QUICK_2(isDirectional = false, allowsKeyRepeat = false),
    QUICK_3(isDirectional = false, allowsKeyRepeat = false),
    QUICK_4(isDirectional = false, allowsKeyRepeat = false),
}
