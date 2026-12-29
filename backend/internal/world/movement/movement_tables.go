// PBH Ref: include/data/object_events/movement_action_func_tables.h, movement_type_func_tables.h, src/event_object_movement.c (helpers de acciones/direcciones)
package movement

import (
	"strconv"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
)

// MoveCoords desplaza (x, y) una unidad en la dirección indicada (PBH: MoveCoords).
func MoveCoords(dir constants.Direction, x, y *int16) {
	if x == nil || y == nil {
		return
	}
	dx, dy := mapgrid.DirectionVector(dir)
	*x += int16(dx)
	*y += int16(dy)
}

// GetOppositeDirection devuelve la dirección opuesta (PBH: GetOppositeDirection).
func GetOppositeDirection(dir constants.Direction) constants.Direction {
	switch dir {
	case constants.DirSouth:
		return constants.DirNorth
	case constants.DirNorth:
		return constants.DirSouth
	case constants.DirWest:
		return constants.DirEast
	case constants.DirEast:
		return constants.DirWest
	case constants.DirSouthwest:
		return constants.DirNortheast
	case constants.DirSoutheast:
		return constants.DirNorthwest
	case constants.DirNorthwest:
		return constants.DirSoutheast
	case constants.DirNortheast:
		return constants.DirSouthwest
	default:
		return constants.DirNone
	}
}

// GetDirectionToFace devuelve la dirección cardinal desde (x1,y1) hacia (x2,y2).
func GetDirectionToFace(x1, y1, x2, y2 int16) constants.Direction {
	dx := x2 - x1
	dy := y2 - y1
	if dx == 0 && dy == 0 {
		return constants.DirNone
	}
	absDX := dx
	if absDX < 0 {
		absDX = -absDX
	}
	absDY := dy
	if absDY < 0 {
		absDY = -absDY
	}
	if absDX > absDY {
		if dx > 0 {
			return constants.DirEast
		}
		return constants.DirWest
	}
	if dy > 0 {
		return constants.DirSouth
	}
	return constants.DirNorth
}

func dirOffset4(dir constants.Direction) constants.MovementAction {
	switch dir {
	case constants.DirSouth:
		return 0
	case constants.DirNorth:
		return 1
	case constants.DirWest:
		return 2
	case constants.DirEast:
		return 3
	default:
		return 0
	}
}

func dirOffsetDiag(dir constants.Direction) (constants.MovementAction, bool) {
	switch dir {
	case constants.DirNorthwest:
		return 0, true
	case constants.DirNortheast:
		return 1, true
	case constants.DirSouthwest:
		return 2, true
	case constants.DirSoutheast:
		return 3, true
	default:
		return 0, false
	}
}

// Constructores de MovementAction por dirección (PBH: Get*MovementAction en src/event_object_movement.c).
func GetFaceDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionFaceDown + dirOffset4(dir)
}

func GetWalkSlowMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionWalkSlowDown + dirOffset4(dir)
}

func GetWalkNormalMovementAction(dir constants.Direction) constants.MovementAction {
	if off, ok := dirOffsetDiag(dir); ok {
		return constants.MovementActionWalkNormalDiagonalUpLeft + off
	}
	return constants.MovementActionWalkNormalDown + dirOffset4(dir)
}

func GetWalkFastMovementAction(dir constants.Direction) constants.MovementAction {
	if off, ok := dirOffsetDiag(dir); ok {
		return constants.MovementActionWalkFastDiagonalUpLeft + off
	}
	return constants.MovementActionWalkFastDown + dirOffset4(dir)
}

func GetWalkFasterMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionWalkFasterDown + dirOffset4(dir)
}

func GetSlideMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionSlideDown + dirOffset4(dir)
}

func GetRideWaterCurrentMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionRideWaterCurrentDown + dirOffset4(dir)
}

func GetPlayerRunMovementAction(dir constants.Direction) constants.MovementAction {
	if off, ok := dirOffsetDiag(dir); ok {
		return constants.MovementActionWalkFastDiagonalUpLeft + off
	}
	return constants.MovementActionPlayerRunDown + dirOffset4(dir)
}

func GetRunSlowMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionRunDownSlow + dirOffset4(dir)
}

func GetWalkSlowStairsMovementAction(dir constants.Direction) constants.MovementAction {
	if off, ok := dirOffsetDiag(dir); ok {
		return constants.MovementActionWalkSlowDiagonalUpLeft + off
	}
	return constants.MovementActionWalkSlowStairsDown + dirOffset4(dir)
}

func GetJump2MovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionJump2Down + dirOffset4(dir)
}

func GetJumpMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionJumpDown + dirOffset4(dir)
}

func GetJumpSpecialMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionJumpSpecialDown + dirOffset4(dir)
}

func GetJumpInPlaceMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionJumpInPlaceDown + dirOffset4(dir)
}

func GetWalkInPlaceSlowMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionWalkInPlaceSlowDown + dirOffset4(dir)
}

func GetWalkInPlaceNormalMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionWalkInPlaceNormalDown + dirOffset4(dir)
}

func GetWalkInPlaceFastMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionWalkInPlaceFastDown + dirOffset4(dir)
}

func GetWalkInPlaceFasterMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionWalkInPlaceFasterDown + dirOffset4(dir)
}

func GetAcroWheelieFaceDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionAcroWheelieFaceDown + dirOffset4(dir)
}

func GetAcroPopWheelieFaceDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionAcroPopWheelieDown + dirOffset4(dir)
}

func GetAcroEndWheelieFaceDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionAcroEndWheelieFaceDown + dirOffset4(dir)
}

func GetAcroWheelieHopFaceDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionAcroWheelieHopFaceDown + dirOffset4(dir)
}

func GetAcroWheelieHopDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionAcroWheelieHopDown + dirOffset4(dir)
}

func GetAcroWheelieJumpDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionAcroWheelieJumpDown + dirOffset4(dir)
}

func GetAcroWheelieInPlaceDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionAcroWheelieInPlaceDown + dirOffset4(dir)
}

func GetAcroPopWheelieMoveDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionAcroPopWheelieMoveDown + dirOffset4(dir)
}

func GetAcroWheelieMoveDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionAcroWheelieMoveDown + dirOffset4(dir)
}

func GetAcroEndWheelieMoveDirectionMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionAcroEndWheelieMoveDown + dirOffset4(dir)
}

func GetSpinMovementAction(dir constants.Direction) constants.MovementAction {
	return constants.MovementActionSpinDown + dirOffset4(dir)
}

// MovementActionSpec describe el efecto lógico de servidor de una acción de movimiento (sin sprites GBA).
type MovementActionSpec struct {
	Direction    constants.Direction
	StepDistance int16 // 0 = en el sitio, 1 = 1 tile, 2 = salto de 2 tiles (Jump2 / Ledge)
	Duration     uint8 // ticks lógicos para completar la acción
	Stationary   bool
	IsJump       bool
}

// DescribeMovementAction devuelve la especificación lógica de una MovementAction (PBH: gMovementActionFuncs_*).
func DescribeMovementAction(action constants.MovementAction) MovementActionSpec {
	dirFromBase := func(base constants.MovementAction) constants.Direction {
		switch action - base {
		case 0:
			return constants.DirSouth
		case 1:
			return constants.DirNorth
		case 2:
			return constants.DirWest
		case 3:
			return constants.DirEast
		default:
			return constants.DirNone
		}
	}
	diagFromBase := func(base constants.MovementAction) constants.Direction {
		switch action - base {
		case 0:
			return constants.DirNorthwest
		case 1:
			return constants.DirNortheast
		case 2:
			return constants.DirSouthwest
		case 3:
			return constants.DirSoutheast
		default:
			return constants.DirNone
		}
	}

	switch {
	case action >= constants.MovementActionFaceDown && action <= constants.MovementActionFaceRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionFaceDown), Duration: 1, Stationary: true}
	case action >= constants.MovementActionWalkSlowDown && action <= constants.MovementActionWalkSlowRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionWalkSlowDown), StepDistance: 1, Duration: 16}
	case action >= constants.MovementActionWalkNormalDown && action <= constants.MovementActionWalkNormalRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionWalkNormalDown), StepDistance: 1, Duration: 8}
	case action >= constants.MovementActionJump2Down && action <= constants.MovementActionJump2Right:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionJump2Down), StepDistance: 2, Duration: 16, IsJump: true}
	case action == constants.MovementActionDelay1:
		return MovementActionSpec{Duration: 1, Stationary: true}
	case action == constants.MovementActionDelay2:
		return MovementActionSpec{Duration: 2, Stationary: true}
	case action == constants.MovementActionDelay4:
		return MovementActionSpec{Duration: 4, Stationary: true}
	case action == constants.MovementActionDelay8:
		return MovementActionSpec{Duration: 8, Stationary: true}
	case action == constants.MovementActionDelay16:
		return MovementActionSpec{Duration: 16, Stationary: true}
	case action >= constants.MovementActionWalkFastDown && action <= constants.MovementActionWalkFastRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionWalkFastDown), StepDistance: 1, Duration: 4}
	case action >= constants.MovementActionWalkInPlaceSlowDown && action <= constants.MovementActionWalkInPlaceSlowRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionWalkInPlaceSlowDown), Duration: 16, Stationary: true}
	case action >= constants.MovementActionWalkInPlaceNormalDown && action <= constants.MovementActionWalkInPlaceNormalRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionWalkInPlaceNormalDown), Duration: 8, Stationary: true}
	case action >= constants.MovementActionWalkInPlaceFastDown && action <= constants.MovementActionWalkInPlaceFastRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionWalkInPlaceFastDown), Duration: 4, Stationary: true}
	case action >= constants.MovementActionWalkInPlaceFasterDown && action <= constants.MovementActionWalkInPlaceFasterRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionWalkInPlaceFasterDown), Duration: 2, Stationary: true}
	case action >= constants.MovementActionRideWaterCurrentDown && action <= constants.MovementActionRideWaterCurrentRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionRideWaterCurrentDown), StepDistance: 1, Duration: 4}
	case action >= constants.MovementActionWalkFasterDown && action <= constants.MovementActionWalkFasterRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionWalkFasterDown), StepDistance: 1, Duration: 2}
	case action >= constants.MovementActionSlideDown && action <= constants.MovementActionSlideRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionSlideDown), StepDistance: 1, Duration: 4}
	case action >= constants.MovementActionPlayerRunDown && action <= constants.MovementActionPlayerRunRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionPlayerRunDown), StepDistance: 1, Duration: 4}
	case action >= constants.MovementActionJumpSpecialDown && action <= constants.MovementActionJumpSpecialRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionJumpSpecialDown), StepDistance: 1, Duration: 8, IsJump: true}
	case action >= constants.MovementActionJumpDown && action <= constants.MovementActionJumpRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionJumpDown), StepDistance: 1, Duration: 8, IsJump: true}
	case action >= constants.MovementActionJumpInPlaceDown && action <= constants.MovementActionJumpInPlaceRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionJumpInPlaceDown), Duration: 8, Stationary: true, IsJump: true}
	case action >= constants.MovementActionAcroWheelieFaceDown && action <= constants.MovementActionAcroWheelieFaceRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionAcroWheelieFaceDown), Duration: 1, Stationary: true}
	case action >= constants.MovementActionAcroPopWheelieDown && action <= constants.MovementActionAcroPopWheelieRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionAcroPopWheelieDown), Duration: 4, Stationary: true}
	case action >= constants.MovementActionAcroEndWheelieFaceDown && action <= constants.MovementActionAcroEndWheelieFaceRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionAcroEndWheelieFaceDown), Duration: 4, Stationary: true}
	case action >= constants.MovementActionAcroWheelieHopFaceDown && action <= constants.MovementActionAcroWheelieHopFaceRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionAcroWheelieHopFaceDown), Duration: 8, Stationary: true, IsJump: true}
	case action >= constants.MovementActionAcroWheelieHopDown && action <= constants.MovementActionAcroWheelieHopRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionAcroWheelieHopDown), StepDistance: 1, Duration: 8, IsJump: true}
	case action >= constants.MovementActionAcroWheelieJumpDown && action <= constants.MovementActionAcroWheelieJumpRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionAcroWheelieJumpDown), StepDistance: 2, Duration: 16, IsJump: true}
	case action >= constants.MovementActionAcroWheelieInPlaceDown && action <= constants.MovementActionAcroWheelieInPlaceRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionAcroWheelieInPlaceDown), Duration: 4, Stationary: true}
	case action >= constants.MovementActionAcroPopWheelieMoveDown && action <= constants.MovementActionAcroPopWheelieMoveRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionAcroPopWheelieMoveDown), StepDistance: 1, Duration: 4}
	case action >= constants.MovementActionAcroWheelieMoveDown && action <= constants.MovementActionAcroWheelieMoveRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionAcroWheelieMoveDown), StepDistance: 1, Duration: 4}
	case action >= constants.MovementActionAcroEndWheelieMoveDown && action <= constants.MovementActionAcroEndWheelieMoveRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionAcroEndWheelieMoveDown), StepDistance: 1, Duration: 4}
	case action >= constants.MovementActionWalkNormalDiagonalUpLeft && action <= constants.MovementActionWalkNormalDiagonalDownRight:
		return MovementActionSpec{Direction: diagFromBase(constants.MovementActionWalkNormalDiagonalUpLeft), StepDistance: 1, Duration: 8}
	case action >= constants.MovementActionWalkSlowDiagonalUpLeft && action <= constants.MovementActionWalkSlowDiagonalDownRight:
		return MovementActionSpec{Direction: diagFromBase(constants.MovementActionWalkSlowDiagonalUpLeft), StepDistance: 1, Duration: 16}
	case action >= constants.MovementActionRunDownSlow && action <= constants.MovementActionRunRightSlow:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionRunDownSlow), StepDistance: 1, Duration: 6}
	case action >= constants.MovementActionWalkSlowStairsDown && action <= constants.MovementActionWalkSlowStairsRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionWalkSlowStairsDown), StepDistance: 1, Duration: 12}
	case action >= constants.MovementActionSurfStillDown && action <= constants.MovementActionSurfStillRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionSurfStillDown), Duration: 1, Stationary: true}
	case action >= constants.MovementActionWalkFastDiagonalUpLeft && action <= constants.MovementActionWalkFastDiagonalDownRight:
		return MovementActionSpec{Direction: diagFromBase(constants.MovementActionWalkFastDiagonalUpLeft), StepDistance: 1, Duration: 4}
	case action >= constants.MovementActionSpinDown && action <= constants.MovementActionSpinRight:
		return MovementActionSpec{Direction: dirFromBase(constants.MovementActionSpinDown), StepDistance: 1, Duration: 4}
	default:
		return MovementActionSpec{Duration: 1, Stationary: true}
	}
}

// MovementTypeInitialDirection devuelve la dirección inicial por defecto para cada MovementType (PBH: gInitialMovementTypeFacingDirections).
func MovementTypeInitialDirection(mt constants.MovementType) constants.Direction {
	switch mt {
	case constants.MovementTypeFaceUp,
		constants.MovementTypeWanderUpAndDown,
		constants.MovementTypeFaceUpAndLeft,
		constants.MovementTypeFaceUpAndRight,
		constants.MovementTypeWalkUpAndDown,
		constants.MovementTypeWalkSequenceUpRightLeftDown,
		constants.MovementTypeWalkSequenceUpLeftDownRight,
		constants.MovementTypeWalkSequenceUpLeftRightDown,
		constants.MovementTypeWalkSequenceUpRightDownLeft,
		constants.MovementTypeWalkInPlaceUp,
		constants.MovementTypeJogInPlaceUp,
		constants.MovementTypeRunInPlaceUp,
		constants.MovementTypeWalkSlowlyInPlaceUp:
		return constants.DirNorth
	case constants.MovementTypeFaceLeft,
		constants.MovementTypeWanderLeftAndRight,
		constants.MovementTypeFaceLeftAndRight,
		constants.MovementTypeFaceDownUpAndLeft,
		constants.MovementTypeWalkLeftAndRight,
		constants.MovementTypeWalkSequenceLeftRightUpDown,
		constants.MovementTypeWalkSequenceLeftDownUpRight,
		constants.MovementTypeWalkSequenceLeftDownRightUp,
		constants.MovementTypeWalkSequenceLeftUpRightDown,
		constants.MovementTypeWalkInPlaceLeft,
		constants.MovementTypeJogInPlaceLeft,
		constants.MovementTypeRunInPlaceLeft,
		constants.MovementTypeWalkSlowlyInPlaceLeft:
		return constants.DirWest
	case constants.MovementTypeFaceRight,
		constants.MovementTypeWanderRightAndLeft,
		constants.MovementTypeWalkRightAndLeft,
		constants.MovementTypeWalkSequenceRightLeftDownUp,
		constants.MovementTypeWalkSequenceRightUpDownLeft,
		constants.MovementTypeWalkSequenceRightUpLeftDown,
		constants.MovementTypeWalkSequenceRightDownLeftUp,
		constants.MovementTypeWalkInPlaceRight,
		constants.MovementTypeJogInPlaceRight,
		constants.MovementTypeRunInPlaceRight,
		constants.MovementTypeWalkSlowlyInPlaceRight:
		return constants.DirEast
	default:
		return constants.DirSouth
	}
}

var cardinalDirections = [4]constants.Direction{
	constants.DirSouth,
	constants.DirNorth,
	constants.DirWest,
	constants.DirEast,
}

// StepAutonomousNPC ejecuta un paso de IA de movimiento autónomo para un NPC según su MovementType
// (PBH: movement_type_func_tables.h). Devuelve true si inició una acción de movimiento.
func (wm *WorldMovement) StepAutonomousNPC(obj *ObjectEvent, r *rng.RNG) bool {
	if obj == nil || !obj.Active || obj.Frozen || obj.IsPlayer || obj.HeldMovementActive || obj.SingleMovementActive {
		return false
	}

	pickDir := func(dirs ...constants.Direction) constants.Direction {
		if len(dirs) == 0 {
			return constants.DirNone
		}
		if r == nil {
			return dirs[0]
		}
		return dirs[int(r.Random())%len(dirs)]
	}

	tryWalk := func(dir constants.Direction) bool {
		nx, ny := obj.CurrentCoords.X, obj.CurrentCoords.Y
		MoveCoords(dir, &nx, &ny)
		if wm.GetCollisionAtCoords(obj, nx, ny, dir) == CollisionNone {
			wm.ObjectEventSetHeldMovement(obj, GetWalkNormalMovementAction(dir))
			return true
		}
		wm.ObjectEventTurn(obj, dir)
		return false
	}

	switch obj.MovementType {
	case constants.MovementTypeLookAround:
		dir := pickDir(cardinalDirections[:]...)
		wm.ObjectEventTurn(obj, dir)
		return true
	case constants.MovementTypeWanderAround, constants.MovementTypeWanderAroundSlower:
		return tryWalk(pickDir(cardinalDirections[:]...))
	case constants.MovementTypeWanderUpAndDown, constants.MovementTypeWanderDownAndUp:
		return tryWalk(pickDir(constants.DirNorth, constants.DirSouth))
	case constants.MovementTypeWanderLeftAndRight, constants.MovementTypeWanderRightAndLeft:
		return tryWalk(pickDir(constants.DirWest, constants.DirEast))
	case constants.MovementTypeFaceDownAndUp:
		wm.ObjectEventTurn(obj, pickDir(constants.DirSouth, constants.DirNorth))
		return true
	case constants.MovementTypeFaceLeftAndRight:
		wm.ObjectEventTurn(obj, pickDir(constants.DirWest, constants.DirEast))
		return true
	case constants.MovementTypeFaceUpAndLeft:
		wm.ObjectEventTurn(obj, pickDir(constants.DirNorth, constants.DirWest))
		return true
	case constants.MovementTypeFaceUpAndRight:
		wm.ObjectEventTurn(obj, pickDir(constants.DirNorth, constants.DirEast))
		return true
	case constants.MovementTypeFaceDownAndLeft:
		wm.ObjectEventTurn(obj, pickDir(constants.DirSouth, constants.DirWest))
		return true
	case constants.MovementTypeFaceDownAndRight:
		wm.ObjectEventTurn(obj, pickDir(constants.DirSouth, constants.DirEast))
		return true
	case constants.MovementTypeCopyPlayer,
		constants.MovementTypeCopyPlayerOpposite,
		constants.MovementTypeCopyPlayerCounterclockwise,
		constants.MovementTypeCopyPlayerClockwise,
		constants.MovementTypeCopyPlayerInGrass,
		constants.MovementTypeCopyPlayerOppositeInGrass,
		constants.MovementTypeCopyPlayerCounterclockwiseInGrass,
		constants.MovementTypeCopyPlayerClockwiseInGrass:
		return wm.stepCopyPlayerMovement(obj)
	default:
		return false
	}
}

func transformCopyDirection(mt constants.MovementType, playerDir constants.Direction) constants.Direction {
	switch mt {
	case constants.MovementTypeCopyPlayerOpposite, constants.MovementTypeCopyPlayerOppositeInGrass:
		return GetOppositeDirection(playerDir)
	case constants.MovementTypeCopyPlayerClockwise, constants.MovementTypeCopyPlayerClockwiseInGrass:
		switch playerDir {
		case constants.DirNorth:
			return constants.DirEast
		case constants.DirEast:
			return constants.DirSouth
		case constants.DirSouth:
			return constants.DirWest
		case constants.DirWest:
			return constants.DirNorth
		}
	case constants.MovementTypeCopyPlayerCounterclockwise, constants.MovementTypeCopyPlayerCounterclockwiseInGrass:
		switch playerDir {
		case constants.DirNorth:
			return constants.DirWest
		case constants.DirWest:
			return constants.DirSouth
		case constants.DirSouth:
			return constants.DirEast
		case constants.DirEast:
			return constants.DirNorth
		}
	}
	return playerDir
}

func (wm *WorldMovement) stepCopyPlayerMovement(obj *ObjectEvent) bool {
	copyMove := wm.PlayerGetCopyableMovement()
	if copyMove == constants.CopyMoveNone {
		return false
	}
	player := wm.PlayerObjectEvent()
	if player == nil {
		return false
	}
	dir := transformCopyDirection(obj.MovementType, player.MovementDirection)
	if dir == constants.DirNone {
		dir = transformCopyDirection(obj.MovementType, player.FacingDirection)
	}
	switch copyMove {
	case constants.CopyMoveFace:
		wm.ObjectEventSetHeldMovement(obj, GetFaceDirectionMovementAction(dir))
		return true
	case constants.CopyMoveWalk, constants.CopyMoveWalkFast, constants.CopyMoveWalkFaster:
		nx, ny := obj.CurrentCoords.X, obj.CurrentCoords.Y
		MoveCoords(dir, &nx, &ny)
		if wm.GetCollisionAtCoords(obj, nx, ny, dir) != CollisionNone {
			wm.ObjectEventSetHeldMovement(obj, GetFaceDirectionMovementAction(dir))
			return true
		}
		switch copyMove {
		case constants.CopyMoveWalkFast:
			wm.ObjectEventSetHeldMovement(obj, GetWalkFastMovementAction(dir))
		case constants.CopyMoveWalkFaster:
			wm.ObjectEventSetHeldMovement(obj, GetWalkFasterMovementAction(dir))
		default:
			wm.ObjectEventSetHeldMovement(obj, GetWalkNormalMovementAction(dir))
		}
		return true
	default:
		wm.ObjectEventSetHeldMovement(obj, GetFaceDirectionMovementAction(dir))
		return true
	}
}

// ParseMovementType convierte el nombre PBH MOVEMENT_TYPE_* de un JSON de mapa a constants.MovementType.
func ParseMovementType(name string) constants.MovementType {
	switch strings.TrimSpace(name) {
	case "MOVEMENT_TYPE_LOOK_AROUND":
		return constants.MovementTypeLookAround
	case "MOVEMENT_TYPE_WANDER_AROUND":
		return constants.MovementTypeWanderAround
	case "MOVEMENT_TYPE_WANDER_UP_AND_DOWN":
		return constants.MovementTypeWanderUpAndDown
	case "MOVEMENT_TYPE_WANDER_DOWN_AND_UP":
		return constants.MovementTypeWanderDownAndUp
	case "MOVEMENT_TYPE_WANDER_LEFT_AND_RIGHT":
		return constants.MovementTypeWanderLeftAndRight
	case "MOVEMENT_TYPE_WANDER_RIGHT_AND_LEFT":
		return constants.MovementTypeWanderRightAndLeft
	case "MOVEMENT_TYPE_FACE_UP":
		return constants.MovementTypeFaceUp
	case "MOVEMENT_TYPE_FACE_DOWN":
		return constants.MovementTypeFaceDown
	case "MOVEMENT_TYPE_FACE_LEFT":
		return constants.MovementTypeFaceLeft
	case "MOVEMENT_TYPE_FACE_RIGHT":
		return constants.MovementTypeFaceRight
	case "MOVEMENT_TYPE_PLAYER":
		return constants.MovementTypePlayer
	case "MOVEMENT_TYPE_BERRY_TREE_GROWTH":
		return constants.MovementTypeBerryTreeGrowth
	case "MOVEMENT_TYPE_FACE_DOWN_AND_UP":
		return constants.MovementTypeFaceDownAndUp
	case "MOVEMENT_TYPE_FACE_LEFT_AND_RIGHT":
		return constants.MovementTypeFaceLeftAndRight
	case "MOVEMENT_TYPE_FACE_UP_AND_LEFT":
		return constants.MovementTypeFaceUpAndLeft
	case "MOVEMENT_TYPE_FACE_UP_AND_RIGHT":
		return constants.MovementTypeFaceUpAndRight
	case "MOVEMENT_TYPE_FACE_DOWN_AND_LEFT":
		return constants.MovementTypeFaceDownAndLeft
	case "MOVEMENT_TYPE_FACE_DOWN_AND_RIGHT":
		return constants.MovementTypeFaceDownAndRight
	case "MOVEMENT_TYPE_TREE_DISGUISE":
		return constants.MovementTypeTreeDisguise
	case "MOVEMENT_TYPE_MOUNTAIN_DISGUISE":
		return constants.MovementTypeMountainDisguise
	case "MOVEMENT_TYPE_BURIED":
		return constants.MovementTypeBuried
	case "MOVEMENT_TYPE_INVISIBLE":
		return constants.MovementTypeInvisible
	case "MOVEMENT_TYPE_FOLLOW_PLAYER":
		return constants.MovementTypeFollowPlayer
	case "MOVEMENT_TYPE_COPY_PLAYER":
		return constants.MovementTypeCopyPlayer
	case "MOVEMENT_TYPE_COPY_PLAYER_OPPOSITE":
		return constants.MovementTypeCopyPlayerOpposite
	case "MOVEMENT_TYPE_COPY_PLAYER_COUNTERCLOCKWISE":
		return constants.MovementTypeCopyPlayerCounterclockwise
	case "MOVEMENT_TYPE_COPY_PLAYER_CLOCKWISE":
		return constants.MovementTypeCopyPlayerClockwise
	default:
		return constants.MovementTypeNone
	}
}

// ParseTrainerType convierte TRAINER_TYPE_* de JSON de mapa a constants.TrainerType.
func ParseTrainerType(name string) constants.TrainerType {
	switch strings.TrimSpace(name) {
	case "TRAINER_TYPE_NORMAL":
		return constants.TrainerTypeNormal
	case "TRAINER_TYPE_SEE_ALL_DIRECTIONS":
		return constants.TrainerTypeSeeAllDirections
	case "TRAINER_TYPE_BURIED":
		return constants.TrainerTypeBuried
	default:
		return constants.TrainerTypeNone
	}
}

// ParseObjEventGfx resuelve los IDs gráficos de lógica especial de servidor desde cadenas JSON.
func ParseObjEventGfx(name string) constants.ObjEventGfx {
	switch strings.TrimSpace(name) {
	case "OBJ_EVENT_GFX_PUSHABLE_BOULDER":
		return constants.ObjEventGfxPushableBoulder
	case "OBJ_EVENT_GFX_PUSHABLE_BOULDER_FRLG":
		return constants.ObjEventGfxPushableBoulderFRLG
	case "OBJ_EVENT_GFX_BREAKABLE_ROCK":
		return constants.ObjEventGfxBreakableRock
	case "OBJ_EVENT_GFX_CUTTABLE_TREE":
		return constants.ObjEventGfxCuttableTree
	case "OBJ_EVENT_GFX_ITEM_BALL":
		return constants.ObjEventGfxItemBall
	case "OBJ_EVENT_GFX_BERRY_TREE":
		return constants.ObjEventGfxBerryTree
	case "OBJ_EVENT_GFX_MEW":
		return constants.ObjEventGfxMew
	case "OBJ_EVENT_GFX_BRENDAN_NORMAL":
		return constants.ObjEventGfxBrendanNormal
	case "OBJ_EVENT_GFX_MAY_NORMAL":
		return constants.ObjEventGfxMayNormal
	default:
		return constants.ObjEventGfxBrendanNormal
	}
}

// ParseUint8OrZero parsea un entero decimal o hexadecimal (0 si es simbólico/vacío).
func ParseUint8OrZero(s string) uint8 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	v, err := strconv.ParseUint(s, 0, 8)
	if err != nil {
		return 0
	}
	return uint8(v)
}
