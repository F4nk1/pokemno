// PBH Ref: include/battle_controllers.h, include/battle_ai_main.h, include/battle_setup.h, include/battle_records.h, include/recorded_battle.h
// Puertos e interfaces que garantizan el DAG acíclico state -> engine -> ai -> actor -> setup sin importar P08-P10.
package state

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// InputKind clasifica la decisión pendiente solicitada a un Actor humano/remoto.
type InputKind uint8

const (
	InputNone InputKind = iota
	InputChooseAction
	InputChooseMove
	InputChooseItem
	InputChoosePokemon
	InputYesNo
)

// PendingInputRequest describe una solicitud suspendida de entrada de cliente para un battler.
type PendingInputRequest struct {
	Battler constants.BattlerID
	Kind    InputKind
	CaseID  uint8 // p. ej. PARTY_ACTION_* en ChoosePokemon
	SlotID  uint8
}

// ActionDecision representa la respuesta a CONTROLLER_CHOOSEACTION.
type ActionDecision struct {
	Ready  bool // false si el actor humano aún espera entrada WebSocket
	Action BattleAction
	Target constants.BattlerID
	Arg    uint16
}

// MoveDecision representa la respuesta a CONTROLLER_CHOOSEMOVE.
type MoveDecision struct {
	Ready           bool
	Canceled        bool
	MoveSlot        uint8
	Target          constants.BattlerID
	ActivateGimmick bool // PBH: RET_GIMMICK
}

// ItemDecision representa la respuesta a CONTROLLER_OPENBAG.
type ItemDecision struct {
	Ready      bool
	Canceled   bool
	ItemID     constants.Item
	PartyIndex uint8
	MoveIndex  uint8
}

// SwitchDecision representa la respuesta a CONTROLLER_CHOOSEPOKEMON.
type SwitchDecision struct {
	Ready      bool
	Canceled   bool
	PartyIndex uint8
}

// YesNoDecision representa la respuesta a CONTROLLER_YESNOBOX.
type YesNoDecision struct {
	Ready bool
	Yes   bool
}

// ExpUpdateResult resume el resultado de CONTROLLER_EXPUPDATE tras aplicar EXP al Pokémon del equipo.
type ExpUpdateResult struct {
	LeveledUp    bool
	RemainingExp uint32
}

// Actor abstrae los controladores de combate (Player, AI, Wild, Safari, Wally, Replay)
// reemplazando el protocolo binario gBattleBufferA/gBattleBufferB de GBA.
type Actor interface {
	IsAI() bool
	ChooseAction(s *BattleState, battler constants.BattlerID) ActionDecision
	ChooseMove(s *BattleState, battler constants.BattlerID) MoveDecision
	ChooseItem(s *BattleState, battler constants.BattlerID) ItemDecision
	ChoosePokemon(s *BattleState, battler constants.BattlerID, caseID uint8, slotID uint8) SwitchDecision
	ChooseYesNo(s *BattleState, battler constants.BattlerID) YesNoDecision
	OnSwitchIn(s *BattleState, battler constants.BattlerID, partyIndex uint16)
	OnExpUpdate(s *BattleState, battler constants.BattlerID, partyIndex uint8, expDelta uint32) ExpUpdateResult
	OnEndBattle(s *BattleState, battler constants.BattlerID, outcome constants.BattleOutcome)
}

// AIHooks desacopla los hooks del ciclo de vida de la IA invocados desde battle/engine sin importar battle/ai.
type AIHooks interface {
	SetupItems(s *BattleState)
	SetupFlags(s *BattleState)
	InitPartyStruct(s *BattleState)
	UpdateSwitchInData(s *BattleState, battler constants.BattlerID)
	UpdateFaintData(s *BattleState, battler constants.BattlerID)
	SetLogicDataForTurn(s *BattleState)
	ComputeBattlerDecisions(s *BattleState, battler constants.BattlerID)
	ResetDynamicFunctions(s *BattleState)
	DoTrainerPartyPool(s *BattleState, trainer *model.Trainer, monIndices []uint8, monsCount int)
}

// WorldPort desacopla dependencias de P08 (world/state, overworld, weather, metatile, TV, trainer flags)
// para evitar dependencias hacia adelante desde P07.
type WorldPort interface {
	FlagGet(flag constants.FlagID) bool
	FlagSet(flag constants.FlagID)
	FlagClear(flag constants.FlagID)
	VarGet(varID constants.VarID) uint16
	VarSet(varID constants.VarID, val uint16)
	TrainerFlagGet(trainerID constants.TrainerID) bool
	TrainerFlagSet(trainerID constants.TrainerID)
	TrainerFlagClear(trainerID constants.TrainerID)
	IncrementGameStat(stat constants.GameStat)
	GetGameStat(stat constants.GameStat) uint32
	SetGameStat(stat constants.GameStat, value uint32)
	GetSavedWeather() constants.Weather
	GetMapEnvironment() constants.BattleEnvironments
	CurrentLocation() (mapGroup, mapNum uint16)
	InUnionRoom() bool
	InSafariZone() bool
	OnBattleStringTV(stringID constants.StringID, battler constants.BattlerID)
	OnBattleMoveTV(move constants.Move, battler constants.BattlerID)
	OnBattleAnimTV(animID uint8, battler constants.BattlerID)
	ClearExplosionFaintCause()
	TryPutLinkBattleTvShowOnAir()
}

// FrontierPort desacopla dependencias de P10 (Battle Frontier: Palace, Arena, Pike, Pyramid, Tower, Hill).
type FrontierPort interface {
	DeductArenaSkillPoints(s *BattleState, battler constants.BattlerID, stringID constants.StringID)
	ChoosePalaceMove(s *BattleState, battler constants.BattlerID) (moveSlot uint8, target constants.BattlerID, ok bool)
	GetFactoryAIScripts(s *BattleState) uint64
	GetFrontierBrainSymbol() uint8
	InBattlePike() bool
	InBattlePyramid() bool
	InTrainerHill() bool
}

// LinkBattleRecord almacena el resumen histórico contra un rival en combate multijugador
// (PBH: struct LinkBattleRecord en include/global.h:797-804).
type LinkBattleRecord struct {
	Name      string
	TrainerID uint16
	Wins      uint16
	Losses    uint16
	Draws     uint16
	Language  constants.Language
}

// LinkBattleRecords almacena hasta 5 registros de combate link (PBH: struct LinkBattleRecords).
type LinkBattleRecords struct {
	Entries [5]LinkBattleRecord
}

// SavePort desacopla persistencia de P09 (LinkBattleRecords, TrainerCard wins/losses, RecordedBattleSave).
type SavePort interface {
	GetLinkBattleRecords() *LinkBattleRecords
	IncrementTrainerCardWins(isUnionRoom bool)
	IncrementTrainerCardLosses(isUnionRoom bool)
}
