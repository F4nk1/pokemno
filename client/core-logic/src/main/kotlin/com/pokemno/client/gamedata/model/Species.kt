package com.pokemno.client.gamedata.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class EvolutionParam(
    val condition: Int = 0,
    val arg1: Int = 0,
    val arg2: Int = 0,
    val arg3: Int = 0,
)

@Serializable
data class Evolution(
    val method: Int = 0,
    val param: Int = 0,
    @SerialName("target_species") val targetSpecies: Int = 0,
    val params: List<EvolutionParam> = emptyList(),
)

@Serializable
data class LevelUpMove(
    val move: Int = 0,
    val level: Int = 0,
)

@Serializable
data class FormChange(
    val method: Int = 0,
    @SerialName("target_species") val targetSpecies: Int = 0,
    val param1: Int = 0,
    val param2: Int = 0,
    val param3: Int = 0,
    val param4: Int = 0,
)

@Serializable
data class SpeciesInfo(
    @SerialName("base_hp") val baseHp: Int = 0,
    @SerialName("base_attack") val baseAttack: Int = 0,
    @SerialName("base_defense") val baseDefense: Int = 0,
    @SerialName("base_speed") val baseSpeed: Int = 0,
    @SerialName("base_sp_attack") val baseSpAttack: Int = 0,
    @SerialName("base_sp_defense") val baseSpDefense: Int = 0,
    val types: List<Int> = emptyList(),
    @SerialName("catch_rate") val catchRate: Int = 0,
    @SerialName("force_tera_type") val forceTeraType: Int = 0,
    @SerialName("exp_yield") val expYield: Int = 0,
    @SerialName("ev_yield_hp") val evYieldHp: Int = 0,
    @SerialName("ev_yield_attack") val evYieldAttack: Int = 0,
    @SerialName("ev_yield_defense") val evYieldDefense: Int = 0,
    @SerialName("ev_yield_speed") val evYieldSpeed: Int = 0,
    @SerialName("ev_yield_sp_attack") val evYieldSpAttack: Int = 0,
    @SerialName("ev_yield_sp_defense") val evYieldSpDefense: Int = 0,
    @SerialName("item_common") val itemCommon: Int = 0,
    @SerialName("item_rare") val itemRare: Int = 0,
    @SerialName("gender_ratio") val genderRatio: Int = 0,
    @SerialName("egg_cycles") val eggCycles: Int = 0,
    val friendship: Int = 0,
    @SerialName("growth_rate") val growthRate: Int = 0,
    @SerialName("egg_groups") val eggGroups: List<Int> = emptyList(),
    val abilities: List<Int> = emptyList(),
    @SerialName("safari_zone_flee_rate") val safariZoneFleeRate: Int = 0,

    @SerialName("category_name") val categoryName: String = "",
    @SerialName("species_name") val speciesName: String = "",
    @SerialName("nat_dex_num") val natDexNum: Int = 0,
    val height: Int = 0,
    val weight: Int = 0,
    val description: String = "",
    @SerialName("body_color") val bodyColor: Int = 0,

    @SerialName("pokemon_jump_type") val pokemonJumpType: Int = 0,
    @SerialName("enemy_mon_elevation") val enemyMonElevation: Int = 0,

    @SerialName("is_restricted_legendary") val isRestrictedLegendary: Boolean = false,
    @SerialName("is_sub_legendary") val isSubLegendary: Boolean = false,
    @SerialName("is_mythical") val isMythical: Boolean = false,
    @SerialName("is_ultra_beast") val isUltraBeast: Boolean = false,
    @SerialName("is_paradox") val isParadox: Boolean = false,
    @SerialName("is_totem") val isTotem: Boolean = false,
    @SerialName("is_mega_evolution") val isMegaEvolution: Boolean = false,
    @SerialName("is_primal_reversion") val isPrimalReversion: Boolean = false,
    @SerialName("is_ultra_burst") val isUltraBurst: Boolean = false,
    @SerialName("is_gigantamax") val isGigantamax: Boolean = false,
    @SerialName("is_tera_form") val isTeraForm: Boolean = false,
    @SerialName("is_alolan_form") val isAlolanForm: Boolean = false,
    @SerialName("is_galarian_form") val isGalarianForm: Boolean = false,
    @SerialName("is_hisuian_form") val isHisuianForm: Boolean = false,
    @SerialName("is_paldean_form") val isPaldeanForm: Boolean = false,
    @SerialName("cannot_be_traded") val cannotBeTraded: Boolean = false,
    @SerialName("perfect_iv_count") val perfectIvCount: Int = 0,
    @SerialName("dex_force_required") val dexForceRequired: Boolean = false,
    @SerialName("teaching_type") val teachingType: Int = 0,
    @SerialName("is_frontier_banned") val isFrontierBanned: Boolean = false,
    @SerialName("is_sky_battle_banned") val isSkyBattleBanned: Boolean = false,
    @SerialName("egg_id") val eggId: Int = 0,

    @SerialName("level_up_learnset") val levelUpLearnset: List<LevelUpMove> = emptyList(),
    @SerialName("teachable_learnset") val teachableLearnset: List<Int> = emptyList(),
    @SerialName("egg_move_learnset") val eggMoveLearnset: List<Int> = emptyList(),
    val evolutions: List<Evolution> = emptyList(),
    @SerialName("form_species_ids") val formSpeciesIds: List<Int> = emptyList(),
    @SerialName("form_change_table") val formChangeTable: List<FormChange> = emptyList(),
)

@Serializable
data class AbilityInfo(
    val name: String = "",
    val description: String = "",
    @SerialName("ai_rating") val aiRating: Int = 0,
    @SerialName("cant_be_copied") val cantBeCopied: Boolean = false,
    @SerialName("cant_be_swapped") val cantBeSwapped: Boolean = false,
    @SerialName("cant_be_traced") val cantBeTraced: Boolean = false,
    @SerialName("cant_be_suppressed") val cantBeSuppressed: Boolean = false,
    @SerialName("cant_be_overwritten") val cantBeOverwritten: Boolean = false,
    val breakable: Boolean = false,
    @SerialName("fails_on_imposter") val failsOnImposter: Boolean = false,
)

@Serializable
data class NatureInfo(
    val name: String = "",
    @SerialName("stat_up") val statUp: Int = 0,
    @SerialName("stat_down") val statDown: Int = 0,
    @SerialName("battle_palace_percents") val battlePalacePercents: List<Int> = emptyList(),
    @SerialName("battle_palace_flavor_text") val battlePalaceFlavorText: Int = 0,
    @SerialName("battle_palace_smokescreen") val battlePalaceSmokescreen: Int = 0,
    @SerialName("nature_girl_message") val natureGirlMessage: String = "",
)

@Serializable
data class Fusion(
    @SerialName("fusion_storage_index") val fusionStorageIndex: Int = 0,
    @SerialName("item_id") val itemId: Int = 0,
    @SerialName("target_species_1") val targetSpecies1: Int = 0,
    @SerialName("target_species_2") val targetSpecies2: Int = 0,
    @SerialName("fusing_into_mon") val fusingIntoMon: Int = 0,
    @SerialName("fusion_move") val fusionMove: Int = 0,
    @SerialName("extra_move_handling") val extraMoveHandling: Int = 0,
)

@Serializable
data class PokedexOrders(
    val alphabetical: List<Int> = emptyList(),
    val weight: List<Int> = emptyList(),
    val height: List<Int> = emptyList(),
)
