// PBH Ref: include/move.h (líneas 212-802)

package catalog

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// SanitizeMoveID normaliza IDs de movimiento fuera de rango a MoveNone (PBH: SanitizeMoveId).
func SanitizeMoveID(moveID constants.Move) constants.Move {
	if moveID >= constants.MovesCountAll {
		return constants.MoveNone
	}
	return moveID
}

// GetMoveInfo devuelve los datos de un movimiento saneando previamente su ID.
func (s *CatalogSnapshot) GetMoveInfo(moveID constants.Move) model.MoveInfo {
	if s == nil {
		return model.MoveInfo{}
	}
	return s.Moves[SanitizeMoveID(moveID)]
}

func (s *CatalogSnapshot) GetMoveName(moveID constants.Move) string {
	return s.GetMoveInfo(moveID).Name
}

func (s *CatalogSnapshot) GetMoveEffect(moveID constants.Move) constants.BattleMoveEffects {
	return s.GetMoveInfo(moveID).Effect
}

// GetMoveDescription devuelve la descripción del movimiento o NotDoneYetDescription si su efecto es EffectPlaceholder.
func (s *CatalogSnapshot) GetMoveDescription(moveID constants.Move) string {
	mv := s.GetMoveInfo(moveID)
	if mv.Effect == constants.EffectPlaceholder && s != nil {
		return s.NotDoneYetDescription
	}
	return mv.Description
}

func (s *CatalogSnapshot) GetMoveType(moveID constants.Move) constants.Type {
	return s.GetMoveInfo(moveID).Type
}

func (s *CatalogSnapshot) GetMoveCategory(moveID constants.Move) constants.DamageCategory {
	return s.GetMoveInfo(moveID).Category
}

func (s *CatalogSnapshot) GetMovePower(moveID constants.Move) uint16 {
	return s.GetMoveInfo(moveID).Power
}

func (s *CatalogSnapshot) GetMoveAccuracy(moveID constants.Move) uint8 {
	return s.GetMoveInfo(moveID).Accuracy
}

func (s *CatalogSnapshot) GetMoveTarget(moveID constants.Move) constants.MoveTarget {
	return s.GetMoveInfo(moveID).Target
}

func (s *CatalogSnapshot) GetMovePP(moveID constants.Move) uint8 {
	return s.GetMoveInfo(moveID).PP
}

func (s *CatalogSnapshot) GetMoveZEffect(moveID constants.Move) constants.ZEffect {
	return s.GetMoveInfo(moveID).ZMove.Effect
}

func (s *CatalogSnapshot) GetMoveZPowerOverride(moveID constants.Move) uint8 {
	return s.GetMoveInfo(moveID).ZMove.PowerOverride
}

func (s *CatalogSnapshot) GetMovePriority(moveID constants.Move) int8 {
	return s.GetMoveInfo(moveID).Priority
}

func (s *CatalogSnapshot) GetMoveStrikeCount(moveID constants.Move) uint8 {
	return s.GetMoveInfo(moveID).StrikeCount
}

func (s *CatalogSnapshot) IsMultiHitMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).MultiHit
}

func (s *CatalogSnapshot) IsExplosionMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).Explosion
}

func (s *CatalogSnapshot) GetMoveCriticalHitStage(moveID constants.Move) uint8 {
	return s.GetMoveInfo(moveID).CriticalHitStage
}

func (s *CatalogSnapshot) MoveAlwaysCrits(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).AlwaysCriticalHit
}

func (s *CatalogSnapshot) GetMoveAdditionalEffectCount(moveID constants.Move) int {
	return len(s.GetMoveInfo(moveID).AdditionalEffects)
}

func (s *CatalogSnapshot) GetMoveAdditionalEffectByID(moveID constants.Move, idx int) (model.AdditionalEffect, bool) {
	effects := s.GetMoveInfo(moveID).AdditionalEffects
	if idx < 0 || idx >= len(effects) {
		return model.AdditionalEffect{}, false
	}
	return effects[idx], true
}

func (s *CatalogSnapshot) MoveHasAdditionalEffect(moveID constants.Move, effect constants.MoveEffect) bool {
	for _, ae := range s.GetMoveInfo(moveID).AdditionalEffects {
		if ae.MoveEffect == effect {
			return true
		}
	}
	return false
}

// --- Move flags ---

func (s *CatalogSnapshot) MoveMakesContact(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).MakesContact
}

func (s *CatalogSnapshot) MoveIgnoresProtect(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).IgnoresProtect
}

func (s *CatalogSnapshot) MoveCanBeBouncedBack(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).MagicCoatAffected
}

func (s *CatalogSnapshot) MoveCanBeSnatched(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).SnatchAffected
}

func (s *CatalogSnapshot) MoveIgnoresKingsRock(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).IgnoresKingsRock
}

func (s *CatalogSnapshot) IsPunchingMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).PunchingMove
}

func (s *CatalogSnapshot) IsBitingMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).BitingMove
}

func (s *CatalogSnapshot) IsPulseMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).PulseMove
}

func (s *CatalogSnapshot) IsSoundMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).SoundMove
}

func (s *CatalogSnapshot) IsBallisticMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).BallisticMove
}

func (s *CatalogSnapshot) IsPowderMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).PowderMove
}

func (s *CatalogSnapshot) IsDanceMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).DanceMove
}

func (s *CatalogSnapshot) IsWindMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).WindMove
}

func (s *CatalogSnapshot) IsSlicingMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).SlicingMove
}

func (s *CatalogSnapshot) IsHealingMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).HealingMove
}

func (s *CatalogSnapshot) MoveIncreasesPowerToMinimizedTargets(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).MinimizeDoubleDamage
}

func (s *CatalogSnapshot) MoveIgnoresTargetAbility(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).IgnoresTargetAbility
}

func (s *CatalogSnapshot) MoveIgnoresDefenseEvasionStages(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).IgnoresTargetDefenseEvasionStages
}

func (s *CatalogSnapshot) MoveDamagesUnderground(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).DamagesUnderground
}

func (s *CatalogSnapshot) MoveDamagesUnderWater(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).DamagesUnderwater
}

func (s *CatalogSnapshot) MoveDamagesAirborne(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).DamagesAirborne
}

func (s *CatalogSnapshot) MoveDamagesAirborneDoubleDamage(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).DamagesAirborneDoubleDamage
}

func (s *CatalogSnapshot) MoveIgnoresTypeIfFlyingAndUngrounded(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).IgnoreTypeIfFlyingAndUngrounded
}

func (s *CatalogSnapshot) MoveThawsUser(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).ThawsUser
}

func (s *CatalogSnapshot) MoveIgnoresSubstitute(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).IgnoresSubstitute
}

func (s *CatalogSnapshot) MoveForcesPressure(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).ForcePressure
}

func (s *CatalogSnapshot) MoveCantBeUsedTwice(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).CantUseTwice
}

func (s *CatalogSnapshot) MoveAlwaysHitsInRain(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).AlwaysHitsInRain
}

func (s *CatalogSnapshot) MoveHas50AccuracyInSun(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).Accuracy50InSun
}

func (s *CatalogSnapshot) MoveAlwaysHitsInHailSnow(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).AlwaysHitsInHailSnow
}

// MoveAlwaysHitsOnSameType replica MoveAlwaysHitsOnSameType de include/move.h respetando B_TOXIC_NEVER_MISS.
func (s *CatalogSnapshot) MoveAlwaysHitsOnSameType(moveID constants.Move, toxicNeverMissGen constants.Gen) bool {
	if moveID == constants.MoveToxic && toxicNeverMissGen < constants.Gen6 {
		return false
	}
	return s.GetMoveInfo(moveID).AlwaysHitsOnSameType
}

// MoveHasNoEffectOnSameType replica MoveHasNoEffectOnSameType de include/move.h respetando B_SHEER_COLD_IMMUNITY.
func (s *CatalogSnapshot) MoveHasNoEffectOnSameType(moveID constants.Move, sheerColdImmunityGen constants.Gen) bool {
	if moveID == constants.MoveSheerCold && sheerColdImmunityGen < constants.Gen7 {
		return false
	}
	return s.GetMoveInfo(moveID).NoAffectOnSameTypeTarget
}

func (s *CatalogSnapshot) MoveHasIncreasedAccByTenOnSameType(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).AccIncreaseByTenOnSameType
}

// --- Ban flags ---

func (s *CatalogSnapshot) IsMoveGravityBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).GravityBanned
}

func (s *CatalogSnapshot) IsMoveMirrorMoveBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).MirrorMoveBanned
}

func (s *CatalogSnapshot) IsMoveMeFirstBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).MeFirstBanned
}

func (s *CatalogSnapshot) IsMoveMimicBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).MimicBanned
}

func (s *CatalogSnapshot) IsMoveMetronomeBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).MetronomeBanned
}

func (s *CatalogSnapshot) IsMoveCopycatBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).CopycatBanned
}

func (s *CatalogSnapshot) IsMoveAssistBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).AssistBanned
}

func (s *CatalogSnapshot) IsMoveSleepTalkBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).SleepTalkBanned
}

func (s *CatalogSnapshot) IsMoveInstructBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).InstructBanned
}

func (s *CatalogSnapshot) IsMoveEncoreBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).EncoreBanned
}

func (s *CatalogSnapshot) IsMoveParentalBondBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).ParentalBondBanned
}

func (s *CatalogSnapshot) IsMoveSkyBattleBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).SkyBattleBanned
}

func (s *CatalogSnapshot) IsMoveSketchBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).SketchBanned
}

func (s *CatalogSnapshot) IsMoveDampBanned(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).DampBanned
}

func (s *CatalogSnapshot) IsValidApprenticeMove(moveID constants.Move) bool {
	return s.GetMoveInfo(moveID).ValidApprenticeMove
}

// --- MoveArgument getters ---

func (s *CatalogSnapshot) GetMoveTwoTurnAttackStringID(moveID constants.Move) uint16 {
	arg := s.GetMoveInfo(moveID).Argument.TwoTurnAttack
	if arg == nil {
		return 0
	}
	return arg.StringID
}

func (s *CatalogSnapshot) GetMoveTwoTurnAttackStatus(moveID constants.Move) uint16 {
	arg := s.GetMoveInfo(moveID).Argument.TwoTurnAttack
	if arg == nil {
		return 0
	}
	return arg.Status
}

func (s *CatalogSnapshot) GetMoveTwoTurnAttackWeather(moveID constants.Move) uint16 {
	arg := s.GetMoveInfo(moveID).Argument.TwoTurnAttack
	if arg == nil {
		return 0
	}
	return arg.Weather
}

func (s *CatalogSnapshot) GetMoveSpeciesPowerOverrideSpecies(moveID constants.Move) constants.SpeciesID {
	arg := s.GetMoveInfo(moveID).Argument.SpeciesPowerOverride
	if arg == nil {
		return constants.SpeciesNone
	}
	return arg.Species
}

func (s *CatalogSnapshot) GetMoveSpeciesPowerOverridePower(moveID constants.Move) uint16 {
	arg := s.GetMoveInfo(moveID).Argument.SpeciesPowerOverride
	if arg == nil {
		return 0
	}
	return arg.Power
}

func (s *CatalogSnapshot) GetMoveSpeciesPowerOverrideNumOfHits(moveID constants.Move) uint8 {
	arg := s.GetMoveInfo(moveID).Argument.SpeciesPowerOverride
	if arg == nil {
		return 0
	}
	return arg.NumOfHits
}

func (s *CatalogSnapshot) GetMoveReflectDamagePercent(moveID constants.Move) uint16 {
	arg := s.GetMoveInfo(moveID).Argument.ReflectDamage
	if arg == nil {
		return 0
	}
	return arg.DamagePercent
}

func (s *CatalogSnapshot) GetMoveReflectDamageCategories(moveID constants.Move) uint8 {
	arg := s.GetMoveInfo(moveID).Argument.ReflectDamage
	if arg == nil {
		return 0
	}
	return arg.DamageCategories
}

func (s *CatalogSnapshot) GetMoveTerrainBoostTerrain(moveID constants.Move) uint16 {
	arg := s.GetMoveInfo(moveID).Argument.TerrainBoost
	if arg == nil {
		return 0
	}
	return arg.Terrain
}

func (s *CatalogSnapshot) GetMoveTerrainBoostPercent(moveID constants.Move) uint16 {
	arg := s.GetMoveInfo(moveID).Argument.TerrainBoost
	if arg == nil {
		return 0
	}
	return arg.Percent
}

func (s *CatalogSnapshot) GetMoveTerrainBoostGroundCheck(moveID constants.Move) model.TerrainGroundCheck {
	arg := s.GetMoveInfo(moveID).Argument.TerrainBoost
	if arg == nil {
		return model.GroundCheckNone
	}
	return arg.GroundCheck
}

func (s *CatalogSnapshot) GetMoveTerrainBoostHitsBothFoes(moveID constants.Move) bool {
	arg := s.GetMoveInfo(moveID).Argument.TerrainBoost
	if arg == nil {
		return false
	}
	return arg.HitsBothFoes
}

func (s *CatalogSnapshot) GetMoveProtectMethod(moveID constants.Move) model.ProtectMethod {
	return s.GetMoveInfo(moveID).Argument.ProtectMethod
}

func (s *CatalogSnapshot) GetMoveEffectArgStatus(moveID constants.Move) uint32 {
	return s.GetMoveInfo(moveID).Argument.Status
}

func (s *CatalogSnapshot) GetMoveEffectArgMoveProperty(moveID constants.Move) uint32 {
	return s.GetMoveInfo(moveID).Argument.MoveProperty
}

func (s *CatalogSnapshot) GetMoveEffectArgHoldEffect(moveID constants.Move) constants.HoldEffect {
	return s.GetMoveInfo(moveID).Argument.HoldEffect
}

func (s *CatalogSnapshot) GetMoveArgType(moveID constants.Move) constants.Type {
	return s.GetMoveInfo(moveID).Argument.Type
}

func (s *CatalogSnapshot) GetMoveFixedHPDamage(moveID constants.Move) uint32 {
	return s.GetMoveInfo(moveID).Argument.FixedDamage
}

// GetMoveAbsorbPercentage replica GetMoveAbsorbPercentage de include/move.h (por defecto 50 si es 0).
func (s *CatalogSnapshot) GetMoveAbsorbPercentage(moveID constants.Move) uint32 {
	pct := s.GetMoveInfo(moveID).Argument.AbsorbPercentage
	if pct == 0 {
		return 50
	}
	return pct
}

func (s *CatalogSnapshot) GetMoveRecoil(moveID constants.Move) uint32 {
	return s.GetMoveInfo(moveID).Argument.RecoilPercentage
}

// GetMoveNonVolatileStatus replica GetMoveNonVolatileStatus de include/move.h.
func (s *CatalogSnapshot) GetMoveNonVolatileStatus(moveID constants.Move) constants.MoveEffect {
	mv := s.GetMoveInfo(moveID)
	switch mv.Effect {
	case constants.EffectNonVolatileStatus,
		constants.EffectYawn,
		constants.EffectDarkVoid:
		return mv.Argument.NonVolatileStatus
	default:
		return constants.MoveEffectNone
	}
}

func (s *CatalogSnapshot) GetMoveDamagePercentage(moveID constants.Move) uint32 {
	return s.GetMoveInfo(moveID).Argument.DamagePercentage
}

func (s *CatalogSnapshot) GetMoveOverwriteAbility(moveID constants.Move) constants.Ability {
	return s.GetMoveInfo(moveID).Argument.OverwriteAbility
}

func (s *CatalogSnapshot) GetMoveWeatherType(moveID constants.Move) uint32 {
	return s.GetMoveInfo(moveID).Argument.WeatherType
}

// --- Contest & Script getters ---

func (s *CatalogSnapshot) GetMoveContestEffect(moveID constants.Move) constants.ContestEffectID {
	return s.GetMoveInfo(moveID).ContestEffect
}

func (s *CatalogSnapshot) GetMoveContestCategory(moveID constants.Move) constants.ContestCategory {
	return s.GetMoveInfo(moveID).ContestCategory
}

func (s *CatalogSnapshot) GetMoveContestComboStarter(moveID constants.Move) constants.ContestComboStarter {
	return s.GetMoveInfo(moveID).ContestComboStarterID
}

func (s *CatalogSnapshot) GetMoveContestComboMoves(moveID constants.Move, comboIdx int) constants.ContestComboStarter {
	combos := s.GetMoveInfo(moveID).ContestComboMoves
	if comboIdx < 0 || comboIdx >= len(combos) {
		return 0
	}
	return combos[comboIdx]
}

// GetMoveAnimationScript replica el fallback a MOVE_NONE de include/move.h:781.
func (s *CatalogSnapshot) GetMoveAnimationScript(moveID constants.Move) string {
	anim := s.GetMoveInfo(moveID).BattleAnimScript
	if anim == "" && s != nil {
		return s.Moves[constants.MoveNone].BattleAnimScript
	}
	return anim
}

// GetMoveBattleScript replica el fallback a EFFECT_PLACEHOLDER de include/move.h:791.
func (s *CatalogSnapshot) GetMoveBattleScript(moveID constants.Move) string {
	if s == nil {
		return ""
	}
	eff := s.GetMoveEffect(moveID)
	if script := s.MoveEffects[eff].BattleScript; script != "" {
		return script
	}
	return s.MoveEffects[constants.EffectPlaceholder].BattleScript
}
