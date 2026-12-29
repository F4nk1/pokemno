// PBH Ref: src/battle_controller_{player,opponent,player_partner,link_opponent,link_partner,recorded_player,recorded_opponent,recorded_partner,safari,wally}.c
// Unifica los 10 controladores activos de PBH en los 6 arquetipos de servidor autoritativo.
// Nota: src/battle_controller_oak_old_man.c queda excluido como [frlg-pendiente].
package actor

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/ai"
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
)

// =========================================================================
// 1. PlayerActor (unifica player, link_opponent y link_partner en PvP MMO)
// =========================================================================

// PlayerActor representa a un jugador humano (local o remoto vía WebSocket).
// Si aún no llegó una decisión encolada, devuelve Ready:false para que Engine suspenda con PendingInput.
type PlayerActor struct {
	actionQueue []state.ActionDecision
	moveQueue   []state.MoveDecision
	itemQueue   []state.ItemDecision
	switchQueue []state.SwitchDecision
	yesNoQueue  []state.YesNoDecision
}

var _ state.Actor = (*PlayerActor)(nil)

func NewPlayerActor() *PlayerActor { return &PlayerActor{} }

func (p *PlayerActor) EnqueueAction(d state.ActionDecision) {
	d.Ready = true
	p.actionQueue = append(p.actionQueue, d)
}

func (p *PlayerActor) EnqueueMove(d state.MoveDecision) {
	d.Ready = true
	p.moveQueue = append(p.moveQueue, d)
}

func (p *PlayerActor) EnqueueItem(d state.ItemDecision) {
	d.Ready = true
	p.itemQueue = append(p.itemQueue, d)
}

func (p *PlayerActor) EnqueueSwitch(d state.SwitchDecision) {
	d.Ready = true
	p.switchQueue = append(p.switchQueue, d)
}

func (p *PlayerActor) EnqueueYesNo(d state.YesNoDecision) {
	d.Ready = true
	p.yesNoQueue = append(p.yesNoQueue, d)
}

func (p *PlayerActor) IsAI() bool { return false }

func (p *PlayerActor) ChooseAction(s *state.BattleState, battler constants.BattlerID) state.ActionDecision {
	if s.BattleTypeFlags&constants.BattleTypePalace != 0 && s.Frontier != nil {
		if _, target, ok := s.Frontier.ChoosePalaceMove(s, battler); ok {
			return state.ActionDecision{Ready: true, Action: state.BActionUseMove, Target: target}
		}
	}
	if len(p.actionQueue) == 0 {
		return state.ActionDecision{Ready: false}
	}
	d := p.actionQueue[0]
	p.actionQueue = p.actionQueue[1:]
	return d
}

func (p *PlayerActor) ChooseMove(s *state.BattleState, battler constants.BattlerID) state.MoveDecision {
	if s.BattleTypeFlags&constants.BattleTypePalace != 0 && s.Frontier != nil {
		if slot, target, ok := s.Frontier.ChoosePalaceMove(s, battler); ok {
			return state.MoveDecision{Ready: true, MoveSlot: slot, Target: target}
		}
	}
	if len(p.moveQueue) == 0 {
		return state.MoveDecision{Ready: false}
	}
	d := p.moveQueue[0]
	p.moveQueue = p.moveQueue[1:]
	return d
}

func (p *PlayerActor) ChooseItem(_ *state.BattleState, _ constants.BattlerID) state.ItemDecision {
	if len(p.itemQueue) == 0 {
		return state.ItemDecision{Ready: false}
	}
	d := p.itemQueue[0]
	p.itemQueue = p.itemQueue[1:]
	return d
}

func (p *PlayerActor) ChoosePokemon(s *state.BattleState, battler constants.BattlerID, _ uint8, _ uint8) state.SwitchDecision {
	// Battle Arena selecciona automáticamente el siguiente Pokémon del equipo
	if s.BattleTypeFlags&constants.BattleTypeArena != 0 {
		next := uint8(s.BattlerPartyIndexes[battler] + 1)
		if next < constants.PartySize {
			return state.SwitchDecision{Ready: true, PartyIndex: next}
		}
	}
	if len(p.switchQueue) == 0 {
		return state.SwitchDecision{Ready: false}
	}
	d := p.switchQueue[0]
	p.switchQueue = p.switchQueue[1:]
	return d
}

func (p *PlayerActor) ChooseYesNo(_ *state.BattleState, _ constants.BattlerID) state.YesNoDecision {
	if len(p.yesNoQueue) == 0 {
		return state.YesNoDecision{Ready: false}
	}
	d := p.yesNoQueue[0]
	p.yesNoQueue = p.yesNoQueue[1:]
	return d
}

func (p *PlayerActor) OnSwitchIn(s *state.BattleState, battler constants.BattlerID, partyIndex uint16) {
	HandleSwitchInState(s, battler, partyIndex)
}

func (p *PlayerActor) OnExpUpdate(s *state.BattleState, battler constants.BattlerID, partyIndex uint8, expDelta uint32) state.ExpUpdateResult {
	return HandleExpUpdate(s, battler, partyIndex, expDelta)
}

func (p *PlayerActor) OnEndBattle(_ *state.BattleState, _ constants.BattlerID, _ constants.BattleOutcome) {
}

// =========================================================================
// 2. AIActor (unifica opponent y player_partner)
// =========================================================================

// AIActor controla entrenadores rivales, Pokémon salvajes inteligentes y compañeros NPC aliados
// (PBH: battle_controller_opponent.c + battle_controller_player_partner.c).
type AIActor struct {
	AI        *ai.Controller
	IsPartner bool
}

var _ state.Actor = (*AIActor)(nil)

func NewAIActor(ctrl *ai.Controller, isPartner bool) *AIActor {
	if ctrl == nil {
		ctrl = ai.NewController()
	}
	return &AIActor{AI: ctrl, IsPartner: isPartner}
}

func (a *AIActor) IsAI() bool { return true }

func (a *AIActor) ChooseAction(s *state.BattleState, battler constants.BattlerID) state.ActionDecision {
	if s.BattleTypeFlags&constants.BattleTypePalace != 0 && s.Frontier != nil {
		if _, target, ok := s.Frontier.ChoosePalaceMove(s, battler); ok {
			return state.ActionDecision{Ready: true, Action: state.BActionUseMove, Target: target}
		}
	}
	a.AI.ComputeBattlerDecisions(s, battler)
	return a.AI.AITrySwitchOrUseItem(s, battler)
}

func (a *AIActor) ChooseMove(s *state.BattleState, battler constants.BattlerID) state.MoveDecision {
	if s.BattleTypeFlags&constants.BattleTypePalace != 0 && s.Frontier != nil {
		if slot, target, ok := s.Frontier.ChoosePalaceMove(s, battler); ok {
			return state.MoveDecision{Ready: true, MoveSlot: slot, Target: target}
		}
	}
	eng := engine.NewEngine(s)
	slot := s.AIBattle.ChosenMoveIndex[battler]
	if slot >= constants.MaxMonMoves {
		slot = 0
	}
	target := s.AIBattle.ChosenTarget[battler]
	chosenMove := s.BattleMons[battler].Moves[slot]
	mt := eng.GetBattlerMoveTargetType(battler, chosenMove)
	switch mt {
	case constants.TargetUser, constants.TargetUserOrAlly:
		target = battler
	case constants.TargetBoth:
		if a.IsPartner {
			target = s.GetBattlerAtPosition(constants.BPositionOpponentLeft)
			if !s.IsBattlerAlive(target) {
				target = s.GetBattlerAtPosition(constants.BPositionOpponentRight)
			}
		} else {
			target = s.GetBattlerAtPosition(constants.BPositionPlayerLeft)
			if !s.IsBattlerAlive(target) {
				target = s.GetBattlerAtPosition(constants.BPositionPlayerRight)
			}
		}
	}

	useGimmick := false
	usable := s.Struct.Gimmick.UsableGimmick[battler]
	if usable != state.GimmickNone && ai.IsAIUsingGimmick(s, battler) && !eng.HasTrainerUsedGimmick(battler, usable) {
		useGimmick = true
	} else {
		ai.SetAIUsingGimmick(s, battler, ai.NoGimmick)
	}
	return state.MoveDecision{
		Ready:           true,
		MoveSlot:        slot,
		Target:          target,
		ActivateGimmick: useGimmick,
	}
}

func (a *AIActor) ChooseItem(s *state.BattleState, battler constants.BattlerID) state.ItemDecision {
	return state.ItemDecision{
		Ready:      true,
		ItemID:     s.Struct.ChosenItem[battler],
		PartyIndex: s.Struct.ItemPartyIndex[battler],
	}
}

func (a *AIActor) ChoosePokemon(s *state.BattleState, battler constants.BattlerID, caseID uint8, _ uint8) state.SwitchDecision {
	eng := engine.NewEngine(s)
	if caseID == PartyActionChooseFaintedMon {
		idx := ai.AISelectRevivalBlessingMon(eng, battler)
		if idx >= constants.PartySize {
			idx = ai.GetFirstFaintedPartyIndex(s, battler)
		}
		return state.SwitchDecision{Ready: true, PartyIndex: idx}
	}

	chosen := s.Struct.AIMonToSwitchIntoID[battler]
	if chosen >= constants.PartySize {
		swType := ai.SwitchAfterKO
		if ai.IsSwitchOutEffect(s.Snap.GetMoveEffect(s.CurrentMove)) ||
			s.AILogic.EjectButtonSwitch || s.AILogic.EjectPackSwitch {
			swType = ai.SwitchMidBattleForced
		}
		ai.SetBattlerAIData(eng, s.GetBattlerAtPosition(constants.BPositionPlayerLeft), &s.AILogic)
		if s.IsDoubleBattle() {
			ai.SetBattlerAIData(eng, s.GetBattlerAtPosition(constants.BPositionPlayerRight), &s.AILogic)
		}
		chosen = ai.GetMostSuitableMonToSwitchInto(eng, battler, swType)
		if chosen >= constants.PartySize {
			party := s.GetBattlerParty(battler)
			_, b1, b2 := ai.GetActiveBattlerIds(s, battler)
			first, last := ai.GetAIPartyIndexes(s, battler)
			for i := first; i < last; i++ {
				if party != nil && IsValidForBattle(&party[i]) && !ai.IsPartyMonOnFieldOrChosenToSwitch(s, i, b1, b2) {
					chosen = uint8(i)
					break
				}
			}
		}
	}
	s.Struct.MonToSwitchIntoID[battler] = chosen
	s.Struct.AIMonToSwitchIntoID[battler] = constants.PartySize
	return state.SwitchDecision{Ready: true, PartyIndex: chosen}
}

func (a *AIActor) ChooseYesNo(_ *state.BattleState, _ constants.BattlerID) state.YesNoDecision {
	return state.YesNoDecision{Ready: true, Yes: false}
}

func (a *AIActor) OnSwitchIn(s *state.BattleState, battler constants.BattlerID, partyIndex uint16) {
	HandleSwitchInState(s, battler, partyIndex)
}

func (a *AIActor) OnExpUpdate(_ *state.BattleState, _ constants.BattlerID, _ uint8, _ uint32) state.ExpUpdateResult {
	return state.ExpUpdateResult{}
}

func (a *AIActor) OnEndBattle(_ *state.BattleState, _ constants.BattlerID, _ constants.BattleOutcome) {
}

// =========================================================================
// 3. WildActor (Pokémon salvaje sin IA inteligente)
// =========================================================================

// WildActor elige uniformemente un movimiento utilizable y un objetivo válido (con soporte de enemigos naturales en dobles)
// (PBH: OpponentHandleChooseMove rama salvaje en src/battle_controller_opponent.c).
type WildActor struct{}

var _ state.Actor = (*WildActor)(nil)

func NewWildActor() *WildActor { return &WildActor{} }

func (w *WildActor) IsAI() bool { return true }

func (w *WildActor) ChooseAction(s *state.BattleState, battler constants.BattlerID) state.ActionDecision {
	if s.BattleTypeFlags&constants.BattleTypeSafari != 0 {
		rate := int(s.Struct.SafariEscapeFactor) * 5
		if rate > 100 {
			rate = 100
		}
		if s.RNG.RandomPercentage(rng.RNGNone, rate) {
			return state.ActionDecision{Ready: true, Action: state.BActionRun}
		}
		return state.ActionDecision{Ready: true, Action: state.BActionSafariWatchCarefully}
	}
	if s.BattleTypeFlags&constants.BattleTypeRoamer != 0 {
		eng := engine.NewEngine(s)
		if eng.CanBattlerSwitch(battler) {
			return state.ActionDecision{Ready: true, Action: state.BActionRun}
		}
	}
	return state.ActionDecision{Ready: true, Action: state.BActionUseMove, Target: s.GetOppositeBattler(battler)}
}

func (w *WildActor) ChooseMove(s *state.BattleState, battler constants.BattlerID) state.MoveDecision {
	eng := engine.NewEngine(s)
	lims := state.MoveLimitation(eng.CheckMoveLimitations(battler, 0, state.MoveLimitationsAll))
	var usable [constants.MaxMonMoves]uint8
	count := uint32(0)
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		if !ai.IsMoveUnusable(i, s.BattleMons[battler].Moves[i], lims) {
			usable[count] = i
			count++
		}
	}
	slot := uint8(0)
	if count > 0 {
		slot = usable[s.RNG.RandomUniform(rng.RNGNone, 0, count-1)]
	}
	target := eng.SetRandomTarget(battler)
	// Enemigos naturales en combates salvajes dobles atacan a su compañero enemigo natural
	if s.IsDoubleBattle() && s.BattleCfg.WildNaturalEnemies {
		partner := constants.BattlePartner(battler)
		if s.IsBattlerAlive(partner) &&
			ai.IsNaturalEnemy(s, s.BattleMons[battler].Species, s.BattleMons[partner].Species) {
			target = partner
		}
	}
	return state.MoveDecision{Ready: true, MoveSlot: slot, Target: target}
}

func (w *WildActor) ChooseItem(_ *state.BattleState, _ constants.BattlerID) state.ItemDecision {
	return state.ItemDecision{Ready: true, Canceled: true}
}

func (w *WildActor) ChoosePokemon(_ *state.BattleState, _ constants.BattlerID, _ uint8, _ uint8) state.SwitchDecision {
	return state.SwitchDecision{Ready: true, PartyIndex: constants.PartySize}
}

func (w *WildActor) ChooseYesNo(_ *state.BattleState, _ constants.BattlerID) state.YesNoDecision {
	return state.YesNoDecision{Ready: true, Yes: false}
}

func (w *WildActor) OnSwitchIn(s *state.BattleState, battler constants.BattlerID, partyIndex uint16) {
	HandleSwitchInState(s, battler, partyIndex)
}

func (w *WildActor) OnExpUpdate(_ *state.BattleState, _ constants.BattlerID, _ uint8, _ uint32) state.ExpUpdateResult {
	return state.ExpUpdateResult{}
}

func (w *WildActor) OnEndBattle(_ *state.BattleState, _ constants.BattlerID, _ constants.BattleOutcome) {
}

// =========================================================================
// 4. SafariActor (las 4 acciones de Zona Safari)
// =========================================================================

// SafariActor gestiona las 4 acciones de jugador en Zona Safari: Safari Ball, Pokécubo, Acercarse y Huir
// (PBH: src/battle_controller_safari.c).
type SafariActor struct {
	actionQueue []state.ActionDecision
}

var _ state.Actor = (*SafariActor)(nil)

func NewSafariActor() *SafariActor { return &SafariActor{} }

func (sa *SafariActor) EnqueueSafariAction(action state.BattleAction) {
	switch action {
	case state.BActionSafariBall, state.BActionSafariPokeblock, state.BActionSafariGoNear, state.BActionRun:
		sa.actionQueue = append(sa.actionQueue, state.ActionDecision{Ready: true, Action: action})
	}
}

func (sa *SafariActor) IsAI() bool { return false }

func (sa *SafariActor) ChooseAction(_ *state.BattleState, _ constants.BattlerID) state.ActionDecision {
	if len(sa.actionQueue) == 0 {
		return state.ActionDecision{Ready: false}
	}
	d := sa.actionQueue[0]
	sa.actionQueue = sa.actionQueue[1:]
	return d
}

func (sa *SafariActor) ChooseMove(_ *state.BattleState, _ constants.BattlerID) state.MoveDecision {
	return state.MoveDecision{Ready: true, Canceled: true}
}

func (sa *SafariActor) ChooseItem(_ *state.BattleState, _ constants.BattlerID) state.ItemDecision {
	return state.ItemDecision{Ready: true, ItemID: constants.ItemSafariBall}
}

func (sa *SafariActor) ChoosePokemon(_ *state.BattleState, _ constants.BattlerID, _ uint8, _ uint8) state.SwitchDecision {
	return state.SwitchDecision{Ready: true, PartyIndex: constants.PartySize}
}

func (sa *SafariActor) ChooseYesNo(_ *state.BattleState, _ constants.BattlerID) state.YesNoDecision {
	return state.YesNoDecision{Ready: true, Yes: false}
}

func (sa *SafariActor) OnSwitchIn(_ *state.BattleState, _ constants.BattlerID, _ uint16) {}
func (sa *SafariActor) OnExpUpdate(_ *state.BattleState, _ constants.BattlerID, _ uint8, _ uint32) state.ExpUpdateResult {
	return state.ExpUpdateResult{}
}
func (sa *SafariActor) OnEndBattle(_ *state.BattleState, _ constants.BattlerID, _ constants.BattleOutcome) {
}

// =========================================================================
// 5. WallyActor (máquina determinista de 5 pasos del tutorial de Blasco)
// =========================================================================

// WallyActor reproduce fielmente los 5 pasos deterministas del combate tutorial de Blasco
// (PBH: WallyHandleActions en src/battle_controller_wally.c:127-190).
type WallyActor struct{}

var _ state.Actor = (*WallyActor)(nil)

func NewWallyActor() *WallyActor { return &WallyActor{} }

func (wa *WallyActor) IsAI() bool { return true }

func (wa *WallyActor) ChooseAction(s *state.BattleState, battler constants.BattlerID) state.ActionDecision {
	switch s.Struct.WallyBattleState {
	case 0, 1:
		s.Struct.WallyBattleState = 2
		s.Struct.WallyMovesState = 0
		return state.ActionDecision{Ready: true, Action: state.BActionUseMove, Target: s.GetOppositeBattler(battler)}
	case 2:
		s.Struct.WallyBattleState = 3
		s.Struct.WallyMovesState = 0
		return state.ActionDecision{Ready: true, Action: state.BActionUseMove, Target: s.GetOppositeBattler(battler)}
	case 3:
		s.Struct.WallyBattleState = 4
		s.Struct.WallyMovesState = 0
		return state.ActionDecision{Ready: true, Action: state.BActionWallyThrow}
	default:
		s.Struct.WallyBattleState = 5
		return state.ActionDecision{Ready: true, Action: state.BActionUseItem, Arg: uint16(constants.ItemPokeBall)}
	}
}

func (wa *WallyActor) ChooseMove(s *state.BattleState, battler constants.BattlerID) state.MoveDecision {
	return state.MoveDecision{
		Ready:    true,
		MoveSlot: 0,
		Target:   s.GetOppositeBattler(battler),
	}
}

func (wa *WallyActor) ChooseItem(_ *state.BattleState, _ constants.BattlerID) state.ItemDecision {
	return state.ItemDecision{Ready: true, ItemID: constants.ItemPokeBall}
}

func (wa *WallyActor) ChoosePokemon(_ *state.BattleState, _ constants.BattlerID, _ uint8, _ uint8) state.SwitchDecision {
	return state.SwitchDecision{Ready: true, PartyIndex: constants.PartySize}
}

func (wa *WallyActor) ChooseYesNo(_ *state.BattleState, _ constants.BattlerID) state.YesNoDecision {
	return state.YesNoDecision{Ready: true, Yes: false}
}

func (wa *WallyActor) OnSwitchIn(s *state.BattleState, battler constants.BattlerID, partyIndex uint16) {
	HandleSwitchInState(s, battler, partyIndex)
}

func (wa *WallyActor) OnExpUpdate(_ *state.BattleState, _ constants.BattlerID, _ uint8, _ uint32) state.ExpUpdateResult {
	return state.ExpUpdateResult{}
}

func (wa *WallyActor) OnEndBattle(_ *state.BattleState, _ constants.BattlerID, _ constants.BattleOutcome) {
}

// =========================================================================
// 6. ReplayActor (unifica recorded_player, recorded_opponent y recorded_partner)
// =========================================================================

// ReplayByteReader abstrae la lectura secuencial del stream de grabación por combatiente
// (PBH: RecordedBattle_GetBattlerAction en src/recorded_battle.c).
type ReplayByteReader interface {
	ReadBattlerAction(battler constants.BattlerID) (byte, bool)
}

// MemoryReplayStream implementa ReplayByteReader sobre un búfer en memoria por combatiente.
type MemoryReplayStream struct {
	Data [constants.MaxBattlersCount][]byte
	Pos  [constants.MaxBattlersCount]int
}

func (m *MemoryReplayStream) ReadBattlerAction(battler constants.BattlerID) (byte, bool) {
	if int(battler) >= len(m.Data) {
		return 0, false
	}
	idx := m.Pos[battler]
	if idx >= len(m.Data[battler]) {
		return 0, false
	}
	m.Pos[battler] = idx + 1
	return m.Data[battler][idx], true
}

// ReplayActor reproduce determinísticamente las decisiones grabadas de un combatiente
// (PBH: src/battle_controller_recorded_{player,opponent,partner}.c).
type ReplayActor struct {
	Stream ReplayByteReader
}

var _ state.Actor = (*ReplayActor)(nil)

func NewReplayActor(stream ReplayByteReader) *ReplayActor {
	return &ReplayActor{Stream: stream}
}

func (r *ReplayActor) IsAI() bool { return false }

func (r *ReplayActor) readByte(battler constants.BattlerID) (byte, bool) {
	if r.Stream == nil {
		return 0, false
	}
	return r.Stream.ReadBattlerAction(battler)
}

func (r *ReplayActor) ChooseAction(_ *state.BattleState, battler constants.BattlerID) state.ActionDecision {
	b, ok := r.readByte(battler)
	if !ok {
		return state.ActionDecision{Ready: true, Action: state.BActionRun}
	}
	return state.ActionDecision{Ready: true, Action: state.BattleAction(b)}
}

func (r *ReplayActor) ChooseMove(s *state.BattleState, battler constants.BattlerID) state.MoveDecision {
	slotByte, ok := r.readByte(battler)
	if !ok {
		return state.MoveDecision{Ready: true, MoveSlot: 0, Target: s.GetOppositeBattler(battler)}
	}
	targetByte, okT := r.readByte(battler)
	target := s.GetOppositeBattler(battler)
	if okT {
		target = constants.BattlerID(targetByte)
	}
	gimmick := slotByte&0x80 != 0
	return state.MoveDecision{
		Ready:           true,
		MoveSlot:        slotByte & 0x03,
		Target:          target,
		ActivateGimmick: gimmick,
	}
}

func (r *ReplayActor) ChooseItem(_ *state.BattleState, battler constants.BattlerID) state.ItemDecision {
	lo, ok1 := r.readByte(battler)
	hi, ok2 := r.readByte(battler)
	partyIdx, _ := r.readByte(battler)
	if !ok1 || !ok2 {
		return state.ItemDecision{Ready: true, Canceled: true}
	}
	item := constants.Item(uint16(lo) | (uint16(hi) << 8))
	return state.ItemDecision{Ready: true, ItemID: item, PartyIndex: partyIdx}
}

func (r *ReplayActor) ChoosePokemon(_ *state.BattleState, battler constants.BattlerID, _ uint8, _ uint8) state.SwitchDecision {
	idx, ok := r.readByte(battler)
	if !ok {
		return state.SwitchDecision{Ready: true, PartyIndex: constants.PartySize}
	}
	return state.SwitchDecision{Ready: true, PartyIndex: idx}
}

func (r *ReplayActor) ChooseYesNo(_ *state.BattleState, battler constants.BattlerID) state.YesNoDecision {
	b, ok := r.readByte(battler)
	return state.YesNoDecision{Ready: true, Yes: ok && b != 0}
}

func (r *ReplayActor) OnSwitchIn(s *state.BattleState, battler constants.BattlerID, partyIndex uint16) {
	HandleSwitchInState(s, battler, partyIndex)
}

func (r *ReplayActor) OnExpUpdate(s *state.BattleState, battler constants.BattlerID, partyIndex uint8, expDelta uint32) state.ExpUpdateResult {
	return HandleExpUpdate(s, battler, partyIndex, expDelta)
}

func (r *ReplayActor) OnEndBattle(_ *state.BattleState, _ constants.BattlerID, _ constants.BattleOutcome) {
}
