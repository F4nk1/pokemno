// PBH Ref: include/lottery_corner.h, src/lottery_corner.c, include/random.h:7 (ISO_RANDOMIZE2)
package events

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// sLotteryPrizes[4]: premios de la Lotería Pokémon por cantidad de dígitos coincidentes (2..5)
// (PBH: sLotteryPrizes en src/lottery_corner.c:14-20).
var lotteryPrizes = [4]constants.Item{
	constants.ItemPPUp,       // 2 dígitos (VAR_0x8004 == 1)
	constants.ItemExpShare,   // 3 dígitos (VAR_0x8004 == 2)
	constants.ItemMaxRevive,  // 4 dígitos (VAR_0x8004 == 3)
	constants.ItemMasterBall, // 5 dígitos (VAR_0x8004 == 4)
}

// ISORandomize2 implementa exactamente la macro LCG ISO_RANDOMIZE2(val) de PBH (include/random.h:7).
func ISORandomize2(val uint32) uint32 {
	return 1103515245*val + 12345
}

// SetLotteryNumber divide el número de 32 bits en VAR_POKELOT_RND1 (16 bits bajos) y VAR_POKELOT_RND2 (16 bits altos)
// (PBH: SetLotteryNumber en src/lottery_corner.c:142-149).
func SetLotteryNumber(ws *state.WorldState, lotteryNum uint32) {
	if ws == nil {
		return
	}
	ws.VarSet(constants.VarPokelotRnd1, uint16(lotteryNum&0xFFFF))
	ws.VarSet(constants.VarPokelotRnd2, uint16(lotteryNum>>16))
}

// GetLotteryNumber reconstruye el número de lotería de 32 bits desde VAR_POKELOT_RND2 << 16 | VAR_POKELOT_RND1
// (PBH: GetLotteryNumber en src/lottery_corner.c:151-157).
func GetLotteryNumber(ws *state.WorldState) uint32 {
	if ws == nil {
		return 0
	}
	lo := uint32(ws.VarGet(constants.VarPokelotRnd1))
	hi := uint32(ws.VarGet(constants.VarPokelotRnd2))
	return (hi << 16) | lo
}

// ResetLotteryCorner inicializa un número de lotería aleatorio de 32 bits y limpia VAR_POKELOT_PRIZE_ITEM
// (PBH: ResetLotteryCorner en src/lottery_corner.c:24-28).
func ResetLotteryCorner(ws *state.WorldState, r *rng.RNG) {
	if ws == nil || r == nil {
		return
	}
	SetLotteryNumber(ws, r.Random32())
	ws.VarSet(constants.VarPokelotPrizeItem, 0)
}

// SetRandomLotteryNumber genera un nuevo número diario aplicando ISO_RANDOMIZE2 exactamente days veces
// (PBH: SetRandomLotteryNumber en src/lottery_corner.c:30-38).
func SetRandomLotteryNumber(ws *state.WorldState, r *rng.RNG, days uint16) {
	if ws == nil || r == nil {
		return
	}
	v := uint32(r.Random())
	for i := days; i > 0; i-- {
		v = ISORandomize2(v)
	}
	SetLotteryNumber(ws, v)
}

// RetrieveLotteryNumber devuelve los 16 bits bajos del número ganador actual y los escribe en SpecialVarResult
// (PBH: RetrieveLotteryNumber en src/lottery_corner.c:40-44).
func RetrieveLotteryNumber(ws *state.WorldState) uint16 {
	num := uint16(GetLotteryNumber(ws))
	if ws != nil {
		ws.SpecialVarResult = num
	}
	return num
}

// GetMatchingDigits cuenta dígitos decimales coincidentes desde el menos significativo (% 10, / 10, máx 5)
// (PBH: GetMatchingDigits en src/lottery_corner.c:118-139).
func GetMatchingDigits(winNumber, otID uint16) uint16 {
	var matching uint16
	for i := 0; i < 5; i++ {
		if (winNumber % 10) != (otID % 10) {
			break
		}
		winNumber /= 10
		otID /= 10
		matching++
	}
	return matching
}

// LotteryResult resume la resolución de PickLotteryCornerTicket.
type LotteryResult struct {
	PrizePlace uint16         // 0 = sin premio, 1..4 = 2..5 dígitos coincidentes (VAR_0x8004)
	PrizeItem  constants.Item // objeto premio (VAR_0x8005)
	InPC       bool           // false = equipo (VAR_0x8006 = 0), true = PC (VAR_0x8006 = 1)
	Box        int
	Slot       int
	Nickname   string // gStringVar1
}

// PickLotteryCornerTicket escanea equipo y las 14 cajas PC buscando coincidencias contra winNumber
// preservando la semántica exacta de PBH (src/lottery_corner.c:46-116), incluida la ruptura en
// SPECIES_NONE en equipo y la sustitución en empates (numMatchingDigits > var8004 donde var8004 = best - 1).
func PickLotteryCornerTicket(ws *state.WorldState, party *storage.Party, pc *storage.PokemonStorage, winNumber uint16) LotteryResult {
	var prizePlace uint16
	box := 0
	slot := 0
	inPartySentinel := storage.TotalBoxesCount

	// Fase 1: Equipo (se detiene al primer hueco vacío SPECIES_NONE, salta Huevos).
	if party != nil {
		for i := 0; i < constants.PartySize; i++ {
			mon := &party.Mons[i]
			if mon.Box.Species == constants.SpeciesNone {
				break
			}
			if mon.Box.IsEgg {
				continue
			}
			matching := GetMatchingDigits(winNumber, uint16(mon.Box.OTID))
			if matching > prizePlace && matching > 1 {
				prizePlace = matching - 1
				box = inPartySentinel
				slot = i
			}
		}
	}

	// Fase 2: 14 Cajas PC × 30 ranuras (no se detiene en huecos vacíos, salta Huevos).
	if pc != nil {
		for b := 0; b < storage.TotalBoxesCount; b++ {
			for s := 0; s < storage.InBoxCount; s++ {
				bm := &pc.Boxes[b][s]
				if bm.Species == constants.SpeciesNone || bm.IsEgg {
					continue
				}
				matching := GetMatchingDigits(winNumber, uint16(bm.OTID))
				if matching > prizePlace && matching > 1 {
					prizePlace = matching - 1
					box = b
					slot = s
				}
			}
		}
	}

	res := LotteryResult{
		PrizePlace: prizePlace,
		Box:        box,
		Slot:       slot,
	}
	if ws != nil {
		ws.SpecialVar0x8004 = prizePlace
	}
	if prizePlace != 0 {
		res.PrizeItem = lotteryPrizes[prizePlace-1]
		if box == inPartySentinel {
			res.InPC = false
			if party != nil && slot < constants.PartySize {
				res.Nickname = party.Mons[slot].Box.Nickname
			}
		} else {
			res.InPC = true
			if pc != nil && box < storage.TotalBoxesCount && slot < storage.InBoxCount {
				res.Nickname = pc.Boxes[box][slot].Nickname
			}
		}
		if ws != nil {
			ws.SpecialVar0x8005 = uint16(res.PrizeItem)
			if res.InPC {
				ws.SpecialVar0x8006 = 1
			} else {
				ws.SpecialVar0x8006 = 0
			}
		}
	}
	return res
}
