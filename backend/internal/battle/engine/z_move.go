// PBH Ref: include/battle_z_move.h, src/battle_z_move.c
// Nota de portado: los helpers de interfaz de selección Z GBA (MoveSelectionDisplayZMove, TryChangeZTrigger, etc.) pertenecen al cliente.
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
)

// SignatureZMoveEntry define un Movimiento Z exclusivo por especie, Cristal Z y movimiento base
// (PBH: struct SignatureZMove en include/battle_z_move.h).
type SignatureZMoveEntry struct {
	Species constants.SpeciesID
	Item    constants.Item
	Move    constants.Move
	ZMove   constants.Move
}

var signatureZMovesTable = [...]SignatureZMoveEntry{
	{constants.SpeciesPikachuCosplay, constants.ItemPikaniumZ, constants.MoveVoltTackle, constants.MoveCatastropika},
	{constants.SpeciesPikachuRockStar, constants.ItemPikaniumZ, constants.MoveVoltTackle, constants.MoveCatastropika},
	{constants.SpeciesPikachuBelle, constants.ItemPikaniumZ, constants.MoveVoltTackle, constants.MoveCatastropika},
	{constants.SpeciesPikachuPopStar, constants.ItemPikaniumZ, constants.MoveVoltTackle, constants.MoveCatastropika},
	{constants.SpeciesPikachuPhD, constants.ItemPikaniumZ, constants.MoveVoltTackle, constants.MoveCatastropika},
	{constants.SpeciesPikachuLibre, constants.ItemPikaniumZ, constants.MoveVoltTackle, constants.MoveCatastropika},

	{constants.SpeciesRaichuAlola, constants.ItemAloraichiumZ, constants.MoveThunderbolt, constants.MoveStokedSparksurfer},
	{constants.SpeciesDecidueye, constants.ItemDecidiumZ, constants.MoveSpiritShackle, constants.MoveSinisterArrowRaid},
	{constants.SpeciesIncineroar, constants.ItemInciniumZ, constants.MoveDarkestLariat, constants.MoveMaliciousMoonsault},
	{constants.SpeciesKommoO, constants.ItemKommoniumZ, constants.MoveClangingScales, constants.MoveClangorousSoulblaze},
	{constants.SpeciesLunala, constants.ItemLunaliumZ, constants.MoveMoongeistBeam, constants.MoveMenacingMoonrazeMaelstrom},
	{constants.SpeciesNecrozmaDawnWings, constants.ItemLunaliumZ, constants.MoveMoongeistBeam, constants.MoveMenacingMoonrazeMaelstrom},
	{constants.SpeciesLycanrocMidday, constants.ItemLycaniumZ, constants.MoveStoneEdge, constants.MoveSplinteredStormshards},
	{constants.SpeciesLycanrocMidnight, constants.ItemLycaniumZ, constants.MoveStoneEdge, constants.MoveSplinteredStormshards},
	{constants.SpeciesLycanrocDusk, constants.ItemLycaniumZ, constants.MoveStoneEdge, constants.MoveSplinteredStormshards},
	{constants.SpeciesMarshadow, constants.ItemMarshadiumZ, constants.MoveSpectralThief, constants.MoveSoulStealing7StarStrike},
	{constants.SpeciesMimikyuDisguised, constants.ItemMimikiumZ, constants.MovePlayRough, constants.MoveLetsSnuggleForever},
	{constants.SpeciesMimikyuBusted, constants.ItemMimikiumZ, constants.MovePlayRough, constants.MoveLetsSnuggleForever},
	{constants.SpeciesMimikyuTotemDisguised, constants.ItemMimikiumZ, constants.MovePlayRough, constants.MoveLetsSnuggleForever},
	{constants.SpeciesMimikyuBustedTotem, constants.ItemMimikiumZ, constants.MovePlayRough, constants.MoveLetsSnuggleForever},
	{constants.SpeciesPikachuOriginal, constants.ItemPikashuniumZ, constants.MoveThunderbolt, constants.Move10000000VoltThunderbolt},
	{constants.SpeciesPikachuHoenn, constants.ItemPikashuniumZ, constants.MoveThunderbolt, constants.Move10000000VoltThunderbolt},
	{constants.SpeciesPikachuSinnoh, constants.ItemPikashuniumZ, constants.MoveThunderbolt, constants.Move10000000VoltThunderbolt},
	{constants.SpeciesPikachuUnova, constants.ItemPikashuniumZ, constants.MoveThunderbolt, constants.Move10000000VoltThunderbolt},
	{constants.SpeciesPikachuKalos, constants.ItemPikashuniumZ, constants.MoveThunderbolt, constants.Move10000000VoltThunderbolt},
	{constants.SpeciesPikachuAlola, constants.ItemPikashuniumZ, constants.MoveThunderbolt, constants.Move10000000VoltThunderbolt},
	{constants.SpeciesPikachuPartner, constants.ItemPikashuniumZ, constants.MoveThunderbolt, constants.Move10000000VoltThunderbolt},
	{constants.SpeciesPikachuWorld, constants.ItemPikashuniumZ, constants.MoveThunderbolt, constants.Move10000000VoltThunderbolt},
	{constants.SpeciesPrimarina, constants.ItemPrimariumZ, constants.MoveSparklingAria, constants.MoveOceanicOperetta},
	{constants.SpeciesSolgaleo, constants.ItemSolganiumZ, constants.MoveSunsteelStrike, constants.MoveSearingSunrazeSmash},
	{constants.SpeciesNecrozmaDuskMane, constants.ItemSolganiumZ, constants.MoveSunsteelStrike, constants.MoveSearingSunrazeSmash},
	{constants.SpeciesTapuKoko, constants.ItemTapuniumZ, constants.MoveNaturesMadness, constants.MoveGuardianOfAlola},
	{constants.SpeciesTapuBulu, constants.ItemTapuniumZ, constants.MoveNaturesMadness, constants.MoveGuardianOfAlola},
	{constants.SpeciesTapuLele, constants.ItemTapuniumZ, constants.MoveNaturesMadness, constants.MoveGuardianOfAlola},
	{constants.SpeciesTapuFini, constants.ItemTapuniumZ, constants.MoveNaturesMadness, constants.MoveGuardianOfAlola},
	{constants.SpeciesNecrozmaUltra, constants.ItemUltranecroziumZ, constants.MovePhotonGeyser, constants.MoveLightThatBurnsTheSky},
	{constants.SpeciesMew, constants.ItemMewniumZ, constants.MovePsychic, constants.MoveGenesisSupernova},
	{constants.SpeciesPikachu, constants.ItemPikaniumZ, constants.MoveVoltTackle, constants.MoveCatastropika},
	{constants.SpeciesEevee, constants.ItemEeviumZ, constants.MoveLastResort, constants.MoveExtremeEvoboost},
	{constants.SpeciesSnorlax, constants.ItemSnorliumZ, constants.MoveGigaImpact, constants.MovePulverizingPancake},
}

// SignatureZMoves devuelve una copia de solo lectura de sSignatureZMoves (40 entradas).
func SignatureZMoves() []SignatureZMoveEntry {
	out := make([]SignatureZMoveEntry, len(signatureZMovesTable))
	copy(out, signatureZMovesTable[:])
	return out
}

// IsZMove devuelve true si move está en [FirstZMove..LastZMove] (PBH: IsZMove).
func IsZMove(move constants.Move) bool {
	return move >= constants.FirstZMove && move <= constants.LastZMove
}

// CanUseZMove comprueba si battler puede activar un Movimiento Z (PBH: CanUseZMove en src/battle_z_move.c:116-143).
func (e *Engine) CanUseZMove(battler constants.BattlerID) bool {
	s := e.S
	holdEffect := e.GetBattlerHoldEffectIgnoreNegation(battler)
	pos := s.GetBattlerPosition(battler)

	if !e.BypassPlayerBagChecks && (pos == constants.BPositionPlayerLeft ||
		((s.BattleTypeFlags&constants.BattleTypeMulti) == 0 && pos == constants.BPositionPlayerRight)) {
		if s.PlayerBag == nil || !s.PlayerBag.CheckHasItem(constants.ItemZPowerRing, 1, s.BagCtx) {
			return false
		}
	}
	if (s.BattleTypeFlags & (constants.BattleTypeSafari | constants.BattleTypeCatchTutorial)) != 0 {
		return false
	}
	if e.HasTrainerUsedGimmick(battler, state.GimmickZMove) {
		return false
	}
	active := e.GetActiveGimmick(battler)
	if active != state.GimmickNone && active != state.GimmickUltraBurst {
		return false
	}
	return holdEffect == constants.HoldEffectZCrystal
}

// GetUsableZMove devuelve el Movimiento Z utilizable para battler y move, o MoveNone si no aplica
// (PBH: GetUsableZMove en src/battle_z_move.c:145-161).
func (e *Engine) GetUsableZMove(battler constants.BattlerID, move constants.Move) constants.Move {
	s := e.S
	item := s.BattleMons[battler].Item
	holdEffect := e.GetBattlerHoldEffectIgnoreNegation(battler)

	if holdEffect == constants.HoldEffectZCrystal {
		zMove := GetSignatureZMove(move, s.BattleMons[battler].Species, item)
		if zMove != constants.MoveNone {
			return zMove
		}
		if move != constants.MoveNone && s.Snap != nil &&
			uint16(s.Snap.GetMoveType(move)) == bag.GetItemSecondaryID(s.Snap, item) {
			return e.GetTypeBasedZMove(move)
		}
	}
	return constants.MoveNone
}

// ActivateZMove marca GimmickZMove como activo en battler (PBH: ActivateZMove).
func (e *Engine) ActivateZMove(battler constants.BattlerID) {
	e.SetActiveGimmick(battler, state.GimmickZMove)
	e.S.EmitEvent(state.BattleEvent{Kind: state.EventGimmickActivate, Battler: battler, Gimmick: state.GimmickZMove})
}

// IsViableZMove comprueba si move puede ejecutarse como Movimiento Z en battler (incluyendo PP > 0)
// (PBH: IsViableZMove en src/battle_z_move.c:168-206).
func (e *Engine) IsViableZMove(battler constants.BattlerID, move constants.Move) bool {
	s := e.S
	item := s.BattleMons[battler].Item
	holdEffect := e.GetBattlerHoldEffectIgnoreNegation(battler)

	if s.Struct.Gimmick.UsableGimmick[battler] != state.GimmickZMove {
		return false
	}
	for i := 0; i < constants.MaxMonMoves; i++ {
		if s.BattleMons[battler].Moves[i] == move && s.BattleMons[battler].PP[i] == 0 {
			return false
		}
	}

	pos := s.GetBattlerPosition(battler)
	if !e.BypassPlayerBagChecks && (pos == constants.BPositionPlayerLeft ||
		((s.BattleTypeFlags&constants.BattleTypeMulti) == 0 && pos == constants.BPositionPlayerRight)) {
		if s.PlayerBag == nil || !s.PlayerBag.CheckHasItem(constants.ItemZPowerRing, 1, s.BagCtx) {
			return false
		}
	}

	if holdEffect == constants.HoldEffectZCrystal {
		if GetSignatureZMove(move, s.BattleMons[battler].Species, item) != constants.MoveNone {
			return true
		}
		if move != constants.MoveNone && s.Snap != nil &&
			uint16(s.Snap.GetMoveType(move)) == bag.GetItemSecondaryID(s.Snap, item) {
			return true
		}
	}
	return false
}

// AssignUsableZMoves calcula la máscara de slots elegibles para Movimiento Z (PBH: AssignUsableZMoves).
func (e *Engine) AssignUsableZMoves(battler constants.BattlerID, moves [constants.MaxMonMoves]constants.Move) {
	e.S.Struct.ZMove.PossibleZMoves[battler] = 0
	for i := 0; i < constants.MaxMonMoves; i++ {
		if moves[i] != constants.MoveNone && e.IsViableZMove(battler, moves[i]) {
			e.S.Struct.ZMove.PossibleZMoves[battler] |= 1 << i
		}
	}
}

// GetSignatureZMove busca un Movimiento Z exclusivo en sSignatureZMoves (PBH: GetSignatureZMove).
func GetSignatureZMove(move constants.Move, species constants.SpeciesID, item constants.Item) constants.Move {
	for _, entry := range signatureZMovesTable {
		if entry.Item == item && entry.Species == species && entry.Move == move {
			return entry.ZMove
		}
	}
	return constants.MoveNone
}

// GetTypeBasedZMove resuelve el Movimiento Z genérico de tipo para move (incluyendo Weather Ball dinámico)
// (PBH: GetTypeBasedZMove en src/battle_z_move.c:241-258).
func (e *Engine) GetTypeBasedZMove(move constants.Move) constants.Move {
	s := e.S
	if s.Snap == nil {
		return constants.MoveNone
	}
	moveType := s.Snap.GetMoveType(move)
	if moveType >= constants.NumberOfMonTypes {
		moveType = constants.TypeMystery
	}
	if s.Struct.DynamicMoveType != 0 && s.Snap.GetMoveEffect(move) == constants.EffectWeatherBall {
		moveType = constants.Type(s.Struct.DynamicMoveType & state.DynamicTypeMask)
	}
	if ti, ok := s.Snap.Types[moveType]; ok && ti.ZMove != constants.MoveNone {
		return ti.ZMove
	}
	if ti0, ok := s.Snap.Types[0]; ok {
		return ti0.ZMove
	}
	return constants.MoveNone
}

// SetZEffect aplica el efecto Z de estado del movimiento elegido y empuja el script de efecto Z correspondiente
// (PBH: SetZEffect en src/battle_z_move.c:437-547).
func (e *Engine) SetZEffect() {
	s := e.S
	if s.Snap == nil {
		return
	}
	atk := s.BattlerAttacker
	effect := s.Snap.GetMoveZEffect(s.ChosenMove)
	if effect == constants.ZEffectCurse {
		if state.HasAnyType(e.GetBattlerTypes(atk, false), constants.TypeGhost) {
			effect = constants.ZEffectRecoverHP
		} else {
			effect = constants.ZEffectAtkUp1
		}
	}

	s.Scripting.SavedStatChanger = s.Scripting.StatChanger
	s.Scripting.Battler = atk
	nextCursor := state.ScriptCursor{Script: s.ScriptCursor.Script, PC: s.ScriptCursor.PC + 1}

	switch {
	case effect == constants.ZEffectResetStats:
		for i := 0; i < int(constants.NumBattleStats)-1; i++ {
			if s.BattleMons[atk].StatStages[i] < constants.DefaultStatStage {
				s.BattleMons[atk].StatStages[i] = constants.DefaultStatStage
			}
		}
		s.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgZResetStats)
		e.BattleScriptPush(nextCursor)
		s.ScriptCursor = state.ScriptCursor{Script: state.ScriptZEffectPrintString, PC: 0}

	case effect == constants.ZEffectAllStatsUp1:
		canBoost := false
		for i := int(constants.StatAtk); i < int(constants.NumStats); i++ {
			if s.BattleMons[atk].StatStages[i-1] < 12 {
				canBoost = true
			}
		}
		if canBoost {
			s.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgZAllStatsUp)
			e.BattleScriptPush(nextCursor)
			s.ScriptCursor = state.ScriptCursor{Script: state.ScriptAllStatsUpZMove, PC: 0}
		} else {
			s.ScriptCursor = nextCursor
		}

	case effect == constants.ZEffectBoostCrits:
		if !s.BattleMons[atk].Volatiles.DragonCheer && !s.BattleMons[atk].Volatiles.FocusEnergy {
			s.BattleMons[atk].Volatiles.FocusEnergy = true
			s.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgZBoostCrits)
			e.BattleScriptPush(nextCursor)
			s.ScriptCursor = state.ScriptCursor{Script: state.ScriptZEffectPrintString, PC: 0}
		} else {
			s.ScriptCursor = nextCursor
		}

	case effect == constants.ZEffectFollowMe:
		side := s.GetBattlerSide(atk)
		s.SideTimers[side].FollowMeTimer = 1
		s.SideTimers[side].FollowMeTarget = atk
		s.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgZFollowMe)
		e.BattleScriptPush(nextCursor)
		s.ScriptCursor = state.ScriptCursor{Script: state.ScriptZEffectPrintString, PC: 0}

	case effect == constants.ZEffectRecoverHP:
		if s.BattleMons[atk].HP != s.BattleMons[atk].MaxHP {
			s.SetHealAmount(atk, int32(s.BattleMons[atk].MaxHP))
			s.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgZRecoverHP)
			e.BattleScriptPush(nextCursor)
			s.ScriptCursor = state.ScriptCursor{Script: state.ScriptRecoverHPZMove, PC: 0}
		} else {
			s.ScriptCursor = nextCursor
		}

	case effect == constants.ZEffectRestoreReplacementHP:
		s.Struct.ZMove.HealReplacement |= 1 << atk
		s.BattleCommunication[constants.MultistringChooser] = uint8(constants.BMsgZHPTrap)
		e.BattleScriptPush(nextCursor)
		s.ScriptCursor = state.ScriptCursor{Script: state.ScriptZEffectPrintString, PC: 0}

	case effect >= constants.ZEffectAtkUp1 && effect <= constants.ZEffectEvsnUp1:
		s.Scripting.StatChanger = state.EncodeStatChanger(uint8(effect-constants.ZEffectAtkUp1+1), 1, false)
		e.BattleScriptPush(nextCursor)
		s.ScriptCursor = state.ScriptCursor{Script: state.ScriptStatUpZMove, PC: 0}

	case effect >= constants.ZEffectAtkUp2 && effect <= constants.ZEffectEvsnUp2:
		s.Scripting.StatChanger = state.EncodeStatChanger(uint8(effect-constants.ZEffectAtkUp2+1), 2, false)
		e.BattleScriptPush(nextCursor)
		s.ScriptCursor = state.ScriptCursor{Script: state.ScriptStatUpZMove, PC: 0}

	case effect >= constants.ZEffectAtkUp3 && effect <= constants.ZEffectEvsnUp3:
		s.Scripting.StatChanger = state.EncodeStatChanger(uint8(effect-constants.ZEffectAtkUp3+1), 3, false)
		e.BattleScriptPush(nextCursor)
		s.ScriptCursor = state.ScriptCursor{Script: state.ScriptStatUpZMove, PC: 0}

	default:
		s.ScriptCursor = nextCursor
	}
}

// GetZMovePower devuelve la potencia base del Movimiento Z equivalente a move
// (PBH: GetZMovePower en src/battle_z_move.c:549-571).
func (e *Engine) GetZMovePower(move constants.Move) uint32 {
	snap := e.S.Snap
	if snap == nil || snap.GetMoveCategory(move) == constants.DamageCategoryStatus {
		return 0
	}
	if snap.GetMoveEffect(move) == constants.EffectOHKO {
		return 180
	}
	if override := snap.GetMoveZPowerOverride(move); override > 0 {
		return uint32(override)
	}
	power := snap.GetMovePower(move)
	switch {
	case power >= 140:
		return 200
	case power >= 130:
		return 195
	case power >= 120:
		return 190
	case power >= 110:
		return 185
	case power >= 100:
		return 180
	case power >= 90:
		return 175
	case power >= 80:
		return 160
	case power >= 70:
		return 140
	case power >= 60:
		return 120
	default:
		return 100
	}
}
