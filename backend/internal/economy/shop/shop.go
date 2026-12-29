// PBH Ref: include/shop.h, src/shop.c, src/item_menu.c (SellItem / ConfirmSell)
// Nota de portado ([mixto-grafico]): la interfaz de la Tienda Pokémon (ventanas, scroll,
// previsualización de mapa, iconos y fades GBA) pertenece al cliente y se descarta; aquí se porta
// la lógica autoritativa de compra, venta, descuento de Pokénoticias de Ciudad Portual,
// bonificación de Honor Balls (Gen <=7 vs Gen 8+), historial Smart Shopper y compra de decoraciones.
package shop

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
)

// MartType identifica el tipo de tienda (PBH: MART_TYPE_* en src/shop.c:69-73).
type MartType uint8

const (
	MartTypeNormal MartType = iota
	MartTypeDecor
	MartTypeDecor2
)

// PurchaseHistory registra hasta SmartShopperNumItems (3) compras distintas en una sesión de tienda
// para el programa de TV Smart Shopper (PBH: gMartPurchaseHistory[3] en src/shop.c:107, 1265-1291).
type PurchaseHistory struct {
	Entries [constants.SmartShopperNumItems]bag.ItemSlot
	Count   uint8
}

// Clear reinicia el historial de compras de la sesión de tienda (PBH: ClearItemPurchases).
func (h *PurchaseHistory) Clear() {
	if h == nil {
		return
	}
	*h = PurchaseHistory{}
}

// Record añade o acumula (saturando en 255) una compra en el historial de Smart Shopper (PBH: RecordItemPurchase).
func (h *PurchaseHistory) Record(itemID constants.Item, quantity uint16) {
	if h == nil || itemID == constants.ItemNone || quantity == 0 {
		return
	}
	for i := range h.Entries {
		if h.Entries[i].ItemID == itemID && h.Entries[i].Quantity != 0 {
			sum := uint32(h.Entries[i].Quantity) + uint32(quantity)
			if sum > 255 {
				h.Entries[i].Quantity = 255
			} else {
				h.Entries[i].Quantity = uint16(sum)
			}
			return
		}
	}
	if int(h.Count) < len(h.Entries) {
		qty := quantity
		if qty > 255 {
			qty = 255
		}
		h.Entries[h.Count] = bag.ItemSlot{ItemID: itemID, Quantity: qty}
		h.Count++
	}
}

// ShopContext aporta el contexto de mochila, catálogo, eventos de ofertas y callbacks de decoraciones/estadísticas.
type ShopContext struct {
	BagCtx                bag.BagContext
	IsSlateportSaleActive bool // PBH: IsPokeNewsActive(POKENEWS_SLATEPORT) -> precio >> 1
	AddDecoration         func(constants.DecorationID) bool
	OnShoppedStat         func() // PBH: IncrementGameStat(GAME_STAT_SHOPPED)
}

// GetItemUnitPrice calcula el precio unitario de compra aplicando el descuento 50% de Ciudad Portual si está activo
// (PBH: GetItemPrice(itemId) >> IsPokeNewsActive(POKENEWS_SLATEPORT) en src/shop.c:1006).
func GetItemUnitPrice(itemID constants.Item, ctx ShopContext) uint32 {
	price := bag.GetItemPrice(ctx.BagCtx.Snap, itemID)
	if ctx.IsSlateportSaleActive {
		price >>= 1
	}
	return price
}

// MaxAffordableQuantity calcula la cantidad máxima comprable con balance acotada a MaxBagItemCapacity
// (PBH: Task_BuyHowManyDialogueInit en src/shop.c:1074-1082).
func MaxAffordableQuantity(balance, unitPrice uint32) uint16 {
	if unitPrice == 0 {
		return constants.MaxBagItemCapacity
	}
	maxQty := balance / unitPrice
	if maxQty > constants.MaxBagItemCapacity {
		return constants.MaxBagItemCapacity
	}
	return uint16(maxQty)
}

// BuyError clasifica los motivos de rechazo autoritativo al comprar en tienda.
type BuyError uint8

const (
	BuyOK BuyError = iota
	BuyErrInvalid
	BuyErrSoldOut
	BuyErrNotEnoughMoney
	BuyErrNoRoom
)

// BuyItemResult resume el resultado autoritativo de comprar objetos en una Tienda Pokémon.
type BuyItemResult struct {
	Err               BuyError
	TotalCost         uint32
	QuantityBought    uint16
	PremierBallsAdded uint16
}

// BuyItem ejecuta de forma atómica una compra en una Tienda Pokémon (PBH: Task_BuyMenu + BuyMenuTryMakePurchase +
// BuyMenuSubtractMoney + Task_ReturnToItemListAfterItemPurchase en src/shop.c:1005-1208).
func BuyItem(
	b *bag.Bag,
	balance *uint32,
	history *PurchaseHistory,
	itemID constants.Item,
	quantity uint16,
	ctx ShopContext,
) BuyItemResult {
	if b == nil || balance == nil || itemID == constants.ItemNone || quantity == 0 {
		return BuyItemResult{Err: BuyErrInvalid}
	}

	isImportant := bag.GetItemImportance(ctx.BagCtx.Snap, itemID) != 0
	if isImportant {
		if b.CheckHasItem(itemID, 1, ctx.BagCtx) || b.CheckPCHasItem(itemID, 1) {
			return BuyItemResult{Err: BuyErrSoldOut}
		}
		quantity = 1
	}

	unitPrice := GetItemUnitPrice(itemID, ctx)
	totalCost := unitPrice * uint32(quantity)
	if !IsEnoughMoney(*balance, totalCost) {
		return BuyItemResult{Err: BuyErrNotEnoughMoney, TotalCost: totalCost}
	}

	if !b.AddItem(itemID, quantity, ctx.BagCtx) {
		return BuyItemResult{Err: BuyErrNoRoom, TotalCost: totalCost}
	}

	b.GetSetItemObtained(itemID, bag.FlagSetItemObtained)
	history.Record(itemID, quantity)
	RemoveMoney(balance, totalCost)
	if ctx.OnShoppedStat != nil {
		ctx.OnShoppedStat()
	}

	// Bonificación de Honor Balls (PBH: src/shop.c:1182-1208)
	premierBalls := quantity / 10
	if premierBalls >= 1 {
		cfg := ctx.BagCtx.ItemCfg
		eligible := (cfg.PremierBallBonus <= constants.Gen7 && itemID == constants.ItemPokeBall) ||
			(cfg.PremierBallBonus >= constants.Gen8 && bag.GetItemPocket(ctx.BagCtx.Snap, itemID) == constants.PocketPokeBalls)
		if eligible {
			freeSpace := b.GetFreeSpaceForItem(constants.ItemPremierBall, ctx.BagCtx.Snap)
			if freeSpace < uint32(premierBalls) {
				premierBalls = uint16(freeSpace)
			}
			if premierBalls > 0 {
				b.AddItem(constants.ItemPremierBall, premierBalls, ctx.BagCtx)
			}
		} else {
			premierBalls = 0
		}
	} else {
		premierBalls = 0
	}

	return BuyItemResult{
		Err:               BuyOK,
		TotalCost:         totalCost,
		QuantityBought:    quantity,
		PremierBallsAdded: premierBalls,
	}
}

// BuyDecoration ejecuta la compra de una decoración de Base Secreta (PBH: MART_TYPE_DECOR / MART_TYPE_DECOR2 en src/shop.c).
func BuyDecoration(balance *uint32, decorID constants.DecorationID, ctx ShopContext) (BuyError, uint32) {
	if balance == nil || ctx.BagCtx.Snap == nil || ctx.AddDecoration == nil {
		return BuyErrInvalid, 0
	}
	decor, ok := ctx.BagCtx.Snap.Decorations[decorID]
	if !ok {
		return BuyErrInvalid, 0
	}
	price := uint32(decor.Price)
	if !IsEnoughMoney(*balance, price) {
		return BuyErrNotEnoughMoney, price
	}
	if !ctx.AddDecoration(decorID) {
		return BuyErrNoRoom, price
	}
	RemoveMoney(balance, price)
	if ctx.OnShoppedStat != nil {
		ctx.OnShoppedStat()
	}
	return BuyOK, price
}

// MaxSellableQuantity devuelve la cantidad máxima vendible de un objeto sin exceder MaxMoney
// (PBH: ItemMenu_Sell en src/item_menu.c:2197-2201).
func MaxSellableQuantity(itemID constants.Item, ownedQty uint16, snap *catalog.CatalogSnapshot, itemCfg config.ItemConfig) uint16 {
	sellPrice := bag.GetItemSellPrice(snap, itemID, itemCfg)
	if sellPrice == 0 {
		return 0
	}
	maxQty := MaxMoney / sellPrice
	if uint32(ownedQty) > maxQty {
		return uint16(maxQty)
	}
	return ownedQty
}

// SellItem vende quantity unidades de itemID desde la mochila y abona el importe a *balance
// (PBH: SellItem en src/item_menu.c:2175-2295).
func SellItem(b *bag.Bag, balance *uint32, itemID constants.Item, quantity uint16, ctx bag.BagContext) (bool, uint32) {
	if b == nil || balance == nil || itemID == constants.ItemNone || quantity == 0 {
		return false, 0
	}
	if bag.GetItemImportance(ctx.Snap, itemID) != 0 {
		return false, 0
	}
	sellPrice := bag.GetItemSellPrice(ctx.Snap, itemID, ctx.ItemCfg)
	if sellPrice == 0 {
		return false, 0
	}
	if !b.RemoveItem(itemID, quantity, ctx) {
		return false, 0
	}
	earned := sellPrice * uint32(quantity)
	AddMoney(balance, earned)
	return true, earned
}
