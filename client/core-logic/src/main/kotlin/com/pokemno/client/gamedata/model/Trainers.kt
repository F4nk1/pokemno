package com.pokemno.client.gamedata.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class TrainerMon(
    val nickname: String = "",
    val ev: List<Int> = emptyList(),
    val iv: Long = 0L,
    val moves: List<Int> = emptyList(),
    val species: Int = 0,
    @SerialName("held_item") val heldItem: Int = 0,
    val ability: Int = 0,
    @SerialName("lvl") val level: Int = 0,
    val ball: Int = 0,
    val friendship: Int = 0,
    val nature: Int = 0,
    val gender: Int = 0,
    @SerialName("is_shiny") val isShiny: Boolean = false,
    @SerialName("tera_type") val teraType: Int = 0,
    @SerialName("gigantamax_factor") val gigantamaxFactor: Boolean = false,
    @SerialName("should_use_dynamax") val shouldUseDynamax: Boolean = false,
    @SerialName("dynamax_level") val dynamaxLevel: Int = 0,
    val tags: Long = 0L,
)

@Serializable
data class StartingStatuses(
    @SerialName("electric_terrain") val electricTerrain: Boolean = false,
    @SerialName("electric_terrain_temporary") val electricTerrainTemporary: Boolean = false,
    @SerialName("misty_terrain") val mistyTerrain: Boolean = false,
    @SerialName("misty_terrain_temporary") val mistyTerrainTemporary: Boolean = false,
    @SerialName("grassy_terrain") val grassyTerrain: Boolean = false,
    @SerialName("grassy_terrain_temporary") val grassyTerrainTemporary: Boolean = false,
    @SerialName("psychic_terrain") val psychicTerrain: Boolean = false,
    @SerialName("psychic_terrain_temporary") val psychicTerrainTemporary: Boolean = false,
    @SerialName("trick_room") val trickRoom: Boolean = false,
    @SerialName("trick_room_temporary") val trickRoomTemporary: Boolean = false,
    @SerialName("magic_room") val magicRoom: Boolean = false,
    @SerialName("magic_room_temporary") val magicRoomTemporary: Boolean = false,
    @SerialName("wonder_room") val wonderRoom: Boolean = false,
    @SerialName("wonder_room_temporary") val wonderRoomTemporary: Boolean = false,
    @SerialName("tailwind_player") val tailwindPlayer: Boolean = false,
    @SerialName("tailwind_player_temporary") val tailwindPlayerTemporary: Boolean = false,
    @SerialName("tailwind_opponent") val tailwindOpponent: Boolean = false,
    @SerialName("tailwind_opponent_temporary") val tailwindOpponentTemporary: Boolean = false,
    @SerialName("rainbow_player") val rainbowPlayer: Boolean = false,
    @SerialName("rainbow_player_temporary") val rainbowPlayerTemporary: Boolean = false,
    @SerialName("rainbow_opponent") val rainbowOpponent: Boolean = false,
    @SerialName("rainbow_opponent_temporary") val rainbowOpponentTemporary: Boolean = false,
    @SerialName("sea_of_fire_player") val seaOfFirePlayer: Boolean = false,
    @SerialName("sea_of_fire_player_temporary") val seaOfFirePlayerTemporary: Boolean = false,
    @SerialName("sea_of_fire_opponent") val seaOfFireOpponent: Boolean = false,
    @SerialName("sea_of_fire_opponent_temporary") val seaOfFireOpponentTemporary: Boolean = false,
    @SerialName("swamp_player") val swampPlayer: Boolean = false,
    @SerialName("swamp_player_temporary") val swampPlayerTemporary: Boolean = false,
    @SerialName("swamp_opponent") val swampOpponent: Boolean = false,
    @SerialName("swamp_opponent_temporary") val swampOpponentTemporary: Boolean = false,
    @SerialName("spikes_player_l1") val spikesPlayerL1: Boolean = false,
    @SerialName("spikes_player_l2") val spikesPlayerL2: Boolean = false,
    @SerialName("spikes_player_l3") val spikesPlayerL3: Boolean = false,
    @SerialName("spikes_opponent_l1") val spikesOpponentL1: Boolean = false,
    @SerialName("spikes_opponent_l2") val spikesOpponentL2: Boolean = false,
    @SerialName("spikes_opponent_l3") val spikesOpponentL3: Boolean = false,
    @SerialName("toxic_spikes_player_l1") val toxicSpikesPlayerL1: Boolean = false,
    @SerialName("toxic_spikes_player_l2") val toxicSpikesPlayerL2: Boolean = false,
    @SerialName("toxic_spikes_opponent_l1") val toxicSpikesOpponentL1: Boolean = false,
    @SerialName("toxic_spikes_opponent_l2") val toxicSpikesOpponentL2: Boolean = false,
    @SerialName("sticky_web_player") val stickyWebPlayer: Boolean = false,
    @SerialName("sticky_web_opponent") val stickyWebOpponent: Boolean = false,
    @SerialName("stealth_rock_player") val stealthRockPlayer: Boolean = false,
    @SerialName("stealth_rock_opponent") val stealthRockOpponent: Boolean = false,
    @SerialName("sharp_steel_player") val sharpSteelPlayer: Boolean = false,
    @SerialName("sharp_steel_opponent") val sharpSteelOpponent: Boolean = false,
)

@Serializable
data class Trainer(
    @SerialName("ai_flags") val aiFlags: Long = 0L,
    val party: List<TrainerMon> = emptyList(),
    val items: List<Int> = emptyList(),
    @SerialName("starting_status") val startingStatus: StartingStatuses = StartingStatuses(),
    @SerialName("trainer_class") val trainerClass: Int = 0,
    @SerialName("encounter_music") val encounterMusic: Int = 0,
    val gender: Int = 0,
    @SerialName("trainer_pic") val trainerPic: Int = 0,
    @SerialName("trainer_name") val trainerName: String = "",
    @SerialName("battle_type") val battleType: Int = 0,
    @SerialName("mugshot_color") val mugshotColor: Int = 0,
    @SerialName("party_size") val partySize: Int = 0,
    @SerialName("pool_size") val poolSize: Int = 0,
    @SerialName("pool_rule_index") val poolRuleIndex: Int = 0,
    @SerialName("pool_pick_index") val poolPickIndex: Int = 0,
    @SerialName("pool_prune_index") val poolPruneIndex: Int = 0,
    @SerialName("override_trainer") val overrideTrainer: Int = 0,
    @SerialName("trainer_back_pic") val trainerBackPic: Int = 0,
)

@Serializable
data class TrainerClass(
    val name: String = "",
    val money: Int = 0,
    val ball: Int = 0,
)

@Serializable
data class TypeInfo(
    val name: String = "",
    val generic: String = "",
    @SerialName("z_move") val zMove: Int = 0,
    @SerialName("max_move") val maxMove: Int = 0,
    @SerialName("damage_category") val damageCategory: Int = 0,
    @SerialName("is_special_case_type") val isSpecialCaseType: Boolean = false,
    @SerialName("is_hidden_power_type") val isHiddenPowerType: Boolean = false,
)

@Serializable
data class FollowerMsgInfo(
    val text: String = "",
    val script: String = "",
)

@Serializable
data class FollowerMessagePool(
    val messages: List<FollowerMsgInfo> = emptyList(),
    val script: String = "",
)
