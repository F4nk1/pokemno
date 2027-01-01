package com.pokemno.client.android

import android.app.Activity
import android.content.res.Configuration
import android.view.HapticFeedbackConstants
import android.view.View
import android.view.WindowManager
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import com.badlogic.gdx.Gdx
import com.pokemno.client.platform.DeviceProfile
import com.pokemno.client.platform.DisplayModeSpec
import com.pokemno.client.platform.DisplayResolution
import com.pokemno.client.platform.FormFactor
import com.pokemno.client.platform.HapticKind
import com.pokemno.client.platform.PlatformBridge
import com.pokemno.client.platform.PlatformKind
import com.pokemno.client.platform.SafeAreaInsets
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import java.io.File

class AndroidPlatformBridge(
    private val activity: Activity,
) : PlatformBridge {

    override val deviceProfile: DeviceProfile = buildDeviceProfile(activity)

    private val _safeInsets = MutableStateFlow(SafeAreaInsets.ZERO)
    override val safeInsets: StateFlow<SafeAreaInsets> = _safeInsets.asStateFlow()

    private val _windowFocused = MutableStateFlow(true)
    override val windowFocused: StateFlow<Boolean> = _windowFocused.asStateFlow()

    fun attachInsetsListener(rootView: View) {
        ViewCompat.setOnApplyWindowInsetsListener(rootView) { view, insets ->
            val systemAndCutout = insets.getInsets(
                WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
            )
            val ime = insets.getInsets(WindowInsetsCompat.Type.ime())
            _safeInsets.value = SafeAreaInsets(
                topPx = systemAndCutout.top.coerceAtLeast(0),
                bottomPx = systemAndCutout.bottom.coerceAtLeast(0),
                leftPx = systemAndCutout.left.coerceAtLeast(0),
                rightPx = systemAndCutout.right.coerceAtLeast(0),
                imeBottomPx = ime.bottom.coerceAtLeast(0),
            )
            ViewCompat.onApplyWindowInsets(view, insets)
        }
        ViewCompat.requestApplyInsets(rootView)
    }

    fun onWindowFocusChanged(focused: Boolean) {
        _windowFocused.value = focused
    }

    override fun setSoftKeyboardVisible(visible: Boolean) {
        Gdx.input?.setOnscreenKeyboardVisible(visible)
    }

    override fun triggerHaptic(kind: HapticKind) {
        val feedbackConstant = when (kind) {
            HapticKind.FOCUS_MOVE -> HapticFeedbackConstants.CLOCK_TICK
            HapticKind.LIGHT_TAP -> HapticFeedbackConstants.KEYBOARD_TAP
            HapticKind.CONFIRM -> HapticFeedbackConstants.VIRTUAL_KEY
            HapticKind.CANCEL -> HapticFeedbackConstants.KEYBOARD_TAP
            HapticKind.ERROR -> HapticFeedbackConstants.LONG_PRESS
        }
        activity.runOnUiThread {
            activity.window?.decorView?.performHapticFeedback(feedbackConstant)
        }
    }

    override fun applyDisplayConfig(spec: DisplayModeSpec): Boolean {
        activity.runOnUiThread {
            if (spec.keepScreenOn) {
                activity.window?.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
            } else {
                activity.window?.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
            }
        }
        return true
    }

    override fun listAvailableDisplayModes(): List<DisplayResolution> {
        val metrics = activity.resources.displayMetrics
        val w = metrics.widthPixels.coerceAtLeast(1)
        val h = metrics.heightPixels.coerceAtLeast(1)
        return listOf(DisplayResolution(w, h, 60))
    }

    override fun localStorageDir(): String {
        val dir = File(activity.filesDir, "pokemno")
        if (!dir.exists()) {
            dir.mkdirs()
        }
        return dir.absolutePath
    }

    override fun copyToClipboard(text: String) {
        Gdx.app?.clipboard?.contents = text
    }

    override fun readFromClipboard(): String? = Gdx.app?.clipboard?.contents

    companion object {
        private fun buildDeviceProfile(activity: Activity): DeviceProfile {
            val config = activity.resources.configuration
            val metrics = activity.resources.displayMetrics
            val isTablet = config.smallestScreenWidthDp >= 600
            val hasHardwareKeyboard = config.keyboard != Configuration.KEYBOARD_NOKEYS
            return DeviceProfile(
                platform = PlatformKind.ANDROID,
                formFactor = if (isTablet) FormFactor.MOBILE_TABLET else FormFactor.MOBILE_PHONE,
                densityScale = metrics.density.coerceAtLeast(0.75f),
                hasTouchscreen = true,
                hasPhysicalKeyboard = hasHardwareKeyboard,
            )
        }
    }
}
