// PBH Ref: include/battle_gimmick.h, src/battle_gimmick.c, src/data/gimmicks.h
// Nota de portado: los sprites/indicadores GBA de battle_gimmick.c y graphics/gimmicks.h pertenecen al cliente y se omiten;
// aquí se porta el despacho autoritativo completo de gimmicks (Mega, Ultra Burst, Z-Move, Dynamax, Terastal).
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// AssignUsableGimmicks rellena Struct.Gimmick.UsableGimmick para cada combatiente activo
// (PBH: AssignUsableGimmicks en src/battle_gimmick.c:19-33).
func (e *Engine) AssignUsableGimmicks() {
	s := e.S
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		s.Struct.Gimmick.UsableGimmick[b] = state.GimmickNone
		for g := state.Gimmick(0); g < state.GimmicksCount; g++ {
			if e.CanActivateGimmick(b, g) {
				s.Struct.Gimmick.UsableGimmick[b] = g
				break
			}
		}
	}
}

// CanActivateGimmick despacha la comprobación específica de cada gimmick (PBH: CanActivateGimmick + gGimmicksInfo).
func (e *Engine) CanActivateGimmick(battler constants.BattlerID, gimmick state.Gimmick) bool {
	switch gimmick {
	case state.GimmickMega:
		return e.CanMegaEvolve(battler)
	case state.GimmickUltraBurst:
		return e.CanUltraBurst(battler)
	case state.GimmickZMove:
		return e.CanUseZMove(battler)
	case state.GimmickDynamax:
		return e.CanDynamax(battler)
	case state.GimmickTera:
		return e.CanTerastallize(battler)
	default:
		return false
	}
}

// ActivateGimmick ejecuta la activación del gimmick elegido para battler (PBH: gGimmicksInfo[gimmick].ActivateGimmick).
func (e *Engine) ActivateGimmick(battler constants.BattlerID, gimmick state.Gimmick) {
	switch gimmick {
	case state.GimmickMega:
		e.ActivateMegaEvolution(battler)
	case state.GimmickUltraBurst:
		e.ActivateUltraBurst(battler)
	case state.GimmickZMove:
		e.ActivateZMove(battler)
	case state.GimmickDynamax:
		e.ActivateDynamax(battler)
	case state.GimmickTera:
		e.ActivateTera(battler)
	}
}

// IsGimmickSelected indica si battler seleccionó gimmick para activarlo en este turno
// (PBH: IsGimmickSelected en src/battle_gimmick.c:42-50; en servidor equivale a ToActivate & (1<<battler)).
func (e *Engine) IsGimmickSelected(battler constants.BattlerID, gimmick state.Gimmick) bool {
	g := &e.S.Struct.Gimmick
	return (g.ToActivate&(1<<battler)) != 0 && g.UsableGimmick[battler] == gimmick
}

// SetActiveGimmick registra el gimmick activo del miembro del equipo en campo (PBH: SetActiveGimmick).
func (e *Engine) SetActiveGimmick(battler constants.BattlerID, gimmick state.Gimmick) {
	s := e.S
	side := s.GetBattlerSide(battler)
	partyIdx := s.BattlerPartyIndexes[battler]
	if side < constants.NumBattleSides && partyIdx < constants.PartySize {
		s.Struct.Gimmick.ActiveGimmick[side][partyIdx] = gimmick
	}
}

// GetActiveGimmick devuelve el gimmick activo actual del combatiente (PBH: GetActiveGimmick).
func (e *Engine) GetActiveGimmick(battler constants.BattlerID) state.Gimmick {
	s := e.S
	side := s.GetBattlerSide(battler)
	partyIdx := s.BattlerPartyIndexes[battler]
	if side < constants.NumBattleSides && partyIdx < constants.PartySize {
		return s.Struct.Gimmick.ActiveGimmick[side][partyIdx]
	}
	return state.GimmickNone
}

// ShouldTrainerBattlerUseGimmick comprueba si el combatiente puede usar un gimmick no restrictivo (Tera / Dynamax)
// (PBH: ShouldTrainerBattlerUseGimmick en src/battle_gimmick.c:65-86).
func (e *Engine) ShouldTrainerBattlerUseGimmick(battler constants.BattlerID, gimmick state.Gimmick) bool {
	s := e.S
	if s.IsOnPlayerSide(battler) && !((s.BattleTypeFlags&constants.BattleTypeMulti) != 0 && s.GetBattlerPosition(battler) == constants.BPositionPlayerRight) {
		return true
	}
	partyIdx := s.BattlerPartyIndexes[battler]
	if gimmick == state.GimmickTera && (s.Struct.OpponentMonCanTera&(1<<partyIdx)) != 0 {
		return true
	}
	if gimmick == state.GimmickDynamax && (s.Struct.OpponentMonCanDynamax&(1<<partyIdx)) != 0 {
		return true
	}
	return false
}

// HasTrainerUsedGimmick indica si el entrenador (o su compañero del mismo entrenador / Dynamax en dobles) ya usó gimmick
// (PBH: HasTrainerUsedGimmick en src/battle_gimmick.c:89-101).
func (e *Engine) HasTrainerUsedGimmick(battler constants.BattlerID, gimmick state.Gimmick) bool {
	s := e.S
	g := &s.Struct.Gimmick
	if s.IsDoubleBattle() && (e.IsPartnerMonFromSameTrainer(battler) || gimmick == state.GimmickDynamax) {
		partner := constants.BattlePartner(battler)
		if g.Activated[partner][gimmick] ||
			((g.ToActivate&(1<<partner)) != 0 && g.UsableGimmick[partner] == gimmick) {
			return true
		}
	}
	return g.Activated[battler][gimmick]
}

// SetGimmickAsActivated marca gimmick como ya utilizado por el entrenador (y su compañero si aplica)
// (PBH: SetGimmickAsActivated en src/battle_gimmick.c:104-109).
func (e *Engine) SetGimmickAsActivated(battler constants.BattlerID, gimmick state.Gimmick) {
	s := e.S
	s.Struct.Gimmick.Activated[battler][gimmick] = true
	if s.IsDoubleBattle() && (e.IsPartnerMonFromSameTrainer(battler) || gimmick == state.GimmickDynamax) {
		s.Struct.Gimmick.Activated[constants.BattlePartner(battler)][gimmick] = true
	}
}
