package com.pokemno.client.settings

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.serialization.json.Json

data class PendingDisplayConfirmation(
    val previousDevice: DeviceSettings,
    val candidateDevice: DeviceSettings,
    val remainingSeconds: Float,
)

/**
 * Reactive single source of truth for all client settings.
 * - Live updates via StateFlow<ClientSettings> (typography, scale, theme, audio, controls, accessibility)
 * - Debounced atomic persistence (safe for slider dragging on desktop & Android flash)
 * - 10-second confirmation + automatic revert for risky PC display mode changes
 * - Effective per-channel volume calculation honoring `muteWhenUnfocused`
 */
class SettingsStore(
    private val storage: SettingsStorage,
    private val saveDebounceSeconds: Float = 0.40f,
    private val displayConfirmTimeoutSeconds: Float = 10.0f,
) {
    val loadResult: SettingsLoadResult = storage.load()

    private val _state = MutableStateFlow(SettingsValidator.sanitize(loadResult.settings))
    val state: StateFlow<ClientSettings> = _state.asStateFlow()

    val current: ClientSettings
        get() = _state.value

    private val _pendingDisplayConfirmation = MutableStateFlow<PendingDisplayConfirmation?>(null)
    val pendingDisplayConfirmation: StateFlow<PendingDisplayConfirmation?> = _pendingDisplayConfirmation.asStateFlow()

    private var deviceDirty: Boolean = false
    private var accountDirty: Boolean = false
    private var saveTimerSeconds: Float = 0f

    fun updateDevice(immediateSave: Boolean = false, transform: (DeviceSettings) -> DeviceSettings) {
        val nextDevice = SettingsValidator.sanitizeDevice(transform(_state.value.device))
        if (nextDevice == _state.value.device) return
        _state.value = _state.value.copy(device = nextDevice)
        deviceDirty = true
        scheduleOrFlushSave(immediateSave)
    }

    fun updateAccount(immediateSave: Boolean = false, transform: (AccountSettings) -> AccountSettings) {
        val nextAccount = SettingsValidator.sanitizeAccount(transform(_state.value.account))
        if (nextAccount == _state.value.account) return
        _state.value = _state.value.copy(account = nextAccount)
        accountDirty = true
        scheduleOrFlushSave(immediateSave)
    }

    fun resetCategory(category: SettingCategory) {
        val prev = _state.value
        val next = SettingsValidator.sanitize(SettingsRegistry.resetCategory(prev, category))
        _state.value = next
        if (next.device != prev.device) deviceDirty = true
        if (next.account != prev.account) accountDirty = true
        flush()
    }

    fun resetAllToDefaults() {
        _pendingDisplayConfirmation.value = null
        _state.value = ClientSettings()
        deviceDirty = true
        accountDirty = true
        flush()
    }

    /**
     * Applies a potentially disruptive PC display mode change (fullscreen / resolution) with a
     * 10-second confirmation window. If unconfirmed, `tick()` automatically reverts to `previousDevice`.
     */
    fun beginPendingDisplayChange(transform: (DeviceSettings) -> DeviceSettings) {
        val previous = _pendingDisplayConfirmation.value?.previousDevice ?: _state.value.device
        val candidate = SettingsValidator.sanitizeDevice(transform(_state.value.device))
        _state.value = _state.value.copy(device = candidate)
        _pendingDisplayConfirmation.value = PendingDisplayConfirmation(
            previousDevice = previous,
            candidateDevice = candidate,
            remainingSeconds = displayConfirmTimeoutSeconds,
        )
    }

    fun confirmPendingDisplayChange() {
        if (_pendingDisplayConfirmation.value == null) return
        _pendingDisplayConfirmation.value = null
        deviceDirty = true
        flush()
    }

    fun revertPendingDisplayChange() {
        val pending = _pendingDisplayConfirmation.value ?: return
        _pendingDisplayConfirmation.value = null
        _state.value = _state.value.copy(device = pending.previousDevice)
    }

    fun tick(deltaSeconds: Float) {
        if (deltaSeconds <= 0f) return

        // Handle display confirmation auto-revert countdown
        val pending = _pendingDisplayConfirmation.value
        if (pending != null) {
            val nextRemaining = pending.remainingSeconds - deltaSeconds
            if (nextRemaining <= 0f) {
                revertPendingDisplayChange()
            } else {
                _pendingDisplayConfirmation.value = pending.copy(remainingSeconds = nextRemaining)
            }
        }

        // Handle debounced disk flush
        if ((deviceDirty || accountDirty) && saveTimerSeconds > 0f) {
            saveTimerSeconds -= deltaSeconds
            if (saveTimerSeconds <= 0f) {
                flush()
            }
        }
    }

    fun flush() {
        saveTimerSeconds = 0f
        if (deviceDirty) {
            storage.saveDevice(_state.value.device)
            deviceDirty = false
        }
        if (accountDirty) {
            storage.saveAccount(_state.value.account)
            accountDirty = false
        }
    }

    fun effectiveVolume(channel: AudioChannel, windowFocused: Boolean): Float {
        val audio = _state.value.device.audio
        if (audio.muted) return 0f
        if (!windowFocused && audio.muteWhenUnfocused) return 0f
        val channelGain = when (channel) {
            AudioChannel.BGM -> audio.bgmVolume
            AudioChannel.SFX -> audio.sfxVolume
            AudioChannel.CRIES -> audio.criesVolume
            AudioChannel.UI -> audio.uiVolume
            AudioChannel.MMO_ALERTS -> audio.mmoAlertsVolume
        }
        return (audio.masterVolume * channelGain).coerceIn(0f, 1f)
    }

    fun exportProfileJson(json: Json = FileSettingsStorage.SettingsJson): String =
        json.encodeToString(ClientSettings.serializer(), _state.value)

    fun importProfileJson(rawJson: String, json: Json = FileSettingsStorage.SettingsJson): Boolean =
        runCatching {
            val parsed = json.decodeFromString(ClientSettings.serializer(), rawJson)
            _pendingDisplayConfirmation.value = null
            _state.value = SettingsValidator.sanitize(parsed)
            deviceDirty = true
            accountDirty = true
            flush()
            true
        }.getOrDefault(false)

    private fun scheduleOrFlushSave(immediate: Boolean) {
        if (immediate || saveDebounceSeconds <= 0f) {
            flush()
        } else {
            saveTimerSeconds = saveDebounceSeconds
        }
    }
}
