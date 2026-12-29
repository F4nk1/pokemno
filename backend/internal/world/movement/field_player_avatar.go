// PBH Ref: src/field_player_avatar.c, include/field_player_avatar.h
package movement

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
)

var clockwiseDirections = [4][4]constants.Direction{
	{constants.DirNorth, constants.DirEast, constants.DirSouth, constants.DirWest},
	{constants.DirEast, constants.DirSouth, constants.DirWest, constants.DirNorth},
	{constants.DirSouth, constants.DirWest, constants.DirNorth, constants.DirEast},
	{constants.DirWest, constants.DirNorth, constants.DirEast, constants.DirSouth},
}

var counterClockwiseDirections = [4][4]constants.Direction{
	{constants.DirNorth, constants.DirWest, constants.DirSouth, constants.DirEast},
	{constants.DirWest, constants.DirSouth, constants.DirEast, constants.DirNorth},
	{constants.DirSouth, constants.DirEast, constants.DirNorth, constants.DirWest},
	{constants.DirEast, constants.DirNorth, constants.DirWest, constants.DirSouth},
}

// ClearPlayerAvatarInfo reinicia PlayerAvatar a cero (PBH: ClearPlayerAvatarInfo).
func (wm *WorldMovement) ClearPlayerAvatarInfo() {
	wm.PlayerAvatar = PlayerAvatar{}
}

// InitPlayerAvatar instancia el ObjectEvent del jugador en (x, y) con dirección y género (PBH: InitPlayerAvatar).
func (wm *WorldMovement) InitPlayerAvatar(x, y int16, dir constants.Direction, gender constants.TrainerGender) {
	if dir == constants.DirNone {
		dir = constants.DirSouth
	}
	wm.PlayerAvatar = PlayerAvatar{
		Flags:         PlayerAvatarFlagOnFoot | PlayerAvatarFlagControllable,
		Gender:        gender,
		AcroBikeState: AcroStateNormal,
	}
	gfx := GetPlayerAvatarGraphicsIDByStateIDAndGender(PlayerAvatarStateNormal, gender)
	id := wm.SpawnObjectEvent(ObjectEvent{
		IsPlayer:          true,
		TrackedByCamera:   true,
		LocalID:           constants.LocalIDPlayer,
		GraphicsID:        gfx,
		MovementType:      constants.MovementTypePlayer,
		InitialCoords:     Coords16{X: x, Y: y},
		CurrentCoords:     Coords16{X: x, Y: y},
		PreviousCoords:    Coords16{X: x, Y: y},
		FacingDirection:   dir,
		MovementDirection: dir,
		CurrentElevation:  mapgrid.ElevationDefault,
		PreviousElevation: mapgrid.ElevationDefault,
	})
	wm.PlayerAvatar.ObjectEventID = id
}

// GetPlayerAvatarGraphicsIDByStateIDAndGender devuelve el gráfico del avatar según estado y género (PBH: GetPlayerAvatarGraphicsIdByStateIdAndGender).
func GetPlayerAvatarGraphicsIDByStateIDAndGender(st PlayerAvatarState, gender constants.TrainerGender) constants.ObjEventGfx {
	if gender == constants.TrainerGenderFemale {
		switch st {
		case PlayerAvatarStateMachBike:
			return constants.ObjEventGfxMayMachBike
		case PlayerAvatarStateAcroBike:
			return constants.ObjEventGfxMayAcroBike
		case PlayerAvatarStateSurfing:
			return constants.ObjEventGfxMaySurfing
		case PlayerAvatarStateUnderwater:
			return constants.ObjEventGfxMayUnderwater
		case PlayerAvatarStateFieldMove, PlayerAvatarStateVsSeeker:
			return constants.ObjEventGfxMayFieldMove
		case PlayerAvatarStateFishing:
			return constants.ObjEventGfxMayFishing
		case PlayerAvatarStateWatering:
			return constants.ObjEventGfxMayWatering
		default:
			return constants.ObjEventGfxMayNormal
		}
	}
	switch st {
	case PlayerAvatarStateMachBike:
		return constants.ObjEventGfxBrendanMachBike
	case PlayerAvatarStateAcroBike:
		return constants.ObjEventGfxBrendanAcroBike
	case PlayerAvatarStateSurfing:
		return constants.ObjEventGfxBrendanSurfing
	case PlayerAvatarStateUnderwater:
		return constants.ObjEventGfxBrendanUnderwater
	case PlayerAvatarStateFieldMove, PlayerAvatarStateVsSeeker:
		return constants.ObjEventGfxBrendanFieldMove
	case PlayerAvatarStateFishing:
		return constants.ObjEventGfxBrendanFishing
	case PlayerAvatarStateWatering:
		return constants.ObjEventGfxBrendanWatering
	default:
		return constants.ObjEventGfxBrendanNormal
	}
}

// TestPlayerAvatarFlags devuelve true si alguno de los bits de flag está activo (PBH: TestPlayerAvatarFlags).
func (wm *WorldMovement) TestPlayerAvatarFlags(flag uint8) bool {
	return (wm.PlayerAvatar.Flags & flag) != 0
}

// GetPlayerAvatarFlags devuelve la máscara de flags actual del avatar (PBH: GetPlayerAvatarFlags).
func (wm *WorldMovement) GetPlayerAvatarFlags() uint8 {
	return wm.PlayerAvatar.Flags
}

// SetPlayerAvatarStateMask actualiza los bits de locomoción preservando CONTROLLABLE y FORCED_MOVE (PBH: SetPlayerAvatarStateMask).
func (wm *WorldMovement) SetPlayerAvatarStateMask(flags uint8) {
	wm.PlayerAvatar.Flags &= PlayerAvatarFlagControllable | PlayerAvatarFlagForcedMove
	wm.PlayerAvatar.Flags |= flags
}

// SetPlayerAvatarTransitionFlags encola y aplica las transiciones de estado del avatar (PBH: SetPlayerAvatarTransitionFlags).
func (wm *WorldMovement) SetPlayerAvatarTransitionFlags(transitionFlags uint8) {
	wm.PlayerAvatar.TransitionFlags |= transitionFlags
	wm.DoPlayerAvatarTransition()
}

// DoPlayerAvatarTransition aplica las transiciones pendientes de PlayerAvatar (PBH: DoPlayerAvatarTransition).
func (wm *WorldMovement) DoPlayerAvatarTransition() {
	flags := wm.PlayerAvatar.TransitionFlags
	if flags == 0 {
		return
	}
	player := wm.PlayerObjectEvent()
	if player != nil {
		if (flags & PlayerAvatarFlagOnFoot) != 0 {
			wm.ObjectEventSetGraphicsID(player, GetPlayerAvatarGraphicsIDByStateIDAndGender(PlayerAvatarStateNormal, wm.PlayerAvatar.Gender))
			wm.ObjectEventTurn(player, player.MovementDirection)
			wm.SetPlayerAvatarStateMask(PlayerAvatarFlagOnFoot)
		}
		if (flags & PlayerAvatarFlagMachBike) != 0 {
			wm.ObjectEventSetGraphicsID(player, GetPlayerAvatarGraphicsIDByStateIDAndGender(PlayerAvatarStateMachBike, wm.PlayerAvatar.Gender))
			wm.ObjectEventTurn(player, player.MovementDirection)
			wm.SetPlayerAvatarStateMask(PlayerAvatarFlagMachBike)
			wm.BikeClearState(0, 0)
		}
		if (flags & PlayerAvatarFlagAcroBike) != 0 {
			wm.ObjectEventSetGraphicsID(player, GetPlayerAvatarGraphicsIDByStateIDAndGender(PlayerAvatarStateAcroBike, wm.PlayerAvatar.Gender))
			wm.ObjectEventTurn(player, player.MovementDirection)
			wm.SetPlayerAvatarStateMask(PlayerAvatarFlagAcroBike)
			wm.BikeClearState(0, 0)
			wm.BikeHandleBumpySlopeJump()
		}
		if (flags & PlayerAvatarFlagSurfing) != 0 {
			wm.ObjectEventSetGraphicsID(player, GetPlayerAvatarGraphicsIDByStateIDAndGender(PlayerAvatarStateSurfing, wm.PlayerAvatar.Gender))
			wm.ObjectEventTurn(player, player.MovementDirection)
			wm.SetPlayerAvatarStateMask(PlayerAvatarFlagSurfing)
		}
		if (flags & PlayerAvatarFlagUnderwater) != 0 {
			wm.ObjectEventSetGraphicsID(player, GetPlayerAvatarGraphicsIDByStateIDAndGender(PlayerAvatarStateUnderwater, wm.PlayerAvatar.Gender))
			wm.ObjectEventTurn(player, player.MovementDirection)
			wm.SetPlayerAvatarStateMask(PlayerAvatarFlagUnderwater)
		}
		if (flags & PlayerAvatarFlagControllable) != 0 {
			wm.PlayerAvatar.Flags |= PlayerAvatarFlagControllable
		}
	}
	wm.PlayerAvatar.TransitionFlags = 0
}

// PlayerGetDestCoords devuelve las coordenadas actuales del avatar (PBH: PlayerGetDestCoords).
func (wm *WorldMovement) PlayerGetDestCoords() (int16, int16) {
	p := wm.PlayerObjectEvent()
	if p == nil {
		return 0, 0
	}
	return p.CurrentCoords.X, p.CurrentCoords.Y
}

// GetPlayerFacingDirection devuelve la dirección a la que mira el jugador (PBH: GetPlayerFacingDirection).
func (wm *WorldMovement) GetPlayerFacingDirection() constants.Direction {
	p := wm.PlayerObjectEvent()
	if p == nil {
		return constants.DirSouth
	}
	return p.FacingDirection
}

// GetPlayerMovementDirection devuelve la dirección de movimiento del jugador (PBH: GetPlayerMovementDirection).
func (wm *WorldMovement) GetPlayerMovementDirection() constants.Direction {
	p := wm.PlayerObjectEvent()
	if p == nil {
		return constants.DirSouth
	}
	return p.MovementDirection
}

// PlayerGetElevation devuelve la elevación actual del jugador (PBH: PlayerGetElevation).
func (wm *WorldMovement) PlayerGetElevation() uint8 {
	p := wm.PlayerObjectEvent()
	if p == nil {
		return mapgrid.ElevationDefault
	}
	return p.CurrentElevation
}

// GetXYCoordsOneStepInFrontOfPlayer devuelve la casilla inmediatamente frente al jugador (PBH: GetXYCoordsOneStepInFrontOfPlayer).
func (wm *WorldMovement) GetXYCoordsOneStepInFrontOfPlayer() (int16, int16) {
	x, y := wm.PlayerGetDestCoords()
	MoveCoords(wm.GetPlayerFacingDirection(), &x, &y)
	return x, y
}

// PlayerGetCopyableMovement devuelve la última acción copiable del jugador (PBH: PlayerGetCopyableMovement).
func (wm *WorldMovement) PlayerGetCopyableMovement() constants.CopyMovement {
	p := wm.PlayerObjectEvent()
	if p == nil {
		return constants.CopyMoveNone
	}
	return p.PlayerCopyableMovement
}

func (wm *WorldMovement) playerSetCopyableMovement(cm constants.CopyMovement) {
	if p := wm.PlayerObjectEvent(); p != nil {
		p.PlayerCopyableMovement = cm
	}
}

// PlayerFreeze congela el ObjectEvent del jugador (PBH: PlayerFreeze).
func (wm *WorldMovement) PlayerFreeze() {
	if p := wm.PlayerObjectEvent(); p != nil {
		FreezeObjectEvent(p)
	}
}

// StopPlayerAvatar detiene el avatar poniendo estados en reposo (PBH: StopPlayerAvatar).
func (wm *WorldMovement) StopPlayerAvatar() {
	p := wm.PlayerObjectEvent()
	if p != nil {
		wm.ObjectEventClearHeldMovementIfFinished(p)
	}
	wm.PlayerAvatar.RunningState = NotMoving
	wm.PlayerAvatar.TileTransitionState = TNotMoving
}

// CancelPlayerForcedMovement cancela un movimiento forzado en curso (PBH: CancelPlayerForcedMovement).
func (wm *WorldMovement) CancelPlayerForcedMovement() {
	wm.PlayerAvatar.Flags &^= PlayerAvatarFlagForcedMove
	wm.PlayerAvatar.Flags |= PlayerAvatarFlagControllable
}

// SetPlayerInvisibility oculta o muestra al jugador (PBH: SetPlayerInvisibility).
func (wm *WorldMovement) SetPlayerInvisibility(invisible bool) {
	if p := wm.PlayerObjectEvent(); p != nil {
		p.Invisible = invisible
	}
}

// PlayerSetAnimId ejecuta una MovementAction sobre el jugador propagando también al NPC acompañante (PBH: PlayerSetAnimId).
func (wm *WorldMovement) PlayerSetAnimId(action constants.MovementAction, copyable constants.CopyMovement) {
	p := wm.PlayerObjectEvent()
	if p == nil {
		return
	}
	wm.playerSetCopyableMovement(copyable)
	if wm.PlayerHasFollowerNPC() {
		wm.NPCFollow(p, action, false)
	}
	wm.ObjectEventForceSetHeldMovement(p, action)
	wm.UpdatePlayerAvatarTransitionState()
}

// Acciones de locomoción del jugador (PBH: PlayerWalk*/PlayerRun*/PlayerJump*/Player*Wheelie*).
func (wm *WorldMovement) PlayerFaceDirection(dir constants.Direction) {
	wm.PlayerSetAnimId(GetFaceDirectionMovementAction(dir), constants.CopyMoveFace)
}
func (wm *WorldMovement) PlayerTurnInPlace(dir constants.Direction) {
	wm.PlayerSetAnimId(GetWalkInPlaceFastMovementAction(dir), constants.CopyMoveFace)
}
func (wm *WorldMovement) PlayerWalkSlow(dir constants.Direction) {
	wm.PlayerSetAnimId(GetWalkSlowMovementAction(dir), constants.CopyMoveWalk)
}
func (wm *WorldMovement) PlayerWalkNormal(dir constants.Direction) {
	wm.PlayerSetAnimId(GetWalkNormalMovementAction(dir), constants.CopyMoveWalk)
}
func (wm *WorldMovement) PlayerWalkFast(dir constants.Direction) {
	wm.PlayerSetAnimId(GetWalkFastMovementAction(dir), constants.CopyMoveWalkFast)
}
func (wm *WorldMovement) PlayerWalkFaster(dir constants.Direction) {
	wm.PlayerSetAnimId(GetWalkFasterMovementAction(dir), constants.CopyMoveWalkFaster)
}
func (wm *WorldMovement) PlayerRideWaterCurrent(dir constants.Direction) {
	wm.PlayerSetAnimId(GetRideWaterCurrentMovementAction(dir), constants.CopyMoveWalkFast)
}
func (wm *WorldMovement) PlayerRun(dir constants.Direction) {
	wm.PlayerSetAnimId(GetPlayerRunMovementAction(dir), constants.CopyMoveWalkFast)
}
func (wm *WorldMovement) PlayerRunSlow(dir constants.Direction) {
	wm.PlayerSetAnimId(GetRunSlowMovementAction(dir), constants.CopyMoveWalk)
}
func (wm *WorldMovement) PlayerWalkSlowStairs(dir constants.Direction) {
	wm.PlayerSetAnimId(GetWalkSlowStairsMovementAction(dir), constants.CopyMoveWalk)
}
func (wm *WorldMovement) PlayerJumpLedge(dir constants.Direction) {
	wm.PlayerSetAnimId(GetJump2MovementAction(dir), constants.CopyMoveJump2)
}
func (wm *WorldMovement) PlayerGoSpin(dir constants.Direction) {
	wm.PlayerSetAnimId(GetSpinMovementAction(dir), constants.CopyMoveWalkFast)
}
func (wm *WorldMovement) PlayerNotOnBikeCollide(dir constants.Direction) {
	wm.PlayerSetAnimId(GetWalkInPlaceSlowMovementAction(dir), constants.CopyMoveWalkCollideSlow)
	wm.emitEvent(MovementEvent{Kind: MovementEventBump, Direction: dir})
}
func (wm *WorldMovement) PlayerOnBikeCollide(dir constants.Direction) {
	wm.PlayerSetAnimId(GetWalkInPlaceNormalMovementAction(dir), constants.CopyMoveWalkCollide)
	wm.emitEvent(MovementEvent{Kind: MovementEventBump, Direction: dir})
}
func (wm *WorldMovement) PlayerNotOnBikeCollideWithFarawayIslandMew(dir constants.Direction) {
	wm.PlayerSetAnimId(GetWalkInPlaceSlowMovementAction(dir), constants.CopyMoveNone)
}
func (wm *WorldMovement) PlayerOnBikeCollideWithFarawayIslandMew(dir constants.Direction) {
	wm.PlayerSetAnimId(GetWalkInPlaceNormalMovementAction(dir), constants.CopyMoveNone)
}
func (wm *WorldMovement) PlayerIdleWheelie(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroWheelieFaceDirectionMovementAction(dir), constants.CopyMoveFace)
}
func (wm *WorldMovement) PlayerStartWheelie(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroPopWheelieFaceDirectionMovementAction(dir), constants.CopyMoveFace)
}
func (wm *WorldMovement) PlayerEndWheelie(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroEndWheelieFaceDirectionMovementAction(dir), constants.CopyMoveFace)
}
func (wm *WorldMovement) PlayerStandingHoppingWheelie(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroWheelieHopFaceDirectionMovementAction(dir), constants.CopyMoveJumpInPlace)
}
func (wm *WorldMovement) PlayerMovingHoppingWheelie(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroWheelieHopDirectionMovementAction(dir), constants.CopyMoveJump)
}
func (wm *WorldMovement) PlayerLedgeHoppingWheelie(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroWheelieJumpDirectionMovementAction(dir), constants.CopyMoveJump2)
}
func (wm *WorldMovement) PlayerAcroTurnJump(dir constants.Direction) {
	wm.PlayerSetAnimId(GetJumpInPlaceMovementAction(dir), constants.CopyMoveJumpInPlace)
}
func (wm *WorldMovement) PlayerWheelieInPlace(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroWheelieInPlaceDirectionMovementAction(dir), constants.CopyMoveWalkCollide)
}
func (wm *WorldMovement) PlayerWheelieMove(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroWheelieMoveDirectionMovementAction(dir), constants.CopyMoveWalk)
}
func (wm *WorldMovement) PlayerPopWheelieWhileMoving(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroPopWheelieMoveDirectionMovementAction(dir), constants.CopyMoveWalk)
}
func (wm *WorldMovement) PlayerUseAcroBikeOnBumpySlope(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroWheelieHopFaceDirectionMovementAction(dir), constants.CopyMoveNone)
}
func (wm *WorldMovement) PlayerEndWheelieWhileMoving(dir constants.Direction) {
	wm.PlayerSetAnimId(GetAcroEndWheelieMoveDirectionMovementAction(dir), constants.CopyMoveWalk)
}

func (wm *WorldMovement) playerAnimIsMultiFrameStationary() bool {
	p := wm.PlayerObjectEvent()
	if p == nil {
		return false
	}
	id := p.MovementActionID
	return id <= constants.MovementActionFaceRight ||
		(id >= constants.MovementActionDelay1 && id <= constants.MovementActionDelay16) ||
		(id >= constants.MovementActionWalkInPlaceSlowDown && id <= constants.MovementActionWalkInPlaceFasterRight) ||
		(id >= constants.MovementActionAcroWheelieFaceDown && id <= constants.MovementActionAcroEndWheelieFaceRight) ||
		(id >= constants.MovementActionAcroWheelieInPlaceDown && id <= constants.MovementActionAcroWheelieInPlaceRight)
}

// UpdatePlayerAvatarTransitionState actualiza TileTransitionState del jugador (PBH: UpdatePlayerAvatarTransitionState).
func (wm *WorldMovement) UpdatePlayerAvatarTransitionState() {
	wm.PlayerAvatar.TileTransitionState = TNotMoving
	p := wm.PlayerObjectEvent()
	if p == nil || !ObjectEventIsMovementOverridden(p) {
		return
	}
	if !ObjectEventCheckHeldMovementStatus(p) {
		if !wm.playerAnimIsMultiFrameStationary() {
			wm.PlayerAvatar.TileTransitionState = TTileTransition
		}
	} else {
		if !(wm.playerAnimIsMultiFrameStationary() && wm.PlayerAvatar.RunningState != TurnDirection) {
			wm.PlayerAvatar.TileTransitionState = TTileCenter
		}
	}
}

// PlayerStep ejecuta un ciclo completo de movimiento del avatar (PBH: PlayerStep en src/field_player_avatar.c:414-441).
func (wm *WorldMovement) PlayerStep(dir constants.Direction, newKeys, heldKeys uint16) {
	p := wm.PlayerObjectEvent()
	if p == nil || wm.PlayerAvatar.PreventStep {
		return
	}
	if wm.tryUpdatePlayerSpinDirection() {
		return
	}
	wm.BikeTryAcroBikeHistoryUpdate(newKeys, heldKeys)
	if wm.tryInterruptObjectEventSpecialAnim(p, dir) {
		return
	}
	p.Inanimate = false
	p.DisableAnim = false
	p.FacingDirectionLocked = false
	wm.PlayerAvatar.Flags &^= PlayerAvatarFlagDash
	wm.DoPlayerAvatarTransition()
	if !wm.TryDoMetatileBehaviorForcedMovement() {
		if wm.GetFollowerNPCData(FNPCDataForcedMovement) != uint32(FNPCForcedNone) {
			wm.FinishFollowerNPCAfterForcedMovement()
		} else {
			if (wm.PlayerAvatar.Flags & PlayerAvatarFlagBike) != 0 {
				wm.MovePlayerOnBike(dir, newKeys, heldKeys)
			} else {
				wm.movePlayerNotOnBike(dir, heldKeys)
			}
			if wm.PlayerAvatar.RunningState == Moving {
				wm.PlayerAvatar.Flags &^= PlayerAvatarFlagControllable
			}
		}
	}
}

func (wm *WorldMovement) tryInterruptObjectEventSpecialAnim(p *ObjectEvent, dir constants.Direction) bool {
	if ObjectEventIsMovementOverridden(p) && !wm.ObjectEventClearHeldMovementIfFinished(p) {
		heldID := ObjectEventGetHeldMovementActionID(p)
		if heldID > constants.MovementActionWalkFastRight && heldID < constants.MovementActionWalkInPlaceNormalDown {
			if dir == constants.DirNone {
				return true
			}
			if p.MovementDirection != dir {
				wm.ObjectEventClearHeldMovement(p)
				return false
			}
			if wm.checkForPlayerAvatarStaticCollision(dir) == CollisionNone {
				wm.ObjectEventClearHeldMovement(p)
				return false
			}
		}
		return true
	}
	return false
}

func (wm *WorldMovement) tryUpdatePlayerSpinDirection() bool {
	if (wm.PlayerAvatar.Flags&PlayerAvatarFlagForcedMove) != 0 && mapgrid.MetatileBehaviorIsSpinTile(wm.PlayerAvatar.LastSpinTile) {
		p := wm.PlayerObjectEvent()
		if p != nil && p.HeldMovementFinished {
			if mapgrid.MetatileBehaviorIsStopSpinning(p.CurrentMetatileBehavior) {
				return false
			}
			if mapgrid.MetatileBehaviorIsSpinTile(p.CurrentMetatileBehavior) {
				wm.PlayerAvatar.LastSpinTile = p.CurrentMetatileBehavior
			}
			wm.ObjectEventClearHeldMovement(p)
			wm.playerApplyTileForcedMovement(wm.PlayerAvatar.LastSpinTile)
		}
		return true
	}
	return false
}

func (wm *WorldMovement) playerApplyTileForcedMovement(mb constants.MetatileBehavior) {
	switch {
	case mapgrid.MetatileBehaviorIsSpinRight(mb):
		wm.doForcedMovement(constants.DirEast, wm.PlayerGoSpin)
	case mapgrid.MetatileBehaviorIsSpinLeft(mb):
		wm.doForcedMovement(constants.DirWest, wm.PlayerGoSpin)
	case mapgrid.MetatileBehaviorIsSpinUp(mb):
		wm.doForcedMovement(constants.DirNorth, wm.PlayerGoSpin)
	case mapgrid.MetatileBehaviorIsSpinDown(mb):
		wm.doForcedMovement(constants.DirSouth, wm.PlayerGoSpin)
	}
}

func (wm *WorldMovement) forcedMovementNone() bool {
	if (wm.PlayerAvatar.Flags & PlayerAvatarFlagForcedMove) != 0 {
		if p := wm.PlayerObjectEvent(); p != nil {
			p.FacingDirectionLocked = false
			p.EnableAnim = true
			wm.ObjectEventSetDirection(p, p.FacingDirection)
		}
		wm.PlayerAvatar.Flags &^= PlayerAvatarFlagForcedMove
	}
	return false
}

func (wm *WorldMovement) doForcedMovement(dir constants.Direction, moveFunc func(constants.Direction)) bool {
	switch dir {
	case constants.DirNorthwest, constants.DirSouthwest:
		dir = constants.DirWest
	case constants.DirNortheast, constants.DirSoutheast:
		dir = constants.DirEast
	}
	collision := wm.checkForPlayerAvatarCollision(dir)
	wm.PlayerAvatar.Flags |= PlayerAvatarFlagForcedMove
	if collision != CollisionNone {
		wm.forcedMovementNone()
		if collision < CollisionStopSurfing {
			return false
		}
		if collision == CollisionLedgeJump {
			wm.SetFollowerNPCData(FNPCDataForcedMovement, uint32(FNPCForcedNone))
			wm.PlayerJumpLedge(dir)
		}
		wm.PlayerAvatar.Flags |= PlayerAvatarFlagForcedMove
		wm.PlayerAvatar.RunningState = Moving
		return true
	}
	if wm.PlayerHasFollowerNPC() && wm.GetFollowerNPCData(FNPCDataForcedMovement) != uint32(FNPCForcedStay) {
		wm.SetFollowerNPCData(FNPCDataForcedMovement, uint32(FNPCForcedFollow))
	}
	wm.PlayerAvatar.RunningState = Moving
	moveFunc(dir)
	return true
}

// TryDoMetatileBehaviorForcedMovement evalúa y ejecuta los 22 comportamientos de movimiento forzado
// (PBH: TryDoMetatileBehaviorForcedMovement en src/field_player_avatar.c:529-684).
func (wm *WorldMovement) TryDoMetatileBehaviorForcedMovement() bool {
	p := wm.PlayerObjectEvent()
	if p == nil || (wm.PlayerAvatar.Flags&PlayerAvatarFlagControllable) != 0 {
		return wm.forcedMovementNone()
	}
	mb := p.CurrentMetatileBehavior
	switch {
	case mapgrid.MetatileBehaviorIsTrickHouseSlipperyFloor(mb), mapgrid.MetatileBehaviorIsIce2(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		p.DisableAnim = true
		return wm.doForcedMovement(p.MovementDirection, wm.PlayerWalkFast)
	case mapgrid.MetatileBehaviorIsWalkSouth(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirSouth, wm.PlayerWalkNormal)
	case mapgrid.MetatileBehaviorIsWalkNorth(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirNorth, wm.PlayerWalkNormal)
	case mapgrid.MetatileBehaviorIsWalkWest(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirWest, wm.PlayerWalkNormal)
	case mapgrid.MetatileBehaviorIsWalkEast(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirEast, wm.PlayerWalkNormal)
	case mapgrid.MetatileBehaviorIsSouthwardCurrent(mb), mapgrid.MetatileBehaviorIsWaterfall(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirSouth, wm.PlayerRideWaterCurrent)
	case mapgrid.MetatileBehaviorIsNorthwardCurrent(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirNorth, wm.PlayerRideWaterCurrent)
	case mapgrid.MetatileBehaviorIsWestwardCurrent(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirWest, wm.PlayerRideWaterCurrent)
	case mapgrid.MetatileBehaviorIsEastwardCurrent(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirEast, wm.PlayerRideWaterCurrent)
	case mapgrid.MetatileBehaviorIsSlideSouth(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		p.DisableAnim = true
		p.FacingDirectionLocked = true
		return wm.doForcedMovement(constants.DirSouth, wm.PlayerWalkFast)
	case mapgrid.MetatileBehaviorIsSlideNorth(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		p.DisableAnim = true
		p.FacingDirectionLocked = true
		return wm.doForcedMovement(constants.DirNorth, wm.PlayerWalkFast)
	case mapgrid.MetatileBehaviorIsSlideWest(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		p.DisableAnim = true
		p.FacingDirectionLocked = true
		return wm.doForcedMovement(constants.DirWest, wm.PlayerWalkFast)
	case mapgrid.MetatileBehaviorIsSlideEast(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		p.DisableAnim = true
		p.FacingDirectionLocked = true
		return wm.doForcedMovement(constants.DirEast, wm.PlayerWalkFast)
	case mapgrid.MetatileBehaviorIsSecretBaseJumpMat(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		wm.PlayerSetAnimId(GetJumpInPlaceMovementAction(p.FacingDirection), constants.CopyMoveJumpInPlace)
		wm.PlayerAvatar.Flags |= PlayerAvatarFlagControllable
		return true
	case mapgrid.MetatileBehaviorIsSecretBaseSpinMat(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		wm.PlayerSetAnimId(GetFaceDirectionMovementAction(p.FacingDirection), constants.CopyMoveFace)
		wm.PlayerAvatar.Flags |= PlayerAvatarFlagControllable
		return true
	case mapgrid.MetatileBehaviorIsMuddySlope(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		if p.MovementDirection != constants.DirNorth || wm.GetPlayerSpeed() < PlayerSpeedFastest {
			wm.BikeUpdateBikeCounterSpeed(0)
			p.FacingDirectionLocked = true
			return wm.doForcedMovement(constants.DirSouth, wm.PlayerWalkFast)
		}
		return false
	case mapgrid.MetatileBehaviorIsSpinRight(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirEast, wm.PlayerGoSpin)
	case mapgrid.MetatileBehaviorIsSpinLeft(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirWest, wm.PlayerGoSpin)
	case mapgrid.MetatileBehaviorIsSpinUp(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirNorth, wm.PlayerGoSpin)
	case mapgrid.MetatileBehaviorIsSpinDown(mb):
		wm.PlayerAvatar.LastSpinTile = mb
		return wm.doForcedMovement(constants.DirSouth, wm.PlayerGoSpin)
	default:
		return wm.forcedMovementNone()
	}
}

func (wm *WorldMovement) movePlayerNotOnBike(dir constants.Direction, heldKeys uint16) {
	if dir == constants.DirNone {
		wm.PlayerAvatar.RunningState = NotMoving
		wm.PlayerFaceDirection(wm.GetPlayerFacingDirection())
		return
	}
	if dir != wm.GetPlayerMovementDirection() && wm.PlayerAvatar.RunningState != Moving {
		wm.PlayerAvatar.RunningState = TurnDirection
		wm.WindUpSpinTimer(dir)
		wm.PlayerTurnInPlace(dir)
		return
	}
	wm.PlayerAvatar.RunningState = Moving
	wm.playerNotOnBikeMoving(dir, heldKeys)
}

func (wm *WorldMovement) playerNotOnBikeMoving(dir constants.Direction, heldKeys uint16) {
	collision := wm.checkForPlayerAvatarCollision(dir)
	if collision != CollisionNone {
		switch {
		case collision == CollisionLedgeJump:
			wm.PlayerJumpLedge(dir)
			return
		case collision == CollisionObjectEvent && wm.IsPlayerCollidingWithFarawayIslandMew(dir):
			wm.PlayerNotOnBikeCollideWithFarawayIslandMew(dir)
			return
		case collision == CollisionStairWarp:
			wm.PlayerFaceDirection(dir)
		default:
			// Incluye BUGFIX de PBH: CollisionRotatingGate bloqueado produce colisión normal.
			if collision != CollisionStopSurfing && collision != CollisionLedgeJump && collision != CollisionPushedBoulder {
				wm.PlayerNotOnBikeCollide(dir)
			}
			return
		}
	}

	wm.ResetSpinTimer()
	wm.PlayerAvatar.Creeping = false
	p := wm.PlayerObjectEvent()
	if (wm.PlayerAvatar.Flags & PlayerAvatarFlagSurfing) != 0 {
		wm.PlayerWalkFast(dir)
		return
	}
	if (wm.PlayerAvatar.Flags&PlayerAvatarFlagUnderwater) == 0 &&
		(heldKeys&KeyB) != 0 &&
		wm.World != nil && wm.World.FlagGet(constants.FlagSysBDash) &&
		p != nil && !wm.IsRunningDisallowed(p.CurrentMetatileBehavior) &&
		!wm.FollowerNPCComingThroughDoor() {
		if wm.ObjectMovingOnRockStairs(p, dir) {
			wm.PlayerRunSlow(dir)
		} else {
			wm.PlayerRun(dir)
		}
		wm.PlayerAvatar.Flags |= PlayerAvatarFlagDash
		return
	}
	if p != nil && wm.ObjectMovingOnRockStairs(p, dir) {
		wm.PlayerWalkSlowStairs(dir)
	} else {
		wm.PlayerWalkNormal(dir)
	}
}

func isDirectionalStairWarpMetatileBehavior(mb constants.MetatileBehavior, dir constants.Direction) bool {
	switch dir {
	case constants.DirEast:
		return mapgrid.MetatileBehaviorIsDirectionalUpRightStairWarp(mb) || mapgrid.MetatileBehaviorIsDirectionalDownRightStairWarp(mb)
	case constants.DirWest:
		return mapgrid.MetatileBehaviorIsDirectionalUpLeftStairWarp(mb) || mapgrid.MetatileBehaviorIsDirectionalDownLeftStairWarp(mb)
	default:
		return false
	}
}

func (wm *WorldMovement) checkForPlayerAvatarCollision(dir constants.Direction) Collision {
	p := wm.PlayerObjectEvent()
	if p == nil || wm.MapView == nil {
		return CollisionNone
	}
	x, y := p.CurrentCoords.X, p.CurrentCoords.Y
	if isDirectionalStairWarpMetatileBehavior(wm.MapView.GetMetatileBehaviorAt(int(x), int(y)), dir) {
		return CollisionStairWarp
	}
	MoveCoords(dir, &x, &y)
	return wm.CheckForObjectEventCollision(p, x, y, dir, wm.MapView.GetMetatileBehaviorAt(int(x), int(y)))
}

func (wm *WorldMovement) checkForPlayerAvatarStaticCollision(dir constants.Direction) Collision {
	p := wm.PlayerObjectEvent()
	if p == nil || wm.MapView == nil {
		return CollisionNone
	}
	x, y := p.CurrentCoords.X, p.CurrentCoords.Y
	MoveCoords(dir, &x, &y)
	mb := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
	collision := wm.GetCollisionAtCoords(p, x, y, dir)
	if collision == CollisionNone {
		if wm.CheckForRotatingGatePuzzleCollisionWithoutAnimation(dir, x, y) {
			return CollisionRotatingGate
		}
		checkAcroBikeCollision(mb, &collision)
	}
	return collision
}

// CheckForObjectEventCollision evalúa la colisión completa de jugador (desmontar Surf, saltos, rocas,
// puertas giratorias y raíles de Bici Acrobática) (PBH: CheckForObjectEventCollision).
func (wm *WorldMovement) CheckForObjectEventCollision(obj *ObjectEvent, x, y int16, dir constants.Direction, mb constants.MetatileBehavior) Collision {
	collision := wm.GetCollisionAtCoords(obj, x, y, dir)

	if collision == CollisionElevationMismatch && wm.canStopSurfing(x, y, dir) {
		return CollisionStopSurfing
	}
	if wm.GetLedgeJumpDirection(x, y, dir) != constants.DirNone {
		if wm.World != nil {
			wm.World.IncrementGameStat(constants.GameStatJumpedDownLedges)
		}
		return CollisionLedgeJump
	}
	if collision == CollisionObjectEvent && wm.tryPushBoulder(x, y, dir) {
		return CollisionPushedBoulder
	}
	if collision == CollisionNone {
		if wm.CheckForRotatingGatePuzzleCollision(dir, x, y) {
			return CollisionRotatingGate
		}
		checkAcroBikeCollision(mb, &collision)
	}
	return collision
}

func (wm *WorldMovement) canStopSurfing(x, y int16, dir constants.Direction) bool {
	if (wm.PlayerAvatar.Flags&PlayerAvatarFlagSurfing) == 0 || wm.MapView == nil {
		return false
	}
	if wm.MapView.GetElevationAt(int(x), int(y)) != mapgrid.ElevationDefault {
		return false
	}
	occ := wm.GetObjectEventIDByPosition(x, y, mapgrid.ElevationDefault)
	if occ != ObjectEventsCount && (!wm.PlayerHasFollowerNPC() || occ != wm.GetFollowerNPCObjectID()) {
		return false
	}
	wm.SetPlayerAvatarTransitionFlags(PlayerAvatarFlagOnFoot)
	wm.PlayerSetAnimId(GetJumpSpecialMovementAction(dir), constants.CopyMoveJump)
	if wm.PlayerHasFollowerNPC() {
		wm.PrepareFollowerNPCDismountSurf()
	}
	return true
}

func (wm *WorldMovement) tryPushBoulder(x, y int16, dir constants.Direction) bool {
	if wm.World == nil || !wm.World.FlagGet(constants.FlagSysUseStrength) || wm.MapView == nil {
		return false
	}
	objID := wm.GetObjectEventIDByXY(x, y)
	if objID == ObjectEventsCount {
		return false
	}
	boulder := &wm.ObjectEvents[objID]
	if boulder.GraphicsID != constants.ObjEventGfxPushableBoulder && boulder.GraphicsID != constants.ObjEventGfxPushableBoulderFRLG {
		return false
	}
	nx, ny := boulder.CurrentCoords.X, boulder.CurrentCoords.Y
	MoveCoords(dir, &nx, &ny)
	if wm.GetCollisionAtCoords(boulder, nx, ny, dir) == CollisionNone &&
		!mapgrid.MetatileBehaviorIsNonAnimDoor(wm.MapView.GetMetatileBehaviorAt(int(nx), int(ny))) {
		wm.ObjectEventForceSetHeldMovement(boulder, GetWalkSlowMovementAction(dir))
		wm.emitEvent(MovementEvent{Kind: MovementEventBoulderPushed, Direction: dir, X: nx, Y: ny, Detail: uint16(boulder.LocalID)})
		return true
	}
	return false
}

func checkAcroBikeCollision(mb constants.MetatileBehavior, collision *Collision) {
	switch {
	case mapgrid.MetatileBehaviorIsBumpySlope(mb):
		*collision = CollisionWheelieHop
	case mapgrid.MetatileBehaviorIsIsolatedVerticalRail(mb):
		*collision = CollisionIsolatedVerticalRail
	case mapgrid.MetatileBehaviorIsIsolatedHorizontalRail(mb):
		*collision = CollisionIsolatedHorizontalRail
	case mapgrid.MetatileBehaviorIsVerticalRail(mb):
		*collision = CollisionVerticalRail
	case mapgrid.MetatileBehaviorIsHorizontalRail(mb):
		*collision = CollisionHorizontalRail
	}
}

// GetRightSideStairsDirection convierte movimiento E/W en diagonal sobre escaleras laterales derechas (PBH: GetRightSideStairsDirection).
func GetRightSideStairsDirection(dir constants.Direction) constants.Direction {
	switch dir {
	case constants.DirWest:
		return constants.DirNorthwest
	case constants.DirEast:
		return constants.DirSoutheast
	default:
		if dir > constants.DirEast {
			dir -= constants.DirEast
		}
		return dir
	}
}

// GetLeftSideStairsDirection convierte movimiento E/W en diagonal sobre escaleras laterales izquierdas (PBH: GetLeftSideStairsDirection).
func GetLeftSideStairsDirection(dir constants.Direction) constants.Direction {
	switch dir {
	case constants.DirWest:
		return constants.DirSouthwest
	case constants.DirEast:
		return constants.DirNortheast
	default:
		if dir > constants.DirEast {
			dir -= constants.DirEast
		}
		return dir
	}
}

// ObjectMovingOnRockStairs evalúa si el objeto camina más lento sobre escaleras de roca/laterales (PBH: ObjectMovingOnRockStairs).
func (wm *WorldMovement) ObjectMovingOnRockStairs(obj *ObjectEvent, dir constants.Direction) bool {
	if !wm.OwCfg.SlowMovementOnStairs || obj == nil || wm.MapView == nil {
		return false
	}
	if wm.IsFollowerVisible() && (obj.IsPlayer || obj.LocalID == constants.ObjEventIDFollower) {
		return false
	}
	x, y := obj.CurrentCoords.X, obj.CurrentCoords.Y
	switch dir {
	case constants.DirNorth:
		return mapgrid.MetatileBehaviorIsRockStairs(wm.MapView.GetMetatileBehaviorAt(int(x), int(y)))
	case constants.DirSouth:
		MoveCoords(constants.DirSouth, &x, &y)
		return mapgrid.MetatileBehaviorIsRockStairs(wm.MapView.GetMetatileBehaviorAt(int(x), int(y)))
	case constants.DirWest, constants.DirEast, constants.DirNortheast, constants.DirNorthwest, constants.DirSouthwest, constants.DirSoutheast:
		return obj.DirectionOverwrite != constants.DirNone
	default:
		return false
	}
}

// UpdateSpinData actualiza el temporizador de giro en el sitio del jugador (PBH: UpdateSpinData).
func (wm *WorldMovement) UpdateSpinData() {
	if wm.SpinData.SpinTimeout != 0 {
		wm.SpinData.SpinTimeout--
		if wm.SpinData.VBlanksSpinning < 2048 {
			wm.SpinData.VBlanksSpinning++
		}
		if wm.SpinData.SpinTimeout == 0 && wm.SpinData.SpinDirection != SpinDirectionNone {
			wm.SpinData.TriggerEvo = true
		}
	}
}

// ResetSpinTimer reinicia los contadores de giro en el sitio (PBH: ResetSpinTimer).
func (wm *WorldMovement) ResetSpinTimer() {
	wm.SpinData.SpinTimeout = 0
	wm.SpinData.VBlanksSpinning = 0
	wm.SpinData.SpinDirection = SpinDirectionNone
	wm.SpinData.SpinHistory = [4]constants.Direction{}
}

// WindUpSpinTimer registra un giro en el sitio y detecta patrones horario/antihorario (PBH: WindUpSpinTimer).
func (wm *WorldMovement) WindUpSpinTimer(dir constants.Direction) {
	wm.SpinData.SpinTimeout = 60
	wm.SpinData.SpinHistory[0] = wm.SpinData.SpinHistory[1]
	wm.SpinData.SpinHistory[1] = wm.SpinData.SpinHistory[2]
	wm.SpinData.SpinHistory[2] = wm.SpinData.SpinHistory[3]
	wm.SpinData.SpinHistory[3] = dir

	for _, pat := range clockwiseDirections {
		if wm.SpinData.SpinHistory == pat {
			wm.SpinData.SpinDirection = SpinDirectionClockwise
			return
		}
	}
	for _, pat := range counterClockwiseDirections {
		if wm.SpinData.SpinHistory == pat {
			wm.SpinData.SpinDirection = SpinDirectionCounterClockwise
			return
		}
	}
	wm.SpinData.SpinDirection = SpinDirectionNone
}

// CanTriggerSpinEvolution determina si el giro completado cumple evolución por giro (Milcery -> Alcremie)
// y deja preparado SpinDirection y Var0x8000..0x8002 (PBH: CanTriggerSpinEvolution en src/field_player_avatar.c:760-805).
func (wm *WorldMovement) CanTriggerSpinEvolution(party []entity.Pokemon, snap *catalog.CatalogSnapshot, evoCtx entity.EvolutionContext) (constants.EvoSpinDirection, bool) {
	var spinDir constants.EvoSpinDirection
	hasSpin := false

	if wm.World != nil {
		wm.World.SpecialVar0x8000 = uint16(constants.EvoNone)
	}
	if wm.SpinData.TriggerEvo {
		seconds := wm.SpinData.VBlanksSpinning / 60
		switch {
		case seconds >= 10:
			spinDir = constants.SpinEither
			hasSpin = true
		case seconds >= 5:
			if wm.SpinData.SpinDirection == SpinDirectionClockwise {
				spinDir = constants.SpinCWLong
				hasSpin = true
			} else if wm.SpinData.SpinDirection == SpinDirectionCounterClockwise {
				spinDir = constants.SpinCCWLong
				hasSpin = true
			}
		default:
			if wm.SpinData.SpinDirection == SpinDirectionClockwise {
				spinDir = constants.SpinCWShort
				hasSpin = true
			} else if wm.SpinData.SpinDirection == SpinDirectionCounterClockwise {
				spinDir = constants.SpinCCWShort
				hasSpin = true
			}
		}
		if wm.World != nil && hasSpin {
			wm.World.SpecialVar0x8000 = uint16(spinDir)
			wm.World.SpecialVar0x8001 = 0 // canStopEvo = false
			wm.World.SpecialVar0x8002 = 1 // tryMultiple = true
		}
		wm.SpinData.TriggerEvo = false
	}
	if !hasSpin || snap == nil {
		return spinDir, false
	}
	evoCtx.SpinDirection = spinDir
	evoCtx.Snap = snap
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		canStop := false
		target := entity.GetEvolutionTargetSpecies(&party[i], constants.EvoModeOverworldSpecial, uint16(constants.ItemNone), &canStop, constants.CheckEvo, evoCtx)
		if target != constants.SpeciesNone {
			return spinDir, true
		}
	}
	return spinDir, false
}

// IsPlayerFacingSurfableFishableWater comprueba si el tile frente al jugador es agua navegable/pescable (PBH: IsPlayerFacingSurfableFishableWater).
func (wm *WorldMovement) IsPlayerFacingSurfableFishableWater() bool {
	p := wm.PlayerObjectEvent()
	if p == nil || wm.MapView == nil {
		return false
	}
	x, y := wm.GetXYCoordsOneStepInFrontOfPlayer()
	mb := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
	return wm.GetCollisionAtCoords(p, x, y, p.FacingDirection) == CollisionElevationMismatch &&
		mapgrid.MetatileBehaviorIsSurfableFishableWater(mb)
}

// IsPlayerSurfingNorth indica si el jugador hace Surf mirando al norte (PBH: IsPlayerSurfingNorth).
func (wm *WorldMovement) IsPlayerSurfingNorth() bool {
	return wm.GetPlayerMovementDirection() == constants.DirNorth && wm.TestPlayerAvatarFlags(PlayerAvatarFlagSurfing)
}

// PartyHasMonWithSurf indica si algún Pokémon vivo del equipo conoce Surf (PBH: PartyHasMonWithSurf).
func PartyHasMonWithSurf(party []entity.Pokemon) bool {
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		if party[i].Box.SpeciesOrEgg() == constants.SpeciesNone || party[i].Box.SpeciesOrEgg() == constants.SpeciesEgg {
			continue
		}
		for _, m := range party[i].Box.Moves {
			if m == constants.MoveSurf {
				return true
			}
		}
	}
	return false
}

// IsPlayerCollidingWithFarawayIslandMew detecta colisión contra la casilla previa de Mew en Isla Suprema
// (PBH: IsPlayerCollidingWithFarawayIslandMew en src/field_player_avatar.c:1066-1097).
func (wm *WorldMovement) IsPlayerCollidingWithFarawayIslandMew(dir constants.Direction) bool {
	p := wm.PlayerObjectEvent()
	if p == nil {
		return false
	}
	px, py := p.CurrentCoords.X, p.CurrentCoords.Y
	MoveCoords(dir, &px, &py)
	mewID := wm.GetObjectEventIDByLocalIDAndMap(
		constants.LocalIDFarawayIslandMew,
		constants.MapNum(constants.MapFarawayIslandInterior),
		constants.MapGroup(constants.MapFarawayIslandInterior),
	)
	if mewID == ObjectEventsCount {
		return false
	}
	mew := &wm.ObjectEvents[mewID]
	if mew.PreviousCoords.X == px {
		if mew.PreviousCoords.Y != py || mew.CurrentCoords.X != mew.PreviousCoords.X || mew.CurrentCoords.Y != mew.PreviousCoords.Y {
			if mew.PreviousCoords.X == px && mew.PreviousCoords.Y == py {
				return true
			}
		}
	}
	return false
}
