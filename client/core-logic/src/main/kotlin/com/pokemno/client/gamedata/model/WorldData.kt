package com.pokemno.client.gamedata.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class WildPokemon(
    @SerialName("min_level") val minLevel: Int = 0,
    @SerialName("max_level") val maxLevel: Int = 0,
    val species: Int = 0,
)

@Serializable
data class WildPokemonInfo(
    @SerialName("encounter_rate") val encounterRate: Int = 0,
    @SerialName("wild_pokemon") val wildPokemon: List<WildPokemon> = emptyList(),
)

@Serializable
data class WildEncounterTypes(
    @SerialName("land_mons_info") val landMonsInfo: WildPokemonInfo? = null,
    @SerialName("water_mons_info") val waterMonsInfo: WildPokemonInfo? = null,
    @SerialName("rock_smash_mons_info") val rockSmashMonsInfo: WildPokemonInfo? = null,
    @SerialName("fishing_mons_info") val fishingMonsInfo: WildPokemonInfo? = null,
    @SerialName("headbutt_mons_info") val headbuttMonsInfo: WildPokemonInfo? = null,
    @SerialName("hidden_mons_info") val hiddenMonsInfo: WildPokemonInfo? = null,
)

@Serializable
data class WildPokemonHeader(
    @SerialName("map_group") val mapGroup: Int = 0,
    @SerialName("map_num") val mapNum: Int = 0,
    @SerialName("encounter_types") val encounterTypes: List<WildEncounterTypes> = emptyList(),
)

@Serializable
data class HealLocation(
    val id: String = "",
    val map: String = "",
    @SerialName("map_group") val mapGroup: Int = 0,
    @SerialName("map_num") val mapNum: Int = 0,
    val x: Int = 0,
    val y: Int = 0,
    @SerialName("respawn_map") val respawnMap: String = "",
    @SerialName("respawn_npc") val respawnNpc: String = "",
    @SerialName("respawn_x") val respawnX: Int = 0,
    @SerialName("respawn_y") val respawnY: Int = 0,
)

@Serializable
data class Decoration(
    val id: Int = 0,
    val name: String = "",
    val permission: Int = 0,
    val shape: Int = 0,
    val category: Int = 0,
    val price: Int = 0,
    val description: String = "",
)

@Serializable
data class BattleEnvironmentInfo(
    val name: String = "",
    @SerialName("nature_power") val naturePower: Int = 0,
    @SerialName("secret_power_effect") val secretPowerEffect: Int = 0,
    @SerialName("camouflage_type") val camouflageType: Int = 0,
)

@Serializable
data class PoolRules(
    @SerialName("species_clause") val speciesClause: Boolean = false,
    @SerialName("exclude_forms") val excludeForms: Boolean = false,
    @SerialName("item_clause") val itemClause: Boolean = false,
    @SerialName("item_clause_exclusions") val itemClauseExclusions: Boolean = false,
    @SerialName("mega_stone_clause") val megaStoneClause: Boolean = false,
    @SerialName("z_crystal_clause") val zCrystalClause: Boolean = false,
    @SerialName("tag_max_members") val tagMaxMembers: List<Int> = emptyList(),
    @SerialName("tag_required") val tagRequired: List<Boolean> = emptyList(),
)

@Serializable
data class MapConnection(
    val map: String = "",
    val offset: Int = 0,
    val direction: String = "",
)

@Serializable
data class ObjectEventTemplate(
    @SerialName("local_id") val localId: String = "",
    val type: String = "",
    @SerialName("graphics_id") val graphicsId: String = "",
    val x: Int = 0,
    val y: Int = 0,
    val elevation: Int = 0,
    @SerialName("movement_type") val movementType: String = "",
    @SerialName("movement_range_x") val movementRangeX: Int = 0,
    @SerialName("movement_range_y") val movementRangeY: Int = 0,
    @SerialName("trainer_type") val trainerType: String = "",
    @SerialName("trainer_sight_or_berry_tree_id") val trainerSightBerry: String = "",
    val script: String = "",
    val flag: String = "",
    @SerialName("target_local_id") val targetLocalId: String = "",
    @SerialName("target_map") val targetMap: String = "",
)

@Serializable
data class WarpEvent(
    @SerialName("warp_id") val warpId: String = "",
    val x: Int = 0,
    val y: Int = 0,
    val elevation: Int = 0,
    @SerialName("dest_map") val destMap: String = "",
    @SerialName("dest_warp_id") val destWarpId: String = "",
)

@Serializable
data class CoordEvent(
    val type: String = "",
    val x: Int = 0,
    val y: Int = 0,
    val elevation: Int = 0,
    @SerialName("var") val varName: String = "",
    @SerialName("var_value") val varValue: String = "",
    val script: String = "",
    val weather: String = "",
)

@Serializable
data class BgEvent(
    val type: String = "",
    val x: Int = 0,
    val y: Int = 0,
    val elevation: Int = 0,
    @SerialName("player_facing_dir") val playerFacingDir: String = "",
    val script: String = "",
    val item: String = "",
    val flag: String = "",
    @SerialName("secret_base_id") val secretBaseId: String = "",
)

@Serializable
data class MapHeader(
    val id: String = "",
    @SerialName("map_id") val mapId: Int = 0,
    val group: Int = 0,
    val num: Int = 0,
    val name: String = "",
    val layout: String = "",
    @SerialName("layout_id") val layoutId: Int = 0,
    val music: String = "",
    @SerialName("region_map_section") val regionMapSection: String = "",
    @SerialName("map_sec_id") val mapSecId: Int = 0,
    @SerialName("requires_flash") val requiresFlash: Boolean = false,
    val weather: String = "",
    @SerialName("map_type") val mapType: String = "",
    @SerialName("allow_cycling") val allowCycling: Boolean = false,
    @SerialName("allow_escaping") val allowEscaping: Boolean = false,
    @SerialName("allow_running") val allowRunning: Boolean = false,
    @SerialName("show_map_name") val showMapName: Boolean = false,
    @SerialName("battle_scene") val battleScene: String = "",
    val connections: List<MapConnection> = emptyList(),
    @SerialName("object_events") val objectEvents: List<ObjectEventTemplate> = emptyList(),
    @SerialName("warp_events") val warpEvents: List<WarpEvent> = emptyList(),
    @SerialName("coord_events") val coordEvents: List<CoordEvent> = emptyList(),
    @SerialName("bg_events") val bgEvents: List<BgEvent> = emptyList(),
)

@Serializable
data class MapLayout(
    val id: String = "",
    @SerialName("layout_id") val layoutId: Int = 0,
    val name: String = "",
    val width: Int = 0,
    val height: Int = 0,
    @SerialName("border_width") val borderWidth: Int = 0,
    @SerialName("border_height") val borderHeight: Int = 0,
    @SerialName("primary_tileset") val primaryTileset: String = "",
    @SerialName("secondary_tileset") val secondaryTileset: String = "",
    val border: List<Int> = emptyList(),
    val blockdata: List<Int> = emptyList(),
)

@Serializable
data class Tileset(
    val name: String = "",
    @SerialName("is_secondary") val isSecondary: Boolean = false,
    @SerialName("metatile_attributes") val metatileAttributes: List<Int> = emptyList(),
)

@Serializable
data class RegionMapSection(
    val id: String = "",
    @SerialName("map_sec") val mapSec: Int = 0,
    val name: String = "",
    val x: Int = 0,
    val y: Int = 0,
    val width: Int = 0,
    val height: Int = 0,
)

@Serializable
data class RegionMapData(
    val sections: List<RegionMapSection> = emptyList(),
    @SerialName("hoenn_grid") val hoennGrid: List<List<Int>> = emptyList(),
)

@Serializable
data class MultichoiceList(
    val id: String = "",
    val options: List<String> = emptyList(),
)

@Serializable
data class EasyChatGroupData(
    val id: String = "",
    val name: String = "",
    @SerialName("num_words") val numWords: Int = 0,
    @SerialName("num_enabled_words") val numEnabledWords: Int = 0,
    val symbols: List<String> = emptyList(),
    val words: List<String> = emptyList(),
)

@Serializable
data class LilycoveContestLady(
    val category: String = "",
    val species: String = "",
    @SerialName("mon_name") val monName: String = "",
    @SerialName("category_name") val categoryName: String = "",
)

@Serializable
data class LilycoveQuizQuestion(
    val question: List<String> = emptyList(),
    val answer: String = "",
    val prize: String = "",
)

@Serializable
data class LilycoveFavorRequest(
    val request: String = "",
    @SerialName("accepted_items") val acceptedItems: List<String> = emptyList(),
    val prize: String = "",
)

@Serializable
data class LilycoveLadyData(
    val contest: List<LilycoveContestLady> = emptyList(),
    val quizzes: List<LilycoveQuizQuestion> = emptyList(),
    val favors: List<LilycoveFavorRequest> = emptyList(),
)

@Serializable
data class MatchCallDirectoryEntry(
    @SerialName("header_id") val headerId: String = "",
    val symbol: String = "",
    val type: String = "",
    @SerialName("map_sec") val mapSec: String = "",
    val flag: String = "",
    val name: String = "",
    val desc: String = "",
)

@Serializable
data class InGameTrade(
    val nickname: String = "",
    val species: Int = 0,
    val ivs: List<Int> = emptyList(),
    @SerialName("ability_num") val abilityNum: Int = 0,
    @SerialName("ot_id") val otId: Long = 0L,
    val conditions: List<Int> = emptyList(),
    val personality: Long = 0L,
    @SerialName("held_item") val heldItem: Int = 0,
    @SerialName("mail_num") val mailNum: Int = 0,
    @SerialName("ot_name") val otName: String = "",
    @SerialName("ot_gender") val otGender: Int = 0,
    val sheen: Int = 0,
    @SerialName("requested_species") val requestedSpecies: Int = 0,
)

@Serializable
data class InGameTradesCatalog(
    val trades: List<InGameTrade> = emptyList(),
    val mail: List<List<Int>> = emptyList(),
)
