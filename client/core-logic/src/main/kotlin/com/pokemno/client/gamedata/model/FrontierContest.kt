package com.pokemno.client.gamedata.model

import kotlinx.serialization.KSerializer
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.descriptors.SerialDescriptor
import kotlinx.serialization.encoding.Decoder
import kotlinx.serialization.encoding.Encoder
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonDecoder
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.int
import java.util.Base64

/**
 * Decodes Go `[]uint8` (or `[]NamedUint8`) fields serialized as Base64 strings by Go's encoding/json,
 * while also accepting plain JSON integer arrays for manual fixtures or overrides.
 */
object GoUint8ListSerializer : KSerializer<List<Int>> {
    private val delegate = ListSerializer(Int.serializer())
    override val descriptor: SerialDescriptor = delegate.descriptor

    override fun deserialize(decoder: Decoder): List<Int> {
        val jsonDecoder = decoder as? JsonDecoder ?: return delegate.deserialize(decoder)
        return when (val element = jsonDecoder.decodeJsonElement()) {
            is JsonPrimitive -> {
                if (!element.isString) {
                    error("Expected Base64 string or int array for uint8 slice, got $element")
                }
                val raw = element.content
                if (raw.isEmpty()) emptyList() else Base64.getDecoder().decode(raw).map { it.toInt() and 0xFF }
            }
            is JsonArray -> element.map { it.jsonPrimitiveInt() }
            else -> error("Expected Base64 string or int array for uint8 slice, got $element")
        }
    }

    override fun serialize(encoder: Encoder, value: List<Int>) {
        val bytes = ByteArray(value.size) { i -> (value[i] and 0xFF).toByte() }
        encoder.encodeString(Base64.getEncoder().encodeToString(bytes))
    }

    private fun kotlinx.serialization.json.JsonElement.jsonPrimitiveInt(): Int =
        (this as JsonPrimitive).int
}

@Serializable
data class ContestEffectInfo(
    @SerialName("effect_type") val effectType: Int = 0,
    val appeal: Int = 0,
    val jam: Int = 0,
    val description: String = "",
    val function: String = "",
)

@Serializable
data class ContestOpponent(
    val species: Int = 0,
    val nickname: String = "",
    @SerialName("trainer_name") val trainerName: String = "",
    @SerialName("trainer_gfx_id") val trainerGfxId: Int = 0,
    @SerialName("ai_flags") val aiFlags: Long = 0L,
    @SerialName("which_rank") val whichRank: Int = 0,
    @SerialName("ai_pool_cool") val aiPoolCool: Boolean = false,
    @SerialName("ai_pool_beauty") val aiPoolBeauty: Boolean = false,
    @SerialName("ai_pool_cute") val aiPoolCute: Boolean = false,
    @SerialName("ai_pool_smart") val aiPoolSmart: Boolean = false,
    @SerialName("ai_pool_tough") val aiPoolTough: Boolean = false,
    val moves: List<Int> = emptyList(),
    val cool: Int = 0,
    val beauty: Int = 0,
    val cute: Int = 0,
    val smart: Int = 0,
    val tough: Int = 0,
    val sheen: Int = 0,
    @SerialName("highest_rank") val highestRank: Int = 0,
    @SerialName("game_cleared") val gameCleared: Boolean = false,
    @SerialName("is_shiny") val isShiny: Boolean = false,
    val personality: Long = 0L,
    @SerialName("ot_id") val otId: Long = 0L,
    val filter: Int = 0,
)

@Serializable
data class ContestWinnerDefault(
    val personality: Long = 0L,
    @SerialName("ot_id") val otId: Long = 0L,
    val species: Int = 0,
    @SerialName("contest_category") val contestCategory: Int = 0,
    @SerialName("mon_name") val monName: String = "",
    @SerialName("trainer_name") val trainerName: String = "",
    @SerialName("contest_rank") val contestRank: Int = 0,
    @SerialName("is_shiny") val isShiny: Boolean = false,
)

@Serializable
data class BattleFrontierTrainer(
    @SerialName("facility_class") val facilityClass: Int = 0,
    @SerialName("trainer_name") val trainerName: String = "",
    @SerialName("speech_before") val speechBefore: List<Int> = emptyList(),
    @SerialName("speech_win") val speechWin: List<Int> = emptyList(),
    @SerialName("speech_lose") val speechLose: List<Int> = emptyList(),
    @SerialName("mon_set") val monSet: List<Int> = emptyList(),
)

@Serializable
data class ApprenticeTrainer(
    val id: Int = 0,
    val names: List<String> = emptyList(),
    @SerialName("ot_id") val otId: Int = 0,
    @SerialName("facility_class") val facilityClass: Int = 0,
    val species: List<Int> = emptyList(),
    @SerialName("speech_lost") val speechLost: List<Int> = emptyList(),
)

@Serializable
data class BattleTentCatalog(
    @SerialName("slateport_trainers") val slateportTrainers: List<BattleFrontierTrainer> = emptyList(),
    @SerialName("slateport_mons") val slateportMons: List<TrainerMon> = emptyList(),
    @SerialName("verdanturf_trainers") val verdanturfTrainers: List<BattleFrontierTrainer> = emptyList(),
    @SerialName("verdanturf_mons") val verdanturfMons: List<TrainerMon> = emptyList(),
    @SerialName("fallarbor_trainers") val fallarborTrainers: List<BattleFrontierTrainer> = emptyList(),
    @SerialName("fallarbor_mons") val fallarborMons: List<TrainerMon> = emptyList(),
)

@Serializable
data class PyramidWildMon(
    val species: Int = 0,
    @SerialName("lvl") val level: Int = 0,
    @SerialName("ability_num") val abilityNum: Int = 0,
    val moves: List<Int> = emptyList(),
)

@Serializable
data class BattlePyramidRequirement(
    val type: Int = 0,
    val moves: List<Int> = emptyList(),
    val abilities: List<Int> = emptyList(),
    @SerialName("evo_items") val evoItems: List<Int> = emptyList(),
)

@Serializable
data class PyramidWildCatalog(
    @SerialName("level_50_rounds") val level50Rounds: List<List<PyramidWildMon>> = emptyList(),
    @SerialName("open_level_rounds") val openLevelRounds: List<List<PyramidWildMon>> = emptyList(),
    val requirements: List<BattlePyramidRequirement> = emptyList(),
)

@Serializable
data class TrainerHillMon(
    val species: Int = 0,
    @SerialName("held_item") val heldItem: Int = 0,
    val moves: List<Int> = emptyList(),
    val level: Int = 0,
    @SerialName("pp_bonuses") val ppBonuses: Int = 0,
    val evs: List<Int> = emptyList(),
    @SerialName("ot_id") val otId: Long = 0L,
    val ivs: List<Int> = emptyList(),
    @SerialName("ability_num") val abilityNum: Int = 0,
    val personality: Long = 0L,
    val nickname: String = "",
    val friendship: Int = 0,
)

@Serializable
data class TrainerHillTrainer(
    val name: String = "",
    @SerialName("facility_class") val facilityClass: Int = 0,
    @SerialName("speech_before") val speechBefore: List<Int> = emptyList(),
    @SerialName("speech_win") val speechWin: List<Int> = emptyList(),
    @SerialName("speech_lose") val speechLose: List<Int> = emptyList(),
    @SerialName("speech_after") val speechAfter: List<Int> = emptyList(),
    val mons: List<TrainerHillMon> = emptyList(),
)

@Serializable
data class TrainerHillFloorMap(
    @SerialName("metatile_data") val metatileDataB64: String = "",
    @SerialName("collision_data") val collisionData: List<Int> = emptyList(),
    @SerialName("trainer_coords") val trainerCoords: List<Int> = emptyList(),
    @SerialName("trainer_directions") val trainerDirections: Int = 0,
    @SerialName("trainer_ranges") val trainerRanges: Int = 0,
) {
    fun decodeMetatileData(): ByteArray =
        if (metatileDataB64.isEmpty()) ByteArray(0) else Base64.getDecoder().decode(metatileDataB64)
}

@Serializable
data class TrainerHillFloor(
    @SerialName("trainer_num_1") val trainerNum1: Int = 0,
    @SerialName("trainer_num_2") val trainerNum2: Int = 0,
    val trainers: List<TrainerHillTrainer> = emptyList(),
    val map: TrainerHillFloorMap = TrainerHillFloorMap(),
)

@Serializable
data class TrainerHillModeData(
    val mode: Int = 0,
    @SerialName("num_trainers") val numTrainers: Int = 0,
    @SerialName("num_floors") val numFloors: Int = 0,
    val checksum: Long = 0L,
    val floors: List<TrainerHillFloor> = emptyList(),
)

@Serializable
data class FrontierExchangeCornerCatalog(
    @Serializable(with = GoUint8ListSerializer::class)
    @SerialName("decor_1") val decor1: List<Int> = emptyList(),
    @Serializable(with = GoUint8ListSerializer::class)
    @SerialName("decor_2") val decor2: List<Int> = emptyList(),
    val vitamins: List<Int> = emptyList(),
    @SerialName("hold_items") val holdItems: List<Int> = emptyList(),
)
