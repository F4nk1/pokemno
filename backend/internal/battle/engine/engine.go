// PBH Ref: src/battle_main.c (bucle cooperativo, orden de turno, limpieza de turno/cambio/debilitamiento, huida, fin de combate),
// src/battle_util.c (HandleAction_*, TryRunFromBattle, SortBattlersBySpeed, GetProtectType, Pursuit, Escape)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// StepResult describe el estado tras ejecutar un paso o un tramo cooperativo del motor.
type StepResult uint8

const (
	StepContinue StepResult = iota
	StepWaitingInput
	StepBattleEnded
)

// Factorial calcula n! de forma exacta (PBH: Factorial en src/battle_main.c:6100).
func Factorial(n int32) int32 {
	f := int32(1)
	for i := int32(2); i <= n; i++ {
		f *= i
	}
	return f
}

// StartBattle posiciona el motor en el inicio de combate (TryDoEventsBeforeFirstTurn).
func (e *Engine) StartBattle() {
	e.S.Struct.EventState.BeforeFirstTurn = state.FirstTurnEventsStart
	e.S.BattleMainFunc = e.TryDoEventsBeforeFirstTurn
}

// Step avanza exactamente una iteración del callback activo del combate.
func (e *Engine) Step() StepResult {
	if e.S.PendingInput != nil {
		return StepWaitingInput
	}
	if e.S.BattleMainFunc == nil {
		if e.S.BattleOutcome != 0 {
			return StepBattleEnded
		}
		return StepContinue
	}
	e.S.BattleMainFunc()
	if e.S.PendingInput != nil {
		return StepWaitingInput
	}
	if e.S.BattleMainFunc == nil && e.S.BattleOutcome != 0 {
		return StepBattleEnded
	}
	return StepContinue
}

// RunUntilInputOrEnd avanza la máquina de estados cooperativa hasta esperar entrada de cliente,
// finalizar el combate o alcanzar maxSteps pasos (guarda de seguridad contra bucles).
func (e *Engine) RunUntilInputOrEnd(maxSteps int) StepResult {
	if maxSteps <= 0 {
		maxSteps = 10000
	}
	for i := 0; i < maxSteps; i++ {
		res := e.Step()
		if res != StepContinue {
			return res
		}
	}
	return StepContinue
}

// --- Protección, Pursuit, Escape y Ordenamiento por Velocidad ---

// GetProtectType clasifica el alcance de una protección (PBH: GetProtectType en src/battle_util.c:5908-5929).
func GetProtectType(method model.ProtectMethod) model.ProtectType {
	switch method {
	case model.ProtectNone:
		return model.ProtectTypeNone
	case model.ProtectNormal,
		model.ProtectSpikyShield,
		model.ProtectKingsShield,
		model.ProtectBanefulBunker,
		model.ProtectBurningBulwark,
		model.ProtectObstruct,
		model.ProtectSilkTrap,
		model.ProtectMaxGuard:
		return model.ProtectTypeSingle
	case model.ProtectWideGuard,
		model.ProtectQuickGuard,
		model.ProtectCraftyShield,
		model.ProtectMatBlock:
		return model.ProtectTypeSide
	default:
		return model.ProtectTypeNone
	}
}

// IsPursuitTargetSet indica si algún combatiente está marcado como objetivo de Persecución (PBH: IsPursuitTargetSet en src/battle_util.c:9944).
func (e *Engine) IsPursuitTargetSet() bool {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if e.S.Struct.BattlerState[b].PursuitTarget {
			return true
		}
	}
	return false
}

// ClearPursuitValues limpia los marcadores de Persecución (PBH: ClearPursuitValues en src/battle_util.c:9954).
func (e *Engine) ClearPursuitValues() {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		e.S.Struct.BattlerState[b].PursuitTarget = false
	}
	e.S.Struct.PursuitStoredSwitch = constants.PartySize
}

// ClearPursuitValuesIfSet limpia Persecución si battler era su objetivo (PBH: ClearPursuitValuesIfSet en src/battle_util.c:9961).
func (e *Engine) ClearPursuitValuesIfSet(battler constants.BattlerID) {
	if e.S.Struct.BattlerState[battler].PursuitTarget {
		e.ClearPursuitValues()
	}
}

// IsAbilityPreventingEscape devuelve (battlerDef + 1) si alguna habilidad rival atrapa a battler (PBH: IsAbilityPreventingEscape en src/battle_util.c:5005-5032).
func (e *Engine) IsAbilityPreventingEscape(battler constants.BattlerID) uint8 {
	if e.S.BattleCfg.GhostsEscape >= constants.Gen6 && e.HasAnyType(battler, false, constants.TypeGhost) {
		return 0
	}
	isGrounded := e.IsBattlerGrounded(battler, e.GetBattlerAbility(battler), e.GetBattlerHoldEffect(battler))
	for opp := constants.BattlerID(0); uint8(opp) < e.S.BattlersCount; opp++ {
		if opp == battler || e.S.IsBattlerAlly(battler, opp) || !e.S.IsBattlerAlive(opp) {
			continue
		}
		ab := e.GetBattlerAbility(opp)
		if ab == constants.AbilityShadowTag && (e.S.BattleCfg.ShadowTagEscape <= constants.Gen3 || e.GetBattlerAbility(battler) != constants.AbilityShadowTag) {
			return uint8(opp) + 1
		}
		if ab == constants.AbilityArenaTrap && isGrounded {
			return uint8(opp) + 1
		}
		if ab == constants.AbilityMagnetPull && e.HasAnyType(battler, false, constants.TypeSteel) {
			return uint8(opp) + 1
		}
	}
	return 0
}

// CanBattlerEscape verifica si battler no está atrapado por estados/campo (sin comprobar habilidades rivales)
// (PBH: CanBattlerEscape en src/battle_util.c:5034-5052).
func (e *Engine) CanBattlerEscape(battler constants.BattlerID) bool {
	if e.S.Struct.BattlerState[battler].CommanderSpecies != constants.SpeciesNone {
		return false
	}
	if e.S.BattleCfg.GhostsEscape >= constants.Gen6 && e.HasAnyType(battler, false, constants.TypeGhost) {
		return true
	}
	v := &e.S.BattleMons[battler].Volatiles
	if v.EscapePrevention || v.Wrapped || v.Root {
		return false
	}
	if e.S.FieldStatuses&constants.StatusFieldFairyLock != 0 {
		return false
	}
	if v.SemiInvulnerable == constants.StateSkyDrop {
		return false
	}
	return true
}

// CanPlayerForfeitNormalTrainerBattle indica si el jugador puede rendirse en combates contra entrenadores
// (PBH: CanPlayerForfeitNormalTrainerBattle en src/battle_main.c:6109-6120).
func (e *Engine) CanPlayerForfeitNormalTrainerBattle() bool {
	if !e.S.BattleCfg.RunTrainerBattle {
		return false
	}
	if e.S.BattleTypeFlags&constants.BattleTypeFrontier != 0 {
		return false
	}
	if e.S.BattleTypeFlags&constants.BattleTypeRecordedInvalid != 0 {
		return false
	}
	return e.S.BattleTypeFlags&constants.BattleTypeTrainer != 0
}

// IsRunningFromBattleImpossible verifica si el jugador tiene prohibido o bloqueado huir
// (PBH: IsRunningFromBattleImpossible en src/battle_main.c:3977-4030).
func (e *Engine) IsRunningFromBattleImpossible(battler constants.BattlerID) uint8 {
	if e.worldFlagGet(e.S.BattleCfg.FlagNoRunning) {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCantEscape)
		return constants.BattleRunForbidden
	}

	var holdEffect constants.HoldEffect
	item := e.S.BattleMons[battler].Item
	if item == constants.ItemEnigmaBerryEReader {
		holdEffect = e.S.EnigmaBerries[battler].HoldEffect
	} else if e.S.Snap != nil {
		holdEffect = e.S.Snap.Items[item].HoldEffect
	}
	e.S.PotentialItemEffectTarget = battler

	if e.S.BattleTypeFlags&constants.BattleTypeFirstBattle != 0 {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgDontLeaveBirch)
		return constants.BattleRunForbidden
	}
	wildDouble := (e.S.BattleTypeFlags & (constants.BattleTypeDouble | constants.BattleTypeTrainer)) == constants.BattleTypeDouble
	if e.S.GetBattlerPosition(battler) == constants.BPositionPlayerRight && wildDouble &&
		e.S.IsBattlerAlive(e.S.GetBattlerAtPosition(constants.BPositionPlayerLeft)) {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCantEscape)
		return constants.BattleRunForbidden
	}

	if holdEffect == constants.HoldEffectCanAlwaysRun {
		return constants.BattleRunSuccess
	}
	if e.S.BattleCfg.GhostsEscape >= constants.Gen6 && e.HasAnyType(battler, false, constants.TypeGhost) {
		return constants.BattleRunSuccess
	}
	if e.S.BattleTypeFlags&constants.BattleTypeLink != 0 {
		return constants.BattleRunSuccess
	}
	if e.GetBattlerAbility(battler) == constants.AbilityRunAway {
		return constants.BattleRunSuccess
	}
	if blocker := e.IsAbilityPreventingEscape(battler); blocker != 0 {
		e.S.Scripting.Battler = constants.BattlerID(blocker - 1)
		e.S.LastUsedAbility = e.S.BattleMons[blocker-1].Ability
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgPreventsEscape)
		return constants.BattleRunFailure
	}
	if !e.CanBattlerEscape(battler) {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCantEscape)
		return constants.BattleRunForbidden
	}
	return constants.BattleRunSuccess
}

// TryRunFromBattle intenta escapar de un combate salvaje o rendirse según las fórmulas exactas de PBH
// (PBH: TryRunFromBattle en src/battle_util.c:543-639).
func (e *Engine) TryRunFromBattle(battler constants.BattlerID) bool {
	if e.worldFlagGet(e.S.BattleCfg.FlagNoRunning) {
		return false
	}

	var holdEffect constants.HoldEffect
	item := e.S.BattleMons[battler].Item
	if item == constants.ItemEnigmaBerryEReader {
		holdEffect = e.S.EnigmaBerries[battler].HoldEffect
	} else if e.S.Snap != nil {
		holdEffect = e.S.Snap.Items[item].HoldEffect
	}
	e.S.PotentialItemEffectTarget = battler

	escaped := false
	switch {
	case holdEffect == constants.HoldEffectCanAlwaysRun:
		e.S.LastUsedItem = item
		e.S.ProtectStructs[battler].FleeType = constants.FleeItem
		escaped = true
	case e.S.BattleCfg.GhostsEscape >= constants.Gen6 && e.HasAnyType(battler, false, constants.TypeGhost):
		escaped = true
	case e.GetBattlerAbility(battler) == constants.AbilityRunAway:
		e.S.LastUsedAbility = constants.AbilityRunAway
		e.S.ProtectStructs[battler].FleeType = constants.FleeAbility
		escaped = true
	case e.S.IsGhostBattleWithoutScope():
		if e.S.IsOnPlayerSide(battler) {
			escaped = true
		}
	case (e.S.BattleTypeFlags&(constants.BattleTypeFrontier|constants.BattleTypeTrainerHill) != 0) &&
		(e.S.BattleTypeFlags&constants.BattleTypeTrainer != 0):
		escaped = true
	case e.CanPlayerForfeitNormalTrainerBattle():
		escaped = true
	default:
		opp := constants.BattleOpposite(battler)
		if !e.S.IsBattlerAlive(opp) {
			opp |= constants.BitFlank
		}
		playerSpd := uint32(e.S.BattleMons[battler].Speed)
		oppSpd := uint32(e.S.BattleMons[opp].Speed)
		if playerSpd < oppSpd && oppSpd > 0 {
			// Nota PBH: speedVar es u8 (truncado a 8 bits como en src/battle_util.c:619)
			speedVar := uint8((playerSpd*128)/oppSpd + uint32(e.S.Struct.RunTries)*30)
			if uint16(speedVar) > (e.S.RNG.Random() & 0xFF) {
				escaped = true
			}
		} else {
			escaped = true
		}
		e.S.Struct.RunTries++
	}

	if escaped {
		e.S.CurrentTurnActionNum = e.S.BattlersCount
		e.S.BattleOutcome = constants.BOutcomeRan
	}
	return escaped
}

// SortBattlersBySpeed ordena el slice battlers por velocidad total usando insertion sort estable
// idéntico a PBH (PBH: SortBattlersBySpeed en src/battle_util.c:9200-9240).
func (e *Engine) SortBattlersBySpeed(battlers []constants.BattlerID, slowToFast bool) {
	n := int(e.S.BattlersCount)
	if n > len(battlers) {
		n = len(battlers)
	}
	var speeds [constants.MaxBattlersCount]uint16
	for i := 0; i < n; i++ {
		b := battlers[i]
		speeds[i] = uint16(e.GetBattlerTotalSpeedStat(b, e.GetBattlerAbility(b), e.GetBattlerHoldEffect(b)))
	}
	for i := 1; i < n; i++ {
		currB := battlers[i]
		currS := speeds[i]
		j := i - 1
		if slowToFast {
			for j >= 0 && speeds[j] > currS {
				battlers[j+1] = battlers[j]
				speeds[j+1] = speeds[j]
				j--
			}
		} else {
			for j >= 0 && speeds[j] < currS {
				battlers[j+1] = battlers[j]
				speeds[j+1] = speeds[j]
				j--
			}
		}
		battlers[j+1] = currB
		speeds[j+1] = currS
	}
}

// SwapTurnOrder intercambia dos entradas en ActionsByTurnOrder y BattlerByTurnOrder (PBH: SwapTurnOrder en src/battle_main.c:4665).
func (e *Engine) SwapTurnOrder(id1, id2 uint8) {
	e.S.ActionsByTurnOrder[id1], e.S.ActionsByTurnOrder[id2] = e.S.ActionsByTurnOrder[id2], e.S.ActionsByTurnOrder[id1]
	e.S.BattlerByTurnOrder[id1], e.S.BattlerByTurnOrder[id2] = e.S.BattlerByTurnOrder[id2], e.S.BattlerByTurnOrder[id1]
}

// TryClearRageAndFuryCutter limpia Furia si el movimiento elegido no tiene MoveEffectRage
// (PBH: TryClearRageAndFuryCutter en src/battle_util.c:1917-1924).
func (e *Engine) TryClearRageAndFuryCutter() {
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if !e.S.Snap.MoveHasAdditionalEffect(e.S.ChosenMoveByBattler[b], constants.MoveEffectRage) {
			e.S.BattleMons[b].Volatiles.Rage = false
		}
	}
}

// --- Limpieza de cambio, debilitamiento y turno ---

// SwitchInClearSetData limpia o transfiere (Baton Pass / Shed Tail) los volátiles y contadores de un combatiente al entrar
// (PBH: SwitchInClearSetData en src/battle_main.c:3105-3259).
func (e *Engine) SwitchInClearSetData(battler constants.BattlerID, volatilesCopy *state.Volatiles) {
	effect := e.S.Snap.GetMoveEffect(e.S.CurrentMove)
	e.ClearIllusionMon(battler)

	if effect != constants.EffectBatonPass {
		for st := constants.Stat(0); st < constants.NumBattleStats; st++ {
			e.S.BattleMons[battler].StatStages[st] = constants.DefaultStatStage
		}
		for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
			if e.S.BattleMons[i].Volatiles.EscapePrevention && e.S.BattleMons[i].Volatiles.BattlerPreventingEscape == battler {
				e.S.BattleMons[i].Volatiles.EscapePrevention = false
			}
			if e.S.BattleMons[i].Volatiles.LockOn != 0 && e.S.BattleMons[i].Volatiles.BattlerWithSureHit == battler {
				e.S.BattleMons[i].Volatiles.LockOn = 0
				e.S.BattleMons[i].Volatiles.BattlerWithSureHit = 0
			}
		}
	}
	if effect != constants.EffectBatonPass || e.S.BattleCfg.BatonPassTrapping >= constants.Gen5 {
		for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
			if e.S.BattleMons[i].Volatiles.EscapePrevention && e.S.BattleMons[i].Volatiles.BattlerPreventingEscape == battler {
				e.S.BattleMons[i].Volatiles.EscapePrevention = false
			}
		}
	}

	e.S.BattleMons[battler].Volatiles = state.Volatiles{}
	if effect == constants.EffectBatonPass && volatilesCopy != nil {
		dst := &e.S.BattleMons[battler].Volatiles
		// 21 volátiles marcados V_BATON_PASSABLE en include/constants/battle.h + temporizadores asociados
		dst.ConfusionTurns = volatilesCopy.ConfusionTurns
		dst.Substitute = volatilesCopy.Substitute
		dst.EscapePrevention = volatilesCopy.EscapePrevention
		dst.Cursed = volatilesCopy.Cursed
		dst.DragonCheer = volatilesCopy.DragonCheer
		dst.FocusEnergy = volatilesCopy.FocusEnergy
		dst.MudSport = volatilesCopy.MudSport
		dst.WaterSport = volatilesCopy.WaterSport
		dst.InfiniteConfusion = volatilesCopy.InfiniteConfusion
		dst.LeechSeed = volatilesCopy.LeechSeed
		dst.LockOn = volatilesCopy.LockOn
		dst.PerishSong = volatilesCopy.PerishSong
		dst.Root = volatilesCopy.Root
		dst.GastroAcid = volatilesCopy.GastroAcid
		dst.Embargo = volatilesCopy.Embargo
		dst.Telekinesis = volatilesCopy.Telekinesis
		dst.MagnetRise = volatilesCopy.MagnetRise
		dst.HealBlock = volatilesCopy.HealBlock
		dst.AquaRing = volatilesCopy.AquaRing
		dst.PowerTrick = volatilesCopy.PowerTrick
		dst.NoRetreat = volatilesCopy.NoRetreat

		for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
			if !e.S.IsBattlerAlly(battler, i) &&
				e.S.BattleMons[i].Volatiles.LockOn != 0 &&
				e.S.BattleMons[i].Volatiles.BattlerWithSureHit == battler {
				e.S.BattleMons[i].Volatiles.LockOn = 0
			}
		}
		if dst.PowerTrick {
			e.S.BattleMons[battler].Attack, e.S.BattleMons[battler].Defense = e.S.BattleMons[battler].Defense, e.S.BattleMons[battler].Attack
		}
		dst.SubstituteHP = volatilesCopy.SubstituteHP
		dst.BattlerWithSureHit = volatilesCopy.BattlerWithSureHit
		dst.PerishSongTimer = volatilesCopy.PerishSongTimer
		dst.BattlerPreventingEscape = volatilesCopy.BattlerPreventingEscape
		dst.EmbargoTimer = volatilesCopy.EmbargoTimer
		dst.HealBlockTimer = volatilesCopy.HealBlockTimer
	} else if effect == constants.EffectShedTail && volatilesCopy != nil {
		e.S.BattleMons[battler].Volatiles.Substitute = true
		e.S.BattleMons[battler].Volatiles.SubstituteHP = volatilesCopy.SubstituteHP
	}

	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		if uint8(e.S.BattleMons[i].Volatiles.Infatuation) == constants.InfatuatedWith(battler) {
			e.S.BattleMons[i].Volatiles.Infatuation = 0
		}
		if e.S.BattleMons[i].Volatiles.Wrapped && e.S.BattleMons[i].Volatiles.WrappedBy == battler {
			e.S.BattleMons[i].Volatiles.Wrapped = false
		}
		if e.S.BattleMons[i].Volatiles.SyrupBomb && e.S.BattleMons[i].Volatiles.StickySyrupedBy == battler {
			e.S.BattleMons[i].Volatiles.SyrupBomb = false
		}
		if e.S.BattleMons[i].Volatiles.Octolock && e.S.BattleMons[i].Volatiles.OctolockedBy == battler {
			e.S.BattleMons[i].Volatiles.Octolock = false
		}
	}

	if GetProtectType(model.ProtectMethod(e.S.ProtectStructs[battler].Protected)) == model.ProtectTypeSingle {
		e.S.ProtectStructs[battler].Protected = uint8(model.ProtectNone)
	}

	e.S.Struct.MoveResultFlags[battler] = 0
	e.S.Struct.BattlerState[battler].IsFirstTurn = 2
	e.S.Struct.BattlerState[battler].Fainted = false
	if volatilesCopy != nil {
		e.S.BattleMons[battler].Volatiles.TruantSwitchInHack = volatilesCopy.TruantSwitchInHack
	}
	e.S.LastMoves[battler] = constants.MoveNone
	e.S.LastLandedMoves[battler] = constants.MoveNone
	e.S.LastHitByType[battler] = 0
	e.S.LastUsedMoveType[battler] = 0
	e.S.LastResultingMoves[battler] = constants.MoveNone
	e.S.LastPrintedMoves[battler] = constants.MoveNone
	e.S.LastHitBy[battler] = 0xFF

	e.S.Struct.LastTakenMove[battler] = constants.MoveNone
	e.S.Struct.LastTakenMoveFrom[battler] = [constants.MaxBattlersCount]constants.Move{}
	e.S.Struct.BattlerState[battler].StompingTantrumTimer = 0
	e.S.Struct.PalaceFlags &^= 1 << uint(battler)
	e.S.Struct.BattlerState[battler].CanPickupItem = false
	e.S.Struct.BattlerState[battler].WasAboveHalfHP = e.S.BattleMons[battler].HP > e.S.BattleMons[battler].MaxHP/2
	e.S.Struct.HazardsCounter = 0

	e.ClearPursuitValuesIfSet(battler)

	for sIdx := range e.S.SideTimers {
		if e.S.SideTimers[sIdx].StickyWebBattlerID == battler {
			e.S.SideTimers[sIdx].StickyWebBattlerID = 0xFF
		}
	}
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		if i != battler && !e.S.IsBattlerAlly(i, battler) {
			e.S.Struct.LastTakenMove[i] = constants.MoveNone
		}
		e.S.Struct.LastTakenMoveFrom[i][battler] = constants.MoveNone
	}

	e.S.Struct.ChoicedMove[battler] = constants.MoveNone
	e.S.Struct.EventState.ArenaTurn = 0xFF
	e.S.SpecialStatuses[battler].DamagedByAttack = false
	e.S.AILogic.EjectButtonSwitch = false
	e.S.AILogic.EjectPackSwitch = false

	if e.S.AI != nil {
		e.S.AI.UpdateSwitchInData(e.S, battler)
	}
}

// FaintClearSetData limpia el estado de un combatiente al debilitarse, libera Commander/Sky Drop
// y devuelve ScriptThrashConfuses si una víctima de Sky Drop queda confusa por fatiga
// (PBH: FaintClearSetData en src/battle_main.c:3261-3402).
func (e *Engine) FaintClearSetData(battler constants.BattlerID) state.ScriptID {
	result := state.ScriptNone

	for st := constants.Stat(0); st < constants.NumBattleStats; st++ {
		e.S.BattleMons[battler].StatStages[st] = constants.DefaultStatStage
	}

	keepGastroAcid := e.S.BattleMons[battler].Volatiles.GastroAcid
	keepTransformed := e.S.BattleMons[battler].Volatiles.Transformed
	e.S.BattleMons[battler].Volatiles = state.Volatiles{
		GastroAcid:  keepGastroAcid,
		Transformed: keepTransformed,
	}

	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		if e.S.BattleMons[i].Volatiles.EscapePrevention && e.S.BattleMons[i].Volatiles.BattlerPreventingEscape == battler {
			e.S.BattleMons[i].Volatiles.EscapePrevention = false
		}
		if uint8(e.S.BattleMons[i].Volatiles.Infatuation) == constants.InfatuatedWith(battler) {
			e.S.BattleMons[i].Volatiles.Infatuation = 0
		}
		if e.S.BattleMons[i].Volatiles.Wrapped && e.S.BattleMons[i].Volatiles.WrappedBy == battler {
			e.S.BattleMons[i].Volatiles.Wrapped = false
		}
		if e.S.BattleMons[i].Volatiles.SyrupBomb && e.S.BattleMons[i].Volatiles.StickySyrupedBy == battler {
			e.S.BattleMons[i].Volatiles.SyrupBomb = false
		}
		if e.S.BattleMons[i].Volatiles.Octolock && e.S.BattleMons[i].Volatiles.OctolockedBy == battler {
			e.S.BattleMons[i].Volatiles.Octolock = false
		}
	}

	if GetProtectType(model.ProtectMethod(e.S.ProtectStructs[battler].Protected)) == model.ProtectTypeSingle {
		e.S.ProtectStructs[battler].Protected = uint8(model.ProtectNone)
	}
	ps := &e.S.ProtectStructs[battler]
	ps.Quash = false
	ps.NoValidMoves = false
	ps.HelpingHand = 0
	ps.BounceMove = false
	ps.StealMove = false
	ps.ChargingTurn = false
	ps.FleeType = 0
	ps.StatRaised = false
	ps.PranksterElevated = false

	e.S.Struct.BattlerState[battler].IsFirstTurn = 2
	e.S.LastMoves[battler] = constants.MoveNone
	e.S.LastLandedMoves[battler] = constants.MoveNone
	e.S.LastHitByType[battler] = 0
	e.S.LastUsedMoveType[battler] = 0
	e.S.LastResultingMoves[battler] = constants.MoveNone
	e.S.LastPrintedMoves[battler] = constants.MoveNone
	e.S.LastHitBy[battler] = 0xFF

	e.S.Struct.ChoicedMove[battler] = constants.MoveNone
	e.S.Struct.LastTakenMove[battler] = constants.MoveNone
	e.S.Struct.LastTakenMoveFrom[battler] = [constants.MaxBattlersCount]constants.Move{}
	e.S.Struct.PalaceFlags &^= 1 << uint(battler)
	if battler == e.S.BattlerAttacker {
		e.S.Struct.MoldBreakerActive = false
	}

	e.ClearPursuitValuesIfSet(battler)

	if e.S.Struct.BattlerState[battler].CommanderSpecies != constants.SpeciesNone {
		partner := constants.BattlePartner(battler)
		e.S.Struct.BattlerState[battler].CommanderSpecies = constants.SpeciesNone
		e.S.BattleMons[partner].Volatiles.SemiInvulnerable = constants.StateNone
	}

	for sIdx := range e.S.SideTimers {
		if e.S.SideTimers[sIdx].StickyWebBattlerID == battler {
			e.S.SideTimers[sIdx].StickyWebBattlerID = 0xFF
		}
	}
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		if i != battler && !e.S.IsBattlerAlly(i, battler) {
			e.S.Struct.LastTakenMove[i] = constants.MoveNone
		}
		e.S.Struct.LastTakenMoveFrom[i][battler] = constants.MoveNone
	}

	if e.S.Snap != nil {
		sp := e.S.Snap.Species[e.S.BattleMons[battler].Species]
		e.S.BattleMons[battler].Types[0] = sp.Types[0]
		e.S.BattleMons[battler].Types[1] = sp.Types[1]
	}
	e.S.BattleMons[battler].Types[2] = constants.TypeMystery

	if e.S.AI != nil {
		e.S.AI.UpdateFaintData(e.S, battler)
	}
	e.TryBattleFormChange(battler, constants.FormChangeFaint, e.GetBattlerAbility(battler))

	if e.S.Struct.SkyDropTargets[battler] != state.SkyDropNoTarget {
		other := constants.BattlerID(e.S.Struct.SkyDropTargets[battler])
		e.S.Struct.SkyDropTargets[battler] = state.SkyDropNoTarget
		if int(other) < len(e.S.Struct.SkyDropTargets) {
			e.S.Struct.SkyDropTargets[other] = state.SkyDropNoTarget
			if e.S.BattleMons[other].Volatiles.SemiInvulnerable == constants.StateSkyDrop {
				e.S.BattleMons[other].Volatiles.SemiInvulnerable = constants.StateNone
				if e.S.BattleMons[other].Volatiles.RampageTurns != 0 {
					e.S.BattleMons[other].Volatiles.RampageTurns = 0
					ab := e.GetBattlerAbility(other)
					if ab != constants.AbilityOwnTempo &&
						e.S.BattleMons[other].Volatiles.ConfusionTurns == 0 &&
						!e.IsMistyTerrainAffected(other, ab, e.GetBattlerHoldEffect(other), e.S.FieldStatuses) {
						e.S.BattleMons[other].Volatiles.ConfusionTurns = uint8((e.S.RNG.Random() % 4) + 2)
						e.S.BattlerAttacker = other
						result = state.ScriptThrashConfuses
					}
				}
			}
		}
	}

	return result
}

// TurnValuesCleanUp limpia estructuras transitorias de turno (beforeEndTurn=true antes de DoEndTurnEffects, false al cierre)
// (PBH: TurnValuesCleanUp en src/battle_main.c:5043-5089).
func (e *Engine) TurnValuesCleanUp(beforeEndTurn bool) {
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		if beforeEndTurn {
			e.S.ProtectStructs[i].Protected = uint8(model.ProtectNone)
			e.S.ProtectStructs[i].Quash = false
			e.S.ProtectStructs[i].UsedCustapBerry = false
			e.S.ProtectStructs[i].QuickDraw = false
			e.S.QueuedStatBoosts[i] = state.QueuedStatBoost{}
		} else {
			e.S.ProtectStructs[i] = state.ProtectStruct{}
			if e.S.Struct.BattlerState[i].IsFirstTurn > 0 {
				e.S.Struct.BattlerState[i].IsFirstTurn--
			}
			if e.S.BattleMons[i].Volatiles.RechargeTimer > 0 {
				e.S.BattleMons[i].Volatiles.RechargeTimer--
			}
			e.S.Struct.BattlerState[i].CanPickupItem = false
			e.S.Struct.BattlerState[i].WasAboveHalfHP = false
		}
		if e.S.BattleMons[i].Volatiles.SubstituteHP == 0 {
			e.S.BattleMons[i].Volatiles.Substitute = false
		}
		if e.S.BattleMons[i].Volatiles.SemiInvulnerable != constants.StateCommander {
			e.S.Struct.BattlerState[i].CommandingDondozo = false
		}
		e.S.SpecialStatuses[i].ParentalBondState = 0
		e.S.Struct.BattlerState[i].UsedEjectItem = false
		e.S.ProtectStructs[i].LashOutAffected = false
		e.S.BattleMons[i].Volatiles.Endured = false
	}

	e.S.SideTimers[constants.BSidePlayer].FollowMeTimer = 0
	e.S.SideTimers[constants.BSideOpponent].FollowMeTimer = 0
	e.S.Struct.PledgeMove = false
	e.S.Struct.TryDestinyBond = false
	e.S.Struct.TryGrudge = false
	e.ClearPursuitValues()
	e.ClearDamageCalcResults()
}

// SwitchPartyOrder actualiza el orden visual/lógico de equipo en BattlerPartyOrders al cambiar de Pokémon
// (PBH: SwitchPartyOrder en src/battle_main.c:4051-4079).
func (e *Engine) SwitchPartyOrder(battler constants.BattlerID) {
	order := e.S.Struct.BattlerPartyOrders[battler]
	partyID1 := findOrderSlot(order, uint8(e.S.BattlerPartyIndexes[battler]))
	partyID2 := findOrderSlot(order, e.S.Struct.MonToSwitchIntoID[battler])
	swapOrderSlots(&order, partyID1, partyID2)
	e.S.Struct.BattlerPartyOrders[battler] = order
	if e.S.IsDoubleBattle() {
		e.S.Struct.BattlerPartyOrders[constants.BattlePartner(battler)] = order
	}
}

// SwitchTwoBattlersInParty intercambia dos combatientes en el orden de equipo (PBH: SwitchTwoBattlersInParty en src/battle_main.c:4032-4049).
func (e *Engine) SwitchTwoBattlersInParty(battler, battler2 constants.BattlerID) {
	order := e.S.Struct.BattlerPartyOrders[battler]
	partyID1 := findOrderSlot(order, uint8(e.S.BattlerPartyIndexes[battler]))
	partyID2 := findOrderSlot(order, uint8(e.S.BattlerPartyIndexes[battler2]))
	swapOrderSlots(&order, partyID1, partyID2)
	e.S.Struct.BattlerPartyOrders[battler] = order
	e.S.Struct.BattlerPartyOrders[constants.BattlePartner(battler)] = order
}

func findOrderSlot(order [constants.PartySize / 2]uint8, partyID uint8) uint8 {
	for i := uint8(0); i < constants.PartySize; i++ {
		if getOrderNibble(order, i) == partyID {
			return i
		}
	}
	return 0
}

func getOrderNibble(order [constants.PartySize / 2]uint8, slot uint8) uint8 {
	b := order[slot/2]
	if slot%2 == 0 {
		return (b & 0xF0) >> 4
	}
	return b & 0x0F
}

func setOrderNibble(order *[constants.PartySize / 2]uint8, slot uint8, val uint8) {
	if slot%2 == 0 {
		order[slot/2] = (order[slot/2] & 0x0F) | ((val & 0x0F) << 4)
	} else {
		order[slot/2] = (order[slot/2] & 0xF0) | (val & 0x0F)
	}
}

func swapOrderSlots(order *[constants.PartySize / 2]uint8, s1, s2 uint8) {
	v1 := getOrderNibble(*order, s1)
	v2 := getOrderNibble(*order, s2)
	setOrderNibble(order, s1, v2)
	setOrderNibble(order, s2, v1)
}

// --- Fase previa al primer turno y selección de acciones ---

// TryDoEventsBeforeFirstTurn ejecuta la máquina de estados de 11 pasos previa al turno 1
// (PBH: TryDoEventsBeforeFirstTurn en src/battle_main.c:3738-3884).
func (e *Engine) TryDoEventsBeforeFirstTurn() {
	if e.S.ControllerExecFlags != 0 || e.S.PendingInput != nil {
		return
	}

	switch e.S.Struct.EventState.BeforeFirstTurn {
	case state.FirstTurnEventsStart:
		if e.S.BattleTypeFlags&constants.BattleTypeSafari == 0 {
			for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
				e.S.Struct.MonToSwitchIntoID[b] = constants.PartySize
				mon := e.S.GetBattlerMon(b)
				if !e.S.IsBattlerAlive(b) || e.S.BattleMons[b].Species == constants.SpeciesNone || (mon != nil && mon.Box.IsEgg) {
					e.S.AbsentBattlerFlags |= 1 << uint(b)
				}
			}
		}
		e.S.Struct.SpeedTieBreaks = uint8(e.S.RNG.RandomUniform(rng.RNGSpeedTie, 0, uint32(Factorial(int32(constants.MaxBattlersCount))-1)))
		e.S.BattleTurnCounter = 0
		e.S.Struct.EventState.BeforeFirstTurn++

	case state.FirstTurnEventsOverworldWeather,
		state.FirstTurnEventsTerrain,
		state.FirstTurnEventsStartingStatus:
		// M4 conectará TryFieldEffects aquí; en M2 avanzamos limpiamente.
		e.S.Struct.EventState.BeforeFirstTurn++

	case state.FirstTurnEventsTotemBoost:
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if e.S.QueuedStatBoosts[b].Stats != 0 && !e.S.ProtectStructs[b].EatMirrorHerb && e.S.ProtectStructs[b].ActivateOpportunist == 0 {
				e.S.BattlerAttacker = b
				e.BattleScriptExecute(state.ScriptTotemVar)
				return
			}
		}
		e.S.QueuedStatBoosts = [constants.MaxBattlersCount]state.QueuedStatBoost{}
		e.S.Struct.EventState.BeforeFirstTurn++

	case state.FirstTurnSwitchInEvents:
		e.S.Struct.EventState.SwitchIn = 0
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			e.S.Struct.BattlerState[b].SwitchIn = true
		}
		if e.SwitchInHook != nil {
			e.SwitchInHook(e)
		} else {
			e.BattleScriptPushCursorAndCallback(state.ScriptFirstTurnSwitchInEvents)
		}
		e.S.Struct.EventState.BeforeFirstTurn++

	case state.FirstTurnFaintedBattlers:
		if e.HandleFaintedMonActions() {
			return
		}
		e.S.Struct.EventState.FaintedAction = 0
		e.S.Struct.EventState.BeforeFirstTurn++

	case state.FirstTurnEventsTrainerSlideA,
		state.FirstTurnEventsTrainerSlideB,
		state.FirstTurnEventsTrainerSlidePartner:
		e.S.Struct.EventState.BeforeFirstTurn++

	case state.FirstTurnEventsEnd:
		for b := constants.BattlerID(0); b < constants.MaxBattlersCount; b++ {
			e.S.Struct.MonToSwitchIntoID[b] = constants.PartySize
			e.S.ChosenActionByBattler[b] = state.BActionNone
			e.S.ChosenMoveByBattler[b] = constants.MoveNone
		}
		e.TurnValuesCleanUp(false)
		e.S.SpecialStatuses = [constants.MaxBattlersCount]state.SpecialStatus{}
		e.AssignUsableGimmicks()
		e.S.BattleMainFunc = e.HandleTurnActionSelectionState
		e.S.ResetSentPokesToOpponentValue()
		e.S.BattleCommunication = [constants.BattleCommunicationEntriesCount]uint8{}
		e.S.Struct.EventState.EndTurnBlock = 0
		e.S.Struct.EventState.EndTurnBattler = 0
		e.S.Scripting.MoveEndState = 0
		e.S.Struct.EventState.FaintedAction = 0
		e.S.Struct.EventState.EndTurn = 0
		e.S.QueuedStatBoosts = [constants.MaxBattlersCount]state.QueuedStatBoost{}
		if e.S.AI != nil {
			e.S.AI.SetLogicDataForTurn(e.S)
		}
		if e.S.BattleTypeFlags&constants.BattleTypeArena != 0 {
			e.BattleScriptExecute(state.ScriptArenaTurnBeginning)
		}
		e.S.Struct.EventState.BeforeFirstTurn = state.FirstTurnEventsStart
	}
}

// HandleTurnActionSelectionState recopila las acciones de todos los combatientes activos vía state.Actor
// y suspende cooperativamente con PendingInput si un jugador remoto aún no ha respondido
// (PBH: HandleTurnActionSelectionState en src/battle_main.c:4093-4530).
func (e *Engine) HandleTurnActionSelectionState() {
	if e.S.PendingInput != nil || e.S.ControllerExecFlags != 0 {
		return
	}
	if e.S.World != nil {
		e.S.World.ClearExplosionFaintCause()
	}
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if e.S.ChosenActionByBattler[b] != state.BActionNone {
			continue
		}
		if !e.S.IsBattlerAlive(b) || e.S.Struct.BattlerState[b].CommandingDondozo {
			e.S.ChosenActionByBattler[b] = state.BActionNothingFainted
			continue
		}
		actor := e.S.Actors[b]
		if actor == nil {
			// Sin actor conectado: suspender pidiendo acción al cliente.
			e.S.PendingInput = &state.PendingInputRequest{
				Battler: b,
				Kind:    state.InputChooseAction,
			}
			return
		}
		var chosenAction state.BattleAction
		if e.hasPendingAction[b] {
			chosenAction = e.pendingAction[b]
		} else {
			dec := actor.ChooseAction(e.S, b)
			if !dec.Ready {
				e.S.PendingInput = &state.PendingInputRequest{
					Battler: b,
					Kind:    state.InputChooseAction,
				}
				return
			}
			chosenAction = dec.Action
		}
		e.S.ChosenActionByBattler[b] = chosenAction
		switch chosenAction {
		case state.BActionUseMove:
			mDec := actor.ChooseMove(e.S, b)
			if !mDec.Ready {
				e.hasPendingAction[b] = true
				e.pendingAction[b] = chosenAction
				e.S.ChosenActionByBattler[b] = state.BActionNone
				e.S.PendingInput = &state.PendingInputRequest{
					Battler: b,
					Kind:    state.InputChooseMove,
				}
				return
			}
			e.hasPendingAction[b] = false
			if mDec.Canceled {
				e.S.ChosenActionByBattler[b] = state.BActionNone
				e.S.PendingInput = &state.PendingInputRequest{
					Battler: b,
					Kind:    state.InputChooseAction,
				}
				return
			}
			if mDec.MoveSlot < constants.MaxMonMoves {
				e.S.Struct.ChosenMovePositions[b] = mDec.MoveSlot
				e.S.ChosenMoveByBattler[b] = e.S.BattleMons[b].Moves[mDec.MoveSlot]
			}
			e.S.Struct.MoveTarget[b] = uint16(mDec.Target)
			if mDec.ActivateGimmick && e.CanActivateGimmick(b, e.S.Struct.Gimmick.UsableGimmick[b]) {
				e.S.Struct.Gimmick.ToActivate |= 1 << uint(b)
			}
		case state.BActionSwitch:
			sDec := actor.ChoosePokemon(e.S, b, 0, 0)
			if !sDec.Ready {
				e.hasPendingAction[b] = true
				e.pendingAction[b] = chosenAction
				e.S.ChosenActionByBattler[b] = state.BActionNone
				e.S.PendingInput = &state.PendingInputRequest{
					Battler: b,
					Kind:    state.InputChoosePokemon,
				}
				return
			}
			e.hasPendingAction[b] = false
			if sDec.Canceled {
				e.S.ChosenActionByBattler[b] = state.BActionNone
				e.S.PendingInput = &state.PendingInputRequest{
					Battler: b,
					Kind:    state.InputChooseAction,
				}
				return
			}
			e.S.Struct.MonToSwitchIntoID[b] = sDec.PartyIndex
		case state.BActionUseItem, state.BActionThrowBall:
			iDec := actor.ChooseItem(e.S, b)
			if !iDec.Ready {
				e.hasPendingAction[b] = true
				e.pendingAction[b] = chosenAction
				e.S.ChosenActionByBattler[b] = state.BActionNone
				e.S.PendingInput = &state.PendingInputRequest{
					Battler: b,
					Kind:    state.InputChooseItem,
				}
				return
			}
			e.hasPendingAction[b] = false
			if iDec.Canceled {
				e.S.ChosenActionByBattler[b] = state.BActionNone
				e.S.PendingInput = &state.PendingInputRequest{
					Battler: b,
					Kind:    state.InputChooseAction,
				}
				return
			}
			e.S.Struct.ChosenItem[b] = iDec.ItemID
			e.S.Struct.ItemPartyIndex[b] = iDec.PartyIndex
			e.S.Struct.ItemMoveIndex[b] = iDec.MoveIndex
		default:
			e.hasPendingAction[b] = false
		}
	}

	e.S.BattleMainFunc = e.SetActionsAndBattlersTurnOrder
}

// --- Cálculo y ejecución del orden de turno ---

// SetActionsAndBattlersTurnOrder ordena las acciones y combatientes del turno respetando
// Safari, huida prioritaria, ítems/cambios/Poké Balls antes que movimientos, Quick Claw/Quick Draw/Custap Berry
// y comparación exacta GetWhichBattlerFaster (PBH: SetActionsAndBattlersTurnOrder en src/battle_main.c:4927-5041).
func (e *Engine) SetActionsAndBattlersTurnOrder() {
	var turnOrderID uint8

	if e.S.BattleTypeFlags&constants.BattleTypeSafari != 0 {
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			e.S.ActionsByTurnOrder[turnOrderID] = e.S.ChosenActionByBattler[b]
			e.S.BattlerByTurnOrder[turnOrderID] = b
			turnOrderID++
		}
	} else {
		var runner constants.BattlerID
		hasRunner := false
		if e.S.BattleTypeFlags&constants.BattleTypeLink != 0 {
			for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
				if e.S.ChosenActionByBattler[b] == state.BActionRun {
					runner = b
					hasRunner = true
					break
				}
			}
		} else {
			if e.S.ChosenActionByBattler[0] == state.BActionRun {
				runner = constants.BBattler0
				hasRunner = true
			}
			if e.S.BattlersCount > 2 && e.S.ChosenActionByBattler[2] == state.BActionRun {
				runner = constants.BBattler2
				hasRunner = true
			}
		}

		if hasRunner {
			e.S.ActionsByTurnOrder[0] = e.S.ChosenActionByBattler[runner]
			e.S.BattlerByTurnOrder[0] = runner
			turnOrderID = 1
			for b2 := constants.BattlerID(0); uint8(b2) < e.S.BattlersCount; b2++ {
				if b2 != runner {
					e.S.ActionsByTurnOrder[turnOrderID] = e.S.ChosenActionByBattler[b2]
					e.S.BattlerByTurnOrder[turnOrderID] = b2
					turnOrderID++
				}
			}
		} else {
			var quickClawRand [constants.MaxBattlersCount]bool
			var quickDrawRand [constants.MaxBattlersCount]bool

			for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
				act := e.S.ChosenActionByBattler[b]
				if act == state.BActionUseItem || act == state.BActionSwitch || act == state.BActionThrowBall {
					e.S.ActionsByTurnOrder[turnOrderID] = act
					e.S.BattlerByTurnOrder[turnOrderID] = b
					turnOrderID++
				}
			}
			for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
				act := e.S.ChosenActionByBattler[b]
				if act != state.BActionUseItem && act != state.BActionSwitch && act != state.BActionThrowBall {
					e.S.ActionsByTurnOrder[turnOrderID] = act
					e.S.BattlerByTurnOrder[turnOrderID] = b
					quickClawRand[b] = e.S.RNG.RandomPercentage(rng.RNGQuickClaw, int(e.GetBattlerHoldEffectParam(b)))
					quickDrawRand[b] = e.S.RNG.RandomPercentage(rng.RNGQuickDraw, 30)
					turnOrderID++
				}
			}

			var cv state.BattleCalcValues
			for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
				cv.Abilities[b] = e.GetBattlerAbility(b)
				cv.HoldEffects[b] = e.GetBattlerHoldEffect(b)
			}
			for i := uint8(0); i+1 < e.S.BattlersCount; i++ {
				for j := i + 1; j < e.S.BattlersCount; j++ {
					cv.BattlerAtk = e.S.BattlerByTurnOrder[i]
					cv.BattlerDef = e.S.BattlerByTurnOrder[j]
					e.tryChangingTurnOrderEffects(&cv, quickClawRand[:], quickDrawRand[:])
					a1 := e.S.ActionsByTurnOrder[i]
					a2 := e.S.ActionsByTurnOrder[j]
					if a1 != state.BActionUseItem && a2 != state.BActionUseItem &&
						a1 != state.BActionSwitch && a2 != state.BActionSwitch &&
						a1 != state.BActionThrowBall && a2 != state.BActionThrowBall {
						if e.GetWhichBattlerFaster(&cv, false) == -1 {
							e.SwapTurnOrder(i, j)
						}
					}
				}
			}
		}
	}

	e.S.BattleMainFunc = e.CheckChangingTurnOrderEffects
	e.S.Struct.QuickClawBattlerID = 0
}

func (e *Engine) tryChangingTurnOrderEffects(cv *state.BattleCalcValues, quickClawRand, quickDrawRand []bool) {
	checkOne := func(b constants.BattlerID) {
		ab := cv.Abilities[b]
		he := cv.HoldEffects[b]
		if ab == constants.AbilityQuickDraw && !e.IsBattleMoveStatus(e.S.ChosenMoveByBattler[b]) && quickDrawRand[b] {
			e.S.ProtectStructs[b].QuickDraw = true
		}
		if !e.S.ProtectStructs[b].QuickDraw &&
			((he == constants.HoldEffectQuickClaw && quickClawRand[b]) ||
				(he == constants.HoldEffectCustapBerry && e.HasEnoughHpToEatBerry(b, ab, 4, e.S.BattleMons[b].Item))) {
			e.S.ProtectStructs[b].UsedCustapBerry = true
		}
	}
	checkOne(cv.BattlerAtk)
	checkOne(cv.BattlerDef)
}

// CheckChangingTurnOrderEffects anuncia activaciones de Garra Rápida / Mano Rápida / Baya Chiri y prepara la fase de ejecución
// (PBH: CheckChangingTurnOrderEffects en src/battle_main.c:5230-5302).
func (e *Engine) CheckChangingTurnOrderEffects() {
	if e.S.HitMarker&constants.HitMarkerRun == 0 {
		for uint8(e.S.Struct.QuickClawBattlerID) < e.S.BattlersCount {
			b := e.S.Struct.QuickClawBattlerID
			e.S.BattlerAttacker = b
			e.S.Struct.QuickClawBattlerID++
			if e.S.ChosenActionByBattler[b] == state.BActionUseMove &&
				e.S.Snap.GetMoveEffect(e.S.ChosenMoveByBattler[b]) != constants.EffectFocusPunch &&
				(e.S.ProtectStructs[b].UsedCustapBerry || e.S.ProtectStructs[b].QuickDraw) &&
				e.S.BattleMons[b].Status1&constants.Status1Sleep == 0 &&
				!e.S.BattleMons[b].Volatiles.TruantCounter &&
				!e.S.ProtectStructs[b].NoValidMoves {
				if e.S.ProtectStructs[b].UsedCustapBerry {
					e.S.LastUsedItem = e.S.BattleMons[b].Item
					e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffItem, ItemID: e.S.LastUsedItem}
					if e.GetBattlerHoldEffect(b) == constants.HoldEffectCustapBerry {
						e.BattleScriptExecute(state.ScriptCustapBerryActivation)
					} else {
						e.S.RecordItemEffectBattle(b, e.GetBattlerHoldEffect(b))
						e.BattleScriptExecute(state.ScriptQuickClawActivation)
					}
				} else if e.S.ProtectStructs[b].QuickDraw {
					e.S.BattlerAbility = b
					e.S.LastUsedAbility = e.S.BattleMons[b].Ability
					e.S.TextBuffs[0] = state.TextBuffValue{Kind: state.TextBuffAbility, AbilityID: e.S.LastUsedAbility}
					e.S.RecordAbilityBattle(b, e.S.LastUsedAbility)
					e.BattleScriptExecute(state.ScriptQuickDrawActivation)
				}
				return
			}
		}
	}

	e.TryClearRageAndFuryCutter()

	e.S.CurrentTurnActionNum = 0
	e.S.CurrentActionFuncID = e.S.ActionsByTurnOrder[0]
	e.S.Struct.DynamicMoveType = 0
	e.S.Struct.EffectsBeforeUsingMoveDone = false
	for i := constants.BattlerID(0); i < constants.MaxBattlersCount; i++ {
		e.S.Struct.BattlerState[i].FocusPunchBattlers = false
		e.S.Struct.BattlerState[i].AteBoost = false
		e.S.SpecialStatuses[i].GemBoost = false
	}

	e.S.BattleMainFunc = e.RunTurnActionsFunctions
	e.S.BattleCommunication[3] = 0
	e.S.BattleCommunication[4] = 0
	e.S.ScriptsStack.Size = 0
}

func (e *Engine) tryActivateGimmick(battler constants.BattlerID) bool {
	if e.S.Struct.Gimmick.ToActivate&(1<<uint(battler)) != 0 && !e.S.ProtectStructs[battler].NoValidMoves {
		e.S.BattlerAttacker = battler
		e.S.Scripting.Battler = battler
		e.S.Struct.Gimmick.ToActivate &^= 1 << uint(battler)
		gimmick := e.S.Struct.Gimmick.UsableGimmick[battler]
		if gimmick != state.GimmickNone {
			e.ActivateGimmick(battler, gimmick)
			return true
		}
	}
	return false
}

// TryDoGimmicksBeforeMoves activa los gimmicks preparados en orden de velocidad y reordena en Gen 7+
// (PBH: TryDoGimmicksBeforeMoves en src/battle_main.c:5112-5131).
func (e *Engine) TryDoGimmicksBeforeMoves() bool {
	if e.S.HitMarker&constants.HitMarkerRun == 0 && e.S.Struct.Gimmick.ToActivate != 0 {
		var battlers [constants.MaxBattlersCount]constants.BattlerID
		for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
			battlers[i] = i
		}
		e.SortBattlersBySpeed(battlers[:e.S.BattlersCount], false)
		for i := uint8(0); i < e.S.BattlersCount; i++ {
			if e.tryActivateGimmick(battlers[i]) {
				return true
			}
		}
	}
	if e.S.BattleCfg.MegaEvoTurnOrder >= constants.Gen7 {
		e.TryChangeTurnOrder()
	}
	return false
}

// TryDoMoveEffectsBeforeMoves ejecuta los anuncios de Focus Punch / Beak Blast / Shell Trap por velocidad
// (PBH: TryDoMoveEffectsBeforeMoves en src/battle_main.c:5133-5170).
func (e *Engine) TryDoMoveEffectsBeforeMoves() bool {
	if e.S.HitMarker&constants.HitMarkerRun == 0 {
		var battlers [constants.MaxBattlersCount]constants.BattlerID
		for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
			battlers[i] = i
		}
		e.SortBattlersBySpeed(battlers[:e.S.BattlersCount], false)
		for i := uint8(0); i < e.S.BattlersCount; i++ {
			b := battlers[i]
			if !e.S.Struct.BattlerState[b].FocusPunchBattlers &&
				e.S.BattleMons[b].Status1&constants.Status1Sleep == 0 &&
				!e.S.BattleMons[b].Volatiles.TruantCounter &&
				!e.S.ProtectStructs[b].NoValidMoves {
				e.S.Struct.BattlerState[b].FocusPunchBattlers = true
				e.S.BattlerAttacker = b
				switch e.S.Snap.GetMoveEffect(e.S.ChosenMoveByBattler[b]) {
				case constants.EffectFocusPunch:
					e.BattleScriptExecute(state.ScriptFocusPunchSetUp)
					return true
				case constants.EffectBeakBlast:
					e.BattleScriptExecute(state.ScriptBeakBlastSetUp)
					return true
				case constants.EffectShellTrap:
					e.BattleScriptExecute(state.ScriptShellTrapSetUp)
					return true
				}
			}
		}
	}
	return false
}

// TryChangeTurnOrder recalcula el orden de turno restante tras una Megaevolución (Gen 7+; PBH: TryChangeTurnOrder en src/battle_main.c:5173-5198).
func (e *Engine) TryChangeTurnOrder() {
	var cv state.BattleCalcValues
	for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
		cv.Abilities[i] = e.GetBattlerAbility(i)
		cv.HoldEffects[i] = e.GetBattlerHoldEffect(i)
	}
	for i := e.S.CurrentTurnActionNum; i+1 < e.S.BattlersCount; i++ {
		for j := i + 1; j < e.S.BattlersCount; j++ {
			cv.BattlerAtk = e.S.BattlerByTurnOrder[i]
			cv.BattlerDef = e.S.BattlerByTurnOrder[j]
			if e.S.ActionsByTurnOrder[i] == state.BActionUseMove &&
				e.S.ActionsByTurnOrder[j] == state.BActionUseMove {
				if e.GetWhichBattlerFaster(&cv, false) == -1 {
					e.SwapTurnOrder(i, j)
				}
			}
		}
	}
}

// RunTurnActionsFunctions despacha cada acción del turno hasta que todos los combatientes concluyan
// (PBH: RunTurnActionsFunctions en src/battle_main.c:5304-5332).
func (e *Engine) RunTurnActionsFunctions() {
	if e.S.BattleOutcome != 0 {
		e.S.CurrentActionFuncID = state.BActionFinished
	}

	if e.S.CurrentActionFuncID == state.BActionUseMove && !e.S.Struct.EffectsBeforeUsingMoveDone {
		if !e.IsPursuitTargetSet() {
			if e.TryDoGimmicksBeforeMoves() {
				return
			}
			if e.TryDoMoveEffectsBeforeMoves() {
				return
			}
			e.S.Struct.EffectsBeforeUsingMoveDone = true
		} else {
			if e.tryActivateGimmick(e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]) {
				return
			}
		}
	}

	e.S.Struct.SavedTurnActionNumber = e.S.CurrentTurnActionNum
	e.dispatchTurnAction(e.S.CurrentActionFuncID)

	if e.S.CurrentTurnActionNum >= e.S.BattlersCount {
		e.S.BattleMainFunc = e.endTurnFuncForOutcome(e.S.BattleOutcome & 0x7F)
	}
}

func (e *Engine) dispatchTurnAction(action state.BattleAction) {
	switch action {
	case state.BActionUseMove:
		e.HandleActionUseMove()
	case state.BActionUseItem:
		e.HandleActionUseItem()
	case state.BActionSwitch:
		e.HandleActionSwitch()
	case state.BActionRun:
		e.HandleActionRun()
	case state.BActionSafariWatchCarefully:
		e.HandleActionWatchesCarefully()
	case state.BActionSafariBall:
		e.HandleActionSafariZoneBallThrow()
	case state.BActionSafariPokeblock:
		e.HandleActionThrowPokeblock()
	case state.BActionSafariGoNear:
		e.HandleActionGoNear()
	case state.BActionSafariRun:
		e.HandleActionSafariZoneRun()
	case state.BActionWallyThrow:
		e.HandleActionWallyBallThrow()
	case state.BActionExecScript:
		e.HandleActionRunBattleScript()
	case state.BActionTryFinish:
		e.HandleActionTryFinish()
	case state.BActionFinished:
		e.HandleActionActionFinished()
	case state.BActionNothingFainted:
		e.HandleActionNothingIsFainted()
	case state.BActionThrowBall:
		e.HandleActionThrowBall()
	default:
		e.HandleActionActionFinished()
	}
}

// --- Despachadores HandleAction_* (PBH: src/battle_util.c:372-960) ---

// HandleActionUseMove prepara el movimiento elegido (Struggle, Encore, Z-Move, Max Move, tipo dinámico)
// (PBH: HandleAction_UseMove en src/battle_util.c:372-494).
func (e *Engine) HandleActionUseMove() {
	atk := e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	e.S.BattlerAttacker = atk
	if e.S.AbsentBattlerFlags&(1<<uint(atk)) != 0 ||
		e.S.Struct.BattlerState[atk].CommandingDondozo ||
		!e.S.IsBattlerAlive(atk) {
		e.S.CurrentActionFuncID = state.BActionFinished
		return
	}

	e.S.CurrMovePos = e.S.Struct.ChosenMovePositions[atk]
	e.S.ChosenMovePos = e.S.CurrMovePos

	mon := &e.S.BattleMons[atk]
	switch {
	case e.S.ProtectStructs[atk].NoValidMoves:
		e.S.ProtectStructs[atk].NoValidMoves = false
		e.S.CurrentMove = constants.MoveStruggle
		e.S.ChosenMove = constants.MoveStruggle
		e.S.Struct.MoveTarget[atk] = uint16(e.GetBattleMoveTarget(constants.MoveStruggle, constants.TargetNone))
	case mon.Volatiles.MultipleTurns || mon.Volatiles.RechargeTimer > 0:
		e.S.CurrentMove = e.S.LockedMoves[atk]
		e.S.ChosenMove = e.S.LockedMoves[atk]
	case e.GetActiveGimmick(atk) != state.GimmickZMove &&
		mon.Volatiles.EncoredMove != constants.MoveNone &&
		mon.Volatiles.EncoredMove == mon.Moves[mon.Volatiles.EncoredMovePos]:
		e.S.CurrentMove = mon.Volatiles.EncoredMove
		e.S.ChosenMove = mon.Volatiles.EncoredMove
		e.S.CurrMovePos = mon.Volatiles.EncoredMovePos
		e.S.ChosenMovePos = mon.Volatiles.EncoredMovePos
		if e.S.BattleCfg.EncoreTarget < constants.Gen5 {
			e.S.Struct.MoveTarget[atk] = uint16(e.GetBattleMoveTarget(e.S.CurrentMove, constants.TargetNone))
		}
	case e.GetActiveGimmick(atk) != state.GimmickZMove &&
		mon.Volatiles.EncoredMove != constants.MoveNone &&
		mon.Volatiles.EncoredMove != mon.Moves[mon.Volatiles.EncoredMovePos]:
		e.S.CurrMovePos = mon.Volatiles.EncoredMovePos
		e.S.ChosenMovePos = mon.Volatiles.EncoredMovePos
		e.S.CurrentMove = mon.Moves[e.S.CurrMovePos]
		e.S.ChosenMove = e.S.CurrentMove
		mon.Volatiles.EncoredMove = constants.MoveNone
		mon.Volatiles.EncoredMovePos = 0
		mon.Volatiles.EncoreTimer = 0
		e.S.Struct.MoveTarget[atk] = uint16(e.GetBattleMoveTarget(e.S.CurrentMove, constants.TargetNone))
	case mon.Moves[e.S.CurrMovePos] != e.S.ChosenMoveByBattler[atk]:
		e.S.CurrentMove = mon.Moves[e.S.CurrMovePos]
		e.S.ChosenMove = e.S.CurrentMove
		e.S.Struct.MoveTarget[atk] = uint16(e.GetBattleMoveTarget(e.S.CurrentMove, constants.TargetNone))
	default:
		e.S.CurrentMove = mon.Moves[e.S.CurrMovePos]
		e.S.ChosenMove = e.S.CurrentMove
	}

	if e.S.IsBattlerAlive(atk) {
		if e.S.IsOnPlayerSide(atk) {
			e.S.Results.LastUsedMovePlayer = e.S.CurrentMove
		} else {
			e.S.Results.LastUsedMoveOpponent = e.S.CurrentMove
		}
	}

	e.SetTypeBeforeUsingMove(e.S.ChosenMove, atk)

	if e.GetActiveGimmick(atk) == state.GimmickZMove && !e.IsBattleMoveStatus(e.S.CurrentMove) && !IsZMove(e.S.CurrentMove) {
		e.S.Struct.CategoryOverride = e.S.Snap.GetMoveCategory(e.S.CurrentMove)
		zm := e.GetUsableZMove(atk, e.S.CurrentMove)
		e.S.CurrentMove = zm
		e.S.ChosenMove = zm
	} else if e.GetActiveGimmick(atk) == state.GimmickDynamax {
		e.S.Struct.CategoryOverride = e.S.Snap.GetMoveCategory(e.S.CurrentMove)
		mm := e.GetMaxMove(atk, e.S.CurrentMove)
		e.S.CurrentMove = mm
		e.S.ChosenMove = mm
	}

	e.S.Struct.EventState.AtkCanceler = 0
	e.ClearDamageCalcResults()
	e.S.MultiHitCounter = 0
	e.S.BattleCommunication[constants.MissType] = 0
	e.S.BattlerTarget = constants.BattlerID(e.S.Struct.MoveTarget[atk])
	if !e.S.IsDoubleBattle() && uint8(e.S.BattlerTarget) >= e.S.BattlersCount {
		e.S.BattlerTarget = constants.BattlePartner(e.S.BattlerTarget)
	}

	if e.S.BattleTypeFlags&constants.BattleTypePalace != 0 && e.S.ProtectStructs[atk].PalaceUnableToUseMove {
		if !e.S.IsBattlerAlive(atk) {
			e.S.CurrentActionFuncID = state.BActionFinished
			return
		}
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgIncapableOfPower)
		if e.S.PalaceSelScripts[atk] != state.ScriptNone {
			e.S.ScriptCursor = state.ScriptCursor{Script: e.S.PalaceSelScripts[atk], PC: 0}
			e.S.PalaceSelScripts[atk] = state.ScriptNone
		} else {
			e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptMoveUsedLoafingAround, PC: 0}
		}
	} else {
		e.S.ScriptCursor = state.ScriptCursor{Script: e.GetMoveBattleScript(e.S.CurrentMove), PC: 0}
	}

	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		e.S.Struct.BattlerState[b].WasAboveHalfHP = e.S.BattleMons[b].HP > e.S.BattleMons[b].MaxHP/2
		e.S.BattleMons[b].Volatiles.ActivateDancer = false
	}

	e.S.CurrentActionFuncID = state.BActionExecScript
}

// HandleActionSwitch prepara la retirada del Pokémon y su cambio de forma al salir (PBH: HandleAction_Switch en src/battle_util.c:496-524).
func (e *Engine) HandleActionSwitch() {
	atk := e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	e.S.BattlerAttacker = atk
	partner := constants.BattlePartner(atk)
	if e.S.AbsentBattlerFlags&(1<<uint(partner)) == 0 &&
		e.S.IsBattlerAlive(partner) &&
		e.S.BattlerPartyIndexes[partner] == uint16(e.S.Struct.MonToSwitchIntoID[atk]) {
		e.S.CurrentActionFuncID = state.BActionFinished
		return
	}

	e.S.TextBuffs[0] = state.TextBuffValue{
		Kind:      state.TextBuffMonNick,
		BattlerID: atk,
		PartyIdx:  e.S.Struct.BattlerPartyIndexes[atk],
	}
	e.S.Scripting.Battler = atk
	e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptActionSwitch, PC: 0}
	e.S.CurrentActionFuncID = state.BActionExecScript

	if e.S.Results.PlayerSwitchesCounter < 255 {
		e.S.Results.PlayerSwitchesCounter++
	}
	e.TryBattleFormChange(atk, constants.FormChangeBattleSwitchOut, e.GetBattlerAbility(atk))
}

// HandleActionUseItem prepara el uso de un objeto desde la mochila (PBH: HandleAction_UseItem en src/battle_util.c:526-541).
func (e *Engine) HandleActionUseItem() {
	atk := e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	e.S.BattlerAttacker = atk
	e.ClearVariousBattlerFlags(atk)
	e.S.LastUsedItem = e.S.Struct.ChosenItem[atk]
	usageScript := state.ScriptBattleUseItem
	if e.S.Snap != nil {
		if usage := e.S.Snap.Items[e.S.LastUsedItem].BattleUsage; usage > 0 {
			if id := GetItemUsageScriptID(uint8(usage) - 1); id != state.ScriptNone {
				usageScript = id
			}
		}
	}
	e.S.ScriptCursor = state.ScriptCursor{Script: usageScript, PC: 0}
	e.S.CurrentActionFuncID = state.BActionExecScript
}

// HandleActionRun gestiona el intento de huida en combates locales o link (PBH: HandleAction_Run en src/battle_util.c:641-693).
func (e *Engine) HandleActionRun() {
	atk := e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	e.S.BattlerAttacker = atk
	if e.S.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeRecordedLink) != 0 {
		e.S.CurrentTurnActionNum = e.S.BattlersCount
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if e.S.ChosenActionByBattler[b] == state.BActionRun {
				if e.S.IsOnPlayerSide(b) {
					e.S.BattleOutcome |= constants.BOutcomeLost
				} else {
					e.S.BattleOutcome |= constants.BOutcomeWon
				}
			}
		}
		e.S.BattleOutcome |= constants.BOutcomeLinkBattleRan
		return
	}

	if e.S.IsOnPlayerSide(atk) {
		if !e.TryRunFromBattle(atk) {
			e.ClearVariousBattlerFlags(atk)
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCantEscape2)
			e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptPrintFailedToRunString, PC: 0}
			e.S.CurrentActionFuncID = state.BActionExecScript
		}
	} else {
		if e.GetBattlerHoldEffect(atk) != constants.HoldEffectCanAlwaysRun &&
			e.GetBattlerAbility(atk) != constants.AbilityRunAway &&
			!e.CanBattlerEscape(atk) {
			e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgAttackerCantEscape)
			e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptPrintFailedToRunString, PC: 0}
			e.S.CurrentActionFuncID = state.BActionExecScript
		} else {
			e.S.CurrentTurnActionNum = e.S.BattlersCount
			e.S.BattleOutcome = constants.BOutcomeMonFled
		}
	}
}

// HandleActionWatchesCarefully ejecuta la acción de observación en Zona Safari (PBH: HandleAction_WatchesCarefully en src/battle_util.c:699-742).
func (e *Engine) HandleActionWatchesCarefully() {
	e.S.BattlerAttacker = e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgMonWatching)
	e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptSafariWatchesCarefully, PC: 0}
	e.S.CurrentActionFuncID = state.BActionExecScript
}

// HandleActionSafariZoneBallThrow lanza una Safari Ball (PBH: HandleAction_SafariZoneBallThrow en src/battle_util.c:744-753).
func (e *Engine) HandleActionSafariZoneBallThrow() {
	e.S.BattlerAttacker = e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	e.S.LastUsedItem = constants.ItemSafariBall
	e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptSafariBallThrow, PC: 0}
	e.S.CurrentActionFuncID = state.BActionExecScript
}

// HandleActionThrowBall lanza una Poké Ball consumiéndola de la mochila si no es objeto clave
// (PBH: HandleAction_ThrowBall en src/battle_util.c:755-765).
func (e *Engine) HandleActionThrowBall() {
	atk := e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	e.S.BattlerAttacker = atk
	e.S.LastUsedItem = e.S.Struct.ChosenItem[atk]
	if e.S.PlayerBag != nil && e.S.Snap != nil && e.S.Snap.Items[e.S.LastUsedItem].Importance == 0 {
		e.S.PlayerBag.RemoveItem(e.S.LastUsedItem, 1, e.S.BagCtx)
	}
	e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptBallThrow, PC: 0}
	e.S.CurrentActionFuncID = state.BActionExecScript
}

var safariPkblToEscapeFactor = [4][3]uint8{
	{0, 0, 0},
	{3, 5, 0},
	{2, 3, 0},
	{1, 2, 0},
}

var safariGoNearToCatchFactor = [4]uint8{4, 3, 2, 1}
var safariGoNearToEscapeFactor = [4]uint8{4, 3, 2, 1}

// HandleActionThrowPokeblock lanza un Pokécubo en Zona Safari (PBH: HandleAction_ThrowPokeblock en src/battle_util.c:767-815).
func (e *Engine) HandleActionThrowPokeblock() {
	e.S.BattlerAttacker = e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	if e.S.Results.PokeblockThrows < 255 {
		e.S.Results.PokeblockThrows++
	}
	if e.S.Struct.SafariPkblThrowCounter < 3 {
		e.S.Struct.SafariPkblThrowCounter++
	}
	flavorIdx := e.S.BattleCommunication[constants.MultistringChooser]
	if flavorIdx > 2 {
		flavorIdx = 0
	}
	delta := safariPkblToEscapeFactor[e.S.Struct.SafariPkblThrowCounter][flavorIdx]
	if e.S.Struct.SafariEscapeFactor > 1 {
		if e.S.Struct.SafariEscapeFactor <= delta {
			e.S.Struct.SafariEscapeFactor = 1
		} else {
			e.S.Struct.SafariEscapeFactor -= delta
		}
	}
	e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptSafariThrowPokeblock, PC: 0}
	e.S.CurrentActionFuncID = state.BActionExecScript
}

// HandleActionGoNear acerca al jugador en Zona Safari ajustando captura y huida (PBH: HandleAction_GoNear en src/battle_util.c:817-863).
func (e *Engine) HandleActionGoNear() {
	e.S.BattlerAttacker = e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	idx := e.S.Struct.SafariGoNearCounter
	if idx > 3 {
		idx = 3
	}
	e.S.Struct.SafariCatchFactor += safariGoNearToCatchFactor[idx]
	if e.S.Struct.SafariCatchFactor > 20 {
		e.S.Struct.SafariCatchFactor = 20
	}
	e.S.Struct.SafariEscapeFactor += safariGoNearToEscapeFactor[idx]
	if e.S.Struct.SafariEscapeFactor > 20 {
		e.S.Struct.SafariEscapeFactor = 20
	}
	if e.S.Struct.SafariGoNearCounter < 3 {
		e.S.Struct.SafariGoNearCounter++
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCreptCloser)
	} else {
		e.S.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgCantGetCloser)
	}
	e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptSafariGoNear, PC: 0}
	e.S.CurrentActionFuncID = state.BActionExecScript
}

// HandleActionSafariZoneRun huye inmediatamente de la Zona Safari (PBH: HandleAction_SafariZoneRun en src/battle_util.c:867-873).
func (e *Engine) HandleActionSafariZoneRun() {
	e.S.BattlerAttacker = e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	e.S.CurrentTurnActionNum = e.S.BattlersCount
	e.S.BattleOutcome = constants.BOutcomeRan
}

// HandleActionWallyBallThrow ejecuta el lanzamiento de tutorial de Blasco (PBH: HandleAction_WallyBallThrow en src/battle_util.c:875-886).
func (e *Engine) HandleActionWallyBallThrow() {
	atk := e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	e.S.BattlerAttacker = atk
	e.S.TextBuffs[0] = state.TextBuffValue{
		Kind:      state.TextBuffMonNick,
		BattlerID: atk,
		PartyIdx:  uint8(e.S.BattlerPartyIndexes[atk]),
	}
	e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptBallThrowByWally, PC: 0}
	e.S.CurrentActionFuncID = state.BActionExecScript
	e.S.ActionsByTurnOrder[1] = state.BActionFinished
}

// HandleActionRunBattleScript avanza un paso del script de batalla activo (PBH: HandleAction_RunBattleScript en src/battle_util.c:5573).
func (e *Engine) HandleActionRunBattleScript() {
	if e.S.PendingInput != nil || e.S.ControllerExecFlags != 0 {
		return
	}
	if e.ScriptStepHook != nil {
		e.ScriptStepHook(e)
		return
	}
	e.StepScriptInstruction()
}

// HandleFaintedMonActions procesa entrega de EXP y sustituciones/comprobación de derrota de combatientes debilitados
// (PBH: HandleFaintedMonActions en src/battle_util.c:1828-1918).
func (e *Engine) HandleFaintedMonActions() bool {
	if e.S.BattleTypeFlags&constants.BattleTypeSafari != 0 {
		return false
	}

	for {
		switch e.S.Struct.EventState.FaintedAction {
		case constants.FaintedActionsNoMonsToSwitch:
			e.S.Struct.EventState.FaintedActionBattler = 0
			e.S.Struct.EventState.FaintedAction++
			for i := constants.BattlerID(0); uint8(i) < e.S.BattlersCount; i++ {
				if e.S.AbsentBattlerFlags&(1<<uint(i)) != 0 && !e.HasNoMonsToSwitch(i, constants.PartySize, constants.PartySize) {
					e.S.AbsentBattlerFlags &^= 1 << uint(i)
				}
			}
			fallthrough

		case constants.FaintedActionsGiveExp:
			for {
				b := e.S.Struct.EventState.FaintedActionBattler
				e.S.BattlerFainted = b
				e.S.BattlerTarget = b
				if e.S.BattleMons[b].HP == 0 &&
					(e.S.Struct.GivenExpMons&(1<<e.S.BattlerPartyIndexes[b])) == 0 &&
					(e.S.AbsentBattlerFlags&(1<<uint(b))) == 0 {
					e.BattleScriptExecute(state.Script_BattleScript_GiveExp)
					e.S.Struct.EventState.FaintedAction = constants.FaintedActionsSetAbsentFlags
					return true
				}
				e.S.Struct.EventState.FaintedActionBattler++
				if uint8(e.S.Struct.EventState.FaintedActionBattler) == e.S.BattlersCount {
					break
				}
			}
			e.S.Struct.EventState.FaintedAction = constants.FaintedActionsWaitState

		case constants.FaintedActionsSetAbsentFlags:
			e.S.OpponentSwitchInResetSentPokesToOpponentValue(e.S.BattlerFainted)
			e.S.Struct.EventState.FaintedActionBattler++
			if uint8(e.S.Struct.EventState.FaintedActionBattler) == e.S.BattlersCount {
				e.S.Struct.EventState.FaintedAction = constants.FaintedActionsWaitState
			} else {
				e.S.Struct.EventState.FaintedAction = constants.FaintedActionsGiveExp
			}
			if e.S.BattleCfg.FaintSwitchIn >= constants.Gen4 &&
				e.S.BattleOutcome == 0 &&
				!e.NoAliveMonsForEitherParty() &&
				e.S.CurrentTurnActionNum != e.S.BattlersCount {
				e.S.AbsentBattlerFlags |= 1 << uint(e.S.BattlerFainted)
				if e.S.Struct.EventState.FaintedAction != constants.FaintedActionsGiveExp {
					return false
				}
			}

		case constants.FaintedActionsWaitState:
			if e.S.BattleCfg.FaintSwitchIn >= constants.Gen4 &&
				e.S.BattleOutcome == 0 &&
				!e.NoAliveMonsForEitherParty() &&
				e.S.CurrentTurnActionNum != e.S.BattlersCount {
				return false
			}
			e.S.Struct.EventState.FaintedActionBattler = 0
			e.S.Struct.EventState.FaintedAction++
			fallthrough

		case constants.FaintedActionsHandleFaintedMon:
			for {
				b := e.S.Struct.EventState.FaintedActionBattler
				e.S.BattlerFainted = b
				e.S.BattlerTarget = b
				if e.S.BattleMons[b].HP == 0 && (e.S.AbsentBattlerFlags&(1<<uint(b))) == 0 {
					e.BattleScriptExecute(state.Script_BattleScript_HandleFaintedMon)
					e.S.Struct.EventState.FaintedAction = constants.FaintedActionsHandleNextBattler
					return true
				}
				e.S.Struct.EventState.FaintedActionBattler++
				if uint8(e.S.Struct.EventState.FaintedActionBattler) == e.S.BattlersCount {
					break
				}
			}
			e.S.Struct.EventState.FaintedAction = constants.FaintedActionsMaxCase

		case constants.FaintedActionsHandleNextBattler:
			e.S.Struct.EventState.FaintedActionBattler++
			if uint8(e.S.Struct.EventState.FaintedActionBattler) == e.S.BattlersCount {
				e.S.Struct.EventState.FaintedAction = constants.FaintedActionsMaxCase
			} else {
				e.S.Struct.EventState.FaintedAction = constants.FaintedActionsHandleFaintedMon
			}

		case constants.FaintedActionsMaxCase:
			return false
		}
		if e.S.Struct.EventState.FaintedAction == constants.FaintedActionsMaxCase {
			return false
		}
	}
}

// HasNoMonsToSwitch comprueba si un combatiente en dobles carece de Pokémon elegibles para entrar al campo
// (PBH: HasNoMonsToSwitch en src/battle_util.c:1928-2065).
func (e *Engine) HasNoMonsToSwitch(battler constants.BattlerID, partyID1, partyID2 uint8) bool {
	if !e.S.IsDoubleBattle() {
		return false
	}
	party := e.S.GetBattlerParty(battler)
	if party == nil {
		return true
	}

	first, last := e.S.GetSidePartyIndexes(battler)
	var b1, b2 constants.BattlerID
	if e.S.IsOnPlayerSide(battler) {
		b1 = e.S.GetBattlerAtPosition(constants.BPositionPlayerLeft)
		b2 = e.S.GetBattlerAtPosition(constants.BPositionPlayerRight)
	} else {
		b1 = e.S.GetBattlerAtPosition(constants.BPositionOpponentLeft)
		b2 = e.S.GetBattlerAtPosition(constants.BPositionOpponentRight)
	}

	if partyID1 == constants.PartySize && uint8(b1) < e.S.BattlersCount {
		partyID1 = uint8(e.S.BattlerPartyIndexes[b1])
	}
	if partyID2 == constants.PartySize && uint8(b2) < e.S.BattlersCount {
		partyID2 = uint8(e.S.BattlerPartyIndexes[b2])
	}

	// Caso borde 2v1 o dobles donde ambos del mismo bando se debilitan el mismo turno y solo queda 1 vivo
	if last-first == constants.PartySize && battler == b2 &&
		e.S.HitMarker&constants.HitMarkerFainted(b1) != 0 &&
		e.S.HitMarker&constants.HitMarkerFainted(b2) != 0 {
		alive := 0
		for i := first; i < last; i++ {
			sp := party[i].Box.EffectiveSpecies()
			if sp != constants.SpeciesNone && sp != constants.SpeciesEgg && !party[i].Box.IsEgg && party[i].HP != 0 {
				alive++
			}
		}
		if alive < 2 {
			return true
		}
	}

	for i := first; i < last && i < constants.PartySize; i++ {
		sp := party[i].Box.EffectiveSpecies()
		if sp == constants.SpeciesNone || sp == constants.SpeciesEgg || party[i].Box.IsEgg || party[i].HP == 0 {
			continue
		}
		if uint8(i) == partyID1 || uint8(i) == partyID2 {
			continue
		}
		if uint8(b1) < e.S.BattlersCount && uint8(i) == e.S.Struct.MonToSwitchIntoID[b1] {
			continue
		}
		if uint8(b2) < e.S.BattlersCount && uint8(i) == e.S.Struct.MonToSwitchIntoID[b2] {
			continue
		}
		return false
	}
	return true
}

// HandleActionTryFinish comprueba debilitamientos pendientes antes de cerrar la acción (PBH: HandleAction_TryFinish en src/battle_util.c:888-895).
func (e *Engine) HandleActionTryFinish() {
	if !e.HandleFaintedMonActions() {
		e.S.Struct.EventState.FaintedAction = 0
		e.S.CurrentActionFuncID = state.BActionFinished
	}
}

// HandleActionNothingIsFainted avanza al siguiente turno de acción cuando el combatiente estaba ausente/debilitado
// (PBH: HandleAction_NothingIsFainted en src/battle_util.c:897-902).
func (e *Engine) HandleActionNothingIsFainted() {
	e.S.CurrentTurnActionNum++
	if e.S.CurrentTurnActionNum < e.S.BattlersCount {
		e.S.CurrentActionFuncID = e.S.ActionsByTurnOrder[e.S.CurrentTurnActionNum]
	}
	e.S.Struct.SynchronizeMoveEffect = constants.MoveEffectNone
}

// HandleActionActionFinished cierra la acción actual, limpia SpecialStatuses y en Gen 8+ recalcula dinámicamente el orden de turno restante
// (PBH: HandleAction_ActionFinished en src/battle_util.c:904-964).
func (e *Engine) HandleActionActionFinished() {
	afterYouActive := false
	if e.S.CurrentTurnActionNum+1 < e.S.BattlersCount {
		nextB := e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum+1]
		afterYouActive = e.S.SpecialStatuses[nextB].AfterYou
	}
	curB := e.S.BattlerByTurnOrder[e.S.CurrentTurnActionNum]
	e.S.Struct.MonToSwitchIntoID[curB] = constants.PartySize
	e.S.CurrentTurnActionNum++
	if e.S.CurrentTurnActionNum < e.S.BattlersCount {
		e.S.CurrentActionFuncID = e.S.ActionsByTurnOrder[e.S.CurrentTurnActionNum]
	}
	e.S.SpecialStatuses = [constants.MaxBattlersCount]state.SpecialStatus{}

	e.S.CurrentMove = constants.MoveNone
	e.ClearDamageCalcResults()
	e.S.Scripting.AnimTurn = 0
	e.S.Scripting.AnimTargetsHit = 0
	e.S.Struct.DynamicMoveType = 0
	e.S.Struct.BouncedMoveIsUsed = false
	e.S.Struct.SnatchedMoveIsUsed = false
	e.S.Scripting.MoveEndState = 0
	e.S.BattleCommunication[3] = 0
	e.S.BattleCommunication[4] = 0
	e.S.ScriptsStack.Size = 0
	e.S.Struct.SynchronizeMoveEffect = constants.MoveEffectNone

	if e.S.BattleCfg.RecalcTurnAfterActions >= constants.Gen8 && !afterYouActive && !e.S.Struct.PledgeMove && !e.IsPursuitTargetSet() {
		var cv state.BattleCalcValues
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			cv.Abilities[b] = e.GetBattlerAbility(b)
			cv.HoldEffects[b] = e.GetBattlerHoldEffect(b)
		}
		for i := e.S.CurrentTurnActionNum; i+1 < e.S.BattlersCount; i++ {
			for j := i + 1; j < e.S.BattlersCount; j++ {
				cv.BattlerAtk = e.S.BattlerByTurnOrder[i]
				cv.BattlerDef = e.S.BattlerByTurnOrder[j]
				if e.S.ProtectStructs[cv.BattlerAtk].Quash || e.S.ProtectStructs[cv.BattlerDef].Quash ||
					e.S.ProtectStructs[cv.BattlerAtk].ShellTrap || e.S.ProtectStructs[cv.BattlerDef].ShellTrap {
					continue
				}
				if e.S.ActionsByTurnOrder[i] == state.BActionUseMove && e.S.ActionsByTurnOrder[j] == state.BActionUseMove {
					if e.GetWhichBattlerFaster(&cv, false) == -1 {
						e.SwapTurnOrder(i, j)
					}
				} else if e.S.ActionsByTurnOrder[i] == state.BActionSwitch && e.S.ActionsByTurnOrder[j] == state.BActionSwitch {
					if e.GetWhichBattlerFaster(&cv, true) == -1 {
						e.SwapTurnOrder(i, j)
					}
				}
			}
		}
	}
}

// --- Fin de turno y cierre de combate (PBH: sEndTurnFuncsTable en src/battle_main.c:435-448, 3886-3975, 5334-5525) ---

func (e *Engine) endTurnFuncForOutcome(outcome constants.BattleOutcome) func() {
	switch outcome {
	case 0:
		return e.HandleEndTurnContinueBattle
	case constants.BOutcomeWon:
		return e.HandleEndTurnBattleWon
	case constants.BOutcomeLost, constants.BOutcomeDrew:
		return e.HandleEndTurnBattleLost
	case constants.BOutcomeRan:
		return e.HandleEndTurnRanFromBattle
	case constants.BOutcomeMonFled:
		return e.HandleEndTurnMonFled
	default:
		return e.HandleEndTurnFinishBattle
	}
}

// HandleEndTurnContinueBattle prepara la transición a BattleTurnPassed al final de las acciones del turno
// (PBH: HandleEndTurn_ContinueBattle en src/battle_main.c:3886-3903).
func (e *Engine) HandleEndTurnContinueBattle() {
	if e.S.ControllerExecFlags != 0 || e.S.PendingInput != nil {
		return
	}
	e.S.BattleMainFunc = e.BattleTurnPassed
	e.S.BattleCommunication = [constants.BattleCommunicationEntriesCount]uint8{}
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		e.S.BattleMons[b].Volatiles.Flinched = false
		if e.S.BattleMons[b].Status1&constants.Status1Sleep != 0 && e.S.BattleMons[b].Volatiles.MultipleTurns {
			e.S.BattleMons[b].Volatiles.MultipleTurns = false
		}
	}
	e.S.Struct.EventState.EndTurnBlock = 0
	e.S.Struct.EventState.EndTurnBattler = 0
	e.S.Struct.EventState.EndTurn = 0
}

// BattleTurnPassed ejecuta efectos de fin de turno, reinicia contadores por turno y regresa a selección de acciones
// (PBH: BattleTurnPassed en src/battle_main.c:3905-3975).
func (e *Engine) BattleTurnPassed() {
	e.S.Struct.SpeedTieBreaks = uint8(e.S.RNG.RandomUniform(rng.RNGSpeedTie, 0, uint32(Factorial(int32(constants.MaxBattlersCount))-1)))
	e.TurnValuesCleanUp(true)

	if e.S.BattleOutcome == 0 {
		if e.EndTurnHook != nil {
			if e.EndTurnHook(e) {
				return
			}
		} else if e.DoEndTurnEffects() {
			return
		}
	}
	if e.HandleFaintedMonActions() {
		return
	}

	e.S.Struct.EventState.FaintedAction = 0
	e.TurnValuesCleanUp(false)
	e.S.HitMarker &^= constants.HitMarkerPlayerFainted
	e.S.Scripting.AnimTurn = 0
	e.S.Scripting.AnimTargetsHit = 0
	e.S.Scripting.MoveEndState = 0
	for i := 0; i < 5; i++ {
		e.S.BattleCommunication[i] = 0
	}

	if e.S.BattleOutcome != 0 {
		e.S.CurrentActionFuncID = state.BActionFinished
		e.S.BattleMainFunc = e.RunTurnActionsFunctions
		return
	}

	if e.S.Results.BattleTurnCounter < 0xFF {
		e.S.Results.BattleTurnCounter++
		e.S.Struct.EventState.ArenaTurn++
	}

	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		e.S.ChosenActionByBattler[b] = state.BActionNone
		e.S.ChosenMoveByBattler[b] = constants.MoveNone
		e.S.Struct.MonToSwitchIntoID[b] = constants.PartySize
		e.S.BattleMons[b].Volatiles.Electrified = false
		e.S.BattleMons[b].Volatiles.Flinched = false
		e.S.BattleMons[b].Volatiles.Powder = false
		if e.S.Struct.BattlerState[b].StompingTantrumTimer > 0 {
			e.S.Struct.BattlerState[b].StompingTantrumTimer--
		}
	}
	for side := 0; side < int(constants.NumBattleSides); side++ {
		if e.S.SideTimers[side].RetaliateTimer > 0 {
			e.S.SideTimers[side].RetaliateTimer--
		}
	}
	e.S.FieldStatuses &^= constants.StatusFieldIonDeluge

	e.AssignUsableGimmicks()
	if e.S.AI != nil {
		e.S.AI.SetLogicDataForTurn(e.S)
	}
	e.S.BattleMainFunc = e.HandleTurnActionSelectionState

	if e.S.BattleTypeFlags&constants.BattleTypePalace != 0 {
		e.BattleScriptExecute(state.ScriptPalacePrintFlavorText)
	} else if e.S.BattleTypeFlags&constants.BattleTypeArena != 0 && e.S.Struct.EventState.ArenaTurn == 0 {
		e.BattleScriptExecute(state.ScriptArenaTurnBeginning)
	}
}

// HandleEndTurnBattleWon selecciona el script de victoria y transiciona a HandleEndTurnFinishBattle (PBH: HandleEndTurn_BattleWon).
func (e *Engine) HandleEndTurnBattleWon() {
	e.S.CurrentActionFuncID = 0
	switch {
	case e.S.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeRecordedLink) != 0:
		e.S.BattlerAttacker = e.S.GetBattlerAtPosition(constants.BPositionPlayerLeft)
		e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptLinkBattleWonOrLost, PC: 0}
		e.S.BattleOutcome &^= constants.BOutcomeLinkBattleRan
	case e.S.BattleTypeFlags&constants.BattleTypeTrainer != 0 &&
		e.S.BattleTypeFlags&(constants.BattleTypeFrontier|constants.BattleTypeTrainerHill|constants.BattleTypeEReaderTrainer) != 0:
		e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptFrontierTrainerBattleWon, PC: 0}
	case e.S.BattleTypeFlags&constants.BattleTypeTrainer != 0:
		e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptLocalTrainerBattleWon, PC: 0}
	default:
		e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptPayDayMoneyAndPickUpItems, PC: 0}
	}
	e.S.BattleMainFunc = e.HandleEndTurnFinishBattle
}

// HandleEndTurnBattleLost selecciona el script de derrota/empate y transiciona a HandleEndTurnFinishBattle (PBH: HandleEndTurn_BattleLost).
func (e *Engine) HandleEndTurnBattleLost() {
	e.S.CurrentActionFuncID = 0
	if e.S.BattleTypeFlags&(constants.BattleTypeLink|constants.BattleTypeRecordedLink) != 0 {
		if e.S.BattleTypeFlags&constants.BattleTypeFrontier != 0 {
			if e.S.BattleOutcome&constants.BOutcomeLinkBattleRan != 0 {
				e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptPrintPlayerForfeitedLinkBattle, PC: 0}
			} else {
				e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptFrontierLinkBattleLost, PC: 0}
			}
		} else {
			e.S.BattlerAttacker = e.S.GetBattlerAtPosition(constants.BPositionPlayerLeft)
			e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptLinkBattleWonOrLost, PC: 0}
		}
		e.S.BattleOutcome &^= constants.BOutcomeLinkBattleRan
	} else {
		e.S.BattleCommunication[constants.MultistringChooser] = 0
		e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptLocalBattleLost, PC: 0}
	}
	e.S.BattleMainFunc = e.HandleEndTurnFinishBattle
}

// HandleEndTurnRanFromBattle selecciona el script de huida/rendición y transiciona a HandleEndTurnFinishBattle (PBH: HandleEndTurn_RanFromBattle).
func (e *Engine) HandleEndTurnRanFromBattle() {
	e.S.CurrentActionFuncID = 0
	switch {
	case e.S.BattleTypeFlags&constants.BattleTypeFrontier != 0 && e.S.BattleTypeFlags&constants.BattleTypeTrainer != 0:
		e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptPrintPlayerForfeited, PC: 0}
		e.S.BattleOutcome = constants.BOutcomeForfeited
	case e.S.BattleTypeFlags&constants.BattleTypeTrainerHill != 0:
		e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptPrintPlayerForfeited, PC: 0}
		e.S.BattleOutcome = constants.BOutcomeForfeited
	case e.CanPlayerForfeitNormalTrainerBattle():
		e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptForfeitBattleGaveMoney, PC: 0}
		e.S.BattleOutcome = constants.BOutcomeForfeited
	default:
		switch e.S.ProtectStructs[e.S.BattlerAttacker].FleeType {
		case constants.FleeItem:
			e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptSmokeBallEscape, PC: 0}
		case constants.FleeAbility:
			e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptRanAwayUsingMonAbility, PC: 0}
		default:
			e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptGotAwaySafely, PC: 0}
		}
	}
	e.S.BattleMainFunc = e.HandleEndTurnFinishBattle
}

// HandleEndTurnMonFled selecciona el script de huida de Pokémon salvaje (PBH: HandleEndTurn_MonFled).
func (e *Engine) HandleEndTurnMonFled() {
	e.S.CurrentActionFuncID = 0
	e.S.TextBuffs[0] = state.TextBuffValue{
		Kind:      state.TextBuffMonNick,
		BattlerID: e.S.BattlerAttacker,
		PartyIdx:  uint8(e.S.BattlerPartyIndexes[e.S.BattlerAttacker]),
	}
	e.S.ScriptCursor = state.ScriptCursor{Script: state.ScriptWildMonFled, PC: 0}
	e.S.BattleMainFunc = e.HandleEndTurnFinishBattle
}

// HandleEndTurnFinishBattle concluye el combate, revierte formas temporales del equipo del jugador,
// notifica OnEndBattle a los actores y emite EventBattleEnd (PBH: HandleEndTurn_FinishBattle).
func (e *Engine) HandleEndTurnFinishBattle() {
	if e.S.PlayerParty != nil {
		for i := uint8(0); i < constants.PartySize; i++ {
			e.TryRevertPartyMonFormChange(i)
		}
	}
	for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
		if e.S.Actors[b] != nil {
			e.S.Actors[b].OnEndBattle(e.S, b, e.S.BattleOutcome)
		}
	}
	if e.S.World != nil && (e.S.BattleTypeFlags&constants.BattleTypeLink) != 0 && e.S.BattleOutcome == constants.BOutcomeWon {
		e.S.World.TryPutLinkBattleTvShowOnAir()
	}
	e.S.EmitEvent(state.BattleEvent{
		Kind:  state.EventBattleEnd,
		Value: int32(e.S.BattleOutcome),
	})
	e.S.BattleMainFunc = nil
}
