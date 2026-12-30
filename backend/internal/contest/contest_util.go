// PBH Ref: src/contest_util.c, include/contest_util.h
// Utilidades de Concurso y funciones de script (specials): evaluación de puntos de resultados
// (estrellas, corazones, barras relativas), inscripción TryEnterContestMon, cintas de Concurso
// y Artista, cuadros del Museo de Calagua, RNG sincronizado de concursos y helpers de enlace.
// Nota de portado: se omiten los gráficos de pantalla de resultados, sprites de confeti y tareas GBA.
// --- cuidado revisar por ser implementacion de IA
package contest

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

const contestResultsMaxBarLength = 11 * 8 // NUM_BAR_SEGMENTS * BAR_SEGMENT_LENGTH = 88

// ContestMonResults resume el desglose numérico de la pantalla de resultados para un concursante
// (PBH: struct ContestMonResults en src/contest_util.c:114-123).
type ContestMonResults struct {
	RelativePreliminaryPoints int
	RelativeRound2Points      int
	BarLengthPreliminary      uint32
	BarLengthRound2           uint32
	LostPoints                bool
	NumStars                  uint8
	NumHearts                 uint8
}

// GetNumPreliminaryPoints convierte los puntos de Ronda 1 en número de estrellas (0..10 si capPoints)
// (PBH: GetNumPreliminaryPoints en src/contest_util.c:1430-1445).
func (m *ContestManager) GetNumPreliminaryPoints(monIndex uint8, capPoints bool) uint8 {
	if m == nil || m.State == nil || int(monIndex) >= constants.ContestantCount {
		return 0
	}
	pts := m.State.Run.Round1Points[monIndex]
	if pts <= 0 {
		return 0
	}
	condition := uint32(pts) << 16
	numStars := condition / 0x3F
	if (numStars & 0xFFFF) != 0 {
		numStars += 0x10000
	}
	numStars >>= 16
	if numStars == 0 && condition != 0 {
		numStars = 1
	}
	if capPoints && numStars > 10 {
		numStars = 10
	}
	return uint8(numStars)
}

// GetNumRound2Points convierte los puntos de Ronda 2 en corazones con signo (-10..+10 si capPoints)
// (PBH: GetNumRound2Points en src/contest_util.c:1448-1475).
func (m *ContestManager) GetNumRound2Points(monIndex uint8, capPoints bool) int8 {
	if m == nil || m.State == nil || int(monIndex) >= constants.ContestantCount {
		return 0
	}
	results := m.State.Run.Round2Points[monIndex]
	var r4 uint32
	if results < 0 {
		r4 = uint32(-results) << 16
	} else {
		r4 = uint32(results) << 16
	}
	numHearts := r4 / 80
	if (numHearts & 0xFFFF) != 0 {
		numHearts += 0x10000
	}
	numHearts >>= 16
	if numHearts == 0 && r4 != 0 {
		numHearts = 1
	}
	if capPoints && numHearts > 10 {
		numHearts = 10
	}
	if results < 0 {
		return -int8(numHearts)
	}
	return int8(numHearts)
}

// CalculateContestantsResultData calcula las barras y métricas de resultados de los 4 concursantes
// (PBH: CalculateContestantsResultData en src/contest_util.c:1645-1715).
func (m *ContestManager) CalculateContestantsResultData() [constants.ContestantCount]ContestMonResults {
	var out [constants.ContestantCount]ContestMonResults
	if m == nil || m.State == nil {
		return out
	}
	run := &m.State.Run
	highest := run.TotalPoints[0]
	for i := 1; i < constants.ContestantCount; i++ {
		if highest < run.TotalPoints[i] {
			highest = run.TotalPoints[i]
		}
	}
	if highest < 0 {
		highest = run.TotalPoints[0]
		for i := 1; i < constants.ContestantCount; i++ {
			if highest > run.TotalPoints[i] {
				highest = run.TotalPoints[i]
			}
		}
	}
	absHighest := int(highest)
	if absHighest < 0 {
		absHighest = -absHighest
	}
	if absHighest == 0 {
		absHighest = 1
	}

	for i := uint8(0); i < constants.ContestantCount; i++ {
		relPre := (int(run.Round1Points[i]) * 1000) / absHighest
		if relPre%10 > 4 {
			relPre += 10
		}
		out[i].RelativePreliminaryPoints = relPre / 10

		r2Abs := int(run.Round2Points[i])
		if r2Abs < 0 {
			r2Abs = -r2Abs
			out[i].LostPoints = true
		}
		relR2 := (r2Abs * 1000) / absHighest
		if relR2%10 > 4 {
			relR2 += 10
		}
		out[i].RelativeRound2Points = relR2 / 10

		barPre := (uint32(out[i].RelativePreliminaryPoints) * 0x5800) / 100
		if (barPre & 0xFF) > 0x7F {
			barPre += 0x100
		}
		out[i].BarLengthPreliminary = barPre >> 8

		barR2 := (uint32(out[i].RelativeRound2Points) * 0x5800) / 100
		if (barR2 & 0xFF) > 0x7F {
			barR2 += 0x100
		}
		out[i].BarLengthRound2 = barR2 >> 8

		out[i].NumStars = m.GetNumPreliminaryPoints(i, true)
		hearts := m.GetNumRound2Points(i, true)
		if hearts < 0 {
			hearts = -hearts
		}
		out[i].NumHearts = uint8(hearts)

		if run.FinalStandings[i] != 0 {
			bp := int16(out[i].BarLengthPreliminary)
			br2 := int16(out[i].BarLengthRound2)
			if out[i].LostPoints {
				br2 = -br2
			}
			if bp+br2 == contestResultsMaxBarLength {
				if br2 > 0 {
					out[i].BarLengthRound2--
				} else if bp > 0 {
					out[i].BarLengthPreliminary--
				}
			}
		}
	}
	return out
}

// TryEnterContestMon valida la elegibilidad del Pokémon seleccionado y prepara rivales + Ronda 1
// (PBH: TryEnterContestMon en src/contest_util.c:1927-1939).
func (m *ContestManager) TryEnterContestMon(partyIndex uint8, category constants.ContestCategory, rank constants.ContestRank) constants.ContestEntryResult {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return constants.CantEnterContest
	}
	if partyIndex >= m.Session.Party.Count {
		return constants.CantEnterContest
	}
	m.State.Run.PartyIndex = partyIndex
	m.State.Run.Category = category
	m.State.Run.Rank = rank
	eligibility := GetContestEntryEligibility(&m.Session.Party.Mons[partyIndex], category, rank)
	if eligibility != constants.CantEnterContest {
		m.SetContestants(category, rank)
		m.CalculateRound1Points(category)
	}
	return eligibility
}

// HasMonWonThisContestBefore indica si el Pokémon ya posee una cinta superior al rango actual
// (PBH: HasMonWonThisContestBefore en src/contest_util.c:1941-1974).
func (m *ContestManager) HasMonWonThisContestBefore() bool {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return false
	}
	idx := m.State.Run.PartyIndex
	if idx >= m.Session.Party.Count {
		return false
	}
	mon := &m.Session.Party.Mons[idx]
	rank := uint8(m.State.Run.Rank)
	switch m.State.Run.Category {
	case constants.ContestCategoryCool:
		return mon.Box.CoolRibbon > rank
	case constants.ContestCategoryBeauty:
		return mon.Box.BeautyRibbon > rank
	case constants.ContestCategoryCute:
		return mon.Box.CuteRibbon > rank
	case constants.ContestCategorySmart:
		return mon.Box.SmartRibbon > rank
	case constants.ContestCategoryTough:
		return mon.Box.ToughRibbon > rank
	default:
		return false
	}
}

// GiveMonContestRibbon otorga la cinta de la categoría/rango ganados si el jugador quedó 1º
// (PBH: GiveMonContestRibbon en src/contest_util.c:1976-2038).
func (m *ContestManager) GiveMonContestRibbon() bool {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return false
	}
	run := &m.State.Run
	if run.FinalStandings[run.PlayerMonIndex] != 0 {
		return false
	}
	if run.PartyIndex >= m.Session.Party.Count {
		return false
	}
	mon := &m.Session.Party.Mons[run.PartyIndex]
	rank := uint8(run.Rank)
	award := func(ribbon *uint8) bool {
		if *ribbon <= rank && *ribbon <= uint8(constants.ContestRankMaster) {
			*ribbon++
			return true
		}
		return false
	}
	switch run.Category {
	case constants.ContestCategoryCool:
		return award(&mon.Box.CoolRibbon)
	case constants.ContestCategoryBeauty:
		return award(&mon.Box.BeautyRibbon)
	case constants.ContestCategoryCute:
		return award(&mon.Box.CuteRibbon)
	case constants.ContestCategorySmart:
		return award(&mon.Box.SmartRibbon)
	case constants.ContestCategoryTough:
		return award(&mon.Box.ToughRibbon)
	default:
		return false
	}
}

// GiveMonArtistRibbon otorga la Cinta Artista al ganar Maestro con >= 800 puntos
// (PBH: GiveMonArtistRibbon en src/contest_util.c:2492-2512).
func (m *ContestManager) GiveMonArtistRibbon() bool {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return false
	}
	run := &m.State.Run
	if run.PartyIndex >= m.Session.Party.Count {
		return false
	}
	mon := &m.Session.Party.Mons[run.PartyIndex]
	if !mon.Box.ArtistRibbon &&
		run.FinalStandings[run.PlayerMonIndex] == 0 &&
		run.Rank == constants.ContestRankMaster &&
		run.TotalPoints[run.PlayerMonIndex] >= 800 {
		mon.Box.ArtistRibbon = true
		return true
	}
	return false
}

// GetContestMonConditionRanking devuelve el rango (0..3) del concursante en Ronda 1
// (PBH: GetContestMonConditionRanking en src/contest_util.c:2052-2063).
func (m *ContestManager) GetContestMonConditionRanking(contestant uint8) uint8 {
	if m == nil || m.State == nil || int(contestant) >= constants.ContestantCount {
		return 0
	}
	var rank uint8
	for i := 0; i < constants.ContestantCount; i++ {
		if m.State.Run.Round1Points[contestant] < m.State.Run.Round1Points[i] {
			rank++
		}
	}
	return rank
}

// GetContestMonCondition devuelve los puntos de Ronda 1 del concursante
// (PBH: GetContestMonCondition en src/contest_util.c:2065-2068).
func (m *ContestManager) GetContestMonCondition(contestant uint8) int16 {
	if m == nil || m.State == nil || int(contestant) >= constants.ContestantCount {
		return 0
	}
	return m.State.Run.Round1Points[contestant]
}

// GetContestWinnerID devuelve el índice (0..3) del ganador del concurso
// (PBH: GetContestWinnerId en src/contest_util.c:2070-2075).
func (m *ContestManager) GetContestWinnerID() uint8 {
	if m == nil || m.State == nil {
		return 0
	}
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if m.State.Run.FinalStandings[i] == 0 {
			return i
		}
	}
	return constants.ContestantCount
}

// GetContestPlayerID devuelve el índice del jugador entre los 4 concursantes
// (PBH: GetContestPlayerId en src/contest_util.c:2125-2128).
func (m *ContestManager) GetContestPlayerID() uint8 {
	if m == nil || m.State == nil {
		return 0
	}
	return m.State.Run.PlayerMonIndex
}

// SetContestTrainerGfxIds copia los IDs gráficos de los 3 rivales NPC a VAR_OBJ_GFX_ID_0..2
// (PBH: SetContestTrainerGfxIds en src/contest_util.c:2249-2254).
func (m *ContestManager) SetContestTrainerGfxIds() {
	if m == nil || m.State == nil {
		return
	}
	ws := m.ws()
	if ws == nil {
		return
	}
	ws.VarSet(constants.VarObjGFXID0, uint16(m.State.Run.Contestants[0].TrainerGfxID))
	ws.VarSet(constants.VarObjGFXID1, uint16(m.State.Run.Contestants[1].TrainerGfxID))
	ws.VarSet(constants.VarObjGFXID2, uint16(m.State.Run.Contestants[2].TrainerGfxID))
}

// GetNpcContestantLocalID devuelve el LocalID del concursante NPC (0..2 -> LocalIDContestant1..3, else 100)
// (PBH: GetNpcContestantLocalId en src/contest_util.c:2257-2276).
func GetNpcContestantLocalID(contestant uint8) uint16 {
	switch contestant {
	case 0:
		return uint16(constants.LocalIDContestant1)
	case 1:
		return uint16(constants.LocalIDContestant2)
	case 2:
		return uint16(constants.LocalIDContestant3)
	default:
		return 100
	}
}

// DoesContestCategoryHaveMuseumPainting indica si ya hay cuadro guardado para la categoría en el Museo
// (PBH: DoesContestCategoryHaveMuseumPainting en src/contest_util.c:2286-2312).
func (m *ContestManager) DoesContestCategoryHaveMuseumPainting(category constants.ContestCategory) bool {
	if m == nil || m.State == nil {
		return false
	}
	var idx int
	switch category {
	case constants.ContestCategoryCool:
		idx = int(constants.ContestWinnerMuseumCool - 1)
	case constants.ContestCategoryBeauty:
		idx = int(constants.ContestWinnerMuseumBeauty - 1)
	case constants.ContestCategoryCute:
		idx = int(constants.ContestWinnerMuseumCute - 1)
	case constants.ContestCategorySmart:
		idx = int(constants.ContestWinnerMuseumSmart - 1)
	default:
		idx = int(constants.ContestWinnerMuseumTough - 1)
	}
	return m.State.ContestWinners[idx].Species != constants.SpeciesNone
}

// SaveMuseumContestPainting guarda el cuadro ganador actual en el Museo de Calagua
// (PBH: SaveMuseumContestPainting en src/contest_util.c:2314-2317).
func (m *ContestManager) SaveMuseumContestPainting() bool {
	return m.SaveContestWinner(constants.ContestSaveForMuseum)
}

// ShouldReadyContestArtist devuelve true si el jugador ganó Maestro con >= 800 puntos
// (PBH: ShouldReadyContestArtist en src/contest_util.c:2319-2332).
func (m *ContestManager) ShouldReadyContestArtist() bool {
	if m == nil || m.State == nil {
		return false
	}
	run := &m.State.Run
	return run.FinalStandings[run.PlayerMonIndex] == 0 &&
		run.Rank == constants.ContestRankMaster &&
		run.TotalPoints[run.PlayerMonIndex] >= 800
}

// CountPlayerMuseumPaintings cuenta los cuadros del Museo de Calagua pintados por el jugador (0..5)
// (PBH: CountPlayerMuseumPaintings en src/contest_util.c:2334-2346).
func (m *ContestManager) CountPlayerMuseumPaintings() uint8 {
	if m == nil || m.State == nil {
		return 0
	}
	var count uint8
	for i := 0; i < constants.NumContestWinners-int(constants.MuseumContestWinnersStart); i++ {
		if m.State.ContestWinners[int(constants.MuseumContestWinnersStart)+i].Species != constants.SpeciesNone {
			count++
		}
	}
	return count
}

// GetContestantNamesAtRank devuelve el mote, nombre de entrenador y rango ajustado del concursante
// en la posición rankIdx de Ronda 1 (PBH: GetContestantNamesAtRank en src/contest_util.c:2349-2416).
func (m *ContestManager) GetContestantNamesAtRank(rankIdx uint8) (nickname, trainerName string, adjustedRank uint8) {
	if m == nil || m.State == nil || int(rankIdx) >= constants.ContestantCount {
		return "", "", rankIdx
	}
	run := &m.State.Run
	var conditions [constants.ContestantCount]int16
	for i := 0; i < constants.ContestantCount; i++ {
		conditions[i] = run.Round1Points[i]
	}
	for i := 0; i < constants.ContestantCount-1; i++ {
		for j := constants.ContestantCount - 1; j > i; j-- {
			if conditions[j-1] < conditions[j] {
				conditions[j], conditions[j-1] = conditions[j-1], conditions[j]
			}
		}
	}
	condition := conditions[rankIdx]
	var numAtCondition, tieRank uint8
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if conditions[i] == condition {
			numAtCondition++
			if i == rankIdx {
				tieRank = numAtCondition
			}
		}
	}
	var firstRank uint8
	for firstRank = 0; firstRank < constants.ContestantCount; firstRank++ {
		if conditions[firstRank] == condition {
			break
		}
	}
	contestantOffset := tieRank
	var contestantIdx uint8
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if condition == run.Round1Points[i] {
			if contestantOffset == 1 {
				contestantIdx = i
				break
			}
			contestantOffset--
		}
	}
	nickname = run.Contestants[contestantIdx].Nickname
	trainerName = run.Contestants[contestantIdx].TrainerName
	if numAtCondition == 1 || tieRank == numAtCondition {
		adjustedRank = firstRank
	} else {
		adjustedRank = firstRank + constants.ContestantCount
	}
	return nickname, trainerName, adjustedRank
}

// LinkContestGetLeaderIndex selecciona el índice del líder con mayor ID
// (PBH: LinkContest_GetLeaderIndex en src/contest_util.c:2202-2214).
func LinkContestGetLeaderIndex(ids []uint8) uint8 {
	if len(ids) == 0 {
		return 0
	}
	var leader uint8
	for i := 1; i < len(ids); i++ {
		if ids[leader] < ids[i] {
			leader = uint8(i)
		}
	}
	return leader
}

// GetContestRand extrae un número pseudoaleatorio del RNG dedicado de concursos
// (PBH: GetContestRand en src/contest_util.c:2624-2627).
func (m *ContestManager) GetContestRand() uint16 {
	if m == nil || m.State == nil {
		return 0
	}
	return m.State.ContestRNG.LocalRandom()
}

// GenerateContestRand calcula un número aleatorio en [0, mod) usando ContestRNG en enlace o mainRNG en local
// (PBH: GenerateContestRand en src/contest_util.c:2607-2622).
func (m *ContestManager) GenerateContestRand(mod uint16) uint16 {
	if m == nil || m.State == nil || mod == 0 {
		return 0
	}
	var val uint16
	if (m.State.LinkContestFlags & constants.LinkContestFlagIsLink) != 0 {
		val = m.GetContestRand()
	} else {
		val = m.mainRNG().Random()
	}
	return val % mod
}

// IsContestDebugActive devuelve false (PBH: IsContestDebugActive en src/contest_util.c:2514-2517).
func (m *ContestManager) IsContestDebugActive() bool {
	return false
}

// IsContestWithRSPlayer indica si hay un jugador de Rubí/Zafiro en el enlace
// (PBH: IsContestWithRSPlayer en src/contest_util.c:2679-2685).
func (m *ContestManager) IsContestWithRSPlayer() bool {
	return m != nil && m.State != nil && (m.State.LinkContestFlags&constants.LinkContestFlagHasRSPlayer) != 0
}

// ClearLinkContestFlags limpia las banderas de concurso en enlace
// (PBH: ClearLinkContestFlags en src/contest_util.c:2687-2690).
func (m *ContestManager) ClearLinkContestFlags() {
	if m != nil && m.State != nil {
		m.State.LinkContestFlags = 0
	}
}

// IsWirelessContest indica si el concurso activo usa adaptador inalámbrico
// (PBH: IsWirelessContest en src/contest_util.c:2692-2698).
func (m *ContestManager) IsWirelessContest() bool {
	return m != nil && m.State != nil && (m.State.LinkContestFlags&constants.LinkContestFlagIsWireless) != 0
}

// FinalizeLocalContestStats incrementa las estadísticas locales de concurso y guarda los cuadros de Sala y Artista
// (PBH: Task_ShowContestResults en src/contest_util.c:568-578).
func (m *ContestManager) FinalizeLocalContestStats() {
	if m == nil || m.State == nil {
		return
	}
	run := &m.State.Run
	if ws := m.ws(); ws != nil {
		if (m.State.LinkContestFlags & constants.LinkContestFlagIsLink) != 0 {
			m.SaveLinkContestResults()
			if run.FinalStandings[run.PlayerMonIndex] == 0 {
				ws.IncrementGameStat(constants.GameStatWonLinkContest)
			}
		} else {
			ws.IncrementGameStat(constants.GameStatEnteredContest)
			if run.FinalStandings[run.PlayerMonIndex] == 0 {
				ws.IncrementGameStat(constants.GameStatWonContest)
			}
		}
	}
	m.SaveContestWinner(uint8(run.Rank))
	m.SaveContestWinner(constants.ContestSaveForArtist)
	m.State.CurWinnerIsForArtist = true
	m.State.CurWinnerSaveIdx = m.GetContestWinnerSaveIdx(constants.ContestSaveForArtist, false)
}
