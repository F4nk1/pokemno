// PBH Ref: src/battle_palace.c (sin header .h en PBH),
//
//	src/battle_gfx_sfx_util.c:147-315 (ChooseMoveAndTargetInBattlePalace rescatado desde [descartar] [grafico])
//
// Palacio Batalla: gestión del desafío, premios, rachas y selección autónoma de movimientos
// basada en la Naturaleza del Pokémon (Attack / Defense / Support).
//
// Corrección documentada de bug PBH (aprobada explícitamente):
//   - src/battle_palace.c:175 tenía un paréntesis mal colocado:
//     `palaceWinStreaks[battleMode][(lvlMode > palaceRecordWinStreaks[battleMode][lvlMode]) ? 1 : 0]`
//     sobrescribiendo récords mayores con rachas menores. Aquí se corrige a la comparación real
//     `palaceWinStreaks[bm][lvl] > palaceRecordWinStreaks[bm][lvl]`.
//   - src/battle_gfx_sfx_util.c:236 usa la versión `#ifdef BUGFIX` del desplazamiento `0xF << 8`
//     para el grupo Support en el desempate aleatorio.
//
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

var battlePalaceEarlyPrizes = [...]constants.Item{
	constants.ItemHPUp,
	constants.ItemProtein,
	constants.ItemIron,
	constants.ItemCalcium,
	constants.ItemCarbos,
	constants.ItemZinc,
}

var battlePalaceLatePrizes = [...]constants.Item{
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

var palaceWinStreakFlags = [2][constants.FrontierLvlModeCount]constants.FrontierStreakFlag{
	{constants.StreakPalaceSingles50, constants.StreakPalaceSinglesOpen},
	{constants.StreakPalaceDoubles50, constants.StreakPalaceDoublesOpen},
}

// CallBattlePalaceFunction despacha todas las subfunciones BATTLE_PALACE_FUNC_*
// (PBH: CallBattlePalaceFunction en src/battle_palace.c:79-82).
func (m *FrontierManager) CallBattlePalaceFunction(fn constants.BattlePalaceFunc) {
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
	case constants.BattlePalaceFuncInit:
		m.InitPalaceChallenge()
	case constants.BattlePalaceFuncGetData:
		m.getPalaceData(constants.PalaceData(arg5))
	case constants.BattlePalaceFuncSetData:
		m.setPalaceData(constants.PalaceData(arg5), arg6)
	case constants.BattlePalaceFuncGetCommentID:
		m.GetPalaceCommentID()
	case constants.BattlePalaceFuncSetOpponent:
		m.SetPalaceOpponent()
	case constants.BattlePalaceFuncGetOpponentIntro:
		if m.State.OpponentA < FrontierTrainersCount {
			m.CopyFrontierTrainerText(constants.FrontierBeforeText, m.State.OpponentA)
		}
	case constants.BattlePalaceFuncIncrementStreak:
		m.IncrementPalaceStreak()
	case constants.BattlePalaceFuncSave:
		m.SavePalaceChallenge(constants.ChallengeStatus(arg5))
	case constants.BattlePalaceFuncSetPrize:
		m.SetRandomPalacePrize()
	case constants.BattlePalaceFuncGivePrize:
		m.GivePalacePrize()
	}
}

// InitPalaceChallenge reinicia el desafío en el Palacio Batalla (PBH: src/battle_palace.c:84-98).
func (m *FrontierManager) InitPalaceChallenge() {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	m.State.ChallengeStatus = 0
	m.State.CurChallengeBattleNum = 0
	m.State.ChallengePaused = false
	m.State.DisableRecordBattle = false
	if bm < 2 && lvl < constants.FrontierLvlModeCount {
		if (m.State.WinStreakActiveFlags & palaceWinStreakFlags[bm][lvl]) == 0 {
			m.State.PalaceWinStreaks[bm][lvl] = 0
		}
	}
	if m.Session != nil && m.Session.Movement != nil {
		loc := m.Session.Movement.Location
		m.Session.Movement.SetDynamicWarp(loc.MapGroup, loc.MapNum, constants.WarpIDNone)
	}
	m.State.OpponentA = 0
}

func (m *FrontierManager) getPalaceData(field constants.PalaceData) {
	ws := m.ws()
	if ws == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	switch field {
	case constants.PalaceDataPrize:
		ws.SpecialVarResult = uint16(m.State.PalacePrize)
	case constants.PalaceDataWinStreak:
		if bm < 2 && lvl < constants.FrontierLvlModeCount {
			ws.SpecialVarResult = m.State.PalaceWinStreaks[bm][lvl]
		}
	case constants.PalaceDataWinStreakActive:
		if bm < 2 && lvl < constants.FrontierLvlModeCount &&
			(m.State.WinStreakActiveFlags&palaceWinStreakFlags[bm][lvl]) != 0 {
			ws.SpecialVarResult = 1
		} else {
			ws.SpecialVarResult = 0
		}
	}
}

func (m *FrontierManager) setPalaceData(field constants.PalaceData, val uint16) {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	switch field {
	case constants.PalaceDataPrize:
		m.State.PalacePrize = constants.Item(val)
	case constants.PalaceDataWinStreak:
		if bm < 2 && lvl < constants.FrontierLvlModeCount {
			m.State.PalaceWinStreaks[bm][lvl] = val
		}
	case constants.PalaceDataWinStreakActive:
		if bm < 2 && lvl < constants.FrontierLvlModeCount {
			if val != 0 {
				m.State.WinStreakActiveFlags |= palaceWinStreakFlags[bm][lvl]
			} else {
				m.State.WinStreakActiveFlags &^= palaceWinStreakFlags[bm][lvl]
			}
		}
	}
}

// GetPalaceCommentID devuelve el ID de comentario (0..4) según la racha del Palacio
// (PBH: GetPalaceCommentId en src/battle_palace.c:141-152).
func (m *FrontierManager) GetPalaceCommentID() uint16 {
	if m == nil || m.State == nil {
		return 0
	}
	bm := m.curBattleMode()
	lvl := m.State.LvlMode
	var streak uint16
	if bm < 2 && lvl < constants.FrontierLvlModeCount {
		streak = m.State.PalaceWinStreaks[bm][lvl]
	}
	var res uint16
	switch {
	case streak < 50:
		if m.Session != nil && m.Session.RNG != nil {
			res = m.Session.RNG.Random() % 3
		}
	case streak < 99:
		res = 3
	default:
		res = 4
	}
	if ws := m.ws(); ws != nil {
		ws.SpecialVarResult = res
	}
	return res
}

// SetPalaceOpponent elige el oponente del Palacio Batalla (PBH: SetPalaceOpponent en src/battle_palace.c:154-158).
func (m *FrontierManager) SetPalaceOpponent() uint16 {
	if m == nil || m.State == nil {
		return 0
	}
	var r uint16
	if m.Session != nil && m.Session.RNG != nil {
		r = m.Session.RNG.Random() % 255
	}
	m.State.OpponentA = uint16((5 * uint32(r)) / 64)
	m.SetBattleFacilityTrainerGfxID(m.State.OpponentA, 0)
	return m.State.OpponentA
}

// IncrementPalaceStreak incrementa la racha del Palacio Batalla y actualiza el récord
// corrigiendo el bug de paréntesis de src/battle_palace.c:175.
func (m *FrontierManager) IncrementPalaceStreak() {
	if m == nil || m.State == nil {
		return
	}
	bm := m.curBattleMode()
	lvl := m.State.LvlMode
	if bm >= 2 || lvl >= constants.FrontierLvlModeCount {
		return
	}
	if m.State.PalaceWinStreaks[bm][lvl] < constants.MaxStreak {
		m.State.PalaceWinStreaks[bm][lvl]++
		// BUGFIX respecto a PBH src/battle_palace.c:175 (paréntesis mal colocado en vanilla).
		if m.State.PalaceWinStreaks[bm][lvl] > m.State.PalaceRecordWinStreaks[bm][lvl] {
			m.State.PalaceRecordWinStreaks[bm][lvl] = m.State.PalaceWinStreaks[bm][lvl]
		}
	}
}

// SavePalaceChallenge guarda el reto del Palacio Batalla (PBH: src/battle_palace.c:181-188).
func (m *FrontierManager) SavePalaceChallenge(status constants.ChallengeStatus) {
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

// SetRandomPalacePrize elige el premio del Palacio según racha (> 41 -> LatePrizes) (PBH: src/battle_palace.c:190-199).
func (m *FrontierManager) SetRandomPalacePrize() constants.Item {
	if m == nil || m.State == nil {
		return constants.ItemNone
	}
	bm := m.curBattleMode()
	lvl := m.State.LvlMode
	var streak uint16
	if bm < 2 && lvl < constants.FrontierLvlModeCount {
		streak = m.State.PalaceWinStreaks[bm][lvl]
	}
	if streak > 41 {
		idx := 0
		if m.Session != nil && m.Session.RNG != nil {
			idx = int(m.Session.RNG.Random()) % len(battlePalaceLatePrizes)
		}
		m.State.PalacePrize = battlePalaceLatePrizes[idx]
	} else {
		idx := 0
		if m.Session != nil && m.Session.RNG != nil {
			idx = int(m.Session.RNG.Random()) % len(battlePalaceEarlyPrizes)
		}
		m.State.PalacePrize = battlePalaceEarlyPrizes[idx]
	}
	return m.State.PalacePrize
}

// GivePalacePrize entrega el premio pendiente del Palacio a la bolsa (PBH: src/battle_palace.c:201-213).
func (m *FrontierManager) GivePalacePrize() bool {
	if m == nil || m.State == nil {
		return false
	}
	ok := false
	if m.Session != nil && m.Session.Bag != nil && m.State.PalacePrize != constants.ItemNone {
		if m.Session.Bag.AddItem(m.State.PalacePrize, 1, m.Session.BagCtx) {
			m.State.PalacePrize = constants.ItemNone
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

// =========================================================================
// Selección autónoma de movimiento en Palacio Batalla
// (PBH: ChooseMoveAndTargetInBattlePalace en src/battle_gfx_sfx_util.c:147-315)
// =========================================================================

// PalaceMoveGroup clasifica un movimiento en Attack / Defense / Support para el Palacio Batalla.
type PalaceMoveGroup uint8

const (
	PalaceMoveGroupAttack  PalaceMoveGroup = 0
	PalaceMoveGroupDefense PalaceMoveGroup = 1
	PalaceMoveGroupSupport PalaceMoveGroup = 2
)

// GetBattlePalaceMoveGroup clasifica un movimiento en Attack, Defense o Support
// según su categoría y objetivo (PBH: GetBattlePalaceMoveGroup en src/battle_util.c).
func GetBattlePalaceMoveGroup(s *bstate.BattleState, move constants.Move) PalaceMoveGroup {
	if s == nil || s.Snap == nil || move == constants.MoveNone {
		return PalaceMoveGroupAttack
	}
	mi := s.Snap.GetMoveInfo(move)
	if mi.Category != constants.DamageCategoryStatus {
		if mi.Effect == constants.EffectReflectDamage || mi.Effect == constants.EffectBide {
			return PalaceMoveGroupDefense
		}
		return PalaceMoveGroupAttack
	}
	switch mi.Target {
	case constants.TargetUser, constants.TargetUserAndAlly, constants.TargetUserOrAlly, constants.TargetAlly:
		return PalaceMoveGroupDefense
	default:
		return PalaceMoveGroupSupport
	}
}

// ChoosePalaceMove elige ranura de movimiento y objetivo según la Naturaleza y PS del battler
// (PBH: ChooseMoveAndTargetInBattlePalace en src/battle_gfx_sfx_util.c:147-315).
func (m *FrontierManager) ChoosePalaceMove(s *bstate.BattleState, battler constants.BattlerID) (uint8, constants.BattlerID, bool) {
	if s == nil || int(battler) >= len(s.BattleMons) {
		return 0, 0, false
	}
	bm := &s.BattleMons[battler]

	// Determinar grupo preferido según Naturaleza y si PS < 50% (y no dormido)
	lowHP := bm.HP > 0 && bm.MaxHP > 0 && (bm.HP*2 < bm.MaxHP) && (bm.Status1&constants.Status1Sleep) == 0
	baseIdx := 0
	if lowHP {
		baseIdx = 2
	}

	var pct uint8
	if s.RNG != nil {
		pct = uint8(s.RNG.Random() % 100)
	}
	selectedGroup := PalaceMoveGroupSupport
	if s.Snap != nil {
		nat := entity.GetNatureFromPersonality(bm.Personality)
		percents := s.Snap.Natures[nat].BattlePalacePercents
		if percents[baseIdx] > pct {
			selectedGroup = PalaceMoveGroupAttack
		} else if percents[baseIdx+1] > pct {
			selectedGroup = PalaceMoveGroupDefense
		} else {
			selectedGroup = PalaceMoveGroupSupport
		}
	}

	// Filtrar movimientos usables que pertenecen al grupo elegido
	var matching []uint8
	var usable []uint8
	var groupCounts [3]int
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		mv := bm.Moves[i]
		if mv == constants.MoveNone || bm.PP[i] == 0 {
			continue
		}
		usable = append(usable, i)
		g := GetBattlePalaceMoveGroup(s, mv)
		groupCounts[g]++
		if g == selectedGroup {
			matching = append(matching, i)
		}
	}
	if len(usable) == 0 {
		return 0, 0, false
	}

	var chosenSlot uint8
	if len(matching) > 0 {
		idx := 0
		if s.RNG != nil {
			idx = int(s.RNG.Random()) % len(matching)
		}
		chosenSlot = matching[idx]
	} else {
		// Sin movimientos en el grupo deseado: comprobar si existe un único grupo con >= 2 movimientos (BUGFIX PBH L236)
		multiCount := 0
		multiGroup := PalaceMoveGroupAttack
		for g := PalaceMoveGroup(0); g < 3; g++ {
			if groupCounts[g] >= 2 {
				multiCount++
				multiGroup = g
			}
		}
		if multiCount == 1 {
			var pool []uint8
			for _, slot := range usable {
				if GetBattlePalaceMoveGroup(s, bm.Moves[slot]) == multiGroup {
					pool = append(pool, slot)
				}
			}
			idx := 0
			if s.RNG != nil && len(pool) > 0 {
				idx = int(s.RNG.Random()) % len(pool)
			}
			chosenSlot = pool[idx]
		} else {
			idx := 0
			if s.RNG != nil {
				idx = int(s.RNG.Random()) % len(usable)
			}
			chosenSlot = usable[idx]
		}
	}

	// Objetivo por defecto: rival directo
	target := battler ^ 1
	if s.Snap != nil {
		mi := s.Snap.GetMoveInfo(bm.Moves[chosenSlot])
		if mi.Target == constants.TargetUser || mi.Target == constants.TargetUserAndAlly {
			target = battler
		}
	}
	return chosenSlot, target, true
}
