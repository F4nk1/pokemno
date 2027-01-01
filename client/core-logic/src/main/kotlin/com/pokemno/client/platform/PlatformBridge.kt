package com.pokemno.client.platform

import kotlinx.coroutines.flow.StateFlow

/**
 * Host platform abstraction implemented once per target (Desktop LWJGL3, Android, future iOS).
 * Keeps core-logic and core-gdx independent of OS-specific APIs.
 */
interface PlatformBridge {
    val deviceProfile: DeviceProfile

    /** Live OS safe area insets (cutouts, system bars, IME keyboard height). */
    val safeInsets: StateFlow<SafeAreaInsets>

    /** True while the application window / activity holds foreground input focus. */
    val windowFocused: StateFlow<Boolean>

    fun setSoftKeyboardVisible(visible: Boolean)

    fun triggerHaptic(kind: HapticKind)

    fun applyDisplayConfig(spec: DisplayModeSpec): Boolean

    fun listAvailableDisplayModes(): List<DisplayResolution>

    fun localStorageDir(): String

    fun copyToClipboard(text: String)

    fun readFromClipboard(): String?
}
