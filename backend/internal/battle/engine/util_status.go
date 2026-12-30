// PBH Ref: src/battle_util.c (estados, formas, Mega/UltraBurst, categorías, bloques, PrepareStringBattle),
// src/battle_script_commands.c (HasBattlerActedThisTurn, GetBattlerTurnOrderNum, UproarWakeUpCheck, Does*BlockMove, Is*Protected),
// src/battle_move_resolution.c (GetNaturePowerMove)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// --- Helpers internos de especie/forma ---

func (e *Engine) getFormIDFromFormSpeciesID(formSpeciesID constants.SpeciesID) uint8 {
	tbl := entity.GetSpeciesFormTable(e.S.Snap, formSpeciesID)
	if len(tbl) == 0 {
		return 0
	}
	var targetFormID uint8
	for _, sp := range tbl {
		if uint16(sp) == entity.FormSpeciesEnd {
			break
		}
		if sp == formSpeciesID {
			break
		}
		targetFormID++
	}
	return targetFormID
}

func (e *Engine) buildFormChangeEnv() entity.FormChangeEnv {
	var moveCat constants.DamageCategory
	if e.S.CurrentMove != constants.MoveNone {
		moveCat = e.GetBattleMoveCategory(e.S.CurrentMove)
	}
	return entity.FormChangeEnv{
		BattleEnvironment:  e.S.BattleEnvironment,
		CurrentMove:        e.S.CurrentMove,
		BattleWeather:      e.S.BattleWeather,
		HasWeatherEffect:   e.HasWeatherEffect(),
		BattleMoveCategory: moveCat,
	}
}

func (e *Engine) getTypeDamageCategory(t constants.Type) constants.DamageCategory {
	if e.S.Snap != nil {
		if info, ok := e.S.Snap.Types[t]; ok {
			return info.DamageCategory
		}
	}
	if t >= constants.TypeMystery && t <= constants.TypeFairy {
		return constants.DamageCategorySpecial
	}
	return constants.DamageCategoryPhysical
}

// --- Categoría y tipo efectivo de movimientos en batalla ---

// GetBattleMoveType devuelve el tipo efectivo de un movimiento en batalla (PBH: GetBattleMoveType en src/battle_util.c:9821-9834).
func (e *Engine) GetBattleMoveType(move constants.Move) constants.Type {
	if e.S.Struct.DynamicMoveType != 0 {
		return constants.Type(e.S.Struct.DynamicMoveType & state.DynamicTypeMask)
	}
	effect := e.S.Snap.GetMoveEffect(move)
	if e.S.BattleCfg.UpdatedMoveTypes < constants.Gen5 &&
		(effect == constants.EffectBeatUp || effect == constants.EffectFutureSight) {
		return constants.TypeMystery
	}
	return e.S.Snap.GetMoveType(move)
}

func (e *Engine) swapMoveDamageCategory(move constants.Move) constants.DamageCategory {
	if e.S.Snap.GetMoveCategory(move) == constants.DamageCategoryPhysical {
		return constants.DamageCategorySpecial
	}
	return constants.DamageCategoryPhysical
}

// IsBattleMoveStatus indica si el movimiento es de estado (PBH: IsBattleMoveStatus en include/battle.h:742).
func (e *Engine) IsBattleMoveStatus(move constants.Move) bool {
	return e.S.Snap.GetMoveCategory(move) == constants.DamageCategoryStatus
}

// GetBattleMoveCategory devuelve la categoría efectiva del movimiento en batalla
// respetando swapDamageCategory, categoryOverride (Z/Max) y PhysicalSpecialSplit (PBH: GetBattleMoveCategory en src/battle_util.c:9085-9101).
func (e *Engine) GetBattleMoveCategory(move constants.Move) constants.DamageCategory {
	if e.S.Struct.SwapDamageCategory {
		return e.swapMoveDamageCategory(move)
	}
	if IsZMove(move) || IsMaxMove(move) {
		return e.S.Struct.CategoryOverride
	}
	if e.IsBattleMoveStatus(move) {
		return constants.DamageCategoryStatus
	}
	if e.S.BattleCfg.PhysicalSpecialSplit < constants.Gen4 {
		return e.getTypeDamageCategory(e.GetBattleMoveType(move))
	}
	return e.S.Snap.GetMoveCategory(move)
}

// IsBattleMovePhysical indica si la categoría efectiva es física (PBH: IsBattleMovePhysical).
func (e *Engine) IsBattleMovePhysical(move constants.Move) bool {
	return e.GetBattleMoveCategory(move) == constants.DamageCategoryPhysical
}

// IsBattleMoveSpecial indica si la categoría efectiva es especial (PBH: IsBattleMoveSpecial).
func (e *Engine) IsBattleMoveSpecial(move constants.Move) bool {
	return e.GetBattleMoveCategory(move) == constants.DamageCategorySpecial
}

// GetReflectDamageMoveDamageCategory determina la categoría reflejada por Counter/Mirror Coat/Metal Burst/Comeuppance
// (PBH: GetReflectDamageMoveDamageCategory en src/battle_util.c:304-319).
func (e *Engine) GetReflectDamageMoveDamageCategory(battler constants.BattlerID, move constants.Move) constants.DamageCategory {
	cats := e.S.Snap.GetMoveReflectDamageCategories(move)
	if cats == 1<<uint(constants.DamageCategoryPhysical) {
		return constants.DamageCategoryPhysical
	}
	if cats == 1<<uint(constants.DamageCategorySpecial) {
		return constants.DamageCategorySpecial
	}
	if e.S.ProtectStructs[battler].LastHitBySpecialMove {
		return constants.DamageCategorySpecial
	}
	return constants.DamageCategoryPhysical
}

// --- Consultas de orden de turno, objetivos y estadísticas ---

// HasBattlerActedThisTurn indica si battler ya actuó o está actuando en el turno actual (PBH: HasBattlerActedThisTurn en src/battle_script_commands.c:2190).
func (e *Engine) HasBattlerActedThisTurn(battler constants.BattlerID) bool {
	for i := uint8(0); i <= e.S.CurrentTurnActionNum && i < e.S.BattlersCount; i++ {
		if e.S.BattlerByTurnOrder[i] == battler {
			return true
		}
	}
	return false
}

// GetBattlerTurnOrderNum devuelve la posición de battler en BattlerByTurnOrder (PBH: GetBattlerTurnOrderNum en src/battle_script_commands.c:2201).
func (e *Engine) GetBattlerTurnOrderNum(battler constants.BattlerID) uint8 {
	var i uint8
	for i = 0; i < e.S.BattlersCount; i++ {
		if e.S.BattlerByTurnOrder[i] == battler {
			break
		}
	}
	return i
}

// IsLastMonToMove devuelve true si ningún otro combatiente vivo posterior usará un movimiento (PBH: IsLastMonToMove en src/battle_util.c:1154-1171).
func (e *Engine) IsLastMonToMove(battler constants.BattlerID) bool {
	turnOrderNum := e.GetBattlerTurnOrderNum(battler)
	if e.S.BattlersCount == 0 || turnOrderNum >= e.S.BattlersCount-1 {
		return true
	}
	for i := turnOrderNum + 1; i < e.S.BattlersCount; i++ {
		other := e.S.BattlerByTurnOrder[i]
		if !e.S.IsBattlerAlive(other) {
			continue
		}
		if e.S.ActionsByTurnOrder[i] == state.BActionUseMove {
			return false
		}
	}
	return true
}

// GetBattlerSideFaintCounter devuelve el contador de debilitados del bando de battler (PBH: GetBattlerSideFaintCounter en src/battle_util.c:2273).
func (e *Engine) GetBattlerSideFaintCounter(battler constants.BattlerID) uint8 {
	if e.S.GetBattlerSide(battler) == constants.BSidePlayer {
		return e.S.Results.PlayerFaintCounter
	}
	return e.S.Results.OpponentFaintCounter
}

// BattlerHasCopyableChanges indica si battler tiene cambios de stat o críticos copiables (PBH: BattlerHasCopyableChanges en src/battle_util.c:6036-6052).
func (e *Engine) BattlerHasCopyableChanges(battler constants.BattlerID) bool {
	for i := constants.Stat(0); i < constants.NumBattleStats; i++ {
		if e.S.BattleMons[battler].StatStages[i] != constants.DefaultStatStage {
			return true
		}
	}
	v := &e.S.BattleMons[battler].Volatiles
	return v.FocusEnergy || v.DragonCheer || v.BonusCritStages != 0
}

// HasAnyType comprueba si battler posee alguno de los tipos indicados (PBH: IS_BATTLER_ANY_TYPE).
func (e *Engine) HasAnyType(battler constants.BattlerID, ignoreTera bool, types ...constants.Type) bool {
	return state.HasAnyType(e.GetBattlerTypes(battler, ignoreTera), types...)
}

// ClearIllusionMon limpia el estado de Ilusión de battler (PBH: ClearIllusionMon en src/battle_util.c:8874).
func (e *Engine) ClearIllusionMon(battler constants.BattlerID) {
	e.S.Struct.Illusion[battler] = state.Illusion{}
}

// IsElectricTerrainAffected comprueba afectación por Campo Eléctrico (PBH: IsElectricTerrainAffected).
func (e *Engine) IsElectricTerrainAffected(battler constants.BattlerID, ability constants.Ability, holdEffect constants.HoldEffect, fieldStatuses constants.FieldStatus) bool {
	return e.IsBattlerTerrainAffected(battler, ability, holdEffect, fieldStatuses, constants.StatusFieldElectricTerrain)
}

// IsMistyTerrainAffected comprueba afectación por Campo de Niebla (PBH: IsMistyTerrainAffected).
func (e *Engine) IsMistyTerrainAffected(battler constants.BattlerID, ability constants.Ability, holdEffect constants.HoldEffect, fieldStatuses constants.FieldStatus) bool {
	return e.IsBattlerTerrainAffected(battler, ability, holdEffect, fieldStatuses, constants.StatusFieldMistyTerrain)
}

// IsGrassyTerrainAffected comprueba afectación por Campo de Hierba (PBH: IsGrassyTerrainAffected).
func (e *Engine) IsGrassyTerrainAffected(battler constants.BattlerID, ability constants.Ability, holdEffect constants.HoldEffect, fieldStatuses constants.FieldStatus) bool {
	return e.IsBattlerTerrainAffected(battler, ability, holdEffect, fieldStatuses, constants.StatusFieldGrassyTerrain)
}

// IsPsychicTerrainAffected comprueba afectación por Campo Psíquico (PBH: IsPsychicTerrainAffected).
func (e *Engine) IsPsychicTerrainAffected(battler constants.BattlerID, ability constants.Ability, holdEffect constants.HoldEffect, fieldStatuses constants.FieldStatus) bool {
	return e.IsBattlerTerrainAffected(battler, ability, holdEffect, fieldStatuses, constants.StatusFieldPsychicTerrain)
}

// IsAffectedByPowderMove indica si battler es vulnerable a movimientos de polvo (PBH: IsAffectedByPowderMove en src/battle_util.c:10628).
func (e *Engine) IsAffectedByPowderMove(battler constants.BattlerID, ability constants.Ability, holdEffect constants.HoldEffect) bool {
	if e.S.BattleCfg.PowderOvercoat >= constants.Gen6 && ability == constants.AbilityOvercoat {
		return false
	}
	if e.S.BattleCfg.PowderGrass >= constants.Gen6 && e.HasAnyType(battler, false, constants.TypeGrass) {
		return false
	}
	if holdEffect == constants.HoldEffectSafetyGoggles {
		return false
	}
	return true
}

// IsAffectedByFollowMe indica si battlerAtk es redirigido por Señuelo / Polvo Ira en defSide
// (PBH: IsAffectedByFollowMe en src/battle_move_resolution.c:761-781).
func (e *Engine) IsAffectedByFollowMe(battlerAtk constants.BattlerID, defSide constants.BattleSide, move constants.Move) bool {
	ability := e.GetBattlerAbility(battlerAtk)
	effect := e.S.Snap.GetMoveEffect(move)
	if e.S.SideTimers[defSide].FollowMeTimer == 0 ||
		!e.S.IsBattlerAlive(e.S.SideTimers[defSide].FollowMeTarget) ||
		effect == constants.EffectSnipeShot ||
		effect == constants.EffectSkyDrop ||
		e.IsAbilityAndRecord(battlerAtk, ability, constants.AbilityPropellerTail) ||
		e.IsAbilityAndRecord(battlerAtk, ability, constants.AbilityStalwart) {
		return false
	}
	if effect == constants.EffectPursuit && e.IsPursuitTargetSet() {
		return false
	}
	if e.S.SideTimers[defSide].FollowMePowder && !e.IsAffectedByPowderMove(battlerAtk, ability, e.GetBattlerHoldEffect(battlerAtk)) {
		return false
	}
	return true
}

// GetBattleMoveTarget resuelve el objetivo automático de un movimiento para BattlerAttacker
// (PBH: GetBattleMoveTarget en src/battle_util.c:5602-5647).
func (e *Engine) GetBattleMoveTarget(move constants.Move, moveTarget constants.MoveTarget) constants.BattlerID {
	atk := e.S.BattlerAttacker
	if moveTarget == constants.TargetNone {
		moveTarget = e.GetBattlerMoveTargetType(atk, move)
	}
	var target constants.BattlerID
	switch moveTarget {
	case constants.TargetSelected, constants.TargetSmart, constants.TargetOpponent, constants.TargetRandom:
		side := constants.BattleSide(constants.BattleOpposite(constants.BattlerID(e.S.GetBattlerSide(atk))))
		if e.IsAffectedByFollowMe(atk, side, move) {
			target = e.S.SideTimers[side].FollowMeTarget
		} else {
			target = e.SetRandomTarget(atk)
		}
	case constants.TargetDepends, constants.TargetBoth, constants.TargetFoesAndAlly:
		target = e.S.GetOpposingSideBattler(atk)
		if e.S.IsDoubleBattle() && !e.S.IsBattlerAlive(target) {
			target ^= constants.BitFlank
		}
	case constants.TargetOpponentsField:
		target = e.S.GetOpposingSideBattler(atk)
	case constants.TargetAlly:
		partner := constants.BattlePartner(atk)
		if e.S.IsBattlerAlive(partner) {
			target = partner
		} else {
			target = atk
		}
	default:
		target = atk
	}
	e.S.Struct.MoveTarget[atk] = uint16(target)
	return target
}

// CompareStat evalúa comparaciones de nivel de estadística con soporte Contrary (PBH: CompareStat en src/battle_util.c:9348-9397).
func (e *Engine) CompareStat(battler constants.BattlerID, statID constants.Stat, cmpTo uint8, cmpKind constants.CompareOp, ability constants.Ability) bool {
	statValue := uint8(e.S.BattleMons[battler].StatStages[statID])
	if ability == constants.AbilityContrary {
		if cmpKind == constants.CmpGreaterThan {
			cmpKind = constants.CmpLessThan
		} else if cmpKind == constants.CmpLessThan {
			cmpKind = constants.CmpGreaterThan
		}
		if cmpTo == constants.MinStatStage {
			cmpTo = constants.MaxStatStage
		} else if cmpTo == constants.MaxStatStage {
			cmpTo = constants.MinStatStage
		}
	}
	switch cmpKind {
	case constants.CmpEqual:
		return statValue == cmpTo
	case constants.CmpNotEqual:
		return statValue != cmpTo
	case constants.CmpGreaterThan:
		return statValue > cmpTo
	case constants.CmpLessThan:
		return statValue < cmpTo
	case constants.CmpCommonBits:
		return (statValue & cmpTo) != 0
	case constants.CmpNoCommonBits:
		return (statValue & cmpTo) == 0
	default:
		return false
	}
}

// --- PrepareStringBattle y disparadores Contrary / Rattled / Defiant / Competitive ---

// ShouldDefiantCompetitiveActivate verifica si Competitivo o Competencia deben activarse (PBH: ShouldDefiantCompetitiveActivate en src/battle_util.c:1173-1186).
func (e *Engine) ShouldDefiantCompetitiveActivate(battler constants.BattlerID, ability constants.Ability) bool {
	side := e.S.GetBattlerSide(battler)
	if ability != constants.AbilityDefiant && ability != constants.AbilityCompetitive {
		return false
	}
	if e.S.IsBattlerAlly(e.S.SpecialStatuses[battler].ChangedStatsBattlerID, battler) && !e.S.Scripting.StickyWebStatDrop {
		return false
	}
	if e.S.BattleCfg.DefiantStickyWeb >= constants.Gen9 || !e.S.Scripting.StickyWebStatDrop {
		return true
	}
	return e.S.SideTimers[side].StickyWebBattlerSide != side
}

// PrepareStringBattle prepara y emite una cadena de combate, incluyendo los ganchos de gameplay reales de PBH
// para Contrary, Rattled (Intimidate Gen 8+), Defiant y Competitive (PBH: PrepareStringBattle en src/battle_util.c:1188-1255).
func (e *Engine) PrepareStringBattle(stringID constants.StringID, battler constants.BattlerID) {
	battlerAbility := e.GetBattlerAbility(battler)
	targetAbility := e.GetBattlerAbility(e.S.BattlerTarget)

	switch stringID {
	case constants.StringIDAttackersstatrose,
		constants.StringIDDefendersstatrose,
		constants.StringIDStatswontincrease,
		constants.StringIDUsingitemstatofpkmnrose:
		if state.StatBuffIsNegative(e.S.Scripting.StatChanger) {
			stringID = state.LookupStringID(state.StrTableStatDown, e.S.BattleCommunication[constants.MultistringChooser], e.S.BattleCfg)
		}
	case constants.StringIDAttackersstatfell,
		constants.StringIDDefendersstatfell,
		constants.StringIDStatswontdecrease,
		constants.StringIDUsingitemstatofpkmnfell:
		if !state.StatBuffIsNegative(e.S.Scripting.StatChanger) {
			stringID = state.LookupStringID(state.StrTableStatUp, e.S.BattleCommunication[constants.MultistringChooser], e.S.BattleCfg)
		}
	case constants.StringIDStatswontincrease2:
		if battlerAbility == constants.AbilityContrary {
			stringID = constants.StringIDStatswontdecrease2
		}
	case constants.StringIDStatswontdecrease2:
		if battlerAbility == constants.AbilityContrary {
			stringID = constants.StringIDStatswontincrease2
		}
	case constants.StringIDPkmncutsattackwith:
		if e.S.BattleCfg.UpdatedIntimidate >= constants.Gen8 &&
			targetAbility == constants.AbilityRattled &&
			e.CompareStat(e.S.BattlerTarget, constants.StatSpeed, constants.MaxStatStage, constants.CmpLessThan, targetAbility) {
			e.S.BattlerAbility = e.S.BattlerTarget
			e.BattleScriptCall(state.ScriptAbilityRaisesDefenderStat)
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpeed), 1, false)
		} else if targetAbility == constants.AbilityContrary {
			stringID = constants.StringIDDefendersstatrose
		}
	case constants.StringIDItdoesntaffect, constants.StringIDPkmnunaffected:
		// Slide visual de entrenador enemigo omitido en servidor headless.
	}

	if (stringID == constants.StringIDPkmncutsattackwith || stringID == constants.StringIDDefendersstatfell) &&
		e.ShouldDefiantCompetitiveActivate(e.S.BattlerTarget, targetAbility) {
		e.S.BattlerAbility = e.S.BattlerTarget
		e.BattleScriptCall(state.ScriptAbilityRaisesDefenderStat)
		if targetAbility == constants.AbilityDefiant {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatAtk), 2, false)
		} else {
			e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(constants.StatSpAtk), 2, false)
		}
	}

	e.S.EmitEvent(state.BattleEvent{
		Kind:     state.EventString,
		Battler:  battler,
		Target:   e.S.BattlerTarget,
		StringID: stringID,
		Buffs:    e.S.TextBuffs,
	})
	if e.S.World != nil {
		e.S.World.OnBattleStringTV(stringID, battler)
	}
}

// --- Protección de estados, Sleep Clause, Uproar y validación de estados no volátiles ---

// IsSleepClauseEnabled indica si Sleep Clause está activa por configuración o flag (PBH: IsSleepClauseEnabled en src/battle_util.c:9864-9871).
func (e *Engine) IsSleepClauseEnabled() bool {
	if e.S.BattleCfg.SleepClause {
		return true
	}
	return e.worldFlagGet(e.S.BattleCfg.FlagSleepClause)
}

// IsSleepClauseActiveForSide indica si ya hay un Pokémon dormido que activa Sleep Clause en ese bando (PBH: IsSleepClauseActiveForSide).
func (e *Engine) IsSleepClauseActiveForSide(side constants.BattleSide) bool {
	return e.IsSleepClauseEnabled() && e.S.Struct.MonCausingSleepClause[side] < constants.PartySize
}

// TryActivateSleepClause registra el Pokémon que activa Sleep Clause (PBH: TryActivateSleepClause).
func (e *Engine) TryActivateSleepClause(battler constants.BattlerID, indexInParty uint8) {
	if e.S.Struct.BattlerState[battler].SleepClauseEffectExempt {
		e.S.Struct.BattlerState[battler].SleepClauseEffectExempt = false
		return
	}
	if e.IsSleepClauseEnabled() {
		e.S.Struct.MonCausingSleepClause[e.S.GetBattlerSide(battler)] = indexInParty
	}
}

// TryDeactivateSleepClause desactiva Sleep Clause si el Pokémon que la mantenía despierta/sale (PBH: TryDeactivateSleepClause).
func (e *Engine) TryDeactivateSleepClause(side constants.BattleSide, indexInParty uint8) {
	if e.IsSleepClauseEnabled() && e.S.Struct.MonCausingSleepClause[side] == indexInParty {
		e.S.Struct.MonCausingSleepClause[side] = constants.PartySize
	}
}

// IsSafeguardProtected verifica protección por Velo Sagrado (PBH: IsSafeguardProtected en src/battle_util.c:5315-5324).
func (e *Engine) IsSafeguardProtected(battlerAtk, battlerDef constants.BattlerID, abilityAtk constants.Ability) bool {
	if e.S.SideStatuses[e.S.GetBattlerSide(battlerDef)]&constants.SideStatusSafeguard == 0 {
		return false
	}
	if e.S.IsBattlerAlly(battlerAtk, battlerDef) {
		return true
	}
	if abilityAtk == constants.AbilityInfiltrator {
		return false
	}
	return true
}

// IsFlowerVeilProtected verifica Velo Flor en el bando de un Pokémon Planta (PBH: IsFlowerVeilProtected en src/battle_script_commands.c:7160).
func (e *Engine) IsFlowerVeilProtected(battler constants.BattlerID) uint8 {
	if e.HasAnyType(battler, false, constants.TypeGrass) {
		return e.IsAbilityOnSide(battler, constants.AbilityFlowerVeil)
	}
	return 0
}

// IsLeafGuardProtected verifica Defensa Hoja bajo sol (PBH: IsLeafGuardProtected en src/battle_script_commands.c:7168).
func (e *Engine) IsLeafGuardProtected(battler constants.BattlerID, ability constants.Ability) bool {
	if e.IsBattlerWeatherAffected(battler, constants.BWeatherSun) {
		return ability == constants.AbilityLeafGuard
	}
	return false
}

// IsShieldsDownProtected verifica Escudo Limitado en forma Meteorito de Minior (PBH: IsShieldsDownProtected en src/battle_script_commands.c:7176).
func (e *Engine) IsShieldsDownProtected(battler constants.BattlerID, ability constants.Ability) bool {
	return ability == constants.AbilityShieldsDown &&
		e.getFormIDFromFormSpeciesID(e.S.BattleMons[battler].Species) < e.getFormIDFromFormSpeciesID(constants.SpeciesMiniorCoreRed)
}

// UproarWakeUpCheck comprueba si hay un Alboroto activo impidiendo dormir (PBH: UproarWakeUpCheck en src/battle_script_commands.c:7452-7476).
func (e *Engine) UproarWakeUpCheck(battler constants.BattlerID) bool {
	hasSoundproof := e.S.BattleCfg.UproarIgnoreSoundproof < constants.Gen5 && e.GetBattlerAbility(battler) == constants.AbilitySoundproof
	var i constants.BattlerID
	for i = 0; i < constants.BattlerID(e.S.BattlersCount); i++ {
		if e.S.BattleMons[i].Volatiles.UproarTurns == 0 || hasSoundproof {
			continue
		}
		e.S.Scripting.Battler = i
		if e.S.BattlerTarget == 0xFF {
			e.S.BattlerTarget = i
		} else if e.S.BattlerTarget == i {
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCantSleepUproar)
		} else {
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgUproarKeptAwake)
		}
		return true
	}
	return false
}

func (e *Engine) canSleepDueToSleepClause(battlerAtk, battlerDef constants.BattlerID, option state.ResultOption) bool {
	if e.S.IsDoubleBattle() && e.IsSleepClauseEnabled() && e.S.IsBattlerAlly(battlerAtk, battlerDef) {
		if option == state.ResultRunScript {
			e.S.Struct.BattlerState[battlerDef].SleepClauseEffectExempt = true
		}
		return false
	}
	if option == state.ResultRunScript {
		e.S.Struct.BattlerState[battlerDef].SleepClauseEffectExempt = false
	}
	return e.IsSleepClauseActiveForSide(e.S.GetBattlerSide(battlerDef))
}

func (e *Engine) isNonVolatileStatusBlocked(battlerDef constants.BattlerID, abilityDef constants.Ability, abilityAffected bool, script state.ScriptID, option state.ResultOption) bool {
	if script != state.ScriptNone {
		if option == state.ResultRunScript {
			if script != state.ScriptNotAffected {
				e.S.Struct.MoveResultFlags[battlerDef] |= constants.MoveResultFailed
			}
			if abilityAffected {
				e.S.LastUsedAbility = abilityDef
				e.S.Scripting.Battler = battlerDef
				e.S.BattlerAbility = battlerDef
				e.S.RecordAbilityBattle(battlerDef, abilityDef)
			}
			e.S.ScriptCursor = state.ScriptCursor{Script: script, PC: 0}
		}
		return true
	}
	return false
}

// CanSetNonVolatileStatus valida todas las inmunidades de tipo, habilidad, terreno, clima, Safeguard y Sleep Clause
// (PBH: CanSetNonVolatileStatus en src/battle_util.c:5326-5505).
func (e *Engine) CanSetNonVolatileStatus(
	battlerAtk, battlerDef constants.BattlerID,
	abilityAtk, abilityDef constants.Ability,
	effect constants.MoveEffect,
	option state.ResultOption,
) bool {
	script := state.ScriptNone
	abilityAffected := false
	status1 := e.S.BattleMons[battlerDef].Status1

	switch effect {
	case constants.MoveEffectPoison, constants.MoveEffectToxic:
		if status1&(constants.Status1Poison|constants.Status1ToxicPoison) != 0 {
			script = state.ScriptAlreadyPoisoned
		} else if abilityAtk != constants.AbilityCorrosion && e.HasAnyType(battlerDef, false, constants.TypePoison, constants.TypeSteel) {
			script = state.ScriptNotAffected
		} else if sideBattler := e.IsAbilityOnSide(battlerDef, constants.AbilityPastelVeil); sideBattler != 0 {
			abilityAffected = true
			battlerDef = constants.BattlerID(sideBattler - 1)
			abilityDef = constants.AbilityPastelVeil
			script = state.ScriptImmunityProtected
		} else if abilityDef == constants.AbilityImmunity {
			abilityAffected = true
			script = state.ScriptImmunityProtected
		}

	case constants.MoveEffectParalysis:
		if status1&constants.Status1Paralysis != 0 {
			script = state.ScriptAlreadyParalyzed
		} else if e.S.BattleCfg.ParalyzeElectric >= constants.Gen6 && e.HasAnyType(battlerDef, false, constants.TypeElectric) {
			script = state.ScriptNotAffected
		} else if option == state.ResultRunScript && (e.S.Struct.MoveResultFlags[battlerDef]&constants.MoveResultNoEffect != 0) {
			script = state.ScriptButItFailed
		} else if abilityDef == constants.AbilityLimber {
			abilityAffected = true
			script = state.ScriptImmunityProtected
		}

	case constants.MoveEffectBurn:
		if status1&constants.Status1Burn != 0 {
			script = state.ScriptAlreadyBurned
		} else if e.HasAnyType(battlerDef, false, constants.TypeFire) {
			script = state.ScriptNotAffected
		} else if abilityDef == constants.AbilityWaterVeil || abilityDef == constants.AbilityWaterBubble {
			abilityAffected = true
			script = state.ScriptImmunityProtected
		} else if abilityDef == constants.AbilityThermalExchange {
			abilityAffected = true
			script = state.ScriptAbilityProtectsDoesntAffect
		}

	case constants.MoveEffectSleep:
		if status1&constants.Status1Sleep != 0 {
			script = state.ScriptAlreadyAsleep
		} else if e.UproarWakeUpCheck(battlerDef) {
			script = state.ScriptCantMakeAsleep
		} else if !e.S.Struct.SleepClauseNotBlocked && e.canSleepDueToSleepClause(battlerAtk, battlerDef, option) {
			script = state.ScriptSleepClauseBlocked
		} else if e.IsElectricTerrainAffected(battlerDef, abilityDef, e.GetBattlerHoldEffect(battlerDef), e.S.FieldStatuses) {
			script = state.ScriptElectricTerrainPrevents
		} else if sideBattler := e.IsAbilityOnSide(battlerDef, constants.AbilitySweetVeil); sideBattler != 0 {
			abilityAffected = true
			battlerDef = constants.BattlerID(sideBattler - 1)
			abilityDef = constants.AbilitySweetVeil
			script = state.ScriptImmunityProtected
		} else if abilityDef == constants.AbilityVitalSpirit || abilityDef == constants.AbilityInsomnia {
			abilityAffected = true
			script = state.ScriptPrintAbilityMadeIneffective
		}

	case constants.MoveEffectFreeze, constants.MoveEffectFrostbite:
		if status1&constants.Status1IcyAny != 0 {
			script = state.ScriptAlreadyBurned
		} else if e.HasAnyType(battlerDef, false, constants.TypeIce) || e.IsBattlerWeatherAffected(battlerDef, constants.BWeatherSun) {
			script = state.ScriptNotAffected
		} else if abilityDef == constants.AbilityMagmaArmor {
			abilityAffected = true
			script = state.ScriptNotAffected
		}
	}

	if e.isNonVolatileStatusBlocked(battlerDef, abilityDef, abilityAffected, script, option) {
		return false
	}

	// Checks aplicables a todos los estados no volátiles
	if abilityDef == constants.AbilityComatose || abilityDef == constants.AbilityPurifyingSalt {
		abilityAffected = true
		script = state.ScriptAbilityProtectsDoesntAffect
	} else if e.IsMistyTerrainAffected(battlerDef, abilityDef, e.GetBattlerHoldEffect(battlerDef), e.S.FieldStatuses) {
		script = state.ScriptMistyTerrainPrevents
	} else if e.IsLeafGuardProtected(battlerDef, abilityDef) {
		abilityAffected = true
		script = state.ScriptAbilityProtectsDoesntAffect
	} else if e.IsShieldsDownProtected(battlerDef, abilityDef) {
		abilityAffected = true
		script = state.ScriptAbilityProtectsDoesntAffect
	} else if sideBattler := e.IsFlowerVeilProtected(battlerDef); sideBattler != 0 {
		abilityAffected = true
		battlerDef = constants.BattlerID(sideBattler - 1)
		abilityDef = constants.AbilityFlowerVeil
		script = state.ScriptFlowerVeilProtects
	} else if e.IsSafeguardProtected(battlerAtk, battlerDef, abilityAtk) {
		script = state.ScriptSafeguardProtected
	} else if status1&constants.Status1Any != 0 {
		script = state.ScriptButItFailed
	}

	if e.isNonVolatileStatusBlocked(battlerDef, abilityDef, abilityAffected, script, option) {
		return false
	}
	return true
}

// CanBeSlept verifica si battlerDef puede quedar dormido (PBH: CanBeSlept en src/battle_util.c:5227).
func (e *Engine) CanBeSlept(battlerAtk, battlerDef constants.BattlerID, abilityDef constants.Ability, isBlocked state.SleepClauseBlock) bool {
	if e.IsSleepClauseActiveForSide(e.S.GetBattlerSide(battlerDef)) && isBlocked != state.NotBlockedBySleepClause {
		return false
	}
	if isBlocked == state.NotBlockedBySleepClause {
		e.S.Struct.SleepClauseNotBlocked = true
	}
	ok := e.CanSetNonVolatileStatus(battlerAtk, battlerDef, constants.AbilityNone, abilityDef, constants.MoveEffectSleep, state.ResultCheckTrigger)
	e.S.Struct.SleepClauseNotBlocked = false
	return ok
}

// CanBePoisoned verifica si battlerDef puede ser envenenado (PBH: CanBePoisoned en src/battle_util.c:5249).
func (e *Engine) CanBePoisoned(battlerAtk, battlerDef constants.BattlerID, abilityAtk, abilityDef constants.Ability) bool {
	return e.CanSetNonVolatileStatus(battlerAtk, battlerDef, abilityAtk, abilityDef, constants.MoveEffectToxic, state.ResultCheckTrigger)
}

// CanBeBurned verifica si battlerDef puede ser quemado (PBH: CanBeBurned en src/battle_util.c:5263).
func (e *Engine) CanBeBurned(battlerAtk, battlerDef constants.BattlerID, abilityDef constants.Ability) bool {
	return e.CanSetNonVolatileStatus(battlerAtk, battlerDef, constants.AbilityNone, abilityDef, constants.MoveEffectBurn, state.ResultCheckTrigger)
}

// CanBeParalyzed verifica si battlerDef puede ser paralizado (PBH: CanBeParalyzed en src/battle_util.c:5276).
func (e *Engine) CanBeParalyzed(battlerAtk, battlerDef constants.BattlerID, abilityDef constants.Ability) bool {
	return e.CanSetNonVolatileStatus(battlerAtk, battlerDef, constants.AbilityNone, abilityDef, constants.MoveEffectParalysis, state.ResultCheckTrigger)
}

// CanBeFrozen verifica si battlerDef puede ser congelado (PBH: CanBeFrozen en src/battle_util.c:5289).
func (e *Engine) CanBeFrozen(battlerAtk, battlerDef constants.BattlerID, abilityDef constants.Ability) bool {
	return e.CanSetNonVolatileStatus(battlerAtk, battlerDef, constants.AbilityNone, abilityDef, constants.MoveEffectFreeze, state.ResultCheckTrigger)
}

// CanGetFrostbite verifica si battlerDef puede sufrir helada (PBH: CanGetFrostbite en src/battle_util.c:5302).
func (e *Engine) CanGetFrostbite(battlerAtk, battlerDef constants.BattlerID, abilityDef constants.Ability) bool {
	return e.CanSetNonVolatileStatus(battlerAtk, battlerDef, constants.AbilityNone, abilityDef, constants.MoveEffectFreezeOrFrostbite(e.S.BattleCfg.UseFrostbite), state.ResultCheckTrigger)
}

// CanBeConfused verifica si battler puede quedar confuso (PBH: CanBeConfused en src/battle_util.c:5538-5546).
func (e *Engine) CanBeConfused(battler constants.BattlerID) bool {
	ability := e.GetBattlerAbility(battler)
	if e.S.BattleMons[battler].Volatiles.ConfusionTurns > 0 ||
		e.IsMistyTerrainAffected(battler, ability, e.GetBattlerHoldEffect(battler), e.S.FieldStatuses) ||
		e.IsAbilityAndRecord(battler, ability, constants.AbilityOwnTempo) {
		return false
	}
	return true
}

// RemoveConfusionStatus limpia el estado de confusión de battler (PBH: RemoveConfusionStatus).
func (e *Engine) RemoveConfusionStatus(battler constants.BattlerID) {
	e.S.BattleMons[battler].Volatiles.ConfusionTurns = 0
	e.S.BattleMons[battler].Volatiles.InfiniteConfusion = false
}

// ClearVariousBattlerFlags limpia contadores temporales de movimiento (PBH: ClearVariousBattlerFlags en src/battle_util.c:5565).
func (e *Engine) ClearVariousBattlerFlags(battler constants.BattlerID) {
	v := &e.S.BattleMons[battler].Volatiles
	v.FuryCutterCounter = 0
	v.DestinyBond = 0
	v.GlaiveRush = false
	v.Grudge = false
}

// --- Bloqueos, absorciones, invulnerabilidad, Sheer Force, Unnerve y Tera Shell ---

// IsUnnerveBlocked indica si una baya está bloqueada por Nerviosismo/Nerviosismo As One enemigo (PBH: IsUnnerveBlocked en src/battle_util.c:332-358).
func (e *Engine) IsUnnerveBlocked(battler constants.BattlerID, itemID constants.Item) bool {
	if e.S.Snap == nil || e.S.Snap.Items[itemID].Pocket != constants.PocketBerries {
		return false
	}
	if e.S.Scripting.OverrideBerryReqs {
		return false
	}
	for opp := constants.BattlerID(0); opp < constants.BattlerID(e.S.BattlersCount); opp++ {
		if opp == battler || e.S.IsBattlerAlly(battler, opp) || !e.S.IsBattlerAlive(opp) {
			continue
		}
		ab := e.GetBattlerAbility(opp)
		if ab == constants.AbilityUnnerve || ab == constants.AbilityAsOneIceRider || ab == constants.AbilityAsOneShadowRider {
			return true
		}
	}
	return false
}

// ShouldTeraShellDistortTypeMatchups indica si Caparazón Teracristal debe distorsionar efectividad (PBH: ShouldTeraShellDistortTypeMatchups en src/battle_util.c:321-330).
func (e *Engine) ShouldTeraShellDistortTypeMatchups(move constants.Move, battlerDef constants.BattlerID, abilityDef constants.Ability) bool {
	return !e.S.SpecialStatuses[battlerDef].DistortedTypeMatchups &&
		e.S.BattleMons[battlerDef].Species == constants.SpeciesTerapagosTerastal &&
		e.S.BattleMons[battlerDef].HP == e.S.BattleMons[battlerDef].MaxHP &&
		!e.IsBattleMoveStatus(move) &&
		abilityDef == constants.AbilityTeraShell
}

// MoveIsAffectedBySheerForce indica si un movimiento tiene efectos secundarios suprimibles por Potencia Bruta
// (PBH: MoveIsAffectedBySheerForce en src/battle_util.c:9671-9682).
func (e *Engine) MoveIsAffectedBySheerForce(move constants.Move) bool {
	n := e.S.Snap.GetMoveAdditionalEffectCount(move)
	for i := 0; i < n; i++ {
		if ae, ok := e.S.Snap.GetMoveAdditionalEffectByID(move, i); ok && (ae.Chance > 0) != ae.SheerForceOverride {
			return true
		}
	}
	return false
}

// IsSheerForceAffected indica si un movimiento es potenciado por Potencia Bruta (PBH: IsSheerForceAffected).
func (e *Engine) IsSheerForceAffected(move constants.Move, ability constants.Ability) bool {
	return ability == constants.AbilitySheerForce && e.MoveIsAffectedBySheerForce(move)
}

// CanMonParticipateInSkyBattle indica si un Pokémon es elegible para Combate Aéreo (PBH: CanMonParticipateInSkyBattle en src/battle_util.c:9685-9698).
func (e *Engine) CanMonParticipateInSkyBattle(mon *entity.Pokemon) bool {
	if mon == nil || e.S.Snap == nil || !mon.Box.HasSpecies || mon.Box.IsEgg {
		return false
	}
	sp := mon.Box.EffectiveSpecies()
	info := e.S.Snap.Species[sp]
	hasLevitate := entity.GetAbilityBySpecies(e.S.Snap, sp, mon.Box.AbilityNum) == constants.AbilityLevitate
	isFlying := info.Types[0] == constants.TypeFlying || info.Types[1] == constants.TypeFlying
	return (hasLevitate || isFlying) && !info.IsSkyBattleBanned
}

// IsSemiInvulnerable indica si battler está semi-invulnerable (PBH: IsSemiInvulnerable en src/battle_util.c:10569-10574).
func (e *Engine) IsSemiInvulnerable(battler constants.BattlerID, excludeCommander constants.SemiInvulnerableExclusion) bool {
	st := e.S.BattleMons[battler].Volatiles.SemiInvulnerable
	if st == constants.StateCommander {
		return excludeCommander != constants.ExcludeCommander
	}
	return st != constants.StateNone
}

// BreaksThroughSemiInvulnerability indica si move golpea a un objetivo semi-invulnerable (PBH: BreaksThroughSemiInvulnerablity en src/battle_util.c:10576-10608).
func (e *Engine) BreaksThroughSemiInvulnerability(battlerAtk, battlerDef constants.BattlerID, abilityAtk, abilityDef constants.Ability, move constants.Move) bool {
	st := e.S.BattleMons[battlerDef].Volatiles.SemiInvulnerable
	if st != constants.StateCommander {
		if e.S.Snap.GetMoveAccuracy(move) == 0 ||
			(e.S.Snap.MoveAlwaysHitsOnSameType(move, e.S.BattleCfg.ToxicNeverMiss) && e.HasAnyType(battlerAtk, false, e.GetBattleMoveType(move))) {
			return true
		}
		if abilityAtk == constants.AbilityNoGuard || abilityDef == constants.AbilityNoGuard {
			return true
		}
		if e.S.BattleMons[battlerDef].Volatiles.LockOn > 0 && e.S.BattleMons[battlerDef].Volatiles.BattlerWithSureHit == battlerAtk {
			return true
		}
	}
	switch st {
	case constants.StateUnderground:
		return e.S.Snap.MoveDamagesUnderground(move)
	case constants.StateUnderwater:
		return e.S.Snap.MoveDamagesUnderWater(move)
	case constants.StateOnAir, constants.StateSkyDrop:
		return e.S.Snap.MoveDamagesAirborne(move) || e.S.Snap.MoveDamagesAirborneDoubleDamage(move)
	case constants.StatePhantomForce:
		return false
	case constants.StateCommander:
		return e.S.Snap.GetMoveEffect(move) == constants.EffectTransform
	case constants.StateNone, constants.SemiInvulnerableCount:
		return true
	}
	return false
}

// IsMimikyuDisguised indica si Mimikyu mantiene su Disfraz intacto (PBH: IsMimikyuDisguised).
func (e *Engine) IsMimikyuDisguised(battler constants.BattlerID) bool {
	sp := e.S.BattleMons[battler].Species
	return sp == constants.SpeciesMimikyuDisguised || sp == constants.SpeciesMimikyuTotemDisguised
}

// DoesSubstituteBlockMove indica si un Sustituto bloquea move (PBH: DoesSubstituteBlockMove en src/battle_script_commands.c:10374).
func (e *Engine) DoesSubstituteBlockMove(battlerAtk, battlerDef constants.BattlerID, move constants.Move) bool {
	if !e.S.BattleMons[battlerDef].Volatiles.Substitute {
		return false
	}
	if e.S.Snap.MoveIgnoresSubstitute(move) {
		return false
	}
	if e.S.BattleCfg.InfiltratorSubstitute < constants.Gen6 {
		return true
	}
	eff := e.S.Snap.GetMoveEffect(move)
	if eff == constants.EffectTransform || eff == constants.EffectSkyDrop {
		return true
	}
	if e.IsAbilityAndRecord(battlerAtk, e.GetBattlerAbility(battlerAtk), constants.AbilityInfiltrator) {
		return false
	}
	return true
}

// DoesDisguiseBlockMove indica si Disfraz bloquea el golpe (PBH: DoesDisguiseBlockMove en src/battle_script_commands.c:10390).
func (e *Engine) DoesDisguiseBlockMove(battler constants.BattlerID, move constants.Move) bool {
	if !e.IsMimikyuDisguised(battler) ||
		e.S.BattleMons[battler].Volatiles.Transformed ||
		e.IsBattleMoveStatus(move) ||
		!e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityDisguise) {
		return false
	}
	return true
}

// DoesIceFaceBlockMove indica si Cara de Hielo bloquea el golpe físico (PBH: DoesIceFaceBlockMove en src/battle_script_commands.c:10401).
func (e *Engine) DoesIceFaceBlockMove(battler constants.BattlerID, move constants.Move) bool {
	if e.S.BattleMons[battler].Species != constants.SpeciesEiscueIce ||
		e.S.BattleMons[battler].Volatiles.Transformed ||
		!e.IsBattleMovePhysical(move) ||
		!e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityIceFace) {
		return false
	}
	return true
}

// CanAbilityAbsorbMove verifica si la habilidad defensora absorbe o anula el movimiento
// (PBH: CanAbilityAbsorbMove en src/battle_util.c:2409-2526).
func (e *Engine) CanAbilityAbsorbMove(ctx *state.BattleContext) bool {
	script := state.ScriptNone
	absorbedDrain := func(battlerDef constants.BattlerID) state.ScriptID {
		if e.S.IsBattlerAtMaxHP(battlerDef) ||
			(e.S.BattleCfg.HealBlocking >= constants.Gen5 && e.S.BattleMons[battlerDef].Volatiles.HealBlock) {
			return state.ScriptMonMadeMoveUseless
		}
		e.S.SetHealAmount(battlerDef, int32(e.GetNonDynamaxMaxHP(battlerDef)/4))
		return state.ScriptMoveHPDrain
	}
	absorbedStat := func(battlerDef constants.BattlerID, abilityDef constants.Ability, statID constants.Stat, amount uint8) state.ScriptID {
		if !e.CompareStat(battlerDef, statID, constants.MaxStatStage, constants.CmpLessThan, abilityDef) {
			return state.ScriptMonMadeMoveUseless
		}
		e.S.Scripting.StatChanger = state.EncodeStatChanger(uint8(statID), amount, false)
		return state.ScriptMoveStatDrain
	}

	switch ctx.AbilityDef {
	case constants.AbilityVoltAbsorb:
		if ctx.MoveType == constants.TypeElectric {
			script = absorbedDrain(ctx.BattlerDef)
		}
	case constants.AbilityWaterAbsorb, constants.AbilityDrySkin:
		if ctx.MoveType == constants.TypeWater {
			script = absorbedDrain(ctx.BattlerDef)
		}
	case constants.AbilityEarthEater:
		if ctx.MoveType == constants.TypeGround {
			script = absorbedDrain(ctx.BattlerDef)
		}
	case constants.AbilityMotorDrive:
		if ctx.MoveType == constants.TypeElectric {
			script = absorbedStat(ctx.BattlerDef, ctx.AbilityDef, constants.StatSpeed, 1)
		}
	case constants.AbilityLightningRod:
		if e.S.BattleCfg.RedirectAbilityImmunity >= constants.Gen5 && ctx.MoveType == constants.TypeElectric {
			script = absorbedStat(ctx.BattlerDef, ctx.AbilityDef, constants.StatSpAtk, 1)
		}
	case constants.AbilityStormDrain:
		if e.S.BattleCfg.RedirectAbilityImmunity >= constants.Gen5 && ctx.MoveType == constants.TypeWater {
			script = absorbedStat(ctx.BattlerDef, ctx.AbilityDef, constants.StatSpAtk, 1)
		}
	case constants.AbilitySapSipper:
		if ctx.MoveType == constants.TypeGrass {
			script = absorbedStat(ctx.BattlerDef, ctx.AbilityDef, constants.StatAtk, 1)
		}
	case constants.AbilityWellBakedBody:
		if ctx.MoveType == constants.TypeFire {
			script = absorbedStat(ctx.BattlerDef, ctx.AbilityDef, constants.StatDef, 2)
		}
	case constants.AbilityWindRider:
		if e.S.Snap.IsWindMove(ctx.Move) {
			script = absorbedStat(ctx.BattlerDef, ctx.AbilityDef, constants.StatAtk, 1)
		}
	case constants.AbilityFlashFire:
		if ctx.MoveType == constants.TypeFire &&
			(e.S.BattleCfg.FlashFireFrozen >= constants.Gen5 || e.S.BattleMons[ctx.BattlerDef].Status1&constants.Status1Freeze == 0) {
			if !e.S.BattleMons[ctx.BattlerDef].Volatiles.FlashFireBoosted {
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgFlashFireBoost)
				e.S.BattleMons[ctx.BattlerDef].Volatiles.FlashFireBoosted = true
			} else {
				e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgFlashFireNoBoost)
			}
			script = state.ScriptFlashFireBoost
		}
	case constants.AbilitySoundproof:
		if e.S.Snap.IsSoundMove(ctx.Move) {
			script = state.ScriptSoundproofProtected
		}
	case constants.AbilityBulletproof:
		if e.S.Snap.IsBallisticMove(ctx.Move) {
			script = state.ScriptSoundproofProtected
		}
	case constants.AbilityGoodAsGold:
		if e.IsBattleMoveStatus(ctx.Move) {
			target := e.GetBattlerMoveTargetType(ctx.BattlerAtk, ctx.Move)
			if target != constants.TargetOpponentsField && target != constants.TargetAllBattlers {
				script = state.ScriptGoodAsGoldActivates
			}
		}
	}

	if script == state.ScriptNone {
		return false
	}
	if ctx.RunScript {
		e.S.LastUsedAbility = ctx.AbilityDef
		e.S.Scripting.Battler = ctx.BattlerDef
		e.S.BattlerAbility = ctx.BattlerDef
		e.BattleScriptCall(script)
	}
	return true
}

// GetNaturePowerMove devuelve el movimiento seleccionado por Adaptación según terreno o entorno
// (PBH: GetNaturePowerMove en src/battle_move_resolution.c:4110-4126).
func (e *Engine) GetNaturePowerMove() constants.Move {
	info := state.ResolveBattleEnvironmentInfo(e.S.Snap, e.S.BattleEnvironment, e.S.BattleCfg)
	move := info.NaturePower
	switch {
	case e.S.FieldStatuses&constants.StatusFieldMistyTerrain != 0:
		move = constants.MoveMoonblast
	case e.S.FieldStatuses&constants.StatusFieldElectricTerrain != 0:
		move = constants.MoveThunderbolt
	case e.S.FieldStatuses&constants.StatusFieldGrassyTerrain != 0:
		move = constants.MoveEnergyBall
	case e.S.FieldStatuses&constants.StatusFieldPsychicTerrain != 0:
		move = constants.MovePsychic
	case move == constants.MoveNone:
		if e.S.BattleCfg.NaturePowerMoves >= constants.Gen4 {
			move = constants.MoveTriAttack
		} else {
			move = constants.MoveSwift
		}
	}
	return move
}

// --- Mega Evolución, Ultra Explosión, Cambios de Forma e Ítems inamovibles ---

// DoesSpeciesUseHoldItemToChangeForm indica si species utiliza heldItemID para cambiar de forma
// (PBH: DoesSpeciesUseHoldItemToChangeForm en src/battle_util.c:8520-8546).
func (e *Engine) DoesSpeciesUseHoldItemToChangeForm(species constants.SpeciesID, heldItemID constants.Item) bool {
	if heldItemID == constants.ItemNone || e.S.Snap == nil {
		return false
	}
	for _, fc := range entity.GetSpeciesFormChanges(e.S.Snap, species) {
		if fc.Method == constants.FormChangeTerminator {
			break
		}
		switch fc.Method {
		case constants.FormChangeBattleMegaEvolutionItem,
			constants.FormChangeBattlePrimalReversion,
			constants.FormChangeBattleUltraBurst,
			constants.FormChangeItemHold,
			constants.FormChangeBeginBattle:
			if constants.Item(fc.Param1) == heldItemID {
				return true
			}
		}
	}
	return false
}

// CanBattlerGetOrLoseItem indica si itemID puede ser entregado, robado o intercambiado
// (PBH: CanBattlerGetOrLoseItem en src/battle_util.c:8828-8845).
func (e *Engine) CanBattlerGetOrLoseItem(fromBattler, battler constants.BattlerID, itemID constants.Item) bool {
	species := e.S.BattleMons[fromBattler].Species
	holdEffect := constants.HoldEffectNone
	if entity.ItemIsMail(itemID) {
		return false
	}
	if e.S.Snap != nil {
		holdEffect = e.S.Snap.Items[itemID].HoldEffect
	}
	if itemID == constants.ItemEnigmaBerryEReader {
		return false
	}
	if e.DoesSpeciesUseHoldItemToChangeForm(species, itemID) {
		return false
	}
	if holdEffect == constants.HoldEffectZCrystal {
		return false
	}
	if holdEffect == constants.HoldEffectBoosterEnergy && e.S.Snap != nil &&
		(e.S.Snap.Species[e.S.BattleMons[fromBattler].Species].IsParadox ||
			e.S.Snap.Species[e.S.BattleMons[battler].Species].IsParadox) {
		return false
	}
	return true
}

// IsBattlerMegaEvolved indica si battler está en forma Mega (sin Transform; PBH: IsBattlerMegaEvolved).
func (e *Engine) IsBattlerMegaEvolved(battler constants.BattlerID) bool {
	if e.S.BattleMons[battler].Volatiles.Transformed || e.S.Snap == nil {
		return false
	}
	return e.S.Snap.Species[e.S.BattleMons[battler].Species].IsMegaEvolution
}

// IsBattlerPrimalReverted indica si battler está en Regresión Primigenia (PBH: IsBattlerPrimalReverted).
func (e *Engine) IsBattlerPrimalReverted(battler constants.BattlerID) bool {
	if e.S.BattleMons[battler].Volatiles.Transformed || e.S.Snap == nil {
		return false
	}
	return e.S.Snap.Species[e.S.BattleMons[battler].Species].IsPrimalReversion
}

// IsBattlerUltraBursted indica si battler está en Ultra Explosión (PBH: IsBattlerUltraBursted).
func (e *Engine) IsBattlerUltraBursted(battler constants.BattlerID) bool {
	if e.S.BattleMons[battler].Volatiles.Transformed || e.S.Snap == nil {
		return false
	}
	return e.S.Snap.Species[e.S.BattleMons[battler].Species].IsUltraBurst
}

// IsBattlerInTeraForm indica si battler está en forma Teracristal (Ogerpon/Terapagos; PBH: IsBattlerInTeraForm).
func (e *Engine) IsBattlerInTeraForm(battler constants.BattlerID) bool {
	if e.S.BattleMons[battler].Volatiles.Transformed || e.S.Snap == nil {
		return false
	}
	return e.S.Snap.Species[e.S.BattleMons[battler].Species].IsTeraForm
}

// GetBattleFormChangeTargetSpecies resuelve la especie objetivo de un cambio de forma en combate
// (PBH: GetBattleFormChangeTargetSpecies en src/battle_util.c:8682-8708).
func (e *Engine) GetBattleFormChangeTargetSpecies(battler constants.BattlerID, method constants.FormChange, ability constants.Ability) constants.SpeciesID {
	species := e.S.BattleMons[battler].Species
	if e.S.Snap == nil || len(entity.GetSpeciesFormChanges(e.S.Snap, species)) == 0 {
		return species
	}
	mon := e.S.GetBattlerMon(battler)
	gmaxFactor := false
	if mon != nil {
		gmaxFactor = mon.Box.GigantamaxFactor
	}
	ctx := model.FormChangeContext{
		Method:         method,
		CurrentSpecies: species,
		HeldItem:       e.S.BattleMons[battler].Item,
		Ability:        ability,
		Status:         uint32(e.S.BattleMons[battler].Status1),
		GmaxFactor:     gmaxFactor,
		HP:             e.S.BattleMons[battler].HP,
		MaxHP:          e.S.BattleMons[battler].MaxHP,
		TeraType:       e.GetBattlerTeraType(battler),
		Level:          e.S.BattleMons[battler].Level,
		Moves:          e.S.BattleMons[battler].Moves,
	}
	return entity.GetFormChangeTargetSpeciesInternal(e.S.Snap, ctx, e.buildFormChangeEnv())
}

func (e *Engine) canBattlerFormChange(battler constants.BattlerID, method constants.FormChange) bool {
	if e.S.BattleMons[battler].Volatiles.Transformed &&
		e.S.BattleCfg.TransformFormChanges >= constants.Gen5 {
		return false
	}
	switch method {
	case constants.FormChangeEndBattle:
		if e.IsBattlerPrimalReverted(battler) {
			return true
		}
		fallthrough
	case constants.FormChangeFaint:
		if e.IsBattlerMegaEvolved(battler) || e.IsBattlerUltraBursted(battler) ||
			e.IsBattlerInTeraForm(battler) || e.IsGigantamaxed(battler) {
			return true
		}
	case constants.FormChangeBattleSwitchOut:
		if e.IsGigantamaxed(battler) {
			return true
		}
		if e.GetActiveGimmick(battler) == state.GimmickTera &&
			entity.DoesSpeciesHaveFormChangeMethod(e.S.Snap, e.S.BattleMons[battler].Species, constants.FormChangeBattleTurnEnd) {
			return false
		}
	case constants.FormChangeBattleTurnEnd:
		if e.GetActiveGimmick(battler) == state.GimmickTera {
			return false
		}
	}
	return entity.DoesSpeciesHaveFormChangeMethod(e.S.Snap, e.S.BattleMons[battler].Species, method)
}

// CopyMonLevelAndBaseStatsToBattleMon sincroniza nivel, HP y stats del Pokemon del equipo hacia BattleMons[battler]
// (PBH: CopyMonLevelAndBaseStatsToBattleMon en src/battle_util.c:9500-9510).
func (e *Engine) CopyMonLevelAndBaseStatsToBattleMon(battler constants.BattlerID, mon *entity.Pokemon) {
	if mon == nil {
		return
	}
	bm := &e.S.BattleMons[battler]
	bm.Level = mon.Level
	bm.HP = mon.HP
	bm.MaxHP = mon.MaxHP
	bm.Attack = mon.Attack
	bm.Defense = mon.Defense
	bm.Speed = mon.Speed
	bm.SpAttack = mon.SpAttack
	bm.SpDefense = mon.SpDefense
}

// CopyMonAbilityAndTypesToBattleMon sincroniza habilidad y tipos de especie hacia BattleMons[battler]
// (PBH: CopyMonAbilityAndTypesToBattleMon en src/battle_util.c:9512-9528).
func (e *Engine) CopyMonAbilityAndTypesToBattleMon(battler constants.BattlerID, mon *entity.Pokemon) {
	if mon == nil {
		return
	}
	bm := &e.S.BattleMons[battler]
	bm.Ability = entity.GetMonAbility(e.S.Snap, mon)
	if e.S.Snap != nil {
		sp := e.S.Snap.Species[bm.Species]
		bm.Types[0] = sp.Types[0]
		bm.Types[1] = sp.Types[1]
	}
	bm.Types[2] = constants.TypeMystery
}

// RecalcBattlerStats recalcula las estadísticas tras un cambio de forma, preservando el multiplicador Dynamax si aplica
// (PBH: RecalcBattlerStats en src/battle_util.c:9530-9554).
func (e *Engine) RecalcBattlerStats(battler constants.BattlerID, mon *entity.Pokemon, isDynamaxing bool) {
	if mon == nil {
		return
	}
	hp := mon.HP
	oldMaxHP := mon.MaxHP
	entity.CalculateMonStats(mon, e.S.Snap, e.S.BattleCfg)
	if e.GetActiveGimmick(battler) == state.GimmickDynamax && e.S.ChosenActionByBattler[battler] != state.BActionSwitch {
		ApplyDynamaxHPMultiplier(mon)
		newMaxHP := mon.MaxHP
		if !isDynamaxing {
			if newMaxHP > oldMaxHP {
				hp += newMaxHP - oldMaxHP
			}
			mon.HP = hp
		}
	}
	e.CopyMonLevelAndBaseStatsToBattleMon(battler, mon)
	e.CopyMonAbilityAndTypesToBattleMon(battler, mon)
}

// TryBattleFormChange aplica un cambio de forma en combate guardando la especie original y recalculando stats
// (PBH: TryBattleFormChange en src/battle_util.c:8760-8803).
func (e *Engine) TryBattleFormChange(battler constants.BattlerID, method constants.FormChange, ability constants.Ability) bool {
	mon := e.S.GetBattlerMon(battler)
	if mon == nil || !e.canBattlerFormChange(battler, method) {
		return false
	}

	currentSpecies := mon.Box.EffectiveSpecies()
	targetSpecies := e.GetBattleFormChangeTargetSpecies(battler, method, ability)
	partyState := e.S.GetBattlerPartyState(battler)

	if targetSpecies == constants.SpeciesNone &&
		partyState != nil && partyState.ChangedSpecies != constants.SpeciesNone &&
		(method == constants.FormChangeEndBattle || method == constants.FormChangeFaint) {
		targetSpecies = partyState.ChangedSpecies
	}
	if targetSpecies == constants.SpeciesNone {
		return false
	}

	if targetSpecies != currentSpecies {
		if partyState != nil && partyState.ChangedSpecies == constants.SpeciesNone {
			partyState.ChangedSpecies = e.S.BattleMons[battler].Species
		}
		entity.TryToSetBattleFormChangeMoves(mon, e.S.Snap, method)
		mon.Box.SetSpecies(targetSpecies)
		e.S.BattleMons[battler].Species = targetSpecies
		e.RecalcBattlerStats(battler, mon, method == constants.FormChangeBattleGigantamax)
		return true
	}
	return false
}

// TryRevertPartyMonFormChange revierte cambios de forma del equipo del jugador al finalizar la batalla
// (PBH: TryRevertPartyMonFormChange en src/battle_util.c:8744-8758).
func (e *Engine) TryRevertPartyMonFormChange(partyIndex uint8) bool {
	if e.S.PlayerParty == nil || int(partyIndex) >= len(e.S.PlayerParty) {
		return false
	}
	mon := &e.S.PlayerParty[partyIndex]
	ps := &e.S.Struct.PartyState[constants.BSidePlayer][partyIndex]
	env := e.buildFormChangeEnv()
	changed := false
	if ps.SentOut && mon.HP != 0 {
		changed = entity.TryFormChange(mon, e.S.Snap, e.S.BattleCfg, constants.FormChangeEndBattleEnvironment, constants.ItemNone, 0, ps.ChangedSpecies, env)
	}
	if !changed {
		changed = entity.TryFormChange(mon, e.S.Snap, e.S.BattleCfg, constants.FormChangeEndBattle, constants.ItemNone, 0, ps.ChangedSpecies, env)
	}
	ps.ChangedSpecies = constants.SpeciesNone
	return changed
}

// CanMegaEvolve indica si battler puede Megaevolucionar en este turno (PBH: CanMegaEvolve en src/battle_util.c:8548-8587).
func (e *Engine) CanMegaEvolve(battler constants.BattlerID) bool {
	holdEffect := e.GetBattlerHoldEffectIgnoreNegation(battler)
	pos := e.S.GetBattlerPosition(battler)

	if !e.BypassPlayerBagChecks &&
		(pos == constants.BPositionPlayerLeft ||
			(e.S.BattleTypeFlags&constants.BattleTypeMulti == 0 && pos == constants.BPositionPlayerRight)) {
		if e.S.PlayerBag == nil || !e.S.PlayerBag.CheckHasItem(constants.ItemMegaRing, 1, e.S.BagCtx) {
			return false
		}
	}
	if e.HasTrainerUsedGimmick(battler, state.GimmickMega) {
		return false
	}
	if e.GetActiveGimmick(battler) != state.GimmickNone {
		return false
	}
	if e.S.BattleMons[battler].Volatiles.SemiInvulnerable == constants.StateSkyDrop {
		return false
	}
	if holdEffect == constants.HoldEffectZCrystal {
		return false
	}

	ability := e.GetBattlerAbility(battler)
	if e.GetBattleFormChangeTargetSpecies(battler, constants.FormChangeBattleMegaEvolutionItem, ability) != e.S.BattleMons[battler].Species {
		return true
	}
	if e.GetBattleFormChangeTargetSpecies(battler, constants.FormChangeBattleMegaEvolutionMove, ability) != e.S.BattleMons[battler].Species {
		return true
	}
	return false
}

// CanUltraBurst indica si battler puede realizar Ultra Explosión (PBH: CanUltraBurst en src/battle_util.c:8589-8620).
func (e *Engine) CanUltraBurst(battler constants.BattlerID) bool {
	holdEffect := e.GetBattlerHoldEffectIgnoreNegation(battler)
	pos := e.S.GetBattlerPosition(battler)

	if !e.BypassPlayerBagChecks &&
		(pos == constants.BPositionPlayerLeft ||
			(e.S.BattleTypeFlags&constants.BattleTypeMulti == 0 && pos == constants.BPositionPlayerRight)) {
		if e.S.PlayerBag == nil || !e.S.PlayerBag.CheckHasItem(constants.ItemZPowerRing, 1, e.S.BagCtx) {
			return false
		}
	}
	if e.HasTrainerUsedGimmick(battler, state.GimmickUltraBurst) {
		return false
	}
	if e.GetActiveGimmick(battler) != state.GimmickNone {
		return false
	}
	if e.S.BattleMons[battler].Volatiles.SemiInvulnerable == constants.StateSkyDrop {
		return false
	}

	ability := e.GetBattlerAbility(battler)
	if e.GetBattleFormChangeTargetSpecies(battler, constants.FormChangeBattleUltraBurst, ability) != e.S.BattleMons[battler].Species &&
		holdEffect == constants.HoldEffectZCrystal {
		return true
	}
	return false
}

// ActivateMegaEvolution ejecuta la Megaevolución (por movimiento o megapiedra) y encola su script
// (PBH: ActivateMegaEvolution en src/battle_util.c:8622-8638).
func (e *Engine) ActivateMegaEvolution(battler constants.BattlerID) {
	ability := e.GetBattlerAbility(battler)
	e.S.LastUsedItem = e.S.BattleMons[battler].Item
	e.SetActiveGimmick(battler, state.GimmickMega)
	e.SetGimmickAsActivated(battler, state.GimmickMega)

	if e.TryBattleFormChange(battler, constants.FormChangeBattleMegaEvolutionMove, ability) {
		e.BattleScriptPushCursorAndCallback(state.ScriptWishMegaEvolution)
	} else {
		e.TryBattleFormChange(battler, constants.FormChangeBattleMegaEvolutionItem, ability)
		e.BattleScriptPushCursorAndCallback(state.ScriptMegaEvolution)
	}
	e.S.EmitEvent(state.BattleEvent{
		Kind:    state.EventGimmickActivate,
		Battler: battler,
		Gimmick: state.GimmickMega,
		Item:    e.S.LastUsedItem,
	})
}

// ActivateUltraBurst ejecuta Ultra Explosión y encola su script (PBH: ActivateUltraBurst en src/battle_util.c:8640-8648).
func (e *Engine) ActivateUltraBurst(battler constants.BattlerID) {
	ability := e.GetBattlerAbility(battler)
	e.S.LastUsedItem = e.S.BattleMons[battler].Item
	e.SetActiveGimmick(battler, state.GimmickUltraBurst)
	e.SetGimmickAsActivated(battler, state.GimmickUltraBurst)
	e.TryBattleFormChange(battler, constants.FormChangeBattleUltraBurst, ability)
	e.BattleScriptPushCursorAndCallback(state.ScriptUltraBurst)
	e.S.EmitEvent(state.BattleEvent{
		Kind:    state.EventGimmickActivate,
		Battler: battler,
		Gimmick: state.GimmickUltraBurst,
		Item:    e.S.LastUsedItem,
	})
}

// --- Utilidades de género, bayas y limpieza de resultados ---

// HasEnoughHpToEatBerry evalúa si battler tiene HP <= 1/hpFraction (o <= 1/2 con Gula; PBH: HasEnoughHpToEatBerry en src/battle_util.c:5549-5563).
func (e *Engine) HasEnoughHpToEatBerry(battler constants.BattlerID, _ constants.Ability, hpFraction uint32, itemID constants.Item) bool {
	if !e.S.IsBattlerAlive(battler) || hpFraction == 0 {
		return false
	}
	if e.S.Scripting.OverrideBerryReqs {
		return true
	}
	bm := &e.S.BattleMons[battler]
	if uint32(bm.HP) <= uint32(bm.MaxHP)/hpFraction {
		return true
	}
	if hpFraction <= 4 && e.S.Snap != nil && e.S.Snap.Items[itemID].Pocket == constants.PocketBerries &&
		uint32(bm.HP) <= uint32(bm.MaxHP)/2 &&
		e.IsAbilityAndRecord(battler, e.GetBattlerAbility(battler), constants.AbilityGluttony) {
		return true
	}
	return false
}

// ClearDamageCalcResults reinicia los resultados temporales de cálculo de daño entre ataques
// (PBH: ClearDamageCalcResults en src/battle_util.c:9873-9898).
func (e *Engine) ClearDamageCalcResults() {
	for b := constants.BattlerID(0); b < constants.MaxBattlersCount; b++ {
		e.S.Struct.MoveDamage[b] = 0
		e.S.Struct.MoveResultFlags[b] = 0
		e.S.Struct.PassiveHPUpdate[b] = 0
		e.S.SpecialStatuses[b].CriticalHit = false
		e.S.SpecialStatuses[b].DamagedByAttack = false
	}
	e.S.Struct.DoneDoublesSpreadHit = false
	e.S.Struct.CalculatedDamageDone = false
	e.S.Struct.CalculatedSpreadMoveAccuracy = false
	e.S.Struct.PrintedStrongWindsWeakenedAtk = false
	e.S.Struct.NumSpreadTargets = 0
	e.S.Struct.UnableToUseMove = false
	e.S.Struct.PreAttackEffectHappened = false
	e.S.Scripting.SavedDmg = 0
	if e.S.CurrentMove != constants.MoveNone {
		e.S.Struct.MoldBreakerActive = e.IsMoldBreakerTypeAbility(e.S.BattlerAttacker, e.GetBattlerAbility(e.S.BattlerAttacker)) ||
			e.S.Snap.MoveIgnoresTargetAbility(e.S.CurrentMove)
	} else {
		e.S.Struct.MoldBreakerActive = false
	}
}
