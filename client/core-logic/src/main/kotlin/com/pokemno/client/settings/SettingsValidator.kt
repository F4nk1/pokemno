package com.pokemno.client.settings

import com.pokemno.client.constants.GameConstants

/**
 * Clamps and sanitizes every setting field so manually edited or corrupted JSON can never
 * crash rendering, layout, or audio subsystems.
 */
object SettingsValidator {

    fun sanitize(settings: ClientSettings): ClientSettings = ClientSettings(
        device = sanitizeDevice(settings.device),
        account = sanitizeAccount(settings.account),
    )

    fun sanitizeDevice(d: DeviceSettings): DeviceSettings = d.copy(
        schemaVersion = CURRENT_DEVICE_SETTINGS_VERSION,
        resolutionWidth = d.resolutionWidth.coerceIn(640, 7680),
        resolutionHeight = d.resolutionHeight.coerceIn(360, 4320),
        fpsLimit = if (d.fpsLimit <= 0) 0 else d.fpsLimit.coerceIn(15, 360),
        worldIntegerZoom = if (d.worldIntegerZoom <= 0) 0 else d.worldIntegerZoom.coerceIn(1, 6),
        maxVisiblePlayers = d.maxVisiblePlayers.coerceIn(1, 300),
        uiScale = d.uiScale.safeCoerce(0.80f, 1.60f, 1.0f),
        mobileHudLayout = d.mobileHudLayout.copy(
            dpadScale = d.mobileHudLayout.dpadScale.safeCoerce(0.60f, 1.60f, 1.0f),
            dpadOpacity = d.mobileHudLayout.dpadOpacity.safeCoerce(0.15f, 1.0f, 0.70f),
            dpadOffsetXNorm = d.mobileHudLayout.dpadOffsetXNorm.safeCoerce(0.0f, 0.45f, 0.08f),
            dpadOffsetYNorm = d.mobileHudLayout.dpadOffsetYNorm.safeCoerce(0.0f, 0.45f, 0.12f),
            actionButtonsScale = d.mobileHudLayout.actionButtonsScale.safeCoerce(0.60f, 1.60f, 1.0f),
            actionButtonsOpacity = d.mobileHudLayout.actionButtonsOpacity.safeCoerce(0.15f, 1.0f, 0.75f),
        ),
        audio = d.audio.copy(
            masterVolume = d.audio.masterVolume.safeCoerce(0f, 1f, 0.85f),
            bgmVolume = d.audio.bgmVolume.safeCoerce(0f, 1f, 0.75f),
            sfxVolume = d.audio.sfxVolume.safeCoerce(0f, 1f, 0.85f),
            criesVolume = d.audio.criesVolume.safeCoerce(0f, 1f, 0.85f),
            uiVolume = d.audio.uiVolume.safeCoerce(0f, 1f, 0.80f),
            mmoAlertsVolume = d.audio.mmoAlertsVolume.safeCoerce(0f, 1f, 0.90f),
        ),
    )

    fun sanitizeAccount(a: AccountSettings): AccountSettings = a.copy(
        schemaVersion = CURRENT_ACCOUNT_SETTINGS_VERSION,
        uiFontScale = a.uiFontScale.safeCoerce(0.80f, 1.60f, 1.0f),
        dialogueFontScale = a.dialogueFontScale.safeCoerce(0.80f, 1.60f, 1.0f),
        chatFontScale = a.chatFontScale.safeCoerce(0.80f, 1.60f, 1.0f),
        windowFrameType = a.windowFrameType.coerceIn(0, GameConstants.WINDOW_FRAME_COUNT - 1),
        chat = a.chat.copy(
            backgroundOpacity = a.chat.backgroundOpacity.safeCoerce(0.20f, 1.0f, 0.65f),
            autoHideSeconds = a.chat.autoHideSeconds.coerceIn(0, 120),
        ),
        language = a.language.ifBlank { "es" },
    )

    private fun Float.safeCoerce(min: Float, max: Float, fallback: Float): Float =
        if (isNaN() || isInfinite()) fallback else coerceIn(min, max)
}
