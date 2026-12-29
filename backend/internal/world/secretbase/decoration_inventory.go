// PBH Ref: src/decoration_inventory.c, include/decoration_inventory.h
package secretbase

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

// Capacidades exactas por categoría de decoración en SaveBlock1 (PBH: include/global.h:1125-1132).
const (
	DecorCapacityDesks     = 10
	DecorCapacityChairs    = 10
	DecorCapacityPlants    = 10
	DecorCapacityOrnaments = 30
	DecorCapacityMats      = 30
	DecorCapacityPosters   = 10
	DecorCapacityDolls     = 40
	DecorCapacityCushions  = 10
)

// DecorationInventory almacena los 8 bolsillos de decoraciones del jugador sin globales
// (PBH: gDecorationInventories / SaveBlock1 decoration*).
type DecorationInventory struct {
	Desks     [DecorCapacityDesks]constants.DecorationID
	Chairs    [DecorCapacityChairs]constants.DecorationID
	Plants    [DecorCapacityPlants]constants.DecorationID
	Ornaments [DecorCapacityOrnaments]constants.DecorationID
	Mats      [DecorCapacityMats]constants.DecorationID
	Posters   [DecorCapacityPosters]constants.DecorationID
	Dolls     [DecorCapacityDolls]constants.DecorationID
	Cushions  [DecorCapacityCushions]constants.DecorationID
}

// NewDecorationInventory devuelve un inventario vacío de decoraciones.
func NewDecorationInventory() *DecorationInventory {
	return &DecorationInventory{}
}

// CategorySlice devuelve el slice subyacente de la categoría indicada.
func (inv *DecorationInventory) CategorySlice(cat model.DecorationCategory) []constants.DecorationID {
	if inv == nil {
		return nil
	}
	switch cat {
	case model.DecorCatDesk:
		return inv.Desks[:]
	case model.DecorCatChair:
		return inv.Chairs[:]
	case model.DecorCatPlant:
		return inv.Plants[:]
	case model.DecorCatOrnament:
		return inv.Ornaments[:]
	case model.DecorCatMat:
		return inv.Mats[:]
	case model.DecorCatPoster:
		return inv.Posters[:]
	case model.DecorCatDoll:
		return inv.Dolls[:]
	case model.DecorCatCushion:
		return inv.Cushions[:]
	default:
		return nil
	}
}

// ClearCategory limpia todos los slots de una categoría (PBH: ClearDecorationInventory).
func (inv *DecorationInventory) ClearCategory(cat model.DecorationCategory) {
	slots := inv.CategorySlice(cat)
	for i := range slots {
		slots[i] = constants.DecorNone
	}
}

// ClearAll limpia todas las categorías de decoraciones (PBH: ClearDecorationInventories).
func (inv *DecorationInventory) ClearAll() {
	for cat := model.DecorCatDesk; cat < model.DecorCatCount; cat++ {
		inv.ClearCategory(cat)
	}
}

// GetFirstEmptySlot devuelve el índice del primer espacio libre o -1 (PBH: GetFirstEmptyDecorSlot).
func (inv *DecorationInventory) GetFirstEmptySlot(cat model.DecorationCategory) int {
	slots := inv.CategorySlice(cat)
	for i, id := range slots {
		if id == constants.DecorNone {
			return i
		}
	}
	return -1
}

// LookupDecorationCategory obtiene la categoría de decor desde el catálogo o por rangos oficiales de PBH.
func LookupDecorationCategory(snap *catalog.CatalogSnapshot, decor constants.DecorationID) (model.DecorationCategory, bool) {
	if decor == constants.DecorNone || decor > constants.NumDecorations {
		return 0, false
	}
	if snap != nil {
		if info, ok := snap.Decorations[decor]; ok {
			return info.Category, true
		}
	}
	switch {
	case decor >= constants.DecorSmallDesk && decor <= constants.DecorHardDesk:
		return model.DecorCatDesk, true
	case decor >= constants.DecorSmallChair && decor <= constants.DecorHardChair:
		return model.DecorCatChair, true
	case decor >= constants.DecorRedPlant && decor <= constants.DecorGorgeousPlant:
		return model.DecorCatPlant, true
	case decor >= constants.DecorRedBrick && decor <= constants.DecorCuteTV:
		return model.DecorCatOrnament, true
	case decor >= constants.DecorGlitterMat && decor <= constants.DecorSpikesMat:
		return model.DecorCatMat, true
	case decor >= constants.DecorBallPoster && decor <= constants.DecorKissPoster:
		return model.DecorCatPoster, true
	case decor >= constants.DecorPikaCushion && decor <= constants.DecorWaterCushion:
		return model.DecorCatCushion, true
	default:
		return model.DecorCatDoll, true
	}
}

// CheckHasDecoration indica si el jugador posee al menos una copia de decor (PBH: CheckHasDecoration).
func (inv *DecorationInventory) CheckHasDecoration(snap *catalog.CatalogSnapshot, decor constants.DecorationID) bool {
	cat, ok := LookupDecorationCategory(snap, decor)
	if !ok {
		return false
	}
	for _, id := range inv.CategorySlice(cat) {
		if id == decor {
			return true
		}
	}
	return false
}

// DecorationCheckSpace verifica si hay espacio para guardar decor (PBH: DecorationCheckSpace).
func (inv *DecorationInventory) DecorationCheckSpace(snap *catalog.CatalogSnapshot, decor constants.DecorationID) bool {
	cat, ok := LookupDecorationCategory(snap, decor)
	if !ok {
		return false
	}
	return inv.GetFirstEmptySlot(cat) != -1
}

// DecorationAdd añade una copia de decor al primer espacio vacío de su categoría (PBH: DecorationAdd).
func (inv *DecorationInventory) DecorationAdd(snap *catalog.CatalogSnapshot, decor constants.DecorationID) bool {
	cat, ok := LookupDecorationCategory(snap, decor)
	if !ok {
		return false
	}
	idx := inv.GetFirstEmptySlot(cat)
	if idx == -1 {
		return false
	}
	inv.CategorySlice(cat)[idx] = decor
	return true
}

// DecorationRemove elimina una copia de decor y compacta/ordena la categoría (PBH: DecorationRemove).
func (inv *DecorationInventory) DecorationRemove(snap *catalog.CatalogSnapshot, decor constants.DecorationID) bool {
	cat, ok := LookupDecorationCategory(snap, decor)
	if !ok {
		return false
	}
	slots := inv.CategorySlice(cat)
	for i, id := range slots {
		if id == decor {
			slots[i] = constants.DecorNone
			inv.CondenseCategory(cat)
			return true
		}
	}
	return false
}

// CondenseCategory compacta y ordena ascendentemente los IDs no nulos de una categoría (PBH: CondenseDecorationsInCategory).
func (inv *DecorationInventory) CondenseCategory(cat model.DecorationCategory) {
	slots := inv.CategorySlice(cat)
	for i := 0; i < len(slots); i++ {
		for j := i + 1; j < len(slots); j++ {
			if slots[j] != constants.DecorNone && (slots[i] == constants.DecorNone || slots[i] > slots[j]) {
				slots[i], slots[j] = slots[j], slots[i]
			}
		}
	}
}

// GetNumOwnedInCategory devuelve la cantidad de decoraciones poseídas en cat (PBH: GetNumOwnedDecorationsInCategory).
func (inv *DecorationInventory) GetNumOwnedInCategory(cat model.DecorationCategory) uint8 {
	var count uint8
	for _, id := range inv.CategorySlice(cat) {
		if id != constants.DecorNone {
			count++
		}
	}
	return count
}

// GetNumOwned devuelve el total de decoraciones en el inventario (PBH: GetNumOwnedDecorations).
func (inv *DecorationInventory) GetNumOwned() uint16 {
	var count uint16
	for cat := model.DecorCatDesk; cat < model.DecorCatCount; cat++ {
		count += uint16(inv.GetNumOwnedInCategory(cat))
	}
	return count
}
