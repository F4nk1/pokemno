// PBH Ref: src/regions.c, include/regions.h
package mapgrid

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

var kantoSubregionMapsecs = [constants.KantoSubRegionCount][]constants.MapSection{
	constants.KantoSubRegionKanto: {},
	constants.KantoSubRegionSevii123: {
		constants.MapSecOneIsland,
		constants.MapSecTwoIsland,
		constants.MapSecThreeIsland,
		constants.MapSecKindleRoad,
		constants.MapSecTreasureBeach,
		constants.MapSecCapeBrink,
		constants.MapSecBondBridge,
		constants.MapSecThreeIslePort,
		constants.MapSecMtEmber,
		constants.MapSecBerryForest,
		constants.MapSecThreeIslePath,
		constants.MapSecEmberSpa,
	},
	constants.KantoSubRegionSevii45: {
		constants.MapSecFourIsland,
		constants.MapSecFiveIsland,
		constants.MapSecResortGorgeous,
		constants.MapSecWaterLabyrinth,
		constants.MapSecFiveIsleMeadow,
		constants.MapSecMemorialPillar,
		constants.MapSecNavelRockFRLG,
		constants.MapSecIcefallCave,
		constants.MapSecRocketWarehouse,
		constants.MapSecLostCave,
	},
	constants.KantoSubRegionSevii67: {
		constants.MapSecSevenIsland,
		constants.MapSecSixIsland,
		constants.MapSecOutcastIsland,
		constants.MapSecGreenPath,
		constants.MapSecWaterPath,
		constants.MapSecRuinValley,
		constants.MapSecTrainerTower,
		constants.MapSecCanyonEntrance,
		constants.MapSecSevaultCanyon,
		constants.MapSecTanobyRuins,
		constants.MapSecSeviiIsle22,
		constants.MapSecSeviiIsle23,
		constants.MapSecSeviiIsle24,
		constants.MapSecTrainerTower2,
		constants.MapSecDottedHole,
		constants.MapSecPatternBush,
		constants.MapSecAlteringCaveFRLG,
		constants.MapSecTanobyChambers,
		constants.MapSecTanobyKey,
		constants.MapSecBirthIslandFRLG,
		constants.MapSecMoneanChamber,
		constants.MapSecLiptooChamber,
		constants.MapSecWeepthChamber,
		constants.MapSecDilfordChamber,
		constants.MapSecScufibChamber,
		constants.MapSecRixyChamber,
		constants.MapSecViapoisChamber,
	},
}

// GetKantoSubregion identifica a qué subregión de Kanto/Islas Sevii pertenece mapSecID (PBH: GetKantoSubregion).
func GetKantoSubregion(mapSecID constants.MapSection) constants.KantoSubRegion {
	for sub := constants.KantoSubRegionKanto; sub <= constants.KantoSubRegionSevii67; sub++ {
		for _, id := range kantoSubregionMapsecs[sub] {
			if id == mapSecID {
				return sub
			}
		}
	}
	return constants.KantoSubRegionKanto
}

// GetRegionForSectionID devuelve RegionKanto si sectionID está en el rango Kanto, o RegionHoenn en caso contrario
// (PBH: GetRegionForSectionId en include/regions.h).
func GetRegionForSectionID(sectionID constants.MapSection) constants.Region {
	if sectionID >= constants.KantoMapSecStart && sectionID < constants.MapSecSpecialArea {
		return constants.RegionKanto
	}
	return constants.RegionHoenn
}

// GetCurrentRegion devuelve la región del MapHeader actual (PBH: GetCurrentRegion).
func GetCurrentRegion(header model.MapHeader) constants.Region {
	return GetRegionForSectionID(header.MapSecID)
}
