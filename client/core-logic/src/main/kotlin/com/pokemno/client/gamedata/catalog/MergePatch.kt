package com.pokemno.client.gamedata.catalog

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.JsonObject

/**
 * Mirrors backend/internal/gamedata/catalog/snapshot.go Override (catalog_overrides table).
 */
@Serializable
data class CatalogOverride(
    @SerialName("entity_type") val entityType: String,
    @SerialName("entity_id") val entityId: String,
    @SerialName("patch_jsonb") val patchJson: JsonElement,
    val reason: String = "",
    val active: Boolean = true,
    val version: Long = 0L,
    @SerialName("updated_by") val updatedBy: String = "",
    @SerialName("updated_at") val updatedAt: String = "",
)

/**
 * Deterministic RFC 7396 JSON Merge Patch implementation over JsonElement.
 * Does not mutate inputs; preserves exact JSON numeric tokens.
 */
object JsonMergePatch {

    fun apply(target: JsonElement, patch: JsonElement): JsonElement {
        if (patch !is JsonObject) {
            return patch
        }
        val base = if (target is JsonObject) target.toMutableMap() else mutableMapOf()
        for ((key, value) in patch) {
            if (value is JsonNull) {
                base.remove(key)
            } else {
                val existing = base[key] ?: JsonNull
                base[key] = apply(existing, value)
            }
        }
        return JsonObject(base)
    }

    fun applyRaw(targetJson: String, patchJson: String, json: Json = DefaultJson): String {
        val targetElement = json.parseToJsonElement(targetJson)
        val patchElement = json.parseToJsonElement(patchJson)
        return json.encodeToString(JsonElement.serializer(), apply(targetElement, patchElement))
    }

    private val DefaultJson = Json
}
