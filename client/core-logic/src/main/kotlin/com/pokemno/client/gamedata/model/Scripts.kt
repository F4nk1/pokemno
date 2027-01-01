package com.pokemno.client.gamedata.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/**
 * Mirrors data/scripts/strings.json produced by tools/pbh-catalog.
 * Allows the client to resolve overworld dialogue string IDs sent by the backend scriptvm.
 */
@Serializable
data class ScriptStringsBundle(
    @SerialName("format_version") val formatVersion: Int = 0,
    val strings: List<String> = emptyList(),
    val labels: Map<String, Int> = emptyMap(),
)
