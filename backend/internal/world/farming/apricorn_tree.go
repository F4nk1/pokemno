// PBH Ref: src/apricorn_tree.c, include/apricorn_tree.h, src/data/apricorns.h
package farming

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
)

// ApricornTreeDef define el rendimiento y tipo de bonguri/baya de un árbol (PBH: struct ApricornTree).
type ApricornTreeDef struct {
	Minimum      uint8
	Maximum      uint8
	ApricornType constants.ApricornType
}

// ApricornFarmState almacena las definiciones de árboles de bonguri y el bitset diario de recolección
// (PBH: gApricornTrees + gSaveBlock3Ptr->apricornTrees).
type ApricornFarmState struct {
	Defs       []ApricornTreeDef
	PickedBits []uint8
}

// NewApricornFarmState inicializa el estado de árboles de bonguri con las definiciones dadas.
func NewApricornFarmState(defs []ApricornTreeDef) *ApricornFarmState {
	copied := make([]ApricornTreeDef, len(defs))
	copy(copied, defs)
	numBytes := (len(copied) + 7) / 8
	if numBytes == 0 && len(copied) > 0 {
		numBytes = 1
	}
	return &ApricornFarmState{
		Defs:       copied,
		PickedBits: make([]uint8, numBytes),
	}
}

// DailyResetApricornTrees limpia el bitset diario permitiendo recolectar nuevamente (PBH: DailyResetApricornTrees).
func (a *ApricornFarmState) DailyResetApricornTrees() {
	for i := range a.PickedBits {
		a.PickedBits[i] = 0
	}
}

// GetApricornTypeByApricornTreeID devuelve el ApricornType asociado al árbol id (PBH: GetApricornTypeByApricornTreeId).
func (a *ApricornFarmState) GetApricornTypeByApricornTreeID(id uint32) constants.ApricornType {
	if int(id) >= len(a.Defs) {
		return 0
	}
	return a.Defs[id].ApricornType
}

// IsApricornTreePicked devuelve true si el árbol id ya fue recolectado hoy o está fuera de rango (PBH: IsApricornTreePicked).
func (a *ApricornFarmState) IsApricornTreePicked(id uint32) bool {
	if int(id) >= len(a.Defs) {
		return true
	}
	byteIdx := int(id / 8)
	if byteIdx >= len(a.PickedBits) {
		return true
	}
	return (a.PickedBits[byteIdx] & (1 << (id % 8))) != 0
}

// SetApricornTreePicked marca el árbol id como recolectado hoy (PBH: SetApricornTreePicked).
func (a *ApricornFarmState) SetApricornTreePicked(id uint32) {
	if int(id) >= len(a.Defs) {
		return
	}
	byteIdx := int(id / 8)
	if byteIdx >= len(a.PickedBits) {
		return
	}
	a.PickedBits[byteIdx] |= 1 << (id % 8)
}

// GetApricornCountByApricornTreeID calcula la cantidad recolectable en [minimum, maximum) (PBH: GetApricornCountByApricornTreeId).
func (a *ApricornFarmState) GetApricornCountByApricornTreeID(id uint32, r *rng.RNG) uint8 {
	if a.IsApricornTreePicked(id) || int(id) >= len(a.Defs) {
		return 0
	}
	def := a.Defs[id]
	if def.Maximum > def.Minimum {
		if r == nil {
			return def.Minimum
		}
		return def.Minimum + uint8(r.Random()%uint16(def.Maximum-def.Minimum))
	}
	return def.Minimum
}

// PickApricornTree recolecta del árbol id y añade el bonguri a la mochila si hay espacio (PBH: ObjectEventInteractionPickApricornTree).
func (a *ApricornFarmState) PickApricornTree(id uint32, count uint8, playerBag *bag.Bag, bagCtx bag.BagContext) (constants.Item, bool) {
	if int(id) >= len(a.Defs) || count == 0 || playerBag == nil || a.IsApricornTreePicked(id) {
		return constants.ItemNone, false
	}
	item := constants.Item(a.GetApricornTypeByApricornTreeID(id))
	if !playerBag.CheckHasSpace(item, uint16(count), bagCtx) {
		return item, false
	}
	if !playerBag.AddItem(item, uint16(count), bagCtx) {
		return item, false
	}
	a.SetApricornTreePicked(id)
	return item, true
}
