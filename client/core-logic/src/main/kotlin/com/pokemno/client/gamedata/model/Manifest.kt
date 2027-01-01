package com.pokemno.client.gamedata.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class Manifest(
    @SerialName("catalog_version") val catalogVersion: String = "",
    @SerialName("pbh_commit") val pbhCommit: String = "",
    @SerialName("generated_at") val generatedAt: String = "",
    val files: Map<String, String> = emptyMap(),
)
