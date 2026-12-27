// PBH Ref: include/constants/maps.h
package constants

// MapID representa un identificador empaquetado de mapa ((group << 8) | num).
// Las constantes concretas Map* se definen en map_groups.go.
type MapID uint16

const (
	// Warps using this map will instead use the warp data stored in gSaveBlock1Ptr->dynamicWarp.
	// Used for warps that need to change destinations, e.g. when stepping off an elevator.
	MapDynamic MapID = 0x7F | (0x7F << 8)

	MapUndefined MapID = 0xFF | (0xFF << 8)
)

// MapGroup extrae el número de grupo (byte alto) de un MapID empaquetado.
func MapGroup(m MapID) uint8 {
	return uint8(m >> 8)
}

// MapNum extrae el número de mapa (byte bajo) de un MapID empaquetado.
func MapNum(m MapID) uint8 {
	return uint8(m & 0xFF)
}

// WarpID identifica un punto de warp dentro de un mapa.
type WarpID int8

const (
	// IDs for dynamic warps. Both are used in the dest_warp_id field for warp events, but they
	// are never read in practice. A dest_map of MapDynamic is used to indicate that a
	// dynamic warp should be used, at which point the warp id is ignored. They can be passed
	// as the argument to SetWarpDestinationToDynamicWarp, but this argument is unused.
	// As only one dynamic warp is saved at a time there's no need to distinguish between them.
	WarpIDSecretBase WarpID = 0x7E
	WarpIDDynamic    WarpID = 0x7F

	// Used to indicate an invalid warp id, for dummy warps or when a warp should
	// use the given coordinates rather than the coordinates of a target warp.
	WarpIDNone WarpID = -1
)