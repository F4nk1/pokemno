package com.pokemno.client.settings

import com.pokemno.client.constants.OptionsBattleStyle
import com.pokemno.client.constants.OptionsSound
import com.pokemno.client.constants.OptionsTextSpeed
import com.pokemno.client.input.ActionMap
import com.pokemno.client.input.InputPreset
import com.pokemno.client.input.MenuRepeatSpeed
import com.pokemno.client.input.PromptGlyphStyle
import com.pokemno.client.input.RunInputMode
import com.pokemno.client.platform.DisplayModeSpec
import com.pokemno.client.platform.WindowMode
import kotlinx.serialization.Serializable

const val CURRENT_DEVICE_SETTINGS_VERSION: Int = 2
const val CURRENT_ACCOUNT_SETTINGS_VERSION: Int = 2

@Serializable
enum class FontFamilyPreset {
    PIXEL_CLASSIC,
    CLEAN_SANS,
    HIGH_LEGIBILITY,
}

@Serializable
enum class ThemePreset {
    DARK,
    LIGHT,
    EMERALD_CLASSIC,
    HIGH_CONTRAST,
}

@Serializable
enum class MobileBatteryProfile(val targetFps: Int) {
    BATTERY_SAVER_30(30),
    FLUID_60(60),
}

@Serializable
enum class NameplateVisibility {
    ALL,
    FRIENDS_ONLY,
    NONE,
}

@Serializable
enum class MobileDpadMode {
    FIXED,
    FLOATING,
}

@Serializable
enum class RequestPermission {
    EVERYONE,
    FRIENDS_ONLY,
    BLOCK_ALL,
}

@Serializable
enum class ColorblindMode {
    NONE,
    PROTANOPIA,
    DEUTERANOPIA,
    TRITANOPIA,
}

@Serializable
enum class AudioChannel {
    BGM,
    SFX,
    CRIES,
    UI,
    MMO_ALERTS,
}

@Serializable
data class MobileHudLayout(
    val dpadMode: MobileDpadMode = MobileDpadMode.FIXED,
    val dpadScale: Float = 1.0f,
    val dpadOpacity: Float = 0.70f,
    val dpadOffsetXNorm: Float = 0.08f,
    val dpadOffsetYNorm: Float = 0.12f,
    val actionButtonsScale: Float = 1.0f,
    val actionButtonsOpacity: Float = 0.75f,
    val showActionButtons: Boolean = true,
    val leftHanded: Boolean = false,
)

@Serializable
data class HudVisibility(
    val showPartyBar: Boolean = true,
    val showClockAndWeather: Boolean = true,
    val showChatBox: Boolean = true,
    val showFpsCounter: Boolean = false,
    val showPingCounter: Boolean = true,
)

@Serializable
data class AudioSettings(
    val masterVolume: Float = 0.85f,
    val bgmVolume: Float = 0.75f,
    val sfxVolume: Float = 0.85f,
    val criesVolume: Float = 0.85f,
    val uiVolume: Float = 0.80f,
    val mmoAlertsVolume: Float = 0.90f,
    val muted: Boolean = false,
    val muteWhenUnfocused: Boolean = true,
    val soundOutput: OptionsSound = OptionsSound.STEREO,
)

@Serializable
data class SafetyConfirmations(
    val confirmFleeShiny: Boolean = true,
    val confirmReleaseMon: Boolean = true,
    val confirmMasterBall: Boolean = true,
    val confirmLargePurchase: Boolean = true,
)

@Serializable
data class ChatChannelSettings(
    val globalEnabled: Boolean = true,
    val localMapEnabled: Boolean = true,
    val guildTeamEnabled: Boolean = true,
    val tradeEnabled: Boolean = true,
    val whispersEnabled: Boolean = true,
    val battleLogEnabled: Boolean = true,
    val backgroundOpacity: Float = 0.65f,
    val autoHideSeconds: Int = 12,
    val showTimestamps: Boolean = false,
    val profanityFilter: Boolean = true,
)

@Serializable
data class SocialPrivacySettings(
    val duelRequests: RequestPermission = RequestPermission.EVERYONE,
    val tradeRequests: RequestPermission = RequestPermission.EVERYONE,
    val friendRequests: RequestPermission = RequestPermission.EVERYONE,
    val partyInvites: RequestPermission = RequestPermission.EVERYONE,
    val streamerMode: Boolean = false,
)

/**
 * Hardware- and screen-specific preferences stored locally per device (settings_device.json).
 */
@Serializable
data class DeviceSettings(
    val schemaVersion: Int = CURRENT_DEVICE_SETTINGS_VERSION,
    // Display & performance
    val windowMode: WindowMode = WindowMode.WINDOWED,
    val resolutionWidth: Int = 1280,
    val resolutionHeight: Int = 720,
    val vSync: Boolean = true,
    val fpsLimit: Int = 60,
    /** 0 = automatic integer zoom; otherwise 2..4. */
    val worldIntegerZoom: Int = 0,
    val mobileBatteryProfile: MobileBatteryProfile = MobileBatteryProfile.FLUID_60,
    val keepScreenOn: Boolean = true,
    val maxVisiblePlayers: Int = 50,
    val showOtherFollowers: Boolean = true,
    val nameplates: NameplateVisibility = NameplateVisibility.ALL,
    // Local UI scale & mobile layout
    val uiScale: Float = 1.0f,
    val mobileHudLayout: MobileHudLayout = MobileHudLayout(),
    val hapticsEnabled: Boolean = true,
    // Audio (local hardware output)
    val audio: AudioSettings = AudioSettings(),
    // Prompt glyphs
    val promptGlyphStyle: PromptGlyphStyle = PromptGlyphStyle.AUTO,
) {
    fun toDisplayModeSpec(isMobile: Boolean): DisplayModeSpec = DisplayModeSpec(
        windowMode = windowMode,
        width = resolutionWidth,
        height = resolutionHeight,
        vSync = vSync,
        fpsLimit = if (isMobile) mobileBatteryProfile.targetFps else fpsLimit,
        keepScreenOn = keepScreenOn,
    )
}

/**
 * Account-level preferences stored in settings_account.json and syncable across PC + Mobile.
 */
@Serializable
data class AccountSettings(
    val schemaVersion: Int = CURRENT_ACCOUNT_SETTINGS_VERSION,
    // Category 1: Interface, Typography & Appearance (100% live)
    val fontFamily: FontFamilyPreset = FontFamilyPreset.CLEAN_SANS,
    val uiFontScale: Float = 1.0f,
    val dialogueFontScale: Float = 1.0f,
    val chatFontScale: Float = 1.0f,
    val theme: ThemePreset = ThemePreset.DARK,
    /** PBH optionsWindowFrameType: 0..19 */
    val windowFrameType: Int = 0,
    val hudVisibility: HudVisibility = HudVisibility(),
    // Category 4: Controls & Input
    val inputPreset: InputPreset = InputPreset.ARROWS_ZX,
    val actionMap: ActionMap = ActionMap.fromPreset(InputPreset.ARROWS_ZX),
    val runInputMode: RunInputMode = RunInputMode.HOLD,
    val menuRepeatSpeed: MenuRepeatSpeed = MenuRepeatSpeed.NORMAL,
    // Category 5: Gameplay & Battle (PBH + MMO QoL)
    val textSpeed: OptionsTextSpeed = OptionsTextSpeed.FAST,
    val battleAnimationsEnabled: Boolean = true,
    val battleStyle: OptionsBattleStyle = OptionsBattleStyle.SHIFT,
    val rememberLastBattleCursor: Boolean = true,
    val showDetailedHpNumbers: Boolean = true,
    val safetyConfirmations: SafetyConfirmations = SafetyConfirmations(),
    // Category 6: Social, Chat & Privacy
    val chat: ChatChannelSettings = ChatChannelSettings(),
    val privacy: SocialPrivacySettings = SocialPrivacySettings(),
    // Category 7: Accessibility
    val colorblindMode: ColorblindMode = ColorblindMode.NONE,
    val reduceMotion: Boolean = false,
    val highContrastFocus: Boolean = false,
    val singleTapHoldAssist: Boolean = false,
    // Category 8: Language & System
    val language: String = "es",
)

@Serializable
data class ClientSettings(
    val device: DeviceSettings = DeviceSettings(),
    val account: AccountSettings = AccountSettings(),
)
