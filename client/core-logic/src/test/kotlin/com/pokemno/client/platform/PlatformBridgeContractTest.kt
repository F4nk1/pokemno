package com.pokemno.client.platform

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class PlatformBridgeContractTest {

    private class FakePlatformBridge(
        override val deviceProfile: DeviceProfile,
    ) : PlatformBridge {
        private val _safeInsets = MutableStateFlow(SafeAreaInsets.ZERO)
        override val safeInsets: StateFlow<SafeAreaInsets> = _safeInsets.asStateFlow()

        private val _windowFocused = MutableStateFlow(true)
        override val windowFocused: StateFlow<Boolean> = _windowFocused.asStateFlow()

        var softKeyboardVisible: Boolean = false
            private set
        val recordedHaptics = mutableListOf<HapticKind>()
        var appliedDisplayConfig: DisplayModeSpec? = null
            private set
        private var clipboardText: String? = null

        fun emitInsets(insets: SafeAreaInsets) {
            _safeInsets.value = insets
        }

        fun emitWindowFocused(focused: Boolean) {
            _windowFocused.value = focused
        }

        override fun setSoftKeyboardVisible(visible: Boolean) {
            softKeyboardVisible = visible
        }

        override fun triggerHaptic(kind: HapticKind) {
            recordedHaptics += kind
        }

        override fun applyDisplayConfig(spec: DisplayModeSpec): Boolean {
            appliedDisplayConfig = spec
            return true
        }

        override fun listAvailableDisplayModes(): List<DisplayResolution> =
            listOf(DisplayResolution(1280, 720, 60), DisplayResolution(1920, 1080, 60))

        override fun localStorageDir(): String = "/tmp/pokemno-test"

        override fun copyToClipboard(text: String) {
            clipboardText = text
        }

        override fun readFromClipboard(): String? = clipboardText
    }

    @Test
    fun safeAreaInsetsTracksEffectiveBottomWithIme() {
        val navOnly = SafeAreaInsets(topPx = 48, bottomPx = 36, leftPx = 0, rightPx = 0, imeBottomPx = 0)
        assertFalse(navOnly.isImeVisible)
        assertEquals(36, navOnly.effectiveBottomPx)

        val withIme = navOnly.copy(imeBottomPx = 620)
        assertTrue(withIme.isImeVisible)
        assertEquals(620, withIme.effectiveBottomPx)
    }

    @Test(expected = IllegalArgumentException::class)
    fun safeAreaInsetsRejectsNegativeValues() {
        SafeAreaInsets(topPx = -1)
    }

    @Test
    fun deviceProfileDistinguishesDesktopPhoneAndTablet() {
        val desktop = DeviceProfile(PlatformKind.DESKTOP, FormFactor.DESKTOP, densityScale = 1.0f)
        assertFalse(desktop.isMobile)
        assertFalse(desktop.usesCompactMobileLayout)
        assertTrue(desktop.hasPhysicalKeyboard)

        val phone = DeviceProfile(PlatformKind.ANDROID, FormFactor.MOBILE_PHONE, densityScale = 3.0f)
        assertTrue(phone.isMobile)
        assertTrue(phone.usesCompactMobileLayout)
        assertTrue(phone.hasTouchscreen)

        val tablet = DeviceProfile(PlatformKind.ANDROID, FormFactor.MOBILE_TABLET, densityScale = 2.0f)
        assertTrue(tablet.isMobile)
        assertFalse(tablet.usesCompactMobileLayout)
    }

    @Test(expected = IllegalArgumentException::class)
    fun deviceProfileRejectsNonPositiveDensity() {
        DeviceProfile(PlatformKind.DESKTOP, FormFactor.DESKTOP, densityScale = 0f)
    }

    @Test
    fun platformBridgeEmitsFocusAndInsetsLive() {
        val bridge = FakePlatformBridge(
            DeviceProfile(PlatformKind.ANDROID, FormFactor.MOBILE_PHONE, densityScale = 2.75f),
        )
        assertTrue(bridge.windowFocused.value)
        assertEquals(SafeAreaInsets.ZERO, bridge.safeInsets.value)

        bridge.emitWindowFocused(false)
        assertFalse(bridge.windowFocused.value)

        val updatedInsets = SafeAreaInsets(topPx = 88, bottomPx = 42, imeBottomPx = 540)
        bridge.emitInsets(updatedInsets)
        assertEquals(updatedInsets, bridge.safeInsets.value)

        bridge.triggerHaptic(HapticKind.CONFIRM)
        assertEquals(listOf(HapticKind.CONFIRM), bridge.recordedHaptics)

        bridge.copyToClipboard("Pokemno")
        assertEquals("Pokemno", bridge.readFromClipboard())

        val spec = DisplayModeSpec(WindowMode.BORDERLESS, 1920, 1080, vSync = true, fpsLimit = 60)
        assertTrue(bridge.applyDisplayConfig(spec))
        assertEquals(spec, bridge.appliedDisplayConfig)
    }
}
