package com.pokemno.client.gdx.viewport

import com.badlogic.gdx.graphics.OrthographicCamera
import com.badlogic.gdx.utils.viewport.ExtendViewport
import com.badlogic.gdx.utils.viewport.ScreenViewport
import com.pokemno.client.platform.DeviceProfile
import com.pokemno.client.platform.SafeAreaInsets
import kotlin.math.round

data class SafeUiPadding(
    val top: Float,
    val bottom: Float,
    val left: Float,
    val right: Float,
)

/**
 * Dual-Viewport architecture:
 *  1) WorldViewport: crisp pixel-art logical space (Nearest, integer camera snapping, zero shimmering)
 *  2) UiViewport: sharp density/DPI-scaled UI space reacting live to uiScale, window resize, notches, and IME
 */
class DualViewportRig(
    private val deviceProfile: DeviceProfile,
    baseWorldWidth: Float = 480f,
    baseWorldHeight: Float = 270f,
) {
    val worldCamera: OrthographicCamera = OrthographicCamera()
    val worldViewport: ExtendViewport = ExtendViewport(baseWorldWidth, baseWorldHeight, worldCamera)

    val uiCamera: OrthographicCamera = OrthographicCamera()
    val uiViewport: ScreenViewport = ScreenViewport(uiCamera)

    private var screenWidthPx: Int = 1280
    private var screenHeightPx: Int = 720
    private var currentUiScale: Float = 1.0f

    fun resize(widthPx: Int, heightPx: Int, userUiScale: Float, worldIntegerZoom: Int = 0) {
        screenWidthPx = widthPx.coerceAtLeast(1)
        screenHeightPx = heightPx.coerceAtLeast(1)
        currentUiScale = effectiveUiScale(userUiScale)

        // World viewport (optionally locked to integer zoom multiplier)
        if (worldIntegerZoom > 0) {
            worldViewport.minWorldWidth = (screenWidthPx.toFloat() / worldIntegerZoom).coerceAtLeast(240f)
            worldViewport.minWorldHeight = (screenHeightPx.toFloat() / worldIntegerZoom).coerceAtLeast(160f)
        } else {
            worldViewport.minWorldWidth = 480f
            worldViewport.minWorldHeight = 270f
        }
        worldViewport.update(screenWidthPx, screenHeightPx, true)

        // UI viewport scales cleanly by device density * userUiScale
        uiViewport.unitsPerPixel = 1f / currentUiScale
        uiViewport.update(screenWidthPx, screenHeightPx, true)
    }

    fun applyWorld() {
        worldCamera.position.x = round(worldCamera.position.x)
        worldCamera.position.y = round(worldCamera.position.y)
        worldCamera.update()
        worldViewport.apply()
    }

    fun applyUi() {
        uiViewport.apply()
    }

    fun safeUiPadding(insets: SafeAreaInsets): SafeUiPadding {
        val upp = uiViewport.unitsPerPixel
        return SafeUiPadding(
            top = insets.topPx * upp,
            bottom = insets.effectiveBottomPx * upp,
            left = insets.leftPx * upp,
            right = insets.rightPx * upp,
        )
    }

    private fun effectiveUiScale(userUiScale: Float): Float {
        val platformBase = if (deviceProfile.isMobile) {
            (deviceProfile.densityScale * 0.55f).coerceIn(0.85f, 2.2f)
        } else {
            deviceProfile.densityScale.coerceIn(0.85f, 2.0f)
        }
        return (platformBase * userUiScale).coerceIn(0.75f, 3.0f)
    }
}
