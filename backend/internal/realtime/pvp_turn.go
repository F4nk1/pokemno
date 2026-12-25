package realtime

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
)

// PvpTurnResult summarizes the synchronized turn outcome for both PvP players.
type PvpTurnResult struct {
	EventsA  []battle.Event
	EventsB  []battle.Event
	OutcomeA string // "ongoing" | "won" | "lost"
	OutcomeB string
}

// ResolveForcedSwitch applies a forced replacement switch for either side of a PvP match.
func (m *PvpMatch) ResolveForcedSwitch(cat *gamedata.Catalog, isA bool, newIdx int) (evA, evB []battle.Event) {
	if isA {
		if m.ActiveA >= 0 && m.ActiveA < len(m.PartyA) && m.PartyA[m.ActiveA] != nil {
			m.PartyA[m.ActiveA].ClearSwitchVolatiles()
		}
		m.ActiveA = newIdx
		m.NeedsSwitchA = false
		monA, monB := m.PartyA[m.ActiveA], m.PartyB[m.ActiveB]
		evA = append(evA, battle.Event{Kind: "switch", Side: "player", Text: "¡Adelante, " + monA.EffectiveName() + "!"})
		evB = append(evB, battle.Event{Kind: "switch", Side: "opponent", Text: m.PlayerA.Username + " sacó a " + monA.EffectiveName() + "."})
		ab := battle.ApplySwitchInHazardsAndAbilities(cat, m.Field, monA, monB, "player", "opponent")
		evA = append(evA, ab...)
		evB = append(evB, battle.MirrorEvents(ab)...)
	} else {
		if m.ActiveB >= 0 && m.ActiveB < len(m.PartyB) && m.PartyB[m.ActiveB] != nil {
			m.PartyB[m.ActiveB].ClearSwitchVolatiles()
		}
		m.ActiveB = newIdx
		m.NeedsSwitchB = false
		monA, monB := m.PartyA[m.ActiveA], m.PartyB[m.ActiveB]
		evB = append(evB, battle.Event{Kind: "switch", Side: "player", Text: "¡Adelante, " + monB.EffectiveName() + "!"})
		evA = append(evA, battle.Event{Kind: "switch", Side: "opponent", Text: m.PlayerB.Username + " sacó a " + monB.EffectiveName() + "."})
		ab := battle.ApplySwitchInHazardsAndAbilities(cat, m.Field, monB, monA, "opponent", "player")
		evA = append(evA, ab...)
		evB = append(evB, battle.MirrorEvents(ab)...)
	}
	m.TurnStartedAt = time.Now()
	return evA, evB
}

// ResolveSimultaneousTurn executes both committed PvP actions (switches, Mega Evolutions, move order,
// end-of-turn effects, field ticks, and KO/forced-switch checks). Caller must hold m.Mu.
func (m *PvpMatch) ResolveSimultaneousTurn(cat *gamedata.Catalog, aAct, bAct *PvpAction, megaEnabled bool, rng *rand.Rand) PvpTurnResult {
	var evA, evB []battle.Event

	monA, monB := m.PartyA[m.ActiveA], m.PartyB[m.ActiveB]
	monA.ClearTurnVolatiles()
	monB.ClearTurnVolatiles()
	if m.Field != nil {
		m.Field.PlayerParty = m.PartyA
		m.Field.OpponentParty = m.PartyB
	}

	if aAct.Kind == "switch" {
		for i, cm := range m.PartyA {
			if cm.ID == aAct.SwitchID && cm.HP > 0 {
				monA.ClearSwitchVolatiles()
				m.ActiveA = i
				monA = cm
				evA = append(evA, battle.Event{Kind: "switch", Side: "player", Text: "¡Adelante, " + monA.EffectiveName() + "!"})
				evB = append(evB, battle.Event{Kind: "switch", Side: "opponent", Text: m.PlayerA.Username + " sacó a " + monA.EffectiveName() + "."})
				ab := battle.ApplySwitchInHazardsAndAbilities(cat, m.Field, monA, monB, "player", "opponent")
				evA = append(evA, ab...)
				evB = append(evB, battle.MirrorEvents(ab)...)
				break
			}
		}
	}
	if bAct.Kind == "switch" {
		for i, cm := range m.PartyB {
			if cm.ID == bAct.SwitchID && cm.HP > 0 {
				monB.ClearSwitchVolatiles()
				m.ActiveB = i
				monB = cm
				evB = append(evB, battle.Event{Kind: "switch", Side: "player", Text: "¡Adelante, " + monB.EffectiveName() + "!"})
				evA = append(evA, battle.Event{Kind: "switch", Side: "opponent", Text: m.PlayerB.Username + " sacó a " + monB.EffectiveName() + "."})
				ab := battle.ApplySwitchInHazardsAndAbilities(cat, m.Field, monB, monA, "opponent", "player")
				evA = append(evA, ab...)
				evB = append(evB, battle.MirrorEvents(ab)...)
				break
			}
		}
	}

	if aAct.Kind == "move" && aAct.MegaEvolve && megaEnabled && !m.MegaUsedA {
		if mega := monA.CanMegaEvolve(); mega != nil {
			monA.ApplyMega(mega, cat)
			m.MegaUsedA = true
			txt := fmt.Sprintf("¡%s megaevolucionó en %s!", monA.Nickname, monA.EffectiveName())
			evA = append(evA, battle.Event{Kind: "mega_evolve", Side: "player", Text: txt})
			evB = append(evB, battle.Event{Kind: "mega_evolve", Side: "opponent", Text: txt})
		}
	}
	if bAct.Kind == "move" && bAct.MegaEvolve && megaEnabled && !m.MegaUsedB {
		if mega := monB.CanMegaEvolve(); mega != nil {
			monB.ApplyMega(mega, cat)
			m.MegaUsedB = true
			txt := fmt.Sprintf("¡%s megaevolucionó en %s!", monB.Nickname, monB.EffectiveName())
			evB = append(evB, battle.Event{Kind: "mega_evolve", Side: "player", Text: txt})
			evA = append(evA, battle.Event{Kind: "mega_evolve", Side: "opponent", Text: txt})
		}
	}

	pickMove := func(atk *battle.Combatant, act *PvpAction) gamedata.Move {
		mv, errMsg := battle.ResolveTurnMove(cat, atk, act.MoveSlot)
		if errMsg != "" {
			return battle.StruggleMove(cat)
		}
		return mv
	}

	previewMove := func(atk *battle.Combatant, act *PvpAction) gamedata.Move {
		if atk.ChargingMoveID != "" {
			return cat.Moves[atk.ChargingMoveID]
		}
		if atk.EncoreTurns > 0 && atk.EncoreMoveID != "" {
			return cat.Moves[atk.EncoreMoveID]
		}
		if atk.HasAnyPP() && act.MoveSlot >= 0 && act.MoveSlot < len(atk.Moves) {
			return cat.Moves[atk.Moves[act.MoveSlot].MoveID]
		}
		return battle.StruggleMove(cat)
	}

	runMove := func(atk, def *battle.Combatant, act *PvpAction, atkIsA bool) {
		if act.Kind != "move" || atk.HP <= 0 || def.HP <= 0 {
			return
		}
		mv := pickMove(atk, act)
		atkSide, defSide := "opponent", "player"
		if atkIsA {
			atkSide, defSide = "player", "opponent"
		}
		raw := battle.ExecuteMoveTurnWithField(cat, m.Field, atk, def, atkSide, defSide, mv, rng)
		evA = append(evA, raw...)
		evB = append(evB, battle.MirrorEvents(raw)...)
	}

	aGoesFirst := true
	if aAct.Kind == "move" && bAct.Kind == "move" {
		mvA := previewMove(monA, aAct)
		mvB := previewMove(monB, bAct)
		aGoesFirst = battle.PlayerGoesFirstWithField(cat, m.Field, monA, monB, mvA, mvB, rng)
	}
	if aGoesFirst {
		runMove(monA, monB, aAct, true)
		runMove(monB, monA, bAct, false)
	} else {
		runMove(monB, monA, bAct, false)
		runMove(monA, monB, aAct, true)
	}

	if monA.HP > 0 && monB.HP > 0 {
		rawA := battle.ApplyEndOfTurnEffects(cat, monA, monB, "player", "opponent")
		evA = append(evA, rawA...)
		evB = append(evB, battle.MirrorEvents(rawA)...)
	}
	if monB.HP > 0 && monA.HP > 0 {
		rawB := battle.ApplyEndOfTurnEffects(cat, monB, monA, "player", "opponent")
		evB = append(evB, rawB...)
		evA = append(evA, battle.MirrorEvents(rawB)...)
	}
	if fEvs := battle.TickFieldEndOfTurn(m.Field, monA, monB); len(fEvs) > 0 {
		evA = append(evA, fEvs...)
		evB = append(evB, battle.MirrorEvents(fEvs)...)
	}

	outA, outB := "ongoing", "ongoing"
	if monA.HP == 0 {
		if m.NextAliveIndex(m.PartyA, m.ActiveA) < 0 {
			outA, outB = "lost", "won"
		} else {
			m.NeedsSwitchA = true
			evA = append(evA, battle.Event{Kind: "switch_prompt", Side: "player", Text: "¡" + monA.EffectiveName() + " se debilitó! Elige tu relevo."})
			evB = append(evB, battle.Event{Kind: "faint", Side: "opponent", Text: "¡" + monA.EffectiveName() + " rival se debilitó!"})
		}
	}
	if monB.HP == 0 {
		if m.NextAliveIndex(m.PartyB, m.ActiveB) < 0 {
			outA, outB = "won", "lost"
		} else if outA == "ongoing" {
			m.NeedsSwitchB = true
			evB = append(evB, battle.Event{Kind: "switch_prompt", Side: "player", Text: "¡" + monB.EffectiveName() + " se debilitó! Elige tu relevo."})
			evA = append(evA, battle.Event{Kind: "faint", Side: "opponent", Text: "¡" + monB.EffectiveName() + " rival se debilitó!"})
		}
	}
	if outA == "ongoing" && !m.NeedsSwitchA && monA.PendingPivot && monA.HP > 0 {
		monA.PendingPivot = false
		if m.NextAliveIndex(m.PartyA, m.ActiveA) >= 0 {
			m.NeedsSwitchA = true
			evA = append(evA, battle.Event{Kind: "switch_prompt", Side: "player", Text: "¡" + monA.EffectiveName() + " regresó! Elige tu relevo."})
		}
	}
	if outB == "ongoing" && !m.NeedsSwitchB && monB.PendingPivot && monB.HP > 0 {
		monB.PendingPivot = false
		if m.NextAliveIndex(m.PartyB, m.ActiveB) >= 0 {
			m.NeedsSwitchB = true
			evB = append(evB, battle.Event{Kind: "switch_prompt", Side: "player", Text: "¡" + monB.EffectiveName() + " regresó! Elige tu relevo."})
		}
	}
	m.Turn++
	m.TurnStartedAt = time.Now()
	return PvpTurnResult{EventsA: evA, EventsB: evB, OutcomeA: outA, OutcomeB: outB}
}
