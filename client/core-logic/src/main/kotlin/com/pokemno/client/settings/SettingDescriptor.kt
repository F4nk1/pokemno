package com.pokemno.client.settings

import com.pokemno.client.platform.PlatformKind

enum class SettingCategory(val displayTitleEs: String) {
    INTERFACE_AND_TYPOGRAPHY("Interfaz y Tipografía"),
    DISPLAY_AND_PERFORMANCE("Pantalla y Rendimiento"),
    AUDIO("Audio"),
    CONTROLS_AND_INPUT("Controles y Entrada"),
    GAMEPLAY_AND_BATTLE("Jugabilidad y Combate"),
    SOCIAL_CHAT_PRIVACY("Social, Chat y Privacidad"),
    ACCESSIBILITY("Accesibilidad"),
    LANGUAGE_AND_SYSTEM("Idioma y Sistema"),
}

enum class SettingScope {
    /** Stored locally per physical device (settings_device.json). */
    DEVICE_LOCAL,

    /** Stored per account and ready to sync with the backend in Point 2 (settings_account.json). */
    ACCOUNT_SYNC,
}

enum class SettingPlatformFilter {
    ALL,
    DESKTOP_ONLY,
    MOBILE_ONLY;

    fun appliesTo(platform: PlatformKind): Boolean = when (this) {
        ALL -> true
        DESKTOP_ONLY -> platform == PlatformKind.DESKTOP
        MOBILE_ONLY -> platform == PlatformKind.ANDROID || platform == PlatformKind.IOS
    }
}

enum class SettingApplyMode {
    /** Applied live in the current frame without restarting. */
    LIVE_INSTANT,

    /** Applied with a 10-second confirmation timer that auto-reverts if unconfirmed (PC display modes). */
    CONFIRM_WITH_REVERT,
}

sealed interface SettingValueKind {
    data object Toggle : SettingValueKind
    data class FloatRange(val min: Float, val max: Float, val step: Float, val suffix: String = "") : SettingValueKind
    data class IntRange(val min: Int, val max: Int, val step: Int = 1, val suffix: String = "") : SettingValueKind
    data class Choice(val optionIds: List<String>) : SettingValueKind
    data object KeyBindingMatrix : SettingValueKind
    data object HudLayoutEditorAction : SettingValueKind
}

/**
 * Declarative metadata for a single configurable setting.
 * The Settings UI in Foundation 4 builds rows directly from this registry.
 */
data class SettingDescriptor(
    val id: String,
    val category: SettingCategory,
    val labelEs: String,
    val descriptionEs: String,
    val scope: SettingScope,
    val valueKind: SettingValueKind,
    val platformFilter: SettingPlatformFilter = SettingPlatformFilter.ALL,
    val applyMode: SettingApplyMode = SettingApplyMode.LIVE_INSTANT,
)
