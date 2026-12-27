// PBH Ref: include/constants/regions.h
package constants

// Region identifica las regiones de la serie principal de Pokémon.
type Region uint8

const (
	RegionNone Region = iota
	RegionKanto
	RegionJohto
	RegionHoenn
	RegionSinnoh
	RegionUnova
	RegionKalos
	RegionAlola
	RegionGalar
	RegionHisui
	RegionPaldea
	RegionsCount
)

// KantoSubRegion identifica las subregiones del mapa de Kanto y las Islas Sevii.
type KantoSubRegion uint8

const (
	KantoSubRegionKanto KantoSubRegion = iota
	KantoSubRegionSevii123
	KantoSubRegionSevii45
	KantoSubRegionSevii67
	KantoSubRegionCount
)