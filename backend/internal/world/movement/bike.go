// PBH Ref: src/bike.c, include/bike.h (Bici Carrera, Bici Acrobática, Bici Estándar y Camino de Bicis)
package movement

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
)

type bikeHistoryInputInfo struct {
	dirHistoryMatch           uint32
	abStartSelectHistoryMatch uint32
	dirHistoryMask            uint32
	abStartSelectHistoryMask  uint32
	dirTimerMax               uint8
	abStartSelectTimerMax     uint8
	direction                 constants.Direction
}

var machBikeSpeeds = [3]PlayerSpeed{
	PlayerSpeedNormal,
	PlayerSpeedFast,
	PlayerSpeedFastest,
}

var acroBikeTricksList = [4]bikeHistoryInputInfo{
	{uint32(constants.DirSouth), uint32(KeyB), 0xF, 0xF, 4, 4, constants.DirSouth},
	{uint32(constants.DirNorth), uint32(KeyB), 0xF, 0xF, 4, 4, constants.DirNorth},
	{uint32(constants.DirWest), uint32(KeyB), 0xF, 0xF, 4, 4, constants.DirWest},
	{uint32(constants.DirEast), uint32(KeyB), 0xF, 0xF, 4, 4, constants.DirEast},
}

// MovePlayerOnBike despacha el movimiento según el tipo de bicicleta montada (PBH: MovePlayerOnBike).
func (wm *WorldMovement) MovePlayerOnBike(dir constants.Direction, newKeys, heldKeys uint16) {
	if (wm.PlayerAvatar.Flags&PlayerAvatarFlagMachBike) != 0 && (wm.PlayerAvatar.Flags&PlayerAvatarFlagAcroBike) != 0 {
		wm.movePlayerOnStandardBike(dir, newKeys, heldKeys)
	} else if (wm.PlayerAvatar.Flags & PlayerAvatarFlagMachBike) != 0 {
		wm.movePlayerOnMachBike(dir)
	} else {
		wm.movePlayerOnAcroBike(dir, newKeys, heldKeys)
	}
}

func normalizeStairsDirection(dir constants.Direction) constants.Direction {
	switch dir {
	case constants.DirSouthwest, constants.DirNorthwest:
		return constants.DirWest
	case constants.DirSoutheast, constants.DirNortheast:
		return constants.DirEast
	default:
		return dir
	}
}

// ---- Standard Bike ----

func (wm *WorldMovement) movePlayerOnStandardBike(dir constants.Direction, newKeys, heldKeys uint16) {
	trans := wm.getStandardBikeTransitionID(&dir, newKeys, heldKeys)
	p := wm.PlayerObjectEvent()
	switch trans {
	case BikeTransFaceDirection:
		wm.PlayerFaceDirection(dir)
	case BikeTransTurning:
		if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
			dir = p.MovementDirection
		}
		wm.PlayerFaceDirection(dir)
	case BikeTransMove:
		if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
			wm.PlayerFaceDirection(p.MovementDirection)
			return
		}
		col := wm.getBikeCollision(dir)
		if col > CollisionNone && col < CollisionVerticalRail {
			if col == CollisionLedgeJump {
				wm.PlayerJumpLedge(dir)
			} else if col == CollisionObjectEvent && wm.IsPlayerCollidingWithFarawayIslandMew(dir) {
				wm.PlayerOnBikeCollideWithFarawayIslandMew(dir)
			} else if col < CollisionStopSurfing || col > CollisionRotatingGate {
				wm.PlayerOnBikeCollide(dir)
			}
		} else if p != nil && wm.ObjectMovingOnRockStairs(p, dir) {
			wm.PlayerWalkFast(dir)
		} else {
			wm.PlayerRideWaterCurrent(dir)
		}
	case BikeTransDownhill:
		col := wm.getBikeCollision(constants.DirSouth)
		if col == CollisionNone {
			wm.PlayerWalkFaster(constants.DirSouth)
		} else if col == CollisionLedgeJump {
			wm.PlayerJumpLedge(constants.DirSouth)
		}
	case BikeTransUphill:
		if wm.getBikeCollision(dir) == CollisionNone {
			wm.PlayerWalkNormal(dir)
		}
	}
}

func (wm *WorldMovement) getStandardBikeTransitionID(dirPtr *constants.Direction, newKeys, heldKeys uint16) StandardBikeTransition {
	p := wm.PlayerObjectEvent()
	curDir := normalizeStairsDirection(wm.GetPlayerMovementDirection())

	switch StandardBikeState(wm.PlayerAvatar.AcroBikeState) {
	case BikeStateTurning:
		*dirPtr = wm.PlayerAvatar.NewDirBackup
		wm.PlayerAvatar.RunningState = TurnDirection
		wm.PlayerAvatar.AcroBikeState = AcroState(BikeStateNormal)
		wm.bikeSetBikeStill()
		return BikeTransTurning
	case BikeStateSlope:
		if p != nil && mapgrid.MetatileBehaviorIsCyclingRoadPullDownTile(p.CurrentMetatileBehavior) {
			if *dirPtr != curDir {
				wm.PlayerAvatar.AcroBikeState = AcroState(BikeStateTurning)
				wm.PlayerAvatar.NewDirBackup = *dirPtr
				wm.PlayerAvatar.RunningState = NotMoving
				return wm.getStandardBikeTransitionID(dirPtr, newKeys, heldKeys)
			}
			wm.PlayerAvatar.RunningState = Moving
			wm.PlayerAvatar.AcroBikeState = AcroState(BikeStateSlope)
			if *dirPtr < constants.DirNorth {
				return BikeTransDownhill
			}
			return BikeTransUphill
		}
		wm.PlayerAvatar.AcroBikeState = AcroState(BikeStateNormal)
		if *dirPtr == constants.DirNone {
			*dirPtr = curDir
			wm.PlayerAvatar.RunningState = NotMoving
			return BikeTransFaceDirection
		}
		wm.PlayerAvatar.RunningState = Moving
		return BikeTransMove
	default: // BikeStateNormal
		wm.PlayerAvatar.BikeFrameCounter = 0
		if p != nil && mapgrid.MetatileBehaviorIsCyclingRoadPullDownTile(p.CurrentMetatileBehavior) {
			if (heldKeys & KeyB) == 0 {
				wm.PlayerAvatar.AcroBikeState = AcroState(BikeStateSlope)
				wm.PlayerAvatar.RunningState = Moving
				if *dirPtr < constants.DirNorth {
					return BikeTransDownhill
				}
				return BikeTransUphill
			}
			if *dirPtr != constants.DirNone {
				wm.PlayerAvatar.AcroBikeState = AcroState(BikeStateSlope)
				wm.PlayerAvatar.RunningState = Moving
				return BikeTransUphill
			}
		}
		if *dirPtr == constants.DirNone {
			*dirPtr = curDir
			wm.PlayerAvatar.RunningState = NotMoving
			return BikeTransFaceDirection
		}
		if *dirPtr != curDir && wm.PlayerAvatar.RunningState != Moving {
			wm.PlayerAvatar.AcroBikeState = AcroState(BikeStateTurning)
			wm.PlayerAvatar.NewDirBackup = *dirPtr
			wm.PlayerAvatar.RunningState = NotMoving
			return wm.getStandardBikeTransitionID(dirPtr, newKeys, heldKeys)
		}
		wm.PlayerAvatar.RunningState = Moving
		return BikeTransMove
	}
}

// ---- Mach Bike ----

func (wm *WorldMovement) movePlayerOnMachBike(dir constants.Direction) {
	trans := wm.getMachBikeTransition(&dir)
	switch trans {
	case MachTransFaceDirection:
		wm.machBikeTransitionFaceDirection(dir)
	case MachTransTurnDirection:
		wm.machBikeTransitionTurnDirection(dir)
	case MachTransKeepMoving:
		wm.machBikeTransitionTrySpeedUp(dir)
	case MachTransStartMoving:
		wm.machBikeTransitionTrySlowDown(dir)
	}
}

func (wm *WorldMovement) getMachBikeTransition(dirTraveling *constants.Direction) MachTransition {
	curDir := normalizeStairsDirection(wm.GetPlayerMovementDirection())

	if *dirTraveling == constants.DirNone {
		*dirTraveling = curDir
		if wm.PlayerAvatar.BikeSpeed == PlayerSpeedStanding {
			wm.PlayerAvatar.RunningState = NotMoving
			return MachTransFaceDirection
		}
		wm.PlayerAvatar.RunningState = Moving
		return MachTransStartMoving
	}

	if *dirTraveling != curDir && wm.PlayerAvatar.RunningState != Moving {
		if wm.PlayerAvatar.BikeSpeed != PlayerSpeedStanding {
			*dirTraveling = curDir
			wm.PlayerAvatar.RunningState = Moving
			return MachTransStartMoving
		}
		wm.PlayerAvatar.RunningState = TurnDirection
		return MachTransTurnDirection
	}
	wm.PlayerAvatar.RunningState = Moving
	return MachTransKeepMoving
}

func (wm *WorldMovement) machBikeSpeedStep(dir constants.Direction) {
	switch wm.PlayerAvatar.BikeFrameCounter {
	case 0:
		wm.PlayerWalkNormal(dir)
	case 1:
		wm.PlayerWalkFast(dir)
	default:
		wm.PlayerWalkFaster(dir)
	}
}

func (wm *WorldMovement) machBikeTransitionFaceDirection(dir constants.Direction) {
	wm.PlayerFaceDirection(dir)
	wm.bikeSetBikeStill()
}

func (wm *WorldMovement) machBikeTransitionTurnDirection(dir constants.Direction) {
	p := wm.PlayerObjectEvent()
	if p != nil && canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
		wm.PlayerTurnInPlace(dir)
		wm.bikeSetBikeStill()
	} else if p != nil {
		wm.machBikeTransitionFaceDirection(p.FacingDirection)
	}
}

func (wm *WorldMovement) machBikeTransitionTrySpeedUp(dir constants.Direction) {
	p := wm.PlayerObjectEvent()
	if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
		if wm.PlayerAvatar.BikeSpeed != PlayerSpeedStanding {
			wm.machBikeTransitionTrySlowDown(p.MovementDirection)
		} else {
			wm.machBikeTransitionFaceDirection(p.MovementDirection)
		}
		return
	}
	col := wm.getBikeCollision(dir)
	if col > CollisionNone && col < CollisionVerticalRail {
		if col == CollisionLedgeJump {
			wm.PlayerJumpLedge(dir)
		} else {
			wm.bikeSetBikeStill()
			if col == CollisionObjectEvent && wm.IsPlayerCollidingWithFarawayIslandMew(dir) {
				wm.PlayerOnBikeCollideWithFarawayIslandMew(dir)
			} else if col < CollisionStopSurfing || col > CollisionRotatingGate {
				wm.PlayerOnBikeCollide(dir)
			}
		}
		return
	}
	if p != nil && wm.ObjectMovingOnRockStairs(p, dir) && wm.PlayerAvatar.BikeFrameCounter > 1 {
		wm.PlayerAvatar.BikeFrameCounter--
	}
	wm.machBikeSpeedStep(dir)
	wm.PlayerAvatar.BikeSpeed = PlayerSpeed(wm.PlayerAvatar.BikeFrameCounter + (wm.PlayerAvatar.BikeFrameCounter >> 1))
	if wm.PlayerAvatar.BikeFrameCounter < 2 {
		wm.PlayerAvatar.BikeFrameCounter++
	}
}

func (wm *WorldMovement) machBikeTransitionTrySlowDown(dir constants.Direction) {
	if wm.PlayerAvatar.BikeSpeed != PlayerSpeedStanding {
		wm.PlayerAvatar.BikeSpeed--
		wm.PlayerAvatar.BikeFrameCounter = uint8(wm.PlayerAvatar.BikeSpeed)
	}
	col := wm.getBikeCollision(dir)
	if col > CollisionNone && col < CollisionVerticalRail {
		if col == CollisionLedgeJump {
			wm.PlayerJumpLedge(dir)
		} else {
			wm.bikeSetBikeStill()
			if col == CollisionObjectEvent && wm.IsPlayerCollidingWithFarawayIslandMew(dir) {
				wm.PlayerOnBikeCollideWithFarawayIslandMew(dir)
			} else if col < CollisionStopSurfing || col > CollisionRotatingGate {
				wm.PlayerOnBikeCollide(dir)
			}
		}
		return
	}
	wm.machBikeSpeedStep(dir)
}

// ---- Acro Bike ----

func (wm *WorldMovement) movePlayerOnAcroBike(dir constants.Direction, newKeys, heldKeys uint16) {
	trans := wm.checkMovementInputAcroBike(&dir, newKeys, heldKeys)
	p := wm.PlayerObjectEvent()

	switch trans {
	case AcroTransFaceDirection:
		wm.PlayerFaceDirection(dir)
	case AcroTransTurnDirection:
		if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
			dir = p.MovementDirection
		}
		wm.PlayerFaceDirection(dir)
	case AcroTransMoving:
		if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
			wm.PlayerFaceDirection(p.MovementDirection)
			return
		}
		col := wm.getBikeCollision(dir)
		if col > CollisionNone && col < CollisionVerticalRail {
			if col == CollisionLedgeJump {
				wm.PlayerJumpLedge(dir)
			} else if col == CollisionObjectEvent && wm.IsPlayerCollidingWithFarawayIslandMew(dir) {
				wm.PlayerOnBikeCollideWithFarawayIslandMew(dir)
			} else if col < CollisionStopSurfing || col > CollisionRotatingGate {
				wm.PlayerOnBikeCollide(dir)
			}
		} else if p != nil && wm.ObjectMovingOnRockStairs(p, dir) {
			wm.PlayerWalkFast(dir)
		} else {
			wm.PlayerRideWaterCurrent(dir)
		}
	case AcroTransNormalToWheelie:
		if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
			dir = p.MovementDirection
		}
		wm.PlayerStartWheelie(dir)
	case AcroTransWheelieToNormal:
		if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
			dir = p.MovementDirection
		}
		wm.PlayerEndWheelie(dir)
	case AcroTransWheelieIdle:
		if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
			dir = p.MovementDirection
		}
		wm.PlayerIdleWheelie(dir)
	case AcroTransWheelieHoppingStanding:
		if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
			dir = p.MovementDirection
		}
		wm.PlayerStandingHoppingWheelie(dir)
	case AcroTransWheelieHoppingMoving:
		if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
			wm.PlayerStandingHoppingWheelie(p.MovementDirection)
			return
		}
		col := wm.getBikeCollision(dir)
		if col != CollisionNone && col != CollisionWheelieHop {
			if col == CollisionLedgeJump {
				wm.PlayerLedgeHoppingWheelie(dir)
				return
			}
			if col >= CollisionStopSurfing && col <= CollisionRotatingGate {
				return
			}
			if col < CollisionVerticalRail {
				wm.PlayerStandingHoppingWheelie(dir)
				return
			}
		}
		wm.PlayerMovingHoppingWheelie(dir)
	case AcroTransSideJump:
		col := wm.getBikeCollision(dir)
		if col != CollisionNone {
			if col == CollisionPushedBoulder {
				return
			}
			if col < CollisionIsolatedVerticalRail || !willPlayerCollideWithCollision(col, dir) {
				if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
					dir = p.MovementDirection
				}
				wm.PlayerFaceDirection(dir)
				return
			}
		}
		if p != nil {
			p.FacingDirectionLocked = true
		}
		wm.PlayerSetAnimId(GetJumpMovementAction(dir), constants.CopyMoveWalk)
	case AcroTransTurnJump:
		wm.PlayerAcroTurnJump(dir)
	case AcroTransWheelieMoving:
		wm.acroBikeWheelieStep(dir, false)
	case AcroTransWheelieRisingMoving:
		wm.acroBikeWheelieStep(dir, true)
	case AcroTransWheelieLoweringMoving:
		if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
			wm.PlayerEndWheelie(p.MovementDirection)
			return
		}
		col := wm.getBikeCollision(dir)
		if col > CollisionNone && col < CollisionVerticalRail {
			if col == CollisionLedgeJump {
				wm.PlayerJumpLedge(dir)
			} else if col < CollisionStopSurfing || col > CollisionRotatingGate {
				wm.PlayerEndWheelie(dir)
			}
			return
		}
		wm.PlayerEndWheelieWhileMoving(dir)
	case AcroTransDownhill:
		col := wm.getBikeCollision(constants.DirSouth)
		if col == CollisionNone {
			wm.PlayerWalkFaster(constants.DirSouth)
		} else if col == CollisionLedgeJump {
			wm.PlayerJumpLedge(constants.DirSouth)
		}
	case AcroTransUphill:
		if wm.getBikeCollision(dir) == CollisionNone {
			wm.PlayerWalkNormal(dir)
		}
	}
}

func (wm *WorldMovement) acroBikeWheelieStep(dir constants.Direction, rising bool) {
	p := wm.PlayerObjectEvent()
	if p != nil && !canBikeFaceDirOnMetatile(dir, p.CurrentMetatileBehavior) {
		if rising {
			wm.PlayerStartWheelie(p.MovementDirection)
		} else {
			wm.PlayerIdleWheelie(p.MovementDirection)
		}
		return
	}
	col := wm.getBikeCollision(dir)
	if col > CollisionNone && col < CollisionVerticalRail {
		if col == CollisionLedgeJump {
			wm.PlayerLedgeHoppingWheelie(dir)
		} else if col == CollisionWheelieHop {
			wm.PlayerIdleWheelie(dir)
		} else if col < CollisionStopSurfing {
			if p != nil && mapgrid.MetatileBehaviorIsBumpySlope(p.CurrentMetatileBehavior) {
				wm.PlayerIdleWheelie(dir)
			} else {
				wm.PlayerWheelieInPlace(dir)
			}
		}
		return
	}
	if rising {
		wm.PlayerPopWheelieWhileMoving(dir)
	} else {
		wm.PlayerWheelieMove(dir)
	}
	wm.PlayerAvatar.RunningState = Moving
}

func (wm *WorldMovement) checkMovementInputAcroBike(newDir *constants.Direction, newKeys, heldKeys uint16) AcroTransition {
	p := wm.PlayerObjectEvent()
	switch wm.PlayerAvatar.AcroBikeState {
	case AcroStateNormal:
		curDir := wm.GetPlayerMovementDirection()
		wm.PlayerAvatar.BikeFrameCounter = 0
		if p != nil && mapgrid.MetatileBehaviorIsCyclingRoadPullDownTile(p.CurrentMetatileBehavior) {
			if (heldKeys & KeyB) == 0 {
				wm.PlayerAvatar.AcroBikeState = AcroStateSlope
				wm.PlayerAvatar.RunningState = Moving
				if *newDir < constants.DirNorth {
					return AcroTransDownhill
				}
				return AcroTransUphill
			}
			if *newDir != constants.DirNone {
				wm.PlayerAvatar.AcroBikeState = AcroStateSlope
				wm.PlayerAvatar.RunningState = Moving
				return AcroTransUphill
			}
		}
		if *newDir == constants.DirNone {
			if (newKeys & KeyB) != 0 {
				*newDir = curDir
				wm.PlayerAvatar.RunningState = NotMoving
				wm.PlayerAvatar.AcroBikeState = AcroStateWheelieStanding
				return AcroTransNormalToWheelie
			}
			*newDir = curDir
			wm.PlayerAvatar.RunningState = NotMoving
			return AcroTransFaceDirection
		}
		if *newDir == curDir && (heldKeys&KeyB) != 0 && wm.PlayerAvatar.BikeSpeed == PlayerSpeedStanding {
			wm.PlayerAvatar.BikeSpeed++
			wm.PlayerAvatar.AcroBikeState = AcroStateWheelieMoving
			return AcroTransWheelieRisingMoving
		}
		if *newDir != curDir && wm.PlayerAvatar.RunningState != Moving {
			wm.PlayerAvatar.AcroBikeState = AcroStateTurning
			wm.PlayerAvatar.NewDirBackup = *newDir
			wm.PlayerAvatar.RunningState = NotMoving
			return wm.checkMovementInputAcroBike(newDir, newKeys, heldKeys)
		}
		wm.PlayerAvatar.RunningState = Moving
		return AcroTransMoving

	case AcroStateTurning:
		*newDir = wm.PlayerAvatar.NewDirBackup
		wm.PlayerAvatar.BikeFrameCounter++
		if wm.PlayerAvatar.BikeFrameCounter > 6 {
			wm.PlayerAvatar.RunningState = TurnDirection
			wm.PlayerAvatar.AcroBikeState = AcroStateNormal
			wm.bikeSetBikeStill()
			return AcroTransTurnDirection
		}
		curDir := wm.GetPlayerMovementDirection()
		if *newDir == wm.acroBikeGetJumpDirection() && *newDir != constants.DirNone {
			wm.bikeSetBikeStill()
			wm.PlayerAvatar.BikeSpeed = PlayerSpeedNormal
			if *newDir == GetOppositeDirection(curDir) {
				wm.PlayerAvatar.AcroBikeState = AcroStateTurnJump
				return AcroTransTurnJump
			}
			wm.PlayerAvatar.RunningState = Moving
			wm.PlayerAvatar.AcroBikeState = AcroStateSideJump
			return AcroTransSideJump
		}
		*newDir = curDir
		return AcroTransFaceDirection

	case AcroStateWheelieStanding:
		curDir := wm.GetPlayerMovementDirection()
		wm.PlayerAvatar.RunningState = NotMoving
		if (heldKeys & KeyB) != 0 {
			wm.PlayerAvatar.BikeFrameCounter++
		} else {
			wm.PlayerAvatar.BikeFrameCounter = 0
			if p == nil || !mapgrid.MetatileBehaviorIsBumpySlope(p.CurrentMetatileBehavior) {
				*newDir = curDir
				wm.PlayerAvatar.AcroBikeState = AcroStateNormal
				wm.bikeSetBikeStill()
				return AcroTransWheelieToNormal
			}
		}
		if wm.PlayerAvatar.BikeFrameCounter >= 40 {
			*newDir = curDir
			wm.PlayerAvatar.AcroBikeState = AcroStateBunnyHop
			wm.bikeSetBikeStill()
			return AcroTransWheelieHoppingStanding
		}
		if *newDir == curDir {
			wm.PlayerAvatar.RunningState = Moving
			wm.PlayerAvatar.AcroBikeState = AcroStateWheelieMoving
			wm.bikeSetBikeStill()
			return AcroTransWheelieMoving
		}
		if *newDir == constants.DirNone {
			*newDir = curDir
			return AcroTransWheelieIdle
		}
		wm.PlayerAvatar.RunningState = TurnDirection
		return AcroTransWheelieIdle

	case AcroStateBunnyHop:
		curDir := wm.GetPlayerMovementDirection()
		if (heldKeys & KeyB) == 0 {
			wm.bikeSetBikeStill()
			if p != nil && mapgrid.MetatileBehaviorIsBumpySlope(p.CurrentMetatileBehavior) {
				wm.PlayerAvatar.AcroBikeState = AcroStateWheelieStanding
				return wm.checkMovementInputAcroBike(newDir, newKeys, heldKeys)
			}
			*newDir = curDir
			wm.PlayerAvatar.RunningState = NotMoving
			wm.PlayerAvatar.AcroBikeState = AcroStateNormal
			return AcroTransWheelieToNormal
		}
		if *newDir == constants.DirNone {
			*newDir = curDir
			wm.PlayerAvatar.RunningState = NotMoving
			return AcroTransWheelieHoppingStanding
		}
		if *newDir != curDir && wm.PlayerAvatar.RunningState != Moving {
			wm.PlayerAvatar.RunningState = TurnDirection
			return AcroTransWheelieHoppingStanding
		}
		wm.PlayerAvatar.RunningState = Moving
		return AcroTransWheelieHoppingMoving

	case AcroStateWheelieMoving:
		curDir := wm.GetPlayerFacingDirection()
		if (heldKeys & KeyB) == 0 {
			wm.bikeSetBikeStill()
			if p == nil || !mapgrid.MetatileBehaviorIsBumpySlope(p.CurrentMetatileBehavior) {
				wm.PlayerAvatar.AcroBikeState = AcroStateNormal
				if *newDir == constants.DirNone {
					*newDir = curDir
					wm.PlayerAvatar.RunningState = NotMoving
					return AcroTransWheelieToNormal
				}
				if *newDir != curDir && wm.PlayerAvatar.RunningState != Moving {
					wm.PlayerAvatar.RunningState = NotMoving
					return AcroTransWheelieToNormal
				}
				wm.PlayerAvatar.RunningState = Moving
				return AcroTransWheelieLoweringMoving
			}
			wm.PlayerAvatar.AcroBikeState = AcroStateWheelieStanding
			return wm.checkMovementInputAcroBike(newDir, newKeys, heldKeys)
		}
		if *newDir == constants.DirNone {
			*newDir = curDir
			wm.PlayerAvatar.AcroBikeState = AcroStateWheelieStanding
			wm.PlayerAvatar.RunningState = NotMoving
			wm.bikeSetBikeStill()
			return AcroTransWheelieIdle
		}
		if curDir != *newDir && wm.PlayerAvatar.RunningState != Moving {
			wm.PlayerAvatar.RunningState = NotMoving
			return AcroTransWheelieIdle
		}
		wm.PlayerAvatar.RunningState = Moving
		return AcroTransWheelieMoving

	case AcroStateSideJump:
		if p != nil {
			p.FacingDirectionLocked = false
			wm.ObjectEventSetDirection(p, p.FacingDirection)
		}
		wm.PlayerAvatar.AcroBikeState = AcroStateNormal
		return wm.checkMovementInputAcroBike(newDir, newKeys, heldKeys)

	case AcroStateTurnJump:
		wm.PlayerAvatar.AcroBikeState = AcroStateNormal
		return wm.checkMovementInputAcroBike(newDir, newKeys, heldKeys)

	case AcroStateSlope:
		curDir := wm.GetPlayerMovementDirection()
		if p != nil && mapgrid.MetatileBehaviorIsCyclingRoadPullDownTile(p.CurrentMetatileBehavior) {
			if *newDir != curDir && wm.PlayerAvatar.RunningState != Moving {
				wm.PlayerAvatar.AcroBikeState = AcroStateTurning
				wm.PlayerAvatar.NewDirBackup = *newDir
				wm.PlayerAvatar.RunningState = NotMoving
				return wm.checkMovementInputAcroBike(newDir, newKeys, heldKeys)
			}
			wm.PlayerAvatar.RunningState = Moving
			wm.PlayerAvatar.AcroBikeState = AcroStateSlope
			if *newDir < constants.DirNorth {
				return AcroTransDownhill
			}
			return AcroTransUphill
		}
		wm.PlayerAvatar.AcroBikeState = AcroStateNormal
		if *newDir == constants.DirNone {
			*newDir = curDir
			wm.PlayerAvatar.RunningState = NotMoving
			return AcroTransFaceDirection
		}
		wm.PlayerAvatar.RunningState = Moving
		return AcroTransMoving

	default:
		return AcroTransFaceDirection
	}
}

// ---- Ring Buffers y Utilidades de Bicicleta ----

// BikeTryAcroBikeHistoryUpdate actualiza el historial de teclas/direcciones de la Bici Acrobática (PBH: Bike_TryAcroBikeHistoryUpdate).
func (wm *WorldMovement) BikeTryAcroBikeHistoryUpdate(_ uint16, heldKeys uint16) {
	if (wm.PlayerAvatar.Flags & PlayerAvatarFlagAcroBike) == 0 {
		return
	}
	dir := bikeDPadToDirection(heldKeys)
	if uint32(dir) == (wm.PlayerAvatar.DirectionHistory & 0xF) {
		if wm.PlayerAvatar.DirTimerHistory[0] < 0xFF {
			wm.PlayerAvatar.DirTimerHistory[0]++
		}
	} else {
		wm.bikeUpdateDirTimerHistory(dir)
		wm.PlayerAvatar.BikeSpeed = PlayerSpeedStanding
	}

	btns := uint8(heldKeys & KeyABStartSelect)
	if uint32(btns) == (wm.PlayerAvatar.ABStartSelectHistory & 0xF) {
		if wm.PlayerAvatar.ABStartSelectTimerHistory[0] < 0xFF {
			wm.PlayerAvatar.ABStartSelectTimerHistory[0]++
		}
	} else {
		wm.bikeUpdateABStartSelectHistory(btns)
		wm.PlayerAvatar.BikeSpeed = PlayerSpeedStanding
	}
}

func (wm *WorldMovement) acroBikeGetJumpDirection() constants.Direction {
	for _, info := range acroBikeTricksList {
		dh := wm.PlayerAvatar.DirectionHistory & info.dirHistoryMask
		bh := wm.PlayerAvatar.ABStartSelectHistory & info.abStartSelectHistoryMask
		if dh == info.dirHistoryMatch && bh == info.abStartSelectHistoryMatch &&
			wm.PlayerAvatar.DirTimerHistory[0] <= info.dirTimerMax &&
			wm.PlayerAvatar.ABStartSelectTimerHistory[0] <= info.abStartSelectTimerMax {
			return info.direction
		}
	}
	return constants.DirNone
}

func (wm *WorldMovement) bikeUpdateDirTimerHistory(dir constants.Direction) {
	wm.PlayerAvatar.DirectionHistory = (wm.PlayerAvatar.DirectionHistory << 4) | (uint32(dir) & 0xF)
	for i := len(wm.PlayerAvatar.DirTimerHistory) - 1; i > 0; i-- {
		wm.PlayerAvatar.DirTimerHistory[i] = wm.PlayerAvatar.DirTimerHistory[i-1]
	}
	wm.PlayerAvatar.DirTimerHistory[0] = 1
}

func (wm *WorldMovement) bikeUpdateABStartSelectHistory(input uint8) {
	wm.PlayerAvatar.ABStartSelectHistory = (wm.PlayerAvatar.ABStartSelectHistory << 4) | (uint32(input) & 0xF)
	for i := len(wm.PlayerAvatar.ABStartSelectTimerHistory) - 1; i > 0; i-- {
		wm.PlayerAvatar.ABStartSelectTimerHistory[i] = wm.PlayerAvatar.ABStartSelectTimerHistory[i-1]
	}
	wm.PlayerAvatar.ABStartSelectTimerHistory[0] = 1
}

func bikeDPadToDirection(heldKeys uint16) constants.Direction {
	switch {
	case (heldKeys & KeyUp) != 0:
		return constants.DirNorth
	case (heldKeys & KeyDown) != 0:
		return constants.DirSouth
	case (heldKeys & KeyLeft) != 0:
		return constants.DirWest
	case (heldKeys & KeyRight) != 0:
		return constants.DirEast
	default:
		return constants.DirNone
	}
}

func (wm *WorldMovement) getBikeCollision(dir constants.Direction) Collision {
	p := wm.PlayerObjectEvent()
	if p == nil || wm.MapView == nil {
		return CollisionNone
	}
	x, y := p.CurrentCoords.X, p.CurrentCoords.Y
	MoveCoords(dir, &x, &y)
	mb := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
	col := wm.CheckForObjectEventCollision(p, x, y, dir, mb)
	if col > CollisionObjectEvent {
		return col
	}
	if col == CollisionNone && wm.isRunningDisallowedByMetatile(mb) {
		col = CollisionImpassable
	}
	if col != CollisionNone {
		wm.bikeTryAdvanceCyclingRoadCollisions()
	}
	return col
}

func (wm *WorldMovement) isRunningDisallowedByMetatile(mb constants.MetatileBehavior) bool {
	if mapgrid.MetatileBehaviorIsRunningDisallowed(mb) {
		return true
	}
	if mapgrid.MetatileBehaviorIsFortreeBridge(mb) && (wm.PlayerGetElevation()&1) == 0 {
		return true
	}
	return false
}

// RSIsRunningDisallowed indica si correr está prohibido en el metatile o en interiores (PBH: RS_IsRunningDisallowed).
func (wm *WorldMovement) RSIsRunningDisallowed(mb constants.MetatileBehavior) bool {
	return wm.isRunningDisallowedByMetatile(mb) || wm.GetCurrentMapType() == constants.MapTypeIndoor
}

// IsRunningDisallowed evalúa OwCfg.RunningIndoors y restricciones del metatile (PBH: IsRunningDisallowed).
func (wm *WorldMovement) IsRunningDisallowed(mb constants.MetatileBehavior) bool {
	if wm.OwCfg.RunningIndoors == constants.Gen3 && (wm.MapView == nil || !wm.MapView.Header.AllowRunning) {
		return true
	}
	return wm.isRunningDisallowedByMetatile(mb)
}

func (wm *WorldMovement) bikeTryAdvanceCyclingRoadCollisions() {
	if wm.BikeCyclingChallenge && wm.BikeCollisions < 100 {
		wm.BikeCollisions++
	}
}

func canBikeFaceDirOnMetatile(dir constants.Direction, mb constants.MetatileBehavior) bool {
	if dir == constants.DirEast || dir == constants.DirWest {
		if mapgrid.MetatileBehaviorIsIsolatedVerticalRail(mb) || mapgrid.MetatileBehaviorIsVerticalRail(mb) {
			return false
		}
	} else {
		if mapgrid.MetatileBehaviorIsIsolatedHorizontalRail(mb) || mapgrid.MetatileBehaviorIsHorizontalRail(mb) {
			return false
		}
	}
	return true
}

func willPlayerCollideWithCollision(col Collision, dir constants.Direction) bool {
	if dir == constants.DirNorth || dir == constants.DirSouth {
		if col == CollisionIsolatedVerticalRail || col == CollisionVerticalRail {
			return false
		}
	} else if col == CollisionIsolatedHorizontalRail || col == CollisionHorizontalRail {
		return false
	}
	return true
}

// IsBikingDisallowedByPlayer comprueba si el estado/terreno del jugador impide montar bicicleta (PBH: IsBikingDisallowedByPlayer).
func (wm *WorldMovement) IsBikingDisallowedByPlayer() bool {
	if (wm.PlayerAvatar.Flags & (PlayerAvatarFlagSurfing | PlayerAvatarFlagUnderwater)) != 0 {
		return true
	}
	if wm.MapView == nil {
		return true
	}
	x, y := wm.PlayerGetDestCoords()
	return wm.isRunningDisallowedByMetatile(wm.MapView.GetMetatileBehaviorAt(int(x), int(y)))
}

// IsPlayerNotUsingAcroBikeOnBumpySlope devuelve false si está en Bici Acrobática sobre pendiente bacheada (PBH: IsPlayerNotUsingAcroBikeOnBumpySlope).
func (wm *WorldMovement) IsPlayerNotUsingAcroBikeOnBumpySlope() bool {
	p := wm.PlayerObjectEvent()
	if wm.TestPlayerAvatarFlags(PlayerAvatarFlagAcroBike) && p != nil && mapgrid.MetatileBehaviorIsBumpySlope(p.CurrentMetatileBehavior) {
		return false
	}
	return true
}

// GetOnOffBike monta o desmonta la bicicleta actualizando música y NPC acompañante (PBH: GetOnOffBike).
func (wm *WorldMovement) GetOnOffBike(transitionFlags uint8) {
	if (wm.PlayerAvatar.Flags & PlayerAvatarFlagBike) != 0 {
		wm.SetPlayerAvatarTransitionFlags(PlayerAvatarFlagOnFoot)
		wm.OverworldClearSavedMusic()
	} else {
		wm.SetPlayerAvatarTransitionFlags(transitionFlags)
	}
	wm.FollowerNPCHandleBike()
}

// BikeClearState reinicia el estado e historiales de la bicicleta (PBH: BikeClearState).
func (wm *WorldMovement) BikeClearState(newDirHistory, newABStartHistory uint32) {
	wm.PlayerAvatar.AcroBikeState = AcroStateNormal
	wm.PlayerAvatar.NewDirBackup = constants.DirNone
	wm.PlayerAvatar.BikeFrameCounter = 0
	wm.PlayerAvatar.BikeSpeed = PlayerSpeedStanding
	wm.PlayerAvatar.DirectionHistory = newDirHistory
	wm.PlayerAvatar.ABStartSelectHistory = newABStartHistory
	wm.PlayerAvatar.LastSpinTile = 0
	wm.PlayerAvatar.DirTimerHistory = [8]uint8{}
	wm.PlayerAvatar.ABStartSelectTimerHistory = [8]uint8{}
}

// BikeUpdateBikeCounterSpeed actualiza bikeFrameCounter y bikeSpeed=counter+(counter>>1) (PBH: Bike_UpdateBikeCounterSpeed).
func (wm *WorldMovement) BikeUpdateBikeCounterSpeed(counter uint8) {
	wm.PlayerAvatar.BikeFrameCounter = counter
	wm.PlayerAvatar.BikeSpeed = PlayerSpeed(counter + (counter >> 1))
}

func (wm *WorldMovement) bikeSetBikeStill() {
	wm.PlayerAvatar.BikeFrameCounter = 0
	wm.PlayerAvatar.BikeSpeed = PlayerSpeedStanding
}

// GetPlayerSpeed devuelve la velocidad lógica actual del jugador (PBH: GetPlayerSpeed).
func (wm *WorldMovement) GetPlayerSpeed() PlayerSpeed {
	if (wm.PlayerAvatar.Flags & PlayerAvatarFlagMachBike) != 0 {
		idx := wm.PlayerAvatar.BikeFrameCounter
		if int(idx) >= len(machBikeSpeeds) {
			idx = uint8(len(machBikeSpeeds) - 1)
		}
		return machBikeSpeeds[idx]
	}
	if (wm.PlayerAvatar.Flags & PlayerAvatarFlagAcroBike) != 0 {
		return PlayerSpeedFaster
	}
	if (wm.PlayerAvatar.Flags & (PlayerAvatarFlagSurfing | PlayerAvatarFlagDash)) != 0 {
		return PlayerSpeedFast
	}
	return PlayerSpeedNormal
}

// BikeHandleBumpySlopeJump mantiene el caballito al aterrizar en pendiente bacheada con Bici Acrobática (PBH: Bike_HandleBumpySlopeJump).
func (wm *WorldMovement) BikeHandleBumpySlopeJump() {
	if (wm.PlayerAvatar.Flags&PlayerAvatarFlagAcroBike) == 0 || wm.MapView == nil {
		return
	}
	x, y := wm.PlayerGetDestCoords()
	if mapgrid.MetatileBehaviorIsBumpySlope(wm.MapView.GetMetatileBehaviorAt(int(x), int(y))) {
		wm.PlayerAvatar.AcroBikeState = AcroStateWheelieStanding
		wm.PlayerUseAcroBikeOnBumpySlope(wm.GetPlayerMovementDirection())
	}
}
