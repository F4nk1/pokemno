// PBH Ref: src/pokenav_conditions.c, src/pokenav_conditions_search_results.c ([mixto-grafico])
// Consultas puras de servidor de Condiciones del PokéNav sobre el equipo y las cajas PC:
// lectura de las 5 condiciones, brillo, número de destellos, marca de condición máxima,
// búsqueda ordenada por categoría y asignación exacta de rankings con empates.
// Nota de portado: se descartan los BGs, gráficas pentagonales, sprites y LoopedTasks GBA.
// --- cuidado revisar por ser implementacion de IA
package contest

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
)

// ConditionGraphEntry resume los datos de condición que el cliente renderiza en el PokéNav.
type ConditionGraphEntry struct {
	BoxID         uint8 // storage.TotalBoxesCount indica equipo activo (PBH: TOTAL_BOXES_COUNT)
	SlotID        uint8
	Species       constants.SpeciesID
	Nickname      string
	Conditions    [constants.ContestCategoriesCount]uint8
	Sheen         uint8
	NumSparkles   uint8
	MaxedCategory bool
	Markings      uint8
}

// ConditionSearchResultItem representa una entrada del listado de búsqueda por condición con ranking.
type ConditionSearchResultItem struct {
	BoxID          uint8 // storage.TotalBoxesCount = equipo
	SlotID         uint8
	Species        constants.SpeciesID
	Nickname       string
	ConditionValue uint8
	Rank           uint16 // 1-indexed; empates comparten rango (PBH: ConvertConditionsToListRanks)
}

// CalcConditionSparkles calcula el número de destellos de brillo (0..10) mostrados en la ficha
// (PBH: CalcConditionSparkles / sheen / 26 en menu_specialized.c).
func CalcConditionSparkles(sheen uint8) uint8 {
	if sheen == 0 {
		return 0
	}
	if sheen == constants.MaxSheen {
		return 10
	}
	return (sheen / 29) + 1
}

// BuildPartyConditionGraph devuelve la lista de condiciones de los Pokémon no huevo del equipo
// (PBH: InitPartyConditionListParameters en src/pokenav_conditions.c).
func (m *ContestManager) BuildPartyConditionGraph() []ConditionGraphEntry {
	if m == nil || m.Session == nil || m.Session.Party == nil {
		return nil
	}
	out := make([]ConditionGraphEntry, 0, constants.PartySize)
	for i := 0; i < constants.PartySize; i++ {
		mon := &m.Session.Party.Mons[i]
		if !mon.Box.HasSpecies || mon.Box.IsEgg {
			continue
		}
		out = append(out, boxMonToConditionEntry(storage.TotalBoxesCount, uint8(i), &mon.Box))
	}
	return out
}

// SearchConditionsByCategory recorre el equipo y las 14 cajas del PC ordenando descendentemente
// por category y asignando rankings compartidos en empates
// (PBH: BuildPartyMonSearchResults + BuildBoxMonSearchResults + ConvertConditionsToListRanks
// en src/pokenav_conditions_search_results.c:272-384).
func (m *ContestManager) SearchConditionsByCategory(category constants.ContestCategory) []ConditionSearchResultItem {
	if m == nil || category >= constants.ContestCategoriesCount {
		return nil
	}
	var items []ConditionSearchResultItem

	insertSorted := func(it ConditionSearchResultItem) {
		left, right := 0, len(items)
		mid := left + (right-left)/2
		for right != mid {
			if it.ConditionValue > items[mid].ConditionValue {
				right = mid
			} else {
				left = mid + 1
			}
			mid = left + (right-left)/2
		}
		items = append(items, ConditionSearchResultItem{})
		copy(items[mid+1:], items[mid:])
		items[mid] = it
	}

	if m.Session != nil && m.Session.Party != nil {
		for i := 0; i < constants.PartySize; i++ {
			mon := &m.Session.Party.Mons[i]
			if !mon.Box.HasSpecies {
				break
			}
			if mon.Box.IsEgg {
				continue
			}
			insertSorted(ConditionSearchResultItem{
				BoxID:          storage.TotalBoxesCount,
				SlotID:         uint8(i),
				Species:        mon.Box.Species,
				Nickname:       mon.Box.Nickname,
				ConditionValue: getBoxMonCondition(&mon.Box, category),
			})
		}
	}

	if m.PCStorage != nil {
		for boxID := 0; boxID < storage.TotalBoxesCount; boxID++ {
			for slotID := 0; slotID < storage.InBoxCount; slotID++ {
				bm := &m.PCStorage.Boxes[boxID][slotID]
				if !bm.HasSpecies || bm.IsEgg {
					continue
				}
				insertSorted(ConditionSearchResultItem{
					BoxID:          uint8(boxID),
					SlotID:         uint8(slotID),
					Species:        bm.Species,
					Nickname:       bm.Nickname,
					ConditionValue: getBoxMonCondition(bm, category),
				})
			}
		}
	}

	// ConvertConditionsToListRanks: empates comparten el mismo rango 1-indexed.
	if len(items) > 0 {
		items[0].Rank = 1
		prevCond := items[0].ConditionValue
		for i := 1; i < len(items); i++ {
			if items[i].ConditionValue == prevCond {
				items[i].Rank = items[i-1].Rank
			} else {
				prevCond = items[i].ConditionValue
				items[i].Rank = uint16(i + 1)
			}
		}
	}
	return items
}

// UpdateConditionMonMarkings actualiza las marcas de un Pokémon del equipo o caja desde el modo búsqueda
// (PBH: OpenMarkingsMenu en src/pokenav_conditions.c:121-147).
func (m *ContestManager) UpdateConditionMonMarkings(boxID, slotID, markings uint8) bool {
	if m == nil {
		return false
	}
	if boxID == storage.TotalBoxesCount {
		if m.Session == nil || m.Session.Party == nil || int(slotID) >= constants.PartySize {
			return false
		}
		m.Session.Party.Mons[slotID].Box.Markings = markings
		return true
	}
	if m.PCStorage == nil || int(boxID) >= storage.TotalBoxesCount || int(slotID) >= storage.InBoxCount {
		return false
	}
	m.PCStorage.Boxes[boxID][slotID].Markings = markings
	return true
}

func boxMonToConditionEntry(boxID, slotID uint8, bm *entity.BoxPokemon) ConditionGraphEntry {
	conds := [constants.ContestCategoriesCount]uint8{
		constants.ContestCategoryCool:   bm.Cool,
		constants.ContestCategoryBeauty: bm.Beauty,
		constants.ContestCategoryCute:   bm.Cute,
		constants.ContestCategorySmart:  bm.Smart,
		constants.ContestCategoryTough:  bm.Tough,
	}
	maxed := false
	for _, v := range conds {
		if v == constants.MaxCondition {
			maxed = true
			break
		}
	}
	return ConditionGraphEntry{
		BoxID:         boxID,
		SlotID:        slotID,
		Species:       bm.Species,
		Nickname:      bm.Nickname,
		Conditions:    conds,
		Sheen:         bm.Sheen,
		NumSparkles:   CalcConditionSparkles(bm.Sheen),
		MaxedCategory: maxed,
		Markings:      bm.Markings,
	}
}

func getBoxMonCondition(bm *entity.BoxPokemon, cat constants.ContestCategory) uint8 {
	switch cat {
	case constants.ContestCategoryCool:
		return bm.Cool
	case constants.ContestCategoryBeauty:
		return bm.Beauty
	case constants.ContestCategoryCute:
		return bm.Cute
	case constants.ContestCategorySmart:
		return bm.Smart
	case constants.ContestCategoryTough:
		return bm.Tough
	default:
		return 0
	}
}
