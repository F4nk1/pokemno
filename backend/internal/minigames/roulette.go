// PBH Ref: include/roulette.h, src/roulette.c (motor headless de servidor, sin sprites/paletas GBA)
package minigames

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/social/tv"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Constantes estructurales de la Ruleta (PBH: src/roulette.c:35-79).
const (
	RouletteBallsPerRound = 6
	RouletteNumColors     = 3 // 0=Orange, 1=Green, 2=Purple
	RouletteNumPokes      = 4 // 0=Wynaut, 1=Azurill, 2=Skitty, 3=Makuhita
	RouletteNumSlots      = 12
	RouletteDegreesSlot   = 30
	RouletteMaxMultiplier = 12
	RouletteNumSelections = 19

	RouletteFlagHasShroomish uint8 = 1 << 0
	RouletteFlagHasTaillow   uint8 = 1 << 1
)

// RouletteColor identifica las 3 filas de color del tablero 3×4.
type RouletteColor uint8

const (
	RouletteColorOrange RouletteColor = iota
	RouletteColorGreen
	RouletteColorPurple
)

// RoulettePoke identifica las 4 columnas de Pokémon del tablero 3×4.
type RoulettePoke uint8

const (
	RoulettePokeWynaut RoulettePoke = iota
	RoulettePokeAzurill
	RoulettePokeSkitty
	RoulettePokeMakuhita
)

// RouletteSelection identifica las 19 apuestas válidas de la cuadrícula (1..19; no existe apuesta "all").
type RouletteSelection uint8

const (
	RouletteSelNone RouletteSelection = iota
	RouletteSelColWynaut
	RouletteSelColAzurill
	RouletteSelColSkitty
	RouletteSelColMakuhita
	RouletteSelRowOrange
	RouletteSelSquOrangeWynaut
	RouletteSelSquOrangeAzurill
	RouletteSelSquOrangeSkitty
	RouletteSelSquOrangeMakuhita
	RouletteSelRowGreen
	RouletteSelSquGreenWynaut
	RouletteSelSquGreenAzurill
	RouletteSelSquGreenSkitty
	RouletteSelSquGreenMakuhita
	RouletteSelRowPurple
	RouletteSelSquPurpleWynaut
	RouletteSelSquPurpleAzurill
	RouletteSelSquPurpleSkitty
	RouletteSelSquPurpleMakuhita
)

// RouletteSlot describe una casilla de la rueda de 12 posiciones (PBH: sRouletteSlots[12]).
type RouletteSlot struct {
	Color     RouletteColor
	Poke      RoulettePoke
	SquareSel RouletteSelection
}

type rouletteTableParams struct {
	RandDistanceHigh int
	RandDistanceLow  int
	BaseTravelDist   int
}

var (
	rouletteTableMinBets = [4]uint16{1, 3, 1, 6}

	rouletteTables = [2]rouletteTableParams{
		{RandDistanceHigh: 60, RandDistanceLow: 30, BaseTravelDist: 360}, // Mesa 0 (izquierda)
		{RandDistanceHigh: 30, RandDistanceLow: 15, BaseTravelDist: 270}, // Mesa 1 (derecha)
	}

	// sRouletteSlots[12] orden horario exacto de PBH (src/roulette.c:670-720).
	rouletteWheelSlots = [RouletteNumSlots]RouletteSlot{
		{RouletteColorOrange, RoulettePokeWynaut, RouletteSelSquOrangeWynaut},
		{RouletteColorGreen, RoulettePokeAzurill, RouletteSelSquGreenAzurill},
		{RouletteColorPurple, RoulettePokeSkitty, RouletteSelSquPurpleSkitty},
		{RouletteColorOrange, RoulettePokeMakuhita, RouletteSelSquOrangeMakuhita},
		{RouletteColorGreen, RoulettePokeWynaut, RouletteSelSquGreenWynaut},
		{RouletteColorPurple, RoulettePokeAzurill, RouletteSelSquPurpleAzurill},
		{RouletteColorOrange, RoulettePokeSkitty, RouletteSelSquOrangeSkitty},
		{RouletteColorGreen, RoulettePokeMakuhita, RouletteSelSquGreenMakuhita},
		{RouletteColorPurple, RoulettePokeWynaut, RouletteSelSquPurpleWynaut},
		{RouletteColorOrange, RoulettePokeAzurill, RouletteSelSquOrangeAzurill},
		{RouletteColorGreen, RoulettePokeSkitty, RouletteSelSquGreenSkitty},
		{RouletteColorPurple, RoulettePokeMakuhita, RouletteSelSquPurpleMakuhita},
	}

	rouletteMultipliers = [5]uint16{0, 3, 4, 6, 12}
)

// RouletteMinBet devuelve la apuesta mínima para tableID (0 o 1) y día de servicio Game Corner
// (PBH: sTableMinBets[GET_MIN_BET_ID(var)] en src/roulette.c:721).
func RouletteMinBet(tableID uint8, isServiceDay bool) uint16 {
	idx := int(tableID & 1)
	if isServiceDay {
		idx += 2
	}
	return rouletteTableMinBets[idx]
}

// DetectRoulettePartySpecies comprueba la presencia de Shroomish y Taillow en el equipo (PBH: src/roulette.c:1054-1066).
func DetectRoulettePartySpecies(party *storage.Party) uint8 {
	if party == nil {
		return 0
	}
	var flags uint8
	for i := 0; i < int(party.Count) && i < constants.PartySize; i++ {
		mon := &party.Mons[i]
		if mon.Box.IsEgg {
			continue
		}
		if mon.Box.Species == constants.SpeciesShroomish {
			flags |= RouletteFlagHasShroomish
		} else if mon.Box.Species == constants.SpeciesTaillow {
			flags |= RouletteFlagHasTaillow
		}
	}
	return flags
}

// RouletteSession encapsula todo el estado autoritativo de una sesión de Ruleta (cero globales).
type RouletteSession struct {
	TableID           uint8
	IsServiceDay      bool
	MinBet            uint16
	PartySpeciesFlags uint8
	HitFlags          uint16 // bitmask de los 12 slots de la rueda
	PokeHits          [RouletteNumPokes]uint8
	ColorHits         [RouletteNumColors]uint8
	BallNum           uint8 // 0..5 dentro de la ronda de 6 bolas
	TotalBallNum      uint16
	ConsecutiveWins   uint32
	Coins             uint16
	WheelAngle        int // ángulo actual de la rueda [0..359]
}

// RouletteSpinOutcome resume el resultado autoritativo de lanzar una bola de Ruleta.
type RouletteSpinOutcome struct {
	Selection      RouletteSelection
	LandedSlot     int
	Slot           RouletteSlot
	WasStuck       bool
	UsedTaillow    bool
	Won            bool
	Multiplier     uint16
	Payout         uint16
	BoardCleared   bool
	CoinsAfter     uint16
	ConsecutiveWin uint32
}

// NewRouletteSession inicializa una sesión de Ruleta y registra las fichas iniciales en TV (PBH: src/roulette.c:1020-1160).
func NewRouletteSession(
	tableID uint8,
	isServiceDay bool,
	playerCoins uint16,
	party *storage.Party,
	tvState *tv.TVState,
) *RouletteSession {
	tID := tableID & 1
	if tvState != nil {
		tvState.AlertTVThatPlayerPlayedRoulette(playerCoins)
	}
	return &RouletteSession{
		TableID:           tID,
		IsServiceDay:      isServiceDay,
		MinBet:            RouletteMinBet(tID, isServiceDay),
		PartySpeciesFlags: DetectRoulettePartySpecies(party),
		Coins:             playerCoins,
	}
}

// GetMultiplier calcula el multiplicador dinámico (×3, ×4, ×6, ×12 o 0 si bloqueado) para sel
// (PBH: GetMultiplier en src/roulette.c:2170-2195).
func (rs *RouletteSession) GetMultiplier(sel RouletteSelection) uint16 {
	if rs == nil || sel < 1 || sel > RouletteNumSelections {
		return 0
	}
	switch sel {
	case RouletteSelColWynaut, RouletteSelColAzurill, RouletteSelColSkitty, RouletteSelColMakuhita:
		hits := rs.PokeHits[int(sel-RouletteSelColWynaut)]
		if hits >= RouletteNumColors {
			return 0
		}
		// 0 hits -> idx 2 (x4), 1 hit -> idx 3 (x6), 2 hits -> idx 4 (x12)
		return rouletteMultipliers[hits+2]
	case RouletteSelRowOrange:
		return rowMultiplier(rs.ColorHits[RouletteColorOrange])
	case RouletteSelRowGreen:
		return rowMultiplier(rs.ColorHits[RouletteColorGreen])
	case RouletteSelRowPurple:
		return rowMultiplier(rs.ColorHits[RouletteColorPurple])
	default:
		slotIdx := selectionToSlotIndex(sel)
		if slotIdx < 0 || (rs.HitFlags&(1<<uint(slotIdx))) != 0 {
			return 0
		}
		return RouletteMaxMultiplier
	}
}

func rowMultiplier(hits uint8) uint16 {
	if hits >= RouletteNumPokes {
		return 0
	}
	// 0 hits -> x3, 1 -> x4, 2 -> x6, 3 -> x12
	return rouletteMultipliers[hits+1]
}

func selectionToSlotIndex(sel RouletteSelection) int {
	for i, sl := range rouletteWheelSlots {
		if sl.SquareSel == sel {
			return i
		}
	}
	return -1
}

// IsSlotInSelection devuelve true si el slot [0..11] de la rueda gana la apuesta sel.
func IsSlotInSelection(slotIdx int, sel RouletteSelection) bool {
	if slotIdx < 0 || slotIdx >= RouletteNumSlots {
		return false
	}
	sl := rouletteWheelSlots[slotIdx]
	switch sel {
	case RouletteSelColWynaut:
		return sl.Poke == RoulettePokeWynaut
	case RouletteSelColAzurill:
		return sl.Poke == RoulettePokeAzurill
	case RouletteSelColSkitty:
		return sl.Poke == RoulettePokeSkitty
	case RouletteSelColMakuhita:
		return sl.Poke == RoulettePokeMakuhita
	case RouletteSelRowOrange:
		return sl.Color == RouletteColorOrange
	case RouletteSelRowGreen:
		return sl.Color == RouletteColorGreen
	case RouletteSelRowPurple:
		return sl.Color == RouletteColorPurple
	default:
		return sl.SquareSel == sel
	}
}

// GetRandomForBallTravelDistance replica exactamente GetRandomForBallTravelDistance (src/roulette.c:1463-1528).
func (rs *RouletteSession) GetRandomForBallTravelDistance(localHour int8, randVal uint16) int {
	params := rouletteTables[rs.TableID&1]
	low := params.RandDistanceLow
	high := params.RandDistanceHigh
	hasShroom := (rs.PartySpeciesFlags & RouletteFlagHasShroomish) != 0
	hasTaillow := (rs.PartySpeciesFlags & RouletteFlagHasTaillow) != 0

	switch {
	case hasShroom && hasTaillow:
		if localHour >= 4 && localHour <= 10 {
			if rs.TotalBallNum < 6 || (randVal&1) != 0 {
				return maxInt(1, low/2)
			}
			return 1
		}
		if (randVal&1) != 0 && rs.TotalBallNum > 6 {
			return maxInt(1, low/4)
		}
		return maxInt(1, low/2)

	case hasShroom || hasTaillow:
		if localHour >= 4 && localHour <= 9 {
			if rs.TotalBallNum < 12 || (randVal&1) != 0 {
				return maxInt(1, low/2)
			}
			return 1
		}
		if (randVal & 3) == 0 {
			return maxInt(1, low/2)
		}
		return maxInt(1, low)

	default:
		if localHour >= 4 && localHour <= 9 {
			if (randVal & 3) == 0 {
				return 1
			}
			return maxInt(1, low/2)
		}
		if (randVal & 3) == 0 {
			if rs.TotalBallNum > 12 {
				return maxInt(1, low/2)
			}
			return maxInt(1, low)
		}
		if (randVal & 0x8000) != 0 {
			if rs.TotalBallNum > 12 {
				return maxInt(1, low)
			}
			return maxInt(1, high)
		}
		return maxInt(1, high*2)
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// PlaceBetAndSpin deduce MinBet, lanza la bola usando la fórmula RTC/Shroomish/Taillow + desatasco,
// resuelve premio, actualiza GAME_STAT_CONSECUTIVE_ROULETTE_WINS y VAR_DAILY_ROULETTE, y limpia tras 6 bolas.
func (rs *RouletteSession) PlaceBetAndSpin(
	ws *state.WorldState,
	r *rng.RNG,
	sel RouletteSelection,
	localHour int8,
) (RouletteSpinOutcome, bool) {
	if rs == nil || r == nil {
		return RouletteSpinOutcome{}, false
	}
	mult := rs.GetMultiplier(sel)
	if mult == 0 || rs.Coins < rs.MinBet {
		return RouletteSpinOutcome{}, false
	}

	rs.Coins -= rs.MinBet
	if ws != nil {
		ws.VarSet(constants.VarDailyRoulette, ws.VarGet(constants.VarDailyRoulette)+1)
	}

	// Inicialización de ángulo y distancia de viaje de la bola (PBH: Task_InitBallRoll en src/roulette.c:1530-1567).
	rand1 := r.Random()
	randMod := rand1 % 100
	spread := rs.GetRandomForBallTravelDistance(localHour, rand1)
	randTravelDist := int(rand1%uint16(spread)) - (spread / 2)

	startAngles := [4]int{0, 180, 90, 270}
	basePair := 0
	if localHour >= 13 {
		basePair = 1
	}
	pairOffset := basePair * 2
	if randMod >= 80 {
		pairOffset = (1 - basePair) * 2
	}
	startAngle := startAngles[int(rand1&1)+pairOffset]

	params := rouletteTables[rs.TableID&1]
	totalTravel := params.BaseTravelDist + randTravelDist
	rs.WheelAngle = (rs.WheelAngle + totalTravel) % 360
	relAngle := (startAngle + totalTravel + rs.WheelAngle) % 360
	if relAngle < 0 {
		relAngle += 360
	}
	hitSlot := (relAngle / RouletteDegreesSlot) % RouletteNumSlots

	// Resolución de aterrizaje / bola atascada (PBH: SpriteCB_RollBall_TryLand & SetBallStuck en src/roulette.c:3939-4218).
	landedSlot := hitSlot
	wasStuck := false
	usedTaillow := false

	if (rs.HitFlags & (1 << uint(hitSlot))) != 0 {
		fallRight := (r.Random() & 1) != 0
		adjSlot := (hitSlot + RouletteNumSlots - 1) % RouletteNumSlots
		if fallRight {
			adjSlot = (hitSlot + 1) % RouletteNumSlots
		}
		if (rs.HitFlags & (1 << uint(adjSlot))) == 0 {
			landedSlot = adjSlot
		} else {
			wasStuck = true
			stuckHitSlot := hitSlot
			if fallRight {
				stuckHitSlot = adjSlot
			}
			stuckRand := r.Random()
			quadrant := ((int(rs.TableID)*30 + 48) / 90) % 4
			usedTaillow = (quadrant % 2) == 1
			maxCheck := 7
			if usedTaillow && rs.TableID == 1 {
				maxCheck = 11
			}
			var candidates []int
			betSlot := -1
			for off := 2; off < maxCheck; off++ {
				cand := (stuckHitSlot + off) % RouletteNumSlots
				if (rs.HitFlags & (1 << uint(cand))) == 0 {
					candidates = append(candidates, cand)
					if betSlot < 0 && IsSlotInSelection(cand, sel) {
						betSlot = cand
					}
				}
			}
			if len(candidates) == 0 {
				// Respaldo de seguridad si la rueda estuviera casi llena.
				for s := 0; s < RouletteNumSlots; s++ {
					if (rs.HitFlags & (1 << uint(s))) == 0 {
						candidates = append(candidates, s)
					}
				}
			}
			if len(candidates) > 0 {
				speciesBit := RouletteFlagHasShroomish
				if usedTaillow {
					speciesBit = RouletteFlagHasTaillow
				}
				if (rs.PartySpeciesFlags&speciesBit) != 0 && betSlot >= 0 && (stuckRand%256) < 192 {
					landedSlot = betSlot
				} else {
					landedSlot = candidates[int(stuckRand)%len(candidates)]
				}
			}
		}
	}

	// Registrar golpe en rueda y tablero.
	slotInfo := rouletteWheelSlots[landedSlot]
	rs.HitFlags |= 1 << uint(landedSlot)
	rs.PokeHits[slotInfo.Poke]++
	rs.ColorHits[slotInfo.Color]++
	rs.BallNum++
	rs.TotalBallNum++

	won := IsSlotInSelection(landedSlot, sel)
	var payout uint16
	if won {
		payout = rs.MinBet * mult
		next := uint32(rs.Coins) + uint32(payout)
		if next > uint32(constants.MaxCoins) {
			next = uint32(constants.MaxCoins)
		}
		rs.Coins = uint16(next)
		rs.ConsecutiveWins++
		if ws != nil && rs.ConsecutiveWins > ws.GetGameStat(constants.GameStatConsecutiveRouletteWins) {
			ws.SetGameStat(constants.GameStatConsecutiveRouletteWins, rs.ConsecutiveWins)
		}
	} else {
		rs.ConsecutiveWins = 0
	}

	boardCleared := false
	if rs.BallNum >= RouletteBallsPerRound {
		rs.HitFlags = 0
		rs.PokeHits = [RouletteNumPokes]uint8{}
		rs.ColorHits = [RouletteNumColors]uint8{}
		rs.BallNum = 0
		boardCleared = true
	}

	return RouletteSpinOutcome{
		Selection:      sel,
		LandedSlot:     landedSlot,
		Slot:           slotInfo,
		WasStuck:       wasStuck,
		UsedTaillow:    usedTaillow,
		Won:            won,
		Multiplier:     mult,
		Payout:         payout,
		BoardCleared:   boardCleared,
		CoinsAfter:     rs.Coins,
		ConsecutiveWin: rs.ConsecutiveWins,
	}, true
}

// Exit persiste las fichas finales y evalúa TVSHOW_FIND_THAT_GAMER (PBH: src/roulette.c:1878).
func (rs *RouletteSession) Exit(
	playerCoins *uint16,
	tvState *tv.TVState,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) {
	if rs == nil {
		return
	}
	if playerCoins != nil {
		*playerCoins = rs.Coins
	}
	if tvState != nil {
		tvState.TryPutFindThatGamerOnAir(rs.Coins, playerName, trainerID, gameLanguage)
	}
}
