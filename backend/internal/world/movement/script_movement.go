// PBH Ref: src/script_movement.c, include/script_movement.h
package movement

import "github.com/F4nk1/pokemno/backend/internal/constants"

const scriptMovementSlotEmpty uint8 = 0xFF

// ScriptMovementSlot representa una secuencia activa de MovementActions asignada a un ObjectEvent.
type ScriptMovementSlot struct {
	ObjEventID uint8
	Script     []constants.MovementAction
	Cursor     int
	Finished   bool
}

// ScriptMovementRunner ejecuta en paralelo hasta ObjectEventsCount scripts de movimiento (PBH: ScriptMovement_*).
type ScriptMovementRunner struct {
	Active bool
	Slots  [ObjectEventsCount]ScriptMovementSlot
}

// Reset limpia todos los slots y desactiva el ejecutor.
func (r *ScriptMovementRunner) Reset() {
	r.Active = false
	for i := range r.Slots {
		r.Slots[i] = ScriptMovementSlot{ObjEventID: scriptMovementSlotEmpty}
	}
}

func (r *ScriptMovementRunner) findSlotByObjEventID(objEventID uint8) int {
	for i := range r.Slots {
		if r.Slots[i].ObjEventID == objEventID {
			return i
		}
	}
	return ObjectEventsCount
}

func (r *ScriptMovementRunner) addMovement(slotIdx int, objEventID uint8, script []constants.MovementAction) {
	copied := make([]constants.MovementAction, len(script))
	copy(copied, script)
	r.Slots[slotIdx] = ScriptMovementSlot{
		ObjEventID: objEventID,
		Script:     copied,
		Cursor:     0,
		Finished:   false,
	}
}

// ScriptMovementStartObjectMovementScript inicia una secuencia de movimientos sobre un ObjectEvent.
// Siguiendo la convención exacta de PBH (ScriptMovement_StartObjectMovementScript), devuelve true si
// falló al iniciar (objeto inexistente, ya en movimiento sin terminar o sin slots libres) y false si tuvo éxito.
func (wm *WorldMovement) ScriptMovementStartObjectMovementScript(localID constants.LocalID, mapNum, mapGroup uint8, movementScript []constants.MovementAction) bool {
	objID, notFound := wm.TryGetObjectEventIDByLocalIDAndMap(localID, mapNum, mapGroup)
	if notFound {
		return true
	}
	if !wm.ScriptMovement.Active {
		wm.ScriptMovement.Reset()
		wm.ScriptMovement.Active = true
	}

	slot := wm.ScriptMovement.findSlotByObjEventID(objID)
	if slot != ObjectEventsCount {
		if !wm.ScriptMovement.Slots[slot].Finished {
			return true
		}
		wm.ScriptMovement.addMovement(slot, objID, movementScript)
		return false
	}

	freeSlot := wm.ScriptMovement.findSlotByObjEventID(scriptMovementSlotEmpty)
	if freeSlot == ObjectEventsCount {
		return true
	}
	wm.ScriptMovement.addMovement(freeSlot, objID, movementScript)
	return false
}

// ScriptMovementIsObjectMovementFinished devuelve true si el objeto no tiene script activo o ya lo completó
// (PBH: ScriptMovement_IsObjectMovementFinished).
func (wm *WorldMovement) ScriptMovementIsObjectMovementFinished(localID constants.LocalID, mapNum, mapGroup uint8) bool {
	objID, notFound := wm.TryGetObjectEventIDByLocalIDAndMap(localID, mapNum, mapGroup)
	if notFound || !wm.ScriptMovement.Active {
		return true
	}
	slot := wm.ScriptMovement.findSlotByObjEventID(objID)
	if slot == ObjectEventsCount {
		return true
	}
	return wm.ScriptMovement.Slots[slot].Finished
}

// ScriptMovementIsAllObjectMovementFinished devuelve true cuando todos los scripts de movimiento activos
// han alcanzado MOVEMENT_ACTION_STEP_END (PBH: ScriptMovement_IsAllObjectMovementFinished).
func (wm *WorldMovement) ScriptMovementIsAllObjectMovementFinished() bool {
	if !wm.ScriptMovement.Active {
		return true
	}
	for i := range wm.ScriptMovement.Slots {
		slot := &wm.ScriptMovement.Slots[i]
		if slot.ObjEventID != scriptMovementSlotEmpty && !slot.Finished {
			return false
		}
	}
	return true
}

// ScriptMovementUnfreezeObjectEvents descongela todos los objetos controlados por scripts de movimiento
// y detiene la tarea (PBH: ScriptMovement_UnfreezeObjectEvents).
func (wm *WorldMovement) ScriptMovementUnfreezeObjectEvents() {
	if !wm.ScriptMovement.Active {
		return
	}
	for i := range wm.ScriptMovement.Slots {
		objID := wm.ScriptMovement.Slots[i].ObjEventID
		if objID != scriptMovementSlotEmpty && int(objID) < ObjectEventsCount {
			UnfreezeObjectEvent(&wm.ObjectEvents[objID])
		}
	}
	wm.ScriptMovement.Reset()
}

// TickScriptMovements avanza un paso de los scripts de movimiento activos (PBH: ScriptMovement_MoveObjects + TakeStep).
func (wm *WorldMovement) TickScriptMovements() {
	if !wm.ScriptMovement.Active {
		return
	}
	for i := range wm.ScriptMovement.Slots {
		slot := &wm.ScriptMovement.Slots[i]
		if slot.ObjEventID == scriptMovementSlotEmpty || slot.Finished {
			continue
		}
		wm.scriptMovementTakeStep(i)
	}
}

func (wm *WorldMovement) scriptMovementTakeStep(slotIdx int) {
	slot := &wm.ScriptMovement.Slots[slotIdx]
	if int(slot.ObjEventID) >= ObjectEventsCount {
		slot.Finished = true
		return
	}
	obj := &wm.ObjectEvents[slot.ObjEventID]

	if ObjectEventIsHeldMovementActive(obj) && !wm.ObjectEventClearHeldMovementIfFinished(obj) {
		// PBH: OW_FOLLOWERS_SCRIPT_MOVEMENT — si un NPC en movimiento de script colisiona con un Pokémon
		// acompañante activo, lo devuelve a su Poké Ball.
		if wm.OwCfg.FollowersScriptMovement && !obj.IsPlayer && obj.ActionTimer == 1 {
			collID := wm.GetObjectObjectCollidesWith(obj, 0, 0, true)
			if collID < ObjectEventsCount {
				follower := &wm.ObjectEvents[collID]
				if follower.MovementType == constants.MovementTypeFollowPlayer && !follower.Invisible {
					wm.ObjectEventClearHeldMovement(follower)
					wm.ScriptMovementStartObjectMovementScript(
						follower.LocalID,
						follower.MapNum,
						follower.MapGroup,
						[]constants.MovementAction{
							constants.MovementActionEnterPokeball,
							constants.MovementActionStepEnd,
						},
					)
				}
			}
		}
		return
	}

	var nextAction constants.MovementAction
	if slot.Cursor >= len(slot.Script) {
		nextAction = constants.MovementActionStepEnd
	} else {
		nextAction = slot.Script[slot.Cursor]
	}

	if nextAction == constants.MovementActionStepEnd {
		slot.Finished = true
		FreezeObjectEvent(obj)
		return
	}

	if !wm.ObjectEventSetHeldMovement(obj, nextAction) {
		slot.Cursor++
	}
}
