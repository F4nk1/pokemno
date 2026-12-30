// PBH Ref: src/use_pokeblock.c, src/pokeblock_feed.c ([mixto-grafico])
// Lógica de alimentación de Pokécubos a Pokémon del equipo: comprobación de brillo máximo
// (MAX_SHEEN = 255), cálculo exacto de incremento de condiciones con bonificación/penalización
// del 10% redondeada al entero más cercano según afinidad de naturaleza, incremento de brillo
// y reacción (neutral / feliz / con desdén).
// Nota de portado: se descartan los gráficos de gráfica pentagonal, sprites de salto y escenas GBA.
// --- cuidado revisar por ser implementacion de IA
package contest

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// PokeblockFeedReaction clasifica el mensaje de reacción al comer un Pokécubo
// (PBH: src/pokeblock_feed.c:94-96, elegido según gPokeblockGain).
type PokeblockFeedReaction uint8

const (
	PokeblockReactionNeutral      PokeblockFeedReaction = 0 // "... ate the Pokéblock."
	PokeblockReactionHappily      PokeblockFeedReaction = 1 // "... happily ate the Pokéblock!" (gain > 0)
	PokeblockReactionDisdainfully PokeblockFeedReaction = 2 // "... disdainfully ate the Pokéblock." (gain < 0)
)

// PokeblockFeedResult resume el efecto exacto de dar un Pokécubo a un Pokémon.
type PokeblockFeedResult struct {
	Fed          bool
	SheenMaxed   bool
	Gain         int16
	Reaction     PokeblockFeedReaction
	Before       [constants.ContestCategoriesCount]uint8
	After        [constants.ContestCategoriesCount]uint8
	Enhancements [constants.ContestCategoriesCount]int16
	SheenBefore  uint8
	SheenAfter   uint8
}

// Orden de condición -> sabor en PBH (src/use_pokeblock.c: sConditionToFlavor).
var conditionToFlavor = [constants.ContestCategoriesCount]constants.Flavor{
	constants.ContestCategoryCool:   constants.FlavorSpicy,
	constants.ContestCategoryBeauty: constants.FlavorDry,
	constants.ContestCategoryCute:   constants.FlavorSweet,
	constants.ContestCategorySmart:  constants.FlavorBitter,
	constants.ContestCategoryTough:  constants.FlavorSour,
}

// IsMonSheenMaxed indica si el Pokémon ya alcanzó el brillo máximo (255) y no puede comer más Pokécubos
// (PBH: IsSheenMaxed en src/use_pokeblock.c:1062-1071).
func IsMonSheenMaxed(mon *entity.Pokemon) bool {
	if mon == nil {
		return true
	}
	return mon.Box.Sheen == constants.MaxSheen
}

// CalculatePokeblockEffectiveness calcula el delta de cada una de las 5 condiciones
// (PBH: CalculatePokeblockEffectiveness en src/use_pokeblock.c:1027-1060).
func CalculatePokeblockEffectiveness(p *Pokeblock, mon *entity.Pokemon) ([constants.ContestCategoriesCount]int16, int16) {
	var boosts [constants.ContestCategoriesCount]int16
	if p == nil || mon == nil {
		return boosts, 0
	}
	boosts[constants.ContestCategoryCool] = int16(p.Spicy)
	boosts[constants.ContestCategoryBeauty] = int16(p.Dry)
	boosts[constants.ContestCategoryCute] = int16(p.Sweet)
	boosts[constants.ContestCategorySmart] = int16(p.Bitter)
	boosts[constants.ContestCategoryTough] = int16(p.Sour)

	gain := PokeblockGetGain(entity.GetNature(mon), p)
	var direction int8
	switch {
	case gain > 0:
		direction = 1
	case gain < 0:
		direction = -1
	default:
		return boosts, 0
	}

	for i := constants.ContestCategory(0); i < constants.ContestCategoriesCount; i++ {
		amount := boosts[i]
		boost := int8(amount / 10)
		if amount%10 >= 5 {
			boost++
		}
		rel := entity.GetMonFlavorRelation(mon, conditionToFlavor[i])
		if rel == direction {
			boosts[i] += int16(boost) * int16(rel)
		}
	}
	return boosts, gain
}

// FeedPokeblockToMon aplica el Pokécubo a mon actualizando Cool/Beauty/Cute/Smart/Tough y Sheen
// (PBH: AddPokeblockToConditions + CalculateConditionEnhancements en src/use_pokeblock.c:983-1025).
func FeedPokeblockToMon(p *Pokeblock, mon *entity.Pokemon) PokeblockFeedResult {
	var res PokeblockFeedResult
	if p == nil || mon == nil || mon.Box.IsEgg {
		return res
	}
	res.Before = getMonConditions(mon)
	res.After = res.Before
	res.SheenBefore = mon.Box.Sheen
	res.SheenAfter = mon.Box.Sheen

	if IsMonSheenMaxed(mon) {
		res.SheenMaxed = true
		return res
	}

	boosts, gain := CalculatePokeblockEffectiveness(p, mon)
	res.Gain = gain
	switch {
	case gain > 0:
		res.Reaction = PokeblockReactionHappily
	case gain < 0:
		res.Reaction = PokeblockReactionDisdainfully
	default:
		res.Reaction = PokeblockReactionNeutral
	}

	for i := constants.ContestCategory(0); i < constants.ContestCategoriesCount; i++ {
		val := int16(res.Before[i]) + boosts[i]
		if val < 0 {
			val = 0
		}
		if val > constants.MaxCondition {
			val = constants.MaxCondition
		}
		res.After[i] = uint8(val)
		res.Enhancements[i] = int16(res.After[i]) - int16(res.Before[i])
	}
	setMonConditions(mon, res.After)

	newSheen := int16(mon.Box.Sheen) + int16(p.Feel)
	if newSheen > constants.MaxSheen {
		newSheen = constants.MaxSheen
	}
	mon.Box.Sheen = uint8(newSheen)
	res.SheenAfter = mon.Box.Sheen
	res.Fed = true
	return res
}

// FeedPokeblockFromCase alimenta al Pokémon partyIndex del jugador con el Pokécubo en caseSlot y lo consume.
func (m *ContestManager) FeedPokeblockFromCase(caseSlot uint8, partyIndex uint8) PokeblockFeedResult {
	var empty PokeblockFeedResult
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil {
		return empty
	}
	if int(caseSlot) >= constants.PokeblocksCount || int(partyIndex) >= constants.PartySize {
		return empty
	}
	p := m.State.Pokeblocks[caseSlot]
	if p.Color == PokeblockColorNone {
		return empty
	}
	mon := &m.Session.Party.Mons[partyIndex]
	if !mon.Box.HasSpecies || mon.Box.IsEgg {
		return empty
	}
	res := FeedPokeblockToMon(&p, mon)
	if res.Fed {
		m.State.LastPokeblockMonID = partyIndex
		m.State.LastPokeblockGain = res.Gain
		m.TryClearPokeblock(caseSlot)
	}
	return res
}

func getMonConditions(mon *entity.Pokemon) [constants.ContestCategoriesCount]uint8 {
	return [constants.ContestCategoriesCount]uint8{
		constants.ContestCategoryCool:   mon.Box.Cool,
		constants.ContestCategoryBeauty: mon.Box.Beauty,
		constants.ContestCategoryCute:   mon.Box.Cute,
		constants.ContestCategorySmart:  mon.Box.Smart,
		constants.ContestCategoryTough:  mon.Box.Tough,
	}
}

func setMonConditions(mon *entity.Pokemon, c [constants.ContestCategoriesCount]uint8) {
	mon.Box.Cool = c[constants.ContestCategoryCool]
	mon.Box.Beauty = c[constants.ContestCategoryBeauty]
	mon.Box.Cute = c[constants.ContestCategoryCute]
	mon.Box.Smart = c[constants.ContestCategorySmart]
	mon.Box.Tough = c[constants.ContestCategoryTough]
}
