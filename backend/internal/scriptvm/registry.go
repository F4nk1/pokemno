// PBH Ref: data/specials.inc, asm/macros/event.inc (registro extensible de 623 SpecialHandler y 97 NativeHandler)
// --- cuidado revisar por ser implementacion de IA
package scriptvm

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/mon/breeding"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/clock"
	"github.com/F4nk1/pokemno/backend/internal/world/encounter"
	"github.com/F4nk1/pokemno/backend/internal/world/fieldops"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
)

// SpecialHandler implementa un comando de `gSpecials` (special / specialvar).
type SpecialHandler func(ctx *ScriptContext) uint16

// NativeHandler implementa una función invocada vía `callnative` / `gotonative`.
type NativeHandler func(ctx *ScriptContext)

// HandlerRegistry almacena los manejadores registrados por SpecialID y NativeID sin globales mutables.
type HandlerRegistry struct {
	specials [SpecialCount]SpecialHandler
	natives  [NativeCount]NativeHandler

	OnUnhandledSpecial func(id SpecialID, name string, ctx *ScriptContext) uint16
	OnUnhandledNative  func(id NativeID, name string, ctx *ScriptContext)
}

// NewHandlerRegistry crea un registro vacío.
func NewHandlerRegistry() *HandlerRegistry {
	return &HandlerRegistry{}
}

// RegisterSpecial registra h para el SpecialID id.
func (r *HandlerRegistry) RegisterSpecial(id SpecialID, h SpecialHandler) {
	if r != nil && id < SpecialCount {
		r.specials[id] = h
	}
}

// RegisterSpecialByName busca el SpecialID por nombre PBH y registra h.
func (r *HandlerRegistry) RegisterSpecialByName(name string, h SpecialHandler) bool {
	if r == nil {
		return false
	}
	for i := SpecialID(0); i < SpecialCount; i++ {
		if SpecialName(i) == name {
			r.specials[i] = h
			return true
		}
	}
	return false
}

// RegisterNative registra h para el NativeID id.
func (r *HandlerRegistry) RegisterNative(id NativeID, h NativeHandler) {
	if r != nil && id < NativeCount {
		r.natives[id] = h
	}
}

// RegisterNativeByName busca el NativeID por nombre PBH y registra h.
func (r *HandlerRegistry) RegisterNativeByName(name string, h NativeHandler) bool {
	if r == nil {
		return false
	}
	for i := NativeID(1); i < NativeCount; i++ {
		if NativeName(i) == name {
			r.natives[i] = h
			return true
		}
	}
	return false
}

// HasSpecial indica si id cuenta con un manejador registrado.
func (r *HandlerRegistry) HasSpecial(id SpecialID) bool {
	return r != nil && id < SpecialCount && r.specials[id] != nil
}

// HasNative indica si id cuenta con un manejador nativo registrado.
func (r *HandlerRegistry) HasNative(id NativeID) bool {
	return r != nil && id < NativeCount && r.natives[id] != nil
}

// RegisteredSpecialCount devuelve cuántos specials tienen manejador activo.
func (r *HandlerRegistry) RegisteredSpecialCount() int {
	if r == nil {
		return 0
	}
	n := 0
	for _, h := range r.specials {
		if h != nil {
			n++
		}
	}
	return n
}

// RegisteredNativeCount devuelve cuántos natives tienen manejador activo.
func (r *HandlerRegistry) RegisteredNativeCount() int {
	if r == nil {
		return 0
	}
	n := 0
	for _, h := range r.natives {
		if h != nil {
			n++
		}
	}
	return n
}

// CallSpecial invoca el SpecialHandler registrado para id (o OnUnhandledSpecial si no existe).
func (r *HandlerRegistry) CallSpecial(id SpecialID, ctx *ScriptContext) uint16 {
	if r == nil || id >= SpecialCount {
		return 0
	}
	if h := r.specials[id]; h != nil {
		return h(ctx)
	}
	if r.OnUnhandledSpecial != nil {
		return r.OnUnhandledSpecial(id, SpecialName(id), ctx)
	}
	return 0
}

// CallNative invoca el NativeHandler registrado para id (o OnUnhandledNative si no existe).
func (r *HandlerRegistry) CallNative(id NativeID, ctx *ScriptContext) {
	if r == nil || id >= NativeCount {
		return
	}
	if h := r.natives[id]; h != nil {
		h(ctx)
		return
	}
	if r.OnUnhandledNative != nil {
		r.OnUnhandledNative(id, NativeName(id), ctx)
	}
}

// NewDefaultRegistry crea un HandlerRegistry pre-cableado con todos los natives PBH y specials núcleo
// implementados en P05 (mon/daycare/pokedex), P06 (economy/bag/sprays), P08 M2-M5 (world/*) y field_specials.go.
func NewDefaultRegistry() *HandlerRegistry {
	reg := NewHandlerRegistry()
	registerDefaultNatives(reg)
	registerDefaultSpecials(reg)
	return reg
}

func registerDefaultNatives(reg *HandlerRegistry) {
	// --- script_pokemon_util natives ---
	reg.RegisterNative(NativeScrCmdCreatemon, func(ctx *ScriptContext) { ctx.NativeScrCmdCreatemon() })
	reg.RegisterNative(NativeCanHyperTrain, func(ctx *ScriptContext) { ctx.NativeCanHyperTrain() })
	reg.RegisterNative(NativeHyperTrain, func(ctx *ScriptContext) { ctx.NativeHyperTrain() })
	reg.RegisterNative(NativeHasGigantamaxFactor, func(ctx *ScriptContext) { ctx.NativeHasGigantamaxFactor() })
	reg.RegisterNative(NativeToggleGigantamaxFactor, func(ctx *ScriptContext) { ctx.NativeToggleGigantamaxFactor() })
	reg.RegisterNative(NativeCheckTeraType, func(ctx *ScriptContext) { ctx.NativeCheckTeraType() })
	reg.RegisterNative(NativeSetTeraType, func(ctx *ScriptContext) { ctx.NativeSetTeraType() })
	reg.RegisterNative(NativeScriptSetStatus1, func(ctx *ScriptContext) { ctx.NativeSetStatus1() })
	reg.RegisterNative(NativeScriptSetKO, func(ctx *ScriptContext) { ctx.NativeSetKO() })
	reg.RegisterNative(NativeScriptGetChosenMonOffensiveEVs, func(ctx *ScriptContext) { ctx.NativeGetChosenMonStats(false, false) })
	reg.RegisterNative(NativeScriptGetChosenMonDefensiveEVs, func(ctx *ScriptContext) { ctx.NativeGetChosenMonStats(false, true) })
	reg.RegisterNative(NativeScriptGetChosenMonOffensiveIVs, func(ctx *ScriptContext) { ctx.NativeGetChosenMonStats(true, false) })
	reg.RegisterNative(NativeScriptGetChosenMonDefensiveIVs, func(ctx *ScriptContext) { ctx.NativeGetChosenMonStats(true, true) })
	reg.RegisterNative(NativeLoadPlayerParty, func(ctx *ScriptContext) { ctx.SpecialLoadPlayerParty() })

	// --- Tiempo / FakeRTC ---
	reg.RegisterNative(NativeScrCmdGettimeofday, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ctx.Env != nil && ctx.Env.Clock != nil {
			ctx.setResult(uint16(ctx.Env.Clock.GetTimeOfDay()))
		}
	})
	reg.RegisterNative(NativeScriptPauseFakeRtc, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ctx.Env != nil && ctx.Env.Clock != nil {
			ctx.Env.Clock.ScriptPauseFakeRtc(ctx.Env.World)
		}
	})
	reg.RegisterNative(NativeScriptResumeFakeRtc, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ctx.Env != nil && ctx.Env.Clock != nil {
			ctx.Env.Clock.ScriptResumeFakeRtc(ctx.Env.World)
		}
	})
	reg.RegisterNative(NativeScriptToggleFakeRtc, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ctx.Env != nil && ctx.Env.Clock != nil {
			ctx.Env.Clock.ScriptToggleFakeRtc(ctx.Env.World)
		}
	})
	reg.RegisterNative(NativeScrCmdAddtime, func(ctx *ScriptContext) {
		days := ctx.ScriptReadWord()
		hours := ctx.ScriptReadWord()
		mins := ctx.ScriptReadWord()
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ctx.Env != nil && ctx.Env.Clock != nil {
			ctx.Env.Clock.FakeRtcAdvanceTimeBy(days, hours, mins, 0)
		}
	})
	reg.RegisterNative(NativeScrCmdAdddays, func(ctx *ScriptContext) {
		days := ctx.ScriptReadWord()
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ctx.Env != nil && ctx.Env.Clock != nil {
			ctx.Env.Clock.FakeRtcAdvanceTimeBy(days, 0, 0, 0)
		}
	})
	reg.RegisterNative(NativeScrCmdAddhours, func(ctx *ScriptContext) {
		hours := ctx.ScriptReadWord()
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ctx.Env != nil && ctx.Env.Clock != nil {
			ctx.Env.Clock.FakeRtcAdvanceTimeBy(0, hours, 0, 0)
		}
	})
	reg.RegisterNative(NativeScrCmdAddminutes, func(ctx *ScriptContext) {
		mins := ctx.ScriptReadWord()
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ctx.Env != nil && ctx.Env.Clock != nil {
			ctx.Env.Clock.FakeRtcAdvanceTimeBy(0, 0, mins, 0)
		}
	})
	reg.RegisterNative(NativeScrCmdFwdtime, func(ctx *ScriptContext) {
		hours := ctx.ScriptReadWord()
		mins := ctx.ScriptReadWord()
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ctx.Env != nil && ctx.Env.Clock != nil {
			ctx.Env.Clock.FakeRtcForwardTimeTo(ctx.Env.World, hours, mins, 0)
		}
	})
	reg.RegisterNative(NativeScrCmdFwdweekday, func(ctx *ScriptContext) {
		weekday := constants.Weekday(ctx.ScriptReadWord())
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ctx.Env != nil && ctx.Env.Clock != nil {
			cur := ctx.Env.Clock.GetDayOfWeek()
			diff := (int(weekday) - int(cur) + 7) % 7
			if diff == 0 {
				diff = 7
			}
			ctx.Env.Clock.FakeRtcAdvanceTimeBy(uint32(diff), 0, 0, 0)
		}
	})

	// --- Dificultad ---
	reg.RegisterNative(NativeScriptIncreaseDifficulty, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ws := ctx.world(); ws != nil && ctx.Env != nil {
			ws.ScriptIncreaseDifficulty(ctx.Env.BattleCfg)
		}
	})
	reg.RegisterNative(NativeScriptDecreaseDifficulty, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ws := ctx.world(); ws != nil && ctx.Env != nil {
			ws.ScriptDecreaseDifficulty(ctx.Env.BattleCfg)
		}
	})
	reg.RegisterNative(NativeScriptGetDifficulty, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ws := ctx.world(); ws != nil && ctx.Env != nil {
			ws.ScriptGetDifficulty(ctx.Env.BattleCfg)
		}
	})
	reg.RegisterNative(NativeScriptSetDifficulty, func(ctx *ScriptContext) {
		diff := constants.DifficultyLevel(ctx.varGet(ctx.ScriptReadHalfword()))
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ws := ctx.world(); ws != nil && ctx.Env != nil {
			ws.ScriptSetDifficulty(ctx.Env.BattleCfg, diff)
		}
	})

	// --- Mochila, Objetos, Pokédex, Especie ---
	reg.RegisterNative(NativeScrCmdRemoveallitem, func(ctx *ScriptContext) {
		item := constants.Item(ctx.varGet(ctx.ScriptReadHalfword()))
		if ctx.RequestEffects(ScreffV1 | ScreffSave) {
			return
		}
		if ctx.Env != nil && ctx.Env.Bag != nil {
			qty := ctx.Env.Bag.CountTotalItemQuantity(item, ctx.Env.Snapshot)
			if qty > 0 {
				ctx.Env.Bag.RemoveItem(item, qty, ctx.Env.BagCtx)
			}
		}
	})
	reg.RegisterNative(NativeScrCmdGetobjectxy, func(ctx *ScriptContext) {
		localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
		varX := ctx.ScriptReadHalfword()
		varY := ctx.ScriptReadHalfword()
		useTemplate := ctx.ScriptReadHalfword() != 0
		if ctx.RequestEffects(ScreffV1) ||
			ctx.RequestWriteVar(constants.VarID(varX)) ||
			ctx.RequestWriteVar(constants.VarID(varY)) {
			return
		}
		if ctx.Env != nil && ctx.Env.Movement != nil {
			wm := ctx.Env.Movement
			if useTemplate {
				for i := 0; i < wm.TemplateCount; i++ {
					if wm.Templates[i].LocalID == localID {
						ctx.varSet(varX, uint16(wm.Templates[i].X))
						ctx.varSet(varY, uint16(wm.Templates[i].Y))
						return
					}
				}
			} else if id, notFound := wm.TryGetObjectEventIDByLocalIDAndMap(localID, uint8(wm.Location.MapNum), uint8(wm.Location.MapGroup)); !notFound {
				ctx.varSet(varX, uint16(wm.ObjectEvents[id].CurrentCoords.X-mapgrid.MapOffset))
				ctx.varSet(varY, uint16(wm.ObjectEvents[id].CurrentCoords.Y-mapgrid.MapOffset))
			}
		}
	})
	reg.RegisterNative(NativeScrCmdCheckobjectat, func(ctx *ScriptContext) {
		x := int16(ctx.varGet(ctx.ScriptReadHalfword())) + mapgrid.MapOffset
		y := int16(ctx.varGet(ctx.ScriptReadHalfword())) + mapgrid.MapOffset
		varID := ctx.ScriptReadHalfword()
		if ctx.RequestEffects(ScreffV1) || ctx.RequestWriteVar(constants.VarID(varID)) {
			return
		}
		found := false
		if ctx.Env != nil && ctx.Env.Movement != nil {
			for i := range ctx.Env.Movement.ObjectEvents {
				obj := &ctx.Env.Movement.ObjectEvents[i]
				if obj.Active && obj.CurrentCoords.X == x && obj.CurrentCoords.Y == y {
					found = true
					break
				}
			}
		}
		ctx.varSet(varID, boolToU16(found))
	})
	reg.RegisterNative(NativeScrcmdGetobjectfacingdirection, func(ctx *ScriptContext) {
		localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
		varID := ctx.ScriptReadHalfword()
		if ctx.RequestEffects(ScreffV1) || ctx.RequestWriteVar(constants.VarID(varID)) {
			return
		}
		if ctx.Env != nil && ctx.Env.Movement != nil {
			wm := ctx.Env.Movement
			if id, notFound := wm.TryGetObjectEventIDByLocalIDAndMap(localID, uint8(wm.Location.MapNum), uint8(wm.Location.MapGroup)); !notFound {
				ctx.varSet(varID, uint16(wm.ObjectEvents[id].FacingDirection))
			}
		}
	})
	reg.RegisterNative(NativeScrcmdGetsetpokedexflag, func(ctx *ScriptContext) {
		species := constants.SpeciesID(ctx.varGet(ctx.ScriptReadHalfword()))
		caseID := constants.DexFlagAction(ctx.ScriptReadByte())
		if caseID == constants.FlagSetSeen || caseID == constants.FlagSetCaught {
			if ctx.RequestEffects(ScreffV1 | ScreffSave) {
				return
			}
		} else if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ctx.Env != nil && ctx.Env.Pokedex != nil && ctx.Env.Snapshot != nil {
			nat := ctx.Env.Snapshot.Species[species].NatDexNum
			res := ctx.Env.Pokedex.GetSetFlag(nat, caseID)
			ctx.setResult(boolToU16(res))
		}
	})
	reg.RegisterNative(NativeScrcmdCheckspecies, func(ctx *ScriptContext) {
		species := constants.SpeciesID(ctx.varGet(ctx.ScriptReadHalfword()))
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		found := false
		if ctx.Env != nil && ctx.Env.Party != nil {
			for i := 0; i < constants.PartySize; i++ {
				if ctx.Env.Party.Mons[i].Box.SpeciesOrEgg() == species {
					found = true
					break
				}
			}
		}
		ctx.setResult(boolToU16(found))
	})
	reg.RegisterNative(NativeScrcmdCheckspeciesChoose, func(ctx *ScriptContext) {
		_ = ctx.varGet(ctx.ScriptReadHalfword())
		if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
			return
		}
		ctx.Pause(WaitChooseMon)
		ctx.WaitAfterCallNative = true
	})

	// --- Combate / IA / Totem / Move Relearner / Save / UI ---
	reg.RegisterNative(NativeScriptSetDynamicAiFunc, func(ctx *ScriptContext) {
		fn := ctx.ScriptReadWord()
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ctx.Env != nil {
			ctx.Env.DynamicAIFunc = fn
		}
	})
	reg.RegisterNative(NativeScriptSetDynamicAiSwitchFunc, func(ctx *ScriptContext) {
		fn := ctx.ScriptReadWord()
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ctx.Env != nil {
			ctx.Env.DynamicAISwitchFunc = fn
		}
	})
	reg.RegisterNative(NativeScriptSetTotemBoost, func(ctx *ScriptContext) {
		battler := ctx.ScriptReadByte()
		var boosts [constants.NumBattleStats]int8
		for i := 1; i < int(constants.NumBattleStats); i++ {
			boosts[i] = int8(ctx.ScriptReadByte())
		}
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ctx.Env != nil && int(battler) < len(ctx.Env.TotemBoosts) {
			ctx.Env.TotemBoosts[battler] = boosts
		}
	})
	reg.RegisterNative(NativeScriptSetDoubleBattleFlag, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ctx.Env != nil && ctx.Env.LastBattleRequest != nil {
			ctx.Env.LastBattleRequest.IsDouble = true
		}
	})
	reg.RegisterNative(NativeScriptEndTrainerCanSeeIf, func(ctx *ScriptContext) {
		cond := ctx.ScriptReadByte()
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ctx.BreakOnTrainerBattle && evalScriptCondition(cond, ctx.ComparisonResult) {
			ctx.StopScript()
		}
	})
	reg.RegisterNative(NativeScrCmdSetmoverelearnerstate, func(ctx *ScriptContext) {
		st := uint8(ctx.varGet(ctx.ScriptReadHalfword()))
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ctx.Env != nil {
			ctx.Env.MoveRelearnerState = st
		}
	})
	reg.RegisterNative(NativeScrCmdGetmoverelearnerstate, func(ctx *ScriptContext) {
		varID := ctx.ScriptReadHalfword()
		if ctx.RequestEffects(ScreffV1) || ctx.RequestWriteVar(constants.VarID(varID)) {
			return
		}
		if ctx.Env != nil {
			ctx.varSet(varID, uint16(ctx.Env.MoveRelearnerState))
		}
	})
	reg.RegisterNative(NativeScrCmdIstmrelearneractive, func(ctx *ScriptContext) {
		_ = ctx.ScriptReadWord()
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ctx.Env != nil {
			ctx.setResult(boolToU16(ctx.Env.TMRelearnerActive))
		}
	})
	reg.RegisterNative(NativeScrCmdSetstartingstatus, func(ctx *ScriptContext) {
		st := uint16(ctx.ScriptReadByte())
		if ctx.Env != nil {
			ctx.Env.StartingStatus = st
		}
	})
	reg.RegisterNative(NativeScriptForceSaveGame, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.OnSaveGame != nil {
			ctx.setResult(boolToU16(ctx.Env.OnSaveGame()))
		} else {
			ctx.setResult(1)
		}
	})
	reg.RegisterNative(NativeSetSpeaker, func(ctx *ScriptContext) {
		ptr := ctx.ScriptReadWord()
		name := ""
		if ctx.Env != nil && ctx.Env.Bundle != nil {
			name = ctx.Env.Bundle.String(ptr)
		}
		ctx.emit(ScriptOutputEvent{Kind: EventSetSpeaker, Text: name, TextPtr: ptr})
	})
	reg.RegisterNative(NativeScriptShowItemDescription, func(ctx *ScriptContext) {
		item := ctx.varGet(ctx.ScriptReadHalfword())
		if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
			return
		}
		ctx.emit(ScriptOutputEvent{Kind: EventShowItemDesc, ID: item})
	})
	reg.RegisterNative(NativeScriptHideItemDescription, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
			return
		}
		ctx.emit(ScriptOutputEvent{Kind: EventHideItemDesc})
	})
	reg.RegisterNative(NativeScriptWaitmovementall, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
			return
		}
		if ctx.Env != nil && ctx.Env.Movement != nil {
			ctx.Env.Movement.TickScriptMovements()
			ctx.Env.Movement.FinishAllObjectMovements()
		}
		ctx.Pause(WaitMovement)
		ctx.WaitAfterCallNative = true
	})

	// --- Sprays (economy/bag/sprays.go) ---
	reg.RegisterNative(NativeDrawSprayMenu, func(ctx *ScriptContext) {
		if ctx.Env == nil || ctx.Env.Bag == nil || ctx.Env.World == nil {
			return
		}
		repelVar := ctx.Env.World.VarGet(constants.VarRepelStepCount)
		var lastUsed constants.Item
		if ctx.Env.ItemCfg.VarLastRepelLureUsed != 0 {
			lastUsed = constants.Item(ctx.Env.World.VarGet(ctx.Env.ItemCfg.VarLastRepelLureUsed))
		}
		sprays, initialIdx := bag.ListAvailableSprays(ctx.Env.Bag, repelVar, lastUsed, ctx.Env.BagCtx)
		var items []DynamicMultichoiceItem
		for _, sp := range sprays {
			name := ""
			if ctx.Env.Snapshot != nil {
				name = ctx.Env.Snapshot.Items[sp].Name
			}
			items = append(items, DynamicMultichoiceItem{Name: name, ID: uint16(sp)})
		}
		if len(items) > 0 {
			ctx.ScriptMenuMultichoiceDynamic(0, 0, items, false, false, uint16(initialIdx), uint8(constants.DynMultichoiceCBNone))
			ctx.WaitAfterCallNative = true
		}
	})
	reg.RegisterNative(NativeHandleSprayMenuChoice, func(ctx *ScriptContext) {
		if ctx.Env == nil || ctx.Env.World == nil || ctx.Env.Bag == nil {
			return
		}
		chosen := constants.Item(ctx.Env.World.SpecialVarResult)
		repelVar := ctx.Env.World.VarGet(constants.VarRepelStepCount)
		if ctx.Env.Bag.RemoveItem(chosen, 1, ctx.Env.BagCtx) {
			bag.ApplySprayChoice(chosen, repelVar, ctx.Env.Snapshot, ctx.Env.ItemCfg, func(id constants.VarID, v uint16) {
				ctx.Env.World.VarSet(id, v)
			})
		}
	})

	// --- Follower / FollowerNPC / Dowse / Mining / Braille ---
	reg.RegisterNative(NativeEndORASDowsing, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.Dowse != nil {
			ctx.Env.Dowse.End(ctx.Env.World)
		}
	})
	reg.RegisterNative(NativeScriptUpdateDowseState, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.Dowse != nil {
			ctx.Env.Dowse.UpdateDowseState(ctx.Env.Snapshot, ctx.Env.Movement, ctx.Env.World, nil)
		}
	})
	reg.RegisterNative(NativeScriptClearDowsingColor, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.Dowse != nil {
			ctx.Env.Dowse.State = encounter.DowseWiggleNone
		}
	})
	reg.RegisterNative(NativeScriptDestroyFollowerNPC, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.Movement != nil {
			ctx.Env.Movement.DestroyFollowerNPC()
		}
	})
	reg.RegisterNative(NativeScriptCheckFollowerNPC, func(ctx *ScriptContext) {
		has := ctx.Env != nil && ctx.Env.Movement != nil && ctx.Env.Movement.PlayerHasFollowerNPC()
		ctx.setResult(boolToU16(has))
	})
	reg.RegisterNative(NativeHideNPCFollower, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.Movement != nil {
			if id := ctx.Env.Movement.GetFollowerNPCObjectID(); int(id) < movement.ObjectEventsCount {
				ctx.Env.Movement.ObjectEvents[id].Invisible = true
			}
		}
	})
	reg.RegisterNative(NativeScriptHideNPCFollower, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.Movement != nil {
			if id := ctx.Env.Movement.GetFollowerNPCObjectID(); int(id) < movement.ObjectEventsCount {
				ctx.Env.Movement.ObjectEvents[id].Invisible = true
			}
		}
	})
	reg.RegisterNative(NativeBufferFirstLiveMonNickname, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1) {
			return
		}
		if ctx.Env != nil && ctx.Env.Party != nil {
			for i := 0; i < constants.PartySize; i++ {
				mon := &ctx.Env.Party.Mons[i]
				sp := mon.Box.SpeciesOrEgg()
				if sp != constants.SpeciesNone && sp != constants.SpeciesEgg && mon.HP > 0 {
					ctx.setStringVar(0, mon.Box.EffectiveNickname())
					return
				}
			}
		}
	})
	reg.RegisterNative(NativePlayFirstMonCry, func(ctx *ScriptContext) {
		if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
			return
		}
		if ctx.Env != nil && ctx.Env.Party != nil {
			for i := 0; i < constants.PartySize; i++ {
				sp := ctx.Env.Party.Mons[i].Box.SpeciesOrEgg()
				if sp != constants.SpeciesNone && sp != constants.SpeciesEgg && ctx.Env.Party.Mons[i].HP > 0 {
					ctx.emit(ScriptOutputEvent{Kind: EventPlayMonCry, ID: uint16(sp)})
					return
				}
			}
		}
	})
	reg.RegisterNative(NativeIsMiningPlaceActive, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.FieldTasks != nil && ctx.Env.World != nil {
			bit := ctx.Env.World.SpecialVar0x8004
			active := bit < 32 && (ctx.Env.FieldTasks.MiningPlaces&(1<<bit)) != 0
			ctx.setResult(boolToU16(active))
		}
	})
	reg.RegisterNative(NativeDesactiveMiningPlace, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.FieldTasks != nil && ctx.Env.World != nil {
			bit := ctx.Env.World.SpecialVar0x8004
			if bit < 32 {
				ctx.Env.FieldTasks.MiningPlaces &^= (1 << bit)
			}
		}
	})
	reg.RegisterNative(NativeDoBrailleDigEffect, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.Movement != nil {
			ctx.Env.Movement.DoBrailleDigEffect()
		}
	})
	reg.RegisterNative(NativeLoadTrainerObjectScript, func(ctx *ScriptContext) {
		if ctx.Env != nil && ctx.Env.TrainerSee != nil && ctx.Env.Bundle != nil && ctx.Env.TrainerSee.NumApproaching > 0 {
			name := ctx.Env.TrainerSee.ApproachingTrainers[ctx.Env.TrainerSee.NumApproaching-1].TrainerScriptID
			if ptr, ok := ctx.Env.Bundle.Label(name); ok {
				ctx.ScriptJump(ptr)
			}
		}
	})
	reg.RegisterNative(NativeBufferExpansionVersion, func(ctx *ScriptContext) {
		ctx.setStringVar(0, "PBH-Go")
	})
}

func registerDefaultSpecials(reg *HandlerRegistry) {
	// --- script_pokemon_util & script_menu ---
	reg.RegisterSpecial(SpecialHealPlayerParty, func(ctx *ScriptContext) uint16 {
		ctx.HealPlayerParty()
		return 0
	})
	reg.RegisterSpecial(SpecialHasEnoughMonsForDoubleBattle, func(ctx *ScriptContext) uint16 {
		ctx.HasEnoughMonsForDoubleBattle()
		return 0
	})
	reg.RegisterSpecial(SpecialDoesPartyHaveEnigmaBerry, func(ctx *ScriptContext) uint16 {
		return boolToU16(ctx.DoesPartyHaveEnigmaBerry())
	})
	reg.RegisterSpecial(SpecialReducePlayerPartyToSelectedMons, func(ctx *ScriptContext) uint16 {
		ctx.ReducePlayerPartyToSelectedMons()
		return 0
	})
	reg.RegisterSpecial(SpecialScriptMenuCreatePCMultichoice, func(ctx *ScriptContext) uint16 {
		return boolToU16(ctx.CreatePCMultichoice())
	})
	reg.RegisterSpecial(SpecialScriptMenuCreateLilycoveSSTidalMultichoice, func(ctx *ScriptContext) uint16 {
		return boolToU16(ctx.CreateLilycoveSSTidalMultichoice())
	})
	reg.RegisterSpecial(SpecialGetLilycoveSSTidalSelection, func(ctx *ScriptContext) uint16 {
		ctx.GetLilycoveSSTidalSelection()
		return 0
	})
	reg.RegisterSpecial(SpecialScriptMenuCreateStartMenuForPokenavTutorial, func(ctx *ScriptContext) uint16 {
		return boolToU16(ctx.CreateStartMenuForPokenavTutorial())
	})

	// --- world/secretbase ---
	reg.RegisterSpecial(SpecialSetPlayerSecretBase, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.SecretBases != nil {
			ctx.Env.SecretBases.SetPlayerSecretBase(ctx.Env.World, ctx.Env.Profile, constants.LanguageSpanish)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialCheckPlayerHasSecretBase, func(ctx *ScriptContext) uint16 {
		has := ctx.Env != nil && ctx.Env.SecretBases != nil && ctx.Env.SecretBases.CheckPlayerHasSecretBase()
		ctx.setResult(boolToU16(has))
		return boolToU16(has)
	})
	reg.RegisterSpecial(SpecialGetCurSecretBaseRegistrationValidity, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.SecretBases != nil {
			v := ctx.Env.SecretBases.GetCurSecretBaseRegistrationValidity(ctx.Env.World)
			ctx.setResult(v)
			return v
		}
		return 0
	})
	reg.RegisterSpecial(SpecialToggleCurSecretBaseRegistry, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.SecretBases != nil {
			ctx.Env.SecretBases.ToggleCurSecretBaseRegistry(ctx.Env.World)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialGetSecretBaseOwnerAndState, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.SecretBases != nil {
			ctx.Env.SecretBases.GetSecretBaseOwnerAndState(ctx.Env.World)
		}
		return 0
	})

	// --- world/farming (Bayas y Bonguris) ---
	reg.RegisterSpecial(SpecialObjectEventInteractionGetBerryTreeData, func(ctx *ScriptContext) uint16 {
		if ctx.Env == nil || ctx.Env.Farming == nil || ctx.Env.World == nil {
			return 0
		}
		id := constants.BerryTreeID(ctx.Env.World.SpecialVar0x8004)
		ctx.Env.World.SpecialVar0x8004 = uint16(ctx.Env.Farming.GetStageByBerryTreeID(id))
		ctx.Env.World.SpecialVar0x8005 = uint16(ctx.Env.Farming.GetBerryTypeByBerryTreeID(id))
		if info := ctx.Env.Farming.GetBerryTreeInfo(id); info != nil {
			ctx.Env.World.SpecialVar0x8006 = uint16(info.BerryYield)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionPlantBerryTree, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Farming != nil && ctx.Env.World != nil {
			id := constants.BerryTreeID(ctx.Env.World.SpecialVar0x8004)
			berry := uint8(ctx.Env.World.SpecialVar0x8005)
			ctx.Env.Farming.PlantBerryTree(ctx.Env.Snapshot, ctx.Env.Movement, id, berry, constants.BerryStagePlanted, true, ctx.Env.RNG, ctx.Env.TV)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionWaterBerryTree, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Farming != nil && ctx.Env.World != nil {
			id := constants.BerryTreeID(ctx.Env.World.SpecialVar0x8004)
			ctx.Env.Farming.WaterBerryTree(ctx.Env.Snapshot, id)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionPickBerryTree, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Farming != nil && ctx.Env.World != nil {
			id := constants.BerryTreeID(ctx.Env.World.SpecialVar0x8004)
			res := ctx.Env.Farming.PickBerryTree(id, ctx.Env.Bag, ctx.Env.BagCtx, ctx.Env.TV)
			ctx.Env.World.SpecialVar0x8004 = uint16(res.ResultCode)
			ctx.Env.World.SpecialVar0x8006 = uint16(res.BerryCount)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionRemoveBerryTree, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Farming != nil && ctx.Env.World != nil {
			ctx.Env.Farming.RemoveBerryTree(constants.BerryTreeID(ctx.Env.World.SpecialVar0x8004))
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionApplyMulch, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Farming != nil && ctx.Env.World != nil {
			ctx.Env.Farming.ApplyMulch(constants.BerryTreeID(ctx.Env.World.SpecialVar0x8004), constants.Item(ctx.Env.World.SpecialVar0x8005))
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionPullBerryWeed, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Farming != nil && ctx.Env.World != nil {
			return boolToU16(ctx.Env.Farming.PullBerryWeed(ctx.Env.Snapshot, constants.BerryTreeID(ctx.Env.World.SpecialVar0x8004)))
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionClearBerryPests, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Farming != nil && ctx.Env.World != nil {
			return boolToU16(ctx.Env.Farming.ClearBerryPests(ctx.Env.Snapshot, constants.BerryTreeID(ctx.Env.World.SpecialVar0x8004)))
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionBerryHasWeed, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Farming != nil && ctx.Env.World != nil {
			if info := ctx.Env.Farming.GetBerryTreeInfo(constants.BerryTreeID(ctx.Env.World.SpecialVar0x8004)); info != nil {
				ctx.setResult(boolToU16(info.Weeds))
				return boolToU16(info.Weeds)
			}
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionBerryHasPests, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Farming != nil && ctx.Env.World != nil {
			_, _, ok := ctx.Env.Farming.CheckBerryPestsEncounter(ctx.Env.Snapshot, constants.BerryTreeID(ctx.Env.World.SpecialVar0x8004), ctx.Env.RNG)
			ctx.setResult(boolToU16(ok))
			return boolToU16(ok)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionGetApricornTreeData, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Apricorns != nil && ctx.Env.World != nil {
			id := uint32(ctx.Env.World.SpecialVar0x8004)
			ctx.Env.World.SpecialVar0x8005 = uint16(ctx.Env.Apricorns.GetApricornTypeByApricornTreeID(id))
			ctx.Env.World.SpecialVar0x8006 = uint16(ctx.Env.Apricorns.GetApricornCountByApricornTreeID(id, ctx.Env.RNG))
		}
		return 0
	})
	reg.RegisterSpecial(SpecialObjectEventInteractionPickApricornTree, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Apricorns != nil && ctx.Env.World != nil {
			_, ok := ctx.Env.Apricorns.PickApricornTree(uint32(ctx.Env.World.SpecialVar0x8004), uint8(ctx.Env.World.SpecialVar0x8006), ctx.Env.Bag, ctx.Env.BagCtx)
			ctx.setResult(boolToU16(ok))
			return boolToU16(ok)
		}
		return 0
	})

	// --- world/encounter & world/fieldops & world/clock ---
	reg.RegisterSpecial(SpecialEnterSafariMode, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Safari != nil {
			ctx.Env.Safari.EnterSafariMode(ctx.Env.World)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialExitSafariMode, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Safari != nil {
			ctx.Env.Safari.ExitSafariMode(ctx.Env.World)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialInitRoamer, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Roamers != nil && ctx.Env.World != nil {
			var partySlice []entity.Pokemon
			if ctx.Env.Party != nil {
				partySlice = ctx.Env.Party.Mons[:]
			}
			choice := ctx.Env.World.VarGet(constants.VarRoamerPokemon)
			ctx.Env.Roamers.InitRoamer(choice, partySlice, ctx.Env.Snapshot, ctx.Env.OwCfg, ctx.Env.BattleCfg, ctx.Env.RNG)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialTryFieldPoisonWhiteOut, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Party != nil {
			out := fieldops.TryFieldPoisonWhiteOut(ctx.Env.Party.Mons[:], ctx.Env.World, ctx.Env.Snapshot, ctx.Env.OwCfg, ctx.Env.Frontier, entity.FriendshipContext{}, ctx.Env.RNG)
			return uint16(out.Result)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialSetSootopolisGymCrackedIceMetatiles, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Movement != nil {
			fieldops.SetSootopolisGymCrackedIceMetatiles(ctx.Env.Movement.MapView, ctx.Env.World)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialIsMirageIslandPresent, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Party != nil {
			ok := clock.IsMirageIslandPresent(ctx.Env.World, ctx.Env.Party.Mons[:])
			ctx.setResult(boolToU16(ok))
			return boolToU16(ok)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialUpdateShoalTideFlag, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Clock != nil && ctx.Env.Movement != nil {
			ctx.Env.Clock.UpdateShoalTideFlag(ctx.Env.World, ctx.Env.Movement.GetLastUsedWarpMapType(ctx.Env.Snapshot))
		}
		return 0
	})

	// --- mon/breeding (Daycare) y mon/pokedex ---
	reg.RegisterSpecial(SpecialGetDaycareState, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Daycare != nil {
			st := uint16(breeding.GetDaycareState(ctx.Env.Daycare))
			ctx.setResult(st)
			return st
		}
		return 0
	})
	reg.RegisterSpecial(SpecialStoreSelectedPokemonInDaycare, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Daycare != nil && ctx.Env.Party != nil && ctx.Env.World != nil {
			slot := int(ctx.Env.World.SpecialVar0x8004)
			if slot < constants.PartySize {
				dcCtx := breeding.DaycareContext{Snap: ctx.Env.Snapshot, CreateCtx: ctx.Env.CreateContext(), CapsCfg: ctx.Env.CapsCfg}
				breeding.StorePokemonInEmptyDaycareSlot(&ctx.Env.Party.Mons[slot], ctx.Env.Daycare, dcCtx)
				for i := slot; i+1 < constants.PartySize; i++ {
					ctx.Env.Party.Mons[i] = ctx.Env.Party.Mons[i+1]
				}
				ctx.Env.Party.Mons[constants.PartySize-1] = entity.Pokemon{}
				ctx.Env.Party.CalculateCount()
			}
		}
		return 0
	})
	reg.RegisterSpecial(SpecialGetDaycareCost, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Daycare != nil && ctx.Env.World != nil {
			slot := int(ctx.Env.World.SpecialVar0x8004)
			if slot < constants.DaycareMonCount {
				dcCtx := breeding.DaycareContext{Snap: ctx.Env.Snapshot, CreateCtx: ctx.Env.CreateContext(), CapsCfg: ctx.Env.CapsCfg}
				cost := breeding.GetDaycareCost(&ctx.Env.Daycare.Mons[slot], dcCtx)
				ctx.Env.World.SpecialVar0x8005 = uint16(cost)
				return uint16(cost)
			}
		}
		return 0
	})
	reg.RegisterSpecial(SpecialTakePokemonFromDaycare, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Daycare != nil && ctx.Env.Party != nil && ctx.Env.World != nil {
			slot := int(ctx.Env.World.SpecialVar0x8004)
			dcCtx := breeding.DaycareContext{Snap: ctx.Env.Snapshot, CreateCtx: ctx.Env.CreateContext(), CapsCfg: ctx.Env.CapsCfg}
			mon, sp := breeding.TakePokemonFromDaycare(ctx.Env.Daycare, slot, dcCtx)
			if sp != constants.SpeciesNone && int(ctx.Env.Party.Count) < constants.PartySize {
				ctx.Env.Party.Mons[ctx.Env.Party.Count] = mon
				ctx.Env.Party.CalculateCount()
			}
		}
		return 0
	})
	reg.RegisterSpecial(SpecialGiveEggFromDaycare, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Daycare != nil && ctx.Env.Party != nil {
			dcCtx := breeding.DaycareContext{Snap: ctx.Env.Snapshot, CreateCtx: ctx.Env.CreateContext(), CapsCfg: ctx.Env.CapsCfg}
			if egg, ok := breeding.GiveEggFromDaycare(ctx.Env.RNG, ctx.Env.Daycare, dcCtx); ok && int(ctx.Env.Party.Count) < constants.PartySize {
				ctx.Env.Party.Mons[ctx.Env.Party.Count] = egg
				ctx.Env.Party.CalculateCount()
			}
		}
		return 0
	})
	reg.RegisterSpecial(SpecialHasAllHoennMons, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Pokedex != nil {
			ok := ctx.Env.Pokedex.HasAllHoennMons(ctx.Env.Snapshot)
			ctx.setResult(boolToU16(ok))
			return boolToU16(ok)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialHasAllMons, func(ctx *ScriptContext) uint16 {
		if ctx.Env != nil && ctx.Env.Pokedex != nil {
			ok := ctx.Env.Pokedex.HasAllMons(ctx.Env.Snapshot)
			ctx.setResult(boolToU16(ok))
			return boolToU16(ok)
		}
		return 0
	})
	reg.RegisterSpecial(SpecialEnableNationalPokedex, func(ctx *ScriptContext) uint16 {
		if ws := ctx.world(); ws != nil {
			ws.FlagSet(constants.FlagSysNationalDex)
		}
		return 0
	})

	// --- Specials núcleo de src/field_specials.c ---
	registerFieldSpecials(reg)
}
