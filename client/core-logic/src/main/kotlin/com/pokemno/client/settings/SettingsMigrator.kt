package com.pokemno.client.settings

import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.jsonPrimitive

/**
 * Forward-migrates older persisted settings JSON documents by `schemaVersion` so updates
 * never break or silently wipe player configurations.
 */
object SettingsMigrator {

    fun migrateDeviceJson(root: JsonObject): JsonObject {
        var current = root
        var version = current["schemaVersion"]?.jsonPrimitive?.intOrNull ?: 1

        if (version < 2) {
            current = migrateDeviceV1ToV2(current)
            version = 2
        }
        return current
    }

    fun migrateAccountJson(root: JsonObject): JsonObject {
        var current = root
        var version = current["schemaVersion"]?.jsonPrimitive?.intOrNull ?: 1

        if (version < 2) {
            val mutable = current.toMutableMap()
            mutable["schemaVersion"] = JsonPrimitive(CURRENT_ACCOUNT_SETTINGS_VERSION)
            current = JsonObject(mutable)
            version = 2
        }
        return current
    }

    /**
     * Example v1 -> v2 migration: legacy flat `soundVolume` splits into structured `audio` object.
     */
    private fun migrateDeviceV1ToV2(v1: JsonObject): JsonObject {
        val mutable = v1.toMutableMap()
        val legacyVol = mutable.remove("soundVolume")
        if (legacyVol != null && "audio" !in mutable) {
            mutable["audio"] = JsonObject(
                mapOf(
                    "masterVolume" to legacyVol,
                    "bgmVolume" to legacyVol,
                    "sfxVolume" to legacyVol,
                ),
            )
        }
        mutable["schemaVersion"] = JsonPrimitive(CURRENT_DEVICE_SETTINGS_VERSION)
        return JsonObject(mutable)
    }
}
