// PBH Ref: src/scrcmd.c (despacho de 231 opcodes + control de flujo, variables, flags, comparaciones, special y native)
// --- cuidado revisar por ser implementacion de IA
package scriptvm

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// scriptConditionTable replica sScriptConditionTable[6][3] de src/scrcmd.c:93-102.
// Filas: 0:<, 1:=, 2:>, 3:<=, 4:>=, 5:!=. Columnas: comparisonResult (0:<, 1:=, 2:>).
var scriptConditionTable = [6][3]bool{
	{true, false, false}, // <
	{false, true, false}, // =
	{false, false, true}, // >
	{true, true, false},  // <=
	{false, true, true},  // >=
	{true, false, true},  // !=
}

func evalScriptCondition(cond, cmp uint8) bool {
	if int(cond) >= len(scriptConditionTable) || int(cmp) >= 3 {
		return false
	}
	return scriptConditionTable[cond][cmp]
}

func compareU16(a, b uint16) uint8 {
	if a < b {
		return 0
	}
	if a == b {
		return 1
	}
	return 2
}

// execOpcode despacha los 231 opcodes de bytecode (0x00..0xE6) de data/script_cmd_table.inc.
// Devuelve true si el comando cede el control (wait/yield).
func (ctx *ScriptContext) execOpcode(op constants.ScriptOpcode) bool {
	switch op {
	// --- Flujo y control (scrcmd_flow.go) ---
	case constants.ScrOpNop, constants.ScrOpNop1,
		constants.ScrOpGivemon, // En PBH data/script_cmd_table.inc apunta a ScrCmd_nop1 (macro givemon usa callnative ScrCmd_createmon)
		constants.ScrOpLoadhelp, constants.ScrOpUnloadhelp,
		constants.ScrOpSignmsg, constants.ScrOpNormalmsg, constants.ScrOpComparehiddenvar:
		return ctx.RequestEffects(ScreffV1)
	case constants.ScrOpEnd:
		return ctx.cmdEnd()
	case constants.ScrOpReturn:
		return ctx.cmdReturn()
	case constants.ScrOpCall:
		return ctx.cmdCall()
	case constants.ScrOpGoto:
		return ctx.cmdGoto()
	case constants.ScrOpGotoIf:
		return ctx.cmdGotoIf()
	case constants.ScrOpCallIf:
		return ctx.cmdCallIf()
	case constants.ScrOpGotoStd:
		return ctx.cmdGotoStd()
	case constants.ScrOpCallStd:
		return ctx.cmdCallStd()
	case constants.ScrOpGotoStdIf:
		return ctx.cmdGotoStdIf()
	case constants.ScrOpCallStdIf:
		return ctx.cmdCallStdIf()
	case constants.ScrOpReturnram:
		return ctx.cmdReturnRam()
	case constants.ScrOpEndram:
		return ctx.cmdEndRam()
	case constants.ScrOpSetmysteryeventstatus:
		return ctx.cmdSetMysteryEventStatus()
	case constants.ScrOpLoadWord:
		return ctx.cmdLoadWord()
	case constants.ScrOpLoadByte:
		return ctx.cmdLoadByte()
	case constants.ScrOpSetptr:
		return ctx.cmdSetPtr()
	case constants.ScrOpLoadbytefromptr:
		return ctx.cmdLoadByteFromPtr()
	case constants.ScrOpSetptrbyte:
		return ctx.cmdSetPtrByte()
	case constants.ScrOpCopylocal:
		return ctx.cmdCopyLocal()
	case constants.ScrOpCopybyte:
		return ctx.cmdCopyByte()
	case constants.ScrOpSetvar:
		return ctx.cmdSetVar()
	case constants.ScrOpAddvar:
		return ctx.cmdAddVar()
	case constants.ScrOpSubvar:
		return ctx.cmdSubVar()
	case constants.ScrOpCopyvar:
		return ctx.cmdCopyVar()
	case constants.ScrOpSetorcopyvar:
		return ctx.cmdSetOrCopyVar()
	case constants.ScrOpCompareLocalToLocal:
		return ctx.cmdCompareLocalToLocal()
	case constants.ScrOpCompareLocalToValue:
		return ctx.cmdCompareLocalToValue()
	case constants.ScrOpCompareLocalToPtr:
		return ctx.cmdCompareLocalToPtr()
	case constants.ScrOpComparePtrToLocal:
		return ctx.cmdComparePtrToLocal()
	case constants.ScrOpComparePtrToValue:
		return ctx.cmdComparePtrToValue()
	case constants.ScrOpComparePtrToPtr:
		return ctx.cmdComparePtrToPtr()
	case constants.ScrOpCompareVarToValue:
		return ctx.cmdCompareVarToValue()
	case constants.ScrOpCompareVarToVar:
		return ctx.cmdCompareVarToVar()
	case constants.ScrOpCallnative:
		return ctx.cmdCallNative()
	case constants.ScrOpGotonative:
		return ctx.cmdGotoNative()
	case constants.ScrOpSpecial:
		return ctx.cmdSpecial()
	case constants.ScrOpSpecialvar:
		return ctx.cmdSpecialVar()
	case constants.ScrOpWaitstate:
		return ctx.cmdWaitState()
	case constants.ScrOpDelay:
		return ctx.cmdDelay()
	case constants.ScrOpSetflag:
		return ctx.cmdSetFlag()
	case constants.ScrOpClearflag:
		return ctx.cmdClearFlag()
	case constants.ScrOpCheckflag:
		return ctx.cmdCheckFlag()
	case constants.ScrOpRandom:
		return ctx.cmdRandom()
	case constants.ScrOpIncrementgamestat:
		return ctx.cmdIncrementGameStat()
	case constants.ScrOpCheckplayergender:
		return ctx.cmdCheckPlayerGender()
	case constants.ScrOpLockall:
		return ctx.cmdLockAll()
	case constants.ScrOpLock:
		return ctx.cmdLock()
	case constants.ScrOpReleaseall:
		return ctx.cmdReleaseAll()
	case constants.ScrOpRelease:
		return ctx.cmdRelease()
	case constants.ScrOpSetvaddress:
		return ctx.cmdSetVAddress()
	case constants.ScrOpVgoto:
		return ctx.cmdVGoto()
	case constants.ScrOpVcall:
		return ctx.cmdVCall()
	case constants.ScrOpVgotoIf:
		return ctx.cmdVGotoIf()
	case constants.ScrOpVcallIf:
		return ctx.cmdVCallIf()
	case constants.ScrOpTrywondercardscript:
		return ctx.cmdTryWonderCardScript()

	// --- Mundo, objetos, clima, tiempo, audio, puertas, bayas, bases (scrcmd_world.go) ---
	case constants.ScrOpInitclock:
		return ctx.cmdInitClock()
	case constants.ScrOpDotimebasedevents:
		return ctx.cmdDoTimeBasedEvents()
	case constants.ScrOpGettime:
		return ctx.cmdGetTime()
	case constants.ScrOpPlayse:
		return ctx.cmdPlaySE()
	case constants.ScrOpWaitse:
		return ctx.cmdWaitSE()
	case constants.ScrOpPlayfanfare:
		return ctx.cmdPlayFanfare()
	case constants.ScrOpWaitfanfare:
		return ctx.cmdWaitFanfare()
	case constants.ScrOpPlaybgm:
		return ctx.cmdPlayBGM()
	case constants.ScrOpSavebgm:
		return ctx.cmdSaveBGM()
	case constants.ScrOpFadedefaultbgm:
		return ctx.cmdFadeDefaultBGM()
	case constants.ScrOpFadenewbgm:
		return ctx.cmdFadeNewBGM()
	case constants.ScrOpFadeoutbgm:
		return ctx.cmdFadeOutBGM()
	case constants.ScrOpFadeinbgm:
		return ctx.cmdFadeInBGM()
	case constants.ScrOpGetplayerxy:
		return ctx.cmdGetPlayerXY()
	case constants.ScrOpAdddecoration:
		return ctx.cmdAddDecoration()
	case constants.ScrOpRemovedecoration:
		return ctx.cmdRemoveDecoration()
	case constants.ScrOpCheckdecor:
		return ctx.cmdCheckDecor()
	case constants.ScrOpCheckdecorspace:
		return ctx.cmdCheckDecorSpace()
	case constants.ScrOpApplymovement:
		return ctx.cmdApplyMovement(false)
	case constants.ScrOpApplymovementat:
		return ctx.cmdApplyMovement(true)
	case constants.ScrOpWaitmovement:
		return ctx.cmdWaitMovement(false)
	case constants.ScrOpWaitmovementat:
		return ctx.cmdWaitMovement(true)
	case constants.ScrOpRemoveobject:
		return ctx.cmdRemoveObject(false)
	case constants.ScrOpRemoveobjectat:
		return ctx.cmdRemoveObject(true)
	case constants.ScrOpAddobject:
		return ctx.cmdAddObject(false)
	case constants.ScrOpAddobjectat:
		return ctx.cmdAddObject(true)
	case constants.ScrOpSetobjectxy:
		return ctx.cmdSetObjectXY()
	case constants.ScrOpShowobjectat:
		return ctx.cmdShowObjectAt()
	case constants.ScrOpHideobjectat:
		return ctx.cmdHideObjectAt()
	case constants.ScrOpFaceplayer:
		return ctx.cmdFacePlayer()
	case constants.ScrOpTurnobject:
		return ctx.cmdTurnObject()
	case constants.ScrOpSetobjectxyperm:
		return ctx.cmdSetObjectXYPerm()
	case constants.ScrOpCopyobjectxytoperm:
		return ctx.cmdCopyObjectXYToPerm()
	case constants.ScrOpSetobjectmovementtype:
		return ctx.cmdSetObjectMovementType()
	case constants.ScrOpSetobjectsubpriority:
		return ctx.cmdSetObjectSubpriority()
	case constants.ScrOpResetobjectsubpriority:
		return ctx.cmdResetObjectSubpriority()
	case constants.ScrOpCreatevobject:
		return ctx.cmdCreateVObject()
	case constants.ScrOpTurnvobject:
		return ctx.cmdTurnVObject()
	case constants.ScrOpSetberrytree:
		return ctx.cmdSetBerryTree()
	case constants.ScrOpGetpokenewsactive:
		return ctx.cmdGetPokeNewsActive()
	case constants.ScrOpFadescreen:
		return ctx.cmdFadeScreen()
	case constants.ScrOpFadescreenspeed:
		return ctx.cmdFadeScreenSpeed()
	case constants.ScrOpFadescreenswapbuffers:
		return ctx.cmdFadeScreenSwapBuffers()
	case constants.ScrOpSetflashlevel:
		return ctx.cmdSetFlashLevel()
	case constants.ScrOpAnimateflash:
		return ctx.cmdAnimateFlash()
	case constants.ScrOpDofieldeffect:
		return ctx.cmdDoFieldEffect()
	case constants.ScrOpSetfieldeffectargument:
		return ctx.cmdSetFieldEffectArgument()
	case constants.ScrOpWaitfieldeffect:
		return ctx.cmdWaitFieldEffect()
	case constants.ScrOpSetrespawn:
		return ctx.cmdSetRespawn()
	case constants.ScrOpPlaymoncry:
		return ctx.cmdPlayMonCry()
	case constants.ScrOpWaitmoncry:
		return ctx.cmdWaitMonCry()
	case constants.ScrOpSetmetatile:
		return ctx.cmdSetMetatile()
	case constants.ScrOpResetweather:
		return ctx.cmdResetWeather()
	case constants.ScrOpSetweather:
		return ctx.cmdSetWeather()
	case constants.ScrOpDoweather:
		return ctx.cmdDoWeather()
	case constants.ScrOpSetstepcallback:
		return ctx.cmdSetStepCallback()
	case constants.ScrOpSetmaplayoutindex:
		return ctx.cmdSetMapLayoutIndex()
	case constants.ScrOpOpendoor:
		return ctx.cmdOpenDoor()
	case constants.ScrOpClosedoor:
		return ctx.cmdCloseDoor()
	case constants.ScrOpWaitdooranim:
		return ctx.cmdWaitDoorAnim()
	case constants.ScrOpSetdooropen:
		return ctx.cmdSetDoorOpen()
	case constants.ScrOpSetdoorclosed:
		return ctx.cmdSetDoorClosed()
	case constants.ScrOpSetworldmapflag:
		return ctx.cmdSetWorldMapFlag()
	case constants.ScrOpMoverotatingtileobjects:
		return ctx.cmdMoveRotatingTileObjects()
	case constants.ScrOpTurnrotatingtileobjects:
		return ctx.cmdTurnRotatingTileObjects()
	case constants.ScrOpInitrotatingtilepuzzle:
		return ctx.cmdInitRotatingTilePuzzle()
	case constants.ScrOpFreerotatingtilepuzzle:
		return ctx.cmdFreeRotatingTilePuzzle()
	case constants.ScrOpHidefollower:
		return ctx.cmdHideFollower()

	// --- Equipo, mochila, dinero, fichas, buffers, menús (scrcmd_party_items.go) ---
	case constants.ScrOpGetpartysize:
		return ctx.cmdGetPartySize()
	case constants.ScrOpAdditem:
		return ctx.cmdAddItem()
	case constants.ScrOpRemoveitem:
		return ctx.cmdRemoveItem()
	case constants.ScrOpCheckitemspace:
		return ctx.cmdCheckItemSpace()
	case constants.ScrOpCheckitem:
		return ctx.cmdCheckItem()
	case constants.ScrOpCheckitemtype:
		return ctx.cmdCheckItemType()
	case constants.ScrOpAddpcitem:
		return ctx.cmdAddPCItem()
	case constants.ScrOpCheckpcitem:
		return ctx.cmdCheckPCItem()
	case constants.ScrOpGiveegg:
		return ctx.cmdGiveEgg()
	case constants.ScrOpSetmonmove:
		return ctx.cmdSetMonMove()
	case constants.ScrOpCheckfieldmove:
		return ctx.cmdCheckFieldMove()
	case constants.ScrOpSetmodernfatefulencounter:
		return ctx.cmdSetModernFatefulEncounter()
	case constants.ScrOpCheckmodernfatefulencounter:
		return ctx.cmdCheckModernFatefulEncounter()
	case constants.ScrOpSetmonmetlocation:
		return ctx.cmdSetMonMetLocation()
	case constants.ScrOpAddmoney:
		return ctx.cmdAddMoney()
	case constants.ScrOpRemovemoney:
		return ctx.cmdRemoveMoney()
	case constants.ScrOpCheckmoney:
		return ctx.cmdCheckMoney()
	case constants.ScrOpShowmoneybox:
		return ctx.cmdShowMoneyBox()
	case constants.ScrOpHidemoneybox:
		return ctx.cmdHideMoneyBox()
	case constants.ScrOpUpdatemoneybox:
		return ctx.cmdUpdateMoneyBox()
	case constants.ScrOpCheckcoins:
		return ctx.cmdCheckCoins()
	case constants.ScrOpAddcoins:
		return ctx.cmdAddCoins()
	case constants.ScrOpRemovecoins:
		return ctx.cmdRemoveCoins()
	case constants.ScrOpShowcoinsbox:
		return ctx.cmdShowCoinsBox()
	case constants.ScrOpHidecoinsbox:
		return ctx.cmdHideCoinsBox()
	case constants.ScrOpUpdatecoinsbox:
		return ctx.cmdUpdateCoinsBox()
	case constants.ScrOpBufferspeciesname:
		return ctx.cmdBufferSpeciesName()
	case constants.ScrOpBufferleadmonspeciesname:
		return ctx.cmdBufferLeadMonSpeciesName()
	case constants.ScrOpBufferpartymonnick:
		return ctx.cmdBufferPartyMonNick()
	case constants.ScrOpBufferitemname:
		return ctx.cmdBufferItemName()
	case constants.ScrOpBufferitemnameplural:
		return ctx.cmdBufferItemNamePlural()
	case constants.ScrOpBufferdecorationname:
		return ctx.cmdBufferDecorationName()
	case constants.ScrOpBuffermovename:
		return ctx.cmdBufferMoveName()
	case constants.ScrOpBuffernumberstring:
		return ctx.cmdBufferNumberString()
	case constants.ScrOpBufferstdstring:
		return ctx.cmdBufferStdString()
	case constants.ScrOpBufferstring:
		return ctx.cmdBufferString()
	case constants.ScrOpVbuffermessage:
		return ctx.cmdVBufferMessage()
	case constants.ScrOpVbufferstring:
		return ctx.cmdVBufferString()
	case constants.ScrOpBufferboxname:
		return ctx.cmdBufferBoxName()
	case constants.ScrOpBuffertrainerclassname:
		return ctx.cmdBufferTrainerClassName()
	case constants.ScrOpBuffertrainername:
		return ctx.cmdBufferTrainerName()
	case constants.ScrOpBuffercontestname:
		return ctx.cmdBufferContestName()
	case constants.ScrOpYesnobox:
		return ctx.cmdYesNoBox()
	case constants.ScrOpMultichoice:
		return ctx.cmdMultichoice()
	case constants.ScrOpMultichoicedefault:
		return ctx.cmdMultichoiceDefault()
	case constants.ScrOpMultichoicegrid:
		return ctx.cmdMultichoiceGrid()
	case constants.ScrOpDynmultichoice:
		return ctx.cmdDynMultichoice()
	case constants.ScrOpDynmultipush:
		return ctx.cmdDynMultiPush()
	case constants.ScrOpAddelevmenuitem:
		return ctx.cmdAddElevMenuItem()
	case constants.ScrOpShowelevmenu:
		return ctx.cmdShowElevMenu()
	case constants.ScrOpDrawbox:
		return ctx.cmdDrawBox()
	case constants.ScrOpErasebox:
		return ctx.cmdEraseBox()
	case constants.ScrOpDrawboxtext:
		return false
	case constants.ScrOpShowmonpic:
		return ctx.cmdShowMonPic()
	case constants.ScrOpHidemonpic:
		return ctx.cmdHideMonPic()
	case constants.ScrOpShowcontestpainting:
		return ctx.cmdShowContestPainting()
	case constants.ScrOpChoosecontestmon:
		return ctx.cmdChooseContestMon()
	case constants.ScrOpStartcontest:
		return ctx.cmdStartContest()
	case constants.ScrOpShowcontestresults:
		return ctx.cmdShowContestResults()
	case constants.ScrOpContestlinktransfer:
		return ctx.cmdContestLinkTransfer()

	// --- Warps, diálogos, batallas, tiendas, tragaperras (scrcmd_battle_warp.go) ---
	case constants.ScrOpWarp:
		return ctx.cmdWarp(false)
	case constants.ScrOpWarpsilent:
		return ctx.cmdWarp(false)
	case constants.ScrOpWarpdoor:
		return ctx.cmdWarp(false)
	case constants.ScrOpWarphole:
		return ctx.cmdWarpHole()
	case constants.ScrOpWarpteleport:
		return ctx.cmdWarp(false)
	case constants.ScrOpWarpmossdeepgym:
		return ctx.cmdWarp(false)
	case constants.ScrOpWarpspinenter:
		return ctx.cmdWarp(false)
	case constants.ScrOpWarpwhitefade:
		return ctx.cmdWarp(false)
	case constants.ScrOpSetwarp:
		return ctx.cmdSetWarp()
	case constants.ScrOpSetdynamicwarp:
		return ctx.cmdSetDynamicWarp()
	case constants.ScrOpSetdivewarp:
		return ctx.cmdSetDiveWarp()
	case constants.ScrOpSetholewarp:
		return ctx.cmdSetHoleWarp()
	case constants.ScrOpSetescapewarp:
		return ctx.cmdSetEscapeWarp()
	case constants.ScrOpMessage:
		return ctx.cmdMessage(EventMessage)
	case constants.ScrOpMessageautoscroll:
		return ctx.cmdMessage(EventMessageAutoscroll)
	case constants.ScrOpMessageinstant:
		return ctx.cmdMessage(EventMessageInstant)
	case constants.ScrOpVmessage:
		return ctx.cmdVMessage()
	case constants.ScrOpBraillemessage:
		return ctx.cmdBrailleMessage()
	case constants.ScrOpClosebraillemessage:
		return ctx.cmdCloseBrailleMessage()
	case constants.ScrOpGetbraillestringwidth:
		return ctx.cmdGetBrailleStringWidth()
	case constants.ScrOpWaitmessage:
		return ctx.cmdWaitMessage()
	case constants.ScrOpClosemessage:
		return ctx.cmdCloseMessage()
	case constants.ScrOpWaitbuttonpress:
		return ctx.cmdWaitButtonPress()
	case constants.ScrOpPokenavcall:
		return ctx.cmdPokenavCall()
	case constants.ScrOpTextcolor:
		return ctx.cmdTextColor()
	case constants.ScrOpTrainerbattle:
		return ctx.cmdTrainerBattle()
	case constants.ScrOpDotrainerbattle:
		return ctx.cmdDoTrainerBattle()
	case constants.ScrOpGotopostbattlescript:
		return ctx.cmdGotoPostBattleScript()
	case constants.ScrOpGotobeatenscript:
		return ctx.cmdGotoBeatenScript()
	case constants.ScrOpChecktrainerflag:
		return ctx.cmdCheckTrainerFlag()
	case constants.ScrOpSettrainerflag:
		return ctx.cmdSetTrainerFlag()
	case constants.ScrOpCleartrainerflag:
		return ctx.cmdClearTrainerFlag()
	case constants.ScrOpSelectapproachingtrainer:
		return ctx.cmdSelectApproachingTrainer()
	case constants.ScrOpLockfortrainer:
		return ctx.cmdLockForTrainer()
	case constants.ScrOpSetwildbattle:
		return ctx.cmdSetWildBattle()
	case constants.ScrOpDowildbattle:
		return ctx.cmdDoWildBattle()
	case constants.ScrOpPokemart:
		return ctx.cmdPokemart(0)
	case constants.ScrOpPokemartdecoration:
		return ctx.cmdPokemart(1)
	case constants.ScrOpPokemartdecoration2:
		return ctx.cmdPokemart(2)
	case constants.ScrOpPlayslotmachine:
		return ctx.cmdPlaySlotMachine()
	default:
		ctx.StopScript()
		return false
	}
}

// --- Implementación de comandos de flujo ---

func (ctx *ScriptContext) cmdEnd() bool {
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.StopScript()
	return false
}

func (ctx *ScriptContext) cmdReturn() bool {
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.ScriptReturn()
	if ctx.ScriptPtr == PtrNull {
		ctx.StopScript()
	}
	return false
}

func (ctx *ScriptContext) cmdCall() bool {
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.ScriptCall(ptr)
	return false
}

func (ctx *ScriptContext) cmdGoto() bool {
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.ScriptJump(ptr)
	return false
}

func (ctx *ScriptContext) cmdGotoIf() bool {
	cond := ctx.ScriptReadByte()
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if evalScriptCondition(cond, ctx.ComparisonResult) {
		ctx.ScriptJump(ptr)
	}
	return false
}

func (ctx *ScriptContext) cmdCallIf() bool {
	cond := ctx.ScriptReadByte()
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if evalScriptCondition(cond, ctx.ComparisonResult) {
		ctx.ScriptCall(ptr)
	}
	return false
}

func (ctx *ScriptContext) stdScriptAt(idx uint8) (uint32, bool) {
	if ctx.Env == nil || ctx.Env.Bundle == nil || int(idx) >= len(ctx.Env.Bundle.StdScripts) {
		return PtrNull, false
	}
	return ctx.Env.Bundle.StdScripts[idx], true
}

func (ctx *ScriptContext) cmdGotoStd() bool {
	idx := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ptr, ok := ctx.stdScriptAt(idx); ok {
		ctx.ScriptJump(ptr)
	}
	return false
}

func (ctx *ScriptContext) cmdCallStd() bool {
	idx := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ptr, ok := ctx.stdScriptAt(idx); ok {
		ctx.ScriptCall(ptr)
	}
	return false
}

func (ctx *ScriptContext) cmdGotoStdIf() bool {
	cond := ctx.ScriptReadByte()
	idx := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if evalScriptCondition(cond, ctx.ComparisonResult) {
		if ptr, ok := ctx.stdScriptAt(idx); ok {
			ctx.ScriptJump(ptr)
		}
	}
	return false
}

func (ctx *ScriptContext) cmdCallStdIf() bool {
	cond := ctx.ScriptReadByte()
	idx := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if evalScriptCondition(cond, ctx.ComparisonResult) {
		if ptr, ok := ctx.stdScriptAt(idx); ok {
			ctx.ScriptCall(ptr)
		}
	}
	return false
}

func (ctx *ScriptContext) cmdReturnRam() bool {
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.ActiveRamScript = nil
	ctx.ScriptPtr = ctx.RamScriptRetAddr
	if ctx.ScriptPtr == PtrNull {
		ctx.StopScript()
	}
	return false
}

func (ctx *ScriptContext) cmdEndRam() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil {
		ctx.Env.Ram.Clear()
	}
	ctx.StopScript()
	return false
}

func (ctx *ScriptContext) cmdSetMysteryEventStatus() bool {
	val := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil {
		ctx.Env.MysteryEventStatus = val
	}
	return false
}

func (ctx *ScriptContext) cmdLoadWord() bool {
	dst := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	val := ctx.ScriptReadWord()
	if int(dst) < len(ctx.Data) {
		ctx.Data[dst] = val
	}
	return false
}

func (ctx *ScriptContext) cmdLoadByte() bool {
	dst := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	val := ctx.ScriptReadByte()
	if int(dst) < len(ctx.Data) {
		ctx.Data[dst] = uint32(val)
	}
	return false
}

func (ctx *ScriptContext) cmdSetPtr() bool {
	_ = ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	_ = ctx.ScriptReadWord()
	return false
}

func (ctx *ScriptContext) cmdLoadByteFromPtr() bool {
	dst := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ptr := ctx.ScriptReadWord()
	if int(dst) < len(ctx.Data) {
		if ctx.Env != nil && ctx.Env.Bundle != nil && (ptr&PtrTagMask) == PtrTagBytecode {
			off := int(ptr & PtrPayloadMask)
			if off >= 0 && off < len(ctx.Env.Bundle.Bytecode) {
				ctx.Data[dst] = uint32(ctx.Env.Bundle.Bytecode[off])
			}
		}
	}
	return false
}

func (ctx *ScriptContext) cmdSetPtrByte() bool {
	_ = ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	_ = ctx.ScriptReadWord()
	return false
}

func (ctx *ScriptContext) cmdCopyLocal() bool {
	dst := ctx.ScriptReadByte()
	src := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if int(dst) < len(ctx.Data) && int(src) < len(ctx.Data) {
		ctx.Data[dst] = ctx.Data[src]
	}
	return false
}

func (ctx *ScriptContext) cmdCopyByte() bool {
	_ = ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	_ = ctx.ScriptReadWord()
	return false
}

func (ctx *ScriptContext) cmdSetVar() bool {
	varID := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1) || ctx.RequestWriteVar(constants.VarID(varID)) {
		return true
	}
	val := ctx.ScriptReadHalfword()
	ctx.varSet(varID, val)
	return false
}

func (ctx *ScriptContext) cmdAddVar() bool {
	varID := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1) || ctx.RequestWriteVar(constants.VarID(varID)) {
		return true
	}
	delta := ctx.varGet(ctx.ScriptReadHalfword())
	ctx.varSet(varID, ctx.varGet(varID)+delta)
	return false
}

func (ctx *ScriptContext) cmdSubVar() bool {
	varID := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1) || ctx.RequestWriteVar(constants.VarID(varID)) {
		return true
	}
	delta := ctx.varGet(ctx.ScriptReadHalfword())
	ctx.varSet(varID, ctx.varGet(varID)-delta)
	return false
}

func (ctx *ScriptContext) cmdCopyVar() bool {
	dst := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1) || ctx.RequestWriteVar(constants.VarID(dst)) {
		return true
	}
	src := ctx.ScriptReadHalfword()
	ctx.varSet(dst, ctx.varGet(src))
	return false
}

func (ctx *ScriptContext) cmdSetOrCopyVar() bool {
	dst := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1) || ctx.RequestWriteVar(constants.VarID(dst)) {
		return true
	}
	src := ctx.ScriptReadHalfword()
	ctx.varSet(dst, ctx.varGet(src))
	return false
}

func (ctx *ScriptContext) cmdCompareLocalToLocal() bool {
	a := ctx.ScriptReadByte()
	b := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	var va, vb uint8
	if int(a) < len(ctx.Data) {
		va = uint8(ctx.Data[a])
	}
	if int(b) < len(ctx.Data) {
		vb = uint8(ctx.Data[b])
	}
	ctx.ComparisonResult = compareU16(uint16(va), uint16(vb))
	return false
}

func (ctx *ScriptContext) cmdCompareLocalToValue() bool {
	a := ctx.ScriptReadByte()
	val := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	var va uint8
	if int(a) < len(ctx.Data) {
		va = uint8(ctx.Data[a])
	}
	ctx.ComparisonResult = compareU16(uint16(va), uint16(val))
	return false
}

func (ctx *ScriptContext) cmdCompareLocalToPtr() bool {
	a := ctx.ScriptReadByte()
	ptr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	var va, vb uint8
	if int(a) < len(ctx.Data) {
		va = uint8(ctx.Data[a])
	}
	if ctx.Env != nil && ctx.Env.Bundle != nil && (ptr&PtrTagMask) == PtrTagBytecode {
		off := int(ptr & PtrPayloadMask)
		if off >= 0 && off < len(ctx.Env.Bundle.Bytecode) {
			vb = ctx.Env.Bundle.Bytecode[off]
		}
	}
	ctx.ComparisonResult = compareU16(uint16(va), uint16(vb))
	return false
}

func (ctx *ScriptContext) cmdComparePtrToLocal() bool {
	ptr := ctx.ScriptReadWord()
	b := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	var va, vb uint8
	if ctx.Env != nil && ctx.Env.Bundle != nil && (ptr&PtrTagMask) == PtrTagBytecode {
		off := int(ptr & PtrPayloadMask)
		if off >= 0 && off < len(ctx.Env.Bundle.Bytecode) {
			va = ctx.Env.Bundle.Bytecode[off]
		}
	}
	if int(b) < len(ctx.Data) {
		vb = uint8(ctx.Data[b])
	}
	ctx.ComparisonResult = compareU16(uint16(va), uint16(vb))
	return false
}

func (ctx *ScriptContext) cmdComparePtrToValue() bool {
	ptr := ctx.ScriptReadWord()
	val := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	var va uint8
	if ctx.Env != nil && ctx.Env.Bundle != nil && (ptr&PtrTagMask) == PtrTagBytecode {
		off := int(ptr & PtrPayloadMask)
		if off >= 0 && off < len(ctx.Env.Bundle.Bytecode) {
			va = ctx.Env.Bundle.Bytecode[off]
		}
	}
	ctx.ComparisonResult = compareU16(uint16(va), uint16(val))
	return false
}

func (ctx *ScriptContext) cmdComparePtrToPtr() bool {
	p1 := ctx.ScriptReadWord()
	p2 := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	var v1, v2 uint8
	if ctx.Env != nil && ctx.Env.Bundle != nil {
		if (p1 & PtrTagMask) == PtrTagBytecode {
			if off := int(p1 & PtrPayloadMask); off >= 0 && off < len(ctx.Env.Bundle.Bytecode) {
				v1 = ctx.Env.Bundle.Bytecode[off]
			}
		}
		if (p2 & PtrTagMask) == PtrTagBytecode {
			if off := int(p2 & PtrPayloadMask); off >= 0 && off < len(ctx.Env.Bundle.Bytecode) {
				v2 = ctx.Env.Bundle.Bytecode[off]
			}
		}
	}
	ctx.ComparisonResult = compareU16(uint16(v1), uint16(v2))
	return false
}

func (ctx *ScriptContext) cmdCompareVarToValue() bool {
	v1 := ctx.varGet(ctx.ScriptReadHalfword())
	v2 := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.ComparisonResult = compareU16(v1, v2)
	return false
}

func (ctx *ScriptContext) cmdCompareVarToVar() bool {
	v1 := ctx.varGet(ctx.ScriptReadHalfword())
	v2 := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.ComparisonResult = compareU16(v1, v2)
	return false
}

func (ctx *ScriptContext) cmdCallNative() bool {
	rawPtr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.analyzingEffects && (rawPtr&PtrFlagRequestsEffects) == 0 {
		ctx.effectTriggered = true
		return true
	}
	nativeID := NativeID(rawPtr & PtrPayloadMask)
	ctx.WaitAfterCallNative = false
	if ctx.Env != nil && ctx.Env.Registry != nil {
		ctx.Env.Registry.CallNative(nativeID, ctx)
	}
	return ctx.WaitAfterCallNative
}

func (ctx *ScriptContext) cmdGotoNative() bool {
	rawPtr := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.analyzingEffects && (rawPtr&PtrFlagRequestsEffects) == 0 {
		ctx.effectTriggered = true
		return true
	}
	nativeID := NativeID(rawPtr & PtrPayloadMask)
	ctx.SetupNativeScript(func(c *ScriptContext) bool {
		if c.Env != nil && c.Env.Registry != nil {
			c.Env.Registry.CallNative(nativeID, c)
		}
		return true
	})
	return true
}

func (ctx *ScriptContext) cmdSpecial() bool {
	id := SpecialID(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.analyzingEffects && !SpecialRequestsEffects(id) {
		ctx.effectTriggered = true
		return true
	}
	if ctx.Env != nil && ctx.Env.Registry != nil {
		ctx.Env.Registry.CallSpecial(id, ctx)
	}
	return false
}

func (ctx *ScriptContext) cmdSpecialVar() bool {
	varID := ctx.ScriptReadHalfword()
	id := SpecialID(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) || ctx.RequestWriteVar(constants.VarID(varID)) {
		return true
	}
	if ctx.analyzingEffects && !SpecialRequestsEffects(id) {
		ctx.effectTriggered = true
		return true
	}
	var ret uint16
	if ctx.Env != nil && ctx.Env.Registry != nil {
		ret = ctx.Env.Registry.CallSpecial(id, ctx)
	}
	ctx.varSet(varID, ret)
	return false
}

func (ctx *ScriptContext) cmdWaitState() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitState)
	return true
}

func (ctx *ScriptContext) cmdDelay() bool {
	frames := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.DelayFrames = frames
	ctx.Pause(WaitDelay)
	return true
}

func (ctx *ScriptContext) cmdSetFlag() bool {
	flagID := constants.FlagID(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ws := ctx.world(); ws != nil {
		ws.FlagSet(flagID)
	}
	return false
}

func (ctx *ScriptContext) cmdClearFlag() bool {
	flagID := constants.FlagID(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ws := ctx.world(); ws != nil {
		ws.FlagClear(flagID)
	}
	return false
}

func (ctx *ScriptContext) cmdCheckFlag() bool {
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	flagID := constants.FlagID(ctx.ScriptReadHalfword())
	if ws := ctx.world(); ws != nil && ws.FlagGet(flagID) {
		ctx.ComparisonResult = 1
	} else {
		ctx.ComparisonResult = 0
	}
	return false
}

func (ctx *ScriptContext) cmdRandom() bool {
	maxVal := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if maxVal == 0 || ctx.Env == nil || ctx.Env.RNG == nil {
		ctx.setResult(0)
		return false
	}
	ctx.setResult(ctx.Env.RNG.Random() % maxVal)
	return false
}

func (ctx *ScriptContext) cmdIncrementGameStat() bool {
	stat := constants.GameStat(ctx.ScriptReadByte())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ws := ctx.world(); ws != nil {
		ws.IncrementGameStat(stat)
	}
	return false
}

func (ctx *ScriptContext) cmdCheckPlayerGender() bool {
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Profile != nil {
		ctx.setResult(uint16(ctx.Env.Profile.PlayerGender()))
	} else {
		ctx.setResult(uint16(constants.TrainerGenderMale))
	}
	return false
}

func (ctx *ScriptContext) cmdLockAll() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.FreezeObjectEvents()
	}
	return false
}

func (ctx *ScriptContext) cmdLock() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.FreezeObjectEvents()
	}
	return false
}

func (ctx *ScriptContext) cmdReleaseAll() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventCloseMessage})
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.ScriptUnfreezeObjectEvents()
	}
	return false
}

func (ctx *ScriptContext) cmdRelease() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventCloseMessage})
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.ScriptUnfreezeObjectEvents()
	}
	return false
}

func (ctx *ScriptContext) cmdSetVAddress() bool {
	addr1 := (ctx.ScriptPtr & PtrPayloadMask) - 1
	addr2 := ctx.ScriptReadWord()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.VirtualBase = addr2 - addr1
	return false
}

func (ctx *ScriptContext) resolveVirtualPtr(raw uint32) uint32 {
	if (raw & PtrTagMask) == PtrTagBytecode {
		return raw
	}
	return PtrTagBytecode | ((raw - ctx.VirtualBase) & PtrPayloadMask)
}

func (ctx *ScriptContext) cmdVGoto() bool {
	ptr := ctx.resolveVirtualPtr(ctx.ScriptReadWord())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.ScriptJump(ptr)
	return false
}

func (ctx *ScriptContext) cmdVCall() bool {
	ptr := ctx.resolveVirtualPtr(ctx.ScriptReadWord())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ctx.ScriptCall(ptr)
	return false
}

func (ctx *ScriptContext) cmdVGotoIf() bool {
	cond := ctx.ScriptReadByte()
	ptr := ctx.resolveVirtualPtr(ctx.ScriptReadWord())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if evalScriptCondition(cond, ctx.ComparisonResult) {
		ctx.ScriptJump(ptr)
	}
	return false
}

func (ctx *ScriptContext) cmdVCallIf() bool {
	cond := ctx.ScriptReadByte()
	ptr := ctx.resolveVirtualPtr(ctx.ScriptReadWord())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if evalScriptCondition(cond, ctx.ComparisonResult) {
		ctx.ScriptCall(ptr)
	}
	return false
}

func (ctx *ScriptContext) cmdTryWonderCardScript() bool {
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Ram.ValidateSaved() {
		ctx.SetupRamScript(ctx.Env.Ram.Data.Script[:], ctx.ScriptPtr)
	}
	return false
}
