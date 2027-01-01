package com.pokemno.client.desktop

import com.badlogic.gdx.Gdx
import com.pokemno.client.platform.DeviceProfile
import com.pokemno.client.platform.DisplayModeSpec
import com.pokemno.client.platform.DisplayResolution
import com.pokemno.client.platform.FormFactor
import com.pokemno.client.platform.HapticKind
import com.pokemno.client.platform.PlatformBridge
import com.pokemno.client.platform.PlatformKind
import com.pokemno.client.platform.SafeAreaInsets
import com.pokemno.client.platform.WindowMode
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import java.nio.file.Files
import java.nio.file.Path

class DesktopPlatformBridge(
    private val storageDir: Path,
    densityScale: Float = 1.0f,
) : PlatformBridge {

    override val deviceProfile: DeviceProfile = DeviceProfile(
        platform = PlatformKind.DESKTOP,
        formFactor = FormFactor.DESKTOP,
        densityScale = densityScale.coerceAtLeast(0.5f),
        hasTouchscreen = false,
        hasPhysicalKeyboard = true,
    )

    private val _safeInsets = MutableStateFlow(SafeAreaInsets.ZERO)
    override val safeInsets: StateFlow<SafeAreaInsets> = _safeInsets.asStateFlow()

    private val _windowFocused = MutableStateFlow(true)
    override val windowFocused: StateFlow<Boolean> = _windowFocused.asStateFlow()

    fun onWindowFocusChanged(focused: Boolean) {
        _windowFocused.value = focused
    }

    override fun setSoftKeyboardVisible(visible: Boolean) {
        // Desktop uses a physical keyboard; no soft IME to toggle.
    }

    override fun triggerHaptic(kind: HapticKind) {
        // Desktop keyboard/mouse has no haptic actuator; gamepad rumble will plug in via C4.
    }

    override fun applyDisplayConfig(spec: DisplayModeSpec): Boolean {
        val graphics = Gdx.graphics ?: return false
        graphics.setVSync(spec.vSync)
        graphics.setForegroundFPS(spec.fpsLimit)
        return when (spec.windowMode) {
            WindowMode.FULLSCREEN -> {
                val targetMode = graphics.displayModes.firstOrNull {
                    it.width == spec.width && it.height == spec.height
                } ?: graphics.displayMode
                graphics.setFullscreenMode(targetMode)
            }
            WindowMode.BORDERLESS -> {
                val monitorMode = graphics.displayMode
                graphics.setUndecorated(true)
                graphics.setWindowedMode(monitorMode.width, monitorMode.height)
            }
            WindowMode.WINDOWED -> {
                graphics.setUndecorated(false)
                graphics.setWindowedMode(spec.width, spec.height)
            }
        }
    }

    override fun listAvailableDisplayModes(): List<DisplayResolution> {
        val graphics = Gdx.graphics ?: return emptyList()
        return graphics.displayModes
            .map { DisplayResolution(it.width, it.height, it.refreshRate.coerceAtLeast(1)) }
            .distinctBy { it.width to it.height }
            .sortedWith(compareBy<DisplayResolution> { it.width }.thenBy { it.height })
    }

    override fun localStorageDir(): String {
        Files.createDirectories(storageDir)
        return storageDir.toAbsolutePath().toString()
    }

    override fun copyToClipboard(text: String) {
        Gdx.app?.clipboard?.contents = text
    }

    override fun readFromClipboard(): String? = Gdx.app?.clipboard?.contents
}
