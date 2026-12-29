// PBH Ref: src/decoration.c, include/decoration.h (lógica pura de permisos, dimensiones y colocación/retirada)
package secretbase

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Límites de colocación de decoraciones (PBH: include/decoration.h / include/global.h).
const (
	DecorMaxSecretBase   = 16
	DecorMaxPlayersHouse = 12
	NumDecorationFlags   = 14
)

// DecorationDimensions devuelve (ancho, alto) en tiles para una forma de decoración (PBH: GetDecorationWidth/Height).
func DecorationDimensions(shape model.DecorationShape) (width, height uint8) {
	switch shape {
	case model.DecorShape1x1:
		return 1, 1
	case model.DecorShape2x1:
		return 2, 1
	case model.DecorShape3x1:
		return 3, 1
	case model.DecorShape4x2:
		return 4, 2
	case model.DecorShape2x2:
		return 2, 2
	case model.DecorShape1x2:
		return 1, 2
	case model.DecorShape1x3:
		return 1, 3
	case model.DecorShape2x4:
		return 2, 4
	case model.DecorShape3x3:
		return 3, 3
	case model.DecorShape3x2:
		return 3, 2
	default:
		return 1, 1
	}
}

// PackDecorPos empaqueta (x, y) locales de Base Secreta (0..15) en un byte (x<<4 | y) (PBH: decorationPositions).
func PackDecorPos(x, y uint8) uint8 {
	return ((x & 0x0F) << 4) | (y & 0x0F)
}

// UnpackDecorPos extrae (x, y) locales desde un byte empaquetado.
func UnpackDecorPos(packed uint8) (x, y uint8) {
	return (packed >> 4) & 0x0F, packed & 0x0F
}

func isFloorOrBoardAndHole(mb constants.MetatileBehavior, decorID constants.DecorationID) bool {
	if mapgrid.MetatileBehaviorIsNormal(mb) {
		return true
	}
	if decorID == constants.DecorSolidBoard && mapgrid.MetatileBehaviorIsSecretBaseHole(mb) {
		return true
	}
	return false
}

// CanPlaceDecoration valida exactamente los 5 permisos de PBH (SOLID_FLOOR, PASS_FLOOR, BEHIND_FLOOR,
// NA_WALL y SPRITE) más colisiones de NPC, posición inicial y disponibilidad de FLAG_DECORATION_1..14
// (PBH: CanPlaceDecoration en src/decoration.c:1537-1657).
func CanPlaceDecoration(
	snap *catalog.CatalogSnapshot,
	mv *mapgrid.MapView,
	wm *movement.WorldMovement,
	ws *state.WorldState,
	decorID constants.DecorationID,
	cursorX, cursorY int16,
	initialX, initialY int16,
) bool {
	if snap == nil || mv == nil || decorID == constants.DecorNone {
		return false
	}
	decor, ok := snap.Decorations[decorID]
	if !ok {
		return false
	}

	w, h := DecorationDimensions(decor.Shape)
	mapX, mapY := int16(w), int16(h)

	isInitialBlocking := func(curX, curY int16) bool {
		if curX != initialX || curY != initialY {
			return false
		}
		return decor.Permission != model.DecorPermPassFloor
	}

	hasNonPlayerObjAt := func(curX, curY int16) bool {
		if wm == nil {
			return false
		}
		id := wm.GetObjectEventIDByPosition(curX, curY, 0)
		return id != 0 && id != movement.ObjectEventsCount
	}

	hasAnyObjAt := func(curX, curY int16) bool {
		if wm == nil {
			return false
		}
		return wm.GetObjectEventIDByPosition(curX, curY, 0) != movement.ObjectEventsCount
	}

	switch decor.Permission {
	case model.DecorPermSolidFloor, model.DecorPermPassFloor:
		for i := int16(0); i < mapY; i++ {
			curY := cursorY - i
			for j := int16(0); j < mapX; j++ {
				curX := cursorX + j
				mb := mv.GetMetatileBehaviorAt(int(curX), int(curY))
				if !isFloorOrBoardAndHole(mb, decorID) {
					return false
				}
				if isInitialBlocking(curX, curY) {
					return false
				}
				if hasNonPlayerObjAt(curX, curY) {
					return false
				}
			}
		}

	case model.DecorPermBehindFloor:
		for i := int16(0); i < mapY-1; i++ {
			curY := cursorY - i
			for j := int16(0); j < mapX; j++ {
				curX := cursorX + j
				mb := mv.GetMetatileBehaviorAt(int(curX), int(curY))
				if !mapgrid.MetatileBehaviorIsNormal(mb) && !mapgrid.MetatileBehaviorIsSecretBaseTrainerSpot(mb) {
					return false
				}
				if isInitialBlocking(curX, curY) {
					return false
				}
				if hasAnyObjAt(curX, curY) {
					return false
				}
			}
		}
		topY := cursorY - mapY + 1
		for j := int16(0); j < mapX; j++ {
			curX := cursorX + j
			mb := mv.GetMetatileBehaviorAt(int(curX), int(topY))
			if !mapgrid.MetatileBehaviorIsNormal(mb) && !mapgrid.MetatileBehaviorIsSecretBaseNorthWall(mb) {
				return false
			}
			if isInitialBlocking(curX, topY) {
				return false
			}
			if hasNonPlayerObjAt(curX, topY) {
				return false
			}
		}

	case model.DecorPermNAWall:
		for i := int16(0); i < mapY; i++ {
			curY := cursorY - i
			for j := int16(0); j < mapX; j++ {
				curX := cursorX + j
				if !mapgrid.MetatileBehaviorIsSecretBaseNorthWall(mv.GetMetatileBehaviorAt(int(curX), int(curY))) {
					return false
				}
				if mv.GetMetatileIDAt(int(curX), int(curY+1)) == uint16(constants.MetatileSecretBaseSandOrnamentBrokenBase) {
					return false
				}
			}
		}

	case model.DecorPermSprite:
		curY := cursorY
		for j := int16(0); j < mapX; j++ {
			curX := cursorX + j
			mb := mv.GetMetatileBehaviorAt(int(curX), int(curY))
			if decor.Shape == model.DecorShape1x2 {
				if !mapgrid.MetatileBehaviorHoldsLargeDecoration(mb) {
					return false
				}
			} else if !mapgrid.MetatileBehaviorHoldsSmallDecoration(mb) && !mapgrid.MetatileBehaviorHoldsLargeDecoration(mb) {
				return false
			}
			if hasAnyObjAt(curX, curY) {
				return false
			}
		}
		if ws != nil {
			for i := uint16(0); i < NumDecorationFlags; i++ {
				if ws.FlagGet(constants.FlagDecoration1 + constants.FlagID(i)) {
					return true
				}
			}
			return false
		}
	default:
		return false
	}

	return true
}

// DecorationRoomSlots devuelve los slices de decoraciones y posiciones de la sala activa
// (Base Secreta del jugador o habitación del jugador).
func (m *SecretBaseManager) DecorationRoomSlots(isSecretBase bool) ([]constants.DecorationID, []uint8) {
	if isSecretBase {
		return m.Bases[0].Decorations[:], m.Bases[0].DecorationPositions[:]
	}
	return m.PlayerRoomDecorations[:], m.PlayerRoomPositions[:]
}

// CountPlacedDecorations cuenta las decoraciones colocadas actualmente en la sala.
func (m *SecretBaseManager) CountPlacedDecorations(isSecretBase bool) int {
	decors, _ := m.DecorationRoomSlots(isSecretBase)
	count := 0
	for _, d := range decors {
		if d != constants.DecorNone {
			count++
		}
	}
	return count
}

// PlaceDecoration valida la posición, consume la decoración del inventario y la registra en la sala
// (PBH: AttemptPlaceDecoration_).
func (m *SecretBaseManager) PlaceDecoration(
	snap *catalog.CatalogSnapshot,
	mv *mapgrid.MapView,
	wm *movement.WorldMovement,
	ws *state.WorldState,
	isSecretBase bool,
	decorID constants.DecorationID,
	cursorX, cursorY int16,
	initialX, initialY int16,
) bool {
	if !m.Inventory.CheckHasDecoration(snap, decorID) {
		return false
	}
	if !CanPlaceDecoration(snap, mv, wm, ws, decorID, cursorX, cursorY, initialX, initialY) {
		return false
	}
	decors, positions := m.DecorationRoomSlots(isSecretBase)
	slot := -1
	for i, d := range decors {
		if d == constants.DecorNone {
			slot = i
			break
		}
	}
	if slot < 0 {
		return false
	}
	if !m.Inventory.DecorationRemove(snap, decorID) {
		return false
	}
	localX := uint8(cursorX - mapgrid.MapOffset)
	localY := uint8(cursorY - mapgrid.MapOffset)
	decors[slot] = decorID
	positions[slot] = PackDecorPos(localX, localY)
	return true
}

// PutAwayDecoration retira la decoración en el índice slot de la sala y la devuelve al inventario
// (PBH: PutAwayDecoration).
func (m *SecretBaseManager) PutAwayDecoration(snap *catalog.CatalogSnapshot, isSecretBase bool, slot int) bool {
	decors, positions := m.DecorationRoomSlots(isSecretBase)
	if slot < 0 || slot >= len(decors) || decors[slot] == constants.DecorNone {
		return false
	}
	decorID := decors[slot]
	if !m.Inventory.DecorationAdd(snap, decorID) {
		return false
	}
	decors[slot] = constants.DecorNone
	positions[slot] = 0
	return true
}

// FindPlacedDecorationAt busca el índice de una decoración colocada en coordenadas locales (localX, localY).
func (m *SecretBaseManager) FindPlacedDecorationAt(isSecretBase bool, localX, localY uint8) int {
	decors, positions := m.DecorationRoomSlots(isSecretBase)
	packed := PackDecorPos(localX, localY)
	for i, d := range decors {
		if d != constants.DecorNone && positions[i] == packed {
			return i
		}
	}
	return -1
}

// DiscardDecoration elimina permanentemente una decoración del inventario si no está colocada (PBH: TossDecoration).
func (m *SecretBaseManager) DiscardDecoration(snap *catalog.CatalogSnapshot, decorID constants.DecorationID) bool {
	return m.Inventory.DecorationRemove(snap, decorID)
}
