// PBH Ref: include/item_menu.h, src/item_menu.c
// Nota de portado ([mixto-grafico]): los menús visuales de mochila, cursores, ventanas de cantidad,
// sprites de iconos y líneas de intercambio de GBA pertenecen al cliente y se descartan; aquí se portan
// la ordenación autoritativa de bolsillos (MergeSort), descarte, depósito al PC y registro de objetos clave.
package bag

import (
	"sort"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/text"
)

// ItemMenuLocation identifica el contexto desde el que se abre la mochila (PBH: ITEMMENULOCATION_* en include/item_menu.h:7-22).
type ItemMenuLocation uint8

const (
	ItemMenuLocationField ItemMenuLocation = iota
	ItemMenuLocationBattle
	ItemMenuLocationParty
	ItemMenuLocationShop
	ItemMenuLocationBerryTree
	ItemMenuLocationBerryBlenderCrush
	ItemMenuLocationItemPC
	ItemMenuLocationFavorLady
	ItemMenuLocationQuizLady
	ItemMenuLocationApprentice
	ItemMenuLocationWally
	ItemMenuLocationPCBox
	ItemMenuLocationBerryTreeMulch
	ItemMenuLocationLast
)

// BagSortOption identifica el criterio de ordenación de un bolsillo de mochila (PBH: enum BagSortOptions en include/item_menu.h:41-47).
type BagSortOption uint8

const (
	SortAlphabetically BagSortOption = iota
	SortByType
	SortByAmount // mayor a menor
	SortByIndex
)

func compareItemsAlphabetically(pocketID constants.Pocket, a, b ItemSlot, snap *catalog.CatalogSnapshot) int32 {
	if a.ItemID == constants.ItemNone {
		return 1
	}
	if b.ItemID == constants.ItemNone {
		return -1
	}
	var name1, name2 string
	if pocketID == constants.PocketTMHM && snap != nil {
		name1 = snap.GetMoveName(constants.GetTMHMMoveId(constants.GetItemTMHMIndex(a.ItemID)))
		name2 = snap.GetMoveName(constants.GetTMHMMoveId(constants.GetItemTMHMIndex(b.ItemID)))
	} else {
		name1 = GetItemName(snap, a.ItemID)
		name2 = GetItemName(snap, b.ItemID)
	}
	return text.StringCompare(name1, name2)
}

func compareItemsByMost(pocketID constants.Pocket, a, b ItemSlot, snap *catalog.CatalogSnapshot) int32 {
	if a.ItemID == constants.ItemNone {
		return 1
	}
	if b.ItemID == constants.ItemNone {
		return -1
	}
	if a.Quantity < b.Quantity {
		return 1
	}
	if a.Quantity > b.Quantity {
		return -1
	}
	return compareItemsAlphabetically(pocketID, a, b, snap)
}

func compareItemsByType(pocketID constants.Pocket, a, b ItemSlot, snap *catalog.CatalogSnapshot) int32 {
	if a.ItemID == constants.ItemNone {
		return 1
	}
	if b.ItemID == constants.ItemNone {
		return -1
	}
	t1 := getItemInfo(snap, a.ItemID).SortType
	t2 := getItemInfo(snap, b.ItemID).SortType
	if t1 != model.ItemTypeUncategorized && t2 == model.ItemTypeUncategorized {
		return -1
	}
	if t2 != model.ItemTypeUncategorized && t1 == model.ItemTypeUncategorized {
		return 1
	}
	if t1 < t2 {
		return -1
	}
	if t1 > t2 {
		return 1
	}
	return compareItemsAlphabetically(pocketID, a, b, snap)
}

func compareItemsByIndex(pocketID constants.Pocket, a, b ItemSlot) int32 {
	if a.ItemID == constants.ItemNone {
		return 1
	}
	if b.ItemID == constants.ItemNone {
		return -1
	}
	var idx1, idx2 uint16
	switch pocketID {
	case constants.PocketTMHM:
		idx1 = uint16(constants.GetItemTMHMIndex(a.ItemID))
		idx2 = uint16(constants.GetItemTMHMIndex(b.ItemID))
	case constants.PocketBerries:
		idx1 = uint16(a.ItemID)
		idx2 = uint16(b.ItemID)
	default:
		return 0
	}
	if idx1 < idx2 {
		return -1
	}
	if idx1 > idx2 {
		return 1
	}
	return 0
}

// SortItemsInPocket ordena de forma estable las pilas ocupadas al inicio del bolsillo según option
// replicando exactamente el bottom-up MergeSort y comparadores de SortItemsInBag en src/item_menu.c:2869-3023.
func SortItemsInPocket(p *BagPocket, option BagSortOption, snap *catalog.CatalogSnapshot) {
	if p == nil || len(p.Slots) <= 1 {
		return
	}
	used := 0
	for used < int(p.Capacity) && used < len(p.Slots) {
		if p.Slots[used].ItemID == constants.ItemNone {
			break
		}
		used++
	}
	if used <= 1 {
		return
	}

	sort.SliceStable(p.Slots[:used], func(i, j int) bool {
		a, b := p.Slots[i], p.Slots[j]
		switch option {
		case SortAlphabetically:
			return compareItemsAlphabetically(p.ID, a, b, snap) < 0
		case SortByAmount:
			return compareItemsByMost(p.ID, a, b, snap) < 0
		case SortByIndex:
			return compareItemsByIndex(p.ID, a, b) < 0
		default:
			return compareItemsByType(p.ID, a, b, snap) < 0
		}
	})
}

// SortBagPocket ordena el bolsillo pocketID de b según option (PBH: SortItemsInBag).
func (b *Bag) SortPocket(pocketID constants.Pocket, option BagSortOption, snap *catalog.CatalogSnapshot) {
	if p, ok := b.Pocket(pocketID); ok {
		SortItemsInPocket(&p, option, snap)
	}
}

// TossItem descarta quantity unidades de itemID de la mochila, bloqueando objetos con Importance != 0
// (PBH: ItemMenu_Toss / ConfirmToss en src/item_menu.c).
func (b *Bag) TossItem(itemID constants.Item, quantity uint16, ctx BagContext) bool {
	if b == nil || quantity == 0 || GetItemImportance(ctx.Snap, itemID) != 0 {
		return false
	}
	return b.RemoveItem(itemID, quantity, ctx)
}

// DepositItemToPC transfiere quantity unidades de itemID desde la mochila al PC de objetos de forma atómica
// (PBH: ItemMenu_Deposit / Task_DepositItem en src/item_menu.c).
func (b *Bag) DepositItemToPC(itemID constants.Item, quantity uint16, ctx BagContext) bool {
	if b == nil || quantity == 0 || !b.CheckHasItem(itemID, quantity, ctx) {
		return false
	}
	if !b.AddPCItem(itemID, quantity) {
		return false
	}
	if !b.RemoveItem(itemID, quantity, ctx) {
		return false
	}
	return true
}

// RegisterKeyItem registra o desregistra un objeto clave en RegisteredItem (PBH: ItemMenu_Register).
func (b *Bag) RegisterKeyItem(itemID constants.Item, snap *catalog.CatalogSnapshot) bool {
	if b == nil {
		return false
	}
	if itemID == constants.ItemNone || b.RegisteredItem == itemID {
		b.RegisteredItem = constants.ItemNone
		return true
	}
	if GetItemPocket(snap, itemID) != constants.PocketKeyItems {
		return false
	}
	b.RegisteredItem = itemID
	return true
}
