// PBH Ref: src/faraway_island.c, include/faraway_island.h
package movement

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
)

var farawayIslandRockCoords = [4][2]int16{
	{14 + mapgrid.MapOffset, 9 + mapgrid.MapOffset},
	{18 + mapgrid.MapOffset, 9 + mapgrid.MapOffset},
	{9 + mapgrid.MapOffset, 10 + mapgrid.MapOffset},
	{13 + mapgrid.MapOffset, 13 + mapgrid.MapOffset},
}

func (wm *WorldMovement) getMewObjectEventID() uint8 {
	id, notFound := wm.TryGetObjectEventIDByLocalIDAndMap(
		constants.LocalIDFarawayIslandMew,
		uint8(wm.Location.MapNum),
		uint8(wm.Location.MapGroup),
	)
	if notFound {
		return ObjectEventsCount
	}
	return id
}

func (wm *WorldMovement) isFarawayIslandInterior() bool {
	return wm.Location.MapID() == constants.MapFarawayIslandInterior
}

func (wm *WorldMovement) farawayStepCounter() uint16 {
	if wm.World == nil {
		return 0
	}
	return wm.World.VarGet(constants.VarFarawayIslandStepCounter)
}

// CanMewMoveToCoords comprueba que el destino sea hierba alta/larga y no esté ocupado por el jugador
// (PBH: CanMewMoveToCoords).
func (wm *WorldMovement) CanMewMoveToCoords(x, y int16) bool {
	player := wm.PlayerObjectEvent()
	if player != nil && player.CurrentCoords.X == x && player.CurrentCoords.Y == y {
		return false
	}
	return mapgrid.MetatileBehaviorIsPokeGrass(wm.mapBehaviorAt(x, y))
}

// GetMewMoveDirection calcula la dirección exacta de huida de Mew en el escondite de Isla Suprema
// (PBH: GetMewMoveDirection).
func (wm *WorldMovement) GetMewMoveDirection() constants.Direction {
	player := wm.PlayerObjectEvent()
	mewID := wm.getMewObjectEventID()
	if player == nil || int(mewID) >= ObjectEventsCount {
		return constants.DirNone
	}
	mew := &wm.ObjectEvents[mewID]

	deltaX := player.PreviousCoords.X - mew.CurrentCoords.X
	deltaY := player.PreviousCoords.Y - mew.CurrentCoords.Y
	var candidates [4]constants.Direction

	// El jugador solo giró sin moverse: Mew no se mueve.
	if player.PreviousCoords.X == player.CurrentCoords.X && player.PreviousCoords.Y == player.CurrentCoords.Y {
		return constants.DirNone
	}

	stepCounter := wm.farawayStepCounter()

	// Mew solo es visible cada 8 pasos.
	if stepCounter%8 == 0 {
		mew.Invisible = false
	} else {
		mew.Invisible = true
	}

	// Mew permanece quieto 1 paso cada 9 pasos (el paso posterior a mostrarse).
	if stepCounter%9 == 0 {
		return constants.DirNone
	}

	// Bucle para evitar quedar atrapado entre el jugador y cualquiera de las 4 rocas.
	for i := range farawayIslandRockCoords {
		rockX := farawayIslandRockCoords[i][0]
		rockY := farawayIslandRockCoords[i][1]

		if player.PreviousCoords.X == rockX {
			mewSafe := false
			if player.PreviousCoords.Y < rockY {
				if mew.CurrentCoords.Y <= rockY {
					mewSafe = true
				}
			} else {
				if mew.CurrentCoords.Y >= rockY {
					mewSafe = true
				}
			}
			if !mewSafe {
				if deltaX > 0 {
					if mew.CurrentCoords.X+1 == player.PreviousCoords.X &&
						wm.CanMewMoveToCoords(mew.CurrentCoords.X+1, mew.CurrentCoords.Y) {
						return constants.DirEast
					}
				} else if deltaX < 0 {
					if mew.CurrentCoords.X-1 == player.PreviousCoords.X &&
						wm.CanMewMoveToCoords(mew.CurrentCoords.X-1, mew.CurrentCoords.Y) {
						return constants.DirWest
					}
				}
				if mew.CurrentCoords.X == player.PreviousCoords.X {
					if deltaY > 0 {
						if wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y-1) {
							return constants.DirNorth
						}
					} else {
						if wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y+1) {
							return constants.DirSouth
						}
					}
				}
			}
		}

		if player.PreviousCoords.Y == rockY {
			mewSafe := false
			if player.PreviousCoords.X < rockX {
				if mew.CurrentCoords.X <= rockX {
					mewSafe = true
				}
			} else {
				if mew.CurrentCoords.X >= rockX {
					mewSafe = true
				}
			}
			if !mewSafe {
				if deltaY > 0 {
					if mew.CurrentCoords.Y+1 == player.PreviousCoords.Y &&
						wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y+1) {
						return constants.DirSouth
					}
				} else if deltaY < 0 {
					if mew.CurrentCoords.Y-1 == player.PreviousCoords.Y &&
						wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y-1) {
						return constants.DirNorth
					}
				}
				if mew.CurrentCoords.Y == player.PreviousCoords.Y {
					if deltaX > 0 {
						if wm.CanMewMoveToCoords(mew.CurrentCoords.X-1, mew.CurrentCoords.Y) {
							return constants.DirWest
						}
					} else {
						if wm.CanMewMoveToCoords(mew.CurrentCoords.X+1, mew.CurrentCoords.Y) {
							return constants.DirEast
						}
					}
				}
			}
		}
	}

	shouldNorth := func(idx int) bool {
		if deltaY > 0 && wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y-1) {
			candidates[idx] = constants.DirNorth
			return true
		}
		return false
	}
	shouldEast := func(idx int) bool {
		if deltaX < 0 && wm.CanMewMoveToCoords(mew.CurrentCoords.X+1, mew.CurrentCoords.Y) {
			candidates[idx] = constants.DirEast
			return true
		}
		return false
	}
	shouldSouth := func(idx int) bool {
		if deltaY < 0 && wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y+1) {
			candidates[idx] = constants.DirSouth
			return true
		}
		return false
	}
	shouldWest := func(idx int) bool {
		if deltaX > 0 && wm.CanMewMoveToCoords(mew.CurrentCoords.X-1, mew.CurrentCoords.Y) {
			candidates[idx] = constants.DirWest
			return true
		}
		return false
	}
	pickCandidate := func(n uint16) constants.Direction {
		return candidates[stepCounter%n]
	}

	if shouldNorth(0) {
		if shouldEast(1) || shouldWest(1) {
			return pickCandidate(2)
		}
		return constants.DirNorth
	}
	if shouldSouth(0) {
		if shouldEast(1) || shouldWest(1) {
			return pickCandidate(2)
		}
		return constants.DirSouth
	}
	if shouldEast(0) {
		if shouldNorth(1) || shouldSouth(1) {
			return pickCandidate(2)
		}
		return constants.DirEast
	}
	if shouldWest(0) {
		if shouldNorth(1) || shouldSouth(1) {
			return pickCandidate(2)
		}
		return constants.DirWest
	}

	// Evitar alinearse con el jugador en Y.
	if deltaY == 0 {
		if player.CurrentCoords.Y > mew.CurrentCoords.Y &&
			wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y-1) {
			return constants.DirNorth
		}
		if player.CurrentCoords.Y < mew.CurrentCoords.Y &&
			wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y+1) {
			return constants.DirSouth
		}
		if wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y-1) {
			return constants.DirNorth
		}
		if wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y+1) {
			return constants.DirSouth
		}
	}

	// Evitar alinearse con el jugador en X.
	if deltaX == 0 {
		if player.CurrentCoords.X > mew.CurrentCoords.X &&
			wm.CanMewMoveToCoords(mew.CurrentCoords.X-1, mew.CurrentCoords.Y) {
			return constants.DirWest
		}
		if player.CurrentCoords.X < mew.CurrentCoords.X &&
			wm.CanMewMoveToCoords(mew.CurrentCoords.X+1, mew.CurrentCoords.Y) {
			return constants.DirEast
		}
		if wm.CanMewMoveToCoords(mew.CurrentCoords.X+1, mew.CurrentCoords.Y) {
			return constants.DirEast
		}
		if wm.CanMewMoveToCoords(mew.CurrentCoords.X-1, mew.CurrentCoords.Y) {
			return constants.DirWest
		}
	}

	return wm.getValidMewMoveDirection(mew, constants.DirNone, stepCounter)
}

func (wm *WorldMovement) getValidMewMoveDirection(mew *ObjectEvent, ignoredDir constants.Direction, stepCounter uint16) constants.Direction {
	var candidates [4]constants.Direction
	count := uint16(0)

	if wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y-1) && ignoredDir != constants.DirNorth {
		candidates[count] = constants.DirNorth
		count++
	}
	if wm.CanMewMoveToCoords(mew.CurrentCoords.X+1, mew.CurrentCoords.Y) && ignoredDir != constants.DirEast {
		candidates[count] = constants.DirEast
		count++
	}
	if wm.CanMewMoveToCoords(mew.CurrentCoords.X, mew.CurrentCoords.Y+1) && ignoredDir != constants.DirSouth {
		candidates[count] = constants.DirSouth
		count++
	}
	if wm.CanMewMoveToCoords(mew.CurrentCoords.X-1, mew.CurrentCoords.Y) && ignoredDir != constants.DirWest {
		candidates[count] = constants.DirWest
		count++
	}

	if count > 1 {
		return candidates[stepCounter%count]
	}
	return candidates[0]
}

// UpdateFarawayIslandStepCounter incrementa VAR_FARAWAY_ISLAND_STEP_COUNTER en Isla Suprema Interior
// reiniciando a 0 al alcanzar 9999 (PBH: UpdateFarawayIslandStepCounter).
func (wm *WorldMovement) UpdateFarawayIslandStepCounter() {
	if wm.World == nil || !wm.isFarawayIslandInterior() {
		return
	}
	steps := wm.World.VarGet(constants.VarFarawayIslandStepCounter) + 1
	if steps >= 9999 {
		wm.World.VarSet(constants.VarFarawayIslandStepCounter, 0)
	} else {
		wm.World.VarSet(constants.VarFarawayIslandStepCounter, steps)
	}
}

// ObjectEventIsFarawayIslandMew devuelve true si obj es Mew dentro de Isla Suprema Interior (PBH: ObjectEventIsFarawayIslandMew).
func (wm *WorldMovement) ObjectEventIsFarawayIslandMew(obj *ObjectEvent) bool {
	if obj == nil || !wm.isFarawayIslandInterior() {
		return false
	}
	return obj.GraphicsID == constants.ObjEventGfxMew
}

// IsMewPlayingHideAndSeek devuelve true si el minijuego de escondite con Mew está activo (PBH: IsMewPlayingHideAndSeek).
func (wm *WorldMovement) IsMewPlayingHideAndSeek() bool {
	if wm.World == nil || !wm.isFarawayIslandInterior() {
		return false
	}
	return !wm.World.FlagGet(constants.FlagCaughtMew) && !wm.World.FlagGet(constants.FlagHideMew)
}

// ShouldMewShakeGrass indica si la hierba debe agitarse en el paso actual de Mew (PBH: ShouldMewShakeGrass).
func (wm *WorldMovement) ShouldMewShakeGrass() bool {
	step := wm.farawayStepCounter()
	return step != 0xFFFF && step%4 == 0
}

// SetMewAboveGrass revela a Mew sobre la hierba al ser encontrado o tras huir del combate (PBH: SetMewAboveGrass).
func (wm *WorldMovement) SetMewAboveGrass() {
	mewID := wm.getMewObjectEventID()
	if int(mewID) >= ObjectEventsCount {
		return
	}
	mew := &wm.ObjectEvents[mewID]
	mew.Invisible = false
	mew.FixedPriority = true
	if wm.World != nil && wm.World.SpecialVar0x8004 != 1 {
		wm.World.VarSet(constants.VarFarawayIslandStepCounter, 0xFFFF)
	}
}
