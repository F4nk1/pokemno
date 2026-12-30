// PBH Ref: include/test/battle.h, include/test/test_runner_battle.h, include/test_runner.h
// Arnés black-box para pruebas de combate (BattleTestType, IsMultibattleTest, ScriptedActor,
// registro de puntuaciones IA, SceneMatcher sobre battle/state.SliceEventSink y BattleScenario).
// --- cuidado revisar por ser implementacion de IA
package testutil

import (
	"testing"

	"github.com/F4nk1/pokemno/backend/internal/battle/actor"
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	"github.com/F4nk1/pokemno/backend/internal/battle/setup"
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// BattleTestType replica los 11 tipos de prueba de combate de include/test/battle.h:425-437.
type BattleTestType uint8

const (
	BattleTestSingles BattleTestType = iota
	BattleTestDoubles
	BattleTestWild
	BattleTestMulti
	BattleTestTwoVsOne
	BattleTestOneVsTwo
	BattleTestAISingles
	BattleTestAIDoubles
	BattleTestAIMulti
	BattleTestAITwoVsOne
	BattleTestAIOneVsTwo
)

// IsMultibattleTest indica si el escenario corresponde a un combate múltiple/2v1/1v2
// (PBH: IsMultibattleTest en include/test/test_runner_battle.h).
func IsMultibattleTest(kind BattleTestType) bool {
	switch kind {
	case BattleTestMulti,
		BattleTestTwoVsOne,
		BattleTestOneVsTwo,
		BattleTestAIMulti,
		BattleTestAITwoVsOne,
		BattleTestAIOneVsTwo:
		return true
	default:
		return false
	}
}

// ScoreTieResolution replica enum ScoreTieResolution de include/test/battle.h:572-579.
type ScoreTieResolution uint8

const (
	ScoreTieNone ScoreTieResolution = iota
	ScoreTieLo
	ScoreTieHi
	ScoreTieRandom
	ScoreTieChosen
)

// TargetTieResolution replica enum TargetTieResolution de include/test/battle.h:581-588.
type TargetTieResolution uint8

const (
	TargetTieNone TargetTieResolution = iota
	TargetTieLo
	TargetTieHi
	TargetTieRandom
	TargetTieChosen
)

// AILogLine registra un ajuste o asignación de puntuación IA para diagnóstico en pruebas
// (PBH: struct AILogLine en include/test/battle.h:565-570).
type AILogLine struct {
	File  string
	Line  uint16
	IsSet bool
	Score int16
}

// TurnAction describe la acción programada para un combatiente en un turno del escenario WHEN.
type TurnAction struct {
	Action          bstate.BattleAction
	Move            constants.Move // si != MoveNone, busca el slot automáticamente
	MoveSlot        uint8
	Target          constants.BattlerID
	ExplicitTarget  bool
	PartyIndex      uint8
	ItemID          constants.Item
	ActivateGimmick bool
}

// ActionMove crea una acción de usar movimiento en el turno.
func ActionMove(move constants.Move) TurnAction {
	return TurnAction{Action: bstate.BActionUseMove, Move: move}
}

// ActionMoveTarget crea una acción de usar movimiento apuntando a target.
func ActionMoveTarget(move constants.Move, target constants.BattlerID) TurnAction {
	return TurnAction{Action: bstate.BActionUseMove, Move: move, Target: target, ExplicitTarget: true}
}

// ActionSwitch crea una acción de cambio a partyIndex.
func ActionSwitch(partyIndex uint8) TurnAction {
	return TurnAction{Action: bstate.BActionSwitch, PartyIndex: partyIndex}
}

// ActionUseItem crea una acción de usar objeto de la mochila.
func ActionUseItem(item constants.Item, partyIndex uint8) TurnAction {
	return TurnAction{Action: bstate.BActionUseItem, ItemID: item, PartyIndex: partyIndex}
}

// ActionRun crea una acción de huida.
func ActionRun() TurnAction {
	return TurnAction{Action: bstate.BActionRun}
}

// ScriptedActor implementa battle/state.Actor reproduciendo una secuencia de TurnAction
// para pruebas deterministas sin bloqueo de entrada humana.
type ScriptedActor struct {
	Turns          []TurnAction
	ForcedSwitches []uint8
	Cursor         int
	SwitchCursor   int
	ChosenMoves    []constants.Move
	ChosenSwitches []uint8
	EndOutcome     constants.BattleOutcome
}

// Verificación en tiempo de compilación contra battle/state.Actor.
var _ bstate.Actor = (*ScriptedActor)(nil)

// NewScriptedActor crea un actor con una lista ordenada de acciones por turno.
func NewScriptedActor(turns ...TurnAction) *ScriptedActor {
	return &ScriptedActor{Turns: turns}
}

func (a *ScriptedActor) currentTurn() TurnAction {
	if len(a.Turns) == 0 {
		return TurnAction{Action: bstate.BActionUseMove, MoveSlot: 0}
	}
	idx := a.Cursor
	if idx >= len(a.Turns) {
		idx = len(a.Turns) - 1
	}
	return a.Turns[idx]
}

// IsAI devuelve false para simular decisiones del lado controlado por el guion de prueba.
func (a *ScriptedActor) IsAI() bool { return false }

// ChooseAction devuelve la acción programada para el turno actual.
func (a *ScriptedActor) ChooseAction(s *bstate.BattleState, battler constants.BattlerID) bstate.ActionDecision {
	act := a.currentTurn()
	action := act.Action
	if action == 0 && act.Move != constants.MoveNone {
		action = bstate.BActionUseMove
	}
	if action == bstate.BActionUseMove {
		return bstate.ActionDecision{Ready: true, Action: bstate.BActionUseMove}
	}
	a.Cursor++
	return bstate.ActionDecision{Ready: true, Action: action, Target: act.Target}
}

// ChooseMove selecciona el slot del movimiento programado y avanza el cursor de turnos.
func (a *ScriptedActor) ChooseMove(s *bstate.BattleState, battler constants.BattlerID) bstate.MoveDecision {
	act := a.currentTurn()
	a.Cursor++
	slot := act.MoveSlot
	if act.Move != constants.MoveNone && s != nil {
		for i := uint8(0); i < constants.MaxMonMoves; i++ {
			if s.BattleMons[battler].Moves[i] == act.Move {
				slot = i
				break
			}
		}
	}
	target := act.Target
	if !act.ExplicitTarget && s != nil {
		target = s.GetBattlerAtPosition(constants.BPositionOpponentLeft)
		if s.GetBattlerSide(battler) == constants.BSideOpponent {
			target = s.GetBattlerAtPosition(constants.BPositionPlayerLeft)
		}
	}
	if s != nil {
		a.ChosenMoves = append(a.ChosenMoves, s.BattleMons[battler].Moves[slot])
	}
	return bstate.MoveDecision{
		Ready:           true,
		MoveSlot:        slot,
		Target:          target,
		ActivateGimmick: act.ActivateGimmick,
	}
}

// ChooseItem devuelve el objeto programado para el turno.
func (a *ScriptedActor) ChooseItem(s *bstate.BattleState, battler constants.BattlerID) bstate.ItemDecision {
	act := a.currentTurn()
	return bstate.ItemDecision{Ready: true, ItemID: act.ItemID, PartyIndex: act.PartyIndex}
}

// ChoosePokemon selecciona el índice de cambio programado (o el siguiente Pokémon sano).
func (a *ScriptedActor) ChoosePokemon(s *bstate.BattleState, battler constants.BattlerID, caseID uint8, slotID uint8) bstate.SwitchDecision {
	if a.SwitchCursor < len(a.ForcedSwitches) {
		idx := a.ForcedSwitches[a.SwitchCursor]
		a.SwitchCursor++
		a.ChosenSwitches = append(a.ChosenSwitches, idx)
		return bstate.SwitchDecision{Ready: true, PartyIndex: idx}
	}
	if s != nil {
		side := s.GetBattlerSide(battler)
		party := s.GetSideParty(side)
		if party != nil {
			for i := uint8(0); i < constants.PartySize; i++ {
				if uint16(i) != s.BattlerPartyIndexes[battler] && actor.IsValidForBattle(&party[i]) {
					a.ChosenSwitches = append(a.ChosenSwitches, i)
					return bstate.SwitchDecision{Ready: true, PartyIndex: i}
				}
			}
		}
	}
	return bstate.SwitchDecision{Ready: true, Canceled: true}
}

// ChooseYesNo acepta por defecto en pruebas automatizadas.
func (a *ScriptedActor) ChooseYesNo(s *bstate.BattleState, battler constants.BattlerID) bstate.YesNoDecision {
	return bstate.YesNoDecision{Ready: true, Yes: true}
}

// OnSwitchIn no requiere estado adicional.
func (a *ScriptedActor) OnSwitchIn(s *bstate.BattleState, battler constants.BattlerID, partyIndex uint16) {
}

// OnExpUpdate devuelve un resultado vacío por defecto.
func (a *ScriptedActor) OnExpUpdate(s *bstate.BattleState, battler constants.BattlerID, partyIndex uint8, expDelta uint32) bstate.ExpUpdateResult {
	return bstate.ExpUpdateResult{}
}

// OnEndBattle registra el resultado final del combate.
func (a *ScriptedActor) OnEndBattle(s *bstate.BattleState, battler constants.BattlerID, outcome constants.BattleOutcome) {
	a.EndOutcome = outcome
}

// SceneMatcher evalúa expectativas ordenadas sobre los eventos emitidos en SliceEventSink
// replicando la semántica de SCENE (ABILITY_POPUP, ANIMATION, HP_BAR, STATUS_ICON, MESSAGE, NOT, ONE_OF).
type SceneMatcher struct {
	Events []bstate.BattleEvent
	Cursor int
}

// NewSceneMatcher crea un verificador sobre sink.
func NewSceneMatcher(sink *bstate.SliceEventSink) *SceneMatcher {
	if sink == nil {
		return &SceneMatcher{}
	}
	return &SceneMatcher{Events: sink.Events}
}

// EventPredicate determina si un BattleEvent coincide con una expectativa de SCENE.
type EventPredicate func(ev bstate.BattleEvent) bool

// Expect avanza el cursor hasta el primer evento que cumple pred o falla el test.
func (m *SceneMatcher) Expect(t testing.TB, desc string, pred EventPredicate) bstate.BattleEvent {
	t.Helper()
	for i := m.Cursor; i < len(m.Events); i++ {
		if pred(m.Events[i]) {
			m.Cursor = i + 1
			return m.Events[i]
		}
	}
	t.Fatalf("SCENE expectation failed (cursor=%d/%d): %s", m.Cursor, len(m.Events), desc)
	return bstate.BattleEvent{}
}

// ExpectAbilityPopup comprueba EventAbilityPopup para battler y ability.
func (m *SceneMatcher) ExpectAbilityPopup(t testing.TB, battler constants.BattlerID, ability constants.Ability) bstate.BattleEvent {
	t.Helper()
	return m.Expect(t, "ABILITY_POPUP", func(ev bstate.BattleEvent) bool {
		return ev.Kind == bstate.EventAbilityPopup && ev.Battler == battler && (ability == constants.AbilityNone || ev.Ability == ability)
	})
}

// ExpectMoveAnimation comprueba EventMoveAnimation para battler y move.
func (m *SceneMatcher) ExpectMoveAnimation(t testing.TB, battler constants.BattlerID, move constants.Move) bstate.BattleEvent {
	t.Helper()
	return m.Expect(t, "ANIMATION(move)", func(ev bstate.BattleEvent) bool {
		return ev.Kind == bstate.EventMoveAnimation && ev.Battler == battler && ev.Move == move
	})
}

// ExpectHPUpdate comprueba EventHPUpdate sobre battler y devuelve el evento.
func (m *SceneMatcher) ExpectHPUpdate(t testing.TB, battler constants.BattlerID) bstate.BattleEvent {
	t.Helper()
	return m.Expect(t, "HP_BAR", func(ev bstate.BattleEvent) bool {
		return ev.Kind == bstate.EventHPUpdate && ev.Battler == battler
	})
}

// ExpectStatusIcon comprueba EventStatusUpdate sobre battler con máscara statusMask.
func (m *SceneMatcher) ExpectStatusIcon(t testing.TB, battler constants.BattlerID, statusMask constants.Status1) bstate.BattleEvent {
	t.Helper()
	return m.Expect(t, "STATUS_ICON", func(ev bstate.BattleEvent) bool {
		return ev.Kind == bstate.EventStatusUpdate && ev.Battler == battler && (ev.Status&statusMask) != 0
	})
}

// ExpectNoneOf falla si alguno de los predicados prohibidos aparece en el resto de la escena (PBH: NOT / NONE_OF).
func (m *SceneMatcher) ExpectNoneOf(t testing.TB, desc string, preds ...EventPredicate) {
	t.Helper()
	for i := m.Cursor; i < len(m.Events); i++ {
		for _, p := range preds {
			if p(m.Events[i]) {
				t.Fatalf("SCENE NONE_OF violated at event %d (%s): %+v", i, desc, m.Events[i])
			}
		}
	}
}

// ExpectOneOf avanza el cursor al primer evento que satisfaga cualquiera de los predicados (PBH: ONE_OF).
func (m *SceneMatcher) ExpectOneOf(t testing.TB, desc string, preds ...EventPredicate) bstate.BattleEvent {
	t.Helper()
	return m.Expect(t, "ONE_OF("+desc+")", func(ev bstate.BattleEvent) bool {
		for _, p := range preds {
			if p(ev) {
				return true
			}
		}
		return false
	})
}

// BattleScenario construye y ejecuta una sesión completa de combate con actores guionizados o IA.
type BattleScenario struct {
	Type        BattleTestType
	Snap        *catalog.CatalogSnapshot
	RNG         *rng.RNG
	Hook        *RiggedRNGHook
	BattleCfg   config.BattleConfig
	AICfg       config.AIConfig
	ItemCfg     config.ItemConfig
	PlayerParty [constants.PartySize]entity.Pokemon
	EnemyParty  [constants.PartySize]entity.Pokemon
	PlayerCount int
	EnemyCount  int
	PlayerBag   *bag.Bag
	Actors      [constants.MaxBattlersCount]bstate.Actor
	Sink        *bstate.SliceEventSink
	Session     *setup.BattleSession
	AILogs      []AILogLine
}

// NewBattleScenario prepara un escenario de combate con defaults deterministas de PBH.
func NewBattleScenario(kind BattleTestType, snap *catalog.CatalogSnapshot, seed uint32) *BattleScenario {
	hook := NewBattleDefaultRNGHook()
	r := rng.New(seed)
	r.Hook = hook
	return &BattleScenario{
		Type:      kind,
		Snap:      snap,
		RNG:       r,
		Hook:      hook,
		BattleCfg: config.TestBattleConfig(),
		AICfg:     config.DefaultAIConfig(),
		ItemCfg:   config.DefaultItemConfig(),
		PlayerBag: &bag.Bag{},
		Sink:      &bstate.SliceEventSink{},
	}
}

// AddPlayerMon añade un Pokémon al equipo del jugador en GIVEN.
func (sc *BattleScenario) AddPlayerMon(mon entity.Pokemon) *BattleScenario {
	if sc.PlayerCount < constants.PartySize {
		sc.PlayerParty[sc.PlayerCount] = mon
		sc.PlayerCount++
	}
	return sc
}

// AddEnemyMon añade un Pokémon al equipo rival en GIVEN.
func (sc *BattleScenario) AddEnemyMon(mon entity.Pokemon) *BattleScenario {
	if sc.EnemyCount < constants.PartySize {
		sc.EnemyParty[sc.EnemyCount] = mon
		sc.EnemyCount++
	}
	return sc
}

// SetActor asigna un Actor concreto (ScriptedActor, AIActor, WildActor) a battler.
func (sc *BattleScenario) SetActor(battler constants.BattlerID, a bstate.Actor) *BattleScenario {
	if int(battler) < len(sc.Actors) {
		sc.Actors[battler] = a
	}
	return sc
}

// Build instancia BattleSession, aplica flags de tipo de combate y conecta los actores.
func (sc *BattleScenario) Build() *setup.BattleSession {
	bs := setup.NewBattleSession(setup.SessionOptions{
		RNG:         sc.RNG,
		Snap:        sc.Snap,
		BattleCfg:   sc.BattleCfg,
		AICfg:       sc.AICfg,
		ItemCfg:     sc.ItemCfg,
		PlayerParty: &sc.PlayerParty,
		EnemyParty:  &sc.EnemyParty,
		PlayerBag:   sc.PlayerBag,
		Events:      sc.Sink,
	})
	switch sc.Type {
	case BattleTestDoubles, BattleTestAIDoubles:
		bs.State.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeDouble
	case BattleTestWild:
		bs.State.BattleTypeFlags = 0
	case BattleTestMulti, BattleTestAIMulti:
		bs.State.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeDouble | constants.BattleTypeMulti | constants.BattleTypeTwoOpponents | constants.BattleTypeIngamePartner
	case BattleTestTwoVsOne, BattleTestAITwoVsOne:
		bs.State.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeDouble | constants.BattleTypeIngamePartner
	case BattleTestOneVsTwo, BattleTestAIOneVsTwo:
		bs.State.BattleTypeFlags = constants.BattleTypeTrainer | constants.BattleTypeDouble | constants.BattleTypeTwoOpponents
	default:
		bs.State.BattleTypeFlags = constants.BattleTypeTrainer
	}
	bs.InitBattlers()
	for b := constants.BattlerID(0); uint8(b) < bs.State.BattlersCount; b++ {
		if sc.Actors[b] != nil {
			bs.State.Actors[b] = sc.Actors[b]
		} else if bs.State.GetBattlerSide(b) == constants.BSideOpponent {
			if sc.Type == BattleTestWild {
				bs.State.Actors[b] = actor.NewWildActor()
			} else {
				bs.State.Actors[b] = actor.NewAIActor(bs.AI, false)
			}
		} else {
			bs.State.Actors[b] = NewScriptedActor()
		}
	}
	sc.Session = bs
	return bs
}

// Run inicia el combate y avanza hasta maxSteps o finalización/espera de entrada.
func (sc *BattleScenario) Run(maxSteps int) engine.StepResult {
	if sc.Session == nil {
		sc.Build()
	}
	sc.Session.Engine.StartBattle()
	return sc.Session.Engine.RunUntilInputOrEnd(maxSteps)
}

// Scene devuelve un SceneMatcher sobre todos los eventos emitidos hasta el momento.
func (sc *BattleScenario) Scene() *SceneMatcher {
	return NewSceneMatcher(sc.Sink)
}
