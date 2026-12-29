// PBH Ref: src/landmark.c, include/landmark.h
package mapgrid

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

const landmarkAlwaysVisibleFlag constants.FlagID = 0xFFFF

type landmarkEntry struct {
	name string
	flag constants.FlagID
}

type landmarkListEntry struct {
	mapSection constants.MapSection
	id         uint8
	landmarks  []landmarkEntry
}

var (
	lmFlowerShop         = landmarkEntry{"FLORISTERÍA", constants.FlagLandmarkFlowerShop}
	lmPetalburgWoods     = landmarkEntry{"BOSQUE PETALIA", landmarkAlwaysVisibleFlag}
	lmMrBrineysCottage   = landmarkEntry{"CASA del SR. ARENQUE", constants.FlagLandmarkMrBrineyHouse}
	lmAbandonedShip      = landmarkEntry{"NAO ABANDONADA", constants.FlagLandmarkAbandonedShip}
	lmSeashoreHouse      = landmarkEntry{"CASA de la PLAYA", constants.FlagLandmarkSeashoreHouse}
	lmSlateportBeach     = landmarkEntry{"PLAYA de CDAD. PORTUAL", landmarkAlwaysVisibleFlag}
	lmCyclingRoad        = landmarkEntry{"CAMINO de BICIS", landmarkAlwaysVisibleFlag}
	lmNewMauville        = landmarkEntry{"MALVALANOVA", constants.FlagLandmarkNewMauville}
	lmTrickHouse         = landmarkEntry{"CASA TRETA", constants.FlagLandmarkTrickHouse}
	lmOldLadysRestShop   = landmarkEntry{"POSADA de la ABUELA", constants.FlagLandmarkOldLadyRestShop}
	lmDesert             = landmarkEntry{"DESIERTO", landmarkAlwaysVisibleFlag}
	lmWinstrateFamily    = landmarkEntry{"La familia ESTRATEGA", constants.FlagLandmarkWinstrateFamily}
	lmCableCar           = landmarkEntry{"TELEFÉRICO", landmarkAlwaysVisibleFlag}
	lmGlassWorkshop      = landmarkEntry{"TALLER de VIDRIO", constants.FlagLandmarkGlassWorkshop}
	lmWeatherInstitute   = landmarkEntry{"INST. METEOROLÓGICO", landmarkAlwaysVisibleFlag}
	lmMeteorFalls        = landmarkEntry{"CASCADA METEORO", landmarkAlwaysVisibleFlag}
	lmTunnelersRestHouse = landmarkEntry{"POSADA del TUNELERO", constants.FlagLandmarkTunnelersRestHouse}
	lmRusturfTunnel      = landmarkEntry{"TÚNEL FERVERGAL", landmarkAlwaysVisibleFlag}
	lmPokemonDayCare     = landmarkEntry{"GUARDERÍA POKéMON", constants.FlagLandmarkPokemonDaycare}
	lmSafariZoneEntrance = landmarkEntry{"ENTRADA al SAFARI", landmarkAlwaysVisibleFlag}
	lmMtPyre             = landmarkEntry{"MONTE PÍRICO", landmarkAlwaysVisibleFlag}
	lmShoalCave          = landmarkEntry{"CUEVA CARDUMEN", landmarkAlwaysVisibleFlag}
	lmSeafloorCavern     = landmarkEntry{"CAVERNA ABISAL", constants.FlagLandmarkSeafloorCavern}
	lmGraniteCave        = landmarkEntry{"CUEVA GRANITO", landmarkAlwaysVisibleFlag}
	lmOceanCurrent       = landmarkEntry{"CORRIENTE OCEÁNICA", landmarkAlwaysVisibleFlag}
	lmLanettesHouse      = landmarkEntry{"CASA de AREDIA", constants.FlagLandmarkLanettesHouse}
	lmFieryPath          = landmarkEntry{"SENDA ÍGNEA", constants.FlagLandmarkFieryPath}
	lmJaggedPass         = landmarkEntry{"DESFILADERO", landmarkAlwaysVisibleFlag}
	lmBerryMastersHouse  = landmarkEntry{"CASA del BAYÓLOGO", constants.FlagLandmarkBerryMastersHouse}
	lmIslandCave         = landmarkEntry{"CUEVA INSULAR", constants.FlagLandmarkIslandCave}
	lmDesertRuins        = landmarkEntry{"RUINAS DESIERTO", constants.FlagLandmarkDesertRuins}
	lmScorchedSlab       = landmarkEntry{"GRUTA SOLAR", constants.FlagLandmarkScorchedSlab}
	lmAncientTomb        = landmarkEntry{"TUMBA ANTIGUA", constants.FlagLandmarkAncientTomb}
	lmSealedChamber      = landmarkEntry{"CÁMARA SELLADA", constants.FlagLandmarkSealedChamber}
	lmFossilManiacsHouse = landmarkEntry{"CASA del FOSILMANÍACO", constants.FlagLandmarkFossilManiacsHouse}
	lmHuntersHouse       = landmarkEntry{"CASA del BUSCATESOROS", constants.FlagLandmarkHuntersHouse}
	lmSkyPillar          = landmarkEntry{"PILAR CELESTE", constants.FlagLandmarkSkyPillar}
	lmMirageTower        = landmarkEntry{"TORRE ESPEJISMO", constants.FlagLandmarkMirageTower}
	lmAlteringCave       = landmarkEntry{"CUEVA CAMBIANTE", constants.FlagLandmarkAlteringCave}
	lmDesertUnderpass    = landmarkEntry{"GRUTA DESÉRTICA", constants.FlagLandmarkDesertUnderpass}
	lmTrainerHill        = landmarkEntry{"COLINA DESAFÍO", constants.FlagLandmarkTrainerHill}
)

// Lista ordenada por MapSection igual que sLandmarkLists en src/landmark.c (incluye BUGFIX de Route 122).
var landmarkLists = []landmarkListEntry{
	{constants.MapSecRoute103, 2, []landmarkEntry{lmAlteringCave}},
	{constants.MapSecRoute104, 0, []landmarkEntry{lmFlowerShop}},
	{constants.MapSecRoute104, 1, []landmarkEntry{lmPetalburgWoods, lmMrBrineysCottage}},
	{constants.MapSecRoute105, 0, []landmarkEntry{lmIslandCave}},
	{constants.MapSecRoute106, 1, []landmarkEntry{lmGraniteCave}},
	{constants.MapSecRoute108, 0, []landmarkEntry{lmAbandonedShip}},
	{constants.MapSecRoute109, 0, []landmarkEntry{lmSeashoreHouse, lmSlateportBeach}},
	{constants.MapSecRoute110, 0, []landmarkEntry{lmCyclingRoad, lmNewMauville}},
	{constants.MapSecRoute110, 1, []landmarkEntry{lmCyclingRoad}},
	{constants.MapSecRoute110, 2, []landmarkEntry{lmCyclingRoad, lmTrickHouse}},
	{constants.MapSecRoute111, 0, []landmarkEntry{lmOldLadysRestShop}},
	{constants.MapSecRoute111, 1, []landmarkEntry{lmDesert}},
	{constants.MapSecRoute111, 2, []landmarkEntry{lmMirageTower, lmDesert}},
	{constants.MapSecRoute111, 3, []landmarkEntry{lmDesertRuins, lmDesert}},
	{constants.MapSecRoute111, 4, []landmarkEntry{lmTrainerHill, lmWinstrateFamily, lmDesert}},
	{constants.MapSecRoute112, 0, []landmarkEntry{lmFieryPath, lmJaggedPass}},
	{constants.MapSecRoute112, 1, []landmarkEntry{lmCableCar, lmFieryPath}},
	{constants.MapSecRoute113, 1, []landmarkEntry{lmGlassWorkshop}},
	{constants.MapSecRoute114, 1, []landmarkEntry{lmDesertUnderpass, lmFossilManiacsHouse}},
	{constants.MapSecRoute114, 2, []landmarkEntry{lmLanettesHouse}},
	{constants.MapSecRoute114, 3, []landmarkEntry{lmMeteorFalls}},
	{constants.MapSecRoute115, 0, []landmarkEntry{lmMeteorFalls}},
	{constants.MapSecRoute115, 1, []landmarkEntry{lmMeteorFalls}},
	{constants.MapSecRoute116, 1, []landmarkEntry{lmTunnelersRestHouse, lmRusturfTunnel}},
	{constants.MapSecRoute116, 2, []landmarkEntry{lmRusturfTunnel}},
	{constants.MapSecRoute117, 2, []landmarkEntry{lmPokemonDayCare}},
	{constants.MapSecRoute119, 1, []landmarkEntry{lmWeatherInstitute}},
	{constants.MapSecRoute120, 0, []landmarkEntry{lmScorchedSlab}},
	{constants.MapSecRoute120, 2, []landmarkEntry{lmAncientTomb}},
	{constants.MapSecRoute121, 2, []landmarkEntry{lmSafariZoneEntrance}},
	{constants.MapSecRoute122, 0, []landmarkEntry{lmMtPyre}},
	{constants.MapSecRoute122, 1, []landmarkEntry{lmMtPyre}},
	{constants.MapSecRoute123, 0, []landmarkEntry{lmBerryMastersHouse}},
	{constants.MapSecRoute124, 7, []landmarkEntry{lmHuntersHouse}},
	{constants.MapSecRoute125, 2, []landmarkEntry{lmShoalCave}},
	{constants.MapSecRoute128, 1, []landmarkEntry{lmSeafloorCavern}},
	{constants.MapSecRoute131, 1, []landmarkEntry{lmSkyPillar}},
	{constants.MapSecRoute132, 0, []landmarkEntry{lmOceanCurrent}},
	{constants.MapSecRoute132, 1, []landmarkEntry{lmOceanCurrent}},
	{constants.MapSecRoute133, 0, []landmarkEntry{lmOceanCurrent}},
	{constants.MapSecRoute133, 1, []landmarkEntry{lmOceanCurrent}},
	{constants.MapSecRoute133, 2, []landmarkEntry{lmOceanCurrent}},
	{constants.MapSecRoute134, 0, []landmarkEntry{lmOceanCurrent}},
	{constants.MapSecRoute134, 1, []landmarkEntry{lmOceanCurrent}},
	{constants.MapSecRoute134, 2, []landmarkEntry{lmSealedChamber, lmOceanCurrent}},
	{constants.MapSecMtChimney, 2, []landmarkEntry{lmCableCar, lmJaggedPass}},
}

func findLandmarks(mapSection constants.MapSection, id uint8) []landmarkEntry {
	for _, entry := range landmarkLists {
		if entry.mapSection > mapSection {
			return nil
		}
		if entry.mapSection == mapSection && entry.id == id {
			return entry.landmarks
		}
	}
	return nil
}

// GetLandmarkName devuelve el nombre del hito visible número count (0-indexado) para (mapSection, id)
// filtrando por su FLAG_LANDMARK_* correspondiente (PBH: GetLandmarkName).
func GetLandmarkName(ws *state.WorldState, mapSection constants.MapSection, id uint8, count uint8) (string, bool) {
	landmarks := findLandmarks(mapSection, id)
	if len(landmarks) == 0 {
		return "", false
	}
	rem := count
	for _, lm := range landmarks {
		if lm.flag == landmarkAlwaysVisibleFlag || (ws != nil && ws.FlagGet(lm.flag)) {
			if rem == 0 {
				return lm.name, true
			}
			rem--
		}
	}
	return "", false
}

// GetVisibleLandmarks devuelve todos los hitos actualmente visibles en (mapSection, id).
func GetVisibleLandmarks(ws *state.WorldState, mapSection constants.MapSection, id uint8) []string {
	landmarks := findLandmarks(mapSection, id)
	if len(landmarks) == 0 {
		return nil
	}
	var result []string
	for _, lm := range landmarks {
		if lm.flag == landmarkAlwaysVisibleFlag || (ws != nil && ws.FlagGet(lm.flag)) {
			result = append(result, lm.name)
		}
	}
	return result
}
