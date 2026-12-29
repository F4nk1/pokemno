// PBH Ref: include/battle.h (AI_SavedBattleMon, AiPartyData, AiLogicData, AiThinkingStruct, AiBattleData, BattleHistory), src/battle_ai_util.c:225-283 (Clear*/Record*)
// Nota de portado: los structs de historial y sus mutadores puros viven en battle/state para romper el ciclo DAG engine/effects -> battle/ai.
package state

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
)

// AISavedBattleMon guarda una instantánea temporal de un combatiente durante la simulación de IA
// (PBH: struct AI_SavedBattleMon en include/battle.h:177-185).
type AISavedBattleMon struct {
	Ability  constants.Ability
	Moves    [constants.MaxMonMoves]constants.Move
	HeldItem constants.Item
	Species  constants.SpeciesID
	Saved    bool
	Types    [3]constants.Type
}

// AiPartyMon almacena el conocimiento observado por la IA sobre un miembro del equipo
// (PBH: struct AiPartyMon en include/battle.h:187-200).
type AiPartyMon struct {
	Species         constants.SpeciesID
	Item            constants.Item
	HeldEffect      constants.HoldEffect
	Ability         constants.Ability
	Level           uint16
	Moves           [constants.MaxMonMoves]constants.Move
	Status          constants.Status1
	SwitchInCount   uint8
	Gender          uint8 // 2 bits
	IsFainted       bool
	WasSentInBattle bool
}

// AiPartyData almacena el conocimiento de la IA sobre ambos equipos (PBH: struct AiPartyData en include/battle.h:202-206).
type AiPartyData struct {
	Mons  [constants.NumBattleSides][constants.PartySize]AiPartyMon
	Count [constants.NumBattleSides]uint8
}

// SimulatedDamage almacena los rollos mínimo, mediano y máximo estimados por la IA (PBH: struct SimulatedDamage).
type SimulatedDamage struct {
	Minimum uint16
	Median  uint16
	Maximum uint16
}

// AiLogicData almacena datos precalculados una vez por turno para la toma de decisiones de la IA
// (PBH: struct AiLogicData en include/battle.h:216-248).
type AiLogicData struct {
	Abilities           [constants.MaxBattlersCount]constants.Ability
	Items               [constants.MaxBattlersCount]constants.Item
	HoldEffects         [constants.MaxBattlersCount]constants.HoldEffect
	HoldEffectParams    [constants.MaxBattlersCount]uint8
	LastUsedMove        [constants.MaxBattlersCount]constants.Move
	HPPercents          [constants.MaxBattlersCount]uint8
	PartnerMove         constants.Move
	SpeedStats          [constants.MaxBattlersCount]uint16
	SimulatedDmg        [constants.MaxBattlersCount][constants.MaxBattlersCount][constants.MaxMonMoves]SimulatedDamage
	Effectiveness       [constants.MaxBattlersCount][constants.MaxBattlersCount][constants.MaxMonMoves]mathutil.UQ4_12
	MoveAccuracy        [constants.MaxBattlersCount][constants.MaxBattlersCount][constants.MaxMonMoves]uint8
	MoveLimitations     [constants.MaxBattlersCount]MoveLimitation
	MonToSwitchInID     [constants.MaxBattlersCount]uint8
	MostSuitableMonID   [constants.MaxBattlersCount]uint8
	PredictedMove       [constants.MaxBattlersCount]constants.Move
	ResistBerryAffected [constants.MaxBattlersCount][constants.MaxBattlersCount][constants.MaxMonMoves]bool

	WeatherHasEffect          bool
	EjectButtonSwitch         bool
	EjectPackSwitch           bool
	PredictingSwitch          bool
	AIPredictionInProgress    bool
	AICalcInProgress          bool
	PredictingMove            bool
	ShouldConsiderExplosion   bool
	ShouldSwitch              uint8 // 4 bits
	ShouldConsiderFinalGambit bool
}

// AiThinkingStruct guarda el estado de evaluación actual de la IA (PBH: struct AiThinkingStruct en include/battle.h:250-259).
type AiThinkingStruct struct {
	AIState        uint8
	MovesetIndex   uint8
	MoveConsidered constants.Move
	Score          [constants.MaxMonMoves]int32
	AIFlags        [constants.MaxBattlersCount]uint64
	AIAction       uint8
	AILogicID      uint8
	Saved          [constants.MaxBattlersCount]AISavedBattleMon
}

// AiBattleData guarda las decisiones y puntuaciones finales de la IA en el turno (PBH: struct AiBattleData en include/battle.h:711-720).
type AiBattleData struct {
	FinalScore      [constants.MaxBattlersCount][constants.MaxBattlersCount][constants.MaxMonMoves]int32
	PlayerStallMons [constants.PartySize]uint8
	ChosenMoveIndex [constants.MaxBattlersCount]uint8
	ChosenTarget    [constants.MaxBattlersCount]constants.BattlerID
	AIUsingGimmick  uint8 // 6 bits
	ActionFlee      bool
	ChoiceWatch     bool
}

// BattleHistory registra habilidades, objetos y movimientos revelados durante el combate
// (PBH: struct BattleHistory en include/battle.h:263-273).
type BattleHistory struct {
	Abilities        [constants.MaxBattlersCount]constants.Ability
	ItemEffects      [constants.MaxBattlersCount]constants.HoldEffect
	UsedMoves        [constants.MaxBattlersCount][constants.MaxMonMoves]constants.Move
	MoveHistory      [constants.MaxBattlersCount][AIHistoryMoveCount]constants.Move
	MoveHistoryIndex [constants.MaxBattlersCount]uint8
	TrainerItems     [constants.MaxBattlersCount]constants.Item
	ItemsNo          uint8
	HeldItems        [constants.MaxBattlersCount]constants.Item
}

// ClearBattlerMoveHistory limpia los movimientos usados e historial reciente del combatiente
// (PBH: ClearBattlerMoveHistory en src/battle_ai_util.c:225-230).
func (s *BattleState) ClearBattlerMoveHistory(battler constants.BattlerID) {
	if int(battler) >= len(s.History.UsedMoves) {
		return
	}
	s.History.UsedMoves[battler] = [constants.MaxMonMoves]constants.Move{}
	s.History.MoveHistory[battler] = [AIHistoryMoveCount]constants.Move{}
	s.History.MoveHistoryIndex[battler] = 0
}

// RecordLastUsedMoveBy agrega move al búfer circular de 3 movimientos recientes
// (PBH: RecordLastUsedMoveBy en src/battle_ai_util.c:232-239).
func (s *BattleState) RecordLastUsedMoveBy(battler constants.BattlerID, move constants.Move) {
	if int(battler) >= len(s.History.MoveHistory) {
		return
	}
	idx := s.History.MoveHistoryIndex[battler] + 1
	if idx >= AIHistoryMoveCount {
		idx = 0
	}
	s.History.MoveHistoryIndex[battler] = idx
	s.History.MoveHistory[battler][idx] = move
}

// RecordKnownMove registra un movimiento revelado en History y en AiPartyData
// (PBH: RecordKnownMove en src/battle_ai_util.c:241-255).
func (s *BattleState) RecordKnownMove(battler constants.BattlerID, move constants.Move) {
	if int(battler) >= len(s.BattleMons) {
		return
	}
	moveIdx := constants.MaxMonMoves
	for i := 0; i < constants.MaxMonMoves; i++ {
		if s.BattleMons[battler].Moves[i] == move {
			moveIdx = i
			break
		}
	}
	if moveIdx < constants.MaxMonMoves && s.History.UsedMoves[battler][moveIdx] == constants.MoveNone {
		s.History.UsedMoves[battler][moveIdx] = move
		side := s.GetBattlerSide(battler)
		partyIdx := s.BattlerPartyIndexes[battler]
		if side < constants.NumBattleSides && partyIdx < constants.PartySize {
			s.AIParty.Mons[side][partyIdx].Moves[moveIdx] = move
		}
	}
}

// RecordAllMoves copia los 4 movimientos del combatiente en AiPartyData
// (PBH: RecordAllMoves en src/battle_ai_util.c:257-260).
func (s *BattleState) RecordAllMoves(battler constants.BattlerID) {
	if int(battler) >= len(s.BattleMons) {
		return
	}
	side := s.GetBattlerSide(battler)
	partyIdx := s.BattlerPartyIndexes[battler]
	if side < constants.NumBattleSides && partyIdx < constants.PartySize {
		s.AIParty.Mons[side][partyIdx].Moves = s.BattleMons[battler].Moves
	}
}

// RecordAbilityBattle registra la habilidad revelada de battler en History y AiPartyData
// (PBH: RecordAbilityBattle en src/battle_ai_util.c:262-266).
func (s *BattleState) RecordAbilityBattle(battler constants.BattlerID, ability constants.Ability) {
	if int(battler) >= len(s.History.Abilities) {
		return
	}
	s.History.Abilities[battler] = ability
	side := s.GetBattlerSide(battler)
	partyIdx := s.BattlerPartyIndexes[battler]
	if side < constants.NumBattleSides && partyIdx < constants.PartySize {
		s.AIParty.Mons[side][partyIdx].Ability = ability
	}
}

// ClearBattlerAbilityHistory borra la habilidad recordada del combatiente en campo
// (PBH: ClearBattlerAbilityHistory en src/battle_ai_util.c:268-271).
func (s *BattleState) ClearBattlerAbilityHistory(battler constants.BattlerID) {
	if int(battler) >= len(s.History.Abilities) {
		return
	}
	s.History.Abilities[battler] = constants.AbilityNone
}

// RecordItemEffectBattle registra el efecto de objeto revelado de battler en History y AiPartyData
// (PBH: RecordItemEffectBattle en src/battle_ai_util.c:273-277).
func (s *BattleState) RecordItemEffectBattle(battler constants.BattlerID, holdEffect constants.HoldEffect) {
	if int(battler) >= len(s.History.ItemEffects) {
		return
	}
	s.History.ItemEffects[battler] = holdEffect
	side := s.GetBattlerSide(battler)
	partyIdx := s.BattlerPartyIndexes[battler]
	if side < constants.NumBattleSides && partyIdx < constants.PartySize {
		s.AIParty.Mons[side][partyIdx].HeldEffect = holdEffect
	}
}

// ClearBattlerItemEffectHistory borra el efecto de objeto recordado del combatiente en campo
// (PBH: ClearBattlerItemEffectHistory en src/battle_ai_util.c:279-282).
func (s *BattleState) ClearBattlerItemEffectHistory(battler constants.BattlerID) {
	if int(battler) >= len(s.History.ItemEffects) {
		return
	}
	s.History.ItemEffects[battler] = constants.HoldEffectNone
}
