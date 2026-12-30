// PBH Ref: src/contest.c, include/contest.h, src/data/contest_opponents.h (gDefaultContestWinners)
// Motor completo del ciclo de Concursos Pokémon (sin capa gráfica GBA): inscripción y elegibilidad,
// Ronda 1 (condición + pañuelos + brillo), 5 rondas de exhibición (Ronda 2) con entusiasmo, aplausómetro,
// combos, penalización por repetición, orden de turno dinámico, clasificación final, desempates,
// registro de cuadros ganadores en Sala/Museo/Artista y banderas de TV Live Updates.
//
// Fix documentado de PBH aplicado:
//   - src/contest.c:5940 (#ifdef BUGFIX): GetMonNicknameLanguage acepta comilla simple derecha (CHAR_SGL_QUOTE_RIGHT)
//     en lugar de duplicar la comprobación de comilla doble izquierda.
//
// --- cuidado revisar por ser implementacion de IA
package contest

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

const contestAITrainerID uint32 = 0xFFFF

// Banderas de TV Contest Live Updates (PBH: CONTESTLIVE_FLAG_* en include/tv.h).
const (
	ContestLiveFlagExcitingAppeal  uint8 = 1 << 0
	ContestLiveFlagGotNervous      uint8 = 1 << 1
	ContestLiveFlagMaxedExcitement uint8 = 1 << 2
	ContestLiveFlagUsedCombo       uint8 = 1 << 3
	ContestLiveFlagStartledOther   uint8 = 1 << 4
	ContestLiveFlagGotStartled     uint8 = 1 << 5
	ContestLiveFlagSkippedTurn     uint8 = 1 << 6
	ContestLiveFlagMadeAppeal      uint8 = 1 << 7

	ContestLiveFlagLost             uint8 = 1 << 0
	ContestLiveFlagLostSmallMargin  uint8 = 1 << 1
	ContestLiveFlagNoExcitement     uint8 = 1 << 2
	ContestLiveFlagBlewLead         uint8 = 1 << 3
	ContestLiveFlagLastBothRounds   uint8 = 1 << 4
	ContestLiveFlagRepeatedMove     uint8 = 1 << 5
	ContestLiveFlagMissedExcitement uint8 = 1 << 6
	ContestLiveFlagNoAppeals        uint8 = 1 << 7
)

// Tabla de entusiasmo [categoríaConcurso][categoríaMovimiento]
// (PBH: sContestExcitementTable en src/contest.c:999-1036).
var contestExcitementTable = [constants.ContestCategoriesCount][constants.ContestCategoriesCount]int8{
	constants.ContestCategoryCool: {
		constants.ContestCategoryCool:   +1,
		constants.ContestCategoryBeauty: 0,
		constants.ContestCategoryCute:   -1,
		constants.ContestCategorySmart:  -1,
		constants.ContestCategoryTough:  0,
	},
	constants.ContestCategoryBeauty: {
		constants.ContestCategoryCool:   0,
		constants.ContestCategoryBeauty: +1,
		constants.ContestCategoryCute:   0,
		constants.ContestCategorySmart:  -1,
		constants.ContestCategoryTough:  -1,
	},
	constants.ContestCategoryCute: {
		constants.ContestCategoryCool:   -1,
		constants.ContestCategoryBeauty: 0,
		constants.ContestCategoryCute:   +1,
		constants.ContestCategorySmart:  0,
		constants.ContestCategoryTough:  -1,
	},
	constants.ContestCategorySmart: {
		constants.ContestCategoryCool:   -1,
		constants.ContestCategoryBeauty: -1,
		constants.ContestCategoryCute:   0,
		constants.ContestCategorySmart:  +1,
		constants.ContestCategoryTough:  0,
	},
	constants.ContestCategoryTough: {
		constants.ContestCategoryCool:   0,
		constants.ContestCategoryBeauty: -1,
		constants.ContestCategoryCute:   -1,
		constants.ContestCategorySmart:  0,
		constants.ContestCategoryTough:  +1,
	},
}

// Cuadros ganadores por defecto de la Sala de Concursos
// (PBH: gDefaultContestWinners en src/data/contest_opponents.h:144-219).
var defaultContestWinners = [constants.MuseumContestWinnersStart]ContestWinner{
	{OTID: contestAITrainerID, Species: constants.SpeciesElectrike, ContestCat: constants.ContestCategoryCute, MonName: "ELETRI", TrainerName: "ERORO", ContestRank: constants.ContestRankNormal},
	{OTID: contestAITrainerID, Species: constants.SpeciesTropius, ContestCat: constants.ContestCategoryCool, MonName: "TROPILI", TrainerName: "ALAN", ContestRank: constants.ContestRankHyper},
	{OTID: contestAITrainerID, Species: constants.SpeciesXatu, ContestCat: constants.ContestCategoryBeauty, MonName: "CHATU", TrainerName: "JULIA", ContestRank: constants.ContestRankNormal},
	{OTID: contestAITrainerID, Species: constants.SpeciesPlusle, ContestCat: constants.ContestCategoryTough, MonName: "PUSLITO", TrainerName: "LEIO", ContestRank: constants.ContestRankMaster},
	{OTID: contestAITrainerID, Species: constants.SpeciesShuppet, ContestCat: constants.ContestCategorySmart, MonName: "CHUPETE", TrainerName: "MELADIA", ContestRank: constants.ContestRankSuper},
	{OTID: contestAITrainerID, Species: constants.SpeciesZangoose, ContestCat: constants.ContestCategoryCool, MonName: "ZANGO", TrainerName: "JANA", ContestRank: constants.ContestRankHyper},
	{OTID: contestAITrainerID, Species: constants.SpeciesLoudred, ContestCat: constants.ContestCategoryBeauty, MonName: "LOUDED", TrainerName: "BASILIO", ContestRank: constants.ContestRankHyper},
	{OTID: contestAITrainerID, Species: constants.SpeciesDelcatty, ContestCat: constants.ContestCategoryCute, MonName: "KITSY", TrainerName: "OTILIO", ContestRank: constants.ContestRankMaster},
}

// DefaultContestWinners devuelve una copia de los 8 cuadros ganadores por defecto de PBH.
func DefaultContestWinners() [constants.MuseumContestWinnersStart]ContestWinner {
	return defaultContestWinners
}

// ResetLinkContestBoolean reinicia el indicador de concurso por enlace
// (PBH: ResetLinkContestBoolean en src/contest.c:1054-1057).
func (m *ContestManager) ResetLinkContestBoolean() {
	if m != nil && m.State != nil {
		m.State.IsLinkContest = false
	}
}

// ResetContestLinkResults limpia el historial de resultados de concursos por enlace
// (PBH: ResetContestLinkResults en src/contest.c:5439-5447).
func (m *ContestManager) ResetContestLinkResults() {
	if m == nil || m.State == nil {
		return
	}
	m.State.ContestLinkResults = [constants.ContestCategoriesCount][constants.ContestantCount]uint16{}
}

// ClearContestWinnerPicsInContestHall restaura los 8 cuadros de la Sala a los valores PBH por defecto
// (PBH: ClearContestWinnerPicsInContestHall en src/contest.c:5528-5534).
func (m *ContestManager) ClearContestWinnerPicsInContestHall() {
	if m == nil || m.State == nil {
		return
	}
	for i := 0; i < int(constants.MuseumContestWinnersStart); i++ {
		m.State.ContestWinners[i] = defaultContestWinners[i]
	}
}

// ClearAllContestWinnerPics restaura los cuadros de Sala y vacía los del Museo
// (PBH: ClearAllContestWinnerPics en src/new_game.c:115-124).
func (m *ContestManager) ClearAllContestWinnerPics() {
	if m == nil || m.State == nil {
		return
	}
	m.ClearContestWinnerPicsInContestHall()
	for i := int(constants.MuseumContestWinnersStart); i < constants.NumContestWinners; i++ {
		m.State.ContestWinners[i] = ContestWinner{}
	}
}

// SaveLinkContestResults registra la clasificación del jugador en concurso por enlace (tope 9999)
// (PBH: SaveLinkContestResults en src/contest.c:3589-3598).
func (m *ContestManager) SaveLinkContestResults() {
	if m == nil || m.State == nil {
		return
	}
	if (m.State.LinkContestFlags & constants.LinkContestFlagIsLink) == 0 {
		return
	}
	cat := m.State.Run.Category
	placing := m.State.Run.FinalStandings[m.State.Run.PlayerMonIndex]
	if cat >= constants.ContestCategoriesCount || int(placing) >= constants.ContestantCount {
		return
	}
	cur := m.State.ContestLinkResults[cat][placing]
	if cur+1 > 9999 {
		m.State.ContestLinkResults[cat][placing] = 9999
	} else {
		m.State.ContestLinkResults[cat][placing] = cur + 1
	}
}

// GetContestEntryEligibility comprueba si pkmn puede inscribirse en la categoría y rango dados
// (PBH: GetContestEntryEligibility en src/contest.c:3001-3023).
func GetContestEntryEligibility(pkmn *entity.Pokemon, category constants.ContestCategory, rank constants.ContestRank) constants.ContestEntryResult {
	if pkmn == nil || pkmn.Box.Species == constants.SpeciesNone {
		return constants.CantEnterContest
	}
	if pkmn.Box.IsEgg {
		return constants.CantEnterContestEgg
	}
	if pkmn.HP == 0 {
		return constants.CantEnterContestFainted
	}
	var ribbon uint8
	switch category {
	case constants.ContestCategoryCool:
		ribbon = pkmn.Box.CoolRibbon
	case constants.ContestCategoryBeauty:
		ribbon = pkmn.Box.BeautyRibbon
	case constants.ContestCategoryCute:
		ribbon = pkmn.Box.CuteRibbon
	case constants.ContestCategorySmart:
		ribbon = pkmn.Box.SmartRibbon
	case constants.ContestCategoryTough:
		ribbon = pkmn.Box.ToughRibbon
	}
	if ribbon > uint8(rank) {
		return constants.CanEnterContestHighRank
	}
	if ribbon >= uint8(rank) {
		return constants.CanEnterContestEqualRank
	}
	return constants.CantEnterContest
}

func (m *ContestManager) tryPutPlayerLast() {
	if (m.State.LinkContestFlags & constants.LinkContestFlagIsLink) == 0 {
		m.State.Run.PlayerMonIndex = constants.ContestantCount - 1
	}
}

// CreateContestMonFromParty construye el concursante del jugador a partir del equipo,
// aplicando bonificaciones de pañuelos (+20 con tope 255)
// (PBH: CreateContestMonFromParty en src/contest.c:2821-2895).
func (m *ContestManager) CreateContestMonFromParty(partyIndex uint8) {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return
	}
	if partyIndex >= m.Session.Party.Count {
		return
	}
	mon := &m.Session.Party.Mons[partyIndex]
	idx := m.State.Run.PlayerMonIndex

	trainerName := ""
	gfxID := uint8(constants.ObjEventGfxLinkBrendan)
	if m.Profile != nil {
		trainerName = m.Profile.PlayerName()
		if m.Profile.PlayerGender() == constants.TrainerGenderFemale {
			gfxID = uint8(constants.ObjEventGfxLinkMay)
		}
	} else if m.Session.Profile != nil {
		trainerName = m.Session.Profile.PlayerName()
		if m.Session.Profile.PlayerGender() == constants.TrainerGenderFemale {
			gfxID = uint8(constants.ObjEventGfxLinkMay)
		}
	}

	cool := int16(mon.Box.Cool)
	beauty := int16(mon.Box.Beauty)
	cute := int16(mon.Box.Cute)
	smart := int16(mon.Box.Smart)
	tough := int16(mon.Box.Tough)

	switch mon.Box.HeldItem {
	case constants.ItemRedScarf:
		cool += 20
	case constants.ItemBlueScarf:
		beauty += 20
	case constants.ItemPinkScarf:
		cute += 20
	case constants.ItemGreenScarf:
		smart += 20
	case constants.ItemYellowScarf:
		tough += 20
	}
	clamp255 := func(v int16) uint8 {
		if v > constants.MaxCondition {
			return constants.MaxCondition
		}
		if v < 0 {
			return 0
		}
		return uint8(v)
	}

	m.State.Run.PartyIndex = partyIndex
	m.State.Run.Contestants[idx] = model.ContestOpponent{
		Species:      mon.Box.Species,
		Nickname:     mon.Box.EffectiveNickname(),
		TrainerName:  trainerName,
		TrainerGfxID: gfxID,
		AIFlags:      0,
		HighestRank:  0,
		Moves:        mon.Box.Moves,
		Cool:         clamp255(cool),
		Beauty:       clamp255(beauty),
		Cute:         clamp255(cute),
		Smart:        clamp255(smart),
		Tough:        clamp255(tough),
		Sheen:        mon.Box.Sheen,
		Personality:  mon.Box.Personality,
		OTID:         mon.Box.OTID,
		IsShiny:      mon.Box.IsShiny(),
	}
}

func opponentMatchesCategory(opp model.ContestOpponent, cat constants.ContestCategory) bool {
	switch cat {
	case constants.ContestCategoryCool:
		return opp.AIPoolCool
	case constants.ContestCategoryBeauty:
		return opp.AIPoolBeauty
	case constants.ContestCategoryCute:
		return opp.AIPoolCute
	case constants.ContestCategorySmart:
		return opp.AIPoolSmart
	case constants.ContestCategoryTough:
		return opp.AIPoolTough
	default:
		return false
	}
}

func fallbackContestOpponents(rank constants.ContestRank) [constants.ContestantCount - 1]model.ContestOpponent {
	baseCond := uint8(20 + uint8(rank)*40)
	return [constants.ContestantCount - 1]model.ContestOpponent{
		{
			Species: constants.SpeciesPoochyena, Nickname: "POOCHY", TrainerName: "JULAN",
			TrainerGfxID: uint8(constants.ObjEventGfxBoy1), AIFlags: constants.ContestAICommon,
			WhichRank: rank, Moves: [constants.MaxMonMoves]constants.Move{constants.MoveTackle, constants.MoveBite, constants.MoveHowl, constants.MoveSandAttack},
			Cool: baseCond, Beauty: baseCond, Cute: baseCond, Smart: baseCond, Tough: baseCond,
			OTID: contestAITrainerID,
		},
		{
			Species: constants.SpeciesSkitty, Nickname: "SKITTY", TrainerName: "SOLA",
			TrainerGfxID: uint8(constants.ObjEventGfxGirl1), AIFlags: constants.ContestAICommon,
			WhichRank: rank, Moves: [constants.MaxMonMoves]constants.Move{constants.MoveTackle, constants.MoveGrowl, constants.MoveTailWhip, constants.MoveCharm},
			Cool: baseCond, Beauty: baseCond, Cute: baseCond, Smart: baseCond, Tough: baseCond,
			OTID: contestAITrainerID,
		},
		{
			Species: constants.SpeciesZigzagoon, Nickname: "ZIGGY", TrainerName: "ROQUE",
			TrainerGfxID: uint8(constants.ObjEventGfxBoy2), AIFlags: constants.ContestAICommon,
			WhichRank: rank, Moves: [constants.MaxMonMoves]constants.Move{constants.MoveTackle, constants.MoveTailWhip, constants.MoveSandAttack, constants.MoveHeadbutt},
			Cool: baseCond, Beauty: baseCond, Cute: baseCond, Smart: baseCond, Tough: baseCond,
			OTID: contestAITrainerID,
		},
	}
}

// SetContestants elige 3 oponentes NPC aleatorios según categoría, rango y postgame,
// e inserta al Pokémon del jugador en la última plaza
// (PBH: SetContestants en src/contest.c:2897-2951).
func (m *ContestManager) SetContestants(category constants.ContestCategory, rank constants.ContestRank) {
	if m == nil || m.State == nil {
		return
	}
	m.State.Run.Category = category
	m.State.Run.Rank = rank
	m.tryPutPlayerLast()

	allowPostgame := false
	if ws := m.ws(); ws != nil && ws.FlagGet(constants.FlagSysGameClear) && (m.State.LinkContestFlags&constants.LinkContestFlagIsLink) == 0 {
		allowPostgame = true
	}

	var pool []model.ContestOpponent
	if snap := m.snapshot(); snap != nil && len(snap.ContestOpponents) > 0 {
		for _, opp := range snap.ContestOpponents {
			if opp.WhichRank != rank {
				continue
			}
			if allowPostgame {
				if opp.Filter == model.ContestFilterNoPostgame {
					continue
				}
			} else {
				if opp.Filter == model.ContestFilterOnlyPostgame {
					continue
				}
			}
			if opponentMatchesCategory(opp, category) {
				pool = append(pool, opp)
			}
		}
	}

	if len(pool) >= constants.ContestantCount-1 {
		for i := 0; i < constants.ContestantCount-1; i++ {
			rnd := int(m.mainRNG().Random()) % len(pool)
			m.State.Run.Contestants[i] = pool[rnd]
			pool = append(pool[:rnd], pool[rnd+1:]...)
		}
	} else {
		fb := fallbackContestOpponents(rank)
		for i := 0; i < constants.ContestantCount-1; i++ {
			m.State.Run.Contestants[i] = fb[i]
		}
	}

	m.CreateContestMonFromParty(m.State.Run.PartyIndex)
}

// SetLinkAIContestants rellena con IA las plazas vacías de un concurso por enlace
// usando GetContestRand() para sincronización entre participantes
// (PBH: SetLinkAIContestants en src/contest.c:2953-2999).
func (m *ContestManager) SetLinkAIContestants(category constants.ContestCategory, rank constants.ContestRank, isPostgame bool) {
	if m == nil || m.State == nil {
		return
	}
	numPlayers := int(m.State.NumLinkPlayers)
	if numPlayers >= constants.ContestantCount {
		return
	}
	var pool []model.ContestOpponent
	if snap := m.snapshot(); snap != nil && len(snap.ContestOpponents) > 0 {
		for _, opp := range snap.ContestOpponents {
			if opp.WhichRank != rank {
				continue
			}
			if isPostgame {
				if opp.Filter == model.ContestFilterNoPostgame {
					continue
				}
			} else {
				if opp.Filter == model.ContestFilterOnlyPostgame {
					continue
				}
			}
			if opponentMatchesCategory(opp, category) {
				pool = append(pool, opp)
			}
		}
	}

	needed := constants.ContestantCount - numPlayers
	if len(pool) >= needed {
		for i := 0; i < needed; i++ {
			rnd := int(m.GetContestRand()) % len(pool)
			m.State.Run.Contestants[numPlayers+i] = pool[rnd]
			pool = append(pool[:rnd], pool[rnd+1:]...)
		}
	} else {
		fb := fallbackContestOpponents(rank)
		for i := 0; i < needed && i < len(fb); i++ {
			m.State.Run.Contestants[numPlayers+i] = fb[i]
		}
	}
}

// CalculateContestantRound1Points calcula los puntos preliminares de Ronda 1 de un concursante:
// statMain + (statSub1 + statSub2 + sheen) / 2
// (PBH: CalculateContestantRound1Points en src/contest.c:3076-3112).
func CalculateContestantRound1Points(mon model.ContestOpponent, category constants.ContestCategory) int16 {
	var mainStat, sub1, sub2 uint16
	switch category {
	case constants.ContestCategoryCool:
		mainStat = uint16(mon.Cool)
		sub1 = uint16(mon.Tough)
		sub2 = uint16(mon.Beauty)
	case constants.ContestCategoryBeauty:
		mainStat = uint16(mon.Beauty)
		sub1 = uint16(mon.Cool)
		sub2 = uint16(mon.Cute)
	case constants.ContestCategoryCute:
		mainStat = uint16(mon.Cute)
		sub1 = uint16(mon.Beauty)
		sub2 = uint16(mon.Smart)
	case constants.ContestCategorySmart:
		mainStat = uint16(mon.Smart)
		sub1 = uint16(mon.Cute)
		sub2 = uint16(mon.Tough)
	default: // ContestCategoryTough
		mainStat = uint16(mon.Tough)
		sub1 = uint16(mon.Smart)
		sub2 = uint16(mon.Cool)
	}
	return int16(mainStat + (sub1+sub2+uint16(mon.Sheen))/2)
}

// CalculateRound1Points calcula los puntos de Ronda 1 para los 4 concursantes
// (PBH: CalculateRound1Points en src/contest.c:3114-3120).
func (m *ContestManager) CalculateRound1Points(category constants.ContestCategory) {
	if m == nil || m.State == nil {
		return
	}
	m.State.Run.Category = category
	for i := 0; i < constants.ContestantCount; i++ {
		m.State.Run.Round1Points[i] = CalculateContestantRound1Points(m.State.Run.Contestants[i], category)
	}
}

// GetMoveExcitement devuelve el cambio de entusiasmo (-1, 0 o +1) del movimiento en la categoría actual
// (PBH: Contest_GetMoveExcitement en src/contest.c:4675-4678).
func (m *ContestManager) GetMoveExcitement(move constants.Move) int8 {
	if m == nil || m.State == nil {
		return 0
	}
	cat := m.State.Run.Category
	moveCat := m.moveContestCategory(move)
	if cat >= constants.ContestCategoriesCount || moveCat >= constants.ContestCategoriesCount {
		return 0
	}
	return contestExcitementTable[cat][moveCat]
}

// InitContestSession prepara los recursos y el orden inicial de turno para las 5 rondas de exhibición
// (PBH: InitContestResources en src/contest.c:1139-1171).
func (m *ContestManager) InitContestSession() {
	if m == nil || m.State == nil {
		return
	}
	run := &m.State.Run
	run.Active = true
	run.AppealNumber = 0
	run.TurnNumber = 0
	run.CurrentContestant = 0
	run.ApplauseLevel = 0
	run.MoveHistory = [constants.ContestNumAppeals][constants.ContestantCount]constants.Move{}
	run.ExcitementHistory = [constants.ContestNumAppeals][constants.ContestantCount]int8{}
	run.AppealResults = ContestAppealResults{}
	run.Excitement = ContestExcitement{}
	run.TV = [constants.ContestantCount]ContestTV{}

	for i := 0; i < constants.ContestantCount; i++ {
		run.Status[i] = ContestantStatus{
			EffectStringID:  ContestStringNone,
			EffectStringID2: ContestStringNone,
			NextTurnOrder:   constants.ContestantNone,
		}
	}

	if (m.State.LinkContestFlags & constants.LinkContestFlagIsLink) == 0 {
		m.SortContestants(false)
	}
	for i := 0; i < constants.ContestantCount; i++ {
		run.Status[i].NextTurnOrder = constants.ContestantNone
		run.PrevTurnOrder[i] = run.TurnOrder[i]
	}
	m.ApplyNextTurnOrder()
}

// SortContestants calcula el orden de turno de los 4 concursantes usando Ronda 1 o ranking acumulado
// (PBH: SortContestants en src/contest.c:4234-4347).
func (m *ContestManager) SortContestants(useRanking bool) {
	if m == nil || m.State == nil {
		return
	}
	run := &m.State.Run
	var randomOrdering [constants.ContestantCount]uint16
	for i := 0; i < constants.ContestantCount; i++ {
		randomOrdering[i] = m.mainRNG().Random()
		for j := 0; j < i; j++ {
			if randomOrdering[i] == randomOrdering[j] {
				i--
				break
			}
		}
	}

	var scratch [constants.ContestantCount]uint8
	if !useRanking {
		for i := uint8(0); i < constants.ContestantCount; i++ {
			run.TurnOrder[i] = i
			for v3 := uint8(0); v3 < i; v3++ {
				if run.Round1Points[run.TurnOrder[v3]] < run.Round1Points[i] ||
					(run.Round1Points[run.TurnOrder[v3]] == run.Round1Points[i] &&
						randomOrdering[run.TurnOrder[v3]] < randomOrdering[i]) {
					for j := i; j > v3; j-- {
						run.TurnOrder[j] = run.TurnOrder[j-1]
					}
					run.TurnOrder[v3] = i
					break
				}
			}
		}
		scratch = run.TurnOrder
		for i := uint8(0); i < constants.ContestantCount; i++ {
			run.TurnOrder[scratch[i]] = i
		}
		return
	}

	for i := range scratch {
		scratch[i] = constants.ContestantNone
	}
	for i := uint8(0); i < constants.ContestantCount; i++ {
		j := run.Status[i].Ranking
		for int(j) < constants.ContestantCount {
			if scratch[j] == constants.ContestantNone {
				scratch[j] = i
				run.TurnOrder[i] = j
				break
			}
			j++
		}
	}
	for i := 0; i < constants.ContestantCount-1; i++ {
		for v3 := constants.ContestantCount - 1; v3 > i; v3-- {
			if run.Status[v3-1].Ranking == run.Status[v3].Ranking &&
				run.TurnOrder[v3-1] < run.TurnOrder[v3] &&
				randomOrdering[v3-1] < randomOrdering[v3] {
				run.TurnOrder[v3], run.TurnOrder[v3-1] = run.TurnOrder[v3-1], run.TurnOrder[v3]
			}
		}
	}
}

// ApplyNextTurnOrder aplica las asignaciones explícitas de NextTurnOrder y asigna el resto
// en orden ascendente de TurnOrder (PBH: ApplyNextTurnOrder en src/contest.c:4529-4595).
func (m *ContestManager) ApplyNextTurnOrder() {
	if m == nil || m.State == nil {
		return
	}
	run := &m.State.Run
	var newTurnOrder [constants.ContestantCount]uint8
	var ordered [constants.ContestantCount]bool
	for i := 0; i < constants.ContestantCount; i++ {
		newTurnOrder[i] = run.TurnOrder[i]
	}

	for i := uint8(0); i < constants.ContestantCount; i++ {
		assigned := false
		for j := uint8(0); j < constants.ContestantCount; j++ {
			if run.Status[j].NextTurnOrder == i {
				newTurnOrder[j] = i
				ordered[j] = true
				assigned = true
				break
			}
		}
		if assigned {
			continue
		}
		var nextContestant uint8
		var j uint8
		for j = 0; j < constants.ContestantCount; j++ {
			if !ordered[j] && run.Status[j].NextTurnOrder == constants.ContestantNone {
				nextContestant = j
				j++
				break
			}
		}
		for ; j < constants.ContestantCount; j++ {
			if !ordered[j] && run.Status[j].NextTurnOrder == constants.ContestantNone &&
				run.TurnOrder[nextContestant] > run.TurnOrder[j] {
				nextContestant = j
			}
		}
		newTurnOrder[nextContestant] = i
		ordered[nextContestant] = true
	}

	for i := 0; i < constants.ContestantCount; i++ {
		run.AppealResults.TurnOrder[i] = newTurnOrder[i]
		run.Status[i].NextTurnOrder = constants.ContestantNone
		run.Status[i].TurnOrderMod = 0
		run.TurnOrder[i] = newTurnOrder[i]
	}
}

// IsContestantAllowedToCombo indica si el concursante puede iniciar o completar combo
// (PBH: IsContestantAllowedToCombo en src/contest.c:4973-4979).
func (m *ContestManager) IsContestantAllowedToCombo(contestant uint8) bool {
	st := &m.State.Run.Status[contestant]
	return !st.RepeatedMove && !st.Nervous
}

// IsMonsTurnDisabled indica si el concursante tiene el turno deshabilitado (saltado o explotado)
// (PBH: Contest_IsMonsTurnDisabled en src/contest.c:3497-3503).
func (m *ContestManager) IsMonsTurnDisabled(contestant uint8) bool {
	st := &m.State.Run.Status[contestant]
	return st.NumTurnsSkipped != 0 || st.NoMoreTurns
}

// SetContestantEffectStringID asigna la cadena principal de resultado de exhibición.
func (m *ContestManager) SetContestantEffectStringID(contestant uint8, id ContestStringID) {
	m.State.Run.Status[contestant].EffectStringID = id
}

// SetContestantEffectStringID2 asigna la cadena secundaria de fallo/efecto.
func (m *ContestManager) SetContestantEffectStringID2(contestant uint8, id ContestStringID) {
	m.State.Run.Status[contestant].EffectStringID2 = id
}

// SetStartledString asigna la cadena de susto según los puntos perdidos
// (PBH: SetStartledString en src/contest.c:4489-4501).
func (m *ContestManager) SetStartledString(contestant uint8, jam uint8) {
	switch {
	case jam >= 60:
		m.SetContestantEffectStringID(contestant, ContestStringTrippedOver)
	case jam >= 40:
		m.SetContestantEffectStringID(contestant, ContestStringLeaptUp)
	case jam >= 30:
		m.SetContestantEffectStringID(contestant, ContestStringUtterCry)
	case jam >= 20:
		m.SetContestantEffectStringID(contestant, ContestStringTurnedBack)
	case jam >= 10:
		m.SetContestantEffectStringID(contestant, ContestStringLookedDown)
	}
}

// MakeContestantNervous deja nervioso al concursante cancelando su movimiento actual
// (PBH: MakeContestantNervous en src/contest.c:4513-4517).
func (m *ContestManager) MakeContestantNervous(contestant uint8) {
	m.State.Run.Status[contestant].Nervous = true
	m.State.Run.Status[contestant].CurrMove = constants.MoveNone
}

// GetChosenMove obtiene el movimiento elegido por el jugador o por la IA
// (PBH: GetChosenMove en src/contest.c:3343-3359).
func (m *ContestManager) GetChosenMove(contestant uint8) constants.Move {
	if m.IsMonsTurnDisabled(contestant) {
		return constants.MoveNone
	}
	if contestant == m.State.Run.PlayerMonIndex {
		choice := m.State.Run.PlayerMoveChoice
		if int(choice) >= constants.MaxMonMoves {
			choice = 0
		}
		return m.State.Run.Contestants[contestant].Moves[choice]
	}
	ai := m.ContestAIReset(contestant)
	moveChoice := m.ContestAIGetActionToUse(&ai)
	return m.State.Run.Contestants[contestant].Moves[moveChoice]
}

// GetAllChosenMoves selecciona los movimientos de los 4 concursantes para el turno actual
// (PBH: GetAllChosenMoves en src/contest.c:3361-3367).
func (m *ContestManager) GetAllChosenMoves() {
	for i := uint8(0); i < constants.ContestantCount; i++ {
		m.State.Run.Status[i].CurrMove = m.GetChosenMove(i)
	}
}

// CalculateAppealMoveImpact calcula la exhibición base, efecto, condición, combo, repetición y entusiasmo
// del concursante en turno (PBH: CalculateAppealMoveImpact en src/contest.c:4361-4477).
func (m *ContestManager) CalculateAppealMoveImpact(contestant uint8) {
	run := &m.State.Run
	st := &run.Status[contestant]
	st.Appeal = 0
	st.BaseAppeal = 0
	if m.IsMonsTurnDisabled(contestant) {
		return
	}

	move := st.CurrMove
	effect := m.moveContestEffect(move)
	effInfo := m.effectInfo(effect)

	st.MoveCategory = m.moveContestCategory(move)
	if move == st.PrevMove && move != constants.MoveNone {
		st.RepeatedMove = true
		st.MoveRepeatCount++
	} else {
		st.MoveRepeatCount = 0
	}
	st.BaseAppeal = int16(effInfo.Appeal)
	st.Appeal = st.BaseAppeal
	run.AppealResults.Jam = int16(effInfo.Jam)
	run.AppealResults.Jam2 = run.AppealResults.Jam
	run.AppealResults.Contestant = contestant

	for i := 0; i < constants.ContestantCount; i++ {
		run.Status[i].Jam = 0
		run.AppealResults.UnnervedPokes[i] = 0
	}

	if st.HasJudgesAttention && !AreMovesContestCombo(m.snapshot(), st.PrevMove, st.CurrMove) {
		st.HasJudgesAttention = false
	}

	m.ApplyContestEffect(effect)

	if st.ConditionMod == model.ConditionGain {
		st.Appeal += int16(st.Condition) - 10
	} else if st.AppealTripleCondition {
		st.Appeal += int16(st.Condition) * 3
	} else {
		st.Appeal += int16(st.Condition)
	}

	st.CompletedCombo = 0
	st.UsedComboMove = false
	if m.IsContestantAllowedToCombo(contestant) {
		completed := AreMovesContestCombo(m.snapshot(), st.PrevMove, st.CurrMove)
		if completed && st.HasJudgesAttention {
			st.CompletedCombo = 1
			st.UsedComboMove = true
			st.HasJudgesAttention = false
			st.ComboAppealBonus = uint8(st.BaseAppeal * int16(st.CompletedCombo))
			st.CompletedComboFlag = true
		} else {
			if m.moveComboStarter(st.CurrMove) != 0 {
				st.HasJudgesAttention = true
				st.UsedComboMove = true
			} else {
				st.HasJudgesAttention = false
			}
		}
	}

	if st.RepeatedMove {
		st.RepeatJam = (st.MoveRepeatCount + 1) * 10
	}
	if st.Nervous {
		st.HasJudgesAttention = false
		st.Appeal = 0
		st.BaseAppeal = 0
	}

	run.Excitement.MoveExcitement = m.GetMoveExcitement(st.CurrMove)
	if st.OverrideCategoryExcitement {
		run.Excitement.MoveExcitement = 1
	}
	if run.Excitement.MoveExcitement > 0 {
		if run.ApplauseLevel+run.Excitement.MoveExcitement > 4 {
			run.Excitement.ExcitementAppealBonus = 60
		} else {
			run.Excitement.ExcitementAppealBonus = 10
		}
	} else {
		run.Excitement.ExcitementAppealBonus = 0
	}

	rnd := uint8(m.mainRNG().Random() % (constants.ContestantCount - 1))
	var target uint8
	for target = 0; target < constants.ContestantCount; target++ {
		if target != contestant {
			if rnd == 0 {
				break
			}
			rnd--
		}
	}
	st.ContestantAnimTarget = target
}

func (m *ContestManager) setContestLiveUpdateFlags(contestant uint8) {
	run := &m.State.Run
	st := &run.Status[contestant]
	tv := &run.TV[contestant]

	if !run.Excitement.Frozen && run.Excitement.MoveExcitement > 0 && !st.RepeatedMove {
		tv.WinnerFlags |= ContestLiveFlagExcitingAppeal
		tv.MadeExcitingMove = true
	}
	if st.Nervous {
		tv.WinnerFlags |= ContestLiveFlagGotNervous
	}
	if !run.Excitement.Frozen && run.Excitement.MoveExcitement != 0 && run.Excitement.ExcitementAppealBonus == 60 {
		tv.WinnerFlags |= ContestLiveFlagMaxedExcitement
	}
	if st.UsedComboMove && st.CompletedCombo != 0 {
		tv.WinnerFlags |= ContestLiveFlagUsedCombo
	}
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if i != contestant && run.Status[i].Jam != 0 {
			tv.WinnerFlags |= ContestLiveFlagStartledOther
			run.TV[i].WinnerFlags |= ContestLiveFlagGotStartled
		}
	}
	if st.NumTurnsSkipped != 0 || st.NoMoreTurns {
		tv.WinnerFlags |= ContestLiveFlagSkippedTurn
	} else if !st.Nervous {
		tv.WinnerFlags |= ContestLiveFlagMadeAppeal
		tv.MadeAppeal = true
		if int(run.AppealNumber) < constants.ContestNumAppeals {
			tv.Appeals[run.AppealNumber] = st.CurrMove
		}
	}
	if st.RepeatedMove {
		tv.LoserFlags |= ContestLiveFlagRepeatedMove
	}
	if run.ApplauseLevel == 4 && !run.Excitement.Frozen && run.Excitement.MoveExcitement < 0 {
		tv.LoserFlags |= ContestLiveFlagMissedExcitement
	}
}

// ExecuteAppealTurn ejecuta un turno individual dentro de una ronda de exhibición
// (PBH: Task_DoAppeals en src/contest.c:1773-2488).
func (m *ContestManager) ExecuteAppealTurn(contestant uint8) {
	run := &m.State.Run
	run.CurrentContestant = contestant
	m.CalculateAppealMoveImpact(contestant)
	m.setContestLiveUpdateFlags(contestant)

	st := &run.Status[contestant]
	if st.NumTurnsSkipped != 0 || st.NoMoreTurns {
		return
	}
	if st.Nervous {
		st.HasJudgesAttention = false
		return
	}

	// Bonus de combo completado (src/contest.c:2186-2191)
	if st.UsedComboMove && !st.HasJudgesAttention {
		st.Appeal += int16(st.ComboAppealBonus)
	}
	// Penalización por movimiento repetido (src/contest.c:2228-2229)
	if st.RepeatedMove {
		st.Appeal -= int16(st.RepeatJam)
	}

	// Actualización del aplausómetro del público (src/contest.c:2243-2355, 2430-2434)
	if !(run.Excitement.Frozen && contestant != run.Excitement.Freezer) {
		moveExc := run.Excitement.MoveExcitement
		if st.OverrideCategoryExcitement {
			moveExc = 1
		}
		if moveExc > 0 && st.RepeatedMove {
			moveExc = 0
		}
		run.ApplauseLevel += moveExc
		if run.ApplauseLevel < 0 {
			run.ApplauseLevel = 0
		}
		if moveExc > 0 {
			st.Appeal += int16(run.Excitement.ExcitementAppealBonus)
		}
		if run.ApplauseLevel > 4 {
			run.ApplauseLevel = 0
		}
	}
}

func (m *ContestManager) rankContestants() {
	run := &m.State.Run
	var arr [constants.ContestantCount]int16
	for i := 0; i < constants.ContestantCount; i++ {
		run.Status[i].PointTotal += run.Status[i].Appeal
		arr[i] = run.Status[i].PointTotal
	}
	for i := 0; i < constants.ContestantCount-1; i++ {
		for j := constants.ContestantCount - 1; j > i; j-- {
			if arr[j-1] < arr[j] {
				arr[j], arr[j-1] = arr[j-1], arr[j]
			}
		}
	}
	for i := 0; i < constants.ContestantCount; i++ {
		for j := uint8(0); j < constants.ContestantCount; j++ {
			if run.Status[i].PointTotal == arr[j] {
				run.Status[i].Ranking = j
				break
			}
		}
	}
	m.SortContestants(true)
	m.ApplyNextTurnOrder()
}

func (m *ContestManager) setAttentionLevels() {
	run := &m.State.Run
	for i := 0; i < constants.ContestantCount; i++ {
		st := &run.Status[i]
		switch {
		case st.CurrMove == constants.MoveNone:
			st.AttentionLevel = 5
		case st.Appeal <= 0:
			st.AttentionLevel = 0
		case st.Appeal < 30:
			st.AttentionLevel = 1
		case st.Appeal < 60:
			st.AttentionLevel = 2
		case st.Appeal < 80:
			st.AttentionLevel = 3
		default:
			st.AttentionLevel = 4
		}
	}
}

func (m *ContestManager) setContestantStatusesForNextRound() {
	run := &m.State.Run
	for i := 0; i < constants.ContestantCount; i++ {
		st := &run.Status[i]
		st.Appeal = 0
		st.BaseAppeal = 0
		st.JamSafetyCount = 0
		if st.NumTurnsSkipped > 0 {
			st.NumTurnsSkipped--
		}
		st.Jam = 0
		st.Resistant = false
		st.JamReduction = 0
		st.Immune = false
		st.MoreEasilyStartled = false
		st.UsedRepeatableMove = false
		st.Nervous = false
		st.EffectStringID = ContestStringNone
		st.EffectStringID2 = ContestStringNone
		st.ConditionMod = model.ConditionNoChange
		st.RepeatedMove = false
		st.TurnOrderModAction = 0
		st.AppealTripleCondition = false
		if st.TurnSkipped {
			st.NumTurnsSkipped = 1
			st.TurnSkipped = false
		}
		if st.Exploded {
			st.NoMoreTurns = true
			st.Exploded = false
		}
		st.OverrideCategoryExcitement = false
	}
	for i := 0; i < constants.ContestantCount; i++ {
		st := &run.Status[i]
		st.PrevMove = st.CurrMove
		if int(run.AppealNumber) < constants.ContestNumAppeals {
			run.MoveHistory[run.AppealNumber][i] = st.CurrMove
			run.ExcitementHistory[run.AppealNumber][i] = m.GetMoveExcitement(st.CurrMove)
		}
		st.CurrMove = constants.MoveNone
	}
	run.Excitement.Frozen = false
}

// RunContestAppealRound ejecuta una ronda completa de exhibición (los 4 turnos en orden,
// actualización de ranking, niveles de atención y preparación de la ronda siguiente).
// Devuelve true cuando concluye la 5ª y última ronda.
func (m *ContestManager) RunContestAppealRound(playerMoveChoice uint8) bool {
	if m == nil || m.State == nil {
		return true
	}
	run := &m.State.Run
	if !run.Active {
		m.InitContestSession()
	}
	run.PlayerMoveChoice = playerMoveChoice
	m.GetAllChosenMoves()

	for turn := uint8(0); turn < constants.ContestantCount; turn++ {
		run.TurnNumber = turn
		var contestant uint8
		for i := uint8(0); i < constants.ContestantCount; i++ {
			if run.AppealResults.TurnOrder[i] == turn {
				contestant = i
				break
			}
		}
		m.ExecuteAppealTurn(contestant)
	}

	m.rankContestants()
	m.setAttentionLevels()
	m.setContestantStatusesForNextRound()
	run.AppealNumber++

	if run.AppealNumber >= constants.ContestNumAppeals {
		m.FinishContestAppeals()
		return true
	}
	return false
}

// FinishContestAppeals consolida los totales de Ronda 2, calcula la clasificación final,
// actualiza métricas de TV y marca el fin de las exhibiciones (PBH: Task_EndAppeals en src/contest.c:2703-2728).
func (m *ContestManager) FinishContestAppeals() {
	run := &m.State.Run
	for i := 0; i < constants.ContestantCount; i++ {
		run.AppealPointTotals[i] = run.Status[i].PointTotal
	}
	m.CalculateFinalScores()
	m.calculateContestLiveUpdateData()
	run.Active = false
}

// RunFullContest ejecuta un concurso completo de 5 rondas con las elecciones de movimiento del jugador.
func (m *ContestManager) RunFullContest(playerMoveChoices [constants.ContestNumAppeals]uint8) [constants.ContestantCount]uint8 {
	m.InitContestSession()
	for round := 0; round < constants.ContestNumAppeals; round++ {
		if m.RunContestAppealRound(playerMoveChoices[round]) {
			break
		}
	}
	return m.State.Run.FinalStandings
}

// CalculateFinalScores calcula Round2Points (= AppealPointTotals * 2), TotalPoints y FinalStandings
// (PBH: CalculateFinalScores en src/contest.c:3505-3523).
func (m *ContestManager) CalculateFinalScores() {
	run := &m.State.Run
	for i := 0; i < constants.ContestantCount; i++ {
		run.Round2Points[i] = run.AppealPointTotals[i] * 2
		run.TotalPoints[i] = run.Round1Points[i] + run.Round2Points[i]
	}
	m.DetermineFinalStandings()
}

// DetermineFinalStandings ordena a los 4 concursantes por TotalPoints, Round1Points y desempate RNG
// (PBH: DetermineFinalStandings + DidContestantPlaceHigher en src/contest.c:3525-3620).
func (m *ContestManager) DetermineFinalStandings() {
	run := &m.State.Run
	var randomOrdering [constants.ContestantCount]uint16
	for i := 0; i < constants.ContestantCount; i++ {
		randomOrdering[i] = m.mainRNG().Random()
		for j := 0; j < i; j++ {
			if randomOrdering[i] == randomOrdering[j] {
				i--
				break
			}
		}
	}

	var standings [constants.ContestantCount]ContestFinalStandings
	for i := 0; i < constants.ContestantCount; i++ {
		standings[i] = ContestFinalStandings{
			TotalPoints:  int32(run.TotalPoints[i]),
			Round1Points: int32(run.Round1Points[i]),
			Random:       int32(randomOrdering[i]),
			Contestant:   int32(i),
		}
	}

	for i := 0; i < constants.ContestantCount-1; i++ {
		for j := constants.ContestantCount - 1; j > i; j-- {
			if didContestantPlaceHigher(standings[j-1], standings[j]) {
				standings[j-1], standings[j] = standings[j], standings[j-1]
			}
		}
	}

	for i := uint8(0); i < constants.ContestantCount; i++ {
		run.FinalStandings[standings[i].Contestant] = i
	}
}

func didContestantPlaceHigher(a, b ContestFinalStandings) bool {
	if a.TotalPoints != b.TotalPoints {
		return a.TotalPoints < b.TotalPoints
	}
	if a.Round1Points != b.Round1Points {
		return a.Round1Points < b.Round1Points
	}
	return a.Random < b.Random
}

// GetContestWinnerSaveIdx devuelve el índice en ContestWinners desplazando los cuadros de la Sala si shift es true
// (PBH: GetContestWinnerSaveIdx en src/contest.c:5506-5526).
func (m *ContestManager) GetContestWinnerSaveIdx(rank uint8, shift bool) uint8 {
	switch constants.ContestRank(rank) {
	case constants.ContestRankNormal,
		constants.ContestRankSuper,
		constants.ContestRankHyper,
		constants.ContestRankMaster:
		if shift {
			for i := constants.NumContestHallWinners - 1; i > 0; i-- {
				m.State.ContestWinners[i] = m.State.ContestWinners[i-1]
			}
		}
		return uint8(constants.ContestWinnerHall1 - 1)
	default:
		return uint8(constants.MuseumContestWinnersStart) + uint8(m.State.Run.Category)
	}
}

// SaveContestWinner guarda al ganador en la Sala de Concursos, el Museo de Calagua o la vista previa del Artista
// (PBH: SaveContestWinner en src/contest.c:5449-5500).
func (m *ContestManager) SaveContestWinner(rank uint8) bool {
	if m == nil || m.State == nil {
		return false
	}
	run := &m.State.Run
	captionID := uint8(m.mainRNG().Random() % constants.NumPaintingCaptions)

	var winner uint8
	for winner = 0; winner < constants.ContestantCount-1; winner++ {
		if run.FinalStandings[winner] == 0 {
			break
		}
	}
	if rank == constants.ContestSaveForMuseum && winner != run.PlayerMonIndex {
		return false
	}

	captionID += uint8(constants.NumPaintingCaptions) * uint8(run.Category)
	mon := run.Contestants[winner]

	if rank != constants.ContestSaveForArtist {
		id := m.GetContestWinnerSaveIdx(rank, true)
		savedRank := run.Rank
		if (m.State.LinkContestFlags & constants.LinkContestFlagIsLink) != 0 {
			savedRank = constants.ContestRankLink
		}
		catField := run.Category
		if rank == constants.ContestSaveForMuseum {
			catField = constants.ContestCategory(captionID)
		}
		m.State.ContestWinners[id] = ContestWinner{
			Personality: mon.Personality,
			OTID:        mon.OTID,
			Species:     mon.Species,
			ContestCat:  catField,
			MonName:     mon.Nickname,
			TrainerName: mon.TrainerName,
			ContestRank: savedRank,
			IsShiny:     mon.IsShiny,
		}
	} else {
		m.State.CurContestWinner = ContestWinner{
			Personality: mon.Personality,
			OTID:        mon.OTID,
			Species:     mon.Species,
			ContestCat:  constants.ContestCategory(captionID),
			MonName:     mon.Nickname,
			TrainerName: mon.TrainerName,
			ContestRank: run.Rank,
			IsShiny:     mon.IsShiny,
		}
	}
	return true
}

func (m *ContestManager) calculateContestLiveUpdateData() {
	run := &m.State.Run
	var winner, loser uint8
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if run.FinalStandings[i] == 0 {
			winner = i
		} else if run.FinalStandings[i] == constants.ContestantCount-1 {
			loser = i
		}
	}

	run.TV[loser].LoserFlags |= ContestLiveFlagLost
	for i := uint8(0); i < constants.ContestantCount; i++ {
		if i != winner && run.TotalPoints[winner]-run.TotalPoints[i] <= 50 {
			run.TV[i].LoserFlags |= ContestLiveFlagLostSmallMargin
		}
		if !run.TV[i].MadeExcitingMove {
			run.TV[i].LoserFlags |= ContestLiveFlagNoExcitement
		}
		highestR1 := true
		for j := 0; j < constants.ContestantCount; j++ {
			if run.Round1Points[i] < run.Round1Points[j] {
				highestR1 = false
				break
			}
		}
		if highestR1 && run.FinalStandings[i] != 0 {
			run.TV[i].LoserFlags |= ContestLiveFlagBlewLead
		}
		notLastR1 := false
		notLastR2 := false
		for j := 0; j < constants.ContestantCount; j++ {
			if run.Round1Points[i] > run.Round1Points[j] {
				notLastR1 = true
			}
			if run.Round2Points[i] > run.Round2Points[j] {
				notLastR2 = true
			}
		}
		if !notLastR1 && !notLastR2 {
			run.TV[i].LoserFlags |= ContestLiveFlagLastBothRounds
		}
		if !run.TV[i].MadeAppeal {
			run.TV[i].LoserFlags |= ContestLiveFlagNoAppeals
		}
	}

	var uniqueMoves [constants.ContestNumAppeals]constants.Move
	var useCounts [constants.ContestNumAppeals]uint8
	uniqueLen := 0
	for i := 0; i < constants.ContestNumAppeals; i++ {
		mv := run.TV[winner].Appeals[i]
		if mv == constants.MoveNone {
			continue
		}
		found := false
		for j := 0; j < uniqueLen; j++ {
			if uniqueMoves[j] == mv {
				useCounts[j]++
				found = true
				break
			}
		}
		if !found {
			uniqueMoves[uniqueLen] = mv
			useCounts[uniqueLen] = 1
			uniqueLen++
		}
	}

	if uniqueLen == 0 {
		run.TV[winner].Move = constants.MoveNone
		return
	}
	var candidates []constants.Move
	var mostUses uint8
	for i := 0; i < uniqueLen; i++ {
		if useCounts[i] > mostUses {
			mostUses = useCounts[i]
			candidates = candidates[:0]
			candidates = append(candidates, uniqueMoves[i])
		} else if useCounts[i] == mostUses {
			candidates = append(candidates, uniqueMoves[i])
		}
	}
	run.TV[winner].Move = candidates[int(m.mainRNG().Random())%len(candidates)]
}

// GetMonNicknameLanguage detecta si un mote corto contiene caracteres no latinos
// (PBH: GetMonNicknameLanguage en src/contest.c:5909-5955).
// BUGFIX aplicado (src/contest.c:5940): acepta comilla simple derecha (CHAR_SGL_QUOTE_RIGHT) en lugar de
// repetir la comprobación de comilla doble izquierda.
func GetMonNicknameLanguage(nickname string, gameLang constants.Language) constants.Language {
	if len([]rune(nickname)) > 5 {
		return gameLang
	}
	for _, r := range nickname {
		valid := (r >= 'A' && r <= 'Z') ||
			(r >= 'a' && r <= 'z') ||
			(r >= '0' && r <= '9') ||
			r == ' ' || r == '.' || r == ',' || r == '!' || r == '?' ||
			r == '♂' || r == '♀' || r == '/' || r == '-' || r == '…' ||
			r == '“' || r == '”' || r == '‘' || r == '’' || r == '"' || r == '\''
		if !valid {
			return constants.LanguageJapanese
		}
	}
	return gameLang
}
