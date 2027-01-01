package com.pokemno.client.platform

enum class PlatformKind {
    DESKTOP,
    ANDROID,
    IOS,
}

enum class FormFactor {
    DESKTOP,
    MOBILE_PHONE,
    MOBILE_TABLET,
}

data class DeviceProfile(
    val platform: PlatformKind,
    val formFactor: FormFactor,
    val densityScale: Float = 1.0f,
    val hasTouchscreen: Boolean = formFactor != FormFactor.DESKTOP,
    val hasPhysicalKeyboard: Boolean = formFactor == FormFactor.DESKTOP,
) {
    init {
        require(densityScale > 0f && densityScale.isFinite()) {
            "densityScale must be a finite positive number, got $densityScale"
        }
    }

    val isMobile: Boolean
        get() = formFactor == FormFactor.MOBILE_PHONE || formFactor == FormFactor.MOBILE_TABLET

    val usesCompactMobileLayout: Boolean
        get() = formFactor == FormFactor.MOBILE_PHONE
}
