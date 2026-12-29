// PBH Ref: src/event_object_lock.c, include/event_object_lock.h
package movement

import "github.com/F4nk1/pokemno/backend/internal/constants"

// ObjectLockMode identifica qué tarea de bloqueo de objetos está activa.
type ObjectLockMode uint8

const (
	ObjectLockNone ObjectLockMode = iota
	ObjectLockPlayer
	ObjectLockSelectedAndPlayer
	ObjectLockApproachingTrainers
)

// ObjectLockState almacena el estado de las tareas Task_FreezePlayer / Task_FreezeSelectedObjectAndPlayer /
// Task_FreezeObjectAndPlayer sin globales (PBH: src/event_object_lock.c).
type ObjectLockState struct {
	Active          bool
	Mode            ObjectLockMode
	PlayerFrozen    bool
	ObjectFrozen    bool
	ObjectID        uint8
	HasSecondObject bool
	Object2Frozen   bool
	Object2ID       uint8
}

// IsPlayerStandingStill devuelve true si el avatar no está en transición de tile (PBH: IsPlayerStandingStill).
func (wm *WorldMovement) IsPlayerStandingStill() bool {
	return wm.PlayerAvatar.TileTransitionState != TTileTransition
}

// FreezeObjectsWaitForPlayer congela todos los NPCs y espera a que el jugador quede quieto para congelarlo
// (PBH: FreezeObjects_WaitForPlayer).
func (wm *WorldMovement) FreezeObjectsWaitForPlayer() {
	wm.FreezeObjectEvents()
	wm.ObjectLock = ObjectLockState{
		Active: true,
		Mode:   ObjectLockPlayer,
	}
}

// IsFreezePlayerFinished avanza la espera de congelado del jugador y lo detiene al finalizar (PBH: IsFreezePlayerFinished).
func (wm *WorldMovement) IsFreezePlayerFinished() bool {
	if wm.ObjectLock.Active && wm.ObjectLock.Mode == ObjectLockPlayer {
		return false
	}
	wm.StopPlayerAvatar()
	return true
}

// FreezeObjectsWaitForPlayerAndSelected congela todos los objetos salvo el seleccionado y el jugador,
// y congela ambos en cuanto terminan su paso actual (PBH: FreezeObjects_WaitForPlayerAndSelected).
func (wm *WorldMovement) FreezeObjectsWaitForPlayerAndSelected() {
	sel := wm.SelectedObjectEvent
	wm.FreezeObjectEventsExceptOne(sel)
	wm.ObjectLock = ObjectLockState{
		Active:   true,
		Mode:     ObjectLockSelectedAndPlayer,
		ObjectID: sel,
	}
	if int(sel) < ObjectEventsCount && !wm.ObjectEvents[sel].SingleMovementActive {
		FreezeObjectEvent(&wm.ObjectEvents[sel])
		wm.ObjectLock.ObjectFrozen = true
	}
}

// IsFreezeSelectedObjectAndPlayerFinished indica si la espera de jugador + objeto seleccionado concluyó
// (PBH: IsFreezeSelectedObjectAndPlayerFinished).
func (wm *WorldMovement) IsFreezeSelectedObjectAndPlayerFinished() bool {
	if wm.ObjectLock.Active && wm.ObjectLock.Mode == ObjectLockSelectedAndPlayer {
		return false
	}
	wm.StopPlayerAvatar()
	return true
}

// FreezeForApproachingTrainers congela todos los objetos salvo los entrenadores que se aproximan (1 o 2)
// y el jugador, manteniendo descongelado al Pokémon acompañante (PBH: FreezeForApproachingTrainers).
func (wm *WorldMovement) FreezeForApproachingTrainers(trainerObjID1, trainerObjID2, numTrainers uint8) {
	follower := wm.GetFollowerObject()

	if numTrainers == 2 {
		wm.FreezeObjectEventsExceptTwo(trainerObjID1, trainerObjID2)
		wm.ObjectLock = ObjectLockState{
			Active:          true,
			Mode:            ObjectLockApproachingTrainers,
			ObjectID:        trainerObjID1,
			HasSecondObject: true,
			Object2ID:       trainerObjID2,
		}
		if int(trainerObjID1) < ObjectEventsCount && !wm.ObjectEvents[trainerObjID1].SingleMovementActive {
			FreezeObjectEvent(&wm.ObjectEvents[trainerObjID1])
			wm.ObjectLock.ObjectFrozen = true
		}
		if int(trainerObjID2) < ObjectEventsCount && !wm.ObjectEvents[trainerObjID2].SingleMovementActive {
			FreezeObjectEvent(&wm.ObjectEvents[trainerObjID2])
			wm.ObjectLock.Object2Frozen = true
		}
	} else {
		wm.FreezeObjectEventsExceptOne(trainerObjID1)
		wm.ObjectLock = ObjectLockState{
			Active:   true,
			Mode:     ObjectLockApproachingTrainers,
			ObjectID: trainerObjID1,
		}
		if int(trainerObjID1) < ObjectEventsCount && !wm.ObjectEvents[trainerObjID1].SingleMovementActive {
			FreezeObjectEvent(&wm.ObjectEvents[trainerObjID1])
			wm.ObjectLock.ObjectFrozen = true
		}
	}

	if follower != nil {
		UnfreezeObjectEvent(follower)
	}
}

// IsFreezeObjectAndPlayerFinished devuelve true cuando concluyó el bloqueo de entrenadores aproximándose
// (PBH: IsFreezeObjectAndPlayerFinished).
func (wm *WorldMovement) IsFreezeObjectAndPlayerFinished() bool {
	if wm.ObjectLock.Active && wm.ObjectLock.Mode == ObjectLockApproachingTrainers {
		return false
	}
	wm.StopPlayerAvatar()
	return true
}

// TickObjectLock avanza un tick de la tarea activa de bloqueo (PBH: Task_FreezePlayer / Task_FreezeSelectedObjectAndPlayer / Task_FreezeObjectAndPlayer).
func (wm *WorldMovement) TickObjectLock() {
	if !wm.ObjectLock.Active {
		return
	}
	switch wm.ObjectLock.Mode {
	case ObjectLockPlayer:
		if wm.IsPlayerStandingStill() {
			wm.PlayerFreeze()
			wm.ObjectLock = ObjectLockState{}
		}
	case ObjectLockSelectedAndPlayer:
		if !wm.ObjectLock.PlayerFrozen && wm.IsPlayerStandingStill() {
			wm.PlayerFreeze()
			wm.ObjectLock.PlayerFrozen = true
		}
		id := wm.ObjectLock.ObjectID
		if !wm.ObjectLock.ObjectFrozen && (int(id) >= ObjectEventsCount || !wm.ObjectEvents[id].SingleMovementActive) {
			if int(id) < ObjectEventsCount {
				FreezeObjectEvent(&wm.ObjectEvents[id])
			}
			wm.ObjectLock.ObjectFrozen = true
		}
		if wm.ObjectLock.PlayerFrozen && wm.ObjectLock.ObjectFrozen {
			wm.ObjectLock = ObjectLockState{}
		}
	case ObjectLockApproachingTrainers:
		if !wm.ObjectLock.PlayerFrozen && wm.IsPlayerStandingStill() {
			wm.PlayerFreeze()
			wm.ObjectLock.PlayerFrozen = true
		}
		id1 := wm.ObjectLock.ObjectID
		if !wm.ObjectLock.ObjectFrozen && (int(id1) >= ObjectEventsCount || !wm.ObjectEvents[id1].SingleMovementActive) {
			if int(id1) < ObjectEventsCount {
				FreezeObjectEvent(&wm.ObjectEvents[id1])
			}
			wm.ObjectLock.ObjectFrozen = true
		}
		done2 := true
		if wm.ObjectLock.HasSecondObject {
			id2 := wm.ObjectLock.Object2ID
			if !wm.ObjectLock.Object2Frozen && (int(id2) >= ObjectEventsCount || !wm.ObjectEvents[id2].SingleMovementActive) {
				if int(id2) < ObjectEventsCount {
					FreezeObjectEvent(&wm.ObjectEvents[id2])
				}
				wm.ObjectLock.Object2Frozen = true
			}
			done2 = wm.ObjectLock.Object2Frozen
		}
		if wm.ObjectLock.PlayerFrozen && wm.ObjectLock.ObjectFrozen && done2 {
			wm.ObjectLock = ObjectLockState{}
		}
	}
}

// ScriptUnfreezeObjectEvents libera el movimiento del jugador, detiene scripts de movimiento y descongela objetos
// (PBH: ScriptUnfreezeObjectEvents).
func (wm *WorldMovement) ScriptUnfreezeObjectEvents() {
	playerObjID := wm.GetObjectEventIDByLocalIDAndMap(constants.LocalIDPlayer, 0, 0)
	if int(playerObjID) < ObjectEventsCount {
		wm.ObjectEventClearHeldMovementIfFinished(&wm.ObjectEvents[playerObjID])
	}
	wm.ScriptMovementUnfreezeObjectEvents()
	wm.UnfreezeObjectEvents()
}

// UnionRoomUnlockPlayerAndChatPartner libera jugador e interlocutor en Sala Unión (PBH: UnionRoom_UnlockPlayerAndChatPartner).
func (wm *WorldMovement) UnionRoomUnlockPlayerAndChatPartner() {
	if int(wm.SelectedObjectEvent) < ObjectEventsCount && wm.ObjectEvents[wm.SelectedObjectEvent].Active {
		wm.ObjectEventClearHeldMovementIfFinished(&wm.ObjectEvents[wm.SelectedObjectEvent])
	}
	playerObjID := wm.GetObjectEventIDByLocalIDAndMap(constants.LocalIDPlayer, 0, 0)
	if int(playerObjID) < ObjectEventsCount {
		wm.ObjectEventClearHeldMovementIfFinished(&wm.ObjectEvents[playerObjID])
	}
	wm.ScriptMovementUnfreezeObjectEvents()
	wm.UnfreezeObjectEvents()
}

// ScriptFacePlayer gira el objeto seleccionado hacia la dirección opuesta a gSpecialVar_Facing (PBH: Script_FacePlayer).
func (wm *WorldMovement) ScriptFacePlayer() {
	if int(wm.SelectedObjectEvent) >= ObjectEventsCount || wm.World == nil {
		return
	}
	wm.ObjectEventFaceOppositeDirection(&wm.ObjectEvents[wm.SelectedObjectEvent], constants.Direction(wm.World.SpecialVarFacing))
}

// ScriptClearHeldMovement limpia el movimiento retenido del objeto seleccionado si está activo (PBH: Script_ClearHeldMovement).
func (wm *WorldMovement) ScriptClearHeldMovement() {
	if int(wm.SelectedObjectEvent) >= ObjectEventsCount {
		return
	}
	wm.ObjectEventClearHeldMovementIfActive(&wm.ObjectEvents[wm.SelectedObjectEvent])
}

// FreezeObjectEventsExceptTwo congela todos los objetos activos salvo dos IDs exentos (PBH: FreezeObjectEventsExceptTwo).
func (wm *WorldMovement) FreezeObjectEventsExceptTwo(exemptID1, exemptID2 uint8) {
	for i := 0; i < ObjectEventsCount; i++ {
		if uint8(i) != exemptID1 && uint8(i) != exemptID2 && wm.ObjectEvents[i].Active {
			FreezeObjectEvent(&wm.ObjectEvents[i])
		}
	}
}

// ObjectEventFaceOppositeDirection gira obj hacia la dirección opuesta a dir (PBH: ObjectEventFaceOppositeDirection).
func (wm *WorldMovement) ObjectEventFaceOppositeDirection(obj *ObjectEvent, dir constants.Direction) {
	wm.ObjectEventTurn(obj, GetOppositeDirection(dir))
}

// ObjectEventClearHeldMovementIfActive cancela la acción retenida de obj si está activa (PBH: ObjectEventClearHeldMovementIfActive).
func (wm *WorldMovement) ObjectEventClearHeldMovementIfActive(obj *ObjectEvent) {
	if obj != nil && obj.HeldMovementActive {
		wm.ObjectEventClearHeldMovement(obj)
	}
}

// RemoveObjectEventByLocalIDAndMap elimina el ObjectEvent correspondiente si está activo (PBH: RemoveObjectEventByLocalIdAndMap).
func (wm *WorldMovement) RemoveObjectEventByLocalIDAndMap(localID constants.LocalID, mapNum, mapGroup uint8) {
	objID := wm.GetObjectEventIDByLocalIDAndMap(localID, mapNum, mapGroup)
	if int(objID) < ObjectEventsCount {
		wm.RemoveObjectEvent(&wm.ObjectEvents[objID])
	}
}
