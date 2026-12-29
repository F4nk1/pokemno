// PBH Ref: src/battle_main.c:4674-4935 (Speed/Priority/TurnOrder), src/battle_util.c (Abilities, HoldEffects, Grounded, Terrain, Weather, Accuracy, Weight, MoveLimitations, Targeting, Illusion), src/battle_script_commands.c:845-860 (gAccuracyStageRatios)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// Tablas encapsuladas de velocidad y precisión (PBH: sBattlerOrders, gAccuracyStageRatios).
var (
	battlerTieBreakOrders = [24][4]uint8{
		{0, 1, 2, 3}, {0, 1, 3, 2}, {0, 2, 1, 3}, {0, 2, 3, 1}, {0, 3, 1, 2}, {0, 3, 2, 1},
		{1, 0, 2, 3}, {1, 0, 3, 2}, {1, 2, 0, 3}, {1, 2, 3, 0}, {1, 3, 0, 2}, {1, 3, 2, 0},
		{2, 0, 1, 3}, {2, 0, 3, 1}, {2, 1, 0, 3}, {2, 1, 3, 0}, {2, 3, 0, 1}, {2, 3, 1, 0},
		{3, 0, 1, 2}, {3, 0, 2, 1}, {3, 1, 0, 2}, {3, 1, 2, 0}, {3, 2, 0, 1}, {3, 2, 1, 0},
	}

	accuracyStageRatios = [constants.MaxStatStage + 1][2]uint32{
		{33, 100},  // -6
		{36, 100},  // -5
		{43, 100},  // -4
		{50, 100},  // -3
		{60, 100},  // -2
		{75, 100},  // -1
		{1, 1},     //  0
		{133, 100}, // +1
		{166, 100}, // +2
		{2, 1},     // +3
		{233, 100}, // +4
		{133, 50},  // +5
		{3, 1},     // +6
	}
)

// AccuracyStageRatio devuelve (dividendo, divisor) para un nivel de precisión/evasión [0..12] (PBH: gAccuracyStageRatios).
func AccuracyStageRatio(stage int8) (uint32, uint32) {
	if stage < 0 {
		stage = 0
	} else if int(stage) >= len(accuracyStageRatios) {
		stage = int8(len(accuracyStageRatios) - 1)
	}
	return accuracyStageRatios[stage][0], accuracyStageRatios[stage][1]
}

// --- Velocidad, Prioridad y Desempate (src/battle_main.c:4674-4935) ---

// GetBattlerTotalSpeedStat calcula la velocidad efectiva en combate incluyendo etapas, clima, habilidades, objetos,
// medalla, Viento Afín, parálisis (Gen >=7 /2 vs Gen <7 /4) y Pantano (PBH: GetBattlerTotalSpeedStat).
func (e *Engine) GetBattlerTotalSpeedStat(battler constants.BattlerID, ability constants.Ability, holdEffect constants.HoldEffect) uint32 {
	s := e.S
	bm := &s.BattleMons[battler]
	num, den := StatStageRatio(bm.StatStages[constants.StatSpeed])
	speed := uint32(bm.Speed) * num / den

	if e.HasWeatherEffect() {
		switch {
		case ability == constants.AbilitySwiftSwim && holdEffect != constants.HoldEffectUtilityUmbrella && (s.BattleWeather&constants.BWeatherRain) != 0:
			speed *= 2
		case ability == constants.AbilityChlorophyll && holdEffect != constants.HoldEffectUtilityUmbrella && (s.BattleWeather&constants.BWeatherSun) != 0:
			speed *= 2
		case ability == constants.AbilitySandRush && (s.BattleWeather&constants.BWeatherSandstorm) != 0:
			speed *= 2
		case ability == constants.AbilitySlushRush && (s.BattleWeather&constants.BWeatherIcyAny) != 0:
			speed *= 2
		}
	}

	switch {
	case ability == constants.AbilityQuickFeet && (bm.Status1&constants.Status1Any) != 0:
		speed = (speed * 150) / 100
	case ability == constants.AbilitySurgeSurfer && (s.FieldStatuses&constants.StatusFieldElectricTerrain) != 0:
		speed *= 2
	case ability == constants.AbilitySlowStart && bm.Volatiles.SlowStartTimer != 0:
		speed /= 2
	case ability == constants.AbilityProtosynthesis && !bm.Volatiles.Transformed &&
		(((s.BattleWeather&constants.BWeatherSun) != 0 && e.HasWeatherEffect()) || bm.Volatiles.BoosterEnergyActivated):
		if e.GetParadoxBoostedStatID(battler) == constants.StatSpeed {
			speed = (speed * 150) / 100
		}
	case ability == constants.AbilityQuarkDrive && !bm.Volatiles.Transformed &&
		((s.FieldStatuses&constants.StatusFieldElectricTerrain) != 0 || bm.Volatiles.BoosterEnergyActivated):
		if e.GetParadoxBoostedStatID(battler) == constants.StatSpeed {
			speed = (speed * 150) / 100
		}
	case ability == constants.AbilityUnburden && bm.Volatiles.UnburdenActive:
		speed *= 2
	}

	if (s.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeRecordedLink|constants.BattleTypeFrontier)) == 0 &&
		e.shouldGetStatBadgeBoost(s.BattleCfg.FlagBadgeBoostSpeed, battler) && s.IsOnPlayerSide(battler) {
		speed = mathutil.UQ4_12MultiplyByIntHalfDown(e.getBadgeBoostModifier(), speed)
	}

	switch {
	case holdEffect == constants.HoldEffectMachoBrace || holdEffect == constants.HoldEffectPowerItem || holdEffect == constants.HoldEffectIronBall:
		speed /= 2
	case holdEffect == constants.HoldEffectChoiceScarf && e.GetActiveGimmick(battler) != state.GimmickDynamax:
		speed = (speed * 150) / 100
	case holdEffect == constants.HoldEffectQuickPowder && bm.Species == constants.SpeciesDitto && !bm.Volatiles.Transformed:
		speed *= 2
	}

	side := s.GetBattlerSide(battler)
	if (s.SideStatuses[side] & constants.SideStatusTailwind) != 0 {
		speed *= 2
	}
	if (bm.Status1&constants.Status1Paralysis) != 0 && ability != constants.AbilityQuickFeet {
		if s.BattleCfg.ParalysisSpeed >= constants.Gen7 {
			speed /= 2
		} else {
			speed /= 4
		}
	}
	if (s.SideStatuses[side] & constants.SideStatusSwamp) != 0 {
		speed /= 4
	}
	return speed
}

// GetChosenMovePriority devuelve la prioridad del movimiento elegido por battler (PBH: GetChosenMovePriority).
func (e *Engine) GetChosenMovePriority(battler constants.BattlerID, ability constants.Ability) int32 {
	s := e.S
	s.ProtectStructs[battler].PranksterElevated = false
	move := s.GetBattlerChosenMove(battler)
	if s.ProtectStructs[battler].NoValidMoves {
		move = constants.MoveStruggle
	}
	return e.GetBattleMovePriority(battler, ability, move)
}

// GetBattleMovePriority calcula la prioridad efectiva considerando Z-Move, Max Guard, Quash, Gale Wings, Prankster, Grassy Glide y Triage
// (PBH: GetBattleMovePriority en src/battle_main.c:4754-4794).
func (e *Engine) GetBattleMovePriority(battler constants.BattlerID, ability constants.Ability, move constants.Move) int32 {
	s := e.S
	if s.Snap == nil {
		return 0
	}
	if e.GetActiveGimmick(battler) == state.GimmickZMove && !e.IsBattleMoveStatus(move) {
		if zm := e.GetUsableZMove(battler, move); zm != constants.MoveNone {
			move = zm
		}
	}
	priority := int32(s.Snap.GetMovePriority(move))
	if e.GetActiveGimmick(battler) == state.GimmickDynamax && s.Snap.GetMoveCategory(move) == constants.DamageCategoryStatus {
		return int32(s.Snap.GetMovePriority(constants.MoveMaxGuard))
	}

	switch {
	case s.ProtectStructs[battler].Quash:
		priority = -8
	case ability == constants.AbilityGaleWings &&
		(s.BattleCfg.GaleWings < constants.Gen7 || s.IsBattlerAtMaxHP(battler)) &&
		s.Snap.GetMoveType(move) == constants.TypeFlying:
		priority++
	case e.IsBattleMoveStatus(move) && e.IsAbilityAndRecord(battler, ability, constants.AbilityPrankster):
		s.ProtectStructs[battler].PranksterElevated = true
		priority++
	case s.Snap.GetMoveEffect(move) == constants.EffectGrassyGlide &&
		e.IsBattlerTerrainAffected(battler, ability, e.GetBattlerHoldEffect(battler), s.FieldStatuses, constants.StatusFieldGrassyTerrain) &&
		e.GetActiveGimmick(s.BattlerAttacker) != state.GimmickDynamax && !e.IsGimmickSelected(battler, state.GimmickDynamax):
		priority++
	case ability == constants.AbilityTriage && s.Snap.IsHealingMove(move):
		priority += 3
	}
	return priority
}

// GetWhichBattlerFasterArgs compara dos combatientes dados sus velocidades y prioridades (1 = atk primero, -1 = def primero, 0 = empate)
// (PBH: GetWhichBattlerFasterArgs en src/battle_main.c:4796-4856).
func (e *Engine) GetWhichBattlerFasterArgs(
	cv *state.BattleCalcValues,
	speed1, speed2 uint32,
	priority1, priority2 int32,
) int32 {
	s := e.S
	if priority1 < priority2 {
		return -1
	}
	if priority1 > priority2 {
		return 1
	}

	b1, b2 := cv.BattlerAtk, cv.BattlerDef
	b1Quick := s.ProtectStructs[b1].QuickDraw || s.ProtectStructs[b1].UsedCustapBerry
	b2Quick := s.ProtectStructs[b2].QuickDraw || s.ProtectStructs[b2].UsedCustapBerry
	b1Stall := cv.Abilities[b1] == constants.AbilityStall || s.ProtectStructs[b1].MyceliumMight
	b2Stall := cv.Abilities[b2] == constants.AbilityStall || s.ProtectStructs[b2].MyceliumMight

	switch {
	case b1Quick && !b2Quick:
		return 1
	case b2Quick && !b1Quick:
		return -1
	case s.ProtectStructs[b1].LaggingTail && !s.ProtectStructs[b2].LaggingTail:
		return -1
	case s.ProtectStructs[b2].LaggingTail && !s.ProtectStructs[b1].LaggingTail:
		return 1
	case b1Stall && !b2Stall:
		return -1
	case b2Stall && !b1Stall:
		return 1
	case speed1 == speed2:
		return 0
	case speed1 < speed2:
		if (s.FieldStatuses & constants.StatusFieldTrickRoom) != 0 {
			return 1
		}
		return -1
	default:
		if (s.FieldStatuses & constants.StatusFieldTrickRoom) != 0 {
			return -1
		}
		return 1
	}
}

// GetWhichBattlerFasterOrTies compara velocidad y prioridad permitiendo empate (0) (PBH: GetWhichBattlerFasterOrTies).
func (e *Engine) GetWhichBattlerFasterOrTies(cv *state.BattleCalcValues, ignoreChosenMoves bool) int32 {
	s := e.S
	b1, b2 := cv.BattlerAtk, cv.BattlerDef
	spd1 := e.GetBattlerTotalSpeedStat(b1, cv.Abilities[b1], cv.HoldEffects[b1])
	spd2 := e.GetBattlerTotalSpeedStat(b2, cv.Abilities[b2], cv.HoldEffects[b2])
	var p1, p2 int32
	if !ignoreChosenMoves {
		if s.ChosenActionByBattler[b1] == state.BActionUseMove {
			p1 = e.GetChosenMovePriority(b1, cv.Abilities[b1])
		}
		if s.ChosenActionByBattler[b2] == state.BActionUseMove {
			p2 = e.GetChosenMovePriority(b2, cv.Abilities[b2])
		}
	}
	return e.GetWhichBattlerFasterArgs(cv, spd1, spd2, p1, p2)
}

// GetWhichBattlerFaster resuelve orden estricto usando speedTieBreaks en caso de empate (PBH: GetWhichBattlerFaster).
func (e *Engine) GetWhichBattlerFaster(cv *state.BattleCalcValues, ignoreChosenMoves bool) int32 {
	res := e.GetWhichBattlerFasterOrTies(cv, ignoreChosenMoves)
	if res == 0 {
		tieIdx := int(e.S.Struct.SpeedTieBreaks) % len(battlerTieBreakOrders)
		o1 := battlerTieBreakOrders[tieIdx][cv.BattlerAtk]
		o2 := battlerTieBreakOrders[tieIdx][cv.BattlerDef]
		if o1 < o2 {
			return 1
		}
		return -1
	}
	return res
}

// --- Habilidades y Objetos Equipados ---

// IsNeutralizingGasOnField devuelve true si algún combatiente activo tiene Gas Reactivo sin Bilis (PBH: IsNeutralizingGasOnField).
func (e *Engine) IsNeutralizingGasOnField() bool {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		v := &e.S.BattleMons[b].Volatiles
		if v.NeutralizingGas && !v.GastroAcid {
			return true
		}
	}
	return false
}

// IsMoldBreakerTypeAbility indica si ability ignora habilidades rompibles del rival (PBH: IsMoldBreakerTypeAbility).
func (e *Engine) IsMoldBreakerTypeAbility(battler constants.BattlerID, ability constants.Ability) bool {
	if e.S.BattleMons[battler].Volatiles.GastroAcid {
		return false
	}
	if ability == constants.AbilityMoldBreaker ||
		ability == constants.AbilityTeravolt ||
		ability == constants.AbilityTurboblaze ||
		(ability == constants.AbilityMyceliumMight && e.IsBattleMoveStatus(e.S.CurrentMove)) {
		e.S.RecordAbilityBattle(battler, ability)
		return true
	}
	return false
}

func (e *Engine) canBreakThroughAbility(battlerAtk, battlerDef constants.BattlerID, hasAbilityShield, ignoreMoldBreaker bool) bool {
	if hasAbilityShield || ignoreMoldBreaker || battlerDef == battlerAtk {
		return false
	}
	if !e.S.Struct.MoldBreakerActive || e.S.Snap == nil {
		return false
	}
	return e.S.Snap.Abilities[e.S.BattleMons[battlerDef].Ability].Breakable
}

// GetBattlerAbilityInternal resuelve la habilidad efectiva de battler considerando Gastro Acid, Neutralizing Gas, Ability Shield y Mold Breaker
// (PBH: GetBattlerAbilityInternal en src/battle_util.c:4935-4966).
func (e *Engine) GetBattlerAbilityInternal(battler constants.BattlerID, ignoreMoldBreaker, noAbilityShield bool) constants.Ability {
	s := e.S
	if int(battler) >= len(s.BattleMons) {
		return constants.AbilityNone
	}
	bm := &s.BattleMons[battler]
	hasShield := !noAbilityShield && e.GetBattlerHoldEffectIgnoreAbility(battler) == constants.HoldEffectAbilityShield
	var cantSuppress bool
	if s.Snap != nil {
		cantSuppress = s.Snap.Abilities[bm.Ability].CantBeSuppressed
	}

	if cantSuppress {
		if bm.Volatiles.Transformed && bm.Volatiles.GastroAcid && bm.Ability == constants.AbilityComatose {
			return constants.AbilityNone
		}
		if e.canBreakThroughAbility(s.BattlerAttacker, battler, hasShield, ignoreMoldBreaker) {
			return constants.AbilityNone
		}
		return bm.Ability
	}
	if bm.Volatiles.GastroAcid {
		return constants.AbilityNone
	}
	if !hasShield && e.IsNeutralizingGasOnField() && (bm.Ability != constants.AbilityNeutralizingGas || bm.Volatiles.GastroAcid) {
		return constants.AbilityNone
	}
	if e.canBreakThroughAbility(s.BattlerAttacker, battler, hasShield, ignoreMoldBreaker) {
		return constants.AbilityNone
	}
	return bm.Ability
}

// GetBattlerAbility devuelve la habilidad activa de battler (PBH: GetBattlerAbility).
func (e *Engine) GetBattlerAbility(battler constants.BattlerID) constants.Ability {
	return e.GetBattlerAbilityInternal(battler, false, false)
}

// GetBattlerAbilityIgnoreMoldBreaker devuelve la habilidad ignorando Rompemoldes (PBH: GetBattlerAbilityIgnoreMoldBreaker).
func (e *Engine) GetBattlerAbilityIgnoreMoldBreaker(battler constants.BattlerID) constants.Ability {
	return e.GetBattlerAbilityInternal(battler, true, false)
}

// GetBattlerAbilityNoAbilityShield devuelve la habilidad ignorando Escudo Habilidad (PBH: GetBattlerAbilityNoAbilityShield).
func (e *Engine) GetBattlerAbilityNoAbilityShield(battler constants.BattlerID) constants.Ability {
	return e.GetBattlerAbilityInternal(battler, false, true)
}

// IsAbilityAndRecord comprueba si ability == want y la registra en el historial si coincide (PBH: IsAbilityAndRecord).
func (e *Engine) IsAbilityAndRecord(battler constants.BattlerID, ability, want constants.Ability) bool {
	if ability == want {
		e.S.RecordAbilityBattle(battler, ability)
		return true
	}
	return false
}

// IsAbilityOnSide devuelve battler+1 si battler o su compañero tienen ability, o 0 (PBH: IsAbilityOnSide).
func (e *Engine) IsAbilityOnSide(battler constants.BattlerID, ability constants.Ability) uint8 {
	if e.S.IsBattlerAlive(battler) && e.GetBattlerAbility(battler) == ability {
		return uint8(battler) + 1
	}
	partner := constants.BattlePartner(battler)
	if e.S.IsBattlerAlive(partner) && e.GetBattlerAbility(partner) == ability {
		return uint8(partner) + 1
	}
	return 0
}

// IsAbilityOnOpposingSide comprueba si algún rival activo tiene ability (PBH: IsAbilityOnOpposingSide).
func (e *Engine) IsAbilityOnOpposingSide(battler constants.BattlerID, ability constants.Ability) uint8 {
	return e.IsAbilityOnSide(constants.BattleOpposite(battler), ability)
}

// IsAbilityOnField devuelve battler+1 si algún combatiente vivo tiene ability, o 0 (PBH: IsAbilityOnField).
func (e *Engine) IsAbilityOnField(ability constants.Ability) uint8 {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if e.S.IsBattlerAlive(b) && e.GetBattlerAbility(b) == ability {
			return uint8(b) + 1
		}
	}
	return 0
}

// IsAbilityOnFieldExcept busca ability en cualquier combatiente vivo distinto de battler (PBH: IsAbilityOnFieldExcept).
func (e *Engine) IsAbilityOnFieldExcept(battler constants.BattlerID, ability constants.Ability) uint8 {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if b != battler && e.S.IsBattlerAlive(b) && e.GetBattlerAbility(b) == ability {
			return uint8(b) + 1
		}
	}
	return 0
}

// GetBattlerHoldEffectInternal resuelve el efecto equipado considerando Embargo, Magic Room y Klutz
// (PBH: GetBattlerHoldEffectInternal en src/battle_util.c:5762-5777).
func (e *Engine) GetBattlerHoldEffectInternal(battler constants.BattlerID, ability constants.Ability) constants.HoldEffect {
	s := e.S
	if int(battler) >= len(s.BattleMons) {
		return constants.HoldEffectNone
	}
	bm := &s.BattleMons[battler]
	if bm.Volatiles.Embargo || (s.FieldStatuses&constants.StatusFieldMagicRoom) != 0 {
		return constants.HoldEffectNone
	}
	if ability == constants.AbilityKlutz && !bm.Volatiles.GastroAcid {
		return constants.HoldEffectNone
	}
	s.PotentialItemEffectTarget = battler
	if bm.Item == constants.ItemEnigmaBerryEReader {
		return s.EnigmaBerries[battler].HoldEffect
	}
	return bag.GetItemHoldEffect(s.Snap, bm.Item)
}

// GetBattlerHoldEffect devuelve el efecto equipado activo de battler (PBH: GetBattlerHoldEffect).
func (e *Engine) GetBattlerHoldEffect(battler constants.BattlerID) constants.HoldEffect {
	return e.GetBattlerHoldEffectInternal(battler, e.GetBattlerAbility(battler))
}

// GetBattlerHoldEffectIgnoreAbility devuelve el efecto equipado ignorando Klutz (PBH: GetBattlerHoldEffectIgnoreAbility).
func (e *Engine) GetBattlerHoldEffectIgnoreAbility(battler constants.BattlerID) constants.HoldEffect {
	return e.GetBattlerHoldEffectInternal(battler, constants.AbilityNone)
}

// GetBattlerHoldEffectIgnoreNegation devuelve el efecto equipado ignorando Embargo/Magic Room/Klutz (PBH: GetBattlerHoldEffectIgnoreNegation).
func (e *Engine) GetBattlerHoldEffectIgnoreNegation(battler constants.BattlerID) constants.HoldEffect {
	s := e.S
	s.PotentialItemEffectTarget = battler
	if s.BattleMons[battler].Item == constants.ItemEnigmaBerryEReader {
		return s.EnigmaBerries[battler].HoldEffect
	}
	return bag.GetItemHoldEffect(s.Snap, s.BattleMons[battler].Item)
}

// GetBattlerHoldEffectParam devuelve el parámetro numérico del objeto equipado (PBH: GetBattlerHoldEffectParam).
func (e *Engine) GetBattlerHoldEffectParam(battler constants.BattlerID) uint8 {
	s := e.S
	if s.BattleMons[battler].Item == constants.ItemEnigmaBerryEReader {
		return s.EnigmaBerries[battler].HoldEffectParam
	}
	return bag.GetItemHoldEffectParam(s.Snap, s.BattleMons[battler].Item)
}

// --- Tipos, Grounding, Clima y Terreno ---

// GetBattlerTypes devuelve los 3 tipos efectivos del combatiente considerando Tera y Respiro (PBH: GetBattlerTypes en src/battle_util.c:9701-9729).
func (e *Engine) GetBattlerTypes(battler constants.BattlerID, ignoreTera bool) [3]constants.Type {
	s := e.S
	isTera := e.GetActiveGimmick(battler) == state.GimmickTera
	if !ignoreTera && isTera {
		if teraType := e.GetBattlerTeraType(battler); teraType != constants.TypeStellar {
			return [3]constants.Type{teraType, teraType, teraType}
		}
	}
	types := s.BattleMons[battler].Types
	if !isTera && s.BattleMons[battler].Volatiles.RoostActive {
		if types[0] == constants.TypeFlying && types[1] == constants.TypeFlying {
			if s.BattleCfg.RoostPureFlying >= constants.Gen5 {
				types[0], types[1] = constants.TypeNormal, constants.TypeNormal
			} else {
				types[0], types[1] = constants.TypeMystery, constants.TypeMystery
			}
		} else if types[0] == constants.TypeFlying {
			types[0] = constants.TypeMystery
		} else if types[1] == constants.TypeFlying {
			types[1] = constants.TypeMystery
		}
	}
	return types
}

// IsBattlerGroundedInverseCheck comprueba si battler toca el suelo (PBH: IsBattlerGroundedInverseCheck en src/battle_util.c:5947-5967).
func (e *Engine) IsBattlerGroundedInverseCheck(
	battler constants.BattlerID,
	ability constants.Ability,
	holdEffect constants.HoldEffect,
	checkInverse bool,
	isAnticipation bool,
) bool {
	s := e.S
	v := &s.BattleMons[battler].Volatiles
	if holdEffect == constants.HoldEffectIronBall {
		return true
	}
	if (s.FieldStatuses&constants.StatusFieldGravity) != 0 && !isAnticipation {
		return true
	}
	if s.BattleCfg.RootedGrounding >= constants.Gen4 && v.Root {
		return true
	}
	if v.SmackDown {
		return true
	}
	if v.Telekinesis || v.MagnetRise || holdEffect == constants.HoldEffectAirBalloon || ability == constants.AbilityLevitate {
		return false
	}
	if state.HasAnyType(e.GetBattlerTypes(battler, false), constants.TypeFlying) && (!checkInverse || !e.IsInverseBattle()) {
		return false
	}
	return true
}

// IsBattlerGrounded devuelve true si battler está tocando el suelo (PBH: IsBattlerGrounded).
func (e *Engine) IsBattlerGrounded(battler constants.BattlerID, ability constants.Ability, holdEffect constants.HoldEffect) bool {
	return e.IsBattlerGroundedInverseCheck(battler, ability, holdEffect, false, false)
}

// IsBattlerTerrainAffected comprueba si battler es afectado por terrainFlag (PBH: IsBattlerTerrainAffected).
func (e *Engine) IsBattlerTerrainAffected(
	battler constants.BattlerID,
	ability constants.Ability,
	holdEffect constants.HoldEffect,
	fieldStatus constants.FieldStatus,
	terrainFlag constants.FieldStatus,
) bool {
	if (fieldStatus & terrainFlag) == 0 {
		return false
	}
	if e.IsSemiInvulnerable(battler, constants.CheckAll) {
		return false
	}
	return e.IsBattlerGrounded(battler, ability, holdEffect)
}

// IsAnyTerrainAffected comprueba si battler recibe efecto de cualquier campo activo (PBH: IsAnyTerrainAffected).
func (e *Engine) IsAnyTerrainAffected(battler constants.BattlerID, ability constants.Ability, holdEffect constants.HoldEffect, fieldStatus constants.FieldStatus) bool {
	return e.IsBattlerTerrainAffected(battler, ability, holdEffect, fieldStatus, constants.StatusFieldTerrainAny)
}

// HasWeatherEffect devuelve false si hay Aclimatación o Bucle Aire activo en campo (PBH: HasWeatherEffect en src/battle_util.c:9967-9985).
func (e *Engine) HasWeatherEffect() bool {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if !e.S.IsBattlerAlive(b) {
			continue
		}
		ab := e.GetBattlerAbility(b)
		if ab == constants.AbilityCloudNine || ab == constants.AbilityAirLock {
			return false
		}
	}
	return true
}

// IsBattlerWeatherAffected comprueba si battler sufre los efectos de weatherFlags considerando Utility Umbrella
// (PBH: IsBattlerWeatherAffected en src/battle_util.c:9439-9450).
func (e *Engine) IsBattlerWeatherAffected(battler constants.BattlerID, weatherFlags constants.BattleWeatherFlag) bool {
	if (e.S.BattleWeather&weatherFlags) != 0 && e.HasWeatherEffect() {
		if (e.S.BattleWeather&(constants.BWeatherSun|constants.BWeatherRain)) != 0 &&
			e.GetBattlerHoldEffect(battler) == constants.HoldEffectUtilityUmbrella {
			return false
		}
		return true
	}
	return false
}

// GetCurrentBattleWeather devuelve el enum BattleWeather activo o 0xFF si no hay clima (PBH: GetCurrentBattleWeather).
func (e *Engine) GetCurrentBattleWeather() uint8 {
	w := e.S.BattleWeather
	switch {
	case (w & constants.BWeatherRainNormal) != 0:
		return uint8(constants.BattleWeatherRain)
	case (w & constants.BWeatherRainDownpour) != 0:
		return uint8(constants.BattleWeatherRainDownpour)
	case (w & constants.BWeatherRainPrimal) != 0:
		return uint8(constants.BattleWeatherRainPrimal)
	case (w & constants.BWeatherSunNormal) != 0:
		return uint8(constants.BattleWeatherSun)
	case (w & constants.BWeatherSunPrimal) != 0:
		return uint8(constants.BattleWeatherSunPrimal)
	case (w & constants.BWeatherSandstorm) != 0:
		return uint8(constants.BattleWeatherSandstorm)
	case (w & constants.BWeatherHail) != 0:
		return uint8(constants.BattleWeatherHail)
	case (w & constants.BWeatherSnow) != 0:
		return uint8(constants.BattleWeatherSnow)
	case (w & constants.BWeatherFog) != 0:
		return uint8(constants.BattleWeatherFog)
	case (w & constants.BWeatherStrongWinds) != 0:
		return uint8(constants.BattleWeatherStrongWinds)
	default:
		return 0xFF
	}
}

// --- Peso, Contacto, Precisión, Limitaciones y Targeting ---

// GetBattlerWeight devuelve el peso efectivo en hectogramos (Heavy/Light Metal, Piedra Pómez, Aligerar)
// (PBH: GetBattlerWeight en src/battle_util.c:5986-6016).
func (e *Engine) GetBattlerWeight(battler constants.BattlerID) uint32 {
	s := e.S
	var weight uint32
	if s.Snap != nil {
		weight = uint32(s.Snap.Species[s.BattleMons[battler].Species].Weight)
	}
	ab := e.GetBattlerAbility(battler)
	if ab == constants.AbilityHeavyMetal {
		weight *= 2
	} else if ab == constants.AbilityLightMetal {
		weight /= 2
	}
	if e.GetBattlerHoldEffect(battler) == constants.HoldEffectFloatStone {
		weight /= 2
	}
	for i := uint8(0); i < s.BattleMons[battler].Volatiles.AutotomizeCount; i++ {
		if weight > 1000 {
			weight -= 1000
		} else {
			weight = 1
			break
		}
	}
	if weight == 0 {
		weight = 1
	}
	return weight
}

// CountBattlerStatIncreases suma los niveles positivos sobre DefaultStatStage (PBH: CountBattlerStatIncreases).
func (e *Engine) CountBattlerStatIncreases(battler constants.BattlerID, countEvasionAcc bool) uint32 {
	var count uint32
	for i := constants.Stat(0); i < constants.NumBattleStats; i++ {
		if (i == constants.StatAcc || i == constants.StatEvasion) && !countEvasionAcc {
			continue
		}
		if st := e.S.BattleMons[battler].StatStages[i]; st > constants.DefaultStatStage {
			count += uint32(st - constants.DefaultStatStage)
		}
	}
	return count
}

// IsMoveMakingContact determina si move hace contacto considerando Shell Side Arm, Punching Glove y Long Reach
// (PBH: IsMoveMakingContact en src/battle_util.c:5808-5826).
func (e *Engine) IsMoveMakingContact(
	battlerAtk, battlerDef constants.BattlerID,
	abilityAtk constants.Ability,
	holdEffectAtk constants.HoldEffect,
	move constants.Move,
) bool {
	s := e.S
	if s.Snap == nil {
		return false
	}
	makes := s.Snap.MoveMakesContact(move) ||
		(s.Snap.GetMoveEffect(move) == constants.EffectShellSideArm &&
			s.Struct.ShellSideArmCategory[battlerAtk][battlerDef] == constants.DamageCategoryPhysical)
	if !makes {
		return false
	}
	if holdEffectAtk == constants.HoldEffectPunchingGlove && s.Snap.IsPunchingMove(move) {
		s.RecordItemEffectBattle(battlerAtk, constants.HoldEffectPunchingGlove)
		return false
	}
	if abilityAtk == constants.AbilityLongReach {
		s.RecordAbilityBattle(battlerAtk, constants.AbilityLongReach)
		return false
	}
	return true
}

// CanMoveSkipAccuracyCalc indica si move omite el cálculo de precisión (Lock-On, Toxic Veneno, No Guard, Z-Move, clima, etc.)
// (PBH: CanMoveSkipAccuracyCalc en src/battle_util.c:10285-10353).
func (e *Engine) CanMoveSkipAccuracyCalc(
	battlerAtk, battlerDef constants.BattlerID,
	abilityAtk, abilityDef constants.Ability,
	move constants.Move,
	option state.ResultOption,
) bool {
	s := e.S
	if s.Snap == nil {
		return false
	}
	moveEffect := s.Snap.GetMoveEffect(move)
	defV := &s.BattleMons[battlerDef].Volatiles
	effect := false
	recordedAbility := constants.AbilityNone

	switch {
	case (defV.LockOn != 0 && defV.BattlerWithSureHit == battlerAtk) ||
		(s.Snap.MoveAlwaysHitsOnSameType(move, s.BattleCfg.ToxicNeverMiss) && state.HasAnyType(e.GetBattlerTypes(battlerAtk, false), s.Snap.GetMoveType(move))) ||
		defV.GlaiveRush:
		effect = true
	case abilityAtk == constants.AbilityNoGuard &&
		defV.SemiInvulnerable != constants.StateCommander &&
		(moveEffect != constants.EffectSkyDrop || s.Struct.SkyDropTargets[battlerDef] == state.SkyDropNoTarget):
		effect = true
		recordedAbility = constants.AbilityNoGuard
	case abilityDef == constants.AbilityNoGuard &&
		(moveEffect != constants.EffectSkyDrop || s.Struct.SkyDropTargets[battlerDef] == state.SkyDropNoTarget):
		effect = true
		recordedAbility = constants.AbilityNoGuard
	case defV.Telekinesis && !e.IsSemiInvulnerable(battlerDef, constants.CheckAll) && moveEffect != constants.EffectOHKO:
		effect = true
	case s.Struct.BattlerState[battlerDef].PursuitTarget:
		effect = true
	case e.GetActiveGimmick(battlerAtk) == state.GimmickZMove && !e.IsSemiInvulnerable(battlerDef, constants.CheckAll):
		effect = true
	case s.BattleCfg.MinimizeDmgAcc >= constants.Gen6 && defV.Minimize && s.Snap.MoveIncreasesPowerToMinimizedTargets(move):
		effect = true
	case s.Snap.GetMoveAccuracy(move) == 0:
		effect = true
	}

	if !effect && e.HasWeatherEffect() {
		if s.Snap.MoveAlwaysHitsInRain(move) && e.IsBattlerWeatherAffected(battlerDef, constants.BWeatherRain) {
			return true
		}
		if (s.BattleWeather&constants.BWeatherIcyAny) != 0 && s.Snap.MoveAlwaysHitsInHailSnow(move) {
			return true
		}
	}

	if recordedAbility != constants.AbilityNone && option == state.ResultRunScript {
		s.RecordAbilityBattle(battlerAtk, recordedAbility)
	}
	return effect
}

// GetTotalAccuracy calcula la precisión final de move considerando etapas, habilidades, objetos, clima, Gravedad y Micle Berry
// (PBH: GetTotalAccuracy en src/battle_util.c:10355-10474).
func (e *Engine) GetTotalAccuracy(
	battlerAtk, battlerDef constants.BattlerID,
	move constants.Move,
	atkAbility, defAbility constants.Ability,
	atkHoldEffect, defHoldEffect constants.HoldEffect,
) uint32 {
	s := e.S
	if s.Snap == nil {
		return 100
	}
	atkParam := uint32(e.GetBattlerHoldEffectParam(battlerAtk))
	defParam := uint32(e.GetBattlerHoldEffectParam(battlerDef))
	s.PotentialItemEffectTarget = battlerDef

	accStage := s.BattleMons[battlerAtk].StatStages[constants.StatAcc]
	evasionStage := s.BattleMons[battlerDef].StatStages[constants.StatEvasion]
	if atkAbility == constants.AbilityUnaware || atkAbility == constants.AbilityKeenEye || atkAbility == constants.AbilityMindsEye ||
		(s.BattleCfg.IlluminateEffect >= constants.Gen9 && atkAbility == constants.AbilityIlluminate) {
		evasionStage = constants.DefaultStatStage
	}
	if s.Snap.MoveIgnoresDefenseEvasionStages(move) {
		evasionStage = constants.DefaultStatStage
	}
	if defAbility == constants.AbilityUnaware {
		accStage = constants.DefaultStatStage
	}

	var buff int8
	if s.BattleMons[battlerDef].Volatiles.Foresight || s.BattleMons[battlerDef].Volatiles.MiracleEye {
		buff = accStage
	} else {
		buff = accStage + constants.DefaultStatStage - evasionStage
	}
	if buff < constants.MinStatStage {
		buff = constants.MinStatStage
	}
	if buff > constants.MaxStatStage {
		buff = constants.MaxStatStage
	}

	moveAcc := uint32(s.Snap.GetMoveAccuracy(move))
	if e.IsBattlerWeatherAffected(battlerDef, constants.BWeatherSun) && s.Snap.MoveHas50AccuracyInSun(move) {
		moveAcc = 50
	}
	if defAbility == constants.AbilityWonderSkin && e.IsBattleMoveStatus(move) && moveAcc > 50 {
		moveAcc = 50
	}

	divd, divr := AccuracyStageRatio(buff)
	calc := (divd * moveAcc) / divr

	switch atkAbility {
	case constants.AbilityCompoundEyes:
		calc = (calc * 130) / 100
	case constants.AbilityVictoryStar:
		calc = (calc * 110) / 100
	case constants.AbilityHustle:
		if e.IsBattleMovePhysical(move) {
			calc = (calc * 80) / 100
		}
	}

	switch defAbility {
	case constants.AbilitySandVeil:
		if (s.BattleWeather&constants.BWeatherSandstorm) != 0 && e.HasWeatherEffect() {
			calc = (calc * 80) / 100
		}
	case constants.AbilitySnowCloak:
		if (s.BattleWeather&constants.BWeatherIcyAny) != 0 && e.HasWeatherEffect() {
			calc = (calc * 80) / 100
		}
	case constants.AbilityTangledFeet:
		if s.BattleMons[battlerDef].Volatiles.ConfusionTurns != 0 {
			calc = (calc * 50) / 100
		}
	}

	atkAlly := constants.BattlePartner(battlerAtk)
	if s.IsBattlerAlive(atkAlly) && e.GetBattlerAbility(atkAlly) == constants.AbilityVictoryStar {
		calc = (calc * 110) / 100
	}

	if s.Snap.MoveHasIncreasedAccByTenOnSameType(move) && !state.HasAnyType(e.GetBattlerTypes(battlerAtk, false), s.Snap.GetMoveType(move)) {
		calc = (calc * 110) / 100
	}

	switch atkHoldEffect {
	case constants.HoldEffectWideLens:
		calc = (calc * (100 + atkParam)) / 100
	case constants.HoldEffectZoomLens:
		if e.HasBattlerActedThisTurn(battlerDef) {
			calc = (calc * (100 + atkParam)) / 100
		}
	}

	if defHoldEffect == constants.HoldEffectEvasionUp && defParam <= 100 {
		calc = (calc * (100 - defParam)) / 100
	}
	if s.Struct.BattlerState[battlerAtk].UsedMicleBerry {
		if atkAbility == constants.AbilityRipen {
			calc = (calc * 140) / 100
		} else {
			calc = (calc * 120) / 100
		}
	}
	if (s.FieldStatuses & constants.StatusFieldGravity) != 0 {
		calc = (calc * 5) / 3
	}
	if e.HasWeatherEffect() && (s.BattleWeather&constants.BWeatherFog) != 0 {
		calc = (calc * 60) / 100
	}
	return calc
}

// CheckMoveLimitations devuelve la máscara de 4 bits de movimientos bloqueados de battler
// (PBH: CheckMoveLimitations en src/battle_util.c:1636-1706).
func (e *Engine) CheckMoveLimitations(battler constants.BattlerID, unusableMoves uint8, check state.MoveLimitation) uint8 {
	s := e.S
	if s.Snap == nil {
		return unusableMoves
	}
	holdEffect := e.GetBattlerHoldEffect(battler)
	choicedMove := s.Struct.ChoicedMove[battler]
	s.PotentialItemEffectTarget = battler
	bm := &s.BattleMons[battler]

	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		move := bm.Moves[i]
		moveEffect := s.Snap.GetMoveEffect(move)
		switch {
		case (check&state.MoveLimitationZeroMove) != 0 && move == constants.MoveNone:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationPP) != 0 && bm.PP[i] == 0:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationPlaceholder) != 0 && moveEffect == constants.EffectPlaceholder:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationDisabled) != 0 && move == bm.Volatiles.DisabledMove:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationTormented) != 0 && move == s.LastMoves[battler] && bm.Volatiles.Torment:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationTaunt) != 0 && bm.Volatiles.TauntTimer != 0 &&
			e.IsBattleMoveStatus(move) && (s.BattleCfg.TauntMeFirst < constants.Gen5 || moveEffect != constants.EffectMeFirst):
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationImprison) != 0 && e.GetImprisonedMovesCount(battler, move) != 0:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationEncore) != 0 && bm.Volatiles.EncoreTimer != 0 && bm.Volatiles.EncoredMove != move:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationChoiceItem) != 0 && bag.IsHoldEffectChoice(holdEffect) &&
			choicedMove != constants.MoveNone && choicedMove != constants.MoveUnavailable && choicedMove != move:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationAssaultVest) != 0 && holdEffect == constants.HoldEffectAssaultVest &&
			e.IsBattleMoveStatus(move) && moveEffect != constants.EffectMeFirst:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationGravity) != 0 && (s.FieldStatuses&constants.StatusFieldGravity) != 0 && s.Snap.IsMoveGravityBanned(move):
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationHealBlock) != 0 && bm.Volatiles.HealBlock && s.Snap.IsHealingMove(move):
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationBelch) != 0 && moveEffect == constants.EffectBelch &&
			(s.GetBattlerPartyState(battler) == nil || !s.GetBattlerPartyState(battler).AteBerry):
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationThroatChop) != 0 && bm.Volatiles.ThroatChopTimer > 0 && s.Snap.IsSoundMove(move):
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationStuffCheeks) != 0 && moveEffect == constants.EffectStuffCheeks &&
			bag.GetItemPocket(s.Snap, bm.Item) != constants.PocketBerries:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationChoiceItem) != 0 && e.GetBattlerAbility(battler) == constants.AbilityGorillaTactics &&
			choicedMove != constants.MoveNone && choicedMove != constants.MoveUnavailable && choicedMove != move:
			unusableMoves |= 1 << i
		case (check&state.MoveLimitationCantUseTwice) != 0 && s.Snap.MoveCantBeUsedTwice(move) && move == s.LastResultingMoves[battler]:
			unusableMoves |= 1 << i
		}
	}
	return unusableMoves
}

// AreAllMovesUnusable comprueba si los 4 movimientos de battler están bloqueados (PBH: AreAllMovesUnusable).
func (e *Engine) AreAllMovesUnusable(battler constants.BattlerID) bool {
	const allMovesMask = (1 << constants.MaxMonMoves) - 1
	unusable := e.CheckMoveLimitations(battler, 0, state.MoveLimitationsAll)
	if unusable == allMovesMask {
		e.S.ProtectStructs[battler].NoValidMoves = true
		e.S.SelectionScripts[battler] = state.ScriptNoMovesLeft
		return true
	}
	e.S.ProtectStructs[battler].NoValidMoves = false
	return false
}

// GetImprisonedMovesCount cuenta cuántos rivales con Cerca conocen move (PBH: GetImprisonedMovesCount).
func (e *Engine) GetImprisonedMovesCount(battler constants.BattlerID, move constants.Move) uint8 {
	s := e.S
	var count uint8
	side := s.GetBattlerSide(battler)
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if side != s.GetBattlerSide(b) && s.BattleMons[b].Volatiles.Imprison {
			for j := 0; j < constants.MaxMonMoves; j++ {
				if s.BattleMons[b].Moves[j] == move {
					count++
					break
				}
			}
		}
	}
	return count
}

// GetBattlerMoveTargetType resuelve el MoveTarget efectivo considerando Curse, Expanding Force en terreno y Tera Starstorm
// (PBH: GetBattlerMoveTargetType en src/battle_util.c:9459-9470).
func (e *Engine) GetBattlerMoveTargetType(battler constants.BattlerID, move constants.Move) constants.MoveTarget {
	s := e.S
	if s.Snap == nil {
		return constants.TargetSelected
	}
	effect := s.Snap.GetMoveEffect(move)
	if effect == constants.EffectCurse && !state.HasAnyType(e.GetBattlerTypes(battler, false), constants.TypeGhost) {
		return constants.TargetUser
	}
	if effect == constants.EffectTerrainBoost &&
		s.Snap.GetMoveTerrainBoostHitsBothFoes(move) &&
		e.IsBattlerTerrainAffected(battler, e.GetBattlerAbility(battler), e.GetBattlerHoldEffect(battler), s.FieldStatuses, constants.FieldStatus(s.Snap.GetMoveTerrainBoostTerrain(move))) {
		return constants.TargetBoth
	}
	if effect == constants.EffectTeraStarstorm && s.BattleMons[battler].Species == constants.SpeciesTerapagosStellar {
		return constants.TargetBoth
	}
	return s.Snap.GetMoveTarget(move)
}

// CanTargetBattler valida si battlerAtk puede seleccionar a battlerDef como objetivo de move (PBH: CanTargetBattler).
func (e *Engine) CanTargetBattler(battlerAtk, battlerDef constants.BattlerID, move constants.Move) bool {
	s := e.S
	if s.Snap != nil && s.Snap.GetMoveEffect(move) == constants.EffectHitEnemyHealAlly &&
		s.IsBattlerAlly(battlerAtk, battlerDef) && s.BattleMons[battlerAtk].Volatiles.HealBlock {
		return false
	}
	if s.IsBattlerAlly(battlerAtk, battlerDef) &&
		(e.GetActiveGimmick(battlerAtk) == state.GimmickDynamax || e.IsGimmickSelected(battlerAtk, state.GimmickDynamax)) {
		return false
	}
	return true
}

// SetRandomTarget elige un rival vivo aleatorio para battlerAtk (PBH: SetRandomTarget en src/battle_util.c:5579-5600).
func (e *Engine) SetRandomTarget(battlerAtk constants.BattlerID) constants.BattlerID {
	s := e.S
	var targets [2]constants.BattlerPosition
	if s.GetBattlerSide(battlerAtk) == constants.BSidePlayer {
		targets = [2]constants.BattlerPosition{constants.BPositionOpponentLeft, constants.BPositionOpponentRight}
	} else {
		targets = [2]constants.BattlerPosition{constants.BPositionPlayerLeft, constants.BPositionPlayerRight}
	}
	if s.IsDoubleBattle() {
		pick := s.RNG.RandomUniform(rng.RNGRandomTarget, 0, 1)
		target := s.GetBattlerAtPosition(targets[pick])
		if !s.IsBattlerAlive(target) {
			target ^= constants.BitFlank
		}
		return target
	}
	return s.GetBattlerAtPosition(targets[0])
}

// GetMoveTargetCount devuelve cuántos objetivos vivos alcanza el movimiento para modificador de daño multiobjetivo
// (PBH: GetMoveTargetCount en src/battle_util.c:6054-6080).
func (e *Engine) GetMoveTargetCount(ctx *state.BattleContext) uint32 {
	s := e.S
	switch e.GetBattlerMoveTargetType(ctx.BattlerAtk, ctx.Move) {
	case constants.TargetBoth:
		var cnt uint32
		if (s.AbsentBattlerFlags & (1 << ctx.BattlerDef)) == 0 {
			cnt++
		}
		if (s.AbsentBattlerFlags & (1 << constants.BattlePartner(ctx.BattlerDef))) == 0 {
			cnt++
		}
		return cnt
	case constants.TargetFoesAndAlly:
		var cnt uint32
		if (s.AbsentBattlerFlags & (1 << ctx.BattlerDef)) == 0 {
			cnt++
		}
		if (s.AbsentBattlerFlags & (1 << constants.BattlePartner(ctx.BattlerDef))) == 0 {
			cnt++
		}
		if (s.AbsentBattlerFlags & (1 << constants.BattlePartner(ctx.BattlerAtk))) == 0 {
			cnt++
		}
		return cnt
	case constants.TargetOpponentsField:
		return 1
	case constants.TargetUser:
		if s.IsBattlerAlive(ctx.BattlerAtk) {
			return 1
		}
		return 0
	default:
		if s.IsBattlerAlive(ctx.BattlerDef) {
			return 1
		}
		return 0
	}
}

// GetBattlerVisualSpecies devuelve la especie aparente considerando Ilusión (PBH: GetBattlerVisualSpecies).
func (e *Engine) GetBattlerVisualSpecies(battler constants.BattlerID) constants.SpeciesID {
	if sp := e.GetIllusionMonSpecies(battler); sp != constants.SpeciesNone {
		return sp
	}
	return e.S.BattleMons[battler].Species
}

// GetIllusionMonSpecies devuelve la especie del Pokémon que disfraza a battler con Ilusión, o SpeciesNone (PBH: GetIllusionMonSpecies).
func (e *Engine) GetIllusionMonSpecies(battler constants.BattlerID) constants.SpeciesID {
	ill := &e.S.Struct.Illusion[battler]
	if ill.State == state.IllusionOn && ill.Mon != nil {
		return ill.Mon.Box.Species
	}
	return constants.SpeciesNone
}

// IsPartnerMonFromSameTrainer indica si el compañero del mismo bando pertenece al mismo entrenador (PBH: IsPartnerMonFromSameTrainer).
func (e *Engine) IsPartnerMonFromSameTrainer(battler constants.BattlerID) bool {
	if !e.S.IsOnPlayerSide(battler) {
		return (e.S.BattleTypeFlags & constants.BattleTypeTwoOpponents) == 0
	}
	return (e.S.BattleTypeFlags & constants.BattleTypeMulti) == 0
}

// GetBattlerGender devuelve el género del combatiente (PBH: GetGenderFromSpeciesAndPersonality).
func (e *Engine) GetBattlerGender(battler constants.BattlerID) constants.MonGender {
	bm := &e.S.BattleMons[battler]
	return entity.GetGenderFromSpeciesAndPersonality(e.S.Snap, bm.Species, bm.Personality)
}

// AreBattlersOfSameGender indica si ambos combatientes tienen el mismo género no neutro (PBH: AreBattlersOfSameGender).
func (e *Engine) AreBattlersOfSameGender(b1, b2 constants.BattlerID) bool {
	g1 := e.GetBattlerGender(b1)
	g2 := e.GetBattlerGender(b2)
	return g1 != constants.MonGenderless && g1 == g2
}

// AreBattlersOfOppositeGender indica si ambos combatientes tienen géneros opuestos no neutros (PBH: AreBattlersOfOppositeGender).
func (e *Engine) AreBattlersOfOppositeGender(b1, b2 constants.BattlerID) bool {
	g1 := e.GetBattlerGender(b1)
	g2 := e.GetBattlerGender(b2)
	return g1 != constants.MonGenderless && g2 != constants.MonGenderless && g1 != g2
}

// GetParadoxHighestStatID determina la stat más alta (Atk/Def/SpAtk/SpDef/Spe con etapas y Wonder Room) para Protosíntesis/Carga Cuark
// (PBH: GetParadoxHighestStatId en src/battle_util.c:5169-5203).
func (e *Engine) GetParadoxHighestStatID(battler constants.BattlerID) constants.Stat {
	s := e.S
	bm := &s.BattleMons[battler]
	wonderRoom := (s.FieldStatuses & constants.StatusFieldWonderRoom) != 0
	statVal := func(st constants.Stat) uint32 {
		var raw uint32
		switch st {
		case constants.StatAtk:
			raw = uint32(bm.Attack)
		case constants.StatDef:
			if wonderRoom {
				raw = uint32(bm.SpDefense)
			} else {
				raw = uint32(bm.Defense)
			}
		case constants.StatSpAtk:
			raw = uint32(bm.SpAttack)
		case constants.StatSpDef:
			if wonderRoom {
				raw = uint32(bm.Defense)
			} else {
				raw = uint32(bm.SpDefense)
			}
		case constants.StatSpeed:
			raw = uint32(bm.Speed)
		}
		num, den := StatStageRatio(bm.StatStages[st])
		return raw * num / den
	}

	order := [...]constants.Stat{constants.StatAtk, constants.StatDef, constants.StatSpAtk, constants.StatSpDef, constants.StatSpeed}
	bestID := constants.StatAtk
	bestVal := statVal(constants.StatAtk)
	for _, st := range order[1:] {
		if v := statVal(st); v > bestVal {
			bestVal = v
			bestID = st
		}
	}
	return bestID
}

// GetParadoxBoostedStatID devuelve (y cachea en Volatiles.ParadoxBoostedStat) la stat potenciada por Protosíntesis/Carga Cuark
// (PBH: GetParadoxBoostedStatId en src/battle_util.c:5219-5225).
func (e *Engine) GetParadoxBoostedStatID(battler constants.BattlerID) constants.Stat {
	v := &e.S.BattleMons[battler].Volatiles
	if v.ParadoxBoostedStat == 0 {
		v.ParadoxBoostedStat = e.GetParadoxHighestStatID(battler)
	}
	return v.ParadoxBoostedStat
}

// GetScaledHPFraction devuelve la fracción entera de HP en escala [0..scale] (PBH: GetScaledHPFraction).
func GetScaledHPFraction(hp, maxHP, scale uint32) uint32 {
	if maxHP == 0 {
		return 0
	}
	return hp * scale / maxHP
}

func getMoveSlot(moves [constants.MaxMonMoves]constants.Move, move constants.Move) int {
	for i := 0; i < constants.MaxMonMoves; i++ {
		if moves[i] == move {
			return i
		}
	}
	return constants.MaxMonMoves
}
