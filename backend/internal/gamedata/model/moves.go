// PBH Ref: include/move.h, include/contest_effect.h

package model

import "github.com/F4nk1/pokemno/backend/internal/constants"

// MaxComboMoves es la cantidad máxima de movimientos combo en concursos (PBH: MAX_COMBO_MOVES en include/contest_effect.h).
const MaxComboMoves = 17

// BattleMoveEffect define metadatos de un efecto de movimiento (PBH: struct BattleMoveEffect).
type BattleMoveEffect struct {
	BattleScript           string                 `json:"battle_script,omitempty"`
	BattleTVScore          uint8                  `json:"battle_tv_score,omitempty"`
	BattleFactoryStyle     constants.FactoryStyle `json:"battle_factory_style,omitempty"`
	EncourageEncore        bool                   `json:"encourage_encore,omitempty"`
	TwoTurnEffect          bool                   `json:"two_turn_effect,omitempty"`
	SemiInvulnerableEffect bool                   `json:"semi_invulnerable_effect,omitempty"`
	UsesProtectCounter     bool                   `json:"uses_protect_counter,omitempty"`
}

// AdditionalEffect define un efecto primario o secundario adicional de un movimiento (PBH: struct AdditionalEffect).
type AdditionalEffect struct {
	MoveEffect              constants.MoveEffect      `json:"move_effect"`
	Self                    bool                      `json:"self,omitempty"`
	OnlyIfTargetRaisedStats bool                      `json:"only_if_target_raised_stats,omitempty"`
	OnChargeTurnOnly        bool                      `json:"on_charge_turn_only,omitempty"`
	SheerForceOverride      bool                      `json:"sheer_force_override,omitempty"`
	PreAttackEffect         bool                      `json:"pre_attack_effect,omitempty"`
	WrappedString           constants.WrappedStringID `json:"wrapped_string,omitempty"`
	Chance                  uint8                     `json:"chance,omitempty"` // 0 = efecto seguro (primario)
}

// ProtectType clasifica el alcance de protección (PBH: enum ProtectType).
type ProtectType uint8

const (
	ProtectTypeNone ProtectType = iota
	ProtectTypeSide
	ProtectTypeSingle
)

// ProtectMethod identifica la variante concreta de Protección (PBH: enum ProtectMethod).
type ProtectMethod uint8

const (
	ProtectNone ProtectMethod = iota
	ProtectNormal
	ProtectSpikyShield
	ProtectKingsShield
	ProtectBanefulBunker
	ProtectBurningBulwark
	ProtectObstruct
	ProtectSilkTrap
	ProtectMaxGuard
	ProtectWideGuard
	ProtectQuickGuard
	ProtectCraftyShield
	ProtectMatBlock
)

// TerrainGroundCheck indica qué combatiente debe estar tocando el suelo para un bono de terreno (PBH: enum TerrainGroundCheck).
type TerrainGroundCheck uint8

const (
	GroundCheckNone TerrainGroundCheck = iota
	GroundCheckUser
	GroundCheckTarget
)

// ZMoveData representa la unión zMove de struct MoveInfo.
type ZMoveData struct {
	Effect        constants.ZEffect `json:"effect,omitempty"`
	PowerOverride uint8             `json:"power_override,omitempty"`
}

// TwoTurnAttackArg agrupa los argumentos de un movimiento de dos turnos.
type TwoTurnAttackArg struct {
	StringID uint16 `json:"string_id,omitempty"`
	Status   uint16 `json:"status,omitempty"`
	Weather  uint16 `json:"weather,omitempty"`
}

// SpeciesPowerOverrideArg agrupa los argumentos de EFFECT_SPECIES_POWER_OVERRIDE.
type SpeciesPowerOverrideArg struct {
	Species   constants.SpeciesID `json:"species,omitempty"`
	Power     uint16              `json:"power,omitempty"`
	NumOfHits uint8               `json:"num_of_hits,omitempty"`
}

// ReflectDamageArg agrupa los argumentos de EFFECT_REFLECT_DAMAGE.
type ReflectDamageArg struct {
	DamagePercent    uint16 `json:"damage_percent,omitempty"`
	DamageCategories uint8  `json:"damage_categories,omitempty"`
}

// TerrainBoostArg agrupa los argumentos de EFFECT_TERRAIN_BOOST.
type TerrainBoostArg struct {
	Terrain      uint16             `json:"terrain,omitempty"`
	Percent      uint16             `json:"percent,omitempty"`
	GroundCheck  TerrainGroundCheck `json:"ground_check,omitempty"`
	HitsBothFoes bool               `json:"hits_both_foes,omitempty"`
}

// MoveArgument modela de forma tipada y serializable la unión argument de struct MoveInfo.
type MoveArgument struct {
	TwoTurnAttack        *TwoTurnAttackArg        `json:"two_turn_attack,omitempty"`
	SpeciesPowerOverride *SpeciesPowerOverrideArg `json:"species_power_override,omitempty"`
	ReflectDamage        *ReflectDamageArg        `json:"reflect_damage,omitempty"`
	TerrainBoost         *TerrainBoostArg         `json:"terrain_boost,omitempty"`
	ProtectMethod        ProtectMethod            `json:"protect_method,omitempty"`
	Status               uint32                   `json:"status,omitempty"`
	MoveProperty         uint32                   `json:"move_property,omitempty"`
	HoldEffect           constants.HoldEffect     `json:"hold_effect,omitempty"`
	Type                 constants.Type           `json:"type,omitempty"`
	FixedDamage          uint32                   `json:"fixed_damage,omitempty"`
	DamagePercentage     uint32                   `json:"damage_percentage,omitempty"`
	AbsorbPercentage     uint32                   `json:"absorb_percentage,omitempty"`
	RecoilPercentage     uint32                   `json:"recoil_percentage,omitempty"`
	NonVolatileStatus    constants.MoveEffect     `json:"non_volatile_status,omitempty"`
	OverwriteAbility     constants.Ability        `json:"overwrite_ability,omitempty"`
	WeatherType          uint32                   `json:"weather_type,omitempty"`
}

// MoveInfo define todos los datos de combate y concurso de un movimiento (PBH: struct MoveInfo).
// Nota de portado: battleAnimScript es un identificador opcional para sincronizar animaciones con el cliente.
type MoveInfo struct {
	Name              string                      `json:"name"`
	Description       string                      `json:"description,omitempty"`
	Effect            constants.BattleMoveEffects `json:"effect"`
	Type              constants.Type              `json:"type"`
	Category          constants.DamageCategory    `json:"category"`
	Power             uint16                      `json:"power,omitempty"`
	Accuracy          uint8                       `json:"accuracy,omitempty"`
	Target            constants.MoveTarget        `json:"target,omitempty"`
	PP                uint8                       `json:"pp,omitempty"`
	ZMove             ZMoveData                   `json:"z_move,omitempty"`
	Priority          int8                        `json:"priority,omitempty"`
	StrikeCount       uint8                       `json:"strike_count,omitempty"`
	MultiHit          bool                        `json:"multi_hit,omitempty"`
	Explosion         bool                        `json:"explosion,omitempty"`
	CriticalHitStage  uint8                       `json:"critical_hit_stage,omitempty"`
	AlwaysCriticalHit bool                        `json:"always_critical_hit,omitempty"`

	// Flags
	MakesContact                      bool `json:"makes_contact,omitempty"`
	IgnoresProtect                    bool `json:"ignores_protect,omitempty"`
	MagicCoatAffected                 bool `json:"magic_coat_affected,omitempty"`
	SnatchAffected                    bool `json:"snatch_affected,omitempty"`
	IgnoresKingsRock                  bool `json:"ignores_kings_rock,omitempty"`
	PunchingMove                      bool `json:"punching_move,omitempty"`
	BitingMove                        bool `json:"biting_move,omitempty"`
	PulseMove                         bool `json:"pulse_move,omitempty"`
	SoundMove                         bool `json:"sound_move,omitempty"`
	BallisticMove                     bool `json:"ballistic_move,omitempty"`
	PowderMove                        bool `json:"powder_move,omitempty"`
	DanceMove                         bool `json:"dance_move,omitempty"`
	WindMove                          bool `json:"wind_move,omitempty"`
	SlicingMove                       bool `json:"slicing_move,omitempty"`
	HealingMove                       bool `json:"healing_move,omitempty"`
	MinimizeDoubleDamage              bool `json:"minimize_double_damage,omitempty"`
	IgnoresTargetAbility              bool `json:"ignores_target_ability,omitempty"`
	IgnoresTargetDefenseEvasionStages bool `json:"ignores_target_defense_evasion_stages,omitempty"`
	DamagesUnderground                bool `json:"damages_underground,omitempty"`
	DamagesUnderwater                 bool `json:"damages_underwater,omitempty"`
	DamagesAirborne                   bool `json:"damages_airborne,omitempty"`
	DamagesAirborneDoubleDamage       bool `json:"damages_airborne_double_damage,omitempty"`
	IgnoreTypeIfFlyingAndUngrounded   bool `json:"ignore_type_if_flying_and_ungrounded,omitempty"`
	ThawsUser                         bool `json:"thaws_user,omitempty"`
	IgnoresSubstitute                 bool `json:"ignores_substitute,omitempty"`
	ForcePressure                     bool `json:"force_pressure,omitempty"`
	CantUseTwice                      bool `json:"cant_use_twice,omitempty"`
	AlwaysHitsInRain                  bool `json:"always_hits_in_rain,omitempty"`
	Accuracy50InSun                   bool `json:"accuracy_50_in_sun,omitempty"`
	AlwaysHitsInHailSnow              bool `json:"always_hits_in_hail_snow,omitempty"`
	AlwaysHitsOnSameType              bool `json:"always_hits_on_same_type,omitempty"`
	NoAffectOnSameTypeTarget          bool `json:"no_affect_on_same_type_target,omitempty"`
	AccIncreaseByTenOnSameType        bool `json:"acc_increase_by_ten_on_same_type,omitempty"`

	// Ban flags
	GravityBanned      bool `json:"gravity_banned,omitempty"`
	MirrorMoveBanned   bool `json:"mirror_move_banned,omitempty"`
	MeFirstBanned      bool `json:"me_first_banned,omitempty"`
	MimicBanned        bool `json:"mimic_banned,omitempty"`
	MetronomeBanned    bool `json:"metronome_banned,omitempty"`
	CopycatBanned      bool `json:"copycat_banned,omitempty"`
	AssistBanned       bool `json:"assist_banned,omitempty"`
	SleepTalkBanned    bool `json:"sleep_talk_banned,omitempty"`
	InstructBanned     bool `json:"instruct_banned,omitempty"`
	EncoreBanned       bool `json:"encore_banned,omitempty"`
	ParentalBondBanned bool `json:"parental_bond_banned,omitempty"`
	SkyBattleBanned    bool `json:"sky_battle_banned,omitempty"`
	SketchBanned       bool `json:"sketch_banned,omitempty"`
	DampBanned         bool `json:"damp_banned,omitempty"`

	// Other
	ValidApprenticeMove bool `json:"valid_apprentice_move,omitempty"`

	Argument          MoveArgument       `json:"argument,omitempty"`
	AdditionalEffects []AdditionalEffect `json:"additional_effects,omitempty"`

	// Contest parameters
	ContestEffect         constants.ContestEffectID       `json:"contest_effect,omitempty"`
	ContestCategory       constants.ContestCategory       `json:"contest_category,omitempty"`
	ContestComboStarterID constants.ContestComboStarter   `json:"contest_combo_starter_id,omitempty"`
	ContestComboMoves     []constants.ContestComboStarter `json:"contest_combo_moves,omitempty"`

	BattleAnimScript string `json:"battle_anim_script,omitempty"`
}
