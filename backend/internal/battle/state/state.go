// PBH Ref: include/battle.h (globals e inline helpers), src/battle_ai_util.c (GetAIPartyIndexes), src/pokemon.c (CopyPartyMonToBattleData)
package state

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// BattleState encapsula todo el estado autoritativo de una instancia de combate en el servidor
// reemplazando los ~60 globales de include/battle.h sin estado global compartido entre combates.
type BattleState struct {
	// Dependencias inyectadas (inmutables o por sesión)
	RNG       *rng.RNG
	Snap      *catalog.CatalogSnapshot
	BattleCfg config.BattleConfig
	AICfg     config.AIConfig
	ItemCfg   config.ItemConfig

	// Equipos e inventario
	PlayerParty *[constants.PartySize]entity.Pokemon
	EnemyParty  *[constants.PartySize]entity.Pokemon
	PlayerBag   *bag.Bag
	BagCtx      bag.BagContext

	// Puertos y actores desacoplados
	Actors    [constants.MaxBattlersCount]Actor
	AI        AIHooks
	World     WorldPort
	Frontier  FrontierPort
	Save      SavePort
	Events    EventSink
	Trainer   TrainerBattleParameter
	PartnerID constants.BattlePartnerID

	// Configuración de batalla y entorno
	BattleTypeFlags   constants.BattleType
	BattleEnvironment constants.BattleEnvironments
	StartingStatuses  model.StartingStatuses
	Difficulty        constants.DifficultyLevel

	// Participantes y orden de turno
	BattlersCount         uint8
	BattlerPartyIndexes   [constants.MaxBattlersCount]uint16
	BattlerPositions      [constants.MaxBattlersCount]constants.BattlerPosition
	ActionsByTurnOrder    [constants.MaxBattlersCount]BattleAction
	BattlerByTurnOrder    [constants.MaxBattlersCount]constants.BattlerID
	BattlersBySpeed       [constants.MaxBattlersCount]constants.BattlerID
	CurrentTurnActionNum  uint8
	CurrentActionFuncID   BattleAction
	BattleMons            [constants.MaxBattlersCount]BattlePokemon
	ChosenActionByBattler [constants.MaxBattlersCount]BattleAction
	ChosenMoveByBattler   [constants.MaxBattlersCount]constants.Move

	// Estado de movimiento/acción en curso
	CurrMovePos               uint8
	ChosenMovePos             uint8
	CurrentMove               constants.Move
	ChosenMove                constants.Move
	CalledMove                constants.Move
	BideDmg                   [constants.MaxBattlersCount]int32
	LastUsedItem              constants.Item
	LastUsedAbility           constants.Ability
	BattlerAttacker           constants.BattlerID
	BattlerTarget             constants.BattlerID
	BattlerFainted            constants.BattlerID
	EffectBattler             constants.BattlerID
	PotentialItemEffectTarget constants.BattlerID
	BattlerAbility            constants.BattlerID
	AbsentBattlerFlags        uint8
	MultiHitCounter           uint8
	LastPrintedMoves          [constants.MaxBattlersCount]constants.Move
	LastMoves                 [constants.MaxBattlersCount]constants.Move
	LastLandedMoves           [constants.MaxBattlersCount]constants.Move
	LastHitByType             [constants.MaxBattlersCount]constants.Type
	LastUsedMoveType          [constants.MaxBattlersCount]constants.Type
	LastResultingMoves        [constants.MaxBattlersCount]constants.Move
	LockedMoves               [constants.MaxBattlersCount]constants.Move
	LastUsedMove              constants.Move
	LastHitBy                 [constants.MaxBattlersCount]constants.BattlerID
	HitMarker                 constants.HitMarker
	BideTarget                [constants.MaxBattlersCount]constants.BattlerID
	BattleMovePower           uint16
	MoveToLearn               constants.Move

	// Campo, bandos, clima y contadores
	SideStatuses      [constants.NumBattleSides]constants.SideStatus
	SideTimers        [constants.NumBattleSides]SideTimer
	FieldStatuses     constants.FieldStatus
	FieldTimers       FieldTimer
	BattleWeather     constants.BattleWeatherFlag
	BattleTurnCounter uint16
	PaydayMoney       uint16
	SentPokesToOpp    [2]uint8
	LeveledUpInBattle uint8
	PartyCriticalHits [constants.PartySize]uint8
	HasFetchedBall    bool
	LastUsedBall      constants.Item
	LastThrownBall    constants.Item

	// Comunicación y resultado
	BattleCommunication [constants.BattleCommunicationEntriesCount]uint8
	BattleOutcome       constants.BattleOutcome
	ProtectStructs      [constants.MaxBattlersCount]ProtectStruct
	SpecialStatuses     [constants.MaxBattlersCount]SpecialStatus
	EnigmaBerries       [constants.MaxBattlersCount]BattleEnigmaBerry
	QueuedStatBoosts    [constants.MaxBattlersCount]QueuedStatBoost
	TransformedPIDs     [constants.MaxBattlersCount]uint32
	TransformedShiny    [constants.MaxBattlersCount]bool
	Results             BattleResults

	// Estado maestro, VM de scripts y pilas
	Struct              BattleStruct
	Scripting           BattleScripting
	ScriptCursor        ScriptCursor
	SelectionScripts    [constants.MaxBattlersCount]ScriptID
	PalaceSelScripts    [constants.MaxBattlersCount]ScriptID
	ScriptsStack        BattleScriptsStack
	CallbackStack       BattleCallbacksStack
	BeforeLvlUp         StatsArray
	BattleMainFunc      func()
	ControllerExecFlags uint32
	PendingInput        *PendingInputRequest
	TextBuffs           [3]TextBuffValue

	// Estructuras de historial y memoria de IA (viven aquí para DAG acíclico)
	History    BattleHistory
	AIParty    AiPartyData
	AILogic    AiLogicData
	AIThinking AiThinkingStruct
	AIBattle   AiBattleData
}

// NewBattleState crea un BattleState inicializado con configuraciones y punteros de equipo.
func NewBattleState(
	r *rng.RNG,
	snap *catalog.CatalogSnapshot,
	battleCfg config.BattleConfig,
	aiCfg config.AIConfig,
	itemCfg config.ItemConfig,
	playerParty *[constants.PartySize]entity.Pokemon,
	enemyParty *[constants.PartySize]entity.Pokemon,
) *BattleState {
	bs := &BattleState{
		RNG:         r,
		Snap:        snap,
		BattleCfg:   battleCfg,
		AICfg:       aiCfg,
		ItemCfg:     itemCfg,
		PlayerParty: playerParty,
		EnemyParty:  enemyParty,
		BagCtx: bag.BagContext{
			Snap:    snap,
			ItemCfg: itemCfg,
		},
	}
	for i := range bs.Struct.MonToSwitchIntoID {
		bs.Struct.MonToSwitchIntoID[i] = constants.PartySize
		bs.Struct.AIMonToSwitchIntoID[i] = constants.PartySize
		bs.Struct.SkyDropTargets[i] = SkyDropNoTarget
	}
	return bs
}

// --- Helpers inline de include/battle.h ---

// MoveIsPermanent devuelve true si el movimiento en moveSlot no es temporal por Transform o Mimic (PBH: MOVE_IS_PERMANENT).
func (s *BattleState) MoveIsPermanent(battler constants.BattlerID, moveSlot uint8) bool {
	if int(battler) >= len(s.BattleMons) || moveSlot >= constants.MaxMonMoves {
		return false
	}
	v := &s.BattleMons[battler].Volatiles
	return !v.Transformed && (v.MimickedMoves&(1<<moveSlot)) == 0
}

// IsBattlerAlive indica si battler está activo, presente y con HP > 0 (PBH: IsBattlerAlive).
func (s *BattleState) IsBattlerAlive(battler constants.BattlerID) bool {
	if uint8(battler) >= s.BattlersCount || int(battler) >= len(s.BattleMons) {
		return false
	}
	if s.BattleMons[battler].HP == 0 {
		return false
	}
	if (s.AbsentBattlerFlags & (1 << battler)) != 0 {
		return false
	}
	return true
}

// IsBattlerTurnDamaged indica si battler recibió daño de un ataque en este turno (PBH: IsBattlerTurnDamaged).
func (s *BattleState) IsBattlerTurnDamaged(battler constants.BattlerID) bool {
	if int(battler) >= len(s.SpecialStatuses) {
		return false
	}
	return s.SpecialStatuses[battler].DamagedByAttack
}

// IsBattlerAtMaxHP indica si battler tiene el HP al máximo (PBH: IsBattlerAtMaxHp).
func (s *BattleState) IsBattlerAtMaxHP(battler constants.BattlerID) bool {
	if int(battler) >= len(s.BattleMons) {
		return false
	}
	return s.BattleMons[battler].HP == s.BattleMons[battler].MaxHP
}

// GetBattlerPosition devuelve la posición (B_POSITION_*) del combatiente (PBH: GetBattlerPosition).
func (s *BattleState) GetBattlerPosition(battler constants.BattlerID) constants.BattlerPosition {
	if int(battler) >= len(s.BattlerPositions) {
		return 0
	}
	return s.BattlerPositions[battler]
}

// GetBattlerAtPosition busca el BattlerID asignado a position (PBH: GetBattlerAtPosition).
func (s *BattleState) GetBattlerAtPosition(position constants.BattlerPosition) constants.BattlerID {
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if s.BattlerPositions[b] == position {
			return b
		}
	}
	return constants.BattlerID(s.BattlersCount)
}

// GetPartnerBattler devuelve el BattlerID del compañero en combate doble (PBH: GetPartnerBattler).
func (s *BattleState) GetPartnerBattler(battler constants.BattlerID) constants.BattlerID {
	pos := constants.BattlerPosition(constants.BattlePartner(constants.BattlerID(s.GetBattlerPosition(battler))))
	return s.GetBattlerAtPosition(pos)
}

// GetOppositeBattler devuelve el BattlerID en la posición opuesta (PBH: GetOppositeBattler).
func (s *BattleState) GetOppositeBattler(battler constants.BattlerID) constants.BattlerID {
	pos := constants.BattlerPosition(constants.BattleOpposite(constants.BattlerID(s.GetBattlerPosition(battler))))
	return s.GetBattlerAtPosition(pos)
}

// GetBattlerSide devuelve BSidePlayer o BSideOpponent (PBH: GetBattlerSide).
func (s *BattleState) GetBattlerSide(battler constants.BattlerID) constants.BattleSide {
	return constants.BattleSide(s.GetBattlerPosition(battler) & constants.BitSide)
}

// IsOnPlayerSide devuelve true si battler pertenece al bando del jugador (PBH: IsOnPlayerSide).
func (s *BattleState) IsOnPlayerSide(battler constants.BattlerID) bool {
	return s.GetBattlerSide(battler) == constants.BSidePlayer
}

// IsBattlerAlly devuelve true si ambos combatientes pertenecen al mismo bando (PBH: IsBattlerAlly).
func (s *BattleState) IsBattlerAlly(battlerAtk, battlerDef constants.BattlerID) bool {
	return s.GetBattlerSide(battlerAtk) == s.GetBattlerSide(battlerDef)
}

// GetOpposingSideBattler devuelve el combatiente izquierdo del bando rival (PBH: GetOpposingSideBattler).
func (s *BattleState) GetOpposingSideBattler(battler constants.BattlerID) constants.BattlerID {
	side := constants.BattlerID(s.GetBattlerSide(battler))
	return s.GetBattlerAtPosition(constants.BattlerPosition(constants.BattleOpposite(side)))
}

// GetSideParty devuelve el puntero al equipo de 6 Pokémon del bando indicado (PBH: GetSideParty).
func (s *BattleState) GetSideParty(side constants.BattleSide) *[constants.PartySize]entity.Pokemon {
	if side == constants.BSidePlayer {
		return s.PlayerParty
	}
	return s.EnemyParty
}

// GetBattlerParty devuelve el equipo del bando de battler (PBH: GetBattlerParty).
func (s *BattleState) GetBattlerParty(battler constants.BattlerID) *[constants.PartySize]entity.Pokemon {
	return s.GetSideParty(s.GetBattlerSide(battler))
}

// GetBattlerMon devuelve el *entity.Pokemon del equipo correspondiente a battler (PBH: GetBattlerMon).
func (s *BattleState) GetBattlerMon(battler constants.BattlerID) *entity.Pokemon {
	party := s.GetBattlerParty(battler)
	if party == nil || int(battler) >= len(s.BattlerPartyIndexes) {
		return nil
	}
	idx := s.BattlerPartyIndexes[battler]
	if idx >= constants.PartySize {
		return nil
	}
	return &party[idx]
}

// GetBattlerPartyState devuelve el *PartyState del miembro activo de battler (PBH: GetBattlerPartyState).
func (s *BattleState) GetBattlerPartyState(battler constants.BattlerID) *PartyState {
	side := s.GetBattlerSide(battler)
	idx := s.BattlerPartyIndexes[battler]
	if side >= constants.NumBattleSides || idx >= constants.PartySize {
		return nil
	}
	return &s.Struct.PartyState[side][idx]
}

// IsDoubleBattle indica si hay más de 2 combatientes en campo (PBH: IsDoubleBattle).
func (s *BattleState) IsDoubleBattle() bool {
	return (s.BattleTypeFlags & constants.BattleTypeMoreThanTwoBattlers) != 0
}

// IsSpreadMove indica si el objetivo de un movimiento afecta a múltiples combatientes en dobles (PBH: IsSpreadMove).
func (s *BattleState) IsSpreadMove(moveTarget constants.MoveTarget) bool {
	if !s.IsDoubleBattle() {
		return false
	}
	return moveTarget == constants.TargetBoth || moveTarget == constants.TargetFoesAndAlly
}

// GetBattlerChosenMove devuelve el movimiento seleccionado por battler (PBH: GetBattlerChosenMove).
func (s *BattleState) GetBattlerChosenMove(battler constants.BattlerID) constants.Move {
	if int(battler) >= len(s.BattleMons) {
		return constants.MoveNone
	}
	pos := s.Struct.ChosenMovePositions[battler]
	if pos >= constants.MaxMonMoves {
		return constants.MoveNone
	}
	return s.BattleMons[battler].Moves[pos]
}

// SetPassiveDamageAmount fija el daño pasivo en PassiveHPUpdate asegurando mínimo 1 (PBH: SetPassiveDamageAmount).
func (s *BattleState) SetPassiveDamageAmount(battler constants.BattlerID, value int32) {
	if value == 0 {
		value = 1
	}
	s.Struct.PassiveHPUpdate[battler] = int16(value)
}

// SetHealAmount fija la curación en PassiveHPUpdate como negativo asegurando magnitud mínima 1 (PBH: SetHealAmount).
func (s *BattleState) SetHealAmount(battler constants.BattlerID, value int32) {
	if value == 0 {
		value = 1
	}
	s.Struct.PassiveHPUpdate[battler] = int16(-value)
}

// IsGhostBattleWithoutScope comprueba si es un combate contra fantasma sin Visor Silph (PBH: IsGhostBattleWithoutScope).
func (s *BattleState) IsGhostBattleWithoutScope() bool {
	if (s.BattleTypeFlags & constants.BattleTypeGhost) == 0 {
		return false
	}
	if s.PlayerBag == nil {
		return true
	}
	return !s.PlayerBag.CheckHasItem(constants.ItemSilphScope, 1, s.BagCtx)
}

// GetSidePartyIndexes devuelve el rango [firstID, lastID) del equipo que controla battler
// respetando combates 2v1, TwoOpponents, IngamePartner y TowerLinkMulti
// (PBH: GetAIPartyIndexes en src/battle_ai_util.c:6349-6366).
func (s *BattleState) GetSidePartyIndexes(battler constants.BattlerID) (firstID, lastID int) {
	if constants.IsBattleTwoVsOneOpponent(s.BattleTypeFlags, uint16(s.Trainer.OpponentB)) &&
		(battler&constants.BitSide) == constants.BattlerID(constants.BSideOpponent) {
		return 0, constants.PartySize
	}
	const splitMask = constants.BattleTypeTwoOpponents | constants.BattleTypeIngamePartner | constants.BattleTypeTowerLinkMulti
	if (s.BattleTypeFlags & splitMask) != 0 {
		if (battler & constants.BitFlank) == constants.BFlankLeft {
			return 0, constants.PartySize / 2
		}
		return constants.PartySize / 2, constants.PartySize
	}
	return 0, constants.PartySize
}

// CopyPartyMonToBattleData copia el Pokémon en partyIndex al slot activo battler y actualiza HPOnSwitchout y SentPokesToOpp
// (PBH: CopyPartyMonToBattleData en src/pokemon.c:3868-3876).
func (s *BattleState) CopyPartyMonToBattleData(battler constants.BattlerID, partyIndex uint16) {
	side := s.GetBattlerSide(battler)
	party := s.GetSideParty(side)
	if party == nil || partyIndex >= constants.PartySize || int(battler) >= len(s.BattleMons) {
		return
	}
	PokemonToBattleMon(s.Snap, &party[partyIndex], &s.BattleMons[battler])
	s.Struct.BattlerState[battler].HPOnSwitchout = s.BattleMons[battler].HP
	s.UpdateSentPokesToOpponentValue(battler)
}

// ResetSentPokesToOpponentValue inicializa SentPokesToOpp con todos los Pokémon activos del bando jugador
// (PBH: ResetSentPokesToOpponentValue en src/battle_util.c:1256-1269).
func (s *BattleState) ResetSentPokesToOpponentValue() {
	var bits uint8
	s.SentPokesToOpp[0] = 0
	s.SentPokesToOpp[1] = 0
	for i := uint8(0); i < s.BattlersCount; i += 2 {
		bits |= 1 << s.BattlerPartyIndexes[i]
	}
	for i := uint8(1); i < s.BattlersCount; i += 2 {
		s.SentPokesToOpp[(i&constants.BitFlank)>>1] = bits
	}
}

// OpponentSwitchInResetSentPokesToOpponentValue reinicia SentPokesToOpp del flanco rival al entrar un oponente
// (PBH: OpponentSwitchInResetSentPokesToOpponentValue en src/battle_util.c:1271-1288).
func (s *BattleState) OpponentSwitchInResetSentPokesToOpponentValue(battler constants.BattlerID) {
	if s.IsOnPlayerSide(battler) {
		return
	}
	flank := (uint8(battler) & constants.BitFlank) >> 1
	var bits uint8
	s.SentPokesToOpp[flank] = 0
	for i := uint8(0); i < s.BattlersCount; i += 2 {
		if (s.AbsentBattlerFlags & (1 << i)) == 0 {
			bits |= 1 << s.BattlerPartyIndexes[i]
		}
	}
	s.SentPokesToOpp[flank] = bits
}

// UpdateSentPokesToOpponentValue marca qué miembros del equipo jugador han enfrentado al rival para reparto de EXP
// (PBH: UpdateSentPokesToOpponentValue en src/battle_util.c:1290-1302).
func (s *BattleState) UpdateSentPokesToOpponentValue(battler constants.BattlerID) {
	if !s.IsOnPlayerSide(battler) {
		s.OpponentSwitchInResetSentPokesToOpponentValue(battler)
		return
	}
	for i := uint8(1); i < s.BattlersCount; i++ {
		s.SentPokesToOpp[(i&constants.BitFlank)>>1] |= 1 << s.BattlerPartyIndexes[battler]
	}
}

// --- Helpers de codificación de StatChanger (include/battle.h:782-790) ---

// EncodeStatChanger empaqueta statID (3 bits), stage (4 bits) y goesDown (bit 7) (PBH: SET_STATCHANGER2).
func EncodeStatChanger(statID uint8, stage uint8, goesDown bool) uint8 {
	v := (statID & 7) | ((stage << 3) & 0x78)
	if goesDown {
		v |= StatBuffNegative
	}
	return v
}

// StatBuffID extrae el ID de estadística (PBH: GET_STAT_BUFF_ID).
func StatBuffID(n uint8) uint8 { return n & 7 }

// StatBuffValue extrae la magnitud en niveles 0..15 (PBH: GET_STAT_BUFF_VALUE).
func StatBuffValue(n uint8) uint8 { return (n >> 3) & 0x0F }

// StatBuffValueWithSign extrae magnitud + bit de signo (PBH: GET_STAT_BUFF_VALUE_WITH_SIGN).
func StatBuffValueWithSign(n uint8) uint8 { return n & 0xF8 }

// StatBuffIsNegative indica si el cambio de estadística es negativo (PBH: n & STAT_BUFF_NEGATIVE).
func StatBuffIsNegative(n uint8) bool { return (n & StatBuffNegative) != 0 }
