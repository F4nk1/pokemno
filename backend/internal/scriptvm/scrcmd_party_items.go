// PBH Ref: src/scrcmd.c (equipo, mochila, dinero, fichas, buffers de texto, menús y concursos)
// --- cuidado revisar por ser implementacion de IA
package scriptvm

import (
	"fmt"
	"strconv"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/economy/shop"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/world/fieldops"
)

func (ctx *ScriptContext) setStringVar(idx uint8, val string) {
	if ctx.Env != nil && int(idx) < len(ctx.Env.StringVars) {
		ctx.Env.StringVars[idx] = val
	}
}

func (ctx *ScriptContext) cmdGetPartySize() bool {
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Party != nil {
		ctx.Env.Party.CalculateCount()
		ctx.setResult(uint16(ctx.Env.Party.Count))
	} else {
		ctx.setResult(0)
	}
	return false
}

func (ctx *ScriptContext) cmdAddItem() bool {
	item := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	qty := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.Bag != nil && ctx.Env.Bag.AddItem(item, qty, ctx.Env.BagCtx)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdRemoveItem() bool {
	item := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	qty := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.Bag != nil && ctx.Env.Bag.RemoveItem(item, qty, ctx.Env.BagCtx)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdCheckItemSpace() bool {
	item := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	qty := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.Bag != nil && ctx.Env.Bag.CheckHasSpace(item, qty, ctx.Env.BagCtx)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdCheckItem() bool {
	item := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	qty := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.Bag != nil && ctx.Env.Bag.CheckHasItem(item, qty, ctx.Env.BagCtx)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdCheckItemType() bool {
	item := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	var pocket constants.Pocket
	if ctx.Env != nil && ctx.Env.Snapshot != nil {
		pocket = ctx.Env.Snapshot.Items[item].Pocket
	}
	ctx.setResult(uint16(pocket))
	return false
}

func (ctx *ScriptContext) cmdAddPCItem() bool {
	item := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	qty := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.Bag != nil && ctx.Env.Bag.AddPCItem(item, qty)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdCheckPCItem() bool {
	item := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	qty := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.Bag != nil && ctx.Env.Bag.CheckPCHasItem(item, qty)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdGiveEgg() bool {
	species := constants.SpeciesID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	res := ctx.ScriptGiveEgg(species)
	ctx.setResult(uint16(res))
	return false
}

func (ctx *ScriptContext) cmdSetMonMove() bool {
	partyIdx := ctx.ScriptReadByte()
	slot := ctx.ScriptReadByte()
	move := constants.Move(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	ctx.ScriptSetMonMoveSlot(partyIdx, move, slot)
	return false
}

func (ctx *ScriptContext) cmdCheckFieldMove() bool {
	fieldMove := constants.FieldMove(ctx.ScriptReadByte())
	requireBadge := ctx.ScriptReadByte() != 0
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.setResult(uint16(constants.PartySize))
	if ctx.Env == nil || ctx.Env.Party == nil {
		return false
	}
	if requireBadge && !fieldops.IsFieldMoveUnlocked(fieldMove, ctx.Env.World, ctx.Env.OwCfg, false) {
		return false
	}
	info, ok := fieldops.GetFieldMoveInfo(fieldMove)
	if !ok {
		return false
	}
	for i := 0; i < constants.PartySize; i++ {
		mon := &ctx.Env.Party.Mons[i]
		sp := mon.Box.SpeciesOrEgg()
		if sp == constants.SpeciesNone || sp == constants.SpeciesEgg {
			continue
		}
		for _, m := range mon.Box.Moves {
			if m == info.MoveID {
				ctx.setResult(uint16(i))
				return false
			}
		}
	}
	return false
}

func (ctx *ScriptContext) cmdSetModernFatefulEncounter() bool {
	partyIdx := int(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Party != nil && partyIdx < constants.PartySize {
		ctx.Env.Party.Mons[partyIdx].Box.ModernFatefulEncounter = true
	}
	return false
}

func (ctx *ScriptContext) cmdCheckModernFatefulEncounter() bool {
	partyIdx := int(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.Party != nil && partyIdx < constants.PartySize && ctx.Env.Party.Mons[partyIdx].Box.ModernFatefulEncounter
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdSetMonMetLocation() bool {
	partyIdx := int(ctx.varGet(ctx.ScriptReadHalfword()))
	metLoc := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Party != nil && partyIdx < constants.PartySize {
		ctx.Env.Party.Mons[partyIdx].Box.MetLocation = metLoc
	}
	return false
}

func (ctx *ScriptContext) cmdAddMoney() bool {
	amount := ctx.ScriptReadWord()
	disable := ctx.ScriptReadByte() != 0
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if !disable && ctx.Env != nil {
		shop.AddMoney(&ctx.Env.Money, amount)
	}
	return false
}

func (ctx *ScriptContext) cmdRemoveMoney() bool {
	amount := ctx.ScriptReadWord()
	disable := ctx.ScriptReadByte() != 0
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if !disable && ctx.Env != nil {
		shop.RemoveMoney(&ctx.Env.Money, amount)
	}
	return false
}

func (ctx *ScriptContext) cmdCheckMoney() bool {
	amount := ctx.ScriptReadWord()
	disable := ctx.ScriptReadByte() != 0
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if !disable && ctx.Env != nil {
		ctx.setResult(boolToU16(shop.IsEnoughMoney(ctx.Env.Money, amount)))
	}
	return false
}

func (ctx *ScriptContext) cmdShowMoneyBox() bool {
	x := int16(ctx.ScriptReadByte())
	y := int16(ctx.ScriptReadByte())
	disable := ctx.ScriptReadByte() != 0
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if !disable {
		ctx.emit(ScriptOutputEvent{Kind: EventShowMoneyBox, X: x, Y: y})
	}
	return false
}

func (ctx *ScriptContext) cmdHideMoneyBox() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	_ = ctx.ScriptReadByte()
	_ = ctx.ScriptReadByte()
	ctx.emit(ScriptOutputEvent{Kind: EventHideMoneyBox})
	return false
}

func (ctx *ScriptContext) cmdUpdateMoneyBox() bool {
	disable := ctx.ScriptReadByte() != 0
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if !disable {
		var money uint32
		if ctx.Env != nil {
			money = ctx.Env.Money
		}
		ctx.emit(ScriptOutputEvent{Kind: EventUpdateMoneyBox, Flags: money})
	}
	return false
}

func (ctx *ScriptContext) cmdCheckCoins() bool {
	varID := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1) || ctx.RequestWriteVar(constants.VarID(varID)) {
		return true
	}
	var coins uint16
	if ctx.Env != nil {
		coins = ctx.Env.Coins
	}
	ctx.varSet(varID, coins)
	return false
}

func (ctx *ScriptContext) cmdAddCoins() bool {
	amount := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	ok := ctx.Env != nil && shop.AddCoins(&ctx.Env.Coins, amount)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdRemoveCoins() bool {
	amount := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	ok := ctx.Env != nil && shop.RemoveCoins(&ctx.Env.Coins, amount)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdShowCoinsBox() bool {
	x := int16(ctx.ScriptReadByte())
	y := int16(ctx.ScriptReadByte())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventShowCoinsBox, X: x, Y: y})
	return false
}

func (ctx *ScriptContext) cmdHideCoinsBox() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventHideCoinsBox})
	return false
}

func (ctx *ScriptContext) cmdUpdateCoinsBox() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	var coins uint16
	if ctx.Env != nil {
		coins = ctx.Env.Coins
	}
	ctx.emit(ScriptOutputEvent{Kind: EventUpdateCoinsBox, ID: coins})
	return false
}

// --- Buffers de cadenas ---

func (ctx *ScriptContext) cmdBufferSpeciesName() bool {
	strVar := ctx.ScriptReadByte()
	species := constants.SpeciesID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	name := ""
	if ctx.Env != nil && ctx.Env.Snapshot != nil {
		name = ctx.Env.Snapshot.Species[species].SpeciesName
	}
	ctx.setStringVar(strVar, name)
	return false
}

func (ctx *ScriptContext) cmdBufferLeadMonSpeciesName() bool {
	strVar := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Party != nil && ctx.Env.Snapshot != nil {
		for i := 0; i < constants.PartySize; i++ {
			sp := ctx.Env.Party.Mons[i].Box.SpeciesOrEgg()
			if sp != constants.SpeciesNone && sp != constants.SpeciesEgg {
				ctx.setStringVar(strVar, ctx.Env.Snapshot.Species[sp].SpeciesName)
				break
			}
		}
	}
	return false
}

func (ctx *ScriptContext) cmdBufferPartyMonNick() bool {
	strVar := ctx.ScriptReadByte()
	slot := int(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Party != nil && slot < constants.PartySize {
		ctx.setStringVar(strVar, ctx.Env.Party.Mons[slot].Box.EffectiveNickname())
	}
	return false
}

func (ctx *ScriptContext) cmdBufferItemName() bool {
	strVar := ctx.ScriptReadByte()
	item := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	name := ""
	if ctx.Env != nil && ctx.Env.Snapshot != nil {
		name = ctx.Env.Snapshot.Items[item].Name
	}
	ctx.setStringVar(strVar, name)
	return false
}

func (ctx *ScriptContext) cmdBufferItemNamePlural() bool {
	strVar := ctx.ScriptReadByte()
	item := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	qty := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	name := ""
	if ctx.Env != nil && ctx.Env.Snapshot != nil {
		info := ctx.Env.Snapshot.Items[item]
		if qty > 1 && info.PluralName != "" {
			name = info.PluralName
		} else {
			name = info.Name
		}
	}
	ctx.setStringVar(strVar, name)
	return false
}

func (ctx *ScriptContext) cmdBufferDecorationName() bool {
	strVar := ctx.ScriptReadByte()
	decor := constants.DecorationID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	name := ""
	if ctx.Env != nil && ctx.Env.Snapshot != nil {
		name = ctx.Env.Snapshot.Decorations[decor].Name
	}
	ctx.setStringVar(strVar, name)
	return false
}

func (ctx *ScriptContext) cmdBufferMoveName() bool {
	strVar := ctx.ScriptReadByte()
	move := constants.Move(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	name := ""
	if ctx.Env != nil && ctx.Env.Snapshot != nil {
		name = ctx.Env.Snapshot.GetMoveName(move)
	}
	ctx.setStringVar(strVar, name)
	return false
}

func (ctx *ScriptContext) cmdBufferNumberString() bool {
	strVar := ctx.ScriptReadByte()
	num := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.setStringVar(strVar, strconv.Itoa(int(num)))
	return false
}

func (ctx *ScriptContext) cmdBufferStdString() bool {
	strVar := ctx.ScriptReadByte()
	stdIdx := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.setStringVar(strVar, fmt.Sprintf("STD_STR_%d", stdIdx))
	return false
}

func (ctx *ScriptContext) cmdBufferString() bool {
	strVar := ctx.ScriptReadByte()
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Bundle != nil {
		ctx.setStringVar(strVar, ctx.Env.Bundle.String(ptr))
	}
	return false
}

func (ctx *ScriptContext) cmdVBufferMessage() bool {
	ptr := ctx.resolveVirtualPtr(ctx.ScriptReadWord())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Bundle != nil {
		ctx.setStringVar(0, ctx.Env.Bundle.String(ptr))
	}
	return false
}

func (ctx *ScriptContext) cmdVBufferString() bool {
	strVar := ctx.ScriptReadByte()
	ptr := ctx.resolveVirtualPtr(ctx.ScriptReadWord())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Bundle != nil {
		ctx.setStringVar(strVar, ctx.Env.Bundle.String(ptr))
	}
	return false
}

func (ctx *ScriptContext) cmdBufferBoxName() bool {
	strVar := ctx.ScriptReadByte()
	boxID := int(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Storage != nil && boxID < len(ctx.Env.Storage.BoxNames) {
		ctx.setStringVar(strVar, ctx.Env.Storage.BoxNames[boxID])
	}
	return false
}

func (ctx *ScriptContext) cmdBufferTrainerClassName() bool {
	strVar := ctx.ScriptReadByte()
	tid := constants.TrainerID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Snapshot != nil {
		ctx.setStringVar(strVar, ctx.Env.Snapshot.GetTrainerClassNameFromID(tid, catalog.TrainerLookupContext{}))
	}
	return false
}

func (ctx *ScriptContext) cmdBufferTrainerName() bool {
	strVar := ctx.ScriptReadByte()
	tid := constants.TrainerID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Snapshot != nil {
		ctx.setStringVar(strVar, ctx.Env.Snapshot.GetTrainerNameFromID(tid, catalog.TrainerLookupContext{}))
	}
	return false
}

func (ctx *ScriptContext) cmdBufferContestName() bool {
	strVar := ctx.ScriptReadByte()
	cat := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.setStringVar(strVar, fmt.Sprintf("CONTEST_%d", cat))
	return false
}

// --- Menús y concursos ---

func (ctx *ScriptContext) cmdYesNoBox() bool {
	left := ctx.ScriptReadByte()
	top := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	return ctx.ScriptMenuYesNo(left, top)
}

func (ctx *ScriptContext) cmdMultichoice() bool {
	left := ctx.ScriptReadByte()
	top := ctx.ScriptReadByte()
	id := constants.MultichoiceID(ctx.ScriptReadByte())
	ignoreB := ctx.ScriptReadByte() != 0
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	return ctx.ScriptMenuMultichoice(left, top, id, ignoreB, 0)
}

func (ctx *ScriptContext) cmdMultichoiceDefault() bool {
	left := ctx.ScriptReadByte()
	top := ctx.ScriptReadByte()
	id := constants.MultichoiceID(ctx.ScriptReadByte())
	defChoice := ctx.ScriptReadByte()
	ignoreB := ctx.ScriptReadByte() != 0
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	return ctx.ScriptMenuMultichoice(left, top, id, ignoreB, defChoice)
}

func (ctx *ScriptContext) cmdMultichoiceGrid() bool {
	left := ctx.ScriptReadByte()
	top := ctx.ScriptReadByte()
	id := constants.MultichoiceID(ctx.ScriptReadByte())
	cols := ctx.ScriptReadByte()
	ignoreB := ctx.ScriptReadByte() != 0
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	return ctx.ScriptMenuMultichoiceGrid(left, top, id, ignoreB, cols)
}

func (ctx *ScriptContext) cmdDynMultichoice() bool {
	left := uint8(ctx.varGet(ctx.ScriptReadHalfword()))
	top := uint8(ctx.varGet(ctx.ScriptReadHalfword()))
	ignoreB := ctx.ScriptReadByte() != 0
	_ = ctx.ScriptReadByte() // maxBeforeScroll
	shouldSort := ctx.ScriptReadByte() != 0
	initialSel := ctx.varGet(ctx.ScriptReadHalfword())
	callbackSet := ctx.ScriptReadByte()
	argc := int(ctx.ScriptReadByte())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}

	var items []DynamicMultichoiceItem
	if argc == 1 && ctx.ScriptPeekWord() == PtrNull {
		// Modo dynmultistack: consumir elementos de la pila dinámica
		_ = ctx.ScriptReadWord()
		if ctx.Env != nil {
			items = append([]DynamicMultichoiceItem(nil), ctx.Env.Menus.DynStack.Elements...)
			ctx.Env.Menus.DynStack.Clear()
		}
	} else {
		items = make([]DynamicMultichoiceItem, argc)
		for i := 0; i < argc; i++ {
			ptr := ctx.ScriptReadWord()
			label := ""
			if ctx.Env != nil && ctx.Env.Bundle != nil {
				label = ctx.Env.Bundle.String(ptr)
			}
			items[i] = DynamicMultichoiceItem{Name: label, ID: uint16(i)}
		}
	}
	return ctx.ScriptMenuMultichoiceDynamic(left, top, items, ignoreB, shouldSort, initialSel, callbackSet)
}

func (ctx *ScriptContext) cmdDynMultiPush() bool {
	strPtr := ctx.ScriptReadWord()
	id := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	label := ""
	if ctx.Env != nil && ctx.Env.Bundle != nil {
		label = ctx.Env.Bundle.String(strPtr)
	}
	if ctx.Env != nil {
		ctx.Env.Menus.DynStack.Push(DynamicMultichoiceItem{Name: label, ID: id})
	}
	return false
}

func (ctx *ScriptContext) cmdAddElevMenuItem() bool {
	_ = ctx.ScriptReadByte()
	textID := ctx.ScriptReadHalfword()
	itemID := ctx.ScriptReadHalfword()
	_ = ctx.ScriptReadHalfword()
	if ctx.Env != nil {
		ctx.Env.Menus.ElevatorItems = append(ctx.Env.Menus.ElevatorItems, DynamicMultichoiceItem{
			Name: fmt.Sprintf("FLOOR_%d", textID),
			ID:   itemID,
		})
	}
	return false
}

func (ctx *ScriptContext) cmdShowElevMenu() bool {
	if ctx.Env == nil {
		return false
	}
	items := ctx.Env.Menus.ElevatorItems
	ctx.Env.Menus.ElevatorItems = nil
	ok := ctx.ScriptMenuMultichoiceDynamic(0, 0, items, false, false, 0, uint8(constants.DynMultichoiceCBNone))
	if ok && ctx.PendingPrompt != nil {
		ctx.PendingPrompt.IsElevator = true
	}
	return ok
}

func (ctx *ScriptContext) cmdDrawBox() bool {
	left := int16(ctx.ScriptReadByte())
	top := int16(ctx.ScriptReadByte())
	right := uint16(ctx.ScriptReadByte())
	bottom := uint16(ctx.ScriptReadByte())
	ctx.emit(ScriptOutputEvent{Kind: EventDrawBox, X: left, Y: top, ID: right, Aux: bottom})
	return false
}

func (ctx *ScriptContext) cmdEraseBox() bool {
	ctx.emit(ScriptOutputEvent{Kind: EventEraseBox})
	return false
}

func (ctx *ScriptContext) cmdShowMonPic() bool {
	species := constants.SpeciesID(ctx.varGet(ctx.ScriptReadHalfword()))
	x := ctx.ScriptReadByte()
	y := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.ShowPokemonPic(species, x, y)
	return false
}

func (ctx *ScriptContext) cmdHideMonPic() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.HidePokemonPic()
	return false
}

func (ctx *ScriptContext) cmdShowContestPainting() bool {
	winnerID := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventShowContestPainting, ID: uint16(winnerID)})
	return false
}

func (ctx *ScriptContext) cmdChooseContestMon() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitChooseMon)
	return true
}

func (ctx *ScriptContext) cmdStartContest() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitState)
	return true
}

func (ctx *ScriptContext) cmdShowContestResults() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitState)
	return true
}

func (ctx *ScriptContext) cmdContestLinkTransfer() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitState)
	return true
}
