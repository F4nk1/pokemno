// Extractor del dominio moves y move_effects
// (PBH: src/data/battle_move_effects.h -> data/moves/move_effects.json,
//       src/data/moves_info.h -> data/moves/gen_1..gen_9.json + special.json).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"strings"
)

type battleMoveEffectJSON struct {
	BattleScript           string `json:"battle_script,omitempty"`
	BattleTVScore          uint8  `json:"battle_tv_score,omitempty"`
	BattleFactoryStyle     uint8  `json:"battle_factory_style,omitempty"`
	EncourageEncore        bool   `json:"encourage_encore,omitempty"`
	TwoTurnEffect          bool   `json:"two_turn_effect,omitempty"`
	SemiInvulnerableEffect bool   `json:"semi_invulnerable_effect,omitempty"`
	UsesProtectCounter     bool   `json:"uses_protect_counter,omitempty"`
}

type additionalEffectJSON struct {
	MoveEffect              uint16 `json:"move_effect"`
	Self                    bool   `json:"self,omitempty"`
	OnlyIfTargetRaisedStats bool   `json:"only_if_target_raised_stats,omitempty"`
	OnChargeTurnOnly        bool   `json:"on_charge_turn_only,omitempty"`
	SheerForceOverride      bool   `json:"sheer_force_override,omitempty"`
	PreAttackEffect         bool   `json:"pre_attack_effect,omitempty"`
	WrappedString           uint8  `json:"wrapped_string,omitempty"`
	Chance                  uint8  `json:"chance,omitempty"`
}

type zMoveDataJSON struct {
	Effect        uint8 `json:"effect,omitempty"`
	PowerOverride uint8 `json:"power_override,omitempty"`
}

type twoTurnAttackArgJSON struct {
	StringID uint16 `json:"string_id,omitempty"`
	Status   uint16 `json:"status,omitempty"`
	Weather  uint16 `json:"weather,omitempty"`
}

type speciesPowerOverrideArgJSON struct {
	Species   uint16 `json:"species,omitempty"`
	Power     uint16 `json:"power,omitempty"`
	NumOfHits uint8  `json:"num_of_hits,omitempty"`
}

type reflectDamageArgJSON struct {
	DamagePercent    uint16 `json:"damage_percent,omitempty"`
	DamageCategories uint8  `json:"damage_categories,omitempty"`
}

type terrainBoostArgJSON struct {
	Terrain      uint16 `json:"terrain,omitempty"`
	Percent      uint16 `json:"percent,omitempty"`
	GroundCheck  uint8  `json:"ground_check,omitempty"`
	HitsBothFoes bool   `json:"hits_both_foes,omitempty"`
}

type moveArgumentJSON struct {
	TwoTurnAttack        *twoTurnAttackArgJSON        `json:"two_turn_attack,omitempty"`
	SpeciesPowerOverride *speciesPowerOverrideArgJSON `json:"species_power_override,omitempty"`
	ReflectDamage        *reflectDamageArgJSON        `json:"reflect_damage,omitempty"`
	TerrainBoost         *terrainBoostArgJSON         `json:"terrain_boost,omitempty"`
	ProtectMethod        uint8                        `json:"protect_method,omitempty"`
	Status               uint32                       `json:"status,omitempty"`
	MoveProperty         uint32                       `json:"move_property,omitempty"`
	HoldEffect           uint8                        `json:"hold_effect,omitempty"`
	Type                 uint8                        `json:"type,omitempty"`
	FixedDamage          uint32                       `json:"fixed_damage,omitempty"`
	DamagePercentage     uint32                       `json:"damage_percentage,omitempty"`
	AbsorbPercentage     uint32                       `json:"absorb_percentage,omitempty"`
	RecoilPercentage     uint32                       `json:"recoil_percentage,omitempty"`
	NonVolatileStatus    uint16                       `json:"non_volatile_status,omitempty"`
	OverwriteAbility     uint16                       `json:"overwrite_ability,omitempty"`
	WeatherType          uint32                       `json:"weather_type,omitempty"`
}

type moveInfoJSON struct {
	Name              string        `json:"name"`
	Description       string        `json:"description,omitempty"`
	Effect            uint16        `json:"effect"`
	Type              uint8         `json:"type"`
	Category          uint8         `json:"category"`
	Power             uint16        `json:"power,omitempty"`
	Accuracy          uint8         `json:"accuracy,omitempty"`
	Target            uint16        `json:"target,omitempty"`
	PP                uint8         `json:"pp,omitempty"`
	ZMove             zMoveDataJSON `json:"z_move,omitzero"`
	Priority          int8          `json:"priority,omitempty"`
	StrikeCount       uint8         `json:"strike_count,omitempty"`
	MultiHit          bool          `json:"multi_hit,omitempty"`
	Explosion         bool          `json:"explosion,omitempty"`
	CriticalHitStage  uint8         `json:"critical_hit_stage,omitempty"`
	AlwaysCriticalHit bool          `json:"always_critical_hit,omitempty"`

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

	ValidApprenticeMove bool `json:"valid_apprentice_move,omitempty"`

	Argument          moveArgumentJSON       `json:"argument,omitzero"`
	AdditionalEffects []additionalEffectJSON `json:"additional_effects,omitempty"`

	ContestEffect         uint8    `json:"contest_effect,omitempty"`
	ContestCategory       uint8    `json:"contest_category,omitempty"`
	ContestComboStarterID uint8    `json:"contest_combo_starter_id,omitempty"`
	ContestComboMoves     []uint16 `json:"contest_combo_moves,omitempty"`

	BattleAnimScript string `json:"battle_anim_script,omitempty"`
}

func extractMoves(pbhDir string) ([]outputFile, error) {
	effectsOut, err := extractBattleMoveEffects(pbhDir)
	if err != nil {
		return nil, err
	}
	movesOut, err := extractMovesInfo(pbhDir)
	if err != nil {
		return nil, err
	}
	return append([]outputFile{effectsOut}, movesOut...), nil
}

func extractBattleMoveEffects(pbhDir string) (outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/battle_move_effects.h"`)
	if err != nil {
		return outputFile{}, err
	}
	arr, err := parseArrayInitializer(unit.Body, "gBattleMoveEffects")
	if err != nil {
		return outputFile{}, err
	}
	result := make(map[uint16]battleMoveEffectJSON, len(arr.Items))

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return outputFile{}, fmt.Errorf("gBattleMoveEffects[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return outputFile{}, fmt.Errorf("gBattleMoveEffects[%d] expected brace initializer", id)
		}
		var eff battleMoveEffectJSON
		for _, field := range item.Value.Items {
			path := strings.Join(field.FieldPath, ".")
			switch path {
			case "battleScript":
				eff.BattleScript = evalIdentNode(field.Value)
			case "battleTvScore":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				eff.BattleTVScore = uint8(v)
			case "battleFactoryStyle":
				var v int64
				v, err = evalIntNode(field.Value, unit.Syms)
				eff.BattleFactoryStyle = uint8(v)
			case "encourageEncore":
				eff.EncourageEncore, err = evalBoolNode(field.Value, unit.Syms)
			case "twoTurnEffect":
				eff.TwoTurnEffect, err = evalBoolNode(field.Value, unit.Syms)
			case "semiInvulnerableEffect":
				eff.SemiInvulnerableEffect, err = evalBoolNode(field.Value, unit.Syms)
			case "usesProtectCounter":
				eff.UsesProtectCounter, err = evalBoolNode(field.Value, unit.Syms)
			default:
				return outputFile{}, fmt.Errorf("gBattleMoveEffects[%d]: campo desconocido %q", id, path)
			}
			if err != nil {
				return outputFile{}, fmt.Errorf("gBattleMoveEffects[%d].%s: %w", id, path, err)
			}
		}
		result[uint16(id)] = eff
	}

	data, err := marshalDeterministic(result)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "moves/move_effects.json", Data: data}, nil
}

func extractMovesInfo(pbhDir string) ([]outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/moves_info.h"`)
	if err != nil {
		return nil, err
	}
	arr, err := parseArrayInitializer(unit.Body, "gMovesInfo")
	if err != nil {
		return nil, err
	}
	staticStrs := extractStaticStrings(unit.Body)

	// Fronteras canónicas por generación tomadas directamente de include/constants/moves.h
	genBounds := []struct {
		file string
		min  uint16
		max  uint16 // exclusivo
	}{
		{"moves/gen_1.json", 1, uint16(unit.Syms["MOVES_COUNT_GEN1"])},
		{"moves/gen_2.json", uint16(unit.Syms["MOVES_COUNT_GEN1"]), uint16(unit.Syms["MOVES_COUNT_GEN2"])},
		{"moves/gen_3.json", uint16(unit.Syms["MOVES_COUNT_GEN2"]), uint16(unit.Syms["MOVES_COUNT_GEN3"])},
		{"moves/gen_4.json", uint16(unit.Syms["MOVES_COUNT_GEN3"]), uint16(unit.Syms["MOVES_COUNT_GEN4"])},
		{"moves/gen_5.json", uint16(unit.Syms["MOVES_COUNT_GEN4"]), uint16(unit.Syms["MOVES_COUNT_GEN5"])},
		{"moves/gen_6.json", uint16(unit.Syms["MOVES_COUNT_GEN5"]), uint16(unit.Syms["MOVES_COUNT_GEN6"])},
		{"moves/gen_7.json", uint16(unit.Syms["MOVES_COUNT_GEN6"]), uint16(unit.Syms["MOVES_COUNT_GEN7"])},
		{"moves/gen_8.json", uint16(unit.Syms["MOVES_COUNT_GEN7"]), uint16(unit.Syms["MOVES_COUNT_GEN8"])},
		{"moves/gen_9.json", uint16(unit.Syms["MOVES_COUNT_GEN8"]), uint16(unit.Syms["MOVES_COUNT_GEN9"])},
	}

	buckets := make(map[string]map[uint16]moveInfoJSON, len(genBounds)+1)
	for _, b := range genBounds {
		buckets[b.file] = make(map[uint16]moveInfoJSON)
	}
	buckets["moves/special.json"] = make(map[uint16]moveInfoJSON)

	for idx, item := range arr.Items {
		id := int64(idx)
		if len(item.IndexTokens) > 0 {
			id, err = evalConstTokens(item.IndexTokens, unit.Syms)
			if err != nil {
				return nil, fmt.Errorf("gMovesInfo[%d] index: %w", idx, err)
			}
		}
		if !item.Value.IsBrace {
			return nil, fmt.Errorf("gMovesInfo[%d] expected brace initializer", id)
		}
		mv, err := parseMoveInfo(id, item.Value, unit.Syms, staticStrs)
		if err != nil {
			return nil, err
		}

		moveID := uint16(id)
		dest := "moves/special.json"
		for _, b := range genBounds {
			if moveID >= b.min && moveID < b.max {
				dest = b.file
				break
			}
		}
		buckets[dest][moveID] = mv
	}

	var outputs []outputFile
	for _, b := range genBounds {
		if len(buckets[b.file]) == 0 {
			continue
		}
		data, err := marshalDeterministic(buckets[b.file])
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, outputFile{RelPath: b.file, Data: data})
	}
	if len(buckets["moves/special.json"]) > 0 {
		data, err := marshalDeterministic(buckets["moves/special.json"])
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, outputFile{RelPath: "moves/special.json", Data: data})
	}
	return outputs, nil
}

func parseMoveInfo(id int64, node initNode, syms map[string]int64, staticStrs map[string]string) (moveInfoJSON, error) {
	var mv moveInfoJSON
	var err error
	for _, field := range node.Items {
		path := strings.Join(field.FieldPath, ".")
		switch path {
		case "name":
			mv.Name, err = evalStringNode(field.Value, syms, staticStrs)
		case "description":
			mv.Description, err = evalStringNode(field.Value, syms, staticStrs)
		case "effect":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.Effect = uint16(v)
		case "type":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.Type = uint8(v)
		case "category":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.Category = uint8(v)
		case "power":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.Power = uint16(v)
		case "accuracy":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.Accuracy = uint8(v)
		case "target":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.Target = uint16(v)
		case "pp":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.PP = uint8(v)
		case "zMove":
			mv.ZMove, err = parseZMove(field.Value, syms)
		case "priority":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.Priority = int8(v)
		case "strikeCount":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.StrikeCount = uint8(v)
		case "multiHit":
			mv.MultiHit, err = evalBoolNode(field.Value, syms)
		case "explosion":
			mv.Explosion, err = evalBoolNode(field.Value, syms)
		case "criticalHitStage":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.CriticalHitStage = uint8(v)
		case "alwaysCriticalHit":
			mv.AlwaysCriticalHit, err = evalBoolNode(field.Value, syms)
		case "makesContact":
			mv.MakesContact, err = evalBoolNode(field.Value, syms)
		case "ignoresProtect":
			mv.IgnoresProtect, err = evalBoolNode(field.Value, syms)
		case "magicCoatAffected":
			mv.MagicCoatAffected, err = evalBoolNode(field.Value, syms)
		case "snatchAffected":
			mv.SnatchAffected, err = evalBoolNode(field.Value, syms)
		case "ignoresKingsRock":
			mv.IgnoresKingsRock, err = evalBoolNode(field.Value, syms)
		case "punchingMove":
			mv.PunchingMove, err = evalBoolNode(field.Value, syms)
		case "bitingMove":
			mv.BitingMove, err = evalBoolNode(field.Value, syms)
		case "pulseMove":
			mv.PulseMove, err = evalBoolNode(field.Value, syms)
		case "soundMove":
			mv.SoundMove, err = evalBoolNode(field.Value, syms)
		case "ballisticMove":
			mv.BallisticMove, err = evalBoolNode(field.Value, syms)
		case "powderMove":
			mv.PowderMove, err = evalBoolNode(field.Value, syms)
		case "danceMove":
			mv.DanceMove, err = evalBoolNode(field.Value, syms)
		case "windMove":
			mv.WindMove, err = evalBoolNode(field.Value, syms)
		case "slicingMove":
			mv.SlicingMove, err = evalBoolNode(field.Value, syms)
		case "healingMove":
			mv.HealingMove, err = evalBoolNode(field.Value, syms)
		case "minimizeDoubleDamage":
			mv.MinimizeDoubleDamage, err = evalBoolNode(field.Value, syms)
		case "ignoresTargetAbility":
			mv.IgnoresTargetAbility, err = evalBoolNode(field.Value, syms)
		case "ignoresTargetDefenseEvasionStages":
			mv.IgnoresTargetDefenseEvasionStages, err = evalBoolNode(field.Value, syms)
		case "damagesUnderground":
			mv.DamagesUnderground, err = evalBoolNode(field.Value, syms)
		case "damagesUnderwater":
			mv.DamagesUnderwater, err = evalBoolNode(field.Value, syms)
		case "damagesAirborne":
			mv.DamagesAirborne, err = evalBoolNode(field.Value, syms)
		case "damagesAirborneDoubleDamage":
			mv.DamagesAirborneDoubleDamage, err = evalBoolNode(field.Value, syms)
		case "ignoreTypeIfFlyingAndUngrounded":
			mv.IgnoreTypeIfFlyingAndUngrounded, err = evalBoolNode(field.Value, syms)
		case "thawsUser":
			mv.ThawsUser, err = evalBoolNode(field.Value, syms)
		case "ignoresSubstitute":
			mv.IgnoresSubstitute, err = evalBoolNode(field.Value, syms)
		case "forcePressure":
			mv.ForcePressure, err = evalBoolNode(field.Value, syms)
		case "cantUseTwice":
			mv.CantUseTwice, err = evalBoolNode(field.Value, syms)
		case "alwaysHitsInRain":
			mv.AlwaysHitsInRain, err = evalBoolNode(field.Value, syms)
		case "accuracy50InSun":
			mv.Accuracy50InSun, err = evalBoolNode(field.Value, syms)
		case "alwaysHitsInHailSnow":
			mv.AlwaysHitsInHailSnow, err = evalBoolNode(field.Value, syms)
		case "alwaysHitsOnSameType":
			mv.AlwaysHitsOnSameType, err = evalBoolNode(field.Value, syms)
		case "noAffectOnSameTypeTarget":
			mv.NoAffectOnSameTypeTarget, err = evalBoolNode(field.Value, syms)
		case "accIncreaseByTenOnSameType":
			mv.AccIncreaseByTenOnSameType, err = evalBoolNode(field.Value, syms)
		case "gravityBanned":
			mv.GravityBanned, err = evalBoolNode(field.Value, syms)
		case "mirrorMoveBanned":
			mv.MirrorMoveBanned, err = evalBoolNode(field.Value, syms)
		case "meFirstBanned":
			mv.MeFirstBanned, err = evalBoolNode(field.Value, syms)
		case "mimicBanned":
			mv.MimicBanned, err = evalBoolNode(field.Value, syms)
		case "metronomeBanned":
			mv.MetronomeBanned, err = evalBoolNode(field.Value, syms)
		case "copycatBanned":
			mv.CopycatBanned, err = evalBoolNode(field.Value, syms)
		case "assistBanned":
			mv.AssistBanned, err = evalBoolNode(field.Value, syms)
		case "sleepTalkBanned":
			mv.SleepTalkBanned, err = evalBoolNode(field.Value, syms)
		case "instructBanned":
			mv.InstructBanned, err = evalBoolNode(field.Value, syms)
		case "encoreBanned":
			mv.EncoreBanned, err = evalBoolNode(field.Value, syms)
		case "parentalBondBanned":
			mv.ParentalBondBanned, err = evalBoolNode(field.Value, syms)
		case "skyBattleBanned":
			mv.SkyBattleBanned, err = evalBoolNode(field.Value, syms)
		case "sketchBanned":
			mv.SketchBanned, err = evalBoolNode(field.Value, syms)
		case "dampBanned":
			mv.DampBanned, err = evalBoolNode(field.Value, syms)
		case "validApprenticeMove":
			mv.ValidApprenticeMove, err = evalBoolNode(field.Value, syms)
		case "argument":
			err = applyMoveArgument(&mv.Argument, field.Value, syms)
		case "argument.twoTurnAttack":
			err = applyTwoTurnAttack(&mv.Argument, field.Value, syms)
		case "argument.terrainBoost":
			err = applyTerrainBoost(&mv.Argument, field.Value, syms)
		case "argument.speciesPowerOverride":
			err = applySpeciesPowerOverride(&mv.Argument, field.Value, syms)
		case "argument.reflectDamage":
			err = applyReflectDamage(&mv.Argument, field.Value, syms)
		case "additionalEffects":
			mv.AdditionalEffects, err = parseAdditionalEffects(field.Value, syms)
		case "contestEffect":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.ContestEffect = uint8(v)
		case "contestCategory":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.ContestCategory = uint8(v)
		case "contestComboStarterId":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			mv.ContestComboStarterID = uint8(v)
		case "contestComboMoves":
			mv.ContestComboMoves, err = parseContestComboMoves(field.Value, syms)
		case "battleAnimScript":
			mv.BattleAnimScript = evalIdentNode(field.Value)
		default:
			if strings.HasPrefix(path, "argument.") {
				subPath := strings.TrimPrefix(path, "argument.")
				err = applyMoveArgumentField(&mv.Argument, subPath, field.Value, syms)
			} else {
				return mv, fmt.Errorf("gMovesInfo[%d]: campo desconocido %q", id, path)
			}
		}
		if err != nil {
			return mv, fmt.Errorf("gMovesInfo[%d].%s: %w", id, path, err)
		}
	}
	return mv, nil
}

func parseZMove(node initNode, syms map[string]int64) (zMoveDataJSON, error) {
	var z zMoveDataJSON
	if !node.IsBrace {
		return z, fmt.Errorf("zMove expected brace initializer")
	}
	for _, f := range node.Items {
		path := strings.Join(f.FieldPath, ".")
		v, err := evalIntNode(f.Value, syms)
		if err != nil {
			return z, err
		}
		switch path {
		case "effect":
			z.Effect = uint8(v)
		case "powerOverride":
			z.PowerOverride = uint8(v)
		default:
			return z, fmt.Errorf("unknown zMove field %q", path)
		}
	}
	return z, nil
}

func applyMoveArgument(arg *moveArgumentJSON, node initNode, syms map[string]int64) error {
	if !node.IsBrace {
		return fmt.Errorf("argument expected brace initializer")
	}
	for _, f := range node.Items {
		path := strings.Join(f.FieldPath, ".")
		if err := applyMoveArgumentField(arg, path, f.Value, syms); err != nil {
			return err
		}
	}
	return nil
}

func applyMoveArgumentField(arg *moveArgumentJSON, path string, val initNode, syms map[string]int64) error {
	switch path {
	case "twoTurnAttack":
		return applyTwoTurnAttack(arg, val, syms)
	case "terrainBoost":
		return applyTerrainBoost(arg, val, syms)
	case "speciesPowerOverride":
		return applySpeciesPowerOverride(arg, val, syms)
	case "reflectDamage":
		return applyReflectDamage(arg, val, syms)
	case "speciesPowerOverride.species":
		ensureSpeciesPowerOverride(arg)
		v, err := evalIntNode(val, syms)
		arg.SpeciesPowerOverride.Species = uint16(v)
		return err
	case "speciesPowerOverride.power":
		ensureSpeciesPowerOverride(arg)
		v, err := evalIntNode(val, syms)
		arg.SpeciesPowerOverride.Power = uint16(v)
		return err
	case "speciesPowerOverride.numOfHits":
		ensureSpeciesPowerOverride(arg)
		v, err := evalIntNode(val, syms)
		arg.SpeciesPowerOverride.NumOfHits = uint8(v)
		return err
	case "reflectDamage.damagePercent":
		ensureReflectDamage(arg)
		v, err := evalIntNode(val, syms)
		arg.ReflectDamage.DamagePercent = uint16(v)
		return err
	case "reflectDamage.damageCategories":
		ensureReflectDamage(arg)
		v, err := evalIntNode(val, syms)
		arg.ReflectDamage.DamageCategories = uint8(v)
		return err
	case "protectMethod":
		v, err := evalIntNode(val, syms)
		arg.ProtectMethod = uint8(v)
		return err
	case "status":
		v, err := evalIntNode(val, syms)
		arg.Status = uint32(v)
		return err
	case "moveProperty":
		v, err := evalIntNode(val, syms)
		arg.MoveProperty = uint32(v)
		return err
	case "holdEffect":
		v, err := evalIntNode(val, syms)
		arg.HoldEffect = uint8(v)
		return err
	case "type":
		v, err := evalIntNode(val, syms)
		arg.Type = uint8(v)
		return err
	case "fixedDamage":
		v, err := evalIntNode(val, syms)
		arg.FixedDamage = uint32(v)
		return err
	case "damagePercentage":
		v, err := evalIntNode(val, syms)
		arg.DamagePercentage = uint32(v)
		return err
	case "absorbPercentage":
		v, err := evalIntNode(val, syms)
		arg.AbsorbPercentage = uint32(v)
		return err
	case "recoilPercentage":
		v, err := evalIntNode(val, syms)
		arg.RecoilPercentage = uint32(v)
		return err
	case "nonVolatileStatus":
		v, err := evalIntNode(val, syms)
		arg.NonVolatileStatus = uint16(v)
		return err
	case "overwriteAbility":
		v, err := evalIntNode(val, syms)
		arg.OverwriteAbility = uint16(v)
		return err
	case "weatherType":
		v, err := evalIntNode(val, syms)
		arg.WeatherType = uint32(v)
		return err
	default:
		return fmt.Errorf("unknown argument field %q", path)
	}
}

func applyTwoTurnAttack(arg *moveArgumentJSON, node initNode, syms map[string]int64) error {
	if !node.IsBrace {
		return fmt.Errorf("twoTurnAttack expected brace")
	}
	if arg.TwoTurnAttack == nil {
		arg.TwoTurnAttack = &twoTurnAttackArgJSON{}
	}
	for _, f := range node.Items {
		path := strings.Join(f.FieldPath, ".")
		v, err := evalIntNode(f.Value, syms)
		if err != nil {
			return err
		}
		switch path {
		case "stringId":
			arg.TwoTurnAttack.StringID = uint16(v)
		case "status":
			arg.TwoTurnAttack.Status = uint16(v)
		case "weather":
			arg.TwoTurnAttack.Weather = uint16(v)
		default:
			return fmt.Errorf("unknown twoTurnAttack field %q", path)
		}
	}
	return nil
}

func applyTerrainBoost(arg *moveArgumentJSON, node initNode, syms map[string]int64) error {
	if !node.IsBrace {
		return fmt.Errorf("terrainBoost expected brace")
	}
	if arg.TerrainBoost == nil {
		arg.TerrainBoost = &terrainBoostArgJSON{}
	}
	for _, f := range node.Items {
		path := strings.Join(f.FieldPath, ".")
		switch path {
		case "terrain":
			v, err := evalIntNode(f.Value, syms)
			if err != nil {
				return err
			}
			arg.TerrainBoost.Terrain = uint16(v)
		case "percent":
			v, err := evalIntNode(f.Value, syms)
			if err != nil {
				return err
			}
			arg.TerrainBoost.Percent = uint16(v)
		case "groundCheck":
			v, err := evalIntNode(f.Value, syms)
			if err != nil {
				return err
			}
			arg.TerrainBoost.GroundCheck = uint8(v)
		case "hitsBothFoes":
			b, err := evalBoolNode(f.Value, syms)
			if err != nil {
				return err
			}
			arg.TerrainBoost.HitsBothFoes = b
		default:
			return fmt.Errorf("unknown terrainBoost field %q", path)
		}
	}
	return nil
}

func ensureSpeciesPowerOverride(arg *moveArgumentJSON) {
	if arg.SpeciesPowerOverride == nil {
		arg.SpeciesPowerOverride = &speciesPowerOverrideArgJSON{}
	}
}

func applySpeciesPowerOverride(arg *moveArgumentJSON, node initNode, syms map[string]int64) error {
	if !node.IsBrace {
		return fmt.Errorf("speciesPowerOverride expected brace")
	}
	ensureSpeciesPowerOverride(arg)
	for _, f := range node.Items {
		path := strings.Join(f.FieldPath, ".")
		v, err := evalIntNode(f.Value, syms)
		if err != nil {
			return err
		}
		switch path {
		case "species":
			arg.SpeciesPowerOverride.Species = uint16(v)
		case "power":
			arg.SpeciesPowerOverride.Power = uint16(v)
		case "numOfHits":
			arg.SpeciesPowerOverride.NumOfHits = uint8(v)
		default:
			return fmt.Errorf("unknown speciesPowerOverride field %q", path)
		}
	}
	return nil
}

func ensureReflectDamage(arg *moveArgumentJSON) {
	if arg.ReflectDamage == nil {
		arg.ReflectDamage = &reflectDamageArgJSON{}
	}
}

func applyReflectDamage(arg *moveArgumentJSON, node initNode, syms map[string]int64) error {
	if !node.IsBrace {
		return fmt.Errorf("reflectDamage expected brace")
	}
	ensureReflectDamage(arg)
	for _, f := range node.Items {
		path := strings.Join(f.FieldPath, ".")
		v, err := evalIntNode(f.Value, syms)
		if err != nil {
			return err
		}
		switch path {
		case "damagePercent":
			arg.ReflectDamage.DamagePercent = uint16(v)
		case "damageCategories":
			arg.ReflectDamage.DamageCategories = uint8(v)
		default:
			return fmt.Errorf("unknown reflectDamage field %q", path)
		}
	}
	return nil
}

func parseAdditionalEffects(node initNode, syms map[string]int64) ([]additionalEffectJSON, error) {
	if !node.IsBrace {
		return nil, fmt.Errorf("additionalEffects expected brace")
	}
	var out []additionalEffectJSON
	for _, elem := range node.Items {
		if !elem.Value.IsBrace {
			return nil, fmt.Errorf("additionalEffects element expected brace")
		}
		var ae additionalEffectJSON
		for _, f := range elem.Value.Items {
			path := strings.Join(f.FieldPath, ".")
			switch path {
			case "moveEffect":
				v, err := evalIntNode(f.Value, syms)
				if err != nil {
					return nil, err
				}
				ae.MoveEffect = uint16(v)
			case "self":
				b, err := evalBoolNode(f.Value, syms)
				if err != nil {
					return nil, err
				}
				ae.Self = b
			case "onlyIfTargetRaisedStats":
				b, err := evalBoolNode(f.Value, syms)
				if err != nil {
					return nil, err
				}
				ae.OnlyIfTargetRaisedStats = b
			case "onChargeTurnOnly":
				b, err := evalBoolNode(f.Value, syms)
				if err != nil {
					return nil, err
				}
				ae.OnChargeTurnOnly = b
			case "sheerForceOverride":
				b, err := evalBoolNode(f.Value, syms)
				if err != nil {
					return nil, err
				}
				ae.SheerForceOverride = b
			case "preAttackEffect":
				b, err := evalBoolNode(f.Value, syms)
				if err != nil {
					return nil, err
				}
				ae.PreAttackEffect = b
			case "multistring.wrapped":
				v, err := evalIntNode(f.Value, syms)
				if err != nil {
					return nil, err
				}
				ae.WrappedString = uint8(v)
			case "chance":
				v, err := evalIntNode(f.Value, syms)
				if err != nil {
					return nil, err
				}
				ae.Chance = uint8(v)
			default:
				return nil, fmt.Errorf("unknown additionalEffect field %q", path)
			}
		}
		out = append(out, ae)
	}
	return out, nil
}

func parseContestComboMoves(node initNode, syms map[string]int64) ([]uint16, error) {
	if !node.IsBrace {
		return nil, fmt.Errorf("contestComboMoves expected brace")
	}
	var out []uint16
	for _, elem := range node.Items {
		v, err := evalIntNode(elem.Value, syms)
		if err != nil {
			return nil, err
		}
		if v != 0 {
			out = append(out, uint16(v))
		}
	}
	return out, nil
}
