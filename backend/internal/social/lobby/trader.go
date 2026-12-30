// PBH Ref: include/trader.h, src/trader.c, src/decoration.c:1134-1150 (lógica pura sin menús GBA)
package lobby

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/world/secretbase"
)

// NumTraderItems es la cantidad de decoraciones ofrecidas por el Mercader de Malvalona
// (PBH: NUM_TRADER_ITEMS = 4 en include/global.h).
const NumTraderItems = 4

// Valores por defecto del Mercader (PBH: src/trader.c:18-30).
var (
	defaultTraderNames = [NumTraderItems]string{
		"TRISTAN",
		"PHILIP",
		"DENNIS",
		"ROBERTO",
	}

	defaultTraderDecorations = [NumTraderItems]constants.DecorationID{
		constants.DecorDuskullDoll,
		constants.DecorBallCushion,
		constants.DecorTire,
		constants.DecorPrettyFlowers,
	}
)

// TraderSetup inicializa el estado del Mercader de Malvalona con sus 4 decoraciones por defecto
// (PBH: TraderSetup en src/trader.c:32-44).
func TraderSetup(om *OldMan, gameLanguage constants.Language) {
	if om == nil {
		return
	}
	om.ID = constants.MauvilleManTrader
	om.Trader = MauvilleManTrader{
		AlreadyTraded: false,
		Decorations:   defaultTraderDecorations,
		PlayerNames:   defaultTraderNames,
	}
	for i := 0; i < NumTraderItems; i++ {
		om.Trader.Language[i] = gameLanguage
	}
}

// TraderResetFlag reinicia el indicador de intercambio realizado (PBH: Trader_ResetFlag en src/trader.c:46-50).
func TraderResetFlag(om *OldMan) {
	if om != nil {
		om.Trader.AlreadyTraded = false
	}
}

// GetTraderTradedFlag devuelve si el jugador ya intercambió con el Mercader actual
// (PBH: GetTraderTradedFlag en src/trader.c:52-55).
func GetTraderTradedFlag(om *OldMan) bool {
	return om != nil && om.Trader.AlreadyTraded
}

// DoesPlayerHaveNoDecorations devuelve true si el jugador no posee ninguna decoración en ninguna categoría
// (PBH: DoesPlayerHaveNoDecorations en src/trader.c:140-152).
func DoesPlayerHaveNoDecorations(inv *secretbase.DecorationInventory) bool {
	if inv == nil {
		return true
	}
	for cat := model.DecorCatDesk; cat < model.DecorCatCount; cat++ {
		if inv.GetNumOwnedInCategory(cat) > 0 {
			return false
		}
	}
	return true
}

// IsDecorationInPC devuelve true si decorID no está colocada actualmente ni en la Base Secreta del jugador
// ni en su habitación (PBH: IsSelectedDecorInThePC en src/decoration.c:1134-1150).
func IsDecorationInPC(sb *secretbase.SecretBaseManager, decorID constants.DecorationID) bool {
	if sb == nil || decorID == constants.DecorNone {
		return true
	}
	sbDecors, _ := sb.DecorationRoomSlots(true)
	for _, d := range sbDecors {
		if d == decorID {
			return false
		}
	}
	roomDecors, _ := sb.DecorationRoomSlots(false)
	for _, d := range roomDecors {
		if d == decorID {
			return false
		}
	}
	return true
}

// SelectTraderDecoration devuelve la decoración ofrecida en slot [0..3]
// (PBH: Task_HandleGetDecorationMenuInput en src/trader.c:111-133).
// Devuelve (decorID, true) o (0xFFFF, false) si el slot contiene un ID inválido.
func SelectTraderDecoration(om *OldMan, slot int) (uint16, bool) {
	if om == nil || slot < 0 || slot >= NumTraderItems {
		return 0, false
	}
	d := om.Trader.Decorations[slot]
	if d == constants.DecorNone || d > constants.NumDecorations {
		return 0xFFFF, false
	}
	return uint16(d), true
}

// SelectPlayerDecorationForTrade valida la decoración que ofrece el jugador
// (PBH: DecorationItemsMenuAction_Trade en src/trader.c:176-189).
// Devuelve decorID si está en el PC y disponible, o 0xFFFF si está colocada.
func SelectPlayerDecorationForTrade(sb *secretbase.SecretBaseManager, decorID constants.DecorationID) (uint16, bool) {
	if decorID == constants.DecorNone {
		return 0, false
	}
	if !IsDecorationInPC(sb, decorID) {
		return 0xFFFF, false
	}
	return uint16(decorID), true
}

// IsDecorationCategoryFull devuelve true si la categoría de offerDecor está llena y difiere de la de playerDecor
// (PBH: IsDecorationCategoryFull en src/trader.c:154-163).
func IsDecorationCategoryFull(
	snap *catalog.CatalogSnapshot,
	inv *secretbase.DecorationInventory,
	offerDecor constants.DecorationID,
	playerDecor constants.DecorationID,
) bool {
	if inv == nil {
		return true
	}
	offerCat, ok1 := secretbase.LookupDecorationCategory(snap, offerDecor)
	playerCat, ok2 := secretbase.LookupDecorationCategory(snap, playerDecor)
	if !ok1 || !ok2 {
		return true
	}
	if offerCat != playerCat && inv.GetFirstEmptySlot(offerCat) < 0 {
		return true
	}
	return false
}

// TraderDoDecorationTrade ejecuta el intercambio atómico de decoraciones con el Mercader
// (PBH: TraderDoDecorationTrade en src/trader.c:198-208).
func TraderDoDecorationTrade(
	om *OldMan,
	snap *catalog.CatalogSnapshot,
	inv *secretbase.DecorationInventory,
	sb *secretbase.SecretBaseManager,
	slot int,
	playerDecor constants.DecorationID,
	playerName string,
	gameLanguage constants.Language,
) bool {
	if om == nil || inv == nil || slot < 0 || slot >= NumTraderItems {
		return false
	}
	offerDecor := om.Trader.Decorations[slot]
	if offerDecor == constants.DecorNone || playerDecor == constants.DecorNone {
		return false
	}
	if !IsDecorationInPC(sb, playerDecor) {
		return false
	}
	if IsDecorationCategoryFull(snap, inv, offerDecor, playerDecor) {
		return false
	}
	if !inv.DecorationRemove(snap, playerDecor) {
		return false
	}
	if !inv.DecorationAdd(snap, offerDecor) {
		// Revertir si fallara la adición por inconsistencia externa.
		_ = inv.DecorationAdd(snap, playerDecor)
		return false
	}
	om.Trader.PlayerNames[slot] = playerName
	om.Trader.Decorations[slot] = playerDecor
	om.Trader.Language[slot] = gameLanguage
	om.Trader.AlreadyTraded = true
	return true
}
