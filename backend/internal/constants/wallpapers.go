// PBH Ref: src/data/wallpapers.h (rescate de constantes de fondos de caja y Walda desde [descartar] [grafico])
package constants

// WallpaperID identifica los 17 fondos de caja del Sistema de Almacenamiento PC
// (PBH: enum en src/data/wallpapers.h:1-20).
type WallpaperID uint8

const (
	WallpaperForest WallpaperID = iota
	WallpaperCity
	WallpaperDesert
	WallpaperSavanna
	WallpaperCrag
	WallpaperVolcano
	WallpaperSnow
	WallpaperCave
	WallpaperBeach
	WallpaperSeafloor
	WallpaperRiver
	WallpaperSky
	WallpaperPolkadot
	WallpaperPokecenter
	WallpaperMachine
	WallpaperPlain
	WallpaperFriends // Recibido como regalo de los padres de Walda.
	WallpaperCount
)

const (
	// MaxDefaultWallpaper es el último fondo asignado automáticamente al inicializar cajas
	// (PBH: #define MAX_DEFAULT_WALLPAPER WALLPAPER_SAVANNA -> boxId % (MAX_DEFAULT_WALLPAPER + 1) = mod 4).
	MaxDefaultWallpaper WallpaperID = WallpaperSavanna

	// Tamaños de las tablas de fondos/iconos desbloqueables de Walda
	// (PBH: ARRAY_COUNT(sWaldaWallpapers) y ARRAY_COUNT(sWaldaWallpaperIcons) en src/data/wallpapers.h:344-408).
	WaldaPatternCount uint8 = 16
	WaldaIconCount    uint8 = 30
)
