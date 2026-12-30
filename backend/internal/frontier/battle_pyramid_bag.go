// PBH Ref: include/battle_pyramid_bag.h, src/battle_pyramid_bag.c, src/item.c (AddPyramidBagItem / RemovePyramidBagItem / CheckPyramidBagHas*)
// Lógica de inventario exclusiva de la Mochila de la Pirámide Batalla (10 ranuras independientes por modo
// Lv 50 y Nivel Libre, capacidad máxima 99 por ranura, guardado atómico de objetos equipados del equipo,
// reordenamiento y compactación).
// Nota de portado: se descarta el menú gráfico GBA (ventanas, sprites, ListMenu, scrollbar en src/battle_pyramid_bag.c).
// --- cuidado revisar por ser implementacion de IA
package frontier

import "github.com/F4nk1/pokemno/backend/internal/constants"

// InitPyramidBagItems limpia la Mochila de la Pirámide para lvlMode e inserta
// 1 Hiperpoción y 1 Éter iniciales (PBH: InitPyramidBagItems en src/battle_pyramid.c:2169-2180).
func (m *FrontierManager) InitPyramidBagItems(lvlMode constants.FrontierLevelMode) {
	if m == nil || m.State == nil || lvlMode >= constants.FrontierLvlModeCount {
		return
	}
	for i := 0; i < constants.PyramidBagItemsCount; i++ {
		m.State.PyramidBag.ItemID[lvlMode][i] = constants.ItemNone
		m.State.PyramidBag.Quantity[lvlMode][i] = 0
	}
	prev := m.State.LvlMode
	m.State.LvlMode = lvlMode
	m.AddPyramidBagItem(constants.ItemHyperPotion, 1)
	m.AddPyramidBagItem(constants.ItemEther, 1)
	m.State.LvlMode = prev
}

// CheckPyramidBagHasItem comprueba si la Mochila de la Pirámide contiene al menos count unidades de itemID
// (PBH: CheckPyramidBagHasItem en src/item.c:579-603).
func (m *FrontierManager) CheckPyramidBagHasItem(itemID constants.Item, count uint16) bool {
	if m == nil || m.State == nil || m.State.LvlMode >= constants.FrontierLvlModeCount {
		return false
	}
	lvl := m.State.LvlMode
	items := &m.State.PyramidBag.ItemID[lvl]
	qtys := &m.State.PyramidBag.Quantity[lvl]
	rem := count
	for i := 0; i < constants.PyramidBagItemsCount; i++ {
		if items[i] == itemID {
			if qtys[i] >= rem {
				return true
			}
			rem -= qtys[i]
			if rem == 0 {
				return true
			}
		}
	}
	return false
}

// CheckPyramidBagHasSpace comprueba si hay espacio disponible en la Mochila de la Pirámide para count unidades
// (PBH: CheckPyramidBagHasSpace en src/item.c:605-629).
func (m *FrontierManager) CheckPyramidBagHasSpace(itemID constants.Item, count uint16) bool {
	if m == nil || m.State == nil || m.State.LvlMode >= constants.FrontierLvlModeCount {
		return false
	}
	lvl := m.State.LvlMode
	items := &m.State.PyramidBag.ItemID[lvl]
	qtys := &m.State.PyramidBag.Quantity[lvl]
	rem := count
	for i := 0; i < constants.PyramidBagItemsCount; i++ {
		if items[i] == itemID || items[i] == constants.ItemNone {
			if qtys[i]+rem <= constants.MaxPyramidBagItemCapacity {
				return true
			}
			rem = (qtys[i] + rem) - constants.MaxPyramidBagItemCapacity
			if rem == 0 {
				return true
			}
		}
	}
	return false
}

// AddPyramidBagItem agrega de forma atómica count unidades de itemID a la Mochila de la Pirámide
// (PBH: AddPyramidBagItem en src/item.c:631-707).
func (m *FrontierManager) AddPyramidBagItem(itemID constants.Item, count uint16) bool {
	if m == nil || m.State == nil || m.State.LvlMode >= constants.FrontierLvlModeCount || itemID == constants.ItemNone {
		return false
	}
	lvl := m.State.LvlMode
	newItems := m.State.PyramidBag.ItemID[lvl]
	newQtys := m.State.PyramidBag.Quantity[lvl]
	rem := count

	for i := 0; i < constants.PyramidBagItemsCount && rem > 0; i++ {
		if newItems[i] == itemID && newQtys[i] < constants.MaxPyramidBagItemCapacity {
			newQtys[i] += rem
			if newQtys[i] > constants.MaxPyramidBagItemCapacity {
				rem = newQtys[i] - constants.MaxPyramidBagItemCapacity
				newQtys[i] = constants.MaxPyramidBagItemCapacity
			} else {
				rem = 0
			}
		}
	}

	for i := 0; i < constants.PyramidBagItemsCount && rem > 0; i++ {
		if newItems[i] == constants.ItemNone {
			newItems[i] = itemID
			newQtys[i] = rem
			if newQtys[i] > constants.MaxPyramidBagItemCapacity {
				rem = newQtys[i] - constants.MaxPyramidBagItemCapacity
				newQtys[i] = constants.MaxPyramidBagItemCapacity
			} else {
				rem = 0
			}
		}
	}

	if rem == 0 {
		m.State.PyramidBag.ItemID[lvl] = newItems
		m.State.PyramidBag.Quantity[lvl] = newQtys
		return true
	}
	return false
}

// RemovePyramidBagItem retira de forma atómica count unidades de itemID de la Mochila de la Pirámide
// (PBH: RemovePyramidBagItem en src/item.c:709-778).
func (m *FrontierManager) RemovePyramidBagItem(itemID constants.Item, count uint16) bool {
	if m == nil || m.State == nil || m.State.LvlMode >= constants.FrontierLvlModeCount || itemID == constants.ItemNone {
		return false
	}
	lvl := m.State.LvlMode
	newItems := m.State.PyramidBag.ItemID[lvl]
	newQtys := m.State.PyramidBag.Quantity[lvl]
	rem := count

	for i := 0; i < constants.PyramidBagItemsCount && rem > 0; i++ {
		if newItems[i] == itemID {
			if newQtys[i] >= rem {
				newQtys[i] -= rem
				rem = 0
				if newQtys[i] == 0 {
					newItems[i] = constants.ItemNone
				}
			} else {
				rem -= newQtys[i]
				newQtys[i] = 0
				newItems[i] = constants.ItemNone
			}
		}
	}

	if rem == 0 {
		m.State.PyramidBag.ItemID[lvl] = newItems
		m.State.PyramidBag.Quantity[lvl] = newQtys
		return true
	}
	return false
}

// MovePyramidBagItemSlot reordena una ranura de la Mochila de la Pirámide (PBH: MovePyramidBagItemSlotInList).
func (m *FrontierManager) MovePyramidBagItemSlot(from, to int) {
	if m == nil || m.State == nil || m.State.LvlMode >= constants.FrontierLvlModeCount {
		return
	}
	if from < 0 || from >= constants.PyramidBagItemsCount || to < 0 || to >= constants.PyramidBagItemsCount || from == to {
		return
	}
	lvl := m.State.LvlMode
	items := &m.State.PyramidBag.ItemID[lvl]
	qtys := &m.State.PyramidBag.Quantity[lvl]
	movedItem := items[from]
	movedQty := qtys[from]

	if from < to {
		for i := from; i < to; i++ {
			items[i] = items[i+1]
			qtys[i] = qtys[i+1]
		}
	} else {
		for i := from; i > to; i-- {
			items[i] = items[i-1]
			qtys[i] = qtys[i-1]
		}
	}
	items[to] = movedItem
	qtys[to] = movedQty
}

// CompactPyramidBag compacta las ranuras vacías hacia el final preservando el orden.
func (m *FrontierManager) CompactPyramidBag() {
	if m == nil || m.State == nil || m.State.LvlMode >= constants.FrontierLvlModeCount {
		return
	}
	lvl := m.State.LvlMode
	var compactItems [constants.PyramidBagItemsCount]constants.Item
	var compactQtys [constants.PyramidBagItemsCount]uint16
	w := 0
	for i := 0; i < constants.PyramidBagItemsCount; i++ {
		if m.State.PyramidBag.ItemID[lvl][i] != constants.ItemNone && m.State.PyramidBag.Quantity[lvl][i] > 0 {
			compactItems[w] = m.State.PyramidBag.ItemID[lvl][i]
			compactQtys[w] = m.State.PyramidBag.Quantity[lvl][i]
			w++
		}
	}
	m.State.PyramidBag.ItemID[lvl] = compactItems
	m.State.PyramidBag.Quantity[lvl] = compactQtys
}

// TryStoreHeldItemsInPyramidBag intenta guardar de forma atómica los objetos equipados de los 3 Pokémon
// del jugador en la Mochila de la Pirámide; si se llena, revierte sin cambios y retorna 1
// (PBH: TryStoreHeldItemsInPyramidBag en src/battle_pyramid_bag.c:1413-1448).
func (m *FrontierManager) TryStoreHeldItemsInPyramidBag() uint16 {
	if m == nil || m.State == nil || m.Session == nil || m.Session.Party == nil || m.State.LvlMode >= constants.FrontierLvlModeCount {
		return 1
	}
	lvl := m.State.LvlMode
	backupItems := m.State.PyramidBag.ItemID[lvl]
	backupQtys := m.State.PyramidBag.Quantity[lvl]

	for i := 0; i < constants.FrontierPartySize && i < len(m.Session.Party.Mons); i++ {
		held := m.Session.Party.Mons[i].Box.HeldItem
		if held != constants.ItemNone && !m.AddPyramidBagItem(held, 1) {
			m.State.PyramidBag.ItemID[lvl] = backupItems
			m.State.PyramidBag.Quantity[lvl] = backupQtys
			if ws := m.ws(); ws != nil {
				ws.SpecialVarResult = 1
			}
			return 1
		}
	}

	for i := 0; i < constants.FrontierPartySize && i < len(m.Session.Party.Mons); i++ {
		m.Session.Party.Mons[i].Box.HeldItem = constants.ItemNone
	}
	if ws := m.ws(); ws != nil {
		ws.SpecialVarResult = 0
	}
	return 0
}
