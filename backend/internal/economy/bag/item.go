// PBH Ref: include/item.h, src/item.c, include/overworld.h (ItemObtainFlags), src/overworld.c (GetSetItemObtained)
// Nota de portado: los lookups estáticos de TM/HM ya viven en constants/tms_hms.go (P01) y los metadatos
// ItemInfo/ItemSortType en gamedata/model/items.go (P04); aquí se porta toda la lógica autoritativa de
// inventario de Mochila, PC de objetos, Mochila de la Pirámide y consultas sobre ItemInfo sin cifrado GBA.
package bag

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
)

// ItemSlot representa una pila de objetos en la Mochila o en el PC (PBH: struct ItemSlot).
type ItemSlot struct {
	ItemID   constants.Item
	Quantity uint16
}

// BagPocket encapsula una vista mutable sobre los slots de un bolsillo (PBH: struct BagPocket).
type BagPocket struct {
	ID       constants.Pocket
	Capacity uint16
	Slots    []ItemSlot
}

// PyramidBag almacena el inventario temporal de la Pirámide Batalla para un modo de nivel
// (PBH: gSaveBlock2Ptr->frontier.pyramidBag).
type PyramidBag struct {
	Items      [constants.PyramidBagItemsCount]constants.Item
	Quantities [constants.PyramidBagItemsCount]uint16
}

// ItemObtainFlag selecciona consultar o activar la marca de objeto ya obtenido
// (PBH: enum ItemObtainFlags en include/overworld.h:195-199).
type ItemObtainFlag uint8

const (
	FlagGetItemObtained ItemObtainFlag = iota
	FlagSetItemObtained
)

// NumItemObtainedFlagBytes es el tamaño en bytes del bitset de objetos obtenidos.
const NumItemObtainedFlagBytes = (int(constants.ItemsCount) + 7) / 8

// Bag almacena todos los bolsillos de la mochila del jugador, los objetos del PC,
// el objeto clave registrado y el bitset de objetos obtenidos (PBH: SaveBlock1.bag + pcItems + registeredItem).
type Bag struct {
	Items          [constants.BagItemsCount]ItemSlot
	KeyItems       [constants.BagKeyItemsCount]ItemSlot
	PokeBalls      [constants.BagPokeBallsCount]ItemSlot
	TMsHMs         [constants.BagTMHMCount]ItemSlot
	Berries        [constants.BagBerriesCount]ItemSlot
	PCItems        [constants.PCItemsCount]ItemSlot
	RegisteredItem constants.Item
	ObtainedFlags  [NumItemObtainedFlagBytes]uint8
}

// BagContext aporta el catálogo, configuración y estado contextual (Pirámide, Base Secreta, Enigma Berry)
// sin globales mutables de GBA.
type BagContext struct {
	Snap              *catalog.CatalogSnapshot
	ItemCfg           config.ItemConfig
	InBattlePyramid   bool
	StoringInPyramid  bool // PBH: FlagGet(FLAG_STORING_ITEMS_IN_PYRAMID_BAG)
	PyramidBag        *PyramidBag
	PyramidCursorPos  uint16 // PBH: gPyramidBagMenuState.cursorPosition + scrollPosition
	InSecretBase      bool
	VarGet            func(constants.VarID) uint16
	VarSet            func(constants.VarID, uint16)
	EnigmaBerryEffect []uint8
}

func (c BagContext) usingPyramidBag() bool {
	return (c.InBattlePyramid || c.StoringInPyramid) && c.PyramidBag != nil
}

// --- Getters de ItemInfo sobre CatalogSnapshot (PBH: src/item.c:760-952) ---

// SanitizeItemID valida que itemID esté dentro de [0..ItemsCount-1], devolviendo ItemNone si es inválido (PBH: SanitizeItemId).
func SanitizeItemID(itemID constants.Item) constants.Item {
	if itemID >= constants.ItemsCount {
		return constants.ItemNone
	}
	return itemID
}

func getItemInfo(snap *catalog.CatalogSnapshot, itemID constants.Item) model.ItemInfo {
	if snap == nil {
		return model.ItemInfo{}
	}
	return snap.Items[SanitizeItemID(itemID)]
}

// GetItemName devuelve el nombre del objeto o "?????" si está vacío (PBH: GetItemName).
func GetItemName(snap *catalog.CatalogSnapshot, itemID constants.Item) string {
	if name := getItemInfo(snap, itemID).Name; name != "" {
		return name
	}
	return "?????"
}

// CopyItemNameHandlePlural devuelve el nombre en singular si quantity == 1, PluralName si existe,
// o Name + "s" en caso contrario (PBH: CopyItemNameHandlePlural en src/item.c:171-186).
func CopyItemNameHandlePlural(snap *catalog.CatalogSnapshot, itemID constants.Item, quantity uint32) string {
	if quantity == 1 {
		return GetItemName(snap, itemID)
	}
	if plural := getItemInfo(snap, itemID).PluralName; plural != "" {
		return plural
	}
	return GetItemName(snap, itemID) + "s"
}

// GetItemPrice devuelve el precio de compra del objeto (PBH: GetItemPrice).
func GetItemPrice(snap *catalog.CatalogSnapshot, itemID constants.Item) uint32 {
	return getItemInfo(snap, itemID).Price
}

// GetItemSellPrice devuelve el precio de venta del objeto según I_SELL_VALUE_FRACTION (PBH: GetItemSellPrice).
func GetItemSellPrice(snap *catalog.CatalogSnapshot, itemID constants.Item, itemCfg config.ItemConfig) uint32 {
	factor := uint32(constants.ItemSellFactor(uint8(itemCfg.SellValueFraction)))
	if factor == 0 {
		return 0
	}
	return GetItemPrice(snap, itemID) / factor
}

// GetItemHoldEffect devuelve el efecto equipado del objeto (PBH: GetItemHoldEffect).
func GetItemHoldEffect(snap *catalog.CatalogSnapshot, itemID constants.Item) constants.HoldEffect {
	return getItemInfo(snap, itemID).HoldEffect
}

// GetItemHoldEffectParam devuelve el parámetro numérico del efecto equipado (PBH: GetItemHoldEffectParam).
func GetItemHoldEffectParam(snap *catalog.CatalogSnapshot, itemID constants.Item) uint8 {
	return getItemInfo(snap, itemID).HoldEffectParam
}

// GetItemDescription devuelve la descripción del objeto (PBH: GetItemDescription).
func GetItemDescription(snap *catalog.CatalogSnapshot, itemID constants.Item) string {
	return getItemInfo(snap, itemID).Description
}

// GetItemImportance devuelve el nivel de importancia del objeto (0 = descartable/vendible; PBH: GetItemImportance).
func GetItemImportance(snap *catalog.CatalogSnapshot, itemID constants.Item) uint8 {
	return getItemInfo(snap, itemID).Importance
}

// GetItemConsumability indica si el objeto se consume al usarlo (PBH: GetItemConsumability).
func GetItemConsumability(snap *catalog.CatalogSnapshot, itemID constants.Item) bool {
	return !getItemInfo(snap, itemID).NotConsumed
}

// GetItemPocket devuelve el bolsillo de mochila al que pertenece el objeto (PBH: GetItemPocket).
func GetItemPocket(snap *catalog.CatalogSnapshot, itemID constants.Item) constants.Pocket {
	if snap == nil {
		return constants.PocketsCount
	}
	info, ok := snap.Items[SanitizeItemID(itemID)]
	if !ok {
		return constants.PocketsCount
	}
	return info.Pocket
}

// GetItemType devuelve el tipo de uso del objeto (PBH: GetItemType).
func GetItemType(snap *catalog.CatalogSnapshot, itemID constants.Item) constants.ItemType {
	return getItemInfo(snap, itemID).Type
}

// GetItemFieldFunc devuelve el identificador simbólico del manejador de campo del objeto (PBH: GetItemFieldFunc).
func GetItemFieldFunc(snap *catalog.CatalogSnapshot, itemID constants.Item) string {
	return getItemInfo(snap, itemID).FieldUseFunc
}

// GetItemSecondaryID devuelve el identificador secundario del objeto (PBH: GetItemSecondaryId).
func GetItemSecondaryID(snap *catalog.CatalogSnapshot, itemID constants.Item) uint16 {
	return getItemInfo(snap, itemID).SecondaryID
}

// GetItemFlingPower devuelve la potencia de Lanzamiento (Fling) del objeto (PBH: GetItemFlingPower).
func GetItemFlingPower(snap *catalog.CatalogSnapshot, itemID constants.Item) uint8 {
	return getItemInfo(snap, itemID).FlingPower
}

// GetItemBattleUsage devuelve el EffectItem de combate, incluyendo la rama especial de Baya Enigma E-Reader
// (PBH: GetItemBattleUsage en src/item.c:860-895).
func GetItemBattleUsage(snap *catalog.CatalogSnapshot, itemID constants.Item, enigmaEffect []uint8) constants.EffectItem {
	item := SanitizeItemID(itemID)
	if item == constants.ItemEnigmaBerryEReader {
		switch storage.GetItemEffectType(enigmaEffect) {
		case constants.ItemEffectXItem:
			return constants.EffectItemIncreaseStat
		case constants.ItemEffectHealHP:
			return constants.EffectItemRestoreHP
		case constants.ItemEffectCurePoison,
			constants.ItemEffectCureSleep,
			constants.ItemEffectCureBurn,
			constants.ItemEffectCureFreezeFrostbite,
			constants.ItemEffectCureParalysis,
			constants.ItemEffectCureAllStatus,
			constants.ItemEffectCureConfusion,
			constants.ItemEffectCureInfatuation:
			return constants.EffectItemCureStatus
		case constants.ItemEffectHealPP:
			return constants.EffectItemRestorePP
		default:
			return 0
		}
	}
	return constants.EffectItem(getItemInfo(snap, item).BattleUsage)
}

// GetItemStatus1Mask devuelve la máscara de estados no volátiles curados por itemEffect (PBH: GetItemStatus1Mask).
func GetItemStatus1Mask(itemEffect []uint8) constants.Status1 {
	if len(itemEffect) < 4 {
		return constants.Status1None
	}
	switch constants.ItemEffectField3(itemEffect[3]) {
	case constants.Item3Paralysis:
		return constants.Status1Paralysis
	case constants.Item3Freeze:
		return constants.Status1IcyAny
	case constants.Item3Burn:
		return constants.Status1Burn
	case constants.Item3Poison:
		return constants.Status1PsnAny | constants.Status1ToxicCounter
	case constants.Item3Sleep:
		return constants.Status1Sleep
	case constants.Item3StatusAll:
		return constants.Status1Any | constants.Status1ToxicCounter
	default:
		return constants.Status1None
	}
}

// ItemHasVolatileFlag indica si itemEffect cura el estado volátil indicado (confusión o enamoramiento; PBH: ItemHasVolatileFlag).
func ItemHasVolatileFlag(itemEffect []uint8, vol constants.Volatile) bool {
	if len(itemEffect) < 4 {
		return false
	}
	f0 := constants.ItemEffectField0(itemEffect[0])
	f3 := constants.ItemEffectField3(itemEffect[3])
	switch vol {
	case constants.VolatileConfusion:
		return (f3&constants.Item3StatusAll) != 0 || (f3&constants.Item3Confusion) != 0
	case constants.VolatileInfatuation:
		return (f3&constants.Item3StatusAll) != 0 || (f0&constants.Item0Infatuation) != 0
	default:
		return false
	}
}

// IsHoldEffectChoice indica si holdEffect corresponde a Cinta/Pañuelo/Gafas Elección (PBH: IsHoldEffectChoice).
func IsHoldEffectChoice(holdEffect constants.HoldEffect) bool {
	return holdEffect == constants.HoldEffectChoiceBand ||
		holdEffect == constants.HoldEffectChoiceScarf ||
		holdEffect == constants.HoldEffectChoiceSpecs
}

// --- Acceso a bolsillos y PC ---

// Pocket devuelve la vista BagPocket del bolsillo indicado.
func (b *Bag) Pocket(id constants.Pocket) (BagPocket, bool) {
	if b == nil {
		return BagPocket{}, false
	}
	switch id {
	case constants.PocketItems:
		return BagPocket{ID: id, Capacity: constants.BagItemsCount, Slots: b.Items[:]}, true
	case constants.PocketKeyItems:
		return BagPocket{ID: id, Capacity: constants.BagKeyItemsCount, Slots: b.KeyItems[:]}, true
	case constants.PocketPokeBalls:
		return BagPocket{ID: id, Capacity: constants.BagPokeBallsCount, Slots: b.PokeBalls[:]}, true
	case constants.PocketTMHM:
		return BagPocket{ID: id, Capacity: constants.BagTMHMCount, Slots: b.TMsHMs[:]}, true
	case constants.PocketBerries:
		return BagPocket{ID: id, Capacity: constants.BagBerriesCount, Slots: b.Berries[:]}, true
	default:
		return BagPocket{}, false
	}
}

// PCPocket devuelve la vista BagPocket del almacén de objetos del PC (PBH: DUMMY_PC_BAG_POCKET).
func (b *Bag) PCPocket() BagPocket {
	if b == nil {
		return BagPocket{}
	}
	return BagPocket{
		ID:       constants.PocketDummy,
		Capacity: constants.PCItemsCount,
		Slots:    b.PCItems[:],
	}
}

// GetSlot devuelve el slot en pocketPos (PBH: BagPocket_GetSlotData).
func (p *BagPocket) GetSlot(pocketPos uint32) ItemSlot {
	if p == nil || pocketPos >= uint32(len(p.Slots)) {
		return ItemSlot{}
	}
	return p.Slots[pocketPos]
}

// SetSlot escribe newSlot en pocketPos normalizando a vacío si ItemID == ItemNone o Quantity == 0
// (PBH: BagPocket_SetSlotData).
func (p *BagPocket) SetSlot(pocketPos uint32, newSlot ItemSlot) {
	if p == nil || pocketPos >= uint32(len(p.Slots)) {
		return
	}
	if newSlot.ItemID == constants.ItemNone || newSlot.Quantity == 0 {
		newSlot = ItemSlot{}
	}
	p.Slots[pocketPos] = newSlot
}

// CompactItems elimina huecos vacíos desplazando los objetos hacia el inicio del bolsillo (PBH: BagPocket_CompactItems).
func (p *BagPocket) CompactItems() {
	if p == nil {
		return
	}
	var slotCursor uint32
	for i := uint32(0); i < uint32(p.Capacity) && i < uint32(len(p.Slots)); i++ {
		temp := p.GetSlot(i)
		if temp.ItemID == constants.ItemNone {
			if slotCursor == 0 {
				slotCursor = i + 1
			}
		} else if slotCursor > 0 {
			p.SetSlot(slotCursor-1, temp)
			slotCursor++
			p.SetSlot(i, ItemSlot{})
		}
	}
}

// MoveSlot mueve el objeto en from hacia to desplazando los intermedios (PBH: BagPocket_MoveItemSlot).
func (p *BagPocket) MoveSlot(from, to uint32) {
	if p == nil || from == to || from >= uint32(p.Capacity) || to > uint32(p.Capacity) {
		return
	}
	shift := int32(-1)
	if to > from {
		shift = 1
		to--
	}
	if to >= uint32(p.Capacity) {
		return
	}
	fromSlot := p.GetSlot(from)
	for i := int32(from); uint32(i) != to; i += shift {
		p.SetSlot(uint32(i), p.GetSlot(uint32(i+shift)))
	}
	p.SetSlot(to, fromSlot)
}

func (p *BagPocket) checkHasItem(itemID constants.Item, count uint16) bool {
	rem := count
	for i := uint32(0); i < uint32(p.Capacity) && rem > 0; i++ {
		slot := p.GetSlot(i)
		if slot.ItemID == itemID {
			if slot.Quantity >= rem {
				rem = 0
			} else {
				rem -= slot.Quantity
			}
		}
	}
	return rem == 0
}

func (p *BagPocket) getFreeSpaceForItem(itemID constants.Item) uint32 {
	var space uint32
	maxCap := uint32(constants.MaxBagItemCapacity)
	if p.ID == constants.PocketDummy {
		maxCap = uint32(constants.MaxPCItemCapacity)
	}
	for i := uint32(0); i < uint32(p.Capacity); i++ {
		slot := p.GetSlot(i)
		if slot.ItemID == constants.ItemNone {
			space += maxCap
		} else if slot.ItemID == itemID {
			if uint32(slot.Quantity) < maxCap {
				space += maxCap - uint32(slot.Quantity)
			}
		}
	}
	return space
}

func checkSlotAndUpdateCount(p *BagPocket, itemID constants.Item, pos uint32, nextPos *uint32, count *uint16, tempQuantities []uint16, maxCap uint16) bool {
	slot := p.GetSlot(pos)
	if slot.ItemID == constants.ItemNone || slot.ItemID == itemID {
		if slot.ItemID == constants.ItemNone {
			slot.Quantity = 0
		}
		avail := uint16(0)
		if slot.Quantity < maxCap {
			avail = maxCap - slot.Quantity
		}
		add := *count
		if add > avail {
			add = avail
		}
		tempQuantities[pos] = slot.Quantity + add
		*count -= add
		if *nextPos == 0 {
			*nextPos = pos + 1
		}
		return true
	}
	return false
}

func (p *BagPocket) addItem(itemID constants.Item, count uint16) bool {
	if p == nil || itemID == constants.ItemNone {
		return false
	}
	if count == 0 {
		return true
	}
	maxCap := uint16(constants.MaxBagItemCapacity)
	if p.ID == constants.PocketDummy {
		maxCap = uint16(constants.MaxPCItemCapacity)
	}
	tempQuantities := make([]uint16, p.Capacity)
	var lookupIdx, addIdx uint32
	rem := count

	switch p.ID {
	case constants.PocketTMHM, constants.PocketBerries:
		// En bolsillos TM/HM y Bayas no se permite más de una pila por objeto (PBH: src/item.c:308-321).
		for lookupIdx = 0; lookupIdx < uint32(p.Capacity) && rem > 0; lookupIdx++ {
			if checkSlotAndUpdateCount(p, itemID, lookupIdx, &addIdx, &rem, tempQuantities, maxCap) && rem > 0 {
				return false
			}
		}
	default:
		for lookupIdx = 0; lookupIdx < uint32(p.Capacity) && rem > 0; lookupIdx++ {
			checkSlotAndUpdateCount(p, itemID, lookupIdx, &addIdx, &rem, tempQuantities, maxCap)
		}
	}

	if rem == 0 && addIdx > 0 {
		for idx := addIdx - 1; idx < lookupIdx; idx++ {
			if tempQuantities[idx] > 0 {
				p.SetSlot(idx, ItemSlot{ItemID: itemID, Quantity: tempQuantities[idx]})
			}
		}
	}
	return rem == 0
}

func (p *BagPocket) removeItem(itemID constants.Item, count uint16, ctx BagContext) bool {
	if p == nil || itemID == constants.ItemNone {
		return false
	}
	if count == 0 {
		return true
	}
	tempQuantities := make([]uint16, p.Capacity)
	var lookupIdx, removeIdx uint32
	var totalQty uint32

	for lookupIdx = 0; lookupIdx < uint32(p.Capacity) && totalQty < uint32(count); lookupIdx++ {
		slot := p.GetSlot(lookupIdx)
		if slot.ItemID == itemID {
			if removeIdx == 0 {
				removeIdx = lookupIdx + 1
			}
			remainingToRemove := uint32(count) - totalQty
			totalQty += uint32(slot.Quantity)
			if uint32(slot.Quantity) <= remainingToRemove {
				tempQuantities[lookupIdx] = 1 // 0 + 1 marcador
			} else {
				tempQuantities[lookupIdx] = uint16(uint32(slot.Quantity)-remainingToRemove) + 1
			}
		}
	}

	if totalQty >= uint32(count) {
		if ctx.InSecretBase && ctx.VarSet != nil {
			var prev uint16
			if ctx.VarGet != nil {
				prev = ctx.VarGet(constants.VarSecretBaseLowTVFlags)
			}
			ctx.VarSet(constants.VarSecretBaseLowTVFlags, prev|uint16(constants.SecretBaseUsedBag))
			ctx.VarSet(constants.VarSecretBaseLastItemUsed, uint16(itemID))
		}
		if removeIdx > 0 {
			for idx := removeIdx - 1; idx < lookupIdx; idx++ {
				if tempQuantities[idx] > 0 {
					p.SetSlot(idx, ItemSlot{ItemID: itemID, Quantity: tempQuantities[idx] - 1})
				}
			}
		}
		if totalQty == uint32(count) {
			p.CompactItems()
		}
	}
	return totalQty >= uint32(count)
}

// --- Operaciones de Mochila (PBH: src/item.c) ---

// IsPocketNonEmpty indica si el bolsillo contiene al menos un objeto (PBH: IsBagPocketNonEmpty).
func (b *Bag) IsPocketNonEmpty(pocketID constants.Pocket) bool {
	p, ok := b.Pocket(pocketID)
	if !ok {
		return false
	}
	for i := uint32(0); i < uint32(p.Capacity); i++ {
		if p.GetSlot(i).ItemID != constants.ItemNone {
			return true
		}
	}
	return false
}

// CheckHasItem comprueba si la mochila (o la Mochila de la Pirámide si está activa) tiene al menos count unidades
// (PBH: CheckBagHasItem).
func (b *Bag) CheckHasItem(itemID constants.Item, count uint16, ctx BagContext) bool {
	pocketID := GetItemPocket(ctx.Snap, itemID)
	if pocketID >= constants.PocketsCount {
		return false
	}
	if ctx.usingPyramidBag() {
		return ctx.PyramidBag.CheckHasItem(itemID, count)
	}
	p, ok := b.Pocket(pocketID)
	if !ok {
		return false
	}
	return p.checkHasItem(itemID, count)
}

// HasAtLeastOneBerry comprueba si la mochila contiene al menos una baya (PBH: HasAtLeastOneBerry).
func (b *Bag) HasAtLeastOneBerry(ctx BagContext) bool {
	for item := constants.FirstBerryIndex; item <= constants.LastBerryIndex; item++ {
		if b.CheckHasItem(item, 1, ctx) {
			return true
		}
	}
	return false
}

// HasAtLeastOnePokeBall comprueba si la mochila contiene al menos una Poké Ball válida (PBH: HasAtLeastOnePokeBall).
func (b *Bag) HasAtLeastOnePokeBall(ctx BagContext) bool {
	for ball := constants.BallStrange; ball < constants.PokeBallCount; ball++ {
		if b.CheckHasItem(constants.Item(ball), 1, ctx) {
			return true
		}
	}
	return false
}

// GetFreeSpaceForItem devuelve el total de unidades adicionales de itemID que caben en su bolsillo
// (PBH: GetFreeSpaceForItemInBag).
func (b *Bag) GetFreeSpaceForItem(itemID constants.Item, snap *catalog.CatalogSnapshot) uint32 {
	pocketID := GetItemPocket(snap, itemID)
	if pocketID >= constants.PocketsCount {
		return 0
	}
	p, ok := b.Pocket(pocketID)
	if !ok {
		return 0
	}
	return p.getFreeSpaceForItem(itemID)
}

// CheckHasSpace comprueba si la mochila (o la Mochila de la Pirámide) tiene espacio para count unidades
// (PBH: CheckBagHasSpace).
func (b *Bag) CheckHasSpace(itemID constants.Item, count uint16, ctx BagContext) bool {
	pocketID := GetItemPocket(ctx.Snap, itemID)
	if pocketID >= constants.PocketsCount {
		return false
	}
	if ctx.usingPyramidBag() {
		return ctx.PyramidBag.CheckHasSpace(itemID, count)
	}
	return b.GetFreeSpaceForItem(itemID, ctx.Snap) >= uint32(count)
}

// AddItem añade count unidades de itemID a la mochila o a la Mochila de la Pirámide (PBH: AddBagItem).
func (b *Bag) AddItem(itemID constants.Item, count uint16, ctx BagContext) bool {
	pocketID := GetItemPocket(ctx.Snap, itemID)
	if pocketID >= constants.PocketsCount {
		return false
	}
	if ctx.usingPyramidBag() {
		return ctx.PyramidBag.AddItem(itemID, count)
	}
	p, ok := b.Pocket(pocketID)
	if !ok {
		return false
	}
	return p.addItem(itemID, count)
}

// RemoveItem descuenta count unidades de itemID de la mochila o de la Mochila de la Pirámide (PBH: RemoveBagItem).
func (b *Bag) RemoveItem(itemID constants.Item, count uint16, ctx BagContext) bool {
	pocketID := GetItemPocket(ctx.Snap, itemID)
	if pocketID >= constants.PocketsCount || itemID == constants.ItemNone {
		return false
	}
	if ctx.usingPyramidBag() {
		return ctx.PyramidBag.RemoveItem(itemID, count, ctx.PyramidCursorPos)
	}
	p, ok := b.Pocket(pocketID)
	if !ok {
		return false
	}
	return p.removeItem(itemID, count, ctx)
}

// RemoveItemFromSlot resta count unidades directamente de pocket.Slots[slotID] (PBH: RemoveBagItemFromSlot).
func RemoveItemFromSlot(p *BagPocket, slotID uint16, count uint16) bool {
	if p == nil || uint32(slotID) >= uint32(p.Capacity) {
		return false
	}
	slot := p.GetSlot(uint32(slotID))
	if slot.ItemID == constants.ItemNone || slot.Quantity < count {
		return false
	}
	p.SetSlot(uint32(slotID), ItemSlot{ItemID: slot.ItemID, Quantity: slot.Quantity - count})
	return true
}

// CountTotalItemQuantity cuenta la cantidad total de itemID en su bolsillo (PBH: CountTotalItemQuantityInBag).
func (b *Bag) CountTotalItemQuantity(itemID constants.Item, snap *catalog.CatalogSnapshot) uint16 {
	pocketID := GetItemPocket(snap, itemID)
	p, ok := b.Pocket(pocketID)
	if !ok {
		return 0
	}
	var total uint32
	for i := uint32(0); i < uint32(p.Capacity); i++ {
		slot := p.GetSlot(i)
		if slot.ItemID == itemID {
			total += uint32(slot.Quantity)
		}
	}
	if total > 0xFFFF {
		return 0xFFFF
	}
	return uint16(total)
}

// CompactItemsInPocket compacta el bolsillo indicado (PBH: CompactItemsInBagPocket).
func (b *Bag) CompactItemsInPocket(pocketID constants.Pocket) {
	if p, ok := b.Pocket(pocketID); ok {
		p.CompactItems()
	}
}

// MoveItemSlotInPocket mueve un slot dentro del bolsillo indicado (PBH: MoveItemSlotInPocket).
func (b *Bag) MoveItemSlotInPocket(pocketID constants.Pocket, from, to uint32) {
	if p, ok := b.Pocket(pocketID); ok {
		p.MoveSlot(from, to)
	}
}

// Clear limpia todos los bolsillos de la mochila (sin borrar PCItems; PBH: ClearBag).
func (b *Bag) Clear() {
	if b == nil {
		return
	}
	b.Items = [constants.BagItemsCount]ItemSlot{}
	b.KeyItems = [constants.BagKeyItemsCount]ItemSlot{}
	b.PokeBalls = [constants.BagPokeBallsCount]ItemSlot{}
	b.TMsHMs = [constants.BagTMHMCount]ItemSlot{}
	b.Berries = [constants.BagBerriesCount]ItemSlot{}
}

// SwapRegisteredBike alterna el objeto registrado entre Bici Carrera y Bici Acrobática (PBH: SwapRegisteredBike).
func (b *Bag) SwapRegisteredBike() {
	if b == nil {
		return
	}
	switch b.RegisteredItem {
	case constants.ItemMachBike:
		b.RegisteredItem = constants.ItemAcroBike
	case constants.ItemAcroBike:
		b.RegisteredItem = constants.ItemMachBike
	}
}

// GetSetItemObtained consulta o marca que item ya fue obtenido al menos una vez
// (PBH: GetSetItemObtained en src/overworld.c:3598-3614).
func (b *Bag) GetSetItemObtained(item constants.Item, action ItemObtainFlag) bool {
	if b == nil || item >= constants.ItemsCount {
		return false
	}
	idx := uint32(item) / 8
	mask := uint8(1 << (uint32(item) % 8))
	switch action {
	case FlagGetItemObtained:
		return (b.ObtainedFlags[idx] & mask) != 0
	case FlagSetItemObtained:
		b.ObtainedFlags[idx] |= mask
		return true
	default:
		return false
	}
}

// --- Operaciones del PC de objetos (PBH: src/item.c:430-545) ---

// CountUsedPCItemSlots cuenta los slots ocupados en el PC de objetos (PBH: CountUsedPCItemSlots).
func (b *Bag) CountUsedPCItemSlots() uint8 {
	p := b.PCPocket()
	var used uint8
	for i := uint32(0); i < uint32(p.Capacity); i++ {
		if p.GetSlot(i).ItemID != constants.ItemNone {
			used++
		}
	}
	return used
}

// CheckPCHasItem comprueba si algún slot del PC contiene al menos count unidades de itemID (PBH: CheckPCHasItem).
func (b *Bag) CheckPCHasItem(itemID constants.Item, count uint16) bool {
	p := b.PCPocket()
	for i := uint32(0); i < uint32(p.Capacity); i++ {
		slot := p.GetSlot(i)
		if slot.ItemID == itemID && slot.Quantity >= count {
			return true
		}
	}
	return false
}

// AddPCItem añade count unidades de itemID al PC de objetos (PBH: AddPCItem).
func (b *Bag) AddPCItem(itemID constants.Item, count uint16) bool {
	p := b.PCPocket()
	return p.addItem(itemID, count)
}

// RemovePCItem resta count unidades del slot index del PC y compacta si quedó en 0 (PBH: RemovePCItem).
func (b *Bag) RemovePCItem(index uint8, count uint16) bool {
	p := b.PCPocket()
	if uint32(index) >= uint32(p.Capacity) {
		return false
	}
	slot := p.GetSlot(uint32(index))
	if slot.ItemID == constants.ItemNone || slot.Quantity < count {
		return false
	}
	newQty := slot.Quantity - count
	p.SetSlot(uint32(index), ItemSlot{ItemID: slot.ItemID, Quantity: newQty})
	if newQty == 0 {
		p.CompactItems()
	}
	return true
}

// CompactPCItems compacta los slots del PC de objetos (PBH: CompactPCItems).
func (b *Bag) CompactPCItems() {
	p := b.PCPocket()
	p.CompactItems()
}

// MoveItemSlotInPC mueve un slot dentro del PC de objetos (PBH: MoveItemSlotInPC).
func (b *Bag) MoveItemSlotInPC(from, to uint32) {
	p := b.PCPocket()
	p.MoveSlot(from, to)
}

// --- Operaciones de la Mochila de la Pirámide (PBH: src/item.c:575-760) ---

// CheckHasItem comprueba si la Mochila de la Pirámide contiene al menos count unidades de itemID (PBH: CheckPyramidBagHasItem).
func (pb *PyramidBag) CheckHasItem(itemID constants.Item, count uint16) bool {
	if pb == nil {
		return false
	}
	rem := count
	for i := 0; i < constants.PyramidBagItemsCount; i++ {
		if pb.Items[i] == itemID {
			if pb.Quantities[i] >= rem {
				return true
			}
			rem -= pb.Quantities[i]
			if rem == 0 {
				return true
			}
		}
	}
	return false
}

// CheckHasSpace comprueba si la Mochila de la Pirámide tiene espacio para count unidades de itemID (PBH: CheckPyramidBagHasSpace).
func (pb *PyramidBag) CheckHasSpace(itemID constants.Item, count uint16) bool {
	if pb == nil {
		return false
	}
	rem := count
	for i := 0; i < constants.PyramidBagItemsCount; i++ {
		if pb.Items[i] == itemID || pb.Items[i] == constants.ItemNone {
			cur := pb.Quantities[i]
			if pb.Items[i] == constants.ItemNone {
				cur = 0
			}
			if cur+rem <= constants.MaxPyramidBagItemCapacity {
				return true
			}
			rem = (cur + rem) - constants.MaxPyramidBagItemCapacity
			if rem == 0 {
				return true
			}
		}
	}
	return false
}

// AddItem añade count unidades de itemID a la Mochila de la Pirámide de forma atómica (PBH: AddPyramidBagItem).
func (pb *PyramidBag) AddItem(itemID constants.Item, count uint16) bool {
	if pb == nil || itemID == constants.ItemNone {
		return false
	}
	newItems := pb.Items
	newQtys := pb.Quantities
	rem := count

	for i := 0; i < constants.PyramidBagItemsCount && rem > 0; i++ {
		if newItems[i] == itemID && newQtys[i] < constants.MaxPyramidBagItemCapacity {
			sum := uint32(newQtys[i]) + uint32(rem)
			if sum > constants.MaxPyramidBagItemCapacity {
				rem = uint16(sum - constants.MaxPyramidBagItemCapacity)
				newQtys[i] = constants.MaxPyramidBagItemCapacity
			} else {
				newQtys[i] = uint16(sum)
				rem = 0
			}
		}
	}

	for i := 0; i < constants.PyramidBagItemsCount && rem > 0; i++ {
		if newItems[i] == constants.ItemNone {
			newItems[i] = itemID
			if rem > constants.MaxPyramidBagItemCapacity {
				newQtys[i] = constants.MaxPyramidBagItemCapacity
				rem -= constants.MaxPyramidBagItemCapacity
			} else {
				newQtys[i] = rem
				rem = 0
			}
		}
	}

	if rem == 0 {
		pb.Items = newItems
		pb.Quantities = newQtys
		return true
	}
	return false
}

// RemoveItem descuenta count unidades de itemID de la Mochila de la Pirámide de forma atómica (PBH: RemovePyramidBagItem).
func (pb *PyramidBag) RemoveItem(itemID constants.Item, count uint16, cursorPos uint16) bool {
	if pb == nil || itemID == constants.ItemNone {
		return false
	}
	if int(cursorPos) < constants.PyramidBagItemsCount &&
		pb.Items[cursorPos] == itemID &&
		pb.Quantities[cursorPos] >= count {
		pb.Quantities[cursorPos] -= count
		if pb.Quantities[cursorPos] == 0 {
			pb.Items[cursorPos] = constants.ItemNone
		}
		return true
	}

	newItems := pb.Items
	newQtys := pb.Quantities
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
		pb.Items = newItems
		pb.Quantities = newQtys
		return true
	}
	return false
}
