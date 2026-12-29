// PBH Ref: src/rotating_gate.c, include/rotating_gate.h, src/rotating_tile_puzzle.c, include/rotating_tile_puzzle.h, src/braille_puzzles.c, include/braille_puzzles.h
package movement

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
)

// =========================================================================
// 1. Puertas Giratorias (Gimnasio Arborada y Casa Treta Puzzle 6)
// PBH Ref: src/rotating_gate.c
// =========================================================================

const (
	rotatingGatePuzzleMax = 12
	gateArmMaxLength      = 2

	gateShapeL1 uint8 = 0
	gateShapeL2 uint8 = 1
	gateShapeL3 uint8 = 2
	gateShapeL4 uint8 = 3
	gateShapeT1 uint8 = 4
	gateShapeT2 uint8 = 5
	gateShapeT3 uint8 = 6
	gateShapeT4 uint8 = 7

	gateOrientation0   uint8 = 0
	gateOrientation90  uint8 = 1
	gateOrientation180 uint8 = 2
	gateOrientation270 uint8 = 3
	gateOrientationMax uint8 = 4

	gateArmNorth uint8 = 0
	gateArmEast  uint8 = 1
	gateArmSouth uint8 = 2
	gateArmWest  uint8 = 3

	gateRotateNone          uint8 = 0
	gateRotateAntiClockwise uint8 = 1
	gateRotateClockwise     uint8 = 2

	gateRotNone uint8 = 255
)

const (
	rotatingGatePuzzleNone uint8 = iota
	rotatingGatePuzzleFortreeGym
	rotatingGatePuzzleTrickHouse6
)

func gateRot(rotDir, arm, longArm uint8) uint8 {
	return ((rotDir & 15) << 4) | ((arm & 7) << 1) | (longArm & 1)
}

func gateRotCW(arm, longArm uint8) uint8  { return gateRot(gateRotateClockwise, arm, longArm) }
func gateRotACW(arm, longArm uint8) uint8 { return gateRot(gateRotateAntiClockwise, arm, longArm) }

type rotatingGateConfig struct {
	x           int16
	y           int16
	shape       uint8
	orientation uint8
}

var fortreeGymGates = [...]rotatingGateConfig{
	{6, 7, gateShapeT2, gateOrientation90},
	{9, 15, gateShapeT2, gateOrientation180},
	{3, 19, gateShapeT2, gateOrientation90},
	{2, 6, gateShapeT1, gateOrientation90},
	{9, 12, gateShapeT1, gateOrientation0},
	{6, 23, gateShapeT1, gateOrientation0},
	{12, 22, gateShapeT1, gateOrientation0},
	{6, 3, gateShapeL4, gateOrientation180},
}

var trickHousePuzzle6Gates = [...]rotatingGateConfig{
	{14, 5, gateShapeT1, gateOrientation90},
	{10, 6, gateShapeL2, gateOrientation180},
	{6, 6, gateShapeL4, gateOrientation90},
	{14, 8, gateShapeT1, gateOrientation90},
	{3, 10, gateShapeL3, gateOrientation270},
	{9, 14, gateShapeL1, gateOrientation90},
	{3, 15, gateShapeT3, gateOrientation0},
	{2, 17, gateShapeL2, gateOrientation180},
	{12, 18, gateShapeT3, gateOrientation270},
	{5, 18, gateShapeL4, gateOrientation90},
	{10, 19, gateShapeL3, gateOrientation180},
}

var rotatingGateRotationInfoNorth = [16]uint8{
	gateRotNone, gateRotNone, gateRotNone, gateRotNone,
	gateRotCW(gateArmWest, 1), gateRotCW(gateArmWest, 0), gateRotACW(gateArmEast, 0), gateRotACW(gateArmEast, 1),
	gateRotNone, gateRotNone, gateRotNone, gateRotNone,
	gateRotNone, gateRotNone, gateRotNone, gateRotNone,
}

var rotatingGateRotationInfoSouth = [16]uint8{
	gateRotNone, gateRotNone, gateRotNone, gateRotNone,
	gateRotNone, gateRotNone, gateRotNone, gateRotNone,
	gateRotACW(gateArmWest, 1), gateRotACW(gateArmWest, 0), gateRotCW(gateArmEast, 0), gateRotCW(gateArmEast, 1),
	gateRotNone, gateRotNone, gateRotNone, gateRotNone,
}

var rotatingGateRotationInfoWest = [16]uint8{
	gateRotNone, gateRotACW(gateArmNorth, 1), gateRotNone, gateRotNone,
	gateRotNone, gateRotACW(gateArmNorth, 0), gateRotNone, gateRotNone,
	gateRotNone, gateRotCW(gateArmSouth, 0), gateRotNone, gateRotNone,
	gateRotNone, gateRotCW(gateArmSouth, 1), gateRotNone, gateRotNone,
}

var rotatingGateRotationInfoEast = [16]uint8{
	gateRotNone, gateRotNone, gateRotCW(gateArmNorth, 1), gateRotNone,
	gateRotNone, gateRotNone, gateRotCW(gateArmNorth, 0), gateRotNone,
	gateRotNone, gateRotNone, gateRotACW(gateArmSouth, 0), gateRotNone,
	gateRotNone, gateRotNone, gateRotACW(gateArmSouth, 1), gateRotNone,
}

type coords8 struct {
	x int8
	y int8
}

var rotatingGateArmPositionsCW = [8]coords8{
	{0, -1}, {1, -2}, {0, 0}, {1, 0}, {-1, 0}, {-1, 1}, {-1, -1}, {-2, -1},
}

var rotatingGateArmPositionsACW = [8]coords8{
	{-1, -1}, {-1, -2}, {0, -1}, {1, -1}, {0, 0}, {0, 1}, {-1, 0}, {-2, 0},
}

var rotatingGateArmLayout = [12][8]uint8{
	// L-shape gates
	{1, 0, 1, 0, 0, 0, 0, 0},
	{1, 1, 1, 0, 0, 0, 0, 0},
	{1, 0, 1, 1, 0, 0, 0, 0},
	{1, 1, 1, 1, 0, 0, 0, 0},
	// T-shape gates
	{1, 0, 1, 0, 1, 0, 0, 0},
	{1, 1, 1, 0, 1, 0, 0, 0},
	{1, 0, 1, 1, 1, 0, 0, 0},
	{1, 0, 1, 0, 1, 1, 0, 0},
	// Unused T-shape gates
	{1, 1, 1, 1, 1, 0, 0, 0},
	{1, 1, 1, 0, 1, 1, 0, 0},
	{1, 0, 1, 1, 1, 1, 0, 0},
	{1, 1, 1, 1, 1, 1, 0, 0},
}

// RotatingGateState guarda la configuración activa de puertas giratorias del mapa actual.
type RotatingGateState struct {
	PuzzleType   uint8
	Count        int
	Orientations [rotatingGatePuzzleMax]uint8
}

func (wm *WorldMovement) currentRotatingGatePuzzleType() uint8 {
	switch wm.Location.MapID() {
	case constants.MapFortreeCityGym:
		return rotatingGatePuzzleFortreeGym
	case constants.MapRoute110TrickHousePuzzle6:
		return rotatingGatePuzzleTrickHouse6
	default:
		return rotatingGatePuzzleNone
	}
}

func rotatingGateConfigsFor(puzzleType uint8) []rotatingGateConfig {
	switch puzzleType {
	case rotatingGatePuzzleFortreeGym:
		return fortreeGymGates[:]
	case rotatingGatePuzzleTrickHouse6:
		return trickHousePuzzle6Gates[:]
	default:
		return nil
	}
}

// RotatingGateGetOrientation devuelve la orientación actual (0..3) de gateID, sincronizada con VarTemp0..5.
func (wm *WorldMovement) RotatingGateGetOrientation(gateID int) uint8 {
	if gateID < 0 || gateID >= rotatingGatePuzzleMax {
		return 0
	}
	if wm.World != nil {
		varID := constants.VarTemp0 + constants.VarID(gateID/2)
		val := wm.World.VarGet(varID)
		if gateID%2 == 0 {
			return uint8(val & 0xFF)
		}
		return uint8((val >> 8) & 0xFF)
	}
	return wm.RotatingGate.Orientations[gateID]
}

// RotatingGateSetOrientation actualiza la orientación de gateID en memoria y en VarTemp0..5.
func (wm *WorldMovement) RotatingGateSetOrientation(gateID int, orientation uint8) {
	if gateID < 0 || gateID >= rotatingGatePuzzleMax {
		return
	}
	wm.RotatingGate.Orientations[gateID] = orientation
	if wm.World != nil {
		varID := constants.VarTemp0 + constants.VarID(gateID/2)
		val := wm.World.VarGet(varID)
		if gateID%2 == 0 {
			val = (val & 0xFF00) | uint16(orientation)
		} else {
			val = (val & 0x00FF) | (uint16(orientation) << 8)
		}
		wm.World.VarSet(varID, val)
	}
}

// RotatingGateInitPuzzle carga las puertas del mapa actual y reinicia sus orientaciones (PBH: RotatingGate_InitPuzzle).
func (wm *WorldMovement) RotatingGateInitPuzzle() {
	puzzleType := wm.currentRotatingGatePuzzleType()
	wm.RotatingGate.PuzzleType = puzzleType
	cfgs := rotatingGateConfigsFor(puzzleType)
	wm.RotatingGate.Count = len(cfgs)
	for i, cfg := range cfgs {
		wm.RotatingGateSetOrientation(i, cfg.orientation)
	}
}

func (wm *WorldMovement) rotatingGateRotateInDirection(gateID int, rotDir uint8) {
	orientation := wm.RotatingGateGetOrientation(gateID)
	if rotDir == gateRotateAntiClockwise {
		if orientation != 0 {
			orientation--
		} else {
			orientation = gateOrientation270
		}
	} else {
		orientation = (orientation + 1) % gateOrientationMax
	}
	wm.RotatingGateSetOrientation(gateID, orientation)
}

func (wm *WorldMovement) rotatingGateCanRotate(gateID int, cfg rotatingGateConfig, rotDir uint8) bool {
	var armPos [8]coords8
	switch rotDir {
	case gateRotateAntiClockwise:
		armPos = rotatingGateArmPositionsACW
	case gateRotateClockwise:
		armPos = rotatingGateArmPositionsCW
	default:
		return false
	}

	orientation := int(wm.RotatingGateGetOrientation(gateID))
	gx := int(cfg.x + mapgrid.MapOffset)
	gy := int(cfg.y + mapgrid.MapOffset)

	for arm := int(gateArmNorth); arm <= int(gateArmWest); arm++ {
		for seg := 0; seg < gateArmMaxLength; seg++ {
			if rotatingGateArmLayout[cfg.shape][2*arm+seg] == 0 {
				continue
			}
			armIndex := 2*((orientation+arm)%4) + seg
			tx := gx + int(armPos[armIndex].x)
			ty := gy + int(armPos[armIndex].y)
			if wm.MapView != nil && wm.MapView.GetCollisionAt(tx, ty) != 0 {
				return false
			}
		}
	}
	return true
}

func (wm *WorldMovement) rotatingGateHasArm(gateID int, cfg rotatingGateConfig, armInfo uint8) bool {
	arm := int(armInfo / 2)
	isLongArm := int(armInfo % 2)
	armOrientation := (arm - int(wm.RotatingGateGetOrientation(gateID)) + 4) % 4
	return rotatingGateArmLayout[cfg.shape][armOrientation*2+isLongArm] != 0
}

func rotatingGateGetRotationInfo(dir constants.Direction, x, y int16) uint8 {
	idx := int(y*4 + x)
	if idx < 0 || idx >= 16 {
		return gateRotNone
	}
	switch dir {
	case constants.DirNorth:
		return rotatingGateRotationInfoNorth[idx]
	case constants.DirSouth:
		return rotatingGateRotationInfoSouth[idx]
	case constants.DirWest:
		return rotatingGateRotationInfoWest[idx]
	case constants.DirEast:
		return rotatingGateRotationInfoEast[idx]
	default:
		return gateRotNone
	}
}

// CheckForRotatingGatePuzzleCollision comprueba si empujar hacia (x, y) en dirección dir colisiona con una puerta
// giratoria; si puede rotar la gira y devuelve false (paso libre), si choca con un obstáculo devuelve true
// (PBH: CheckForRotatingGatePuzzleCollision).
func (wm *WorldMovement) CheckForRotatingGatePuzzleCollision(dir constants.Direction, x, y int16) bool {
	puzzleType := wm.currentRotatingGatePuzzleType()
	cfgs := rotatingGateConfigsFor(puzzleType)
	if len(cfgs) == 0 {
		return false
	}
	if wm.RotatingGate.PuzzleType != puzzleType {
		wm.RotatingGateInitPuzzle()
	}

	for i, cfg := range cfgs {
		gateX := cfg.x + mapgrid.MapOffset
		gateY := cfg.y + mapgrid.MapOffset
		if gateX-2 <= x && x <= gateX+1 && gateY-2 <= y && y <= gateY+1 {
			rotInfo := rotatingGateGetRotationInfo(dir, x-gateX+2, y-gateY+2)
			if rotInfo != gateRotNone {
				rotDir := (rotInfo & 0xF0) >> 4
				armInfo := rotInfo & 0x0F
				if wm.rotatingGateHasArm(i, cfg, armInfo) {
					if wm.rotatingGateCanRotate(i, cfg, rotDir) {
						wm.rotatingGateRotateInDirection(i, rotDir)
						wm.emitEvent(MovementEvent{
							Kind:      MovementEventRotatingGateTurned,
							Direction: dir,
							X:         gateX,
							Y:         gateY,
							Detail:    uint16(i),
						})
						return false
					}
					return true
				}
			}
		}
	}
	return false
}

// CheckForRotatingGatePuzzleCollisionWithoutAnimation comprueba colisión de puerta giratoria sin rotarla
// (PBH: CheckForRotatingGatePuzzleCollisionWithoutAnimation).
func (wm *WorldMovement) CheckForRotatingGatePuzzleCollisionWithoutAnimation(dir constants.Direction, x, y int16) bool {
	puzzleType := wm.currentRotatingGatePuzzleType()
	cfgs := rotatingGateConfigsFor(puzzleType)
	if len(cfgs) == 0 {
		return false
	}
	if wm.RotatingGate.PuzzleType != puzzleType {
		wm.RotatingGateInitPuzzle()
	}

	for i, cfg := range cfgs {
		gateX := cfg.x + mapgrid.MapOffset
		gateY := cfg.y + mapgrid.MapOffset
		if gateX-2 <= x && x <= gateX+1 && gateY-2 <= y && y <= gateY+1 {
			rotInfo := rotatingGateGetRotationInfo(dir, x-gateX+2, y-gateY+2)
			if rotInfo != gateRotNone {
				rotDir := (rotInfo & 0xF0) >> 4
				armInfo := rotInfo & 0x0F
				if wm.rotatingGateHasArm(i, cfg, armInfo) && !wm.rotatingGateCanRotate(i, cfg, rotDir) {
					return true
				}
			}
		}
	}
	return false
}

// =========================================================================
// 2. Puzzle de Baldosas Rotatorias (Gimnasio Algaria y Casa Treta)
// PBH Ref: src/rotating_tile_puzzle.c
// =========================================================================

const (
	rotatingTileRotateCCW  = 0
	rotatingTileRotateCW   = 1
	rotatingTileRotateNone = 2
	metatileRowWidth       = 8
)

var (
	shiftRightScript = []constants.MovementAction{constants.MovementActionLockAnim, constants.MovementActionWalkNormalRight, constants.MovementActionUnlockAnim, constants.MovementActionStepEnd}
	shiftDownScript  = []constants.MovementAction{constants.MovementActionLockAnim, constants.MovementActionWalkNormalDown, constants.MovementActionUnlockAnim, constants.MovementActionStepEnd}
	shiftLeftScript  = []constants.MovementAction{constants.MovementActionLockAnim, constants.MovementActionWalkNormalLeft, constants.MovementActionUnlockAnim, constants.MovementActionStepEnd}
	shiftUpScript    = []constants.MovementAction{constants.MovementActionLockAnim, constants.MovementActionWalkNormalUp, constants.MovementActionUnlockAnim, constants.MovementActionStepEnd}

	faceRightScript = []constants.MovementAction{constants.MovementActionFaceRight, constants.MovementActionStepEnd}
	faceDownScript  = []constants.MovementAction{constants.MovementActionFaceDown, constants.MovementActionStepEnd}
	faceLeftScript  = []constants.MovementAction{constants.MovementActionFaceLeft, constants.MovementActionStepEnd}
	faceUpScript    = []constants.MovementAction{constants.MovementActionFaceUp, constants.MovementActionStepEnd}
)

// RotatingTileObject rastrea un NPC desplazado sobre una baldosa rotatoria.
type RotatingTileObject struct {
	PrevPuzzleTileNum uint8
	EventTemplateID   uint8
}

// RotatingTilePuzzleState almacena el estado activo del puzzle de Gimnasio Algaria / Casa Treta
// (PBH: struct RotatingTilePuzzle).
type RotatingTilePuzzleState struct {
	Active       bool
	IsTrickHouse bool
	Objects      [ObjectEventsCount]RotatingTileObject
	NumObjects   int
}

// InitRotatingTilePuzzle inicializa el estado del puzzle de baldosas rotatorias (PBH: InitRotatingTilePuzzle).
func (wm *WorldMovement) InitRotatingTilePuzzle(isTrickHouse bool) {
	wm.RotatingTile = RotatingTilePuzzleState{
		Active:       true,
		IsTrickHouse: isTrickHouse,
	}
}

// FreeRotatingTilePuzzle libera el estado del puzzle y descongela los scripts de movimiento (PBH: FreeRotatingTilePuzzle).
func (wm *WorldMovement) FreeRotatingTilePuzzle() {
	wm.RotatingTile = RotatingTilePuzzleState{}
	playerID := wm.GetObjectEventIDByLocalIDAndMap(constants.LocalIDPlayer, 0, 0)
	if int(playerID) < ObjectEventsCount {
		wm.ObjectEventClearHeldMovementIfFinished(&wm.ObjectEvents[playerID])
	}
	wm.ScriptMovementUnfreezeObjectEvents()
}

func (wm *WorldMovement) rotatingTileStartID() uint16 {
	if wm.RotatingTile.IsTrickHouse {
		return uint16(constants.MetatileTrickHousePuzzleArrowYellowOnWhiteRight)
	}
	return uint16(constants.MetatileMossdeepGymYellowArrowRight)
}

// MoveRotatingTileObjects desplaza en 1 casilla los NPCs situados sobre las flechas del color puzzleNumber
// (PBH: MoveRotatingTileObjects).
func (wm *WorldMovement) MoveRotatingTileObjects(puzzleNumber uint8) constants.LocalID {
	if !wm.RotatingTile.Active || wm.MapView == nil {
		return constants.LocalIDNone
	}
	lastLocalID := constants.LocalIDNone
	puzzleTileStart := wm.rotatingTileStartID()

	for i := 0; i < wm.TemplateCount; i++ {
		if !wm.Templates[i].Active {
			continue
		}
		x := wm.Templates[i].X + mapgrid.MapOffset
		y := wm.Templates[i].Y + mapgrid.MapOffset
		metatile := wm.MapView.GetMetatileIDAt(int(x), int(y))

		if metatile < puzzleTileStart {
			continue
		}
		row := uint8((metatile - puzzleTileStart) / metatileRowWidth)
		if row >= 5 || row != puzzleNumber {
			continue
		}

		tileNum := uint8((metatile - puzzleTileStart) % metatileRowWidth)
		if tileNum >= 4 {
			continue
		}

		var dx, dy int16
		var script []constants.MovementAction
		switch tileNum {
		case 0:
			script = shiftRightScript
			dx = 1
		case 1:
			script = shiftDownScript
			dy = 1
		case 2:
			script = shiftLeftScript
			dx = -1
		case 3:
			script = shiftUpScript
			dy = -1
		default:
			continue
		}

		wm.Templates[i].X += dx
		wm.Templates[i].Y += dy

		objID := wm.GetObjectEventIDByLocalIDAndMap(wm.Templates[i].LocalID, uint8(wm.Location.MapNum), uint8(wm.Location.MapGroup))
		if int(objID) < ObjectEventsCount {
			if wm.RotatingTile.NumObjects < ObjectEventsCount {
				wm.RotatingTile.Objects[wm.RotatingTile.NumObjects] = RotatingTileObject{
					EventTemplateID:   uint8(i),
					PrevPuzzleTileNum: tileNum,
				}
				wm.RotatingTile.NumObjects++
			}
			lastLocalID = wm.Templates[i].LocalID
			wm.ScriptMovementStartObjectMovementScript(lastLocalID, uint8(wm.Location.MapNum), uint8(wm.Location.MapGroup), script)
		} else {
			wm.turnUnsavedRotatingTileObject(i, tileNum)
		}
	}
	return lastLocalID
}

// TurnRotatingTileObjects rota la orientación de los NPCs desplazados según la diferencia de flecha
// (PBH: TurnRotatingTileObjects).
func (wm *WorldMovement) TurnRotatingTileObjects() {
	if !wm.RotatingTile.Active || wm.MapView == nil {
		return
	}
	puzzleTileStart := wm.rotatingTileStartID()
	for i := 0; i < wm.RotatingTile.NumObjects; i++ {
		rec := wm.RotatingTile.Objects[i]
		tmplIdx := int(rec.EventTemplateID)
		if tmplIdx >= wm.TemplateCount {
			continue
		}
		x := wm.Templates[tmplIdx].X + mapgrid.MapOffset
		y := wm.Templates[tmplIdx].Y + mapgrid.MapOffset
		metatile := wm.MapView.GetMetatileIDAt(int(x), int(y))

		tileDiff := int8(uint8((metatile-puzzleTileStart)%metatileRowWidth)) - int8(rec.PrevPuzzleTileNum)
		rotation := rotatingTileRotateNone
		if tileDiff < 0 || tileDiff == 3 {
			if tileDiff == -3 {
				rotation = rotatingTileRotateCW
			} else {
				rotation = rotatingTileRotateCCW
			}
		} else if tileDiff > 0 {
			rotation = rotatingTileRotateCW
		}

		objID := wm.GetObjectEventIDByLocalIDAndMap(wm.Templates[tmplIdx].LocalID, uint8(wm.Location.MapNum), uint8(wm.Location.MapGroup))
		if int(objID) >= ObjectEventsCount {
			continue
		}
		dir := wm.ObjectEvents[objID].FacingDirection
		var script []constants.MovementAction

		if rotation == rotatingTileRotateCCW {
			switch dir {
			case constants.DirEast:
				script = faceUpScript
				wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceUp
			case constants.DirSouth:
				script = faceRightScript
				wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceRight
			case constants.DirWest:
				script = faceDownScript
				wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceDown
			case constants.DirNorth:
				script = faceLeftScript
				wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceLeft
			default:
				continue
			}
		} else if rotation == rotatingTileRotateCW {
			switch dir {
			case constants.DirEast:
				script = faceDownScript
				wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceDown
			case constants.DirSouth:
				script = faceLeftScript
				wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceLeft
			case constants.DirWest:
				script = faceUpScript
				wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceUp
			case constants.DirNorth:
				script = faceRightScript
				wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceRight
			default:
				continue
			}
		} else {
			continue
		}
		wm.ScriptMovementStartObjectMovementScript(wm.Templates[tmplIdx].LocalID, uint8(wm.Location.MapNum), uint8(wm.Location.MapGroup), script)
	}
}

func (wm *WorldMovement) turnUnsavedRotatingTileObject(tmplIdx int, prevTileNum uint8) {
	if wm.MapView == nil || tmplIdx >= wm.TemplateCount {
		return
	}
	puzzleTileStart := wm.rotatingTileStartID()
	x := wm.Templates[tmplIdx].X + mapgrid.MapOffset
	y := wm.Templates[tmplIdx].Y + mapgrid.MapOffset
	metatile := wm.MapView.GetMetatileIDAt(int(x), int(y))

	tileDiff := int8(uint8((metatile-puzzleTileStart)%metatileRowWidth)) - int8(prevTileNum)
	rotation := rotatingTileRotateNone
	if tileDiff < 0 || tileDiff == 3 {
		rotation = rotatingTileRotateCCW
	} else if tileDiff > 0 || tileDiff == -3 {
		rotation = rotatingTileRotateCW
	}

	mt := wm.Templates[tmplIdx].MovementType
	if rotation == rotatingTileRotateCCW {
		switch mt {
		case constants.MovementTypeFaceRight:
			wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceUp
		case constants.MovementTypeFaceDown:
			wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceRight
		case constants.MovementTypeFaceLeft:
			wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceDown
		case constants.MovementTypeFaceUp:
			wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceLeft
		}
	} else if rotation == rotatingTileRotateCW {
		switch mt {
		case constants.MovementTypeFaceRight:
			wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceDown
		case constants.MovementTypeFaceDown:
			wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceLeft
		case constants.MovementTypeFaceLeft:
			wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceUp
		case constants.MovementTypeFaceUp:
			wm.Templates[tmplIdx].MovementType = constants.MovementTypeFaceRight
		}
	}
}

// =========================================================================
// 3. Puzzles Braille (Cámara Sellada, Regirock, Registeel y Regice)
// PBH Ref: src/braille_puzzles.c
// =========================================================================

var regicePathCoords = [36][2]int16{
	{4, 21}, {5, 21}, {6, 21}, {7, 21}, {8, 21}, {9, 21}, {10, 21}, {11, 21}, {12, 21},
	{12, 22}, {12, 23}, {13, 23}, {13, 24}, {13, 25}, {13, 26}, {13, 27}, {12, 27}, {12, 28},
	{4, 29}, {5, 29}, {6, 29}, {7, 29}, {8, 29}, {9, 29}, {10, 29}, {11, 29}, {12, 29},
	{4, 28}, {4, 27}, {3, 27}, {3, 26}, {3, 25}, {3, 24}, {3, 23}, {4, 23}, {4, 22},
}

func (wm *WorldMovement) playerLocalPos() (int16, int16) {
	px, py := wm.PlayerGetDestCoords()
	return px - mapgrid.MapOffset, py - mapgrid.MapOffset
}

// ShouldDoBrailleDigEffect verifica la posición del jugador en Cámara Sellada (Sala Exterior)
// para abrir el muro con Excavar (PBH: ShouldDoBrailleDigEffect).
func (wm *WorldMovement) ShouldDoBrailleDigEffect() bool {
	if wm.World == nil || wm.World.FlagGet(constants.FlagSysBrailleDig) {
		return false
	}
	if wm.Location.MapID() != constants.MapSealedChamberOuterRoom {
		return false
	}
	x, y := wm.playerLocalPos()
	return y == 3 && (x == 9 || x == 10 || x == 11)
}

// DoBrailleDigEffect modifica los 6 metatiles de la entrada de Cámara Sellada y activa FLAG_SYS_BRAILLE_DIG
// (PBH: DoBrailleDigEffect).
func (wm *WorldMovement) DoBrailleDigEffect() {
	if wm.MapView != nil {
		wm.MapView.SetMetatileIDAt(9+mapgrid.MapOffset, 1+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceTopLeft))
		wm.MapView.SetMetatileIDAt(10+mapgrid.MapOffset, 1+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceTopMid))
		wm.MapView.SetMetatileIDAt(11+mapgrid.MapOffset, 1+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceTopRight))
		wm.MapView.SetMetatileIDAt(9+mapgrid.MapOffset, 2+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceBottomLeft)|mapgrid.MapGridImpassable)
		wm.MapView.SetMetatileIDAt(10+mapgrid.MapOffset, 2+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceBottomMid))
		wm.MapView.SetMetatileIDAt(11+mapgrid.MapOffset, 2+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceBottomRight)|mapgrid.MapGridImpassable)
	}
	if wm.World != nil {
		wm.World.FlagSet(constants.FlagSysBrailleDig)
	}
}

// CheckRelicanthWailord verifica la regla de Esmeralda: Wailord primero en el equipo y Relicanth último
// (PBH: CheckRelicanthWailord).
func CheckRelicanthWailord(party []entity.Pokemon) bool {
	count := 0
	for i := 0; i < len(party) && i < constants.PartySize; i++ {
		if party[i].Box.SpeciesOrEgg() != constants.SpeciesNone {
			count++
		}
	}
	if count == 0 {
		return false
	}
	if party[0].Box.SpeciesOrEgg() != constants.SpeciesWailord {
		return false
	}
	return party[count-1].Box.SpeciesOrEgg() == constants.SpeciesRelicanth
}

// ShouldDoBrailleRegirockEffect comprueba la posición para el puzzle de Ruinas Desierto (PBH: ShouldDoBrailleRegirockEffect).
func (wm *WorldMovement) ShouldDoBrailleRegirockEffect() bool {
	if wm.World == nil || wm.World.FlagGet(constants.FlagSysRegirockPuzzleCompleted) {
		return false
	}
	if wm.Location.MapID() != constants.MapDesertRuins {
		return false
	}
	x, y := wm.playerLocalPos()
	return y == 23 && (x == 5 || x == 6 || x == 7)
}

// DoBrailleRegirockEffect abre la entrada de Regirock y activa FLAG_SYS_REGIROCK_PUZZLE_COMPLETED (PBH: DoBrailleRegirockEffect).
func (wm *WorldMovement) DoBrailleRegirockEffect() {
	wm.openRegiTombEntrance()
	if wm.World != nil {
		wm.World.FlagSet(constants.FlagSysRegirockPuzzleCompleted)
	}
	wm.UnfreezeObjectEvents()
}

// ShouldDoBrailleRegisteelEffect comprueba la posición (8, 25) en Tumba Antigua (PBH: ShouldDoBrailleRegisteelEffect).
func (wm *WorldMovement) ShouldDoBrailleRegisteelEffect() bool {
	if wm.World == nil || wm.World.FlagGet(constants.FlagSysRegisteelPuzzleCompleted) {
		return false
	}
	if wm.Location.MapID() != constants.MapAncientTomb {
		return false
	}
	x, y := wm.playerLocalPos()
	return x == 8 && y == 25
}

// DoBrailleRegisteelEffect abre la entrada de Registeel y activa FLAG_SYS_REGISTEEL_PUZZLE_COMPLETED (PBH: DoBrailleRegisteelEffect).
func (wm *WorldMovement) DoBrailleRegisteelEffect() {
	wm.openRegiTombEntrance()
	if wm.World != nil {
		wm.World.FlagSet(constants.FlagSysRegisteelPuzzleCompleted)
	}
	wm.UnfreezeObjectEvents()
}

func (wm *WorldMovement) openRegiTombEntrance() {
	if wm.MapView == nil {
		return
	}
	wm.MapView.SetMetatileIDAt(7+mapgrid.MapOffset, 19+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceTopLeft))
	wm.MapView.SetMetatileIDAt(8+mapgrid.MapOffset, 19+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceTopMid))
	wm.MapView.SetMetatileIDAt(9+mapgrid.MapOffset, 19+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceTopRight))
	wm.MapView.SetMetatileIDAt(7+mapgrid.MapOffset, 20+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceBottomLeft)|mapgrid.MapGridImpassable)
	wm.MapView.SetMetatileIDAt(8+mapgrid.MapOffset, 20+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceBottomMid))
	wm.MapView.SetMetatileIDAt(9+mapgrid.MapOffset, 20+mapgrid.MapOffset, uint16(constants.MetatileCaveSealedChamberEntranceBottomRight)|mapgrid.MapGridImpassable)
}

// ShouldDoBrailleRegicePuzzle rastrea el recorrido perimetral de 36 casillas en Cueva Insular usando
// VAR_REGICE_STEPS_1/2/3 y devuelve true al completar la vuelta regresando a (8, 21) (PBH: ShouldDoBrailleRegicePuzzle).
func (wm *WorldMovement) ShouldDoBrailleRegicePuzzle() bool {
	if wm.World == nil || wm.Location.MapID() != constants.MapIslandCave {
		return false
	}
	if wm.World.FlagGet(constants.FlagSysBrailleRegiceCompleted) {
		return false
	}
	if !wm.World.FlagGet(constants.FlagTempRegicePuzzleStarted) {
		return false
	}
	if wm.World.FlagGet(constants.FlagTempRegicePuzzleFailed) {
		return false
	}

	x, y := wm.playerLocalPos()
	for i, coord := range regicePathCoords {
		if x == coord[0] && y == coord[1] {
			switch {
			case i < 16:
				v := wm.World.VarGet(constants.VarRegiceSteps1)
				v |= 1 << uint(i)
				wm.World.VarSet(constants.VarRegiceSteps1, v)
			case i < 32:
				v := wm.World.VarGet(constants.VarRegiceSteps2)
				v |= 1 << uint(i-16)
				wm.World.VarSet(constants.VarRegiceSteps2, v)
			default:
				v := wm.World.VarGet(constants.VarRegiceSteps3)
				v |= 1 << uint(i-32)
				wm.World.VarSet(constants.VarRegiceSteps3, v)
			}

			if wm.World.VarGet(constants.VarRegiceSteps1) != 0xFFFF ||
				wm.World.VarGet(constants.VarRegiceSteps2) != 0xFFFF ||
				wm.World.VarGet(constants.VarRegiceSteps3) != 0xF {
				return false
			}
			return x == 8 && y == 21
		}
	}

	wm.World.FlagSet(constants.FlagTempRegicePuzzleFailed)
	wm.World.FlagClear(constants.FlagTempRegicePuzzleStarted)
	return false
}
