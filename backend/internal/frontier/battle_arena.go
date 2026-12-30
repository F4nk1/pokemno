// PBH Ref: include/battle_arena.h, src/battle_arena.c
// Dojo Batalla: reto de 3 turnos con juicio Mente / Habilidad / Cuerpo, premios y rachas.
// Nota de portado: se descartan los sprites de iconos de juicio y la ventana gráfica del árbitro GBA.
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

var arenaShortStreakPrizes = [...]constants.Item{
	constants.ItemHPUp,
	constants.ItemProtein,
	constants.ItemIron,
	constants.ItemCalcium,
	constants.ItemCarbos,
	constants.ItemZinc,
}

var arenaLongStreakPrizes = [...]constants.Item{
	constants.ItemBrightPowder,
	constants.ItemWhiteHerb,
	constants.ItemQuickClaw,
	constants.ItemLeftovers,
	constants.ItemMentalHerb,
	constants.ItemKingsRock,
	constants.ItemFocusBand,
	constants.ItemScopeLens,
	constants.ItemChoiceBand,
}

// ArenaJudgmentSummary resume el veredicto puro de servidor tras 3 turnos en el Dojo Batalla.
type ArenaJudgmentSummary struct {
	MindWinner    int8 // 1=jugador, -1=rival, 0=empate
	SkillWinner   int8
	BodyWinner    int8
	PlayerScore   uint8
	OpponentScore uint8
	Result        constants.ArenaResult
}

// CallBattleArenaFunction despacha todas las subfunciones BATTLE_ARENA_FUNC_*
// (PBH: CallBattleArenaFunction en src/battle_arena.c:151-154).
func (m *FrontierManager) CallBattleArenaFunction(fn constants.BattleArenaFunc) {
	if m == nil || m.State == nil {
		return
	}
	ws := m.ws()
	var arg5, arg6 uint16
	if ws != nil {
		arg5 = ws.SpecialVar0x8005
		arg6 = ws.SpecialVar0x8006
	}
	switch fn {
	case constants.BattleArenaFuncInit:
		m.InitArenaChallenge()
	case constants.BattleArenaFuncGetData:
		m.getArenaData(constants.ArenaData(arg5))
	case constants.BattleArenaFuncSetData:
		m.setArenaData(constants.ArenaData(arg5), arg6)
	case constants.BattleArenaFuncSave:
		m.SaveArenaChallenge(constants.ChallengeStatus(arg5))
	case constants.BattleArenaFuncSetPrize:
		m.SetArenaPrize()
	case constants.BattleArenaFuncGivePrize:
		m.GiveArenaPrize()
	case constants.BattleArenaFuncGetTrainerName:
		m.State.LastBufferedName1 = m.GetFrontierTrainerName(m.State.OpponentA)
	}
}

// BattleArenaInitPoints inicializa a 0 los puntos de Mente y Habilidad y guarda el HP inicial
// (PBH: BattleArena_InitPoints en src/battle_arena.c:342-354).
func BattleArenaInitPoints(s *bstate.BattleState) {
	if s == nil {
		return
	}
	s.Struct.ArenaMindPoints = [constants.NumBattleSides]int8{}
	s.Struct.ArenaSkillPoints = [constants.NumBattleSides]int8{}
	s.Struct.ArenaStartHP[0] = s.BattleMons[0].HP
	s.Struct.ArenaStartHP[1] = s.BattleMons[1].HP
}

// BattleArenaAddMindPoints ajusta los puntos de Mente tras usar un movimiento
// (PBH: BattleArena_AddMindPoints en src/battle_arena.c:356-377).
func BattleArenaAddMindPoints(s *bstate.BattleState, battler constants.BattlerID) {
	if s == nil || s.Snap == nil || int(battler) >= len(s.Struct.ArenaMindPoints) {
		return
	}
	mi := s.Snap.GetMoveInfo(s.CurrentMove)
	switch mi.Effect {
	case constants.EffectFirstTurnOnly, constants.EffectProtect, constants.EffectEndure:
		s.Struct.ArenaMindPoints[battler]--
	default:
		if mi.Category != constants.DamageCategoryStatus &&
			mi.Effect != constants.EffectReflectDamage &&
			mi.Effect != constants.EffectBide {
			s.Struct.ArenaMindPoints[battler]++
		}
	}
}

// BattleArenaAddSkillPoints ajusta los puntos de Habilidad según efectividad y acierto
// (PBH: BattleArena_AddSkillPoints en src/battle_arena.c:379-412).
func BattleArenaAddSkillPoints(s *bstate.BattleState, battler constants.BattlerID) {
	if s == nil || int(battler) >= len(s.Struct.ArenaSkillPoints) {
		return
	}
	if s.Struct.UnableToUseMove {
		return
	}
	target := s.BattlerTarget
	flags := s.Struct.MoveResultFlags[target]
	unaffected := (flags & (constants.MoveResultMissed | constants.MoveResultDoesntAffectFoe | constants.MoveResultFailed)) != 0
	if unaffected {
		if (flags&constants.MoveResultMissed) == 0 || s.ProtectStructs[target].Protected == 0 {
			s.Struct.ArenaSkillPoints[battler] -= 2
		}
		return
	}
	superEff := (flags & constants.MoveResultSuperEffective) != 0
	notVeryEff := (flags & constants.MoveResultNotVeryEffective) != 0
	switch {
	case superEff && notVeryEff:
		s.Struct.ArenaSkillPoints[battler] += 1
	case superEff:
		s.Struct.ArenaSkillPoints[battler] += 2
	case notVeryEff:
		s.Struct.ArenaSkillPoints[battler] -= 1
	case s.ProtectStructs[battler].Protected == 0:
		s.Struct.ArenaSkillPoints[battler] += 1
	}
}

// DeductArenaSkillPoints resta 3 puntos de Habilidad cuando una habilidad del rival anula el movimiento
// (PBH: BattleArena_DeductSkillPoints en src/battle_arena.c:414-440).
func (m *FrontierManager) DeductArenaSkillPoints(s *bstate.BattleState, battler constants.BattlerID, stringID constants.StringID) {
	if s == nil || int(battler) >= len(s.Struct.ArenaSkillPoints) {
		return
	}
	switch stringID {
	case constants.StringIDPkmnsxmadeyuseless,
		constants.StringIDPkmnsxmadeitineffective,
		constants.StringIDPkmnsxpreventsflinching,
		constants.StringIDPkmnsxblocksy,
		constants.StringIDPkmnsxpreventsyloss,
		constants.StringIDPkmnsxmadeyineffective,
		constants.StringIDPkmnprotectedby,
		constants.StringIDPkmnpreventsusage,
		constants.StringIDPkmnrestoredhpusing,
		constants.StringIDPkmnpreventsromancewith,
		constants.StringIDPkmnpreventsconfusionwith,
		constants.StringIDPkmnraisedfirepowerwith,
		constants.StringIDPkmnanchorsitselfwith,
		constants.StringIDPkmnpreventsstatlosswith,
		constants.StringIDPkmnstayedawakeusing:
		s.Struct.ArenaSkillPoints[battler] -= 3
	}
}

// EvaluateArenaJudgment calcula el veredicto de Mente / Habilidad / Cuerpo tras 3 turnos
// (PBH: ShowJudgmentSprite + BattleArena_ShowJudgmentWindow en src/battle_arena.c:156-334).
func EvaluateArenaJudgment(s *bstate.BattleState) ArenaJudgmentSummary {
	var res ArenaJudgmentSummary
	if s == nil {
		res.Result = constants.ArenaResultTie
		return res
	}

	compare := func(p, o int32) int8 {
		switch {
		case p > o:
			res.PlayerScore += 2
			return 1
		case p < o:
			res.OpponentScore += 2
			return -1
		default:
			res.PlayerScore++
			res.OpponentScore++
			return 0
		}
	}

	res.MindWinner = compare(int32(s.Struct.ArenaMindPoints[0]), int32(s.Struct.ArenaMindPoints[1]))
	res.SkillWinner = compare(int32(s.Struct.ArenaSkillPoints[0]), int32(s.Struct.ArenaSkillPoints[1]))

	// Cuerpo: porcentaje de HP restante respecto al HP al inicio del combate de 3 turnos
	bodyRatio := func(hp, startHP uint16) int32 {
		if startHP == 0 {
			return 0
		}
		return (int32(hp) * 100) / int32(startHP)
	}
	pBody := bodyRatio(s.BattleMons[0].HP, s.Struct.ArenaStartHP[0])
	oBody := bodyRatio(s.BattleMons[1].HP, s.Struct.ArenaStartHP[1])
	res.BodyWinner = compare(pBody, oBody)

	switch {
	case res.PlayerScore > res.OpponentScore:
		res.Result = constants.ArenaResultPlayerWon
	case res.PlayerScore < res.OpponentScore:
		res.Result = constants.ArenaResultPlayerLost
	default:
		res.Result = constants.ArenaResultTie
	}
	return res
}

// InitArenaChallenge reinicia el desafío del Dojo Batalla (PBH: src/battle_arena.c:442-461).
func (m *FrontierManager) InitArenaChallenge() {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	m.State.ChallengeStatus = 0
	m.State.CurChallengeBattleNum = 0
	m.State.ChallengePaused = false
	m.State.DisableRecordBattle = false

	flag := constants.StreakArena50
	if lvl != constants.FrontierLvl50 {
		flag = constants.StreakArenaOpen
	}
	if lvl < constants.FrontierLvlModeCount && (m.State.WinStreakActiveFlags&flag) == 0 {
		m.State.ArenaWinStreaks[lvl] = 0
	}
	if m.Session != nil && m.Session.Movement != nil {
		loc := m.Session.Movement.Location
		m.Session.Movement.SetDynamicWarp(loc.MapGroup, loc.MapNum, constants.WarpIDNone)
	}
	m.State.OpponentA = 0
}

func (m *FrontierManager) getArenaData(field constants.ArenaData) {
	ws := m.ws()
	if ws == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	switch field {
	case constants.ArenaDataPrize:
		ws.SpecialVarResult = uint16(m.State.ArenaPrize)
	case constants.ArenaDataWinStreak:
		if lvl < constants.FrontierLvlModeCount {
			ws.SpecialVarResult = m.State.ArenaWinStreaks[lvl]
		}
	case constants.ArenaDataWinStreakActive:
		flag := constants.StreakArena50
		if lvl != constants.FrontierLvl50 {
			flag = constants.StreakArenaOpen
		}
		if (m.State.WinStreakActiveFlags & flag) != 0 {
			ws.SpecialVarResult = 1
		} else {
			ws.SpecialVarResult = 0
		}
	}
}

func (m *FrontierManager) setArenaData(field constants.ArenaData, val uint16) {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	switch field {
	case constants.ArenaDataPrize:
		m.State.ArenaPrize = constants.Item(val)
	case constants.ArenaDataWinStreak:
		if lvl < constants.FrontierLvlModeCount {
			m.State.ArenaWinStreaks[lvl] = val
		}
	case constants.ArenaDataWinStreakActive:
		flag := constants.StreakArena50
		if lvl != constants.FrontierLvl50 {
			flag = constants.StreakArenaOpen
		}
		if val != 0 {
			m.State.WinStreakActiveFlags |= flag
		} else {
			m.State.WinStreakActiveFlags &^= flag
		}
	}
}

// SaveArenaChallenge guarda el desafío del Dojo Batalla (PBH: src/battle_arena.c:515-522).
func (m *FrontierManager) SaveArenaChallenge(status constants.ChallengeStatus) {
	if m == nil || m.State == nil {
		return
	}
	m.ClearEnemyPartyAfterChallenge()
	m.State.ChallengeStatus = status
	if ws := m.ws(); ws != nil {
		ws.VarSet(constants.VarTempChallengeStatus, 0)
	}
	m.State.ChallengePaused = true
	m.SaveGameFrontier()
}

// SetArenaPrize selecciona premio según la racha (>41 -> LongStreakPrizes) (PBH: src/battle_arena.c:524-532).
func (m *FrontierManager) SetArenaPrize() constants.Item {
	if m == nil || m.State == nil {
		return constants.ItemNone
	}
	lvl := m.State.LvlMode
	var streak uint16
	if lvl < constants.FrontierLvlModeCount {
		streak = m.State.ArenaWinStreaks[lvl]
	}
	if streak > 41 {
		idx := 0
		if m.Session != nil && m.Session.RNG != nil {
			idx = int(m.Session.RNG.Random()) % len(arenaLongStreakPrizes)
		}
		m.State.ArenaPrize = arenaLongStreakPrizes[idx]
	} else {
		idx := 0
		if m.Session != nil && m.Session.RNG != nil {
			idx = int(m.Session.RNG.Random()) % len(arenaShortStreakPrizes)
		}
		m.State.ArenaPrize = arenaShortStreakPrizes[idx]
	}
	return m.State.ArenaPrize
}

// GiveArenaPrize entrega el premio del Dojo Batalla a la bolsa (PBH: src/battle_arena.c:534-546).
func (m *FrontierManager) GiveArenaPrize() bool {
	if m == nil || m.State == nil {
		return false
	}
	ok := false
	if m.Session != nil && m.Session.Bag != nil && m.State.ArenaPrize != constants.ItemNone {
		if m.Session.Bag.AddItem(m.State.ArenaPrize, 1, m.Session.BagCtx) {
			m.State.ArenaPrize = constants.ItemNone
			ok = true
		}
	}
	if ws := m.ws(); ws != nil {
		if ok {
			ws.SpecialVarResult = 1
		} else {
			ws.SpecialVarResult = 0
		}
	}
	return ok
}
