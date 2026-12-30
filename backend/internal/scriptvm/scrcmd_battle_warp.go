// PBH Ref: src/scrcmd.c (warps, mensajes/diálogos, batallas de entrenador y salvajes, Poké Mart y tragaperras)
// --- cuidado revisar por ser implementacion de IA
package scriptvm

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/setup"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// --- Warps ---

func (ctx *ScriptContext) readWarpArgs() (mapGroup, mapNum int8, warpID constants.WarpID, x, y int16) {
	mapGroup = int8(ctx.ScriptReadByte())
	mapNum = int8(ctx.ScriptReadByte())
	warpID = constants.WarpID(int8(ctx.ScriptReadByte()))
	x = int16(ctx.varGet(ctx.ScriptReadHalfword()))
	y = int16(ctx.varGet(ctx.ScriptReadHalfword()))
	return
}

func (ctx *ScriptContext) cmdWarp(_ bool) bool {
	mg, mn, wid, x, y := ctx.readWarpArgs()
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetWarpDestination(mg, mn, wid, x, y)
	}
	ctx.emit(ScriptOutputEvent{
		Kind: EventWarp,
		ID:   (uint16(uint8(mg)) << 8) | uint16(uint8(mn)),
		Aux:  uint16(wid),
		X:    x,
		Y:    y,
	})
	ctx.Pause(WaitWarp)
	return true
}

func (ctx *ScriptContext) cmdWarpHole() bool {
	mg := int8(ctx.ScriptReadByte())
	mn := int8(ctx.ScriptReadByte())
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	var x, y int16
	if ctx.Env != nil && ctx.Env.Movement != nil {
		px, py := ctx.Env.Movement.PlayerGetDestCoords()
		x, y = px, py
		ctx.Env.Movement.SetWarpDestination(mg, mn, constants.WarpIDNone, x, y)
	}
	warpNone := constants.WarpIDNone
	ctx.emit(ScriptOutputEvent{
		Kind:  EventWarp,
		ID:    (uint16(uint8(mg)) << 8) | uint16(uint8(mn)),
		Aux:   uint16(uint8(warpNone)),
		X:     x,
		Y:     y,
		Flags: 1, // hole
	})
	ctx.Pause(WaitWarp)
	return true
}

func (ctx *ScriptContext) cmdSetWarp() bool {
	mg, mn, wid, x, y := ctx.readWarpArgs()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetWarpDestination(mg, mn, wid, x, y)
	}
	return false
}

func (ctx *ScriptContext) cmdSetDynamicWarp() bool {
	mg, mn, wid, x, y := ctx.readWarpArgs()
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetDynamicWarpWithCoords(mg, mn, wid, x, y)
	}
	return false
}

func (ctx *ScriptContext) cmdSetDiveWarp() bool {
	mg, mn, wid, x, y := ctx.readWarpArgs()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetFixedDiveWarp(mg, mn, wid, x, y)
	}
	return false
}

func (ctx *ScriptContext) cmdSetHoleWarp() bool {
	mg, mn, wid, x, y := ctx.readWarpArgs()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetFixedHoleWarp(mg, mn, wid, x, y)
	}
	return false
}

func (ctx *ScriptContext) cmdSetEscapeWarp() bool {
	mg, mn, wid, x, y := ctx.readWarpArgs()
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetEscapeWarp(mg, mn, wid, x, y)
	}
	return false
}

// --- Mensajes y diálogos ---

func (ctx *ScriptContext) resolveMsgPtr(ptr uint32) (uint32, string) {
	if ptr == PtrNull {
		ptr = ctx.Data[0]
	}
	if ctx.Env != nil && ctx.Env.Bundle != nil {
		return ptr, ctx.Env.Bundle.String(ptr)
	}
	return ptr, ""
}

func (ctx *ScriptContext) cmdMessage(kind ScriptEventKind) bool {
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	resolvedPtr, text := ctx.resolveMsgPtr(ptr)
	ctx.emit(ScriptOutputEvent{Kind: kind, Text: text, TextPtr: resolvedPtr})
	return false
}

func (ctx *ScriptContext) cmdVMessage() bool {
	ptr := ctx.resolveVirtualPtr(ctx.ScriptReadWord())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	resolvedPtr, text := ctx.resolveMsgPtr(ptr)
	ctx.emit(ScriptOutputEvent{Kind: EventMessage, Text: text, TextPtr: resolvedPtr})
	return false
}

func (ctx *ScriptContext) cmdBrailleMessage() bool {
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	resolvedPtr, text := ctx.resolveMsgPtr(ptr)
	ctx.emit(ScriptOutputEvent{Kind: EventBrailleMessage, Text: text, TextPtr: resolvedPtr})
	return false
}

func (ctx *ScriptContext) cmdCloseBrailleMessage() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventCloseBraille})
	return false
}

func (ctx *ScriptContext) cmdGetBrailleStringWidth() bool {
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	_, text := ctx.resolveMsgPtr(ptr)
	if ws := ctx.world(); ws != nil {
		ws.SpecialVar0x8004 = uint16(len(text) * 8)
	}
	return false
}

func (ctx *ScriptContext) cmdWaitMessage() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitMessage)
	return true
}

func (ctx *ScriptContext) cmdCloseMessage() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventCloseMessage})
	return false
}

func (ctx *ScriptContext) cmdWaitButtonPress() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitButtonPress)
	return true
}

func (ctx *ScriptContext) cmdPokenavCall() bool {
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	resolvedPtr, text := ctx.resolveMsgPtr(ptr)
	ctx.emit(ScriptOutputEvent{Kind: EventPokenavCall, Text: text, TextPtr: resolvedPtr})
	return false
}

func (ctx *ScriptContext) cmdTextColor() bool {
	color := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil {
		ctx.Env.ActiveTextColor = color
	}
	ctx.emit(ScriptOutputEvent{Kind: EventTextColor, ID: uint16(color)})
	return false
}

// --- Batallas de entrenador y salvajes ---

// cmdTrainerBattle lee la estructura inline de 40 bytes de macro `trainerbattle` en asm/macros/event.inc:735-757
// y redirige la ejecución igual que BattleSetup_ConfigureTrainerBattle en PBH.
func (ctx *ScriptContext) cmdTrainerBattle() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffTrainerBattle) {
		return true
	}
	flags := ctx.ScriptReadByte()
	localIDA := constants.LocalID(ctx.ScriptReadByte())
	opponentA := constants.TrainerID(ctx.ScriptReadHalfword())
	introPtrA := ctx.ScriptReadWord()
	defeatPtrA := ctx.ScriptReadWord()
	retAddrA := ctx.ScriptReadWord()
	localIDB := constants.LocalID(ctx.ScriptReadByte())
	opponentB := constants.TrainerID(ctx.ScriptReadHalfword())
	introPtrB := ctx.ScriptReadWord()
	defeatPtrB := ctx.ScriptReadWord()
	retAddrB := ctx.ScriptReadWord()
	victoryPtr := ctx.ScriptReadWord()
	cannotBattlePtr := ctx.ScriptReadWord()
	rivalFlags := ctx.ScriptReadByte()

	isDouble := (flags & (1 << 0)) != 0
	isRematch := (flags & (1 << 1)) != 0
	playMusicA := (flags & (1 << 2)) != 0
	playMusicB := (flags & (1 << 3)) != 0
	mode := flags >> 4

	req := BattleRequest{
		IsTrainer:  true,
		IsDouble:   isDouble,
		IsRematch:  isRematch,
		Mode:       mode,
		OpponentA:  opponentA,
		OpponentB:  opponentB,
		LocalIDA:   localIDA,
		LocalIDB:   localIDB,
		RetAddrA:   retAddrA,
		RetAddrB:   retAddrB,
		RivalFlags: rivalFlags,
		PlayMusicA: playMusicA,
		PlayMusicB: playMusicB,
	}
	if ctx.Env != nil && ctx.Env.Bundle != nil {
		req.IntroTextA = ctx.Env.Bundle.String(introPtrA)
		req.DefeatTextA = ctx.Env.Bundle.String(defeatPtrA)
		req.IntroTextB = ctx.Env.Bundle.String(introPtrB)
		req.DefeatTextB = ctx.Env.Bundle.String(defeatPtrB)
		req.VictoryText = ctx.Env.Bundle.String(victoryPtr)
		req.CannotBattleTxt = ctx.Env.Bundle.String(cannotBattlePtr)
	}

	if ctx.Env != nil {
		ctx.Env.LastBattleRequest = &req
		ctx.Env.PendingTrainerID = opponentA
		ctx.Env.PendingPostBattleAddr = retAddrA
		ctx.Env.PendingBeatenText = req.DefeatTextA
	}

	// Si el entrenador ya fue vencido (y no es revancha lista ni NO_INTRO), continuar tras trainerbattle (comportamiento PBH).
	ws := ctx.world()
	alreadyDefeated := ws != nil && ws.TrainerFlagGet(opponentA)
	if isRematch && ctx.Env != nil && ctx.Env.Rematches != nil {
		if setup.IsFirstTrainerIDReadyForRematch(ctx.Env.Rematches, opponentA) {
			alreadyDefeated = false
		}
	}
	if alreadyDefeated && mode != uint8(constants.TrainerBattleSingleNoIntroText) {
		return false
	}

	// Comprobar si combate doble requiere 2 Pokémon usables
	if isDouble && ctx.Env != nil && ctx.Env.Party != nil {
		if ctx.Env.Party.GetMonsStateToDoubles(false) != constants.PlayerHasTwoUsableMons {
			ctx.emit(ScriptOutputEvent{Kind: EventMessage, Text: req.CannotBattleTxt})
			ctx.StopScript()
			return false
		}
	}

	if req.IntroTextA != "" && mode != uint8(constants.TrainerBattleSingleNoIntroText) {
		ctx.emit(ScriptOutputEvent{Kind: EventMessage, Text: req.IntroTextA})
	}
	ctx.emit(ScriptOutputEvent{Kind: EventStartBattle, ID: uint16(opponentA), Aux: uint16(opponentB), Flags: uint32(flags)})
	if ctx.Env != nil && ctx.Env.OnBattleRequest != nil {
		ctx.Env.OnBattleRequest(req)
	}
	ctx.Pause(WaitBattle)
	return true
}

func (ctx *ScriptContext) cmdDoTrainerBattle() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	var req BattleRequest
	if ctx.Env != nil && ctx.Env.LastBattleRequest != nil {
		req = *ctx.Env.LastBattleRequest
	} else {
		req.IsTrainer = true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventStartBattle, ID: uint16(req.OpponentA), Aux: uint16(req.OpponentB)})
	if ctx.Env != nil && ctx.Env.OnBattleRequest != nil {
		ctx.Env.OnBattleRequest(req)
	}
	ctx.Pause(WaitBattle)
	return true
}

func (ctx *ScriptContext) cmdGotoPostBattleScript() bool {
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.PendingPostBattleAddr != PtrNull {
		ctx.ScriptJump(ctx.Env.PendingPostBattleAddr)
	}
	return false
}

func (ctx *ScriptContext) cmdGotoBeatenScript() bool {
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.PendingPostBattleAddr != PtrNull {
		ctx.ScriptJump(ctx.Env.PendingPostBattleAddr)
	}
	return false
}

func (ctx *ScriptContext) cmdCheckTrainerFlag() bool {
	tid := constants.TrainerID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ws := ctx.world(); ws != nil && ws.TrainerFlagGet(tid) {
		ctx.ComparisonResult = 1
	} else {
		ctx.ComparisonResult = 0
	}
	return false
}

func (ctx *ScriptContext) cmdSetTrainerFlag() bool {
	tid := constants.TrainerID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ws := ctx.world(); ws != nil {
		ws.TrainerFlagSet(tid)
	}
	return false
}

func (ctx *ScriptContext) cmdClearTrainerFlag() bool {
	tid := constants.TrainerID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ws := ctx.world(); ws != nil {
		ws.TrainerFlagClear(tid)
	}
	return false
}

func (ctx *ScriptContext) cmdSelectApproachingTrainer() bool {
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.TrainerSee != nil && ctx.Env.Movement != nil {
		ts := ctx.Env.TrainerSee
		idx := int(ts.ApproachingTrainerID)
		if idx < int(ts.NumApproaching) {
			objID := ts.ApproachingTrainers[idx].ObjectEventID
			ctx.Env.Movement.SelectedObjectEvent = objID
			if ctx.Env.World != nil {
				ctx.Env.World.SpecialVarLastTalked = uint16(ctx.Env.Movement.ObjectEvents[objID].LocalID)
			}
		}
	}
	return false
}

func (ctx *ScriptContext) cmdLockForTrainer() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.FreezeObjectEvents()
	}
	return false
}

func (ctx *ScriptContext) cmdSetWildBattle() bool {
	sp1 := constants.SpeciesID(ctx.varGet(ctx.ScriptReadHalfword()))
	lv1 := ctx.ScriptReadByte()
	it1 := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	sp2 := constants.SpeciesID(ctx.varGet(ctx.ScriptReadHalfword()))
	lv2 := ctx.ScriptReadByte()
	it2 := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if sp2 != constants.SpeciesNone {
		ctx.CreateScriptedDoubleWildMon(sp1, lv1, it1, sp2, lv2, it2)
	} else {
		ctx.CreateScriptedWildMon(sp1, lv1, it1)
	}
	return false
}

func (ctx *ScriptContext) cmdDoWildBattle() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	req := BattleRequest{IsTrainer: false}
	if ctx.Env != nil && ctx.Env.EnemyParty[1].Box.HasSpecies {
		req.IsDouble = true
	}
	if ctx.Env != nil {
		ctx.Env.LastBattleRequest = &req
		if ctx.Env.OnBattleRequest != nil {
			ctx.Env.OnBattleRequest(req)
		}
	}
	ctx.emit(ScriptOutputEvent{Kind: EventStartBattle, Flags: boolToU32(req.IsDouble)})
	ctx.Pause(WaitBattle)
	return true
}

func (ctx *ScriptContext) cmdPokemart(martType uint8) bool {
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ev := ScriptOutputEvent{Kind: EventOpenPokemart, Aux: uint16(martType)}
	if ctx.Env != nil && ctx.Env.Bundle != nil {
		raw := ctx.Env.Bundle.ReadU16List(ptr)
		if martType == 0 {
			ev.Items = make([]constants.Item, len(raw))
			for i, v := range raw {
				ev.Items[i] = constants.Item(v)
			}
		} else {
			ev.Decorations = make([]constants.DecorationID, len(raw))
			for i, v := range raw {
				ev.Decorations[i] = constants.DecorationID(v)
			}
		}
	}
	ctx.emit(ev)
	ctx.Pause(WaitShop)
	return true
}

func (ctx *ScriptContext) cmdPlaySlotMachine() bool {
	machineID := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventFieldEffect, ID: machineID, Flags: 0x534C4F54}) // "SLOT"
	ctx.Pause(WaitState)
	return true
}

func boolToU32(v bool) uint32 {
	if v {
		return 1
	}
	return 0
}
