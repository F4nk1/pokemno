// PBH Ref: include/battle_dome.h, src/battle_dome.c
// Cúpula Batalla: torneo eliminatorio de 16 entrenadores (4 rondas), generación de
// llaves y semillas por estadísticas/tipos, simulación de combates NPC vs NPC
// (DecideRoundWinners / GetWinningMove), selección 2 de 3 del oponente por
// efectividad de tipos (GetDomeTrainerSelectedMons) y estilos de combate.
// Nota de portado: se descarta el subsistema visual GBA del árbol y tarjetas
// (BG/OAM/HBlank/VBlank/Sprites en src/battle_dome.c), exponiendo las consultas
// de estado del torneo y tarjetas como datos puros.
// Correcciones PBH aplicadas (#ifdef BUGFIX en src/battle_dome.c):
//   - CreateDomeOpponentMon (L2172): usar DOME_TRAINERS[tournamentTrainerId].trainerId
//     en vez de tournamentTrainerId al calcular IVs fijos.
//   - GetTypeEffectivenessPoints (L2401): retornar 8 inmediatamente para Levitate+Ground
//     en EFFECTIVENESS_MODE_BAD.
//   - DecideRoundWinners (L5893): reiniciar points1 = 0 y points2 = 0 en cada iteración.
//
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const (
	effectivenessModeGood   = 0
	effectivenessModeBad    = 1
	effectivenessModeAIVsAI = 2

	domeTypeX0   = 0
	domeTypeX025 = 5
	domeTypeX050 = 10
	domeTypeX1   = 20
	domeTypeX2   = 40
	domeTypeX4   = 80

	tourneySideLeft  = 0
	tourneySideRight = 1
)

// Tablas de emparejamiento del árbol del torneo (PBH: src/battle_dome.c:760-1062).
var domeTourneyTreeTrainerIDs = [constants.DomeTournamentTrainersCount]uint8{
	0, 8, 12, 4, 7, 15, 11, 3, 2, 10, 14, 6, 5, 13, 9, 1,
}

var domeTourneyTreeTrainerOpponentIDs = [constants.DomeTournamentTrainersCount]uint8{
	0, 8, 4, 12, 7, 15, 3, 11, 2, 10, 6, 14, 5, 13, 1, 9,
}

var domeIDToOpponentID = [constants.DomeTournamentTrainersCount][constants.DomeRoundsCount]uint8{
	0:  {8, 0, 4, 8},
	1:  {9, 12, 8, 0},
	2:  {10, 8, 12, 0},
	3:  {11, 4, 0, 8},
	4:  {12, 0, 4, 8},
	5:  {13, 12, 8, 0},
	6:  {14, 8, 12, 0},
	7:  {15, 4, 0, 8},
	8:  {0, 0, 4, 8},
	9:  {1, 12, 8, 0},
	10: {2, 8, 12, 0},
	11: {3, 4, 0, 8},
	12: {4, 0, 4, 8},
	13: {5, 12, 8, 0},
	14: {6, 8, 12, 0},
	15: {7, 4, 0, 8},
}

var domeTrainerSide = [constants.DomeTournamentTrainersCount]uint8{
	tourneySideLeft,
	tourneySideRight,
	tourneySideRight,
	tourneySideLeft,
	tourneySideLeft,
	tourneySideRight,
	tourneySideRight,
	tourneySideLeft,
	tourneySideLeft,
	tourneySideRight,
	tourneySideRight,
	tourneySideLeft,
	tourneySideLeft,
	tourneySideRight,
	tourneySideRight,
	tourneySideLeft,
}

var domeTrainerAndRoundToMatchCard = [constants.DomeTournamentTrainersCount / 2][constants.DomeRoundsCount]uint8{
	{16, 24, 28, 30},
	{17, 24, 28, 30},
	{18, 25, 28, 30},
	{19, 25, 28, 30},
	{20, 26, 29, 30},
	{21, 26, 29, 30},
	{22, 27, 29, 30},
	{23, 27, 29, 30},
}

var domeTournamentIDToPairedTrainerIDs = [constants.DomeTournamentTrainersCount]uint8{
	0, 15, 8, 7, 3, 12, 11, 4, 1, 14, 9, 6, 2, 13, 10, 5,
}

// sCompetitorRangeByMatch: [offset en domeTourneyTreeTrainerIDs, count, round].
var domeCompetitorRangeByMatch = [constants.DomeTournamentMatchesCount][3]uint8{
	{0, 2, uint8(constants.DomeRound1)},
	{2, 2, uint8(constants.DomeRound1)},
	{4, 2, uint8(constants.DomeRound1)},
	{6, 2, uint8(constants.DomeRound1)},
	{8, 2, uint8(constants.DomeRound1)},
	{10, 2, uint8(constants.DomeRound1)},
	{12, 2, uint8(constants.DomeRound1)},
	{14, 2, uint8(constants.DomeRound1)},
	{0, 4, uint8(constants.DomeRound2)},
	{4, 4, uint8(constants.DomeRound2)},
	{8, 4, uint8(constants.DomeRound2)},
	{12, 4, uint8(constants.DomeRound2)},
	{0, 8, uint8(constants.DomeSemifinal)},
	{8, 8, uint8(constants.DomeSemifinal)},
	{0, 16, uint8(constants.DomeFinal)},
}

var domeWinStreakFlags = [2][constants.FrontierLvlModeCount]constants.FrontierStreakFlag{
	{constants.StreakDomeSingles50, constants.StreakDomeSinglesOpen},
	{constants.StreakDomeDoubles50, constants.StreakDomeDoublesOpen},
}

var domeRoundNames = [constants.DomeRoundsCount]string{
	constants.DomeRound1:    "Round 1",
	constants.DomeRound2:    "Round 2",
	constants.DomeSemifinal: "Semifinal",
	constants.DomeFinal:     "Final",
}

// Umbrales de estilo de combate (PBH: sBattleStyleThresholds en src/battle_dome.c:164-198).
var domeBattleStyleThresholds = [constants.NumBattleStyles - 1][constants.NumMovePointTypes]uint8{
	constants.DomeBattleStyleRisky:           {constants.MovePointsRisky: 1},
	constants.DomeBattleStyleStall:           {constants.MovePointsHeal: 2, constants.MovePointsStatus: 1, constants.MovePointsDef: 2},
	constants.DomeBattleStyleVaried:          {constants.MovePointsCombo: 1, constants.MovePointsStatRaise: 1, constants.MovePointsStatLower: 1, constants.MovePointsHeal: 1, constants.MovePointsStatus: 1, constants.MovePointsDef: 1},
	constants.DomeBattleStyleComboHigh:       {constants.MovePointsCombo: 3},
	constants.DomeBattleStyleRareMoves:       {constants.MovePointsRare: 2},
	constants.DomeBattleStyleRareMove:        {constants.MovePointsRare: 1},
	constants.DomeBattleStyleHP:              {constants.MovePointsHeal: 3},
	constants.DomeBattleStyleStorePower:      {constants.MovePointsStatRaise: 1, constants.MovePointsHeal: 1},
	constants.DomeBattleStyleEnfeebleLow:     {constants.MovePointsStatLower: 1, constants.MovePointsStatus: 1},
	constants.DomeBattleStyleLuck:            {constants.MovePointsLuck: 2},
	constants.DomeBattleStyleRegal:           {constants.MovePointsStatRaise: 1, constants.MovePointsHeal: 1, constants.MovePointsDef: 1, constants.MovePointsPopular: 1, constants.MovePointsStrong: 1},
	constants.DomeBattleStyleLowPP:           {constants.MovePointsLowPP: 3},
	constants.DomeBattleStyleStatusAtk:       {constants.MovePointsStatRaise: 1, constants.MovePointsStatus: 1},
	constants.DomeBattleStyleEndure:          {constants.MovePointsHeal: 2, constants.MovePointsDef: 2},
	constants.DomeBattleStyleStatus:          {constants.MovePointsStatus: 2},
	constants.DomeBattleStyleStraightforward: {constants.MovePointsAccurate: 3, constants.MovePointsStrong: 3},
	constants.DomeBattleStyleAggressive:      {constants.MovePointsStrong: 4},
	constants.DomeBattleStyleDef:             {constants.MovePointsDef: 3},
	constants.DomeBattleStyleEnfeebleHigh:    {constants.MovePointsStatLower: 2, constants.MovePointsStatus: 2},
	constants.DomeBattleStylePopularPower:    {constants.MovePointsPowerful: 3, constants.MovePointsPopular: 3},
	constants.DomeBattleStyleComboLow:        {constants.MovePointsCombo: 2},
	constants.DomeBattleStyleAccurate:        {constants.MovePointsHeal: 1, constants.MovePointsAccurate: 3},
	constants.DomeBattleStylePowerful:        {constants.MovePointsPowerful: 4},
	constants.DomeBattleStyleAtkOverDef:      {constants.MovePointsDmg: 7},
	constants.DomeBattleStyleDefOverAtk:      {constants.MovePointsDef: 4},
	constants.DomeBattleStylePopularStrong:   {constants.MovePointsPopular: 2, constants.MovePointsStrong: 4},
	constants.DomeBattleStyleEffects:         {constants.MovePointsEffect: 4},
	constants.DomeBattleStyleBalanced:        {},
}

// CallBattleDomeFunction despacha todas las subfunciones BATTLE_DOME_FUNC_*
// (PBH: CallBattleDomeFunction en src/battle_dome.c:1762-1765).
func (m *FrontierManager) CallBattleDomeFunction(fn constants.BattleDomeFunc) {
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
	case constants.BattleDomeFuncInit:
		m.InitDomeChallenge()
	case constants.BattleDomeFuncGetData:
		m.getDomeData(constants.DomeData(arg5))
	case constants.BattleDomeFuncSetData:
		m.setDomeData(constants.DomeData(arg5), arg6)
	case constants.BattleDomeFuncGetRoundText:
		round := m.State.CurChallengeBattleNum
		if int(round) < len(domeRoundNames) {
			m.State.LastBufferedName1 = domeRoundNames[round]
		}
	case constants.BattleDomeFuncGetOpponentName:
		round := m.State.CurChallengeBattleNum
		if int(round) < len(domeRoundNames) {
			m.State.LastBufferedName1 = domeRoundNames[round]
		}
		m.State.LastBufferedName2 = m.CopyDomeTrainerName(m.State.OpponentA)
	case constants.BattleDomeFuncInitOpponentParty:
		m.CreateDomeOpponentMons(uint16(m.TrainerIdToDomeTournamentId(m.State.OpponentA)))
	case constants.BattleDomeFuncShowOpponentInfo,
		constants.BattleDomeFuncShowTourneyTree,
		constants.BattleDomeFuncShowPrevTourneyTree,
		constants.BattleDomeFuncShowStaticTourneyTree:
		// UI gráfica de árbol/tarjeta delegada al cliente; estado disponible en State.DomeTrainers.
	case constants.BattleDomeFuncSetOpponentID:
		m.State.OpponentA = m.TrainerIdOfPlayerOpponent()
	case constants.BattleDomeFuncSetOpponentGfx:
		m.SetBattleFacilityTrainerGfxID(m.State.OpponentA, 0)
	case constants.BattleDomeFuncResolveWinners:
		m.ResolveDomeRoundWinners(constants.DomeMatchOutcome(arg5))
	case constants.BattleDomeFuncSave:
		m.ClearEnemyPartyAfterChallenge()
		m.State.ChallengeStatus = constants.ChallengeStatus(arg5)
		if ws != nil {
			ws.VarSet(constants.VarTempChallengeStatus, 0)
		}
		m.State.ChallengePaused = true
		m.SaveGameFrontier()
	case constants.BattleDomeFuncIncrementStreak:
		m.IncrementDomeStreaks()
	case constants.BattleDomeFuncSetTrainers:
		m.State.InTentMode = false
	case constants.BattleDomeFuncResetSketch:
		m.ResetDomeSketchedMoves()
	case constants.BattleDomeFuncRestoreHeldItems:
		m.RestoreDomePlayerPartyHeldItems()
	case constants.BattleDomeFuncReduceParty:
		m.ReducePlayerPartyToSelectedMons()
	case constants.BattleDomeFuncCompareSeeds:
		if ws != nil {
			if m.TrainerIdToDomeTournamentId(m.State.OpponentA) > m.TrainerIdToDomeTournamentId(uint16(constants.TrainerPlayer)) {
				ws.SpecialVarResult = 1
			} else {
				ws.SpecialVarResult = 2
			}
		}
	case constants.BattleDomeFuncGetWinnerName:
		m.State.InTentMode = false
		for i := 0; i < constants.DomeTournamentTrainersCount; i++ {
			if !m.State.DomeTrainers[i].IsEliminated {
				m.State.LastBufferedName1 = m.CopyDomeTrainerName(m.State.DomeTrainers[i].TrainerID)
				break
			}
		}
	case constants.BattleDomeFuncInitResultsTree:
		m.InitRandomTourneyTreeResults()
	case constants.BattleDomeFuncInitTrainers:
		m.InitDomeTrainers()
	}
}

// InitDomeChallenge inicializa una entrada al torneo de la Cúpula (PBH: InitDomeChallenge en src/battle_dome.c:1767-1782).
func (m *FrontierManager) InitDomeChallenge() {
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
		if (m.State.WinStreakActiveFlags & domeWinStreakFlags[bm][lvl]) == 0 {
			m.State.DomeWinStreaks[bm][lvl] = 0
		}
	}
	if m.Session != nil && m.Session.Movement != nil {
		loc := m.Session.Movement.Location
		m.Session.Movement.SetDynamicWarp(loc.MapGroup, loc.MapNum, constants.WarpIDNone)
	}
	m.State.OpponentA = 0
}

func (m *FrontierManager) getDomeData(field constants.DomeData) {
	ws := m.ws()
	if ws == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	if bm >= 2 {
		bm = 0
	}
	switch field {
	case constants.DomeDataWinStreak:
		if lvl < constants.FrontierLvlModeCount {
			ws.SpecialVarResult = m.State.DomeWinStreaks[bm][lvl]
		}
	case constants.DomeDataWinStreakActive:
		if lvl < constants.FrontierLvlModeCount && (m.State.WinStreakActiveFlags&domeWinStreakFlags[bm][lvl]) != 0 {
			ws.SpecialVarResult = 1
		} else {
			ws.SpecialVarResult = 0
		}
	case constants.DomeDataAttemptedSingles50:
		ws.SpecialVarResult = boolToU16(m.State.DomeAttemptedSingles50)
	case constants.DomeDataAttemptedSinglesOpen:
		ws.SpecialVarResult = boolToU16(m.State.DomeAttemptedSinglesOpen)
	case constants.DomeDataHasWonSingles50:
		ws.SpecialVarResult = boolToU16(m.State.DomeHasWonSingles50)
	case constants.DomeDataHasWonSinglesOpen:
		ws.SpecialVarResult = boolToU16(m.State.DomeHasWonSinglesOpen)
	case constants.DomeDataAttemptedChallenge:
		if bm == constants.FrontierModeDoubles {
			if lvl != constants.FrontierLvl50 {
				ws.SpecialVarResult = boolToU16(m.State.DomeAttemptedDoublesOpen)
			} else {
				ws.SpecialVarResult = boolToU16(m.State.DomeAttemptedDoubles50)
			}
		} else {
			if lvl != constants.FrontierLvl50 {
				ws.SpecialVarResult = boolToU16(m.State.DomeAttemptedSinglesOpen)
			} else {
				ws.SpecialVarResult = boolToU16(m.State.DomeAttemptedSingles50)
			}
		}
	case constants.DomeDataHasWonChallenge:
		if bm == constants.FrontierModeDoubles {
			if lvl != constants.FrontierLvl50 {
				ws.SpecialVarResult = boolToU16(m.State.DomeHasWonDoublesOpen)
			} else {
				ws.SpecialVarResult = boolToU16(m.State.DomeHasWonDoubles50)
			}
		} else {
			if lvl != constants.FrontierLvl50 {
				ws.SpecialVarResult = boolToU16(m.State.DomeHasWonSinglesOpen)
			} else {
				ws.SpecialVarResult = boolToU16(m.State.DomeHasWonSingles50)
			}
		}
	case constants.DomeDataSelectedMons:
		for i := range m.State.SelectedOrderFromParty {
			m.State.SelectedOrderFromParty[i] = 0
		}
		m.State.SelectedOrderFromParty[0] = uint8(m.State.SelectedPartyMons[3] & 0xFF)
		m.State.SelectedOrderFromParty[1] = uint8(m.State.SelectedPartyMons[3] >> 8)
	case constants.DomeDataPrevTourneyType:
		val := int(m.State.DomeLvlMode)*2 - 3 + int(m.State.DomeBattleMode)
		if val < 0 {
			val = 0
		}
		ws.SpecialVarResult = uint16(val)
	}
}

func (m *FrontierManager) setDomeData(field constants.DomeData, val uint16) {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	if bm >= 2 {
		bm = 0
	}
	switch field {
	case constants.DomeDataWinStreak:
		if lvl < constants.FrontierLvlModeCount {
			m.State.DomeWinStreaks[bm][lvl] = val
		}
	case constants.DomeDataWinStreakActive:
		if lvl < constants.FrontierLvlModeCount {
			if val != 0 {
				m.State.WinStreakActiveFlags |= domeWinStreakFlags[bm][lvl]
			} else {
				m.State.WinStreakActiveFlags &^= domeWinStreakFlags[bm][lvl]
			}
		}
	case constants.DomeDataAttemptedSingles50:
		m.State.DomeAttemptedSingles50 = val != 0
	case constants.DomeDataAttemptedSinglesOpen:
		m.State.DomeAttemptedSinglesOpen = val != 0
	case constants.DomeDataHasWonSingles50:
		m.State.DomeHasWonSingles50 = val != 0
	case constants.DomeDataHasWonSinglesOpen:
		m.State.DomeHasWonSinglesOpen = val != 0
	case constants.DomeDataAttemptedChallenge:
		if bm == constants.FrontierModeDoubles {
			if lvl != constants.FrontierLvl50 {
				m.State.DomeAttemptedDoublesOpen = val != 0
			} else {
				m.State.DomeAttemptedDoubles50 = val != 0
			}
		} else {
			if lvl != constants.FrontierLvl50 {
				m.State.DomeAttemptedSinglesOpen = val != 0
			} else {
				m.State.DomeAttemptedSingles50 = val != 0
			}
		}
	case constants.DomeDataHasWonChallenge:
		if bm == constants.FrontierModeDoubles {
			if lvl != constants.FrontierLvl50 {
				m.State.DomeHasWonDoublesOpen = val != 0
			} else {
				m.State.DomeHasWonDoubles50 = val != 0
			}
		} else {
			if lvl != constants.FrontierLvl50 {
				m.State.DomeHasWonSinglesOpen = val != 0
			} else {
				m.State.DomeHasWonSingles50 = val != 0
			}
		}
	case constants.DomeDataSelectedMons:
		m.State.SelectedPartyMons[3] = uint16(m.State.SelectedOrderFromParty[0]) | (uint16(m.State.SelectedOrderFromParty[1]) << 8)
	}
}

// InitDomeTrainers genera los 16 competidores, sus equipos de 3, calcula sus puntajes de
// siembra, ordena las llaves y coloca a Tactio si corresponde (PBH: InitDomeTrainers en src/battle_dome.c:1917-2114).
func (m *FrontierManager) InitDomeTrainers() {
	if m == nil || m.State == nil {
		return
	}
	snap := m.snapshot()
	m.State.InTentMode = false
	var rankingScores [constants.DomeTournamentTrainersCount]uint16
	var statValues [constants.NumStats]int

	m.State.DomeLvlMode = m.State.LvlMode + 1
	m.State.DomeBattleMode = m.curBattleMode() + 1

	m.State.DomeTrainers[0] = BattleDomeTrainer{TrainerID: uint16(constants.TrainerPlayer)}

	if m.Session != nil && m.Session.Party != nil {
		for i := 0; i < constants.FrontierPartySize; i++ {
			sel := m.State.SelectedPartyMons[i]
			if sel == 0 || int(sel-1) >= len(m.Session.Party.Mons) {
				continue
			}
			mon := &m.Session.Party.Mons[sel-1]
			m.State.DomeMonIDs[0][i] = constants.FrontierMonID(mon.Box.Species)
			m.State.DomePlayerPartyData[i] = DomeMonData{
				Moves:  mon.Box.Moves,
				EVs:    mon.Box.EVs,
				Nature: entity.GetNature(mon),
			}
		}
	}

	streak := m.GetCurrentFacilityWinStreak()
	for i := 1; i < constants.DomeTournamentTrainersCount; i++ {
		var trainerID uint16
		challengeNum := streak
		if i <= 5 {
			challengeNum = streak + 1
		}
		for guard := 0; guard < 10000; guard++ {
			trainerID = m.GetRandomScaledFrontierTrainerID(uint8(challengeNum), 0)
			dup := false
			for j := 1; j < i; j++ {
				if m.State.DomeTrainers[j].TrainerID == trainerID {
					dup = true
					break
				}
			}
			if !dup {
				break
			}
		}
		m.State.DomeTrainers[i] = BattleDomeTrainer{TrainerID: trainerID}

		var chosenSpecies [constants.FrontierPartySize]constants.SpeciesID
		for j := 0; j < constants.FrontierPartySize; j++ {
			var monID constants.FrontierMonID
			for guard := 0; guard < 10000; guard++ {
				monID = m.GetRandomFrontierMonFromSet(trainerID)
				fmon, ok := m.getFacilityMon(monID)
				if !ok {
					break
				}
				conflict := false
				for k := 0; k < j; k++ {
					prevID := m.State.DomeMonIDs[i][k]
					prevMon, _ := m.getFacilityMon(prevID)
					if prevID == monID ||
						chosenSpecies[0] == fmon.Species ||
						chosenSpecies[1] == fmon.Species ||
						(prevMon.HeldItem != constants.ItemNone && prevMon.HeldItem == fmon.HeldItem) {
						conflict = true
						break
					}
				}
				if !conflict {
					break
				}
			}
			m.State.DomeMonIDs[i][j] = monID
			if fmon, ok := m.getFacilityMon(monID); ok {
				chosenSpecies[j] = fmon.Species
			}
		}
	}

	// Puntaje de siembra del jugador.
	var monTypesBits uint32
	if m.Session != nil && m.Session.Party != nil {
		for i := 0; i < constants.FrontierPartySize; i++ {
			sel := m.State.SelectedPartyMons[i]
			if sel == 0 || int(sel-1) >= len(m.Session.Party.Mons) {
				continue
			}
			mon := &m.Session.Party.Mons[sel-1]
			rankingScores[0] += mon.Attack + mon.Defense + mon.SpAttack + mon.SpDefense + mon.Speed + mon.MaxHP
			if snap != nil {
				sp := speciesInfo(snap, mon.Box.Species)
				monTypesBits |= 1 << sp.Types[0]
				monTypesBits |= 1 << sp.Types[1]
			}
		}
	}
	monLevel := int(m.SetFacilityPtrsGetLevel())
	rankingScores[0] += uint16((countSetBits32(monTypesBits) * monLevel) / 20)

	// Puntaje de siembra de los 15 rivales.
	for i := 1; i < constants.DomeTournamentTrainersCount; i++ {
		monTypesBits = 0
		ivs := GetFrontierTrainerFixedIVs(m.State.DomeTrainers[i].TrainerID)
		for j := 0; j < constants.FrontierPartySize; j++ {
			fmon, ok := m.getFacilityMon(m.State.DomeMonIDs[i][j])
			if !ok {
				continue
			}
			m.calcDomeMonStats(&fmon, monLevel, ivs, &statValues)
			rankingScores[i] += uint16(statValues[constants.StatAtk] +
				statValues[constants.StatDef] +
				statValues[constants.StatSpAtk] +
				statValues[constants.StatSpDef] +
				statValues[constants.StatSpeed] +
				statValues[constants.StatHP])
			if snap != nil {
				sp := speciesInfo(snap, fmon.Species)
				monTypesBits |= 1 << sp.Types[0]
				monTypesBits |= 1 << sp.Types[1]
			}
		}
		rankingScores[i] += uint16((countSetBits32(monTypesBits) * monLevel) / 20)
	}

	// Ordenar por puntaje descendente (desempate: jugador primero, luego trainerId menor).
	for i := 0; i < constants.DomeTournamentTrainersCount-1; i++ {
		for j := i + 1; j < constants.DomeTournamentTrainersCount; j++ {
			if rankingScores[i] < rankingScores[j] {
				m.swapDomeTrainers(i, j, &rankingScores)
			} else if rankingScores[i] == rankingScores[j] {
				if m.State.DomeTrainers[j].TrainerID == uint16(constants.TrainerPlayer) ||
					(m.State.DomeTrainers[i].TrainerID != uint16(constants.TrainerPlayer) &&
						m.State.DomeTrainers[i].TrainerID > m.State.DomeTrainers[j].TrainerID) {
					m.swapDomeTrainers(i, j, &rankingScores)
				}
			}
		}
	}

	// Si Tactio (As de la Cúpula) está listo, se coloca en la llave opuesta al jugador.
	if m.GetFrontierBrainStatus() != constants.FrontierBrainNotReady {
		playerIdx := m.TrainerIdToDomeTournamentId(uint16(constants.TrainerPlayer))
		brainSlot := 1
		if playerIdx < constants.DomeTournamentTrainersCount && domeTrainerSide[playerIdx] != tourneySideLeft {
			brainSlot = 0
		}
		m.State.DomeTrainers[brainSlot].TrainerID = uint16(constants.TrainerFrontierBrain)
		for i := 0; i < constants.FrontierPartySize; i++ {
			m.State.DomeMonIDs[brainSlot][i] = constants.FrontierMonID(m.GetFrontierBrainMonSpecies(uint8(i)))
		}
	}
}

func (m *FrontierManager) calcDomeMonStats(fmon *model.TrainerMon, level int, ivs uint8, stats *[constants.NumStats]int) {
	snap := m.snapshot()
	if snap == nil {
		return
	}
	sp := speciesInfo(snap, fmon.Species)
	if fmon.Species == constants.SpeciesShedinja {
		stats[constants.StatHP] = 1
	} else {
		n := 2 * int(sp.BaseHP)
		stats[constants.StatHP] = (((n + int(ivs) + int(fmon.EV[constants.StatHP])/4) * level) / 100) + level + 10
	}
	calcOne := func(base uint8, statIdx constants.Stat) {
		val := (((2*int(base) + int(ivs) + int(fmon.EV[statIdx])/4) * level) / 100) + 5
		stats[statIdx] = int(uint8(entity.ModifyStatByNature(snap, fmon.Nature, uint16(val), statIdx)))
	}
	calcOne(sp.BaseAttack, constants.StatAtk)
	calcOne(sp.BaseDefense, constants.StatDef)
	calcOne(sp.BaseSpeed, constants.StatSpeed)
	calcOne(sp.BaseSpAttack, constants.StatSpAtk)
	calcOne(sp.BaseSpDefense, constants.StatSpDef)
}

func (m *FrontierManager) swapDomeTrainers(id1, id2 int, scores *[constants.DomeTournamentTrainersCount]uint16) {
	scores[id1], scores[id2] = scores[id2], scores[id1]
	m.State.DomeTrainers[id1].TrainerID, m.State.DomeTrainers[id2].TrainerID = m.State.DomeTrainers[id2].TrainerID, m.State.DomeTrainers[id1].TrainerID
	m.State.DomeMonIDs[id1], m.State.DomeMonIDs[id2] = m.State.DomeMonIDs[id2], m.State.DomeMonIDs[id1]
}

// CreateDomeOpponentMons genera los 2 Pokémon elegidos por el rival para el combate
// (PBH: CreateDomeOpponentMons en src/battle_dome.c:2183-2217).
func (m *FrontierManager) CreateDomeOpponentMons(tournamentTrainerID uint16) {
	if m == nil || m.State == nil || int(tournamentTrainerID) >= constants.DomeTournamentTrainersCount {
		return
	}
	m.zeroEnemyParty()
	selectedBits := m.GetDomeTrainerSelectedMons(int(tournamentTrainerID))
	otID := m.rng().Random32()
	level := m.SetFacilityPtrsGetLevel()
	// BUGFIX PBH (src/battle_dome.c:2172): usar DomeTrainers[tournamentTrainerID].TrainerID para IVs fijos.
	fixedIV := GetFrontierTrainerFixedIVs(m.State.DomeTrainers[tournamentTrainerID].TrainerID)

	monsCount := 0
	if m.rng().Random()%10 > 5 {
		bits := selectedBits
		for i := 0; i < constants.FrontierPartySize; i++ {
			if (bits & 1) != 0 {
				if fmon, ok := m.getFacilityMon(m.State.DomeMonIDs[tournamentTrainerID][i]); ok && monsCount < len(m.EnemyParty.Mons) {
					m.CreateFacilityMon(&fmon, uint16(level), fixedIV, otID, 0, &m.EnemyParty.Mons[monsCount])
					monsCount++
				}
			}
			bits >>= 1
		}
	} else {
		bits := selectedBits
		for i := constants.FrontierPartySize - 1; i >= 0; i-- {
			if (bits & (1 << (constants.FrontierPartySize - 1))) != 0 {
				if fmon, ok := m.getFacilityMon(m.State.DomeMonIDs[tournamentTrainerID][i]); ok && monsCount < len(m.EnemyParty.Mons) {
					m.CreateFacilityMon(&fmon, uint16(level), fixedIV, otID, 0, &m.EnemyParty.Mons[monsCount])
					monsCount++
				}
			}
			bits <<= 1
		}
	}
}

// GetDomeTrainerSelectedMons devuelve un bitmask de 2 de los 3 Pokémon del rival en la Cúpula
// (PBH: GetDomeTrainerSelectedMons en src/battle_dome.c:2227-2243).
func (m *FrontierManager) GetDomeTrainerSelectedMons(tournamentTrainerID int) int {
	if m == nil || m.State == nil || tournamentTrainerID < 0 || tournamentTrainerID >= constants.DomeTournamentTrainersCount {
		return 0x3
	}
	var bits int
	if (m.rng().Random() & 1) != 0 {
		bits = m.selectDomeOpponentMons(tournamentTrainerID, effectivenessModeGood, false)
		if bits == 0 {
			bits = m.selectDomeOpponentMons(tournamentTrainerID, effectivenessModeBad, true)
		}
	} else {
		bits = m.selectDomeOpponentMons(tournamentTrainerID, effectivenessModeBad, false)
		if bits == 0 {
			bits = m.selectDomeOpponentMons(tournamentTrainerID, effectivenessModeGood, true)
		}
	}
	m.State.Dome.TrainerSelectedMons[tournamentTrainerID] = uint8(bits)
	return bits
}

func (m *FrontierManager) selectDomeOpponentMons(tournamentTrainerID, mode int, allowRandom bool) int {
	var points [constants.FrontierPartySize]int
	isBrain := m.State.DomeTrainers[tournamentTrainerID].TrainerID == uint16(constants.TrainerFrontierBrain)

	for i := 0; i < constants.FrontierPartySize; i++ {
		for moveIdx := 0; moveIdx < constants.MaxMonMoves; moveIdx++ {
			var mv constants.Move
			if isBrain {
				mv = m.GetFrontierBrainMonMove(uint8(i), uint8(moveIdx))
			} else if fmon, ok := m.getFacilityMon(m.State.DomeMonIDs[tournamentTrainerID][i]); ok {
				mv = fmon.Moves[moveIdx]
			}
			if m.Session == nil || m.Session.Party == nil {
				continue
			}
			for playerMonID := 0; playerMonID < constants.FrontierPartySize && playerMonID < len(m.Session.Party.Mons); playerMonID++ {
				sp := m.Session.Party.Mons[playerMonID].Box.Species
				points[i] += m.getDomeTypeEffectivenessPoints(mv, sp, mode)
			}
		}
	}

	positions := [constants.FrontierPartySize]int{0, 1, 2}
	selectedBits := 0
	if points[0] == points[1] && points[0] == points[2] {
		if allowRandom {
			count := 0
			for count != constants.DomeBattlePartySize {
				r := uint32(m.rng().Random()) & constants.FrontierPartySize
				if r != constants.FrontierPartySize && (selectedBits&(1<<r)) == 0 {
					selectedBits |= 1 << r
					count++
				}
			}
		}
		return selectedBits
	}

	for i := 0; i < constants.DomeBattlePartySize; i++ {
		for j := i + 1; j < constants.FrontierPartySize; j++ {
			if points[i] < points[j] || (points[i] == points[j] && (m.rng().Random()&1) != 0) {
				points[i], points[j] = points[j], points[i]
				positions[i], positions[j] = positions[j], positions[i]
			}
		}
	}
	for i := 0; i < constants.DomeBattlePartySize; i++ {
		selectedBits |= 1 << positions[i]
	}
	return selectedBits
}

func (m *FrontierManager) getDomeTypeEffectivenessPoints(move constants.Move, targetSpecies constants.SpeciesID, mode int) int {
	snap := m.snapshot()
	if snap == nil || move == constants.MoveNone || move == constants.MoveUnavailable || isBattleMoveStatus(snap, move) {
		return 0
	}
	sp := speciesInfo(snap, targetSpecies)
	defType1, defType2 := sp.Types[0], sp.Types[1]
	defAbility := sp.Abilities[0]
	moveType := snap.GetMoveInfo(move).Type

	typePower := domeTypeX1
	if defAbility == constants.AbilityLevitate && moveType == constants.TypeGround {
		if mode == effectivenessModeBad {
			// BUGFIX PBH (src/battle_dome.c:2401): devolver 8 inmediatamente.
			return 8
		}
	} else {
		eng := m.typeEvalEngine()
		eff1 := int(mathutil.UQ4_12ToInt(eng.GetTypeModifier(moveType, defType1)*2)) * 5
		eff2 := int(mathutil.UQ4_12ToInt(eng.GetTypeModifier(moveType, defType2)*2)) * 5
		typePower = (eff1 * typePower) / 10
		if defType2 != defType1 {
			typePower = (eff2 * typePower) / 10
		}
		if defAbility == constants.AbilityWonderGuard && eff1 != domeTypeX1 && eff2 != domeTypeX1 {
			typePower = 0
		}
	}

	switch mode {
	case effectivenessModeGood:
		switch typePower {
		case domeTypeX1:
			return 2
		case domeTypeX2:
			return 4
		case domeTypeX4:
			return 8
		default:
			return 0
		}
	case effectivenessModeBad:
		switch typePower {
		case domeTypeX0:
			return 8
		case domeTypeX025:
			return 4
		case domeTypeX050:
			return 2
		case domeTypeX2:
			return -2
		case domeTypeX4:
			return -4
		default:
			return 0
		}
	case effectivenessModeAIVsAI:
		switch typePower {
		case domeTypeX0:
			return -16
		case domeTypeX025:
			return -8
		case domeTypeX1:
			return 4
		case domeTypeX2:
			return 12
		case domeTypeX4:
			return 20
		default:
			return 0
		}
	}
	return 0
}

func (m *FrontierManager) typeEvalEngine() *engine.Engine {
	return &engine.Engine{
		S: &bstate.BattleState{
			Snap:      m.snapshot(),
			BattleCfg: m.battleCfg(),
		},
	}
}

// TournamentIdOfOpponent devuelve el índice de torneo (0..15) del rival de trainerID en roundID
// o 0xFF si ya fue eliminado (PBH: TournamentIdOfOpponent en src/battle_dome.c:2525-2561).
func (m *FrontierManager) TournamentIdOfOpponent(roundID int, trainerID uint16) int {
	if m == nil || m.State == nil || roundID < 0 || roundID >= int(constants.DomeRoundsCount) {
		return 0xFF
	}
	i := m.TrainerIdToDomeTournamentId(trainerID)
	if i >= constants.DomeTournamentTrainersCount {
		return 0xFF
	}
	if roundID != int(constants.DomeRound1) {
		start := int(domeIDToOpponentID[i][roundID])
		maxIdx := start + 4
		if roundID == int(constants.DomeFinal) {
			maxIdx = start + 8
		}
		for j := start; j < maxIdx && j < constants.DomeTournamentTrainersCount; j++ {
			cand := int(domeTourneyTreeTrainerOpponentIDs[j])
			if cand != i && !m.State.DomeTrainers[cand].IsEliminated {
				return cand
			}
		}
		return 0xFF
	}
	opp := int(domeIDToOpponentID[i][roundID])
	if !m.State.DomeTrainers[opp].IsEliminated {
		return opp
	}
	return 0xFF
}

// TrainerIdOfPlayerOpponent devuelve el trainerId del oponente actual del jugador
// (PBH: TrainerIdOfPlayerOpponent en src/battle_dome.c:2569-2572).
func (m *FrontierManager) TrainerIdOfPlayerOpponent() uint16 {
	opp := m.TournamentIdOfOpponent(int(m.State.CurChallengeBattleNum), uint16(constants.TrainerPlayer))
	if opp < 0 || opp >= constants.DomeTournamentTrainersCount {
		return 0
	}
	return m.State.DomeTrainers[opp].TrainerID
}

// TrainerIdToDomeTournamentId busca el índice en el cuadro (0..15) para trainerID
// (PBH: TrainerIdToDomeTournamentId en src/battle_dome.c:5826-5837).
func (m *FrontierManager) TrainerIdToDomeTournamentId(trainerID uint16) int {
	if m == nil || m.State == nil {
		return constants.DomeTournamentTrainersCount
	}
	for i := 0; i < constants.DomeTournamentTrainersCount; i++ {
		if m.State.DomeTrainers[i].TrainerID == trainerID {
			return i
		}
	}
	return constants.DomeTournamentTrainersCount
}

// ResolveDomeRoundWinners registra el resultado del combate del jugador y resuelve las llaves NPC
// (PBH: ResolveDomeRoundWinners en src/battle_dome.c:5095-5122).
func (m *FrontierManager) ResolveDomeRoundWinners(outcome constants.DomeMatchOutcome) {
	if m == nil || m.State == nil {
		return
	}
	round := uint8(m.State.CurChallengeBattleNum)
	var lastPlayerMove, lastOppMove constants.Move
	if m.RecordedData != nil {
		lastPlayerMove = m.RecordedData.Results.LastUsedMovePlayer
		lastOppMove = m.RecordedData.Results.LastUsedMoveOpponent
	}
	if outcome == constants.DomePlayerWonMatch {
		oppIdx := m.TrainerIdToDomeTournamentId(m.State.OpponentA)
		if oppIdx < constants.DomeTournamentTrainersCount {
			m.State.DomeTrainers[oppIdx].IsEliminated = true
			m.State.DomeTrainers[oppIdx].EliminatedAt = round
			m.State.DomeWinningMoves[oppIdx] = lastPlayerMove
		}
		if round < uint8(constants.DomeFinal) {
			m.DecideRoundWinners(round)
		}
	} else {
		pIdx := m.TrainerIdToDomeTournamentId(uint16(constants.TrainerPlayer))
		if pIdx < constants.DomeTournamentTrainersCount {
			m.State.DomeTrainers[pIdx].IsEliminated = true
			m.State.DomeTrainers[pIdx].EliminatedAt = round
			m.State.DomeWinningMoves[pIdx] = lastOppMove
			if m.State.BattleOutcome == constants.BOutcomeForfeited || outcome == constants.DomePlayerRetired {
				m.State.DomeTrainers[pIdx].Forfeited = 1
			}
		}
		for r := round; r < uint8(constants.DomeRoundsCount); r++ {
			m.DecideRoundWinners(r)
		}
	}
}

// DecideRoundWinners simula todos los enfrentamientos NPC vs NPC de la ronda roundID
// (PBH: DecideRoundWinners en src/battle_dome.c:5849-5956, con BUGFIX de reinicio de points1/points2).
func (m *FrontierManager) DecideRoundWinners(roundID uint8) {
	if m == nil || m.State == nil {
		return
	}
	snap := m.snapshot()
	for i := 0; i < constants.DomeTournamentTrainersCount; i++ {
		if m.State.DomeTrainers[i].IsEliminated || m.State.DomeTrainers[i].TrainerID == uint16(constants.TrainerPlayer) {
			continue
		}
		t1 := i
		t2 := m.TournamentIdOfOpponent(int(roundID), m.State.DomeTrainers[t1].TrainerID)
		if t2 == 0xFF || t2 >= constants.DomeTournamentTrainersCount {
			continue
		}

		// El As del Frente siempre gana sus combates NPC vs NPC.
		if m.State.DomeTrainers[t1].TrainerID == uint16(constants.TrainerFrontierBrain) {
			m.State.DomeTrainers[t2].IsEliminated = true
			m.State.DomeTrainers[t2].EliminatedAt = roundID
			m.State.DomeWinningMoves[t2] = m.getDomeWinningMove(t1, t2, roundID)
			continue
		}
		if m.State.DomeTrainers[t2].TrainerID == uint16(constants.TrainerFrontierBrain) {
			m.State.DomeTrainers[t1].IsEliminated = true
			m.State.DomeTrainers[t1].EliminatedAt = roundID
			m.State.DomeWinningMoves[t1] = m.getDomeWinningMove(t2, t1, roundID)
			continue
		}

		// BUGFIX PBH (src/battle_dome.c:5893): reiniciar points1 y points2 en cada enfrentamiento.
		points1 := 0
		points2 := 0

		for m1 := 0; m1 < constants.FrontierPartySize; m1++ {
			fmon1, ok1 := m.getFacilityMon(m.State.DomeMonIDs[t1][m1])
			if !ok1 {
				continue
			}
			for slot := 0; slot < constants.MaxMonMoves; slot++ {
				for m2 := 0; m2 < constants.FrontierPartySize; m2++ {
					fmon2, ok2 := m.getFacilityMon(m.State.DomeMonIDs[t2][m2])
					if !ok2 {
						continue
					}
					points1 += m.getDomeTypeEffectivenessPoints(fmon1.Moves[slot], fmon2.Species, effectivenessModeAIVsAI)
				}
			}
			if snap != nil {
				points1 += int(speciesTotalBaseStat(snap, fmon1.Species)) / 10
			}
		}
		points1 += int(m.rng().Random()&0x1F) + t1

		for m1 := 0; m1 < constants.FrontierPartySize; m1++ {
			fmon2, ok2 := m.getFacilityMon(m.State.DomeMonIDs[t2][m1])
			if !ok2 {
				continue
			}
			for slot := 0; slot < constants.MaxMonMoves; slot++ {
				for m2 := 0; m2 < constants.FrontierPartySize; m2++ {
					fmon1, ok1 := m.getFacilityMon(m.State.DomeMonIDs[t1][m2])
					if !ok1 {
						continue
					}
					points2 += m.getDomeTypeEffectivenessPoints(fmon2.Moves[slot], fmon1.Species, effectivenessModeAIVsAI)
				}
			}
			if snap != nil {
				points2 += int(speciesTotalBaseStat(snap, fmon2.Species)) / 10
			}
		}
		points2 += int(m.rng().Random()&0x1F) + t2

		if points1 > points2 || (points1 == points2 && t1 > t2) {
			m.State.DomeTrainers[t2].IsEliminated = true
			m.State.DomeTrainers[t2].EliminatedAt = roundID
			m.State.DomeWinningMoves[t2] = m.getDomeWinningMove(t1, t2, roundID)
		} else {
			m.State.DomeTrainers[t1].IsEliminated = true
			m.State.DomeTrainers[t1].EliminatedAt = roundID
			m.State.DomeWinningMoves[t1] = m.getDomeWinningMove(t2, t1, roundID)
		}
	}
}

func (m *FrontierManager) getDomeWinningMove(winnerID, loserID int, roundID uint8) constants.Move {
	snap := m.snapshot()
	if snap == nil {
		return constants.MoveNone
	}
	eng := m.typeEvalEngine()
	cfg := eng.S.BattleCfg

	var scores [constants.MaxMonMoves * constants.FrontierPartySize]int
	var moves [constants.MaxMonMoves * constants.FrontierPartySize]constants.Move
	bestScore := 0
	bestIdx := 0

	isBrain := m.State.DomeTrainers[winnerID].TrainerID == uint16(constants.TrainerFrontierBrain)
	for i := 0; i < constants.FrontierPartySize; i++ {
		for j := 0; j < constants.MaxMonMoves; j++ {
			idx := i*constants.MaxMonMoves + j
			var mv constants.Move
			if isBrain {
				mv = m.GetFrontierBrainMonMove(uint8(i), uint8(j))
			} else if fmon, ok := m.getFacilityMon(m.State.DomeMonIDs[winnerID][i]); ok {
				mv = fmon.Moves[j]
			}
			moves[idx] = mv

			power := int(snap.GetMovePower(mv))
			if isBattleMoveStatus(snap, mv) {
				power = 40
			} else if power == 1 {
				power = 60
			} else if cfg.ExplosionDefense < constants.Gen5 && snap.IsExplosionMove(mv) {
				power /= 2
			}

			for k := 0; k < constants.FrontierPartySize; k++ {
				loserMon, ok := m.getFacilityMon(m.State.DomeMonIDs[loserID][k])
				if !ok {
					continue
				}
				var pers uint32
				for guard := 0; guard < 10000; guard++ {
					pers = m.rng().Random32()
					if constants.Nature(pers%uint32(constants.NumNatures)) == loserMon.Nature {
						break
					}
				}
				sp := speciesInfo(snap, loserMon.Species)
				ab := sp.Abilities[pers&1]
				mult := eng.CalcPartyMonTypeEffectivenessMultiplier(mv, loserMon.Species, ab)
				switch {
				case mult == 0:
				case mult >= mathutil.UQ4_12(2<<12):
					scores[idx] += power * 2
				case mult <= mathutil.UQ4_12(1<<11):
					scores[idx] += power / 2
				default:
					scores[idx] += power
				}
			}

			if bestScore < scores[idx] || (bestScore == scores[idx] && moves[bestIdx] < mv) {
				bestIdx = idx
				bestScore = scores[idx]
			}
		}
	}

	cur := bestIdx
	for roundID > 1 {
		repeated := false
		for r := uint8(0); r < roundID-1; r++ {
			prevOpp := m.getOpposingNPCTournamentIDByRound(uint8(winnerID), r)
			if int(prevOpp) < constants.DomeTournamentTrainersCount && m.State.DomeWinningMoves[prevOpp] == moves[cur] {
				repeated = true
				break
			}
		}
		if !repeated {
			break
		}
		scores[cur] = 0
		sum := 0
		for _, s := range scores {
			sum += s
		}
		if sum == 0 {
			break
		}
		bestScore = 0
		cur = 0
		for k, s := range scores {
			if bestScore < s || (bestScore == s && moves[cur] < moves[k]) {
				cur = k
				bestScore = s
			}
		}
	}
	if scores[cur] == 0 {
		cur = bestIdx
	}
	return moves[cur]
}

func (m *FrontierManager) getOpposingNPCTournamentIDByRound(tournamentID, round uint8) uint8 {
	if int(tournamentID) >= constants.DomeTournamentTrainersCount || int(round) >= int(constants.DomeRoundsCount) {
		return 0
	}
	matchNum := domeTrainerAndRoundToMatchCard[domeTournamentIDToPairedTrainerIDs[tournamentID]/2][round] - 16
	ids := m.MatchParticipants(matchNum)
	if tournamentID == ids[0] {
		return ids[1]
	}
	return ids[0]
}

// MatchParticipants devuelve los 2 índices de torneo participantes en matchNum (0..14)
// (PBH: BufferDomeWinString en src/battle_dome.c:4578-4642).
func (m *FrontierManager) MatchParticipants(matchNum uint8) [2]uint8 {
	var ids [2]uint8
	if m == nil || m.State == nil || int(matchNum) >= constants.DomeTournamentMatchesCount {
		return ids
	}
	rngDef := domeCompetitorRangeByMatch[matchNum]
	start, count, round := int(rngDef[0]), int(rngDef[1]), rngDef[2]
	found := 0
	for i := start; i < start+count && found < 2; i++ {
		tid := domeTourneyTreeTrainerIDs[i]
		if !m.State.DomeTrainers[tid].IsEliminated {
			ids[found] = tid
			found++
		}
	}
	if found == 2 {
		return ids
	}
	for i := start; i < start+count && found < 2; i++ {
		tid := domeTourneyTreeTrainerIDs[i]
		if m.State.DomeTrainers[tid].IsEliminated && m.State.DomeTrainers[tid].EliminatedAt >= round {
			ids[found] = tid
			found++
		}
	}
	return ids
}

// IncrementDomeStreaks incrementa la racha y total de campeonatos en Cúpula Batalla
// (PBH: IncrementDomeStreaks en src/battle_dome.c:2591-2604).
func (m *FrontierManager) IncrementDomeStreaks() {
	if m == nil || m.State == nil {
		return
	}
	lvl := m.State.LvlMode
	bm := m.curBattleMode()
	if bm >= 2 || lvl >= constants.FrontierLvlModeCount {
		return
	}
	if m.State.DomeWinStreaks[bm][lvl] < 999 {
		m.State.DomeWinStreaks[bm][lvl]++
	}
	if m.State.DomeTotalChampionships[bm][lvl] < 999 {
		m.State.DomeTotalChampionships[bm][lvl]++
	}
	if m.State.DomeWinStreaks[bm][lvl] > m.State.DomeRecordWinStreaks[bm][lvl] {
		m.State.DomeRecordWinStreaks[bm][lvl] = m.State.DomeWinStreaks[bm][lvl]
	}
}

// ResetDomeSketchedMoves revierte movimientos aprendidos por Esquema durante el combate
// (PBH: ResetSketchedMoves en src/battle_dome.c:5649-5674).
func (m *FrontierManager) ResetDomeSketchedMoves() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	snap := m.snapshot()
	for i := 0; i < constants.DomeBattlePartySize && i < len(m.Session.Party.Mons); i++ {
		ord := m.State.SelectedOrderFromParty[i]
		if ord == 0 || int(ord-1) >= len(m.State.SelectedPartyMons) {
			continue
		}
		sel := m.State.SelectedPartyMons[ord-1]
		if sel == 0 || int(sel-1) >= len(m.State.SavedPartyBackup.Mons) {
			continue
		}
		savedMon := &m.State.SavedPartyBackup.Mons[sel-1]
		curMon := &m.Session.Party.Mons[i]
		for slot := 0; slot < constants.MaxMonMoves; slot++ {
			found := false
			for j := 0; j < constants.MaxMonMoves; j++ {
				if savedMon.Box.Moves[j] == curMon.Box.Moves[slot] {
					found = true
					break
				}
			}
			if !found {
				entity.SetMonMoveSlot(curMon, snap, constants.MoveSketch, uint8(slot))
			}
		}
		m.State.SavedPartyBackup.Mons[sel-1] = *curMon
	}
}

// RestoreDomePlayerPartyHeldItems restaura los objetos equipados desde el respaldo
// (PBH: RestoreDomePlayerPartyHeldItems en src/battle_dome.c:5676-5685).
func (m *FrontierManager) RestoreDomePlayerPartyHeldItems() {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	for i := 0; i < constants.DomeBattlePartySize && i < len(m.Session.Party.Mons); i++ {
		ord := m.State.SelectedOrderFromParty[i]
		if ord == 0 || int(ord-1) >= len(m.State.SelectedPartyMons) {
			continue
		}
		sel := m.State.SelectedPartyMons[ord-1]
		if sel == 0 || int(sel-1) >= len(m.State.SavedPartyBackup.Mons) {
			continue
		}
		m.Session.Party.Mons[i].Box.HeldItem = m.State.SavedPartyBackup.Mons[sel-1].Box.HeldItem
	}
}

// InitRandomTourneyTreeResults genera un cuadro de torneo aleatorio previo a que el jugador compita
// (PBH: InitRandomTourneyTreeResults en src/battle_dome.c:5712-5811).
func (m *FrontierManager) InitRandomTourneyTreeResults() {
	if m == nil || m.State == nil {
		return
	}
	if (m.State.DomeLvlMode != 0 || m.State.DomeBattleMode != 0) && m.State.ChallengeStatus != constants.ChallengeStatusSaving {
		return
	}
	snap := m.snapshot()
	prevLvl := m.State.LvlMode
	m.State.LvlMode = constants.FrontierLvl50
	m.State.InTentMode = false
	m.State.DomeLvlMode = 1
	m.State.DomeBattleMode = 1

	var statSums [constants.DomeTournamentTrainersCount]uint16
	var statValues [constants.NumStats]int

	for i := 0; i < constants.DomeTournamentTrainersCount; i++ {
		var trainerID uint16
		for guard := 0; guard < 10000; guard++ {
			switch {
			case i < 5:
				trainerID = m.rng().Random() % 10
			case i < 15:
				trainerID = (m.rng().Random() % 20) + 10
			default:
				trainerID = (m.rng().Random() % 10) + 30
			}
			dup := false
			for j := 0; j < i; j++ {
				if m.State.DomeTrainers[j].TrainerID == trainerID {
					dup = true
					break
				}
			}
			if !dup {
				break
			}
		}
		m.State.DomeTrainers[i] = BattleDomeTrainer{TrainerID: trainerID}

		var species [constants.FrontierPartySize]constants.SpeciesID
		for j := 0; j < constants.FrontierPartySize; j++ {
			var monID constants.FrontierMonID
			for guard := 0; guard < 10000; guard++ {
				monID = m.GetRandomFrontierMonFromSet(trainerID)
				fmon, ok := m.getFacilityMon(monID)
				if !ok {
					break
				}
				conflict := false
				for k := 0; k < j; k++ {
					prevID := m.State.DomeMonIDs[i][k]
					prevMon, _ := m.getFacilityMon(prevID)
					if prevID == monID ||
						species[0] == fmon.Species ||
						species[1] == fmon.Species ||
						(prevMon.HeldItem != constants.ItemNone && prevMon.HeldItem == fmon.HeldItem) {
						conflict = true
						break
					}
				}
				if !conflict {
					break
				}
			}
			m.State.DomeMonIDs[i][j] = monID
			if fmon, ok := m.getFacilityMon(monID); ok {
				species[j] = fmon.Species
			}
		}
	}

	monLevel := int(constants.FrontierMaxLevel50)
	for i := 0; i < constants.DomeTournamentTrainersCount; i++ {
		var monTypesBits uint32
		ivs := GetFrontierTrainerFixedIVs(m.State.DomeTrainers[i].TrainerID)
		for j := 0; j < constants.FrontierPartySize; j++ {
			fmon, ok := m.getFacilityMon(m.State.DomeMonIDs[i][j])
			if !ok {
				continue
			}
			m.calcDomeMonStats(&fmon, monLevel, ivs, &statValues)
			statSums[i] += uint16(statValues[constants.StatAtk] +
				statValues[constants.StatDef] +
				statValues[constants.StatSpAtk] +
				statValues[constants.StatSpDef] +
				statValues[constants.StatSpeed] +
				statValues[constants.StatHP])
			if snap != nil {
				sp := speciesInfo(snap, fmon.Species)
				monTypesBits |= 1 << sp.Types[0]
				monTypesBits |= 1 << sp.Types[1]
			}
		}
		statSums[i] += uint16((countSetBits32(monTypesBits) * monLevel) / 20)
	}

	for i := 0; i < constants.DomeTournamentTrainersCount-1; i++ {
		for j := i + 1; j < constants.DomeTournamentTrainersCount; j++ {
			if statSums[i] < statSums[j] || (statSums[i] == statSums[j] && m.State.DomeTrainers[i].TrainerID > m.State.DomeTrainers[j].TrainerID) {
				m.swapDomeTrainers(i, j, &statSums)
			}
		}
	}

	for r := uint8(0); r < uint8(constants.DomeRoundsCount); r++ {
		m.DecideRoundWinners(r)
	}
	m.State.LvlMode = prevLvl
}

// CopyDomeTrainerName devuelve el nombre visible del competidor del torneo
// (PBH: CopyDomeTrainerName en src/battle_dome.c:5958-5978).
func (m *FrontierManager) CopyDomeTrainerName(trainerID uint16) string {
	if trainerID == uint16(constants.TrainerFrontierBrain) {
		return m.GetFrontierTrainerName(uint16(constants.TrainerFrontierBrain))
	}
	if trainerID == uint16(constants.TrainerPlayer) {
		if m.Profile != nil {
			return m.Profile.Name
		}
		return "PLAYER"
	}
	if tr, ok := m.getFacilityTrainer(trainerID); ok {
		return tr.TrainerName
	}
	return ""
}

// MatchDomeBattleStyle determina el estilo de combate según los puntos acumulados por tipo
// (PBH: sBattleStyleThresholds en src/battle_dome.c:164-198).
func MatchDomeBattleStyle(points [constants.NumMovePointTypes]uint8) constants.DomeBattleStyle {
	for style := constants.DomeBattleStyle(0); style < constants.DomeBattleStyleBalanced; style++ {
		thr := domeBattleStyleThresholds[style]
		met := true
		for p := constants.MovePointType(0); p < constants.NumMovePointTypes; p++ {
			if points[p] < thr[p] {
				met = false
				break
			}
		}
		if met {
			return style
		}
	}
	return constants.DomeBattleStyleBalanced
}

func countSetBits32(v uint32) int {
	n := 0
	for v != 0 {
		n += int(v & 1)
		v >>= 1
	}
	return n
}

func speciesTotalBaseStat(snap *catalog.CatalogSnapshot, species constants.SpeciesID) uint32 {
	sp := speciesInfo(snap, species)
	return uint32(sp.BaseHP) + uint32(sp.BaseAttack) + uint32(sp.BaseDefense) +
		uint32(sp.BaseSpeed) + uint32(sp.BaseSpAttack) + uint32(sp.BaseSpDefense)
}

func boolToU16(b bool) uint16 {
	if b {
		return 1
	}
	return 0
}
