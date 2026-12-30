// PBH Ref: include/slot_machine.h, src/slot_machine.c, src/field_specials.c:1393-1431 (motor headless de servidor, sin sprites/paletas GBA)
package minigames

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/social/events"
	"github.com/F4nk1/pokemno/backend/internal/social/tv"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Constantes estructurales de Tragaperras (PBH: src/slot_machine.c:34-159).
const (
	SlotMaxBet          uint8 = 3
	SlotSymbolsPerReel  int   = 21
	SlotNumReels        int   = 3
	SlotMaxExtraTurns   int   = 4
	SlotMaxPikaBolts    uint8 = 16
	SlotReelNormalSpeed uint8 = 8
	SlotReelHalfSpeed   uint8 = 4
	SlotReelQuarterSpd  uint8 = 2
)

// SlotSymbol identifica los 7 símbolos de los rodillos (PBH: SYMBOL_* en src/slot_machine.c:74-82).
type SlotSymbol uint8

const (
	SlotSym7Red SlotSymbol = iota
	SlotSym7Blue
	SlotSymAzurill
	SlotSymLotad
	SlotSymCherry
	SlotSymPower
	SlotSymReplay
)

// SlotBiasFlag representa la máscara de sesgo interno de la máquina (PBH: BIAS_* en src/slot_machine.c:52-68).
type SlotBiasFlag uint8

const (
	SlotBiasNone      SlotBiasFlag = 0
	SlotBiasReplay    SlotBiasFlag = 1 << 0
	SlotBiasCherry    SlotBiasFlag = 1 << 1
	SlotBiasLotad     SlotBiasFlag = 1 << 2
	SlotBiasAzurill   SlotBiasFlag = 1 << 3
	SlotBiasPower     SlotBiasFlag = 1 << 4
	SlotBiasReelTime  SlotBiasFlag = 1 << 5
	SlotBiasMixed7    SlotBiasFlag = 1 << 6
	SlotBiasStraight7 SlotBiasFlag = 1 << 7
)

// SlotMatchFlag representa la máscara de combinaciones ganadoras obtenidas en un giro (PBH: MATCH_*).
type SlotMatchFlag uint16

const (
	SlotMatchNone         SlotMatchFlag = 0
	SlotMatchCherry       SlotMatchFlag = 1 << 0
	SlotMatchTopBotCherry SlotMatchFlag = 1 << 1
	SlotMatchReplay       SlotMatchFlag = 1 << 2
	SlotMatchLotad        SlotMatchFlag = 1 << 3
	SlotMatchAzurill      SlotMatchFlag = 1 << 4
	SlotMatchPower        SlotMatchFlag = 1 << 5
	SlotMatchMixed7       SlotMatchFlag = 1 << 6
	SlotMatchRed7         SlotMatchFlag = 1 << 7
	SlotMatchBlue7        SlotMatchFlag = 1 << 8
)

// Tablas exactas de PBH (src/field_specials.c:1393-1431, src/slot_machine.c:5231-5521).
var (
	slotMachineRandomSeeds = [constants.SlotMachineCount]uint8{
		12, 2, 4, 5, 1, 8, 7, 11, 3, 10, 9, 6,
	}

	slotMachineIDsNormal = [constants.SlotMachineCount]constants.SlotMachineID{
		constants.SlotMachineUnluckiest,
		constants.SlotMachineUnluckier, constants.SlotMachineUnluckier,
		constants.SlotMachineUnlucky, constants.SlotMachineUnlucky, constants.SlotMachineUnlucky,
		constants.SlotMachineLucky, constants.SlotMachineLucky, constants.SlotMachineLucky,
		constants.SlotMachineLuckier, constants.SlotMachineLuckier,
		constants.SlotMachineLuckiest,
	}

	slotMachineIDsServiceDay = [constants.SlotMachineCount]constants.SlotMachineID{
		constants.SlotMachineLucky, constants.SlotMachineLucky, constants.SlotMachineLucky,
		constants.SlotMachineLucky, constants.SlotMachineLucky, constants.SlotMachineLucky,
		constants.SlotMachineLuckier, constants.SlotMachineLuckier, constants.SlotMachineLuckier, constants.SlotMachineLuckier,
		constants.SlotMachineLuckiest, constants.SlotMachineLuckiest,
	}

	// sReelSymbols[3][21] exacto de PBH (src/slot_machine.c:5231-5302).
	slotReelSymbols = [SlotNumReels][SlotSymbolsPerReel]SlotSymbol{
		// LEFT_REEL
		{
			SlotSym7Red, SlotSymCherry, SlotSymAzurill, SlotSymReplay, SlotSymPower, SlotSymLotad, SlotSym7Blue,
			SlotSymLotad, SlotSymCherry, SlotSymPower, SlotSymReplay, SlotSymAzurill, SlotSym7Red, SlotSymPower,
			SlotSymLotad, SlotSymReplay, SlotSymAzurill, SlotSym7Blue, SlotSymPower, SlotSymLotad, SlotSymReplay,
		},
		// MIDDLE_REEL
		{
			SlotSym7Red, SlotSymCherry, SlotSymReplay, SlotSymLotad, SlotSymAzurill, SlotSymCherry, SlotSymReplay,
			SlotSymPower, SlotSymPower, SlotSymLotad, SlotSym7Blue, SlotSymLotad, SlotSymReplay, SlotSymCherry,
			SlotSymAzurill, SlotSymLotad, SlotSymReplay, SlotSymCherry, SlotSymLotad, SlotSymReplay, SlotSymCherry,
		},
		// RIGHT_REEL
		{
			SlotSym7Red, SlotSymPower, SlotSym7Blue, SlotSymReplay, SlotSymLotad, SlotSymAzurill, SlotSymReplay,
			SlotSymLotad, SlotSymPower, SlotSymAzurill, SlotSymReplay, SlotSymLotad, SlotSymAzurill, SlotSymPower,
			SlotSymReplay, SlotSymLotad, SlotSymAzurill, SlotSymPower, SlotSymReplay, SlotSymLotad, SlotSymCherry,
		},
	}

	slotInitialReelPositions = [SlotNumReels][2]int{
		{0, 6},
		{0, 10},
		{0, 2},
	}

	slotSpecialDrawOdds = [constants.NumSlotMachineIDs][SlotMaxBet]uint16{
		{1, 1, 12},
		{1, 1, 14},
		{2, 2, 14},
		{2, 2, 14},
		{2, 3, 16},
		{3, 3, 16},
	}

	slotBiasesSpecial = [3]SlotBiasFlag{SlotBiasStraight7, SlotBiasReelTime, SlotBiasMixed7}
	slotSpecialProbs  = [3][constants.NumSlotMachineIDs]uint16{
		{25, 25, 30, 40, 40, 50}, // BIAS_STRAIGHT_7
		{25, 25, 30, 30, 35, 35}, // BIAS_REELTIME
		{25, 25, 30, 25, 25, 30}, // BIAS_MIXED_7
	}

	slotBiasesRegular = [5]SlotBiasFlag{SlotBiasPower, SlotBiasAzurill, SlotBiasLotad, SlotBiasCherry, SlotBiasReplay}
	slotRegularProbs  = [5][constants.NumSlotMachineIDs]int{
		{20, 25, 25, 20, 25, 25}, // BIAS_POWER (+10 si luckyGame)
		{12, 15, 15, 18, 19, 22}, // BIAS_AZURILL
		{25, 25, 25, 30, 30, 40}, // BIAS_LOTAD
		{25, 25, 20, 20, 15, 15}, // BIAS_CHERRY
		{40, 40, 35, 35, 40, 40}, // BIAS_REPLAY (-10 si luckyGame)
	}

	slotReelTimeProbsNormal = [6][17]uint16{
		{243, 243, 243, 80, 80, 80, 80, 40, 40, 40, 40, 40, 40, 5, 5, 5, 5},
		{5, 5, 5, 150, 150, 150, 150, 130, 130, 130, 130, 130, 130, 100, 100, 100, 5},
		{4, 4, 4, 20, 20, 20, 20, 80, 80, 80, 80, 80, 80, 100, 100, 100, 40},
		{2, 2, 2, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 45, 45, 45, 100},
		{1, 1, 1, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 5, 5, 5, 100},
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 6},
	}

	slotReelTimeProbsLucky = [6][17]uint16{
		{243, 243, 243, 200, 200, 200, 200, 160, 160, 160, 160, 160, 160, 70, 70, 70, 5},
		{5, 5, 5, 25, 25, 25, 25, 5, 5, 5, 5, 5, 5, 2, 2, 2, 6},
		{4, 4, 4, 25, 25, 25, 25, 30, 30, 30, 30, 30, 30, 40, 40, 40, 35},
		{2, 2, 2, 3, 3, 3, 3, 30, 30, 30, 30, 30, 30, 100, 100, 100, 50},
		{1, 1, 1, 2, 2, 2, 2, 30, 30, 30, 30, 30, 30, 40, 40, 40, 100},
		{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 4, 4, 4, 60},
	}

	slotReelTimeSpeedProbs = [5][2]uint16{
		{10, 5},
		{10, 10},
		{10, 15},
		{10, 25},
		{10, 35},
	}

	slotQuarterSpeedBoost = [5]uint16{0, 5, 10, 15, 20}
)

// GetSlotMachineID calcula el perfil de suerte [0..5] para la máquina física slotIdx [0..11]
// usando dewfordTrends[0] y POKENEWS_GAME_CORNER (PBH: GetSlotMachineId en src/field_specials.c:1393-1431).
func GetSlotMachineID(slotIdx uint8, trends *events.DewfordTrendState, isServiceDay bool) constants.SlotMachineID {
	if int(slotIdx) >= constants.SlotMachineCount {
		slotIdx = 0
	}
	var trendiness, trendRand uint32
	if trends != nil {
		trendiness = uint32(trends.Trends[0].Trendiness)
		trendRand = uint32(trends.Trends[0].Rand)
	}
	rnd := (trendiness + trendRand + uint32(slotMachineRandomSeeds[slotIdx])) % constants.SlotMachineCount
	if isServiceDay {
		return slotMachineIDsServiceDay[rnd]
	}
	return slotMachineIDsNormal[rnd]
}

// SlotMachineSession encapsula todo el estado autoritativo de una partida de Tragaperras (sin globales mutables).
type SlotMachineSession struct {
	MachineID         constants.SlotMachineID
	LuckyGame         bool
	PikaPowerBolts    uint8
	MachineBias       SlotBiasFlag
	DidNotFailBias    bool
	BiasSymbol        SlotSymbol
	ReelTimeSpinsLeft uint8
	ReelTimeSpinsUsed uint8
	ReelSpeed         uint8
	Coins             uint16
	NetCoinLoss       uint16
	Bet               uint8
	PendingReplay     bool
	ReelPositions     [SlotNumReels]int
}

// SlotSpinOutcome resume el resultado autoritativo de un giro completo de Tragaperras.
type SlotSpinOutcome struct {
	Bet            uint8
	ReelPositions  [SlotNumReels]int
	VisibleGrid    [3][3]SlotSymbol // [row 0=top..2=bottom][reel 0..2]
	Matches        SlotMatchFlag
	Payout         uint16
	FreeReplay     bool
	ReelTimeActive bool
	ReelSpeed      uint8
	CoinsAfter     uint16
}

// NewSlotMachineSession inicia una sesión cargando las fichas del jugador y avisando a TV (PBH: InitSlotMachine).
func NewSlotMachineSession(
	machineID constants.SlotMachineID,
	playerCoins uint16,
	r *rng.RNG,
	tvState *tv.TVState,
) *SlotMachineSession {
	if machineID >= constants.NumSlotMachineIDs {
		machineID = constants.SlotMachineUnluckiest
	}
	lucky := false
	if r != nil {
		lucky = (r.Random() & 1) != 0
	}
	luckyIdx := 0
	if lucky {
		luckyIdx = 1
	}
	if tvState != nil {
		tvState.AlertTVThatPlayerPlayedSlotMachine(playerCoins)
	}
	return &SlotMachineSession{
		MachineID: machineID,
		LuckyGame: lucky,
		ReelSpeed: SlotReelNormalSpeed,
		Coins:     playerCoins,
		ReelPositions: [SlotNumReels]int{
			slotInitialReelPositions[0][luckyIdx],
			slotInitialReelPositions[1][luckyIdx],
			slotInitialReelPositions[2][luckyIdx],
		},
	}
}

// GetSymbolAtRest devuelve el símbolo en el desplazamiento vertical offset (1=arriba, 2=centro, 3=abajo)
// (PBH: GetSymbolAtRest en src/slot_machine.c).
func (sm *SlotMachineSession) GetSymbolAtRest(reel, offset int) SlotSymbol {
	pos := (sm.ReelPositions[reel] + offset) % SlotSymbolsPerReel
	if pos < 0 {
		pos += SlotSymbolsPerReel
	}
	return slotReelSymbols[reel][pos]
}

// VisibleGrid devuelve los 3×3 símbolos visibles (fila 0=arriba, 1=centro, 2=abajo).
func (sm *SlotMachineSession) VisibleGrid() [3][3]SlotSymbol {
	var grid [3][3]SlotSymbol
	for row := 0; row < 3; row++ {
		for reel := 0; reel < SlotNumReels; reel++ {
			grid[row][reel] = sm.GetSymbolAtRest(reel, row+1)
		}
	}
	return grid
}

// DrawMachineBias ejecuta el sorteo de sesgo de 3 pasos (PBH: DrawMachineBias en src/slot_machine.c:1796-1925).
func (sm *SlotMachineSession) DrawMachineBias(r *rng.RNG) {
	if sm == nil || r == nil || sm.ReelTimeSpinsLeft > 0 || sm.Bet == 0 || sm.Bet > SlotMaxBet {
		return
	}
	// Persistir BIAS_STRAIGHT_7 / BIAS_MIXED_7 hasta lograr un 7.
	if (sm.MachineBias & (SlotBiasStraight7 | SlotBiasMixed7)) != 0 {
		sm.DidNotFailBias = true
		return
	}
	sm.MachineBias = SlotBiasNone
	sm.DidNotFailBias = true

	// Paso 1: compuerta especial.
	if (r.Random() & 0xFF) < slotSpecialDrawOdds[sm.MachineID][sm.Bet-1] {
		// Paso 2: sesgo especial secuencial.
		for i, flag := range slotBiasesSpecial {
			if (r.Random() & 0xFF) < slotSpecialProbs[i][sm.MachineID] {
				sm.MachineBias |= flag
				if flag == SlotBiasStraight7 || flag == SlotBiasMixed7 {
					return
				}
				break
			}
		}
	}

	// Paso 3: sesgo regular secuencial.
	for i, flag := range slotBiasesRegular {
		prob := slotRegularProbs[i][sm.MachineID]
		if flag == SlotBiasPower && sm.LuckyGame {
			prob += 10
			if prob > 256 {
				prob = 256
			}
		} else if flag == SlotBiasReplay && sm.LuckyGame {
			prob -= 10
			if prob < 0 {
				prob = 0
			}
		}
		if int(r.Random()&0xFF) < prob {
			sm.MachineBias |= flag
			return
		}
	}
}

// GetReelTimeDraw sortea la cantidad de giros gratis de ReelTime (0..5) según PikaPowerBolts y LuckyGame
// (PBH: GetReelTimeDraw en src/slot_machine.c:1939-1955).
func (sm *SlotMachineSession) GetReelTimeDraw(r *rng.RNG) uint8 {
	if sm == nil || r == nil {
		return 0
	}
	bolts := sm.PikaPowerBolts
	if bolts > SlotMaxPikaBolts {
		bolts = SlotMaxPikaBolts
	}
	probs := &slotReelTimeProbsNormal
	if sm.LuckyGame {
		probs = &slotReelTimeProbsLucky
	}
	if (r.Random() & 0xFF) < probs[0][bolts] {
		return 0
	}
	for spins := uint8(5); spins >= 1; spins-- {
		if (r.Random() & 0xFF) < probs[spins][bolts] {
			return spins
		}
	}
	return 0
}

// ReelTimeSpeed determina la velocidad de rodillo (Normal=8, Half=4, Quarter=2) según NetCoinLoss y ReelTimeSpinsUsed
// (PBH: ReelTimeSpeed en src/slot_machine.c:1967-1990).
func (sm *SlotMachineSession) ReelTimeSpeed(r *rng.RNG) uint8 {
	if sm == nil || r == nil {
		return SlotReelNormalSpeed
	}
	tier := 0
	switch {
	case sm.NetCoinLoss >= 300:
		tier = 4
	case sm.NetCoinLoss >= 250:
		tier = 3
	case sm.NetCoinLoss >= 200:
		tier = 2
	case sm.NetCoinLoss >= 150:
		tier = 1
	}
	used := int(sm.ReelTimeSpinsUsed)
	if used >= len(slotQuarterSpeedBoost) {
		used = len(slotQuarterSpeedBoost) - 1
	}
	if (r.Random() % 100) < slotReelTimeSpeedProbs[tier][0] {
		return SlotReelHalfSpeed
	}
	if (r.Random() % 100) < slotReelTimeSpeedProbs[tier][1]+slotQuarterSpeedBoost[used] {
		return SlotReelQuarterSpd
	}
	return SlotReelNormalSpeed
}

// EvaluateSlotMatch calcula la combinación ganadora para 3 símbolos en una línea
// (PBH: GetMatchFromSymbols en src/slot_machine.c:2077-2088).
func EvaluateSlotMatch(s1, s2, s3 SlotSymbol, isTopOrBottom bool, isDiagonal bool) (SlotMatchFlag, uint16) {
	if s1 == s2 && s2 == s3 {
		switch s1 {
		case SlotSym7Red:
			return SlotMatchRed7, 300
		case SlotSym7Blue:
			return SlotMatchBlue7, 300
		case SlotSymAzurill:
			return SlotMatchAzurill, 12
		case SlotSymLotad:
			return SlotMatchLotad, 6
		case SlotSymCherry:
			if isTopOrBottom {
				return SlotMatchTopBotCherry, 4
			}
			return SlotMatchCherry, 2
		case SlotSymPower:
			return SlotMatchPower, 3
		case SlotSymReplay:
			return SlotMatchReplay, 0
		}
	}
	if (s1 == SlotSym7Red && s2 == SlotSym7Red && s3 == SlotSym7Blue) ||
		(s1 == SlotSym7Blue && s2 == SlotSym7Blue && s3 == SlotSym7Red) {
		return SlotMatchMixed7, 90
	}
	// Cereza en el rodillo izquierdo: paga 2 en centro, 4 en arriba/abajo, IGNORADA en diagonales.
	if s1 == SlotSymCherry && !isDiagonal {
		if isTopOrBottom {
			return SlotMatchTopBotCherry, 4
		}
		return SlotMatchCherry, 2
	}
	return SlotMatchNone, 0
}

// CheckMatches evalúa las 1, 3 o 5 líneas activas según sm.Bet (PBH: CheckMatch en src/slot_machine.c:1992-2075).
func (sm *SlotMachineSession) CheckMatches() (SlotMatchFlag, uint16) {
	var totalMask SlotMatchFlag
	var totalPay uint16

	eval := func(rL, rM, rR int, topBot, diag bool) {
		m, p := EvaluateSlotMatch(sm.GetSymbolAtRest(0, rL), sm.GetSymbolAtRest(1, rM), sm.GetSymbolAtRest(2, rR), topBot, diag)
		totalMask |= m
		totalPay += p
	}

	if sm.Bet >= 1 {
		eval(2, 2, 2, false, false) // MATCH_MIDDLE_ROW
	}
	if sm.Bet >= 2 {
		eval(1, 1, 1, true, false) // MATCH_TOP_ROW
		eval(3, 3, 3, true, false) // MATCH_BOTTOM_ROW
	}
	if sm.Bet >= 3 {
		eval(1, 2, 3, false, true) // MATCH_NWSE_DIAG
		eval(3, 2, 1, false, true) // MATCH_NESW_DIAG
	}
	return totalMask, totalPay
}

func (sm *SlotMachineSession) targetSymbolForBias() (SlotSymbol, bool) {
	switch {
	case (sm.MachineBias & SlotBiasStraight7) != 0, (sm.MachineBias & SlotBiasMixed7) != 0:
		return SlotSym7Red, true
	case (sm.MachineBias & SlotBiasPower) != 0:
		return SlotSymPower, true
	case (sm.MachineBias & SlotBiasAzurill) != 0:
		return SlotSymAzurill, true
	case (sm.MachineBias & SlotBiasLotad) != 0:
		return SlotSymLotad, true
	case (sm.MachineBias & SlotBiasCherry) != 0:
		return SlotSymCherry, true
	case (sm.MachineBias & SlotBiasReplay) != 0:
		return SlotSymReplay, true
	default:
		return 0, false
	}
}

func (sm *SlotMachineSession) resolveBiasedStop(reel, basePos int) int {
	// Durante ReelTime, parada exacta sin deslizamiento extra.
	if sm.ReelTimeSpinsLeft > 0 {
		return basePos % SlotSymbolsPerReel
	}
	target, hasBias := sm.targetSymbolForBias()
	if hasBias && sm.DidNotFailBias {
		for extra := 0; extra <= SlotMaxExtraTurns; extra++ {
			cand := (basePos + extra) % SlotSymbolsPerReel
			sm.ReelPositions[reel] = cand
			symCenter := sm.GetSymbolAtRest(reel, 2)
			if (sm.MachineBias & (SlotBiasStraight7 | SlotBiasMixed7)) != 0 {
				if reel == 0 && (symCenter == SlotSym7Red || symCenter == SlotSym7Blue) {
					sm.BiasSymbol = symCenter
					return cand
				}
				if reel == 1 && symCenter == sm.BiasSymbol {
					return cand
				}
				if reel == 2 {
					want := sm.BiasSymbol
					if (sm.MachineBias & SlotBiasMixed7) != 0 {
						if want == SlotSym7Red {
							want = SlotSym7Blue
						} else {
							want = SlotSym7Red
						}
					}
					if symCenter == want {
						return cand
					}
				}
			} else if symCenter == target {
				return cand
			}
		}
		sm.DidNotFailBias = false
	}

	// Sin sesgo (o sesgo fallido): evitar cereza en rodillo 0 y evitar línea ganadora en rodillo 2.
	if reel == 0 {
		for extra := 0; extra < SlotSymbolsPerReel; extra++ {
			cand := (basePos + extra) % SlotSymbolsPerReel
			sm.ReelPositions[0] = cand
			if sm.GetSymbolAtRest(0, 1) != SlotSymCherry && sm.GetSymbolAtRest(0, 2) != SlotSymCherry && sm.GetSymbolAtRest(0, 3) != SlotSymCherry {
				return cand
			}
		}
	}
	if reel == 2 {
		for extra := 0; extra < SlotSymbolsPerReel; extra++ {
			cand := (basePos + extra) % SlotSymbolsPerReel
			sm.ReelPositions[2] = cand
			if m, _ := sm.CheckMatches(); m == SlotMatchNone {
				return cand
			}
		}
	}
	return basePos % SlotSymbolsPerReel
}

// Spin ejecuta un giro completo con apuesta bet [1..3] y posiciones de parada solicitadas stopPositions[3]
// (PBH: SLOTTASK_START_SPIN -> CHECK_MATCH -> PAYOUT).
func (sm *SlotMachineSession) Spin(
	ws *state.WorldState,
	r *rng.RNG,
	bet uint8,
	stopPositions [SlotNumReels]int,
) (SlotSpinOutcome, bool) {
	if sm == nil || r == nil {
		return SlotSpinOutcome{}, false
	}
	if !sm.PendingReplay {
		if bet < 1 || bet > SlotMaxBet || sm.Coins < uint16(bet) {
			return SlotSpinOutcome{}, false
		}
		sm.Bet = bet
		sm.Coins -= uint16(bet)
	} else {
		sm.PendingReplay = false
	}

	if ws != nil {
		ws.VarSet(constants.VarDailySlots, ws.VarGet(constants.VarDailySlots)+1)
	}

	sm.DrawMachineBias(r)

	// Disparo de ReelTime si BIAS_REELTIME activo.
	if (sm.MachineBias & SlotBiasReelTime) != 0 {
		draw := sm.GetReelTimeDraw(r)
		if draw > 0 {
			sm.PikaPowerBolts = 0
			sm.ReelTimeSpinsLeft = draw
			sm.ReelTimeSpinsUsed = 0
		}
	}

	if sm.ReelTimeSpinsLeft > 0 {
		sm.ReelSpeed = sm.ReelTimeSpeed(r)
	} else {
		sm.ReelSpeed = SlotReelNormalSpeed
	}

	// Resolver parada de los 3 rodillos secuencialmente.
	for reel := 0; reel < SlotNumReels; reel++ {
		basePos := stopPositions[reel] % SlotSymbolsPerReel
		if basePos < 0 {
			basePos += SlotSymbolsPerReel
		}
		sm.ReelPositions[reel] = sm.resolveBiasedStop(reel, basePos)
	}

	matches, payout := sm.CheckMatches()

	// Actualizar ReelTime y persistencia de sesgos.
	if sm.ReelTimeSpinsLeft > 0 {
		sm.ReelTimeSpinsLeft--
		sm.ReelTimeSpinsUsed++
	}
	if (matches & (SlotMatchMixed7 | SlotMatchRed7 | SlotMatchBlue7)) != 0 {
		sm.MachineBias &^= (SlotBiasStraight7 | SlotBiasMixed7)
	}
	sm.MachineBias &^= ^(SlotBiasStraight7 | SlotBiasMixed7)

	if (matches & SlotMatchRed7) != 0 {
		sm.LuckyGame = false
		sm.ReelTimeSpinsLeft = 0
		sm.ReelTimeSpinsUsed = 0
	} else if (matches & SlotMatchBlue7) != 0 {
		sm.LuckyGame = true
		sm.ReelTimeSpinsLeft = 0
		sm.ReelTimeSpinsUsed = 0
	}
	if (matches&(SlotMatchRed7|SlotMatchBlue7)) != 0 && ws != nil {
		ws.IncrementGameStat(constants.GameStatSlotJackpots)
	}
	if (matches&SlotMatchPower) != 0 && sm.PikaPowerBolts < SlotMaxPikaBolts {
		sm.PikaPowerBolts++
	}

	freeReplay := (matches & SlotMatchReplay) != 0
	if freeReplay {
		sm.PendingReplay = true
	}

	if payout > 0 {
		if sm.NetCoinLoss > payout {
			sm.NetCoinLoss -= payout
		} else {
			sm.NetCoinLoss = 0
		}
		next := uint32(sm.Coins) + uint32(payout)
		if next > uint32(constants.MaxCoins) {
			next = uint32(constants.MaxCoins)
		}
		sm.Coins = uint16(next)
	} else if !freeReplay {
		nextLoss := uint32(sm.NetCoinLoss) + uint32(sm.Bet)
		if nextLoss > uint32(constants.MaxCoins) {
			nextLoss = uint32(constants.MaxCoins)
		}
		sm.NetCoinLoss = uint16(nextLoss)
	}

	return SlotSpinOutcome{
		Bet:            sm.Bet,
		ReelPositions:  sm.ReelPositions,
		VisibleGrid:    sm.VisibleGrid(),
		Matches:        matches,
		Payout:         payout,
		FreeReplay:     freeReplay,
		ReelTimeActive: sm.ReelTimeSpinsLeft > 0,
		ReelSpeed:      sm.ReelSpeed,
		CoinsAfter:     sm.Coins,
	}, true
}

// Exit persiste el saldo final en *playerCoins y evalúa TVSHOW_FIND_THAT_GAMER (PBH: ExitSlotMachine).
func (sm *SlotMachineSession) Exit(
	playerCoins *uint16,
	tvState *tv.TVState,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) {
	if sm == nil {
		return
	}
	if playerCoins != nil {
		*playerCoins = sm.Coins
	}
	if tvState != nil {
		tvState.TryPutFindThatGamerOnAir(sm.Coins, playerName, trainerID, gameLanguage)
	}
}
