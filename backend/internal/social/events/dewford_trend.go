// PBH Ref: include/dewford_trend.h, src/dewford_trend.c, include/global.h:716-724
package events

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/social/lobby"
	"github.com/F4nk1/pokemno/backend/internal/social/tv"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Modos de ordenación de tendencias de Pueblo Azuliza (PBH: SORT_MODE_* en src/dewford_trend.c:58-62).
const (
	SortModeNormal   uint8 = 0
	SortModeMaxFirst uint8 = 1
	SortModeFull     uint8 = 2
)

// DewfordTrend representa una frase de moda de Pueblo Azuliza (PBH: struct DewfordTrend en include/global.h:716-724).
type DewfordTrend struct {
	Trendiness        uint8 // 7 bits: 0..127
	MaxTrendiness     uint8 // 7 bits: 30..127 cuando es inicializada
	GainingTrendiness bool  // 1 bit: true = subiendo, false = bajando
	Rand              uint16
	Words             [2]constants.ECWord
}

// DewfordTrendState encapsula las 5 tendencias guardadas del jugador (SaveBlock1.dewfordTrends[5]).
type DewfordTrendState struct {
	Trends [constants.SavedTrendsCount]DewfordTrend
}

// TopSeed devuelve dewfordTrends[0].Rand (semilla usada por Feebas, Tragaperras y Match Call).
func (dt *DewfordTrendState) TopSeed() uint16 {
	if dt == nil {
		return 0
	}
	return dt.Trends[0].Rand
}

// SeedTrendRng asigna MaxTrendiness [30..127] (sesgada hacia abajo con hasta 2 re-tiradas),
// Trendiness [30..MaxTrendiness] y Rand (u16) (PBH: SeedTrendRng en src/dewford_trend.c:372-386).
func SeedTrendRng(trend *DewfordTrend, r *rng.RNG) {
	if trend == nil || r == nil {
		return
	}
	randVal := r.Random() % 98
	if randVal > 50 {
		randVal = r.Random() % 98
		if randVal > 80 {
			randVal = r.Random() % 98
		}
	}
	trend.MaxTrendiness = uint8(randVal + 30)
	trend.Trendiness = uint8((r.Random() % (randVal + 1)) + 30)
	trend.Rand = r.Random()
}

// InitDewfordTrend genera las 5 tendencias iniciales y las ordena con SortModeNormal
// (PBH: InitDewfordTrend en src/dewford_trend.c:71-89).
func (dt *DewfordTrendState) InitDewfordTrend(snap *catalog.CatalogSnapshot, r *rng.RNG) {
	if dt == nil || r == nil {
		return
	}
	for i := 0; i < constants.SavedTrendsCount; i++ {
		dt.Trends[i].Words[0] = lobby.GetRandomEasyChatWordFromGroup(snap, r, constants.ECGroupConditions)
		if (r.Random() & 1) != 0 {
			dt.Trends[i].Words[1] = lobby.GetRandomEasyChatWordFromGroup(snap, r, constants.ECGroupLifestyle)
		} else {
			dt.Trends[i].Words[1] = lobby.GetRandomEasyChatWordFromGroup(snap, r, constants.ECGroupHobbies)
		}
		dt.Trends[i].GainingTrendiness = (r.Random() & 1) != 0
		SeedTrendRng(&dt.Trends[i], r)
	}
	SortTrends(dt.Trends[:], SortModeNormal, r)
}

// UpdateDewfordTrendPerDay oscila cada tendencia en 5 pasos por día transcurrido y reordena
// (PBH: UpdateDewfordTrendPerDay en src/dewford_trend.c:91-147).
func (dt *DewfordTrendState) UpdateDewfordTrendPerDay(days uint16, r *rng.RNG) {
	if dt == nil || days == 0 {
		return
	}
	clockRand := uint32(days) * 5
	for i := 0; i < constants.SavedTrendsCount; i++ {
		trend := &dt.Trends[i]
		if trend.MaxTrendiness == 0 {
			continue
		}
		rem := clockRand

		// Fase descendente.
		if !trend.GainingTrendiness {
			if uint16(trend.Trendiness) >= uint16(rem) {
				trend.Trendiness -= uint8(rem)
				if trend.Trendiness == 0 {
					trend.GainingTrendiness = true
				}
				continue
			}
			rem -= uint32(trend.Trendiness)
			trend.Trendiness = 0
			trend.GainingTrendiness = true
		}

		// Fase ascendente y rebotes entre 0 y MaxTrendiness.
		trendiness := uint32(trend.Trendiness) + rem
		if uint16(trendiness) > uint16(trend.MaxTrendiness) {
			maxT := uint32(trend.MaxTrendiness)
			newTrendiness := trendiness % maxT
			quotient := trendiness / maxT
			// En C: trend->gainingTrendiness = (quotient ^ 1) en bitfield de 1 bit -> par=true, impar=false.
			trend.GainingTrendiness = ((quotient ^ 1) & 1) != 0
			if trend.GainingTrendiness {
				trend.Trendiness = uint8(newTrendiness)
			} else {
				trend.Trendiness = uint8(maxT - newTrendiness)
			}
		} else {
			trend.Trendiness = uint8(trendiness)
			if trend.Trendiness == trend.MaxTrendiness {
				trend.GainingTrendiness = false
			}
		}
	}
	SortTrends(dt.Trends[:], SortModeNormal, r)
}

// IsPhraseInSavedTrends comprueba si el par exacto de 2 palabras ya existe en las 5 tendencias.
func (dt *DewfordTrendState) IsPhraseInSavedTrends(phrase [2]constants.ECWord) bool {
	if dt == nil {
		return false
	}
	for i := 0; i < constants.SavedTrendsCount; i++ {
		if dt.Trends[i].Words == phrase {
			return true
		}
	}
	return false
}

// TrySetTrendyPhrase intenta introducir una nueva frase de moda del jugador;
// devuelve true si quedó en el primer puesto (Trends[0]) y dispara TrendWatcher en TV si cae al último puesto
// (PBH: TrySetTrendyPhrase en src/dewford_trend.c:153-206).
func (dt *DewfordTrendState) TrySetTrendyPhrase(
	ws *state.WorldState,
	tvState *tv.TVState,
	r *rng.RNG,
	phrase [2]constants.ECWord,
	playerGender constants.TrainerGender,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) bool {
	if dt == nil || dt.IsPhraseInSavedTrends(phrase) {
		return false
	}

	// Atajo de primera vez (sin haber mezclado récords aún): sustituye palabras de Trends[0] in-place.
	if ws != nil && !ws.FlagGet(constants.FlagSysChangedDewfordTrend) {
		ws.FlagSet(constants.FlagSysChangedDewfordTrend)
		if !ws.FlagGet(constants.FlagSysMixRecord) {
			dt.Trends[0].Words = phrase
			return true
		}
	}

	var trend DewfordTrend
	trend.Words = phrase
	trend.GainingTrendiness = true
	SeedTrendRng(&trend, r)

	for i := 0; i < constants.SavedTrendsCount; i++ {
		if CompareTrends(&trend, &dt.Trends[i], SortModeNormal, r) {
			for j := constants.SavedTrendsCount - 1; j > i; j-- {
				dt.Trends[j] = dt.Trends[j-1]
			}
			dt.Trends[i] = trend
			if i == constants.SavedTrendsCount-1 && tvState != nil {
				tvState.TryPutTrendWatcherOnAir(phrase, playerGender, playerName, trainerID, gameLanguage)
			}
			return i == 0
		}
	}

	dt.Trends[constants.SavedTrendsCount-1] = trend
	if tvState != nil {
		tvState.TryPutTrendWatcherOnAir(phrase, playerGender, playerName, trainerID, gameLanguage)
	}
	return false
}

// CompareTrends devuelve true si a es más popular que b según mode (PBH: CompareTrends en src/dewford_trend.c:328-370).
func CompareTrends(a, b *DewfordTrend, mode uint8, r *rng.RNG) bool {
	switch mode {
	case SortModeNormal:
		if a.Trendiness > b.Trendiness {
			return true
		}
		if a.Trendiness < b.Trendiness {
			return false
		}
		if a.MaxTrendiness > b.MaxTrendiness {
			return true
		}
		if a.MaxTrendiness < b.MaxTrendiness {
			return false
		}
		if r != nil {
			return (r.Random() & 1) != 0
		}
		return false

	case SortModeMaxFirst:
		if a.MaxTrendiness > b.MaxTrendiness {
			return true
		}
		if a.MaxTrendiness < b.MaxTrendiness {
			return false
		}
		if a.Trendiness > b.Trendiness {
			return true
		}
		if a.Trendiness < b.Trendiness {
			return false
		}
		if r != nil {
			return (r.Random() & 1) != 0
		}
		return false

	case SortModeFull:
		if a.Trendiness > b.Trendiness {
			return true
		}
		if a.Trendiness < b.Trendiness {
			return false
		}
		if a.MaxTrendiness > b.MaxTrendiness {
			return true
		}
		if a.MaxTrendiness < b.MaxTrendiness {
			return false
		}
		if a.Rand > b.Rand {
			return true
		}
		if a.Rand < b.Rand {
			return false
		}
		if a.Words[0] > b.Words[0] {
			return true
		}
		if a.Words[0] < b.Words[0] {
			return false
		}
		if a.Words[1] > b.Words[1] {
			return true
		}
		if a.Words[1] < b.Words[1] {
			return false
		}
		return true
	}
	return false
}

// SortTrends ordena trends in-place con el mismo exchange sort O(n^2) de PBH (PBH: SortTrends en src/dewford_trend.c:209-225).
func SortTrends(trends []DewfordTrend, mode uint8, r *rng.RNG) {
	n := len(trends)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if CompareTrends(&trends[j], &trends[i], mode, r) {
				trends[j], trends[i] = trends[i], trends[j]
			}
		}
	}
}

// ReceiveDewfordTrendData fusiona y deduplica las tendencias de 2..4 jugadores en Record Mixing
// manteniendo el mayor Trendiness por frase y ordenando determinísticamente con SortModeFull
// (PBH: ReceiveDewfordTrendData en src/dewford_trend.c:230-288).
func ReceiveDewfordTrendData(allPlayers [][constants.SavedTrendsCount]DewfordTrend) [constants.SavedTrendsCount]DewfordTrend {
	buf := make([]DewfordTrend, 0, len(allPlayers)*constants.SavedTrendsCount)
	for _, pTrends := range allPlayers {
		for i := 0; i < constants.SavedTrendsCount; i++ {
			src := pTrends[i]
			found := -1
			for k := range buf {
				if buf[k].Words == src.Words {
					found = k
					break
				}
			}
			if found < 0 {
				buf = append(buf, src)
			} else if buf[found].Trendiness < src.Trendiness {
				buf[found] = src
			}
		}
	}
	SortTrends(buf, SortModeFull, nil)
	var out [constants.SavedTrendsCount]DewfordTrend
	for i := 0; i < constants.SavedTrendsCount && i < len(buf); i++ {
		out[i] = buf[i]
	}
	return out
}

// BufferTrendyPhraseString formatea la frase de moda del índice idx (PBH: BufferTrendyPhraseString en src/dewford_trend.c:290-294).
func (dt *DewfordTrendState) BufferTrendyPhraseString(snap *catalog.CatalogSnapshot, idx uint16) string {
	if dt == nil || int(idx) >= constants.SavedTrendsCount {
		return ""
	}
	return lobby.ConvertEasyChatWordsToString(snap, dt.Trends[idx].Words[:], 2, 1)
}

// IsTrendyPhraseBoring devuelve true si Trends[0] está a <= 1 de Trends[1], Trends[0] baja y Trends[1] sube
// (PBH: IsTrendyPhraseBoring en src/dewford_trend.c:298-315).
func (dt *DewfordTrendState) IsTrendyPhraseBoring() bool {
	if dt == nil {
		return false
	}
	diff := int(dt.Trends[0].Trendiness) - int(dt.Trends[1].Trendiness)
	return diff <= 1 && !dt.Trends[0].GainingTrendiness && dt.Trends[1].GainingTrendiness
}

// GetDewfordHallPaintingNameIndex devuelve (words[0] + words[1]) & 7 (PBH: GetDewfordHallPaintingNameIndex en src/dewford_trend.c:320-323).
func (dt *DewfordTrendState) GetDewfordHallPaintingNameIndex() uint16 {
	if dt == nil {
		return 0
	}
	return (uint16(dt.Trends[0].Words[0]) + uint16(dt.Trends[0].Words[1])) & 7
}
