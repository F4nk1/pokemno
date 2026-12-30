// PBH Ref: src/contest_ai.c, include/contest_ai.h, data/contest_ai_scripts.s
// Traducción directa en Go puro de los 7 scripts activos de IA de Concursos
// (AI_CheckBadMove, AI_CheckCombo, AI_CheckBoring, AI_CheckExcitement, AI_CheckOrder,
// AI_CheckGoodMove, AI_Erratic) y del motor de puntuación/desempate ContestAI_GetActionToUse.
//
// Fixes documentados de bugs/UB reales de PBH aplicados:
//   - src/contest_ai.c:1636,1648 (#ifdef UBFIX): if_random_less_than / if_random_greater_than
//     comparaban contra eContestAI.vars[threshold] (lectura OOB en s16[3]) en lugar de threshold.
//   - src/contest_ai.c:1735-1750 (#ifdef BUGFIX): check_user_has_move compara GetMoveContestEffect(move)
//     contra el ID de efecto recibido desde AI_CheckGoodMove.
//   - data/contest_ai_scripts.s:437 (#ifdef BUGFIX): AI_CGM_BetterWhenAudienceExcited_1stUp
//     penaliza en el 1er turno (appealNumber == 0), no cuando appealNumber != 0.
//   - data/contest_ai_scripts.s:542-576 (#ifdef BUGFIX): AI_CGM_TargetMonWithJudgesAttention
//     salta si el rival NO inició combo (if_not_used_combo_starter), no si sí lo inició.
//
// --- cuidado revisar por ser implementacion de IA
package contest

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// ContestAIState almacena las puntuaciones y el contexto temporal de evaluación de la IA
// (PBH: struct ContestAIInfo en include/contest.h:218-234).
type ContestAIState struct {
	ContestantID uint8
	AIFlags      constants.ContestAIFlag
	MoveScores   [constants.MaxMonMoves]uint8
}

// ContestAIReset inicializa las puntuaciones de los 4 movimientos a 100
// (PBH: ContestAI_ResetAI en src/contest_ai.c:292-304).
func (m *ContestManager) ContestAIReset(contestantID uint8) ContestAIState {
	ai := ContestAIState{
		ContestantID: contestantID,
		MoveScores:   [constants.MaxMonMoves]uint8{100, 100, 100, 100},
	}
	if m != nil && m.State != nil && int(contestantID) < constants.ContestantCount {
		ai.AIFlags = m.State.Run.Contestants[contestantID].AIFlags
	}
	return ai
}

// ContestAIGetActionToUse evalúa todos los flags activos de IA sobre los 4 movimientos y
// elige aleatoriamente entre los movimientos empatados con la puntuación máxima
// (PBH: ContestAI_GetActionToUse en src/contest_ai.c:306-336).
func (m *ContestManager) ContestAIGetActionToUse(ai *ContestAIState) uint8 {
	if m == nil || m.State == nil || ai == nil {
		return 0
	}
	flags := ai.AIFlags
	for bit := uint(0); flags != 0 && bit < 32; bit++ {
		if (flags & 1) != 0 {
			m.runContestAIScript(ai, constants.ContestAIFlag(1<<bit))
		}
		flags >>= 1
	}

	// Elección aleatoria exacta PBH entre empatados al máximo.
	// Salvaguarda determinista si todos los movimientos son MoveNone (puntuación 0).
	for {
		moveIdx := uint8(m.mainRNG().Random() % constants.MaxMonMoves)
		score := ai.MoveScores[moveIdx]
		highest := true
		for i := 0; i < constants.MaxMonMoves; i++ {
			if score < ai.MoveScores[i] {
				highest = false
				break
			}
		}
		if highest {
			return moveIdx
		}
	}
}

func (m *ContestManager) runContestAIScript(ai *ContestAIState, flag constants.ContestAIFlag) {
	c := ai.ContestantID
	for moveIdx := 0; moveIdx < constants.MaxMonMoves; moveIdx++ {
		move := m.State.Run.Contestants[c].Moves[moveIdx]
		if move == constants.MoveNone {
			ai.MoveScores[moveIdx] = 0
			continue
		}
		switch flag {
		case constants.ContestAICheckBadMove:
			m.aiCheckBadMove(ai, moveIdx, move)
		case constants.ContestAICheckCombo:
			m.aiCheckCombo(ai, moveIdx, move)
		case constants.ContestAICheckBoring:
			m.aiCheckBoring(ai, moveIdx, move)
		case constants.ContestAICheckExcitement:
			m.aiCheckExcitement(ai, moveIdx, move)
		case constants.ContestAICheckOrder:
			m.aiCheckOrder(ai, moveIdx, move)
		case constants.ContestAICheckGoodMove:
			m.aiCheckGoodMove(ai, moveIdx, move)
		case constants.ContestAIErratic:
			m.aiErratic(ai, moveIdx)
		default:
			// CONTEST_AI_DUMMY_1 .. CONTEST_AI_DUMMY_25 -> AI_Nothing
		}
	}
}

func (ai *ContestAIState) addScore(moveIdx int, delta int8) {
	s := int16(ai.MoveScores[moveIdx]) + int16(delta)
	if s > 255 {
		s = 255
	} else if s < 0 {
		s = 0
	}
	ai.MoveScores[moveIdx] = uint8(s)
}

func (m *ContestManager) aiRandomLessThan(threshold uint8) bool {
	// UBFIX (src/contest_ai.c:1636): compara contra threshold en vez de eContestAI.vars[threshold].
	return uint8(m.mainRNG().Random()&0xFF) < threshold
}

func (m *ContestManager) aiGetContestantIDByTurn(turn uint8) uint8 {
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if m.State.Run.AppealResults.TurnOrder[i] == turn {
			return i
		}
	}
	return 0
}

func (m *ContestManager) aiCanParticipate(turn uint8) bool {
	return !m.IsMonsTurnDisabled(m.aiGetContestantIDByTurn(turn))
}

func (m *ContestManager) aiMoveUsedCount(contestant uint8, move constants.Move) uint8 {
	if move != m.State.Run.Status[contestant].PrevMove {
		return 0
	}
	return m.State.Run.Status[contestant].MoveRepeatCount + 1
}

func (m *ContestManager) aiIsComboStarter(contestant uint8, move constants.Move) bool {
	snap := m.snapshot()
	for i := 0; i < constants.MaxMonMoves; i++ {
		other := m.State.Run.Contestants[contestant].Moves[i]
		if other != constants.MoveNone && AreMovesContestCombo(snap, move, other) {
			return true
		}
	}
	return false
}

func (m *ContestManager) aiIsComboFinisher(contestant uint8, move constants.Move) bool {
	snap := m.snapshot()
	for i := 0; i < constants.MaxMonMoves; i++ {
		other := m.State.Run.Contestants[contestant].Moves[i]
		if other != constants.MoveNone && AreMovesContestCombo(snap, other, move) {
			return true
		}
	}
	return false
}

func (m *ContestManager) aiWouldFinishCombo(contestant uint8, move constants.Move) bool {
	prev := m.State.Run.Status[contestant].PrevMove
	if prev == constants.MoveNone {
		return false
	}
	return AreMovesContestCombo(m.snapshot(), prev, move)
}

func (m *ContestManager) aiUserHasExcitingMove(contestant uint8) bool {
	for i := 0; i < constants.MaxMonMoves; i++ {
		mv := m.State.Run.Contestants[contestant].Moves[i]
		if mv != constants.MoveNone && m.GetMoveExcitement(mv) == 1 {
			return true
		}
	}
	return false
}

func (m *ContestManager) aiUserHasMoveEffect(contestant uint8, targetEffect constants.ContestEffectID) bool {
	// BUGFIX (src/contest_ai.c:1735-1750): compara el efecto de concurso del movimiento.
	for i := 0; i < constants.MaxMonMoves; i++ {
		mv := m.State.Run.Contestants[contestant].Moves[i]
		if mv != constants.MoveNone && m.moveContestEffect(mv) == targetEffect {
			return true
		}
	}
	return false
}

func (m *ContestManager) aiUsedComboStarter(turn uint8) bool {
	c := m.aiGetContestantIDByTurn(turn)
	if !m.IsContestantAllowedToCombo(c) {
		return false
	}
	return m.moveComboStarter(m.State.Run.Status[c].PrevMove) != 0
}

func (m *ContestManager) aiCompletedCombo(turn uint8) bool {
	c := m.aiGetContestantIDByTurn(turn)
	return m.State.Run.Status[c].CompletedComboFlag
}

func (m *ContestManager) aiConditionStars(turn uint8) int8 {
	c := m.aiGetContestantIDByTurn(turn)
	return m.State.Run.Status[c].Condition / 10
}

// --- Script 1: AI_CheckBoring (data/contest_ai_scripts.s:136-159) ---

func (m *ContestManager) aiCheckBoring(ai *ContestAIState, moveIdx int, move constants.Move) {
	if m.moveContestEffect(move) == constants.ContestEffectRepetitionNotBoring {
		return
	}
	switch m.aiMoveUsedCount(ai.ContestantID, move) {
	case 1:
		ai.addScore(moveIdx, -5)
	case 2:
		ai.addScore(moveIdx, -15)
	case 3:
		ai.addScore(moveIdx, -20)
	case 4:
		ai.addScore(moveIdx, -25)
	}
}

// --- Script 2: AI_CheckExcitement (data/contest_ai_scripts.s:164-219) ---

func (m *ContestManager) aiCheckExcitement(ai *ContestAIState, moveIdx int, move constants.Move) {
	c := ai.ContestantID
	exc := m.GetMoveExcitement(move)
	order := m.State.Run.AppealResults.TurnOrder[c]
	applause := m.State.Run.ApplauseLevel
	isLast := m.State.Run.AppealNumber == constants.ContestLastAppeal

	switch {
	case exc < 0:
		if applause == 4 {
			if order != 0 {
				if !m.aiRandomLessThan(127) {
					ai.addScore(moveIdx, -10)
				}
			} else if !m.aiRandomLessThan(51) {
				ai.addScore(moveIdx, +20)
			}
			return
		}
		if applause == 3 {
			if order != 0 {
				if !m.aiRandomLessThan(127) {
					ai.addScore(moveIdx, +10)
				}
			} else if isLast {
				ai.addScore(moveIdx, +15)
			} else if !m.aiRandomLessThan(51) {
				ai.addScore(moveIdx, +10)
			}
			return
		}
		if !m.aiUserHasExcitingMove(c) {
			ai.addScore(moveIdx, +15)
		}
	case exc == 0:
		if !m.aiRandomLessThan(127) {
			ai.addScore(moveIdx, +10)
		}
	case exc == 1:
		if m.aiMoveUsedCount(c, move) > 0 {
			if m.moveContestEffect(move) != constants.ContestEffectRepetitionNotBoring {
				return
			}
		}
		if order == 0 && applause == 4 {
			ai.addScore(moveIdx, +30)
			return
		}
		if !m.aiRandomLessThan(100) {
			ai.addScore(moveIdx, +10)
		}
	}
}

// --- Script 3: AI_CheckCombo (data/contest_ai_scripts.s:225-272) ---

func (m *ContestManager) aiCheckCombo(ai *ContestAIState, moveIdx int, move constants.Move) {
	c := ai.ContestantID
	if m.aiWouldFinishCombo(c, move) {
		ai.addScore(moveIdx, +25)
		return
	}
	// AI_CheckCombo_CheckStarter
	if m.aiMoveUsedCount(c, move) == 0 && m.aiIsComboStarter(c, move) {
		isLast := m.State.Run.AppealNumber == constants.ContestLastAppeal
		order := m.State.Run.AppealResults.TurnOrder[c]
		if isLast {
			if !m.aiRandomLessThan(125) {
				ai.addScore(moveIdx, -15)
			}
		} else {
			switch order {
			case 0:
				if !m.aiRandomLessThan(150) {
					ai.addScore(moveIdx, +10)
				}
			case 1:
				if !m.aiRandomLessThan(125) {
					ai.addScore(moveIdx, +10)
				}
			case 2:
				if !m.aiRandomLessThan(50) {
					ai.addScore(moveIdx, +10)
				}
			case 3:
				ai.addScore(moveIdx, +10)
			}
		}
	}
	// AI_CheckCombo_CheckFinisherWithoutStarter
	if m.aiIsComboFinisher(c, move) {
		ai.addScore(moveIdx, -10)
	}
}

// --- Script 4: AI_CheckGoodMove (data/contest_ai_scripts.s:275-626) ---

func (m *ContestManager) aiCheckGoodMove(ai *ContestAIState, moveIdx int, move constants.Move) {
	c := ai.ContestantID
	eff := m.moveContestEffect(move)
	order := m.State.Run.AppealResults.TurnOrder[c]
	userCond := m.State.Run.Status[c].Condition / 10
	isLast := m.State.Run.AppealNumber == constants.ContestLastAppeal

	switch eff {
	case constants.ContestEffectBetterWithGoodCondition:
		switch userCond {
		case 3:
			ai.addScore(moveIdx, +20)
		case 2:
			if !m.aiRandomLessThan(125) {
				ai.addScore(moveIdx, +15)
			}
		case 1:
			if !m.aiRandomLessThan(125) {
				ai.addScore(moveIdx, +5)
			}
		case 0:
			ai.addScore(moveIdx, -20)
		}

	case constants.ContestEffectNextAppealEarlier:
		if m.aiUserHasMoveEffect(c, constants.ContestEffectBetterIfFirst) && !m.aiRandomLessThan(50) {
			ai.addScore(moveIdx, +20)
		}

	case constants.ContestEffectNextAppealLater:
		if m.aiUserHasMoveEffect(c, constants.ContestEffectBetterIfLast) && !m.aiRandomLessThan(50) {
			ai.addScore(moveIdx, +20)
		}

	case constants.ContestEffectRepetitionNotBoring:
		if order == 3 && !m.aiRandomLessThan(50) {
			ai.addScore(moveIdx, +15)
		}

	case constants.ContestEffectImproveConditionPreventNervous:
		if m.aiUserHasMoveEffect(c, constants.ContestEffectBetterWithGoodCondition) {
			if userCond == 3 {
				ai.addScore(moveIdx, -10)
			} else if !m.aiRandomLessThan(50) {
				ai.addScore(moveIdx, +15)
			}
			return
		}
		if isLast {
			ai.addScore(moveIdx, -10)
		} else if m.State.Run.AppealNumber == 0 {
			if !m.aiRandomLessThan(100) {
				ai.addScore(moveIdx, +10)
			}
		} else if m.aiMoveUsedCount(c, move) != 1 && !m.aiRandomLessThan(125) {
			ai.addScore(moveIdx, +10)
		}

	case constants.ContestEffectDontExciteAudience:
		if m.aiMoveUsedCount(c, move) == 1 {
			return
		}
		if order == 0 || order == 1 {
			if !m.aiRandomLessThan(127) {
				ai.addScore(moveIdx, +10)
			}
			return
		}
		if isLast && !m.aiUserHasExcitingMove(c) && m.State.Run.ApplauseLevel >= 1 {
			ai.addScore(moveIdx, +10)
		}

	case constants.ContestEffectAppealAsGoodAsPrevOnes:
		switch order {
		case 1:
			ai.addScore(moveIdx, +5)
		case 2:
			ai.addScore(moveIdx, +15)
		case 3:
			ai.addScore(moveIdx, +20)
		}

	case constants.ContestEffectAppealAsGoodAsPrevOne:
		switch order {
		case 0:
			ai.addScore(moveIdx, -10)
		case 1:
			if m.aiCanParticipate(0) {
				ai.addScore(moveIdx, +5)
			}
		case 2:
			if m.aiCanParticipate(0) {
				ai.addScore(moveIdx, +5)
			}
			if m.aiCanParticipate(1) {
				ai.addScore(moveIdx, +5)
			}
		case 3:
			if m.aiCanParticipate(0) {
				ai.addScore(moveIdx, +5)
			}
			if m.aiCanParticipate(1) {
				ai.addScore(moveIdx, +5)
			}
			if m.aiCanParticipate(2) {
				ai.addScore(moveIdx, +5)
			}
		}

	case constants.ContestEffectBetterWhenAudienceExcited:
		if order == 0 {
			// BUGFIX (data/contest_ai_scripts.s:437): penaliza en appealNumber == 0.
			if m.State.Run.AppealNumber == 0 {
				if !m.aiRandomLessThan(125) {
					ai.addScore(moveIdx, -15)
				}
				return
			}
			if m.State.Run.ApplauseLevel == 4 {
				if !m.aiRandomLessThan(125) {
					ai.addScore(moveIdx, +20)
				}
			} else if m.State.Run.ApplauseLevel == 3 {
				if !m.aiRandomLessThan(125) {
					ai.addScore(moveIdx, +15)
				}
			}
		} else if !m.aiRandomLessThan(178) {
			ai.addScore(moveIdx, +10)
		}

	case constants.ContestEffectWorsenConditionOfPrevMons:
		if order == 0 {
			return
		}
		m.aiCheckWorsenPrevMons(ai, moveIdx, order)

	case constants.ContestEffectShiftJudgeAttention,
		constants.ContestEffectStartleMonWithJudgesAttention:
		if order == 0 {
			return
		}
		m.aiTargetMonWithJudgesAttention(ai, moveIdx, order, 0)

	case constants.ContestEffectMakeFollowingMonsNervous:
		if order == 3 {
			return
		}
		m.aiMakeFollowingMonsNervous(ai, moveIdx, order)

	case constants.ContestEffectJamsOthersButMissOneTurn:
		if isLast {
			ai.addScore(moveIdx, +5)
		}
		switch order {
		case 0:
			ai.addScore(moveIdx, -15)
		case 1:
			if !m.aiRandomLessThan(125) {
				ai.addScore(moveIdx, -10)
			}
		case 2:
			if !m.aiRandomLessThan(125) {
				ai.addScore(moveIdx, +5)
			}
		case 3:
			if !m.aiRandomLessThan(125) {
				ai.addScore(moveIdx, +15)
			}
		}
	}
}

func (m *ContestManager) aiCheckWorsenPrevMons(ai *ContestAIState, moveIdx int, order uint8) {
	// Mon 1 (turn 0), Mon 2 (turn 1), Mon 3 (turn 2) — exactamente data/contest_ai_scripts.s:460-531.
	for turn := uint8(0); turn < order; turn++ {
		if !m.aiCanParticipate(turn) {
			continue
		}
		stars := m.aiConditionStars(turn)
		if stars <= 0 || stars > 3 {
			continue
		}
		if !m.aiRandomLessThan(125) {
			ai.addScore(moveIdx, int8(stars*5))
		}
	}
}

func (m *ContestManager) aiTargetMonWithJudgesAttention(ai *ContestAIState, moveIdx int, order uint8, startTurn uint8) {
	// BUGFIX (data/contest_ai_scripts.s:542-576): usa !aiUsedComboStarter (if_not_used_combo_starter).
	for turn := startTurn; turn < 3; turn++ {
		if turn > 0 && order == turn {
			return
		}
		if !m.aiCanParticipate(turn) {
			continue
		}
		if !m.aiUsedComboStarter(turn) {
			continue
		}
		if m.aiRandomLessThan(125) {
			continue
		}
		ai.addScore(moveIdx, +2)
		if !m.aiCompletedCombo(turn) {
			continue
		}
		ai.addScore(moveIdx, +8)
		return
	}
}

func (m *ContestManager) aiMakeFollowingMonsNervous(ai *ContestAIState, moveIdx int, order uint8) {
	// Fiel a data/contest_ai_scripts.s:578-597 (incluye saltos exactos CheckMon4/CheckMon3).
	if m.aiCanParticipate(3) && m.aiUsedComboStarter(3) {
		ai.addScore(moveIdx, +5)
		if m.aiRandomLessThan(125) {
			m.aiTargetMonWithJudgesAttention(ai, moveIdx, order, 1)
			return
		}
		ai.addScore(moveIdx, +5)
		return
	}
	if order == 2 {
		return
	}
	if m.aiCanParticipate(2) && m.aiUsedComboStarter(2) {
		ai.addScore(moveIdx, +5)
		if m.aiRandomLessThan(125) {
			m.aiTargetMonWithJudgesAttention(ai, moveIdx, order, 2)
			return
		}
		ai.addScore(moveIdx, +5)
		return
	}
	if order == 1 {
		return
	}
	if m.aiCanParticipate(1) && m.aiUsedComboStarter(1) {
		ai.addScore(moveIdx, +5)
		if !m.aiRandomLessThan(125) {
			ai.addScore(moveIdx, +5)
		}
	}
}

// --- Script 5: AI_Erratic (data/contest_ai_scripts.s:629-639) ---

func (m *ContestManager) aiErratic(ai *ContestAIState, moveIdx int) {
	switch m.State.Run.Category {
	case constants.ContestCategoryCute, constants.ContestCategorySmart, constants.ContestCategoryTough:
		if !m.aiRandomLessThan(125) {
			ai.addScore(moveIdx, +10)
		}
	}
}

// --- Script 6: AI_CheckBadMove (data/contest_ai_scripts.s:642-852) ---

func (m *ContestManager) aiCheckBadMove(ai *ContestAIState, moveIdx int, move constants.Move) {
	c := ai.ContestantID
	eff := m.moveContestEffect(move)
	order := m.State.Run.AppealResults.TurnOrder[c]

	switch eff {
	case constants.ContestEffectStartleFrontMon,
		constants.ContestEffectStartlePrevMon,
		constants.ContestEffectBadlyStartleFrontMon,
		constants.ContestEffectStartlePrevMon2,
		constants.ContestEffectAppealAsGoodAsPrevOne,
		constants.ContestEffectBetterIfSameType,
		constants.ContestEffectBetterIfDiffType,
		constants.ContestEffectAffectedByPrevAppeal:
		if order == 0 || !m.aiCanParticipate(order-1) {
			ai.addScore(moveIdx, -10)
		}

	case constants.ContestEffectSlightlyStartlePrevMons,
		constants.ContestEffectStartlePrevMons,
		constants.ContestEffectBadlyStartlePrevMons,
		constants.ContestEffectStartlePrevMons2,
		constants.ContestEffectStartleMonWithJudgesAttention,
		constants.ContestEffectShiftJudgeAttention,
		constants.ContestEffectJamsOthersButMissOneTurn,
		constants.ContestEffectStartleMonsSameTypeAppeal,
		constants.ContestEffectBadlyStartleMonsWithGoodAppeals,
		constants.ContestEffectStartleMonsCoolAppeal,
		constants.ContestEffectStartleMonsBeautyAppeal,
		constants.ContestEffectStartleMonsCuteAppeal,
		constants.ContestEffectStartleMonsSmartAppeal,
		constants.ContestEffectStartleMonsToughAppeal,
		constants.ContestEffectBadlyStartlesMonsInGoodCondition,
		constants.ContestEffectWorsenConditionOfPrevMons,
		constants.ContestEffectAppealAsGoodAsPrevOnes:
		if order == 0 {
			ai.addScore(moveIdx, -20)
			return
		}
		anyPrev := false
		for t := uint8(0); t < order; t++ {
			if m.aiCanParticipate(t) {
				anyPrev = true
				break
			}
		}
		if !anyPrev {
			ai.addScore(moveIdx, -15)
		}

	case constants.ContestEffectMakeFollowingMonNervous:
		if order == 3 || !m.aiCanParticipate(order+1) {
			ai.addScore(moveIdx, -10)
		}

	case constants.ContestEffectMakeFollowingMonsNervous,
		constants.ContestEffectDontExciteAudience,
		constants.ContestEffectAvoidStartleOnce,
		constants.ContestEffectAvoidStartle,
		constants.ContestEffectAvoidStartleSlightly:
		if order == 3 {
			ai.addScore(moveIdx, -10)
			return
		}
		anyNext := false
		for t := order + 1; t < constants.ContestantCount; t++ {
			if m.aiCanParticipate(t) {
				anyNext = true
				break
			}
		}
		if !anyNext {
			ai.addScore(moveIdx, -10)
		}

	case constants.ContestEffectImproveConditionPreventNervous:
		if m.State.Run.Status[c].Condition/10 >= 3 {
			ai.addScore(moveIdx, -20)
		}

	case constants.ContestEffectGreatAppealButNoMoreMoves:
		switch m.State.Run.AppealNumber {
		case 0:
			if !m.aiRandomLessThan(20) {
				ai.addScore(moveIdx, -15)
			}
		case 1:
			if !m.aiRandomLessThan(40) {
				ai.addScore(moveIdx, -15)
			}
		case 2:
			if !m.aiRandomLessThan(60) {
				ai.addScore(moveIdx, -15)
			}
		case 3:
			if !m.aiRandomLessThan(80) {
				ai.addScore(moveIdx, -15)
			}
		case constants.ContestLastAppeal:
			if !m.aiRandomLessThan(20) {
				ai.addScore(moveIdx, +20)
			}
		}
	}
}

// --- Script 7: AI_CheckOrder (data/contest_ai_scripts.s:856-918) ---

func (m *ContestManager) aiCheckOrder(ai *ContestAIState, moveIdx int, move constants.Move) {
	c := ai.ContestantID
	eff := m.moveContestEffect(move)
	effType := m.effectInfo(eff).EffectType
	order := m.State.Run.AppealResults.TurnOrder[c]

	switch order {
	case 0:
		switch {
		case eff == constants.ContestEffectBetterIfFirst:
			ai.addScore(moveIdx, +15)
		case eff == constants.ContestEffectBetterWhenLater:
			ai.addScore(moveIdx, -15)
		case effType == constants.ContestEffectTypeAvoidStartle:
			if !m.aiRandomLessThan(100) {
				ai.addScore(moveIdx, +10)
			}
		}
	case 1:
		switch {
		case eff == constants.ContestEffectBetterWhenLater:
			ai.addScore(moveIdx, -5)
		case effType == constants.ContestEffectTypeAvoidStartle:
			if !m.aiRandomLessThan(125) {
				ai.addScore(moveIdx, +10)
			}
		}
	case 2:
		switch eff {
		case constants.ContestEffectBetterWhenLater,
			constants.ContestEffectAppealAsGoodAsPrevOnes,
			constants.ContestEffectUserMoreEasilyStartled:
			ai.addScore(moveIdx, +5)
		}
	case 3:
		switch {
		case eff == constants.ContestEffectBetterWhenLater,
			eff == constants.ContestEffectBetterIfLast,
			eff == constants.ContestEffectAppealAsGoodAsPrevOnes,
			eff == constants.ContestEffectUserMoreEasilyStartled:
			ai.addScore(moveIdx, +15)
		case eff == constants.ContestEffectJamsOthersButMissOneTurn:
			ai.addScore(moveIdx, +5)
		case effType == constants.ContestEffectTypeAvoidStartle:
			ai.addScore(moveIdx, -10)
		case effType == constants.ContestEffectTypeStartleMons:
			if !m.aiRandomLessThan(125) {
				ai.addScore(moveIdx, +10)
			}
		}
	}
}
