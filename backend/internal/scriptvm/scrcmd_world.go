// PBH Ref: src/scrcmd.c (objetos, movimientos, metatiles, clima, tiempo/RTC, audio, puertas, bayas, bases, puzles)
// --- cuidado revisar por ser implementacion de IA
package scriptvm

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

func (ctx *ScriptContext) cmdInitClock() bool {
	hour := int32(ctx.varGet(ctx.ScriptReadHalfword()))
	minute := int32(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Clock != nil {
		ctx.Env.Clock.SetWallClock(ctx.Env.World, hour, minute)
	}
	return false
}

func (ctx *ScriptContext) cmdDoTimeBasedEvents() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Clock != nil {
		hooks := state.TimeEventHooks{}
		if ctx.Env.Farming != nil {
			hooks.OnMinuteBerryTrees = func(mins int32) {
				ctx.Env.Farming.BerryTreeTimeUpdate(ctx.Env.Snapshot, mins, ctx.Env.RNG)
			}
		}
		if ctx.Env.Apricorns != nil {
			hooks.OnDailyApricornTrees = func() {
				ctx.Env.Apricorns.DailyResetApricornTrees()
			}
		}
		ctx.Env.Clock.DoTimeBasedEvents(ctx.Env.World, false, hooks)
	}
	return false
}

func (ctx *ScriptContext) cmdGetTime() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Clock != nil && ctx.Env.World != nil {
		local := ctx.Env.Clock.RtcCalcLocalTime()
		ctx.Env.World.SpecialVar0x8000 = uint16(local.Hours)
		ctx.Env.World.SpecialVar0x8001 = uint16(local.Minutes)
		ctx.Env.World.SpecialVar0x8002 = uint16(local.Seconds)
	}
	return false
}

func (ctx *ScriptContext) cmdPlaySE() bool {
	se := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventPlaySE, ID: se})
	return false
}

func (ctx *ScriptContext) cmdWaitSE() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitSE)
	return true
}

func (ctx *ScriptContext) cmdPlayFanfare() bool {
	fanfare := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventPlayFanfare, ID: fanfare})
	return false
}

func (ctx *ScriptContext) cmdWaitFanfare() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitFanfare)
	return true
}

func (ctx *ScriptContext) cmdPlayBGM() bool {
	song := ctx.ScriptReadHalfword()
	save := ctx.ScriptReadByte() != 0
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	if ctx.Env != nil {
		ctx.Env.CurrentBGM = song
		if save {
			ctx.Env.SavedBGM = song
		}
	}
	ctx.emit(ScriptOutputEvent{Kind: EventPlayBGM, ID: song, Aux: boolToU16(save)})
	return false
}

func (ctx *ScriptContext) cmdSaveBGM() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	song := ctx.ScriptReadHalfword()
	if ctx.Env != nil {
		ctx.Env.SavedBGM = song
	}
	ctx.emit(ScriptOutputEvent{Kind: EventSaveBGM, ID: song})
	return false
}

func (ctx *ScriptContext) cmdFadeDefaultBGM() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventFadeBGM, Aux: 0})
	return false
}

func (ctx *ScriptContext) cmdFadeNewBGM() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	song := ctx.ScriptReadHalfword()
	if ctx.Env != nil {
		ctx.Env.CurrentBGM = song
	}
	ctx.emit(ScriptOutputEvent{Kind: EventFadeBGM, ID: song, Aux: 1})
	return false
}

func (ctx *ScriptContext) cmdFadeOutBGM() bool {
	speed := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventFadeBGM, ID: uint16(speed), Aux: 2})
	return false
}

func (ctx *ScriptContext) cmdFadeInBGM() bool {
	speed := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventFadeBGM, ID: uint16(speed), Aux: 3})
	return false
}

func (ctx *ScriptContext) cmdGetPlayerXY() bool {
	varX := ctx.ScriptReadHalfword()
	varY := ctx.ScriptReadHalfword()
	if ctx.RequestEffects(ScreffV1) ||
		ctx.RequestWriteVar(constants.VarID(varX)) ||
		ctx.RequestWriteVar(constants.VarID(varY)) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		x, y := ctx.Env.Movement.PlayerGetDestCoords()
		ctx.varSet(varX, uint16(x-mapgrid.MapOffset))
		ctx.varSet(varY, uint16(y-mapgrid.MapOffset))
	}
	return false
}

func (ctx *ScriptContext) cmdAddDecoration() bool {
	decor := constants.DecorationID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.SecretBases != nil && ctx.Env.SecretBases.Inventory.DecorationAdd(ctx.Env.Snapshot, decor)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdRemoveDecoration() bool {
	decor := constants.DecorationID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.SecretBases != nil && ctx.Env.SecretBases.Inventory.DecorationRemove(ctx.Env.Snapshot, decor)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdCheckDecor() bool {
	decor := constants.DecorationID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.SecretBases != nil && ctx.Env.SecretBases.Inventory.CheckHasDecoration(ctx.Env.Snapshot, decor)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdCheckDecorSpace() bool {
	decor := constants.DecorationID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	ok := ctx.Env != nil && ctx.Env.SecretBases != nil && ctx.Env.SecretBases.Inventory.DecorationCheckSpace(ctx.Env.Snapshot, decor)
	ctx.setResult(boolToU16(ok))
	return false
}

func (ctx *ScriptContext) cmdApplyMovement(hasMap bool) bool {
	localID := ctx.varGet(ctx.ScriptReadHalfword())
	movesPtr := ctx.ScriptReadWord()
	var mapGroup, mapNum uint8
	if hasMap {
		mapGroup = ctx.ScriptReadByte()
		mapNum = ctx.ScriptReadByte()
	} else if ctx.Env != nil && ctx.Env.Movement != nil {
		mapGroup = uint8(ctx.Env.Movement.Location.MapGroup)
		mapNum = uint8(ctx.Env.Movement.Location.MapNum)
	}
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	var actions []constants.MovementAction
	if ctx.Env != nil && ctx.Env.Bundle != nil {
		actions = ctx.Env.Bundle.ReadMovementList(movesPtr)
	}
	ctx.MovingNPCID = localID
	if ctx.Env != nil && ctx.Env.Movement != nil && len(actions) > 0 {
		ctx.Env.Movement.ScriptMovementStartObjectMovementScript(constants.LocalID(localID), mapNum, mapGroup, actions)
	}
	ctx.emit(ScriptOutputEvent{
		Kind:      EventApplyMovement,
		ID:        localID,
		Aux:       (uint16(mapGroup) << 8) | uint16(mapNum),
		Movements: actions,
	})
	return false
}

func (ctx *ScriptContext) cmdWaitMovement(hasMap bool) bool {
	localID := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if hasMap {
		_ = ctx.ScriptReadByte()
		_ = ctx.ScriptReadByte()
	}
	if localID == 0 {
		localID = ctx.MovingNPCID
	}
	// Avanzar movimientos autoritativos del servidor y suspender si el cliente debe animar.
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.TickScriptMovements()
		ctx.Env.Movement.FinishAllObjectMovements()
	}
	ctx.Pause(WaitMovement)
	return true
}

func (ctx *ScriptContext) cmdRemoveObject(hasMap bool) bool {
	localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
	var mapGroup, mapNum uint8
	if hasMap {
		mapGroup = ctx.ScriptReadByte()
		mapNum = ctx.ScriptReadByte()
	} else if ctx.Env != nil && ctx.Env.Movement != nil {
		mapGroup = uint8(ctx.Env.Movement.Location.MapGroup)
		mapNum = uint8(ctx.Env.Movement.Location.MapNum)
	}
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.RemoveObjectEventByLocalIDAndMap(localID, mapNum, mapGroup)
	}
	return false
}

func (ctx *ScriptContext) cmdAddObject(hasMap bool) bool {
	localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
	var mapGroup, mapNum uint8
	if hasMap {
		mapGroup = ctx.ScriptReadByte()
		mapNum = ctx.ScriptReadByte()
	} else if ctx.Env != nil && ctx.Env.Movement != nil {
		mapGroup = uint8(ctx.Env.Movement.Location.MapGroup)
		mapNum = uint8(ctx.Env.Movement.Location.MapNum)
	}
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		wm := ctx.Env.Movement
		for i := 0; i < wm.TemplateCount; i++ {
			if wm.Templates[i].LocalID == localID {
				t := &wm.Templates[i]
				wm.SpawnObjectEvent(movement.ObjectEvent{
					Active:                    true,
					LocalID:                   t.LocalID,
					MapGroup:                  mapGroup,
					MapNum:                    mapNum,
					GraphicsID:                t.GraphicsID,
					MovementType:              t.MovementType,
					InitialCoords:             movement.Coords16{X: t.X + mapgrid.MapOffset, Y: t.Y + mapgrid.MapOffset},
					CurrentCoords:             movement.Coords16{X: t.X + mapgrid.MapOffset, Y: t.Y + mapgrid.MapOffset},
					PreviousCoords:            movement.Coords16{X: t.X + mapgrid.MapOffset, Y: t.Y + mapgrid.MapOffset},
					CurrentElevation:          t.Elevation,
					PreviousElevation:         t.Elevation,
					RangeX:                    t.MovementRangeX,
					RangeY:                    t.MovementRangeY,
					TrainerType:               t.TrainerType,
					TrainerRangeOrBerryTreeID: t.TrainerRangeOrBerryTreeID,
				})
				break
			}
		}
	}
	return false
}

func (ctx *ScriptContext) cmdSetObjectXY() bool {
	localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
	x := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	y := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		wm := ctx.Env.Movement
		if id, notFound := wm.TryGetObjectEventIDByLocalIDAndMap(localID, uint8(wm.Location.MapNum), uint8(wm.Location.MapGroup)); !notFound {
			wm.MoveObjectEventToMapCoords(&wm.ObjectEvents[id], x+mapgrid.MapOffset, y+mapgrid.MapOffset)
		}
	}
	return false
}

func (ctx *ScriptContext) cmdShowObjectAt() bool {
	localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
	mapGroup := ctx.ScriptReadByte()
	mapNum := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		if id, notFound := ctx.Env.Movement.TryGetObjectEventIDByLocalIDAndMap(localID, mapNum, mapGroup); !notFound {
			ctx.Env.Movement.ObjectEvents[id].Invisible = false
		}
	}
	return false
}

func (ctx *ScriptContext) cmdHideObjectAt() bool {
	localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
	mapGroup := ctx.ScriptReadByte()
	mapNum := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		if id, notFound := ctx.Env.Movement.TryGetObjectEventIDByLocalIDAndMap(localID, mapNum, mapGroup); !notFound {
			ctx.Env.Movement.ObjectEvents[id].Invisible = true
		}
	}
	return false
}

func (ctx *ScriptContext) cmdFacePlayer() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		wm := ctx.Env.Movement
		if int(wm.SelectedObjectEvent) < movement.ObjectEventsCount && wm.ObjectEvents[wm.SelectedObjectEvent].Active {
			dir := movement.GetOppositeDirection(wm.GetPlayerFacingDirection())
			wm.ObjectEventTurn(&wm.ObjectEvents[wm.SelectedObjectEvent], dir)
		}
	}
	return false
}

func (ctx *ScriptContext) cmdTurnObject() bool {
	localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
	dir := constants.Direction(ctx.ScriptReadByte())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		wm := ctx.Env.Movement
		if id, notFound := wm.TryGetObjectEventIDByLocalIDAndMap(localID, uint8(wm.Location.MapNum), uint8(wm.Location.MapGroup)); !notFound {
			wm.ObjectEventTurn(&wm.ObjectEvents[id], dir)
		}
	}
	return false
}

func (ctx *ScriptContext) cmdSetObjectXYPerm() bool {
	localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
	x := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	y := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetObjEventTemplateCoords(localID, x, y)
	}
	return false
}

func (ctx *ScriptContext) cmdCopyObjectXYToPerm() bool {
	localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		wm := ctx.Env.Movement
		if id, notFound := wm.TryGetObjectEventIDByLocalIDAndMap(localID, uint8(wm.Location.MapNum), uint8(wm.Location.MapGroup)); !notFound {
			obj := &wm.ObjectEvents[id]
			wm.SetObjEventTemplateCoords(localID, obj.CurrentCoords.X-mapgrid.MapOffset, obj.CurrentCoords.Y-mapgrid.MapOffset)
		}
	}
	return false
}

func (ctx *ScriptContext) cmdSetObjectMovementType() bool {
	localID := constants.LocalID(ctx.varGet(ctx.ScriptReadHalfword()))
	mt := constants.MovementType(ctx.ScriptReadByte())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetObjEventTemplateMovementType(localID, mt)
	}
	return false
}

func (ctx *ScriptContext) cmdSetObjectSubpriority() bool {
	_ = ctx.varGet(ctx.ScriptReadHalfword())
	_ = ctx.ScriptReadByte()
	_ = ctx.ScriptReadByte()
	_ = ctx.ScriptReadByte()
	return ctx.RequestEffects(ScreffV1 | ScreffHardware)
}

func (ctx *ScriptContext) cmdResetObjectSubpriority() bool {
	_ = ctx.varGet(ctx.ScriptReadHalfword())
	_ = ctx.ScriptReadByte()
	_ = ctx.ScriptReadByte()
	return ctx.RequestEffects(ScreffV1 | ScreffHardware)
}

func (ctx *ScriptContext) cmdCreateVObject() bool {
	gfx := ctx.ScriptReadHalfword()
	id := ctx.ScriptReadByte()
	x := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	y := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	_ = ctx.ScriptReadByte() // elevation
	dir := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SpawnObjectEvent(movement.ObjectEvent{
			Active:          true,
			LocalID:         constants.LocalID(id),
			GraphicsID:      constants.ObjEventGfx(gfx),
			InitialCoords:   movement.Coords16{X: x + mapgrid.MapOffset, Y: y + mapgrid.MapOffset},
			CurrentCoords:   movement.Coords16{X: x + mapgrid.MapOffset, Y: y + mapgrid.MapOffset},
			PreviousCoords:  movement.Coords16{X: x + mapgrid.MapOffset, Y: y + mapgrid.MapOffset},
			FacingDirection: constants.Direction(dir),
		})
	}
	return false
}

func (ctx *ScriptContext) cmdTurnVObject() bool {
	id := constants.LocalID(ctx.ScriptReadByte())
	dir := constants.Direction(ctx.ScriptReadByte())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		for i := range ctx.Env.Movement.ObjectEvents {
			if ctx.Env.Movement.ObjectEvents[i].Active && ctx.Env.Movement.ObjectEvents[i].LocalID == id {
				ctx.Env.Movement.ObjectEventTurn(&ctx.Env.Movement.ObjectEvents[i], dir)
				break
			}
		}
	}
	return false
}

func (ctx *ScriptContext) cmdSetBerryTree() bool {
	treeID := constants.BerryTreeID(ctx.ScriptReadByte())
	berry := ctx.ScriptReadByte()
	stage := constants.BerryStage(ctx.ScriptReadByte())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Farming != nil {
		ctx.Env.Farming.PlantBerryTree(ctx.Env.Snapshot, ctx.Env.Movement, treeID, berry, stage, false, ctx.Env.RNG, ctx.Env.TV)
	}
	return false
}

func (ctx *ScriptContext) cmdGetPokeNewsActive() bool {
	newsType := uint8(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	active := false
	if ctx.Env != nil && ctx.Env.OnPokeNewsActive != nil {
		active = ctx.Env.OnPokeNewsActive(newsType)
	}
	ctx.setResult(boolToU16(active))
	return false
}

func (ctx *ScriptContext) cmdFadeScreen() bool {
	mode := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventFadeScreen, ID: uint16(mode)})
	return false
}

func (ctx *ScriptContext) cmdFadeScreenSpeed() bool {
	mode := ctx.ScriptReadByte()
	speed := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventFadeScreen, ID: uint16(mode), Aux: uint16(speed)})
	return false
}

func (ctx *ScriptContext) cmdFadeScreenSwapBuffers() bool {
	mode := ctx.ScriptReadByte()
	speed := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventFadeScreen, ID: uint16(mode), Aux: uint16(speed), Flags: 1})
	return false
}

func (ctx *ScriptContext) cmdSetFlashLevel() bool {
	level := uint8(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetFlashLevel(int(level))
	}
	return false
}

func (ctx *ScriptContext) cmdAnimateFlash() bool {
	level := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetFlashLevel(int(level))
	}
	ctx.emit(ScriptOutputEvent{Kind: EventAnimateFlash, ID: uint16(level)})
	return false
}

func (ctx *ScriptContext) cmdDoFieldEffect() bool {
	effectID := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventFieldEffect, ID: effectID})
	return false
}

func (ctx *ScriptContext) cmdSetFieldEffectArgument() bool {
	idx := ctx.ScriptReadByte()
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	val := uint32(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.Env != nil && int(idx) < len(ctx.Env.FieldEffectArgs) {
		ctx.Env.FieldEffectArgs[idx] = val
	}
	return false
}

func (ctx *ScriptContext) cmdWaitFieldEffect() bool {
	_ = ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitFieldEffect)
	return true
}

func (ctx *ScriptContext) cmdSetRespawn() bool {
	healLoc := constants.HealLocationID(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.SetLastHealLocationWarp(ctx.Env.Snapshot, healLoc)
	}
	return false
}

func (ctx *ScriptContext) cmdPlayMonCry() bool {
	species := ctx.varGet(ctx.ScriptReadHalfword())
	effect := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventPlayMonCry, ID: species, Aux: effect})
	return false
}

func (ctx *ScriptContext) cmdWaitMonCry() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitMonCry)
	return true
}

func (ctx *ScriptContext) cmdSetMetatile() bool {
	x := int(ctx.varGet(ctx.ScriptReadHalfword())) + int(mapgrid.MapOffset)
	y := int(ctx.varGet(ctx.ScriptReadHalfword())) + int(mapgrid.MapOffset)
	metatileID := ctx.varGet(ctx.ScriptReadHalfword())
	impassable := ctx.varGet(ctx.ScriptReadHalfword()) != 0
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil && ctx.Env.Movement.MapView != nil {
		mv := ctx.Env.Movement.MapView
		if impassable {
			mv.SetMetatileIDAt(x, y, metatileID|mapgrid.MapGridCollisionMask)
		} else {
			mv.SetMetatileIDAt(x, y, metatileID)
		}
	}
	return false
}

func (ctx *ScriptContext) cmdResetWeather() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ws := ctx.world(); ws != nil {
		ws.SetSavedWeather(constants.WeatherNone)
	}
	return false
}

func (ctx *ScriptContext) cmdSetWeather() bool {
	weather := constants.Weather(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ws := ctx.world(); ws != nil {
		ws.SetSavedWeather(weather)
	}
	return false
}

func (ctx *ScriptContext) cmdDoWeather() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ws := ctx.world(); ws != nil {
		ws.DoCurrentWeather()
	}
	return false
}

func (ctx *ScriptContext) cmdSetStepCallback() bool {
	cbID := constants.StepCallback(ctx.ScriptReadByte())
	if ctx.RequestEffects(ScreffV1) {
		return true
	}
	if ctx.Env != nil && ctx.Env.FieldTasks != nil {
		ctx.Env.FieldTasks.ActivatePerStepCallback(cbID)
	}
	return false
}

func (ctx *ScriptContext) cmdSetMapLayoutIndex() bool {
	layoutIdx := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	if ctx.Env != nil {
		ctx.Env.CurrentMapLayoutIndex = layoutIdx
	}
	return false
}

func (ctx *ScriptContext) cmdOpenDoor() bool {
	x := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	y := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventOpenDoor, X: x, Y: y})
	return false
}

func (ctx *ScriptContext) cmdCloseDoor() bool {
	x := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	y := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventCloseDoor, X: x, Y: y})
	return false
}

func (ctx *ScriptContext) cmdWaitDoorAnim() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	ctx.Pause(WaitDoorAnim)
	return true
}

func (ctx *ScriptContext) cmdSetDoorOpen() bool {
	x := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	y := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventOpenDoor, X: x, Y: y, Flags: 1})
	return false
}

func (ctx *ScriptContext) cmdSetDoorClosed() bool {
	x := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	y := int16(ctx.varGet(ctx.ScriptReadHalfword()))
	if ctx.RequestEffects(ScreffV1 | ScreffSave | ScreffHardware) {
		return true
	}
	ctx.emit(ScriptOutputEvent{Kind: EventCloseDoor, X: x, Y: y, Flags: 1})
	return false
}

func (ctx *ScriptContext) cmdSetWorldMapFlag() bool {
	flag := constants.FlagID(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ws := ctx.world(); ws != nil {
		ws.FlagSet(flag)
	}
	return false
}

func (ctx *ScriptContext) cmdMoveRotatingTileObjects() bool {
	puzzleNum := ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.MoveRotatingTileObjects(uint8(puzzleNum))
	}
	return false
}

func (ctx *ScriptContext) cmdTurnRotatingTileObjects() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffSave) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.TurnRotatingTileObjects()
	}
	return false
}

func (ctx *ScriptContext) cmdInitRotatingTilePuzzle() bool {
	isTrickHouse := ctx.varGet(ctx.ScriptReadHalfword()) != 0
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.InitRotatingTilePuzzle(isTrickHouse)
	}
	return false
}

func (ctx *ScriptContext) cmdFreeRotatingTilePuzzle() bool {
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		ctx.Env.Movement.FreeRotatingTilePuzzle()
	}
	return false
}

func (ctx *ScriptContext) cmdHideFollower() bool {
	_ = ctx.varGet(ctx.ScriptReadHalfword())
	if ctx.RequestEffects(ScreffV1 | ScreffHardware) {
		return true
	}
	if ctx.Env != nil && ctx.Env.Movement != nil {
		if f := ctx.Env.Movement.GetFollowerObject(); f != nil {
			f.Invisible = true
		}
	}
	return false
}

func boolToU16(v bool) uint16 {
	if v {
		return 1
	}
	return 0
}
