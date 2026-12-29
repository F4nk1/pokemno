// PBH Ref: src/oras_dowse.c, include/oras_dowse.h, src/item_use.c (rescate ItemfinderCheckForHiddenItems / GetDirectionToHiddenItem)
package encounter

import (
	"strconv"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// DowseWiggleState representa los 5 niveles de intensidad del Zahorí ORAS (PBH: enum ORASDowseStates).
type DowseWiggleState uint8

const (
	DowseWiggleNone DowseWiggleState = iota
	DowseWiggleSlow
	DowseWiggleNormal
	DowseWiggleFast
	DowseWiggleFaster
)

// HiddenItemScanResult devuelve el resultado del escaneo del Zahorí / Buscaobjetos.
type HiddenItemScanResult struct {
	Found       bool
	Underfoot   bool
	DistanceX   int16
	DistanceY   int16
	Direction   constants.Direction
	WiggleState DowseWiggleState
}

var dowseClockwiseDirections = [4]constants.Direction{
	constants.DirNorth,
	constants.DirEast,
	constants.DirSouth,
	constants.DirWest,
}

func abs16(v int16) int16 {
	if v < 0 {
		return -v
	}
	return v
}

// GetDirectionToHiddenItem calcula el índice de dirección codificado de PBH (1..4 para sClockwiseDirections)
// o DirNone si el jugador está encima del objeto (PBH: GetDirectionToHiddenItem en src/item_use.c:627-667).
func GetDirectionToHiddenItem(distX, distY int16) constants.Direction {
	if distX == 0 && distY == 0 {
		return constants.DirNone
	}
	ax := abs16(distX)
	ay := abs16(distY)
	if ax > ay {
		if distX < 0 {
			return constants.DirEast // índice 4 -> sClockwiseDirections[3] = DirWest
		}
		return constants.DirNorth // índice 2 -> sClockwiseDirections[1] = DirEast
	}
	if distY < 0 {
		return constants.DirSouth // índice 1 -> sClockwiseDirections[0] = DirNorth
	}
	return constants.DirWest // índice 3 -> sClockwiseDirections[2] = DirSouth
}

// CardinalDirectionToHiddenItem traduce GetDirectionToHiddenItem mediante sClockwiseDirections a la
// dirección cardinal real hacia el objeto oculto.
func CardinalDirectionToHiddenItem(distX, distY int16) constants.Direction {
	raw := GetDirectionToHiddenItem(distX, distY)
	if raw == constants.DirNone || int(raw)-1 >= len(dowseClockwiseDirections) {
		return constants.DirNone
	}
	return dowseClockwiseDirections[int(raw)-1]
}

func updateClosestHiddenItem(res *HiddenItemScanResult, dx, dy int16) {
	if !res.Found {
		res.Found = true
		res.DistanceX = dx
		res.DistanceY = dy
		return
	}
	oldAbsX := abs16(res.DistanceX)
	oldAbsY := abs16(res.DistanceY)
	newAbsX := abs16(dx)
	newAbsY := abs16(dy)
	if oldAbsX+oldAbsY > newAbsX+newAbsY {
		res.DistanceX = dx
		res.DistanceY = dy
		return
	}
	if oldAbsX+oldAbsY == newAbsX+newAbsY &&
		(oldAbsY > newAbsY || (oldAbsY == newAbsY && res.DistanceY < dy)) {
		res.DistanceX = dx
		res.DistanceY = dy
	}
}

func isHiddenBgItemUncollected(bg model.BgEvent, ws *state.WorldState, resolveFlag func(string) (constants.FlagID, bool)) bool {
	if bg.Type != "hidden_item" {
		return false
	}
	if ws == nil {
		return true
	}
	var flagID constants.FlagID
	if resolveFlag != nil {
		if resolved, ok := resolveFlag(bg.Flag); ok {
			flagID = resolved
		}
	}
	if flagID == 0 {
		if n, err := strconv.ParseUint(bg.Flag, 0, 16); err == nil {
			flagID = constants.FlagHiddenItemsStart + constants.FlagID(n)
		}
	}
	if flagID == 0 {
		return true
	}
	return !ws.FlagGet(flagID)
}

// ItemfinderCheckForHiddenItems busca el objeto oculto más cercano dentro del rectángulo visible
// (dx en [-7..7], dy en [-5..5]) en el mapa actual y conexiones adyacentes
// (PBH: ItemfinderCheckForHiddenItems en src/item_use.c:441-562).
func ItemfinderCheckForHiddenItems(
	snap *catalog.CatalogSnapshot,
	wm *movement.WorldMovement,
	ws *state.WorldState,
	resolveFlag func(string) (constants.FlagID, bool),
) HiddenItemScanResult {
	var res HiddenItemScanResult
	if wm == nil || wm.MapView == nil {
		return res
	}
	playerX, playerY := wm.PlayerGetDestCoords()
	for _, bg := range wm.MapView.Header.BgEvents {
		if !isHiddenBgItemUncollected(bg, ws, resolveFlag) {
			continue
		}
		itemX := bg.X + mapgrid.MapOffset
		itemY := bg.Y + mapgrid.MapOffset
		dx := itemX - playerX
		dy := itemY - playerY
		if dx >= -7 && dx <= 7 && dy >= -5 && dy <= 5 {
			updateClosestHiddenItem(&res, dx, dy)
		}
	}

	// Comprobación en mapas conectados dentro del rectángulo [-7..7] × [-5..5]
	if snap != nil {
		curW := int16(wm.MapView.Layout.Width)
		curH := int16(wm.MapView.Layout.Height)
		for _, conn := range wm.MapView.Header.Connections {
			destHdr, ok := mapgrid.GetMapHeaderFromConnection(snap, conn)
			if !ok {
				continue
			}
			destLayout, ok := mapgrid.GetMapLayout(snap, destHdr.LayoutID)
			if !ok {
				continue
			}
			dir := mapgrid.ParseConnectionDirection(conn.Direction)
			for _, bg := range destHdr.BgEvents {
				if !isHiddenBgItemUncollected(bg, ws, resolveFlag) {
					continue
				}
				var localX, localY int16
				switch dir {
				case constants.ConnectionNorth:
					localX = bg.X + int16(conn.Offset)
					localY = bg.Y - int16(destLayout.Height)
				case constants.ConnectionSouth:
					localX = bg.X + int16(conn.Offset)
					localY = bg.Y + curH
				case constants.ConnectionWest:
					localX = bg.X - int16(destLayout.Width)
					localY = bg.Y + int16(conn.Offset)
				case constants.ConnectionEast:
					localX = bg.X + curW
					localY = bg.Y + int16(conn.Offset)
				default:
					continue
				}
				dx := (localX + mapgrid.MapOffset) - playerX
				dy := (localY + mapgrid.MapOffset) - playerY
				if dx >= -7 && dx <= 7 && dy >= -5 && dy <= 5 {
					updateClosestHiddenItem(&res, dx, dy)
				}
			}
		}
	}

	if res.Found {
		if res.DistanceX == 0 && res.DistanceY == 0 {
			res.Underfoot = true
			res.Direction = constants.DirNone
		} else {
			res.Direction = CardinalDirectionToHiddenItem(res.DistanceX, res.DistanceY)
		}
	}
	return res
}

func computeDowseWiggle(dir constants.Direction, dx, dy int16) DowseWiggleState {
	var dist int16
	if dir == constants.DirNorth || dir == constants.DirSouth {
		dist = abs16(dy)
	} else {
		dist = abs16(dx)
	}
	switch dist {
	case 1:
		if dx == 0 || dy == 0 {
			return DowseWiggleFaster
		}
		return DowseWiggleFast
	case 2:
		return DowseWiggleFast
	case 3, 4:
		return DowseWiggleNormal
	case 5, 6, 7:
		return DowseWiggleSlow
	default:
		return DowseWiggleNone
	}
}

// ORASDowsingState gestiona el modo Zahorí ORAS (I_ORAS_DOWSING_FLAG) y su intensidad de señal
// (PBH: src/oras_dowse.c).
type ORASDowsingState struct {
	ItemCfg    config.ItemConfig
	State      DowseWiggleState
	PrevState  DowseWiggleState
	LastResult HiddenItemScanResult
}

// NewORASDowsingState inicializa el estado del Zahorí ORAS.
func NewORASDowsingState(itemCfg config.ItemConfig) *ORASDowsingState {
	return &ORASDowsingState{ItemCfg: itemCfg}
}

// IsActive devuelve true si el flag I_ORAS_DOWSING_FLAG está encendido.
func (d *ORASDowsingState) IsActive(ws *state.WorldState) bool {
	return d.ItemCfg.ORASDowsingFlag != 0 && ws != nil && ws.FlagGet(d.ItemCfg.ORASDowsingFlag)
}

// Toggle activa o desactiva el Zahorí ORAS (bajando al jugador de la bici si estaba montado)
// (PBH: Task_UseORASDowsingMachine).
func (d *ORASDowsingState) Toggle(wm *movement.WorldMovement, ws *state.WorldState) bool {
	if d.ItemCfg.ORASDowsingFlag == 0 || ws == nil {
		return false
	}
	if ws.FlagGet(d.ItemCfg.ORASDowsingFlag) {
		d.End(ws)
		return false
	}
	if wm != nil && wm.TestPlayerAvatarFlags(movement.PlayerAvatarFlagBike) {
		wm.GetOnOffBike(0)
	}
	ws.FlagSet(d.ItemCfg.ORASDowsingFlag)
	return true
}

// End desactiva el Zahorí ORAS y limpia el estado (PBH: EndORASDowsing).
func (d *ORASDowsingState) End(ws *state.WorldState) {
	if d.ItemCfg.ORASDowsingFlag != 0 && ws != nil {
		ws.FlagClear(d.ItemCfg.ORASDowsingFlag)
	}
	d.PrevState = d.State
	d.State = DowseWiggleNone
}

// UpdateDowseState recalcula el nivel de intensidad (None/Slow/Normal/Fast/Faster) según la orientación
// del jugador hacia el objeto oculto más cercano (PBH: UpdateDowseState + ChangeDowsingColor).
func (d *ORASDowsingState) UpdateDowseState(
	snap *catalog.CatalogSnapshot,
	wm *movement.WorldMovement,
	ws *state.WorldState,
	resolveFlag func(string) (constants.FlagID, bool),
) HiddenItemScanResult {
	d.PrevState = d.State
	d.State = DowseWiggleNone

	scan := ItemfinderCheckForHiddenItems(snap, wm, ws, resolveFlag)
	if !scan.Found || wm == nil {
		d.LastResult = scan
		return scan
	}

	playerDir := wm.GetPlayerMovementDirection()
	ax := abs16(scan.DistanceX)
	ay := abs16(scan.DistanceY)

	if scan.Direction == playerDir && playerDir != constants.DirNone {
		d.State = computeDowseWiggle(scan.Direction, scan.DistanceX, scan.DistanceY)
	} else if ax == ay && ax != 0 {
		if (scan.Direction == constants.DirNorth || scan.Direction == constants.DirSouth) &&
			scan.DistanceX > 0 && playerDir == constants.DirEast {
			d.State = computeDowseWiggle(constants.DirEast, scan.DistanceX, scan.DistanceY)
		} else if (scan.Direction == constants.DirNorth || scan.Direction == constants.DirSouth) &&
			scan.DistanceX < 0 && playerDir == constants.DirWest {
			d.State = computeDowseWiggle(constants.DirWest, scan.DistanceX, scan.DistanceY)
		}
	}

	scan.WiggleState = d.State
	d.LastResult = scan
	return scan
}
