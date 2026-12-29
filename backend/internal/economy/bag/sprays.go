// PBH Ref: src/sprays.c
package bag

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
)

// NumSprayStrength es la cantidad de intensidades consecutivas de Repelente (Normal/Súper/Máx.)
// o Atrayente (Normal/Súper/Máx.) en PBH (src/sprays.c:13).
const NumSprayStrength = 3

// GetLastUsedSprayType devuelve ItemLure si el último spray usado era un Atrayente o ItemRepel en caso contrario
// (PBH: GetLastUsedSprayType en src/sprays.c:58-64).
func GetLastUsedSprayType(repelStepVar uint16) constants.Item {
	if constants.IsLastUsedLure(repelStepVar) {
		return constants.ItemLure
	}
	return constants.ItemRepel
}

// CountAvailableSprays cuenta cuántas intensidades (0..3) del último tipo de spray usado existen en la mochila
// (PBH: GetNumberSprayStrength / CountOrGetSprays(SPRAY_COUNT) en src/sprays.c:29-51).
func CountAvailableSprays(b *Bag, repelStepVar uint16, ctx BagContext) uint32 {
	if b == nil {
		return 0
	}
	base := GetLastUsedSprayType(repelStepVar)
	var count uint32
	for i := constants.Item(0); i < NumSprayStrength; i++ {
		if b.CheckHasItem(base+i, 1, ctx) {
			count++
		}
	}
	return count
}

// GetFirstAvailableSprayID devuelve el primer spray disponible del último tipo usado, o ItemNone si no hay ninguno
// (PBH: GetSprayId / CountOrGetSprays(SPRAY_GET) en src/sprays.c:29-56).
func GetFirstAvailableSprayID(b *Bag, repelStepVar uint16, ctx BagContext) constants.Item {
	if b == nil {
		return constants.ItemNone
	}
	base := GetLastUsedSprayType(repelStepVar)
	for i := constants.Item(0); i < NumSprayStrength; i++ {
		if b.CheckHasItem(base+i, 1, ctx) {
			return base + i
		}
	}
	return constants.ItemNone
}

// ListAvailableSprays devuelve los sprays disponibles en la mochila para el menú de reutilización
// y la posición inicial del cursor coincidente con el último spray usado
// (PBH: DrawSprayMenu / SetSprayMenuCursorPosition en src/sprays.c:66-99).
func ListAvailableSprays(b *Bag, repelStepVar uint16, lastUsed constants.Item, ctx BagContext) ([]constants.Item, int) {
	if b == nil {
		return nil, 0
	}
	base := GetLastUsedSprayType(repelStepVar)
	sprays := make([]constants.Item, 0, NumSprayStrength)
	defaultCursor := 0
	for i := constants.Item(0); i < NumSprayStrength; i++ {
		cur := base + i
		if !b.CheckHasItem(cur, 1, ctx) {
			continue
		}
		if ctx.ItemCfg.VarLastRepelLureUsed != 0 && lastUsed == cur {
			defaultCursor = len(sprays)
		}
		sprays = append(sprays, cur)
	}
	return sprays, defaultCursor
}

// ApplySprayChoice aplica la elección del menú de sprays actualizando VarRepelStepCount (con RepelLureMask si es Atrayente)
// y VarLastRepelLureUsed si está configurada (PBH: HandleSprayMenuChoice en src/sprays.c:103-116).
func ApplySprayChoice(
	chosen constants.Item,
	repelStepVar uint16,
	snap *catalog.CatalogSnapshot,
	itemCfg config.ItemConfig,
	varSet func(constants.VarID, uint16),
) uint16 {
	var lureMask uint16
	if GetLastUsedSprayType(repelStepVar) == constants.ItemLure {
		lureMask = constants.RepelLureMask
	}
	newVal := uint16(GetItemHoldEffectParam(snap, chosen)) | lureMask
	if varSet != nil {
		varSet(constants.VarRepelStepCount, newVal)
		if itemCfg.VarLastRepelLureUsed != 0 {
			varSet(itemCfg.VarLastRepelLureUsed, uint16(chosen))
		}
	}
	return newVal
}
