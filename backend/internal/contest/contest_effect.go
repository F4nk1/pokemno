// PBH Ref: src/contest_effect.c, include/contest_effect.h, src/data/contest_moves.h
// Catálogo base de los 48 efectos de movimientos de Concurso, resolución de combos
// (AreMovesContestCombo) y ejecución fiel de los 48 efectos de exhibición, susto,
// protección, nerviosismo, condición, orden de turno y entusiasmo del público.
// --- cuidado revisar por ser implementacion de IA
package contest

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// Tabla base de los 48 efectos de concurso (PBH: gContestEffects en src/data/contest_moves.h).
var defaultContestEffects = [48]model.ContestEffectInfo{
	constants.ContestEffectHighlyAppealing:                  {EffectType: constants.ContestEffectTypeAppeal, Appeal: 40, Jam: 0},
	constants.ContestEffectUserMoreEasilyStartled:           {EffectType: constants.ContestEffectTypeAppeal, Appeal: 60, Jam: 0},
	constants.ContestEffectGreatAppealButNoMoreMoves:        {EffectType: constants.ContestEffectTypeAppeal, Appeal: 80, Jam: 0},
	constants.ContestEffectRepetitionNotBoring:              {EffectType: constants.ContestEffectTypeAppeal, Appeal: 30, Jam: 0},
	constants.ContestEffectAvoidStartleOnce:                 {EffectType: constants.ContestEffectTypeAvoidStartle, Appeal: 20, Jam: 0},
	constants.ContestEffectAvoidStartle:                     {EffectType: constants.ContestEffectTypeAvoidStartle, Appeal: 10, Jam: 0},
	constants.ContestEffectAvoidStartleSlightly:             {EffectType: constants.ContestEffectTypeAvoidStartle, Appeal: 30, Jam: 0},
	constants.ContestEffectUserLessEasilyStartled:           {EffectType: constants.ContestEffectTypeAvoidStartle, Appeal: 30, Jam: 0},
	constants.ContestEffectStartleFrontMon:                  {EffectType: constants.ContestEffectTypeStartleMon, Appeal: 30, Jam: 20},
	constants.ContestEffectSlightlyStartlePrevMons:          {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 30, Jam: 10},
	constants.ContestEffectStartlePrevMon:                   {EffectType: constants.ContestEffectTypeStartleMon, Appeal: 20, Jam: 30},
	constants.ContestEffectStartlePrevMons:                  {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 20, Jam: 20},
	constants.ContestEffectBadlyStartleFrontMon:             {EffectType: constants.ContestEffectTypeStartleMon, Appeal: 10, Jam: 40},
	constants.ContestEffectBadlyStartlePrevMons:             {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 10, Jam: 30},
	constants.ContestEffectStartlePrevMon2:                  {EffectType: constants.ContestEffectTypeStartleMon, Appeal: 30, Jam: 20},
	constants.ContestEffectStartlePrevMons2:                 {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 30, Jam: 10},
	constants.ContestEffectShiftJudgeAttention:              {EffectType: constants.ContestEffectTypeWorsen, Appeal: 30, Jam: 0},
	constants.ContestEffectStartleMonWithJudgesAttention:    {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 20, Jam: 10},
	constants.ContestEffectJamsOthersButMissOneTurn:         {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 40, Jam: 40},
	constants.ContestEffectStartleMonsSameTypeAppeal:        {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 20, Jam: 10},
	constants.ContestEffectStartleMonsCoolAppeal:            {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 20, Jam: 10},
	constants.ContestEffectStartleMonsBeautyAppeal:          {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 20, Jam: 10},
	constants.ContestEffectStartleMonsCuteAppeal:            {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 20, Jam: 10},
	constants.ContestEffectStartleMonsSmartAppeal:           {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 20, Jam: 10},
	constants.ContestEffectStartleMonsToughAppeal:           {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 20, Jam: 10},
	constants.ContestEffectMakeFollowingMonNervous:          {EffectType: constants.ContestEffectTypeWorsen, Appeal: 20, Jam: 0},
	constants.ContestEffectMakeFollowingMonsNervous:         {EffectType: constants.ContestEffectTypeWorsen, Appeal: 20, Jam: 0},
	constants.ContestEffectWorsenConditionOfPrevMons:        {EffectType: constants.ContestEffectTypeWorsen, Appeal: 30, Jam: 0},
	constants.ContestEffectBadlyStartlesMonsInGoodCondition: {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 30, Jam: 10},
	constants.ContestEffectBetterIfFirst:                    {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 20, Jam: 0},
	constants.ContestEffectBetterIfLast:                     {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 20, Jam: 0},
	constants.ContestEffectAppealAsGoodAsPrevOnes:           {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 10, Jam: 0},
	constants.ContestEffectAppealAsGoodAsPrevOne:            {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 10, Jam: 0},
	constants.ContestEffectBetterWhenLater:                  {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 10, Jam: 0},
	constants.ContestEffectQualityDependsOnTiming:           {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 10, Jam: 0},
	constants.ContestEffectBetterIfSameType:                 {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 20, Jam: 0},
	constants.ContestEffectBetterIfDiffType:                 {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 20, Jam: 0},
	constants.ContestEffectAffectedByPrevAppeal:             {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 30, Jam: 0},
	constants.ContestEffectImproveConditionPreventNervous:   {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 10, Jam: 0},
	constants.ContestEffectBetterWithGoodCondition:          {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 10, Jam: 0},
	constants.ContestEffectNextAppealEarlier:                {EffectType: constants.ContestEffectTypeTurnOrder, Appeal: 30, Jam: 0},
	constants.ContestEffectNextAppealLater:                  {EffectType: constants.ContestEffectTypeTurnOrder, Appeal: 30, Jam: 0},
	constants.ContestEffectMakeScramblingTurnOrderEasier:    {EffectType: constants.ContestEffectTypeTurnOrder, Appeal: 30, Jam: 0},
	constants.ContestEffectScrambleNextTurnOrder:            {EffectType: constants.ContestEffectTypeTurnOrder, Appeal: 30, Jam: 0},
	constants.ContestEffectExciteAudienceInAnyContest:       {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 10, Jam: 0},
	constants.ContestEffectBadlyStartleMonsWithGoodAppeals:  {EffectType: constants.ContestEffectTypeStartleMons, Appeal: 20, Jam: 10},
	constants.ContestEffectBetterWhenAudienceExcited:        {EffectType: constants.ContestEffectTypeSpecialAppeal, Appeal: 10, Jam: 0},
	constants.ContestEffectDontExciteAudience:               {EffectType: constants.ContestEffectTypeWorsen, Appeal: 30, Jam: 0},
}

// GetContestEffectInfo devuelve los parámetros de un efecto de concurso, consultando primero
// el CatalogSnapshot y cayendo al catálogo PBH integrado (respetando C_UPDATED_MOVE_EFFECTS).
func GetContestEffectInfo(snap *catalog.CatalogSnapshot, cfg config.ContestConfig, effect constants.ContestEffectID) model.ContestEffectInfo {
	if snap != nil {
		if info, ok := snap.ContestEffects[effect]; ok {
			return info
		}
	}
	if int(effect) < len(defaultContestEffects) {
		info := defaultContestEffects[effect]
		if effect == constants.ContestEffectExciteAudienceInAnyContest && cfg.UpdatedMoveEffects >= constants.Gen6 {
			info.Appeal = 20
		}
		return info
	}
	return defaultContestEffects[constants.ContestEffectHighlyAppealing]
}

// AreMovesContestCombo comprueba si lastMove inicia un combo completado por nextMove
// (PBH: AreMovesContestCombo en src/contest_effect.c:55-73).
func AreMovesContestCombo(snap *catalog.CatalogSnapshot, lastMove, nextMove constants.Move) bool {
	if snap == nil || lastMove == constants.MoveNone || nextMove == constants.MoveNone {
		return false
	}
	starterID := snap.GetMoveContestComboStarter(lastMove)
	if starterID == 0 {
		return false
	}
	for i := 0; i < model.MaxComboMoves; i++ {
		if starterID == snap.GetMoveContestComboMoves(nextMove, i) {
			return true
		}
	}
	return false
}

func (m *ContestManager) effectInfo(effect constants.ContestEffectID) model.ContestEffectInfo {
	return GetContestEffectInfo(m.snapshot(), m.ContestCfg, effect)
}

func (m *ContestManager) moveContestEffect(move constants.Move) constants.ContestEffectID {
	if snap := m.snapshot(); snap != nil {
		return snap.GetMoveContestEffect(move)
	}
	return constants.ContestEffectHighlyAppealing
}

func (m *ContestManager) moveContestCategory(move constants.Move) constants.ContestCategory {
	if snap := m.snapshot(); snap != nil {
		return snap.GetMoveContestCategory(move)
	}
	return constants.ContestCategoryCool
}

func (m *ContestManager) moveComboStarter(move constants.Move) constants.ContestComboStarter {
	if snap := m.snapshot(); snap != nil {
		return snap.GetMoveContestComboStarter(move)
	}
	return 0
}

// ApplyContestEffect ejecuta la función del efecto de concurso correspondiente
// (PBH: gContestEffects[effect].function() en src/contest_effect.c:75-1095).
func (m *ContestManager) ApplyContestEffect(effect constants.ContestEffectID) {
	if m == nil || m.State == nil {
		return
	}
	switch effect {
	case constants.ContestEffectHighlyAppealing:
		// Sin efecto adicional.
	case constants.ContestEffectUserMoreEasilyStartled:
		c := m.State.Run.AppealResults.Contestant
		m.State.Run.Status[c].MoreEasilyStartled = true
		m.SetContestantEffectStringID(c, ContestStringMoreConscious)
	case constants.ContestEffectGreatAppealButNoMoreMoves:
		c := m.State.Run.AppealResults.Contestant
		m.State.Run.Status[c].Exploded = true
		m.SetContestantEffectStringID(c, ContestStringNoAppeal)
	case constants.ContestEffectRepetitionNotBoring:
		c := m.State.Run.AppealResults.Contestant
		m.State.Run.Status[c].UsedRepeatableMove = true
		m.State.Run.Status[c].RepeatedMove = false
		m.State.Run.Status[c].MoveRepeatCount = 0
	case constants.ContestEffectAvoidStartleOnce:
		c := m.State.Run.AppealResults.Contestant
		m.State.Run.Status[c].JamSafetyCount = 1
		m.SetContestantEffectStringID(c, ContestStringSettleDown)
	case constants.ContestEffectAvoidStartle:
		c := m.State.Run.AppealResults.Contestant
		m.State.Run.Status[c].Immune = true
		m.SetContestantEffectStringID(c, ContestStringObliviousToOthers)
	case constants.ContestEffectAvoidStartleSlightly:
		c := m.State.Run.AppealResults.Contestant
		m.State.Run.Status[c].JamReduction = 20
		m.SetContestantEffectStringID(c, ContestStringLessAware)
	case constants.ContestEffectUserLessEasilyStartled:
		c := m.State.Run.AppealResults.Contestant
		m.State.Run.Status[c].Resistant = true
		m.SetContestantEffectStringID(c, ContestStringStoppedCaring)
	case constants.ContestEffectStartleFrontMon,
		constants.ContestEffectStartlePrevMon,
		constants.ContestEffectBadlyStartleFrontMon:
		m.contestEffectStartleFrontMon()
	case constants.ContestEffectSlightlyStartlePrevMons,
		constants.ContestEffectStartlePrevMons,
		constants.ContestEffectBadlyStartlePrevMons:
		m.contestEffectStartlePrevMons()
	case constants.ContestEffectStartlePrevMon2:
		m.contestEffectStartlePrevMon2()
	case constants.ContestEffectStartlePrevMons2:
		m.contestEffectStartlePrevMons2()
	case constants.ContestEffectShiftJudgeAttention:
		m.contestEffectShiftJudgeAttention()
	case constants.ContestEffectStartleMonWithJudgesAttention:
		m.contestEffectStartleMonWithJudgesAttention()
	case constants.ContestEffectJamsOthersButMissOneTurn:
		c := m.State.Run.AppealResults.Contestant
		m.State.Run.Status[c].TurnSkipped = true
		m.contestEffectStartlePrevMons()
		m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
	case constants.ContestEffectStartleMonsSameTypeAppeal:
		c := m.State.Run.AppealResults.Contestant
		m.jamByMoveCategory(m.moveContestCategory(m.State.Run.Status[c].CurrMove))
		m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
	case constants.ContestEffectStartleMonsCoolAppeal:
		c := m.State.Run.AppealResults.Contestant
		m.jamByMoveCategory(constants.ContestCategoryCool)
		m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
	case constants.ContestEffectStartleMonsBeautyAppeal:
		c := m.State.Run.AppealResults.Contestant
		m.jamByMoveCategory(constants.ContestCategoryBeauty)
		m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
	case constants.ContestEffectStartleMonsCuteAppeal:
		c := m.State.Run.AppealResults.Contestant
		m.jamByMoveCategory(constants.ContestCategoryCute)
		m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
	case constants.ContestEffectStartleMonsSmartAppeal:
		c := m.State.Run.AppealResults.Contestant
		m.jamByMoveCategory(constants.ContestCategorySmart)
		m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
	case constants.ContestEffectStartleMonsToughAppeal:
		c := m.State.Run.AppealResults.Contestant
		m.jamByMoveCategory(constants.ContestCategoryTough)
		m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
	case constants.ContestEffectMakeFollowingMonNervous:
		m.contestEffectMakeFollowingMonNervous()
	case constants.ContestEffectMakeFollowingMonsNervous:
		m.contestEffectMakeFollowingMonsNervous()
	case constants.ContestEffectWorsenConditionOfPrevMons:
		m.contestEffectWorsenConditionOfPrevMons()
	case constants.ContestEffectBadlyStartlesMonsInGoodCondition:
		m.contestEffectBadlyStartlesMonsInGoodCondition()
	case constants.ContestEffectBetterIfFirst:
		c := m.State.Run.AppealResults.Contestant
		if m.State.Run.TurnOrder[c] == 0 {
			move := m.State.Run.Status[c].CurrMove
			m.State.Run.Status[c].Appeal += 2 * int16(m.effectInfo(m.moveContestEffect(move)).Appeal)
			m.SetContestantEffectStringID(c, ContestStringHustleStandout)
		}
	case constants.ContestEffectBetterIfLast:
		c := m.State.Run.AppealResults.Contestant
		if m.State.Run.TurnOrder[c] == 3 {
			move := m.State.Run.Status[c].CurrMove
			m.State.Run.Status[c].Appeal += 2 * int16(m.effectInfo(m.moveContestEffect(move)).Appeal)
			m.SetContestantEffectStringID(c, ContestStringWorkHardUnnoticed)
		}
	case constants.ContestEffectAppealAsGoodAsPrevOnes:
		m.contestEffectAppealAsGoodAsPrevOnes()
	case constants.ContestEffectAppealAsGoodAsPrevOne:
		m.contestEffectAppealAsGoodAsPrevOne()
	case constants.ContestEffectBetterWhenLater:
		m.contestEffectBetterWhenLater()
	case constants.ContestEffectQualityDependsOnTiming:
		m.contestEffectQualityDependsOnTiming()
	case constants.ContestEffectBetterIfSameType:
		m.contestEffectBetterIfSameType()
	case constants.ContestEffectBetterIfDiffType:
		m.contestEffectBetterIfDiffType()
	case constants.ContestEffectAffectedByPrevAppeal:
		m.contestEffectAffectedByPrevAppeal()
	case constants.ContestEffectImproveConditionPreventNervous:
		c := m.State.Run.AppealResults.Contestant
		if m.State.Run.Status[c].Condition < 30 {
			m.State.Run.Status[c].Condition += 10
			m.State.Run.Status[c].ConditionMod = model.ConditionGain
			m.SetContestantEffectStringID(c, ContestStringConditionRose)
		} else {
			m.SetContestantEffectStringID(c, ContestStringNoConditionImprove)
		}
	case constants.ContestEffectBetterWithGoodCondition:
		c := m.State.Run.AppealResults.Contestant
		m.State.Run.Status[c].AppealTripleCondition = true
		if m.State.Run.Status[c].Condition != 0 {
			m.SetContestantEffectStringID(c, ContestStringHotStatus)
		} else {
			m.SetContestantEffectStringID(c, ContestStringBadConditionWeak)
		}
	case constants.ContestEffectNextAppealEarlier:
		m.contestEffectNextAppealEarlier()
	case constants.ContestEffectNextAppealLater:
		m.contestEffectNextAppealLater()
	case constants.ContestEffectMakeScramblingTurnOrderEasier:
		// Sin efecto en PBH (src/contest_effect.c:838).
	case constants.ContestEffectScrambleNextTurnOrder:
		m.contestEffectScrambleNextTurnOrder()
	case constants.ContestEffectExciteAudienceInAnyContest:
		c := m.State.Run.AppealResults.Contestant
		if m.moveContestCategory(m.State.Run.Status[c].CurrMove) != m.State.Run.Category {
			m.State.Run.Status[c].OverrideCategoryExcitement = true
		}
	case constants.ContestEffectBadlyStartleMonsWithGoodAppeals:
		m.contestEffectBadlyStartleMonsWithGoodAppeals()
	case constants.ContestEffectBetterWhenAudienceExcited:
		m.contestEffectBetterWhenAudienceExcited()
	case constants.ContestEffectDontExciteAudience:
		if !m.State.Run.Excitement.Frozen {
			c := m.State.Run.AppealResults.Contestant
			m.State.Run.Excitement.Frozen = true
			m.State.Run.Excitement.Freezer = c
			m.SetContestantEffectStringID(c, ContestStringAttractedAttention)
		}
	}
}

func (m *ContestManager) contestEffectStartleFrontMon() {
	res := &m.State.Run.AppealResults
	a := res.Contestant
	var jammed bool
	if res.TurnOrder[a] != 0 {
		var i uint8
		for i = 0; i < constants.ContestantCount; i++ {
			if res.TurnOrder[a]-1 == res.TurnOrder[i] {
				break
			}
		}
		res.JamQueue[0] = i
		res.JamQueue[1] = constants.ContestantNone
		jammed = m.wasAtLeastOneOpponentJammed()
	}
	if !jammed {
		m.SetContestantEffectStringID2(a, ContestStringMessedUp2)
	}
	m.SetContestantEffectStringID(a, ContestStringAttemptStartle)
}

func (m *ContestManager) contestEffectStartlePrevMons() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	var jammed bool
	if res.TurnOrder[c] != 0 {
		j := 0
		for i := uint8(0); i < constants.ContestantCount; i++ {
			if res.TurnOrder[c] > res.TurnOrder[i] {
				res.JamQueue[j] = i
				j++
			}
		}
		res.JamQueue[j] = constants.ContestantNone
		jammed = m.wasAtLeastOneOpponentJammed()
	}
	if !jammed {
		m.SetContestantEffectStringID2(c, ContestStringMessedUp2)
	}
	m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
}

func (m *ContestManager) contestEffectStartlePrevMon2() {
	rval := uint8(m.mainRNG().Random() % 10)
	var jam int16
	switch {
	case rval < 2:
		jam = 20
	case rval < 8:
		jam = 40
	default:
		jam = 60
	}
	m.State.Run.AppealResults.Jam = jam
	m.contestEffectStartleFrontMon()
}

func (m *ContestManager) contestEffectStartlePrevMons2() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	numStartled := 0
	if res.TurnOrder[c] != 0 {
		for i := uint8(0); i < constants.ContestantCount; i++ {
			if res.TurnOrder[c] > res.TurnOrder[i] {
				res.JamQueue[0] = i
				res.JamQueue[1] = constants.ContestantNone
				rval := uint8(m.mainRNG().Random() % 10)
				var jam int16
				switch {
				case rval == 0:
					jam = 0
				case rval <= 2:
					jam = 10
				case rval <= 4:
					jam = 20
				case rval <= 6:
					jam = 30
				case rval <= 8:
					jam = 40
				default:
					jam = 60
				}
				res.Jam = jam
				if m.wasAtLeastOneOpponentJammed() {
					numStartled++
				}
			}
		}
	}
	m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
	if numStartled == 0 {
		m.SetContestantEffectStringID2(c, ContestStringMessedUp2)
	}
}

func (m *ContestManager) contestEffectShiftJudgeAttention() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	hitAny := false
	if res.TurnOrder[c] != 0 {
		for i := uint8(0); i < constants.ContestantCount; i++ {
			if res.TurnOrder[c] > res.TurnOrder[i] &&
				m.State.Run.Status[i].HasJudgesAttention &&
				m.canUnnerveContestant(i) {
				m.State.Run.Status[i].HasJudgesAttention = false
				m.State.Run.Status[i].JudgesAttentionWasRemoved = true
				m.SetContestantEffectStringID(i, ContestStringJudgeLookAway2)
				hitAny = true
			}
		}
	}
	m.SetContestantEffectStringID(c, ContestStringDazzleAttempt)
	if !hitAny {
		m.SetContestantEffectStringID2(c, ContestStringMessedUp2)
	}
}

func (m *ContestManager) contestEffectStartleMonWithJudgesAttention() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	numStartled := 0
	if res.TurnOrder[c] != 0 {
		for i := uint8(0); i < constants.ContestantCount; i++ {
			if res.TurnOrder[c] > res.TurnOrder[i] {
				if m.State.Run.Status[i].HasJudgesAttention {
					res.Jam = 50
				} else {
					res.Jam = 10
				}
				res.JamQueue[0] = i
				res.JamQueue[1] = constants.ContestantNone
				if m.wasAtLeastOneOpponentJammed() {
					numStartled++
				}
			}
		}
	}
	m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
	if numStartled == 0 {
		m.SetContestantEffectStringID2(c, ContestStringMessedUp2)
	}
}

func (m *ContestManager) contestEffectMakeFollowingMonNervous() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	hitAny := false
	if res.TurnOrder[c] != 3 {
		for i := uint8(0); i < constants.ContestantCount; i++ {
			if res.TurnOrder[c]+1 == res.TurnOrder[i] {
				if m.canUnnerveContestant(i) {
					m.MakeContestantNervous(i)
					m.SetContestantEffectStringID(i, ContestStringNervous)
					hitAny = true
				} else {
					m.SetContestantEffectStringID(i, ContestStringUnaffected)
					hitAny = true
				}
			}
		}
	}
	m.SetContestantEffectStringID(c, ContestStringUnnerveAttempt)
	if !hitAny {
		m.SetContestantEffectStringID2(c, ContestStringMessedUp2)
	}
}

func (m *ContestManager) contestEffectMakeFollowingMonsNervous() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	numUnnerved := 0
	var contestantIDs [5]uint8
	for i := range contestantIDs {
		contestantIDs[i] = constants.ContestantNone
	}
	numAfter := 0
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if res.TurnOrder[c] < res.TurnOrder[i] &&
			!m.State.Run.Status[i].Nervous && !m.IsMonsTurnDisabled(i) {
			contestantIDs[numAfter] = i
			numAfter++
		}
	}

	var odds [constants.ContestantCount]int16
	switch numAfter {
	case 1:
		odds[0] = 60
	case 2:
		odds[0] = 30
		odds[1] = 30
	case 3:
		odds[0] = 20
		odds[1] = 20
		odds[2] = 20
	}

	var oddsMod [constants.ContestantCount]int16
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if m.State.Run.Status[i].HasJudgesAttention && m.IsContestantAllowedToCombo(i) {
			if m.moveComboStarter(m.State.Run.Status[i].PrevMove) != 0 {
				oddsMod[i] = 10
			}
		}
		oddsMod[i] -= int16(m.State.Run.Status[i].Condition/10) * 10
	}

	if odds[0] != 0 {
		for i := 0; contestantIDs[i] != constants.ContestantNone; i++ {
			target := contestantIDs[i]
			unaffected := false
			if int16(m.mainRNG().Random()%100) < odds[i]+oddsMod[target] {
				if m.canUnnerveContestant(target) {
					m.MakeContestantNervous(target)
					m.SetContestantEffectStringID(target, ContestStringNervous)
					numUnnerved++
				} else {
					unaffected = true
				}
			} else {
				unaffected = true
			}
			if unaffected {
				m.SetContestantEffectStringID(target, ContestStringUnaffected)
				numUnnerved++
			}
			res.UnnervedPokes[target] = 1
		}
	}
	m.SetContestantEffectStringID(c, ContestStringUnnerveWaiting)
	if numUnnerved == 0 {
		m.SetContestantEffectStringID2(c, ContestStringMessedUp2)
	}
}

func (m *ContestManager) contestEffectWorsenConditionOfPrevMons() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	numHit := 0
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if res.TurnOrder[c] > res.TurnOrder[i] &&
			m.State.Run.Status[i].Condition > 0 &&
			m.canUnnerveContestant(i) {
			m.State.Run.Status[i].Condition = 0
			m.State.Run.Status[i].ConditionMod = model.ConditionLose
			m.SetContestantEffectStringID(i, ContestStringRegainedForm)
			numHit++
		}
	}
	m.SetContestantEffectStringID(c, ContestStringTauntWell)
	if numHit == 0 {
		m.SetContestantEffectStringID2(c, ContestStringIgnored)
	}
}

func (m *ContestManager) contestEffectBadlyStartlesMonsInGoodCondition() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	numHit := 0
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if res.TurnOrder[c] > res.TurnOrder[i] {
			if m.State.Run.Status[i].Condition > 0 {
				res.Jam = 40
			} else {
				res.Jam = 10
			}
			res.JamQueue[0] = i
			res.JamQueue[1] = constants.ContestantNone
			if m.wasAtLeastOneOpponentJammed() {
				numHit++
			}
		}
	}
	m.SetContestantEffectStringID(c, ContestStringJamWell)
	if numHit == 0 {
		m.SetContestantEffectStringID2(c, ContestStringIgnored)
	}
}

func (m *ContestManager) contestEffectAppealAsGoodAsPrevOnes() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	appealSum := 0
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if res.TurnOrder[c] > res.TurnOrder[i] {
			appealSum += int(m.State.Run.Status[i].Appeal)
		}
	}
	if appealSum < 0 {
		appealSum = 0
	}
	if res.TurnOrder[c] == 0 || appealSum == 0 {
		m.SetContestantEffectStringID(c, ContestStringAppealNotWell)
	} else {
		m.State.Run.Status[c].Appeal += int16(appealSum / 2)
		m.SetContestantEffectStringID(c, ContestStringWorkBefore)
	}
	m.State.Run.Status[c].Appeal = roundTowardsZero(m.State.Run.Status[c].Appeal)
}

func (m *ContestManager) contestEffectAppealAsGoodAsPrevOne() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	var appeal int16
	if res.TurnOrder[c] != 0 {
		for i := uint8(0); i < constants.ContestantCount; i++ {
			if res.TurnOrder[c]-1 == res.TurnOrder[i] {
				appeal = m.State.Run.Status[i].Appeal
			}
		}
	}
	if res.TurnOrder[c] == 0 || appeal <= 0 {
		m.SetContestantEffectStringID(c, ContestStringAppealNotWell2)
	} else {
		m.State.Run.Status[c].Appeal += appeal
		m.SetContestantEffectStringID(c, ContestStringWorkPreceding)
	}
}

func (m *ContestManager) contestEffectBetterWhenLater() {
	c := m.State.Run.AppealResults.Contestant
	whichTurn := m.State.Run.AppealResults.TurnOrder[c]
	if whichTurn == 0 {
		m.State.Run.Status[c].Appeal = 10
		m.SetContestantEffectStringID(c, ContestStringAppealNotShownWell)
		return
	}
	m.State.Run.Status[c].Appeal = 20 * int16(whichTurn)
	switch whichTurn {
	case 1:
		m.SetContestantEffectStringID(c, ContestStringAppealSlightlyWell)
	case 2:
		m.SetContestantEffectStringID(c, ContestStringAppealPrettyWell)
	default:
		m.SetContestantEffectStringID(c, ContestStringAppealExcellently)
	}
}

func (m *ContestManager) contestEffectQualityDependsOnTiming() {
	c := m.State.Run.AppealResults.Contestant
	rval := uint8(m.mainRNG().Random() % 10)
	var appeal int16
	switch {
	case rval < 3:
		appeal = 10
		m.SetContestantEffectStringID(c, ContestStringAppealNotVeryWell)
	case rval < 6:
		appeal = 20
		m.SetContestantEffectStringID(c, ContestStringAppealSlightlyWell2)
	case rval < 8:
		appeal = 40
		m.SetContestantEffectStringID(c, ContestStringAppealPrettyWell2)
	case rval < 9:
		appeal = 60
		m.SetContestantEffectStringID(c, ContestStringAppealVeryWell)
	default:
		appeal = 80
		m.SetContestantEffectStringID(c, ContestStringAppealExcellently2)
	}
	m.State.Run.Status[c].Appeal = appeal
}

func (m *ContestManager) contestEffectBetterIfSameType() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	turnOrder := int8(res.TurnOrder[c])
	if turnOrder == 0 {
		return
	}
	i := turnOrder - 1
	var j uint8
	for {
		for j = 0; j < constants.ContestantCount; j++ {
			if int8(res.TurnOrder[j]) == i {
				break
			}
		}
		if m.State.Run.Status[j].NoMoreTurns || m.State.Run.Status[j].Nervous || m.State.Run.Status[j].NumTurnsSkipped != 0 {
			i--
			if i < 0 {
				return
			}
		} else {
			break
		}
	}
	move := m.State.Run.Status[c].CurrMove
	if m.moveContestCategory(move) == m.moveContestCategory(m.State.Run.Status[j].CurrMove) {
		m.State.Run.Status[c].Appeal += int16(m.effectInfo(m.moveContestEffect(move)).Appeal) * 2
		m.SetContestantEffectStringID(c, ContestStringSameTypeGood)
	}
}

func (m *ContestManager) contestEffectBetterIfDiffType() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	if res.TurnOrder[c] == 0 {
		return
	}
	move := m.State.Run.Status[c].CurrMove
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if res.TurnOrder[c]-1 == res.TurnOrder[i] &&
			m.moveContestCategory(move) != m.moveContestCategory(m.State.Run.Status[i].CurrMove) {
			m.State.Run.Status[c].Appeal += int16(m.effectInfo(m.moveContestEffect(move)).Appeal) * 2
			m.SetContestantEffectStringID(c, ContestStringDiffTypeGood)
			break
		}
	}
}

func (m *ContestManager) contestEffectAffectedByPrevAppeal() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	if res.TurnOrder[c] == 0 {
		return
	}
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if res.TurnOrder[c]-1 == res.TurnOrder[i] {
			if m.State.Run.Status[c].Appeal > m.State.Run.Status[i].Appeal {
				m.State.Run.Status[c].Appeal *= 2
				m.SetContestantEffectStringID(c, ContestStringStoodOutAsMuch)
			} else if m.State.Run.Status[c].Appeal < m.State.Run.Status[i].Appeal {
				m.State.Run.Status[c].Appeal = 0
				m.SetContestantEffectStringID(c, ContestStringNotAsWell)
			}
		}
	}
}

func (m *ContestManager) contestEffectNextAppealEarlier() {
	if m.State.Run.AppealNumber == constants.ContestLastAppeal {
		return
	}
	c := m.State.Run.AppealResults.Contestant
	var turnOrder [constants.ContestantCount]uint8
	for i := 0; i < constants.ContestantCount; i++ {
		turnOrder[i] = m.State.Run.Status[i].NextTurnOrder
	}
	turnOrder[c] = constants.ContestantNone

	for i := uint8(0); i < constants.ContestantCount; i++ {
		found := false
		for j := uint8(0); j < constants.ContestantCount; j++ {
			if j != c && i == turnOrder[j] && turnOrder[j] == m.State.Run.Status[j].NextTurnOrder {
				turnOrder[j]++
				found = true
				break
			}
		}
		if !found {
			break
		}
	}

	turnOrder[c] = 0
	m.State.Run.Status[c].TurnOrderMod = 1
	for i := 0; i < constants.ContestantCount; i++ {
		m.State.Run.Status[i].NextTurnOrder = turnOrder[i]
	}
	m.State.Run.Status[c].TurnOrderModAction = 1
	m.SetContestantEffectStringID(c, ContestStringMoveUpLine)
}

func (m *ContestManager) contestEffectNextAppealLater() {
	if m.State.Run.AppealNumber == constants.ContestLastAppeal {
		return
	}
	c := m.State.Run.AppealResults.Contestant
	var turnOrder [constants.ContestantCount]uint8
	for i := 0; i < constants.ContestantCount; i++ {
		turnOrder[i] = m.State.Run.Status[i].NextTurnOrder
	}
	turnOrder[c] = constants.ContestantNone

	for i := int8(constants.ContestantCount - 1); i >= 0; i-- {
		found := false
		for j := uint8(0); j < constants.ContestantCount; j++ {
			if j != c && uint8(i) == turnOrder[j] && turnOrder[j] == m.State.Run.Status[j].NextTurnOrder {
				turnOrder[j]--
				found = true
				break
			}
		}
		if !found {
			break
		}
	}

	turnOrder[c] = constants.ContestantCount - 1
	m.State.Run.Status[c].TurnOrderMod = 1
	for i := 0; i < constants.ContestantCount; i++ {
		m.State.Run.Status[i].NextTurnOrder = turnOrder[i]
	}
	m.State.Run.Status[c].TurnOrderModAction = 2
	m.SetContestantEffectStringID(c, ContestStringMoveBackLine)
}

func (m *ContestManager) contestEffectScrambleNextTurnOrder() {
	if m.State.Run.AppealNumber == constants.ContestLastAppeal {
		return
	}
	c := m.State.Run.AppealResults.Contestant
	var turnOrder [constants.ContestantCount]uint8
	var unselected [constants.ContestantCount]uint8
	for i := uint8(0); i < constants.ContestantCount; i++ {
		turnOrder[i] = m.State.Run.Status[i].NextTurnOrder
		unselected[i] = i
	}
	for i := uint8(0); i < constants.ContestantCount; i++ {
		rval := uint8(m.mainRNG().Random() % uint16(constants.ContestantCount-int(i)))
		for j := uint8(0); j < constants.ContestantCount; j++ {
			if unselected[j] != constants.ContestantNone {
				if rval == 0 {
					turnOrder[j] = i
					unselected[j] = constants.ContestantNone
					break
				}
				rval--
			}
		}
	}
	for i := 0; i < constants.ContestantCount; i++ {
		m.State.Run.Status[i].NextTurnOrder = turnOrder[i]
		m.State.Run.Status[i].TurnOrderMod = 2
	}
	m.State.Run.Status[c].TurnOrderModAction = 3
	m.SetContestantEffectStringID(c, ContestStringScrambleOrder)
}

func (m *ContestManager) contestEffectBadlyStartleMonsWithGoodAppeals() {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	numJammed := 0
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if res.TurnOrder[c] > res.TurnOrder[i] {
			if m.State.Run.Status[i].Appeal > 0 {
				res.Jam = roundUp(m.State.Run.Status[i].Appeal / 2)
			} else {
				res.Jam = 10
			}
			res.JamQueue[0] = i
			res.JamQueue[1] = constants.ContestantNone
			if m.wasAtLeastOneOpponentJammed() {
				numJammed++
			}
		}
	}
	if numJammed == 0 {
		m.SetContestantEffectStringID2(c, ContestStringMessedUp2)
	}
	m.SetContestantEffectStringID(c, ContestStringAttemptStartle)
}

func (m *ContestManager) contestEffectBetterWhenAudienceExcited() {
	c := m.State.Run.AppealResults.Contestant
	var appeal int16
	switch m.State.Run.ApplauseLevel {
	case 0:
		appeal = 10
		m.SetContestantEffectStringID(c, ContestStringAppealNotVeryWell)
	case 1:
		appeal = 20
		m.SetContestantEffectStringID(c, ContestStringAppealSlightlyWell2)
	case 2:
		appeal = 30
		m.SetContestantEffectStringID(c, ContestStringAppealPrettyWell2)
	case 3:
		appeal = 50
		m.SetContestantEffectStringID(c, ContestStringAppealVeryWell)
	default:
		appeal = 60
		m.SetContestantEffectStringID(c, ContestStringAppealExcellently2)
	}
	m.State.Run.Status[c].Appeal = appeal
}

func (m *ContestManager) jamByMoveCategory(cat constants.ContestCategory) {
	res := &m.State.Run.AppealResults
	c := res.Contestant
	numJammed := 0
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if res.TurnOrder[c] > res.TurnOrder[i] {
			if cat == m.moveContestCategory(m.State.Run.Status[i].CurrMove) {
				res.Jam = 40
			} else {
				res.Jam = 10
			}
			res.JamQueue[0] = i
			res.JamQueue[1] = constants.ContestantNone
			if m.wasAtLeastOneOpponentJammed() {
				numJammed++
			}
		}
	}
	if numJammed == 0 {
		m.SetContestantEffectStringID2(c, ContestStringMessedUp2)
	}
}

func (m *ContestManager) canUnnerveContestant(i uint8) bool {
	m.State.Run.AppealResults.UnnervedPokes[i] = 1
	st := &m.State.Run.Status[i]
	if st.Immune {
		m.SetContestantEffectStringID(i, ContestStringAvoidSeeing)
		return false
	}
	if st.JamSafetyCount != 0 {
		st.JamSafetyCount--
		m.SetContestantEffectStringID(i, ContestStringAvertGaze)
		return false
	}
	return !st.NoMoreTurns && st.NumTurnsSkipped == 0
}

func (m *ContestManager) wasAtLeastOneOpponentJammed() bool {
	res := &m.State.Run.AppealResults
	var jamBuffer [constants.ContestantCount]int16

	for i := 0; i < len(res.JamQueue) && res.JamQueue[i] != constants.ContestantNone; i++ {
		contestant := res.JamQueue[i]
		if !m.canUnnerveContestant(contestant) {
			continue
		}
		res.Jam2 = res.Jam
		if m.State.Run.Status[contestant].MoreEasilyStartled {
			res.Jam2 *= 2
		}
		if m.State.Run.Status[contestant].Resistant {
			res.Jam2 = 10
			m.SetContestantEffectStringID(contestant, ContestStringLittleDistracted)
		} else {
			res.Jam2 -= int16(m.State.Run.Status[contestant].JamReduction)
			if res.Jam2 <= 0 {
				res.Jam2 = 0
				m.SetContestantEffectStringID(contestant, ContestStringNotFazed)
			} else {
				m.jamContestant(contestant, uint8(res.Jam2))
				m.SetStartledString(contestant, uint8(res.Jam2))
				jamBuffer[contestant] = res.Jam2
			}
		}
	}

	for i := 0; i < constants.ContestantCount; i++ {
		if jamBuffer[i] != 0 {
			return true
		}
	}
	return false
}

func (m *ContestManager) jamContestant(i uint8, jam uint8) {
	m.State.Run.Status[i].Appeal -= int16(jam)
	m.State.Run.Status[i].Jam += jam
}

func roundTowardsZero(score int16) int16 {
	absScore := score
	if absScore < 0 {
		absScore = -absScore
	}
	rem := absScore % 10
	if score < 0 {
		if rem != 0 {
			score -= 10 - rem
		}
	} else {
		score -= rem
	}
	return score
}

func roundUp(score int16) int16 {
	absScore := score
	if absScore < 0 {
		absScore = -absScore
	}
	rem := absScore % 10
	if rem != 0 {
		score += 10 - rem
	}
	return score
}
