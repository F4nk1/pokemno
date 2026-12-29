// PBH Ref: src/mirage_tower.c, include/mirage_tower.h (lógica de servidor: visibilidad y mutación de metatiles)
package mapgrid

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

type mirageMetatileCoords struct {
	x          int
	y          int
	metatileID constants.MetatileID
}

// Tabla exacta de los 18 metatiles de arena que reemplazan la Torre Espejismo al desintegrarse
// (PBH: sInvisibleMirageTowerMetatiles en src/mirage_tower.c:105-125).
var invisibleMirageTowerMetatiles = [18]mirageMetatileCoords{
	{18, 53, constants.MetatileMauvilleDeepSandCenter},
	{19, 53, constants.MetatileMauvilleDeepSandCenter},
	{20, 53, constants.MetatileMauvilleDeepSandCenter},
	{18, 54, constants.MetatileMauvilleDeepSandCenter},
	{19, 54, constants.MetatileMauvilleDeepSandCenter},
	{20, 54, constants.MetatileMauvilleDeepSandCenter},
	{18, 55, constants.MetatileMauvilleDeepSandCenter},
	{19, 55, constants.MetatileMauvilleDeepSandCenter},
	{20, 55, constants.MetatileMauvilleDeepSandCenter},
	{18, 56, constants.MetatileMauvilleDeepSandCenter},
	{19, 56, constants.MetatileMauvilleDeepSandCenter},
	{20, 56, constants.MetatileMauvilleDeepSandCenter},
	{18, 57, constants.MetatileMauvilleDeepSandBottomMid},
	{19, 57, constants.MetatileMauvilleDeepSandBottomMid},
	{20, 57, constants.MetatileMauvilleDeepSandBottomMid},
	{18, 58, constants.MetatileGeneralSandPitCenter},
	{19, 58, constants.MetatileGeneralSandPitCenter},
	{20, 58, constants.MetatileGeneralSandPitCenter},
}

// IsMirageTowerVisible indica si la Torre Espejismo es visible estando en Ruta 111 (PBH: IsMirageTowerVisible).
func IsMirageTowerVisible(ws *state.WorldState, currentMapID constants.MapID) bool {
	if ws == nil || currentMapID != constants.MapRoute111 {
		return false
	}
	return ws.FlagGet(constants.FlagMirageTowerVisible)
}

// SetMirageTowerVisibility determina si la Torre Espejismo aparece al entrar en Ruta 111 (PBH: SetMirageTowerVisibility).
// Si VAR_MIRAGE_TOWER_STATE != 0 (evento completado) siempre la oculta; de lo contrario sortea 50% salvo FLAG_FORCE_MIRAGE_TOWER_VISIBLE.
func SetMirageTowerVisibility(ws *state.WorldState, r *rng.RNG) bool {
	if ws == nil {
		return false
	}
	if ws.VarGet(constants.VarMirageTowerState) != 0 {
		ws.FlagClear(constants.FlagMirageTowerVisible)
		return false
	}

	var visible bool
	if r != nil {
		visible = (r.Random() & 1) != 0
	}
	if ws.FlagGet(constants.FlagForceMirageTowerVisible) {
		visible = true
	}

	if visible {
		ws.FlagSet(constants.FlagMirageTowerVisible)
		return true
	}
	ws.FlagClear(constants.FlagMirageTowerVisible)
	return false
}

// SetInvisibleMirageTowerMetatiles reemplaza los 18 metatiles de la Torre Espejismo por arena profunda/hoyo
// en la rejilla de Ruta 111 (PBH: SetInvisibleMirageTowerMetatiles en src/mirage_tower.c:470-478).
func SetInvisibleMirageTowerMetatiles(mv *MapView) {
	if mv == nil {
		return
	}
	for _, entry := range invisibleMirageTowerMetatiles {
		mv.SetMetatileIDAt(entry.x+MapOffset, entry.y+MapOffset, uint16(entry.metatileID))
	}
}
