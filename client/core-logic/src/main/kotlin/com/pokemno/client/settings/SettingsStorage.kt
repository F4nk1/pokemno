package com.pokemno.client.settings

import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import java.nio.charset.StandardCharsets
import java.nio.file.AtomicMoveNotSupportedException
import java.nio.file.Files
import java.nio.file.Path
import java.nio.file.StandardCopyOption

data class SettingsLoadResult(
    val settings: ClientSettings,
    val recoveredDeviceCorruption: Boolean = false,
    val recoveredAccountCorruption: Boolean = false,
)

interface SettingsStorage {
    fun load(): SettingsLoadResult
    fun saveDevice(settings: DeviceSettings)
    fun saveAccount(settings: AccountSettings)
}

class InMemorySettingsStorage(
    initial: ClientSettings = ClientSettings(),
) : SettingsStorage {
    var storedDevice: DeviceSettings = initial.device
        private set
    var storedAccount: AccountSettings = initial.account
        private set
    var deviceSaveCount: Int = 0
        private set
    var accountSaveCount: Int = 0
        private set

    override fun load(): SettingsLoadResult =
        SettingsLoadResult(ClientSettings(storedDevice, storedAccount))

    override fun saveDevice(settings: DeviceSettings) {
        storedDevice = SettingsValidator.sanitizeDevice(settings)
        deviceSaveCount++
    }

    override fun saveAccount(settings: AccountSettings) {
        storedAccount = SettingsValidator.sanitizeAccount(settings)
        accountSaveCount++
    }
}

/**
 * Atomic, corruption-resilient JSON storage separating:
 *  - settings_device.json  (per-machine hardware/display/layout/audio)
 *  - settings_account.json (portable gameplay/UI/accessibility/social profile)
 */
class FileSettingsStorage(
    private val directory: Path,
    private val json: Json = SettingsJson,
) : SettingsStorage {

    private val deviceFile: Path = directory.resolve(DEVICE_FILE_NAME)
    private val accountFile: Path = directory.resolve(ACCOUNT_FILE_NAME)

    override fun load(): SettingsLoadResult {
        var deviceCorrupted = false
        val device = if (Files.isRegularFile(deviceFile)) {
            runCatching {
                val raw = Files.readString(deviceFile, StandardCharsets.UTF_8)
                val obj = json.parseToJsonElement(raw) as JsonObject
                val migrated = SettingsMigrator.migrateDeviceJson(obj)
                SettingsValidator.sanitizeDevice(json.decodeFromJsonElement(DeviceSettings.serializer(), migrated))
            }.getOrElse {
                deviceCorrupted = true
                DeviceSettings()
            }
        } else {
            DeviceSettings()
        }

        var accountCorrupted = false
        val account = if (Files.isRegularFile(accountFile)) {
            runCatching {
                val raw = Files.readString(accountFile, StandardCharsets.UTF_8)
                val obj = json.parseToJsonElement(raw) as JsonObject
                val migrated = SettingsMigrator.migrateAccountJson(obj)
                SettingsValidator.sanitizeAccount(json.decodeFromJsonElement(AccountSettings.serializer(), migrated))
            }.getOrElse {
                accountCorrupted = true
                AccountSettings()
            }
        } else {
            AccountSettings()
        }

        return SettingsLoadResult(
            settings = ClientSettings(device = device, account = account),
            recoveredDeviceCorruption = deviceCorrupted,
            recoveredAccountCorruption = accountCorrupted,
        )
    }

    override fun saveDevice(settings: DeviceSettings) {
        val sanitized = SettingsValidator.sanitizeDevice(settings)
        val encoded = json.encodeToString(DeviceSettings.serializer(), sanitized)
        writeAtomically(deviceFile, encoded)
    }

    override fun saveAccount(settings: AccountSettings) {
        val sanitized = SettingsValidator.sanitizeAccount(settings)
        val encoded = json.encodeToString(AccountSettings.serializer(), sanitized)
        writeAtomically(accountFile, encoded)
    }

    private fun writeAtomically(target: Path, content: String) {
        Files.createDirectories(directory)
        val tmp = directory.resolve("${target.fileName}.tmp")
        Files.writeString(tmp, content, StandardCharsets.UTF_8)
        try {
            Files.move(tmp, target, StandardCopyOption.ATOMIC_MOVE, StandardCopyOption.REPLACE_EXISTING)
        } catch (_: AtomicMoveNotSupportedException) {
            Files.move(tmp, target, StandardCopyOption.REPLACE_EXISTING)
        }
    }

    companion object {
        const val DEVICE_FILE_NAME = "settings_device.json"
        const val ACCOUNT_FILE_NAME = "settings_account.json"

        val SettingsJson: Json = Json {
            ignoreUnknownKeys = true
            coerceInputValues = true
            encodeDefaults = true
            prettyPrint = true
        }
    }
}
