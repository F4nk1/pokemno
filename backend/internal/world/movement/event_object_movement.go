// PBH Ref: src/event_object_movement.c, include/event_object_movement.h (pool de ObjectEvents, colisiones, elevaciones, escaleras laterales, seguidores)
package movement

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
)

// ClearObjectEvents limpia todos los slots del pool de objetos de evento.
func (wm *WorldMovement) ClearObjectEvents() {
	wm.ObjectEvents = [ObjectEventsCount]ObjectEvent{}
	wm.SelectedObjectEvent = 0
}

// PlayerObjectEvent devuelve el puntero al ObjectEvent del jugador si es válido.
func (wm *WorldMovement) PlayerObjectEvent() *ObjectEvent {
	id := wm.PlayerAvatar.ObjectEventID
	if int(id) >= ObjectEventsCount || !wm.ObjectEvents[id].Active {
		return nil
	}
	return &wm.ObjectEvents[id]
}

// GetFirstInactiveObjectEventID devuelve el primer índice libre o ObjectEventsCount si está lleno.
func (wm *WorldMovement) GetFirstInactiveObjectEventID() uint8 {
	for i := uint8(0); i < ObjectEventsCount; i++ {
		if !wm.ObjectEvents[i].Active {
			return i
		}
	}
	return ObjectEventsCount
}

// SpawnObjectEvent instancia un ObjectEvent en el primer slot libre y devuelve su índice (o ObjectEventsCount).
func (wm *WorldMovement) SpawnObjectEvent(obj ObjectEvent) uint8 {
	id := wm.GetFirstInactiveObjectEventID()
	if id >= ObjectEventsCount {
		return ObjectEventsCount
	}
	obj.Active = true
	if obj.FacingDirection == constants.DirNone {
		obj.FacingDirection = MovementTypeInitialDirection(obj.MovementType)
	}
	if obj.MovementDirection == constants.DirNone {
		obj.MovementDirection = obj.FacingDirection
	}
	if obj.PreviousCoords == (Coords16{}) && obj.CurrentCoords != (Coords16{}) {
		obj.PreviousCoords = obj.CurrentCoords
	}
	if obj.InitialCoords == (Coords16{}) && obj.CurrentCoords != (Coords16{}) {
		obj.InitialCoords = obj.CurrentCoords
	}
	if wm.MapView != nil {
		obj.CurrentMetatileBehavior = wm.MapView.GetMetatileBehaviorAt(int(obj.CurrentCoords.X), int(obj.CurrentCoords.Y))
		obj.PreviousMetatileBehavior = obj.CurrentMetatileBehavior
		if obj.CurrentElevation == 0 {
			elev := wm.MapView.GetElevationAt(int(obj.CurrentCoords.X), int(obj.CurrentCoords.Y))
			if elev != 0 {
				obj.CurrentElevation = elev
			}
		}
		obj.PreviousElevation = obj.CurrentElevation
	}
	wm.ObjectEvents[id] = obj
	return id
}

// RemoveObjectEvent desactiva un objeto de evento del pool (PBH: RemoveObjectEvent).
func (wm *WorldMovement) RemoveObjectEvent(obj *ObjectEvent) {
	if obj == nil {
		return
	}
	*obj = ObjectEvent{}
}

// GetObjectEventIDByLocalIDAndMap busca el índice del objeto con (localID, mapNum, mapGroup)
// (PBH: GetObjectEventIdByLocalIdAndMap). Si localID == LocalIDPlayer ignora mapa.
func (wm *WorldMovement) GetObjectEventIDByLocalIDAndMap(localID constants.LocalID, mapNum, mapGroup uint8) uint8 {
	if localID == constants.LocalIDPlayer {
		for i := uint8(0); i < ObjectEventsCount; i++ {
			if wm.ObjectEvents[i].Active && wm.ObjectEvents[i].LocalID == constants.LocalIDPlayer {
				return i
			}
		}
		return ObjectEventsCount
	}
	for i := uint8(0); i < ObjectEventsCount; i++ {
		obj := &wm.ObjectEvents[i]
		if obj.Active && obj.LocalID == localID && obj.MapNum == mapNum && obj.MapGroup == mapGroup {
			return i
		}
	}
	return ObjectEventsCount
}

// TryGetObjectEventIDByLocalIDAndMap devuelve true si NO encontró el objeto (convención booleana PBH: TRUE=error/not found).
func (wm *WorldMovement) TryGetObjectEventIDByLocalIDAndMap(localID constants.LocalID, mapNum, mapGroup uint8) (uint8, bool) {
	id := wm.GetObjectEventIDByLocalIDAndMap(localID, mapNum, mapGroup)
	return id, id == ObjectEventsCount
}

// GetObjectEventIDByLocalID busca por LocalID en el mapa actual.
func (wm *WorldMovement) GetObjectEventIDByLocalID(localID constants.LocalID) uint8 {
	for i := uint8(0); i < ObjectEventsCount; i++ {
		if wm.ObjectEvents[i].Active && wm.ObjectEvents[i].LocalID == localID {
			return i
		}
	}
	return ObjectEventsCount
}

// GetObjectEventIDByXY busca un objeto activo en las coordenadas (x, y) (PBH: GetObjectEventIdByXY).
func (wm *WorldMovement) GetObjectEventIDByXY(x, y int16) uint8 {
	for i := uint8(0); i < ObjectEventsCount; i++ {
		obj := &wm.ObjectEvents[i]
		if !obj.Active {
			continue
		}
		if (obj.CurrentCoords.X == x && obj.CurrentCoords.Y == y) ||
			(obj.PreviousCoords.X == x && obj.PreviousCoords.Y == y) {
			return i
		}
	}
	return ObjectEventsCount
}

// GetObjectEventIDByPosition busca un objeto activo compatible con elevación en (x, y) (PBH: GetObjectEventIdByPosition).
func (wm *WorldMovement) GetObjectEventIDByPosition(x, y int16, elevation uint8) uint8 {
	for i := uint8(0); i < ObjectEventsCount; i++ {
		obj := &wm.ObjectEvents[i]
		if !obj.Active {
			continue
		}
		if (obj.CurrentCoords.X == x && obj.CurrentCoords.Y == y) ||
			(obj.PreviousCoords.X == x && obj.PreviousCoords.Y == y) {
			if AreElevationsCompatible(elevation, obj.CurrentElevation) {
				return i
			}
		}
	}
	return ObjectEventsCount
}

// MoveObjectEventToMapCoords teletransporta un objeto a (x, y) actualizando prev/curr y metatile (PBH: MoveObjectEventToMapCoords).
func (wm *WorldMovement) MoveObjectEventToMapCoords(obj *ObjectEvent, x, y int16) {
	if obj == nil {
		return
	}
	obj.PreviousCoords = Coords16{X: x, Y: y}
	obj.CurrentCoords = Coords16{X: x, Y: y}
	if wm.MapView != nil {
		mb := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
		obj.PreviousMetatileBehavior = mb
		obj.CurrentMetatileBehavior = mb
		elev := wm.MapView.GetElevationAt(int(x), int(y))
		if elev != mapgrid.ElevationTransition && elev != mapgrid.ElevationMultiLevel {
			obj.PreviousElevation = elev
			obj.CurrentElevation = elev
		}
	}
}

// ShiftObjectEventCoords actualiza PreviousCoords = CurrentCoords y asigna CurrentCoords = (x, y) (PBH: ShiftObjectEventCoords).
func (wm *WorldMovement) ShiftObjectEventCoords(obj *ObjectEvent, x, y int16) {
	if obj == nil {
		return
	}
	obj.PreviousCoords = obj.CurrentCoords
	obj.CurrentCoords = Coords16{X: x, Y: y}
	if wm.MapView != nil {
		obj.PreviousMetatileBehavior = obj.CurrentMetatileBehavior
		obj.CurrentMetatileBehavior = wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
		elev := wm.MapView.GetElevationAt(int(x), int(y))
		if elev != mapgrid.ElevationTransition && elev != mapgrid.ElevationMultiLevel {
			obj.PreviousElevation = obj.CurrentElevation
			obj.CurrentElevation = elev
		}
	}
}

// ObjectEventTurn orienta al objeto hacia dir respetando FacingDirectionLocked (PBH: ObjectEventTurn).
func (wm *WorldMovement) ObjectEventTurn(obj *ObjectEvent, dir constants.Direction) {
	if obj == nil || dir == constants.DirNone {
		return
	}
	if !obj.FacingDirectionLocked {
		obj.FacingDirection = dir
	}
	obj.PreviousMovementDirection = obj.MovementDirection
	obj.MovementDirection = dir
}

// ObjectEventSetDirection fija dirección de movimiento y mirada (PBH: SetObjectEventDirection).
func (wm *WorldMovement) ObjectEventSetDirection(obj *ObjectEvent, dir constants.Direction) {
	if obj == nil || dir == constants.DirNone {
		return
	}
	obj.FacingDirection = dir
	obj.MovementDirection = dir
}

// ObjectEventSetGraphicsID cambia el gráfico del objeto (PBH: ObjectEventSetGraphicsId).
func (wm *WorldMovement) ObjectEventSetGraphicsID(obj *ObjectEvent, gfx constants.ObjEventGfx) {
	if obj != nil {
		obj.GraphicsID = gfx
	}
}

// AreElevationsCompatible determina si dos elevaciones pueden colisionar/interactuar (PBH: AreElevationsCompatible).
func AreElevationsCompatible(a, b uint8) bool {
	if a == mapgrid.ElevationTransition || b == mapgrid.ElevationTransition ||
		a == mapgrid.ElevationMultiLevel || b == mapgrid.ElevationMultiLevel {
		return true
	}
	return a == b
}

// IsElevationMismatchAt verifica incompatibilidad de elevación entre elevation y la celda (x, y) (PBH: IsElevationMismatchAt).
func (wm *WorldMovement) IsElevationMismatchAt(elevation uint8, x, y int16) bool {
	if wm.MapView == nil {
		return false
	}
	if elevation == mapgrid.ElevationTransition || elevation == mapgrid.ElevationMultiLevel {
		return false
	}
	targetElev := wm.MapView.GetElevationAt(int(x), int(y))
	if targetElev == mapgrid.ElevationTransition || targetElev == mapgrid.ElevationMultiLevel {
		return false
	}
	return targetElev != elevation
}

// IsCoordOutsideObjectEventMovementRange verifica si (x, y) sale del rango de patrulla del NPC (PBH: IsCoordOutsideObjectEventMovementRange).
func IsCoordOutsideObjectEventMovementRange(obj *ObjectEvent, x, y int16) bool {
	if obj == nil {
		return false
	}
	if obj.RangeX != 0 {
		left := obj.InitialCoords.X - int16(obj.RangeX)
		right := obj.InitialCoords.X + int16(obj.RangeX)
		if left > x || right < x {
			return true
		}
	}
	if obj.RangeY != 0 {
		top := obj.InitialCoords.Y - int16(obj.RangeY)
		bottom := obj.InitialCoords.Y + int16(obj.RangeY)
		if top > y || bottom < y {
			return true
		}
	}
	return false
}

func isDirectionBlocked(mb constants.MetatileBehavior, dir constants.Direction) bool {
	switch dir {
	case constants.DirSouth:
		return mapgrid.MetatileBehaviorIsSouthBlocked(mb)
	case constants.DirNorth:
		return mapgrid.MetatileBehaviorIsNorthBlocked(mb)
	case constants.DirWest:
		return mapgrid.MetatileBehaviorIsWestBlocked(mb)
	case constants.DirEast:
		return mapgrid.MetatileBehaviorIsEastBlocked(mb)
	default:
		return false
	}
}

func isOppositeDirectionBlocked(mb constants.MetatileBehavior, dir constants.Direction) bool {
	return isDirectionBlocked(mb, GetOppositeDirection(dir))
}

// IsMetatileDirectionallyImpassable comprueba muros direccionales de entrada y salida (PBH: IsMetatileDirectionallyImpassable).
func (wm *WorldMovement) IsMetatileDirectionallyImpassable(obj *ObjectEvent, x, y int16, dir constants.Direction) bool {
	if wm.MapView == nil || obj == nil {
		return false
	}
	nextBehavior := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
	return isOppositeDirectionBlocked(obj.CurrentMetatileBehavior, dir) ||
		isDirectionBlocked(nextBehavior, dir)
}

// GetLedgeJumpDirection devuelve dir si el metatile en (x, y) es un desnivel saltable en esa dirección (PBH: GetLedgeJumpDirection).
func (wm *WorldMovement) GetLedgeJumpDirection(x, y int16, dir constants.Direction) constants.Direction {
	if wm.MapView == nil {
		return constants.DirNone
	}
	mb := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
	switch dir {
	case constants.DirSouth:
		if mapgrid.MetatileBehaviorIsJumpSouth(mb) {
			return constants.DirSouth
		}
	case constants.DirNorth:
		if mapgrid.MetatileBehaviorIsJumpNorth(mb) {
			return constants.DirNorth
		}
	case constants.DirWest:
		if mapgrid.MetatileBehaviorIsJumpWest(mb) {
			return constants.DirWest
		}
	case constants.DirEast:
		if mapgrid.MetatileBehaviorIsJumpEast(mb) {
			return constants.DirEast
		}
	}
	return constants.DirNone
}

// GetObjectObjectCollidesWith devuelve el índice del ObjectEvent con el que colisiona obj en (x, y),
// o ObjectEventsCount si no hay colisión (PBH: GetObjectObjectCollidesWith).
func (wm *WorldMovement) GetObjectObjectCollidesWith(obj *ObjectEvent, x, y int16, addCoords bool) uint8 {
	if obj == nil {
		return ObjectEventsCount
	}
	if obj.LocalID == constants.ObjEventIDFollower {
		return ObjectEventsCount
	}
	if addCoords {
		x += obj.CurrentCoords.X
		y += obj.CurrentCoords.Y
	}
	playerObj := wm.PlayerObjectEvent()
	for i := uint8(0); i < ObjectEventsCount; i++ {
		cur := &wm.ObjectEvents[i]
		if !cur.Active || cur == obj {
			continue
		}
		if cur.MovementType == constants.MovementTypeFollowPlayer && obj == playerObj {
			continue
		}
		if wm.FollowerNPCIsCollisionExempt(cur, obj) {
			continue
		}
		if (cur.CurrentCoords.X == x && cur.CurrentCoords.Y == y) ||
			(cur.PreviousCoords.X == x && cur.PreviousCoords.Y == y) {
			if AreElevationsCompatible(obj.CurrentElevation, cur.CurrentElevation) {
				return i
			}
		}
	}
	return ObjectEventsCount
}

// DoesObjectCollideWithObjectAt indica si obj choca con otro objeto en (x, y) (PBH: DoesObjectCollideWithObjectAt).
func (wm *WorldMovement) DoesObjectCollideWithObjectAt(obj *ObjectEvent, x, y int16) bool {
	return wm.GetObjectObjectCollidesWith(obj, x, y, false) < ObjectEventsCount
}

func (wm *WorldMovement) getVanillaCollision(obj *ObjectEvent, x, y int16, dir constants.Direction) Collision {
	if IsCoordOutsideObjectEventMovementRange(obj, x, y) {
		return CollisionOutsideRange
	}
	if wm.MapView != nil {
		if wm.MapView.GetCollisionAt(int(x), int(y)) != 0 ||
			wm.MapView.GetMapBorderIDAt(int(x), int(y)) == constants.ConnectionInvalid ||
			wm.IsMetatileDirectionallyImpassable(obj, x, y, dir) {
			return CollisionImpassable
		}
		if obj.TrackedByCamera && !wm.MapView.CanCameraMoveInDirection(dir) {
			return CollisionImpassable
		}
	}
	if wm.IsElevationMismatchAt(obj.CurrentElevation, x, y) {
		return CollisionElevationMismatch
	}
	if wm.DoesObjectCollideWithObjectAt(obj, x, y) {
		return CollisionObjectEvent
	}
	return CollisionNone
}

func (wm *WorldMovement) getSidewaysStairsCollision(dir constants.Direction, curBehavior, nextBehavior constants.MetatileBehavior, collision Collision) Collision {
	switch dir {
	case constants.DirEast:
		if mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideAny(nextBehavior) {
			return CollisionSidewaysStairsToLeft
		}
		if mapgrid.MetatileBehaviorIsSidewaysStairsRightSideAny(curBehavior) {
			return CollisionSidewaysStairsToRight
		}
	case constants.DirWest:
		if mapgrid.MetatileBehaviorIsSidewaysStairsRightSideAny(nextBehavior) {
			return CollisionSidewaysStairsToRight
		}
		if mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideAny(curBehavior) {
			return CollisionSidewaysStairsToLeft
		}
	}
	return collision
}

func (wm *WorldMovement) objectEventOnLeftSideStair(obj *ObjectEvent, x, y int16, dir constants.Direction) bool {
	switch dir {
	case constants.DirEast:
		MoveCoords(constants.DirNorth, &x, &y)
		return wm.DoesObjectCollideWithObjectAt(obj, x, y)
	case constants.DirWest:
		MoveCoords(constants.DirSouth, &x, &y)
		return wm.DoesObjectCollideWithObjectAt(obj, x, y)
	default:
		return false
	}
}

func (wm *WorldMovement) objectEventOnRightSideStair(obj *ObjectEvent, x, y int16, dir constants.Direction) bool {
	switch dir {
	case constants.DirEast:
		MoveCoords(constants.DirSouth, &x, &y)
		return wm.DoesObjectCollideWithObjectAt(obj, x, y)
	case constants.DirWest:
		MoveCoords(constants.DirNorth, &x, &y)
		return wm.DoesObjectCollideWithObjectAt(obj, x, y)
	default:
		return false
	}
}

// GetCollisionAtCoords evalúa colisiones completas incluyendo escaleras laterales (PBH: GetCollisionAtCoords).
func (wm *WorldMovement) GetCollisionAtCoords(obj *ObjectEvent, x, y int16, dir constants.Direction) Collision {
	if obj == nil || wm.MapView == nil {
		return CollisionNone
	}
	curBehavior := wm.MapView.GetMetatileBehaviorAt(int(obj.CurrentCoords.X), int(obj.CurrentCoords.Y))
	nextBehavior := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))

	obj.DirectionOverwrite = constants.DirNone

	// Comprobaciones de escaleras laterales (PBH: src/event_object_movement.c:6151-6169).
	switch {
	case mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideTop(nextBehavior) && dir == constants.DirEast:
		return CollisionImpassable
	case mapgrid.MetatileBehaviorIsSidewaysStairsRightSideTop(nextBehavior) && dir == constants.DirWest:
		return CollisionImpassable
	case mapgrid.MetatileBehaviorIsSidewaysStairsRightSideBottom(nextBehavior) && (dir == constants.DirEast || dir == constants.DirSouth):
		return CollisionImpassable
	case mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideBottom(nextBehavior) && (dir == constants.DirWest || dir == constants.DirSouth):
		return CollisionImpassable
	case (mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideTop(curBehavior) || mapgrid.MetatileBehaviorIsSidewaysStairsRightSideTop(curBehavior)) && dir == constants.DirNorth:
		return CollisionImpassable
	case !(mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideTop(curBehavior) || mapgrid.MetatileBehaviorIsSidewaysStairsRightSideTop(curBehavior)) &&
		dir == constants.DirSouth && (mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideTop(nextBehavior) || mapgrid.MetatileBehaviorIsSidewaysStairsRightSideTop(nextBehavior)):
		return CollisionImpassable
	case !(mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideBottom(curBehavior) || mapgrid.MetatileBehaviorIsSidewaysStairsRightSideBottom(curBehavior)) &&
		dir == constants.DirNorth && (mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideBottom(nextBehavior) || mapgrid.MetatileBehaviorIsSidewaysStairsRightSideBottom(nextBehavior)):
		return CollisionImpassable
	}

	collision := wm.getVanillaCollision(obj, x, y, dir)
	collision = wm.getSidewaysStairsCollision(dir, curBehavior, nextBehavior, collision)
	switch collision {
	case CollisionSidewaysStairsToLeft:
		if wm.objectEventOnLeftSideStair(obj, x, y, dir) {
			return CollisionObjectEvent
		}
		obj.DirectionOverwrite = GetLeftSideStairsDirection(dir)
		return CollisionNone
	case CollisionSidewaysStairsToRight:
		if wm.objectEventOnRightSideStair(obj, x, y, dir) {
			return CollisionObjectEvent
		}
		obj.DirectionOverwrite = GetRightSideStairsDirection(dir)
		return CollisionNone
	default:
		return collision
	}
}

// GetCollisionFlagsAtCoords devuelve la máscara de bits de colisiones en (x, y) (PBH: GetCollisionFlagsAtCoords).
func (wm *WorldMovement) GetCollisionFlagsAtCoords(obj *ObjectEvent, x, y int16, dir constants.Direction) uint8 {
	var flags uint8
	if IsCoordOutsideObjectEventMovementRange(obj, x, y) {
		flags |= 1 << (CollisionOutsideRange - 1)
	}
	if wm.MapView != nil && (wm.MapView.GetCollisionAt(int(x), int(y)) != 0 ||
		wm.MapView.GetMapBorderIDAt(int(x), int(y)) == constants.ConnectionInvalid ||
		wm.IsMetatileDirectionallyImpassable(obj, x, y, dir) ||
		(obj.TrackedByCamera && !wm.MapView.CanCameraMoveInDirection(dir))) {
		flags |= 1 << (CollisionImpassable - 1)
	}
	if wm.IsElevationMismatchAt(obj.CurrentElevation, x, y) {
		flags |= 1 << (CollisionElevationMismatch - 1)
	}
	if wm.DoesObjectCollideWithObjectAt(obj, x, y) {
		flags |= 1 << (CollisionObjectEvent - 1)
	}
	return flags
}

// ObjectEventSetHeldMovement asigna una acción retenida si no hay otra activa (PBH: ObjectEventSetHeldMovement).
// Devuelve true si no pudo aplicarse porque ya hay un movimiento activo.
func (wm *WorldMovement) ObjectEventSetHeldMovement(obj *ObjectEvent, action constants.MovementAction) bool {
	if obj == nil {
		return true
	}
	if obj.HeldMovementActive && !obj.HeldMovementFinished {
		return true
	}
	wm.applyMovementAction(obj, action)
	return false
}

// ObjectEventForceSetHeldMovement reemplaza inmediatamente cualquier acción en curso (PBH: ObjectEventForceSetHeldMovement).
func (wm *WorldMovement) ObjectEventForceSetHeldMovement(obj *ObjectEvent, action constants.MovementAction) {
	if obj == nil {
		return
	}
	wm.applyMovementAction(obj, action)
}

func (wm *WorldMovement) applyMovementAction(obj *ObjectEvent, action constants.MovementAction) {
	obj.MovementActionID = action
	obj.HeldMovementActive = true
	obj.HeldMovementFinished = false
	obj.SingleMovementActive = true

	// Efectos inmediatos de control de estado (invisibilidad, lock facing, girar hacia jugador).
	switch action {
	case constants.MovementActionLockFacingDirection:
		obj.FacingDirectionLocked = true
		obj.ActionTimer = 1
		return
	case constants.MovementActionUnlockFacingDirection:
		obj.FacingDirectionLocked = false
		obj.ActionTimer = 1
		return
	case constants.MovementActionSetInvisible, constants.MovementActionEnterPokeball:
		obj.Invisible = true
		obj.ActionTimer = 1
		return
	case constants.MovementActionSetVisible, constants.MovementActionExitPokeball:
		obj.Invisible = false
		obj.ActionTimer = 1
		return
	case constants.MovementActionFacePlayer:
		if p := wm.PlayerObjectEvent(); p != nil {
			wm.ObjectEventTurn(obj, GetDirectionToFace(obj.CurrentCoords.X, obj.CurrentCoords.Y, p.CurrentCoords.X, p.CurrentCoords.Y))
		}
		obj.ActionTimer = 1
		return
	case constants.MovementActionFaceAwayPlayer:
		if p := wm.PlayerObjectEvent(); p != nil {
			wm.ObjectEventTurn(obj, GetOppositeDirection(GetDirectionToFace(obj.CurrentCoords.X, obj.CurrentCoords.Y, p.CurrentCoords.X, p.CurrentCoords.Y)))
		}
		obj.ActionTimer = 1
		return
	case constants.MovementActionDisableAnimation, constants.MovementActionLockAnim:
		obj.DisableAnim = true
		obj.ActionTimer = 1
		return
	case constants.MovementActionRestoreAnimation, constants.MovementActionUnlockAnim:
		obj.DisableAnim = false
		obj.ActionTimer = 1
		return
	}

	spec := DescribeMovementAction(action)
	dir := spec.Direction
	if obj.DirectionOverwrite != constants.DirNone && spec.StepDistance > 0 {
		dir = obj.DirectionOverwrite
	}
	if dir != constants.DirNone {
		wm.ObjectEventTurn(obj, dir)
	}
	if spec.StepDistance > 0 && dir != constants.DirNone {
		nx, ny := obj.CurrentCoords.X, obj.CurrentCoords.Y
		for s := int16(0); s < spec.StepDistance; s++ {
			MoveCoords(dir, &nx, &ny)
		}
		wm.ShiftObjectEventCoords(obj, nx, ny)
		if obj.IsPlayer && wm.OwCfg.FollowersEnabled {
			wm.FollowPlayerPokemon(obj, action)
		}
	}
	if spec.Duration == 0 {
		spec.Duration = 1
	}
	obj.ActionTimer = spec.Duration
}

// ObjectEventClearHeldMovement cancela la acción retenida actual (PBH: ObjectEventClearHeldMovement).
func (wm *WorldMovement) ObjectEventClearHeldMovement(obj *ObjectEvent) {
	if obj == nil {
		return
	}
	obj.HeldMovementActive = false
	obj.HeldMovementFinished = false
	obj.SingleMovementActive = false
	obj.ActionTimer = 0
}

// ObjectEventClearHeldMovementIfFinished limpia la acción solo si ya concluyó y devuelve true si estaba libre/finalizada.
func (wm *WorldMovement) ObjectEventClearHeldMovementIfFinished(obj *ObjectEvent) bool {
	if obj == nil {
		return true
	}
	if !obj.HeldMovementActive {
		return true
	}
	if obj.HeldMovementFinished {
		wm.ObjectEventClearHeldMovement(obj)
		return true
	}
	return false
}

// ObjectEventCheckHeldMovementStatus devuelve true si no hay movimiento retenido o ya terminó (PBH: ObjectEventCheckHeldMovementStatus).
func ObjectEventCheckHeldMovementStatus(obj *ObjectEvent) bool {
	if obj == nil || !obj.HeldMovementActive {
		return true
	}
	return obj.HeldMovementFinished
}

// ObjectEventIsMovementOverridden indica si el objeto tiene una acción retenida (PBH: ObjectEventIsMovementOverridden).
func ObjectEventIsMovementOverridden(obj *ObjectEvent) bool {
	return obj != nil && obj.HeldMovementActive
}

// ObjectEventIsHeldMovementActive indica si hay una acción retenida activa (PBH: ObjectEventIsHeldMovementActive).
func ObjectEventIsHeldMovementActive(obj *ObjectEvent) bool {
	return obj != nil && obj.HeldMovementActive
}

// ObjectEventGetHeldMovementActionID devuelve la MovementAction actual (PBH: ObjectEventGetHeldMovementActionId).
func ObjectEventGetHeldMovementActionID(obj *ObjectEvent) constants.MovementAction {
	if obj == nil {
		return constants.MovementActionNone
	}
	return obj.MovementActionID
}

// TickObjectEvents avanza un tick lógico todas las acciones retenidas activas en el pool.
func (wm *WorldMovement) TickObjectEvents() {
	for i := range wm.ObjectEvents {
		obj := &wm.ObjectEvents[i]
		if !obj.Active || !obj.HeldMovementActive || obj.HeldMovementFinished {
			continue
		}
		if obj.ActionTimer > 0 {
			obj.ActionTimer--
		}
		if obj.ActionTimer == 0 {
			obj.HeldMovementFinished = true
			obj.SingleMovementActive = false
			obj.PreviousCoords = obj.CurrentCoords
		}
	}
}

// FinishAllObjectMovements completa de inmediato todas las acciones retenidas en curso (útil para simulación paso a paso).
func (wm *WorldMovement) FinishAllObjectMovements() {
	for i := range wm.ObjectEvents {
		obj := &wm.ObjectEvents[i]
		if !obj.Active || !obj.HeldMovementActive {
			continue
		}
		obj.ActionTimer = 0
		obj.HeldMovementFinished = true
		obj.SingleMovementActive = false
		obj.PreviousCoords = obj.CurrentCoords
	}
}

// FreezeObjectEvent congela un objeto de evento (PBH: FreezeObjectEvent).
func FreezeObjectEvent(obj *ObjectEvent) {
	if obj != nil {
		obj.Frozen = true
	}
}

// UnfreezeObjectEvent descongela un objeto de evento (PBH: UnfreezeObjectEvent).
func UnfreezeObjectEvent(obj *ObjectEvent) {
	if obj != nil {
		obj.Frozen = false
	}
}

// FreezeObjectEvents congela todos los objetos activos (PBH: FreezeObjectEvents).
func (wm *WorldMovement) FreezeObjectEvents() {
	for i := range wm.ObjectEvents {
		if wm.ObjectEvents[i].Active {
			wm.ObjectEvents[i].Frozen = true
		}
	}
}

// FreezeObjectEventsExceptOne congela todos los objetos activos salvo exemptID (PBH: FreezeObjectEventsExceptOne).
func (wm *WorldMovement) FreezeObjectEventsExceptOne(exemptID uint8) {
	for i := uint8(0); i < ObjectEventsCount; i++ {
		if i != exemptID && wm.ObjectEvents[i].Active {
			wm.ObjectEvents[i].Frozen = true
		}
	}
}

// UnfreezeObjectEvents descongela todos los objetos activos (PBH: UnfreezeObjectEvents).
func (wm *WorldMovement) UnfreezeObjectEvents() {
	for i := range wm.ObjectEvents {
		if wm.ObjectEvents[i].Active {
			wm.ObjectEvents[i].Frozen = false
		}
	}
}

// GetFollowerObject devuelve el ObjectEvent del Pokémon seguidor si está activo (PBH: GetFollowerObject).
func (wm *WorldMovement) GetFollowerObject() *ObjectEvent {
	id := wm.GetObjectEventIDByLocalID(constants.ObjEventIDFollower)
	if id == ObjectEventsCount {
		return nil
	}
	return &wm.ObjectEvents[id]
}

// IsFollowerVisible indica si existe un Pokémon seguidor activo y visible (PBH: IsFollowerVisible).
func (wm *WorldMovement) IsFollowerVisible() bool {
	f := wm.GetFollowerObject()
	return f != nil && !f.Invisible
}

// FollowPlayerPokemon desplaza al Pokémon seguidor hacia la casilla previa del jugador (PBH: FollowerFollow).
func (wm *WorldMovement) FollowPlayerPokemon(player *ObjectEvent, _ constants.MovementAction) {
	if player == nil || !wm.OwCfg.FollowersEnabled {
		return
	}
	if wm.OwCfg.FlagFollowersDisabled != 0 && wm.World != nil && wm.World.FlagGet(wm.OwCfg.FlagFollowersDisabled) {
		return
	}
	follower := wm.GetFollowerObject()
	if follower == nil {
		return
	}
	if (wm.PlayerAvatar.Flags & FollowerInvisibleFlags) != 0 {
		follower.Invisible = true
		wm.MoveObjectEventToMapCoords(follower, player.CurrentCoords.X, player.CurrentCoords.Y)
		return
	}
	follower.Invisible = false
	dir := GetDirectionToFace(follower.CurrentCoords.X, follower.CurrentCoords.Y, player.PreviousCoords.X, player.PreviousCoords.Y)
	if dir != constants.DirNone {
		wm.ObjectEventTurn(follower, dir)
	}
	wm.ShiftObjectEventCoords(follower, player.PreviousCoords.X, player.PreviousCoords.Y)
}
