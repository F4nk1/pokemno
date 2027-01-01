package com.pokemno.client.gamedata.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class ItemInfo(
    val price: Long = 0L,
    @SerialName("secondary_id") val secondaryId: Int = 0,
    @SerialName("field_use_func") val fieldUseFunc: String = "",
    val description: String = "",
    val effect: String = "",
    val name: String = "",
    @SerialName("plural_name") val pluralName: String = "",
    @SerialName("hold_effect") val holdEffect: Int = 0,
    @SerialName("hold_effect_param") val holdEffectParam: Int = 0,
    val importance: Int = 0,
    @SerialName("not_consumed") val notConsumed: Boolean = false,
    val pocket: Int = 0,
    @SerialName("sort_type") val sortType: Int = 0,
    val type: Int = 0,
    @SerialName("battle_usage") val battleUsage: Int = 0,
    @SerialName("fling_power") val flingPower: Int = 0,
)

@Serializable
data class HoldEffectInfo(
    @SerialName("on_switch_in") val onSwitchIn: Boolean = false,
    @SerialName("mirror_herb") val mirrorHerb: Boolean = false,
    @SerialName("white_herb") val whiteHerb: Boolean = false,
    @SerialName("white_herb_end_turn") val whiteHerbEndTurn: Boolean = false,
    @SerialName("on_status_change") val onStatusChange: Boolean = false,
    @SerialName("on_hp_threshold") val onHpThreshold: Boolean = false,
    @SerialName("kee_maranga_berry") val keeMarangaBerry: Boolean = false,
    @SerialName("mental_herb") val mentalHerb: Boolean = false,
    @SerialName("on_target_after_hit") val onTargetAfterHit: Boolean = false,
    @SerialName("on_attacker_after_hit") val onAttackerAfterHit: Boolean = false,
    @SerialName("life_orb_shell_bell") val lifeOrbShellBell: Boolean = false,
    val leftovers: Boolean = false,
    val orbs: Boolean = false,
    @SerialName("on_effect") val onEffect: Boolean = false,
    @SerialName("on_fling") val onFling: Boolean = false,
    @SerialName("booster_energy") val boosterEnergy: Boolean = false,
)

@Serializable
data class BerryInfo(
    val name: String = "",
    val firmness: Int = 0,
    val color: Int = 0,
    val size: Int = 0,
    @SerialName("weeds_bonus") val weedsBonus: Int = 0,
    @SerialName("pests_bonus") val pestsBonus: Int = 0,
    @SerialName("max_yield") val maxYield: Int = 0,
    @SerialName("min_yield") val minYield: Int = 0,
    @SerialName("water_bonus") val waterBonus: Int = 0,
    @SerialName("description_1") val description1: String = "",
    @SerialName("description_2") val description2: String = "",
    @SerialName("growth_duration") val growthDuration: Int = 0,
    val spicy: Int = 0,
    val dry: Int = 0,
    val sweet: Int = 0,
    val bitter: Int = 0,
    val sour: Int = 0,
    val smoothness: Int = 0,
    @SerialName("drain_rate") val drainRate: Int = 0,
)

@Serializable
data class ApricornTree(
    val minimum: Int = 0,
    val maximum: Int = 0,
    @SerialName("apricorn_type") val apricornType: Int = 0,
)
