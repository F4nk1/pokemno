package com.pokemno.client.gamedata.model

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class BattleMoveEffect(
    @SerialName("battle_script") val battleScript: String = "",
    @SerialName("battle_tv_score") val battleTvScore: Int = 0,
    @SerialName("battle_factory_style") val battleFactoryStyle: Int = 0,
    @SerialName("encourage_encore") val encourageEncore: Boolean = false,
    @SerialName("two_turn_effect") val twoTurnEffect: Boolean = false,
    @SerialName("semi_invulnerable_effect") val semiInvulnerableEffect: Boolean = false,
    @SerialName("uses_protect_counter") val usesProtectCounter: Boolean = false,
)

@Serializable
data class AdditionalEffect(
    @SerialName("move_effect") val moveEffect: Int = 0,
    val self: Boolean = false,
    @SerialName("only_if_target_raised_stats") val onlyIfTargetRaisedStats: Boolean = false,
    @SerialName("on_charge_turn_only") val onChargeTurnOnly: Boolean = false,
    @SerialName("sheer_force_override") val sheerForceOverride: Boolean = false,
    @SerialName("pre_attack_effect") val preAttackEffect: Boolean = false,
    @SerialName("wrapped_string") val wrappedString: Int = 0,
    val chance: Int = 0,
)

@Serializable
data class ZMoveData(
    val effect: Int = 0,
    @SerialName("power_override") val powerOverride: Int = 0,
)

@Serializable
data class TwoTurnAttackArg(
    @SerialName("string_id") val stringId: Int = 0,
    val status: Int = 0,
    val weather: Int = 0,
)

@Serializable
data class SpeciesPowerOverrideArg(
    val species: Int = 0,
    val power: Int = 0,
    @SerialName("num_of_hits") val numOfHits: Int = 0,
)

@Serializable
data class ReflectDamageArg(
    @SerialName("damage_percent") val damagePercent: Int = 0,
    @SerialName("damage_categories") val damageCategories: Int = 0,
)

@Serializable
data class TerrainBoostArg(
    val terrain: Int = 0,
    val percent: Int = 0,
    @SerialName("ground_check") val groundCheck: Int = 0,
    @SerialName("hits_both_foes") val hitsBothFoes: Boolean = false,
)

@Serializable
data class MoveArgument(
    @SerialName("two_turn_attack") val twoTurnAttack: TwoTurnAttackArg? = null,
    @SerialName("species_power_override") val speciesPowerOverride: SpeciesPowerOverrideArg? = null,
    @SerialName("reflect_damage") val reflectDamage: ReflectDamageArg? = null,
    @SerialName("terrain_boost") val terrainBoost: TerrainBoostArg? = null,
    @SerialName("protect_method") val protectMethod: Int = 0,
    val status: Long = 0L,
    @SerialName("move_property") val moveProperty: Long = 0L,
    @SerialName("hold_effect") val holdEffect: Int = 0,
    val type: Int = 0,
    @SerialName("fixed_damage") val fixedDamage: Long = 0L,
    @SerialName("damage_percentage") val damagePercentage: Long = 0L,
    @SerialName("absorb_percentage") val absorbPercentage: Long = 0L,
    @SerialName("recoil_percentage") val recoilPercentage: Long = 0L,
    @SerialName("non_volatile_status") val nonVolatileStatus: Int = 0,
    @SerialName("overwrite_ability") val overwriteAbility: Int = 0,
    @SerialName("weather_type") val weatherType: Long = 0L,
)

@Serializable
data class MoveInfo(
    val name: String = "",
    val description: String = "",
    val effect: Int = 0,
    val type: Int = 0,
    val category: Int = 0,
    val power: Int = 0,
    val accuracy: Int = 0,
    val target: Int = 0,
    val pp: Int = 0,
    @SerialName("z_move") val zMove: ZMoveData = ZMoveData(),
    val priority: Int = 0,
    @SerialName("strike_count") val strikeCount: Int = 0,
    @SerialName("multi_hit") val multiHit: Boolean = false,
    val explosion: Boolean = false,
    @SerialName("critical_hit_stage") val criticalHitStage: Int = 0,
    @SerialName("always_critical_hit") val alwaysCriticalHit: Boolean = false,

    @SerialName("makes_contact") val makesContact: Boolean = false,
    @SerialName("ignores_protect") val ignoresProtect: Boolean = false,
    @SerialName("magic_coat_affected") val magicCoatAffected: Boolean = false,
    @SerialName("snatch_affected") val snatchAffected: Boolean = false,
    @SerialName("ignores_kings_rock") val ignoresKingsRock: Boolean = false,
    @SerialName("punching_move") val punchingMove: Boolean = false,
    @SerialName("biting_move") val bitingMove: Boolean = false,
    @SerialName("pulse_move") val pulseMove: Boolean = false,
    @SerialName("sound_move") val soundMove: Boolean = false,
    @SerialName("ballistic_move") val ballisticMove: Boolean = false,
    @SerialName("powder_move") val powderMove: Boolean = false,
    @SerialName("dance_move") val danceMove: Boolean = false,
    @SerialName("wind_move") val windMove: Boolean = false,
    @SerialName("slicing_move") val slicingMove: Boolean = false,
    @SerialName("healing_move") val healingMove: Boolean = false,
    @SerialName("minimize_double_damage") val minimizeDoubleDamage: Boolean = false,
    @SerialName("ignores_target_ability") val ignoresTargetAbility: Boolean = false,
    @SerialName("ignores_target_defense_evasion_stages") val ignoresTargetDefenseEvasionStages: Boolean = false,
    @SerialName("damages_underground") val damagesUnderground: Boolean = false,
    @SerialName("damages_underwater") val damagesUnderwater: Boolean = false,
    @SerialName("damages_airborne") val damagesAirborne: Boolean = false,
    @SerialName("damages_airborne_double_damage") val damagesAirborneDoubleDamage: Boolean = false,
    @SerialName("ignore_type_if_flying_and_ungrounded") val ignoreTypeIfFlyingAndUngrounded: Boolean = false,
    @SerialName("thaws_user") val thawsUser: Boolean = false,
    @SerialName("ignores_substitute") val ignoresSubstitute: Boolean = false,
    @SerialName("force_pressure") val forcePressure: Boolean = false,
    @SerialName("cant_use_twice") val cantUseTwice: Boolean = false,
    @SerialName("always_hits_in_rain") val alwaysHitsInRain: Boolean = false,
    @SerialName("accuracy_50_in_sun") val accuracy50InSun: Boolean = false,
    @SerialName("always_hits_in_hail_snow") val alwaysHitsInHailSnow: Boolean = false,
    @SerialName("always_hits_on_same_type") val alwaysHitsOnSameType: Boolean = false,
    @SerialName("no_affect_on_same_type_target") val noAffectOnSameTypeTarget: Boolean = false,
    @SerialName("acc_increase_by_ten_on_same_type") val accIncreaseByTenOnSameType: Boolean = false,

    @SerialName("gravity_banned") val gravityBanned: Boolean = false,
    @SerialName("mirror_move_banned") val mirrorMoveBanned: Boolean = false,
    @SerialName("me_first_banned") val meFirstBanned: Boolean = false,
    @SerialName("mimic_banned") val mimicBanned: Boolean = false,
    @SerialName("metronome_banned") val metronomeBanned: Boolean = false,
    @SerialName("copycat_banned") val copycatBanned: Boolean = false,
    @SerialName("assist_banned") val assistBanned: Boolean = false,
    @SerialName("sleep_talk_banned") val sleepTalkBanned: Boolean = false,
    @SerialName("instruct_banned") val instructBanned: Boolean = false,
    @SerialName("encore_banned") val encoreBanned: Boolean = false,
    @SerialName("parental_bond_banned") val parentalBondBanned: Boolean = false,
    @SerialName("sky_battle_banned") val skyBattleBanned: Boolean = false,
    @SerialName("sketch_banned") val sketchBanned: Boolean = false,
    @SerialName("damp_banned") val dampBanned: Boolean = false,

    @SerialName("valid_apprentice_move") val validApprenticeMove: Boolean = false,

    val argument: MoveArgument = MoveArgument(),
    @SerialName("additional_effects") val additionalEffects: List<AdditionalEffect> = emptyList(),

    @SerialName("contest_effect") val contestEffect: Int = 0,
    @SerialName("contest_category") val contestCategory: Int = 0,
    @SerialName("contest_combo_starter_id") val contestComboStarterId: Int = 0,
    @SerialName("contest_combo_moves") val contestComboMoves: List<Int> = emptyList(),

    @SerialName("battle_anim_script") val battleAnimScript: String = "",
)
