// PBH Ref: include/item_ball.h, src/item_ball.c
package bag

import "github.com/F4nk1/pokemno/backend/internal/constants"

// GetItemBallAmountFromTemplate decodifica la cantidad de una Poké Ball de suelo a partir de movementRangeX:
// acota a MaxBagItemCapacity y convierte 0 en 1 (PBH: GetItemBallAmountFromTemplate en src/item_ball.c:10-18).
func GetItemBallAmountFromTemplate(movementRangeX uint32) uint16 {
	if movementRangeX > constants.MaxBagItemCapacity {
		return constants.MaxBagItemCapacity
	}
	if movementRangeX == 0 {
		return 1
	}
	return uint16(movementRangeX)
}

// GetItemBallIDFromTemplate decodifica el objeto de una Poké Ball de suelo a partir de trainerRange_berryTreeId,
// devolviendo ItemNone + 1 si está fuera de rango (PBH: GetItemBallIdFromTemplate en src/item_ball.c:20-25).
func GetItemBallIDFromTemplate(trainerRangeBerryTreeID uint16) constants.Item {
	itemID := constants.Item(trainerRangeBerryTreeID)
	if itemID >= constants.ItemsCount {
		return constants.ItemNone + 1
	}
	return itemID
}

// GetItemBallIDAndAmount resuelve el par (Item, cantidad) de un objeto de suelo (PBH: GetItemBallIdAndAmountFromTemplate).
func GetItemBallIDAndAmount(movementRangeX uint32, trainerRangeBerryTreeID uint16) (constants.Item, uint16) {
	return GetItemBallIDFromTemplate(trainerRangeBerryTreeID), GetItemBallAmountFromTemplate(movementRangeX)
}
