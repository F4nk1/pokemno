package com.pokemno.client.platform

enum class WindowMode {
    WINDOWED,
    BORDERLESS,
    FULLSCREEN,
}

data class DisplayResolution(
    val width: Int,
    val height: Int,
    val refreshRateHz: Int = 60,
) {
    init {
        require(width > 0) { "width must be > 0, got $width" }
        require(height > 0) { "height must be > 0, got $height" }
        require(refreshRateHz > 0) { "refreshRateHz must be > 0, got $refreshRateHz" }
    }
}

data class DisplayModeSpec(
    val windowMode: WindowMode = WindowMode.WINDOWED,
    val width: Int = 1280,
    val height: Int = 720,
    val vSync: Boolean = true,
    /** 0 means unlimited foreground FPS. */
    val fpsLimit: Int = 60,
    val keepScreenOn: Boolean = false,
) {
    init {
        require(width > 0) { "width must be > 0, got $width" }
        require(height > 0) { "height must be > 0, got $height" }
        require(fpsLimit >= 0) { "fpsLimit must be >= 0, got $fpsLimit" }
    }
}
