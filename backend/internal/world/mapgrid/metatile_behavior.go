// PBH Ref: src/metatile_behavior.c, include/metatile_behavior.h
package mapgrid

import "github.com/F4nk1/pokemno/backend/internal/constants"

// BridgeType identifica el tipo de puente sobre agua (PBH: enum en include/metatile_behavior.h).
type BridgeType uint8

const (
	BridgeTypeOcean    BridgeType = iota // Routes 110/119
	BridgeTypePondLow                    // Unused
	BridgeTypePondMed                    // Route 120 south
	BridgeTypePondHigh                   // Route 120 north
)

const (
	tileFlagHasEncounters uint8 = 1 << 0
	tileFlagSurfable      uint8 = 1 << 1
	tileFlagUnused        uint8 = 1 << 2
)

var tileBitAttributes = [constants.NumMetatileBehaviors]uint8{
	constants.MBNormal:                        tileFlagUnused,
	constants.MBTallGrass:                     tileFlagUnused | tileFlagHasEncounters,
	constants.MBLongGrass:                     tileFlagUnused | tileFlagHasEncounters,
	constants.MBUnused05:                      tileFlagHasEncounters,
	constants.MBDeepSand:                      tileFlagUnused | tileFlagHasEncounters,
	constants.MBShortGrass:                    tileFlagUnused,
	constants.MBCave:                          tileFlagUnused | tileFlagHasEncounters,
	constants.MBLongGrassSouthEdge:            tileFlagUnused,
	constants.MBNoRunning:                     tileFlagUnused,
	constants.MBIndoorEncounter:               tileFlagUnused | tileFlagHasEncounters,
	constants.MBMountainTop:                   tileFlagUnused,
	constants.MBBattlePyramidWarp:             tileFlagUnused,
	constants.MBMossdeepGymWarp:               tileFlagUnused,
	constants.MBMtPyreHole:                    tileFlagUnused,
	constants.MBPondWater:                     tileFlagUnused | tileFlagSurfable | tileFlagHasEncounters,
	constants.MBInteriorDeepWater:             tileFlagUnused | tileFlagSurfable | tileFlagHasEncounters,
	constants.MBDeepWater:                     tileFlagUnused | tileFlagSurfable | tileFlagHasEncounters,
	constants.MBWaterfall:                     tileFlagUnused | tileFlagSurfable,
	constants.MBSootopolisDeepWater:           tileFlagUnused | tileFlagSurfable,
	constants.MBOceanWater:                    tileFlagUnused | tileFlagSurfable | tileFlagHasEncounters,
	constants.MBPuddle:                        tileFlagUnused,
	constants.MBShallowWater:                  tileFlagUnused,
	constants.MBNoSurfacing:                   tileFlagUnused | tileFlagSurfable,
	constants.MBStairsOutsideAbandonedShip:    tileFlagUnused,
	constants.MBShoalCaveEntrance:             tileFlagUnused,
	constants.MBIce:                           tileFlagUnused,
	constants.MBSand:                          tileFlagUnused,
	constants.MBSeaweed:                       tileFlagUnused | tileFlagSurfable | tileFlagHasEncounters,
	constants.MBStrengthButton:                tileFlagUnused,
	constants.MBAshgrass:                      tileFlagUnused | tileFlagHasEncounters,
	constants.MBFootprints:                    tileFlagUnused | tileFlagHasEncounters,
	constants.MBThinIce:                       tileFlagUnused,
	constants.MBCrackedIce:                    tileFlagUnused,
	constants.MBHotSprings:                    tileFlagUnused,
	constants.MBLavaridgeGymB1FWarp:           tileFlagUnused,
	constants.MBSeaweedNoSurfacing:            tileFlagUnused | tileFlagSurfable | tileFlagHasEncounters,
	constants.MBReflectionUnderBridge:         tileFlagUnused,
	constants.MBImpassableEast:                tileFlagUnused,
	constants.MBImpassableWest:                tileFlagUnused,
	constants.MBImpassableNorth:               tileFlagUnused,
	constants.MBImpassableSouth:               tileFlagUnused,
	constants.MBImpassableNortheast:           tileFlagUnused,
	constants.MBImpassableNorthwest:           tileFlagUnused,
	constants.MBImpassableSoutheast:           tileFlagUnused,
	constants.MBImpassableSouthwest:           tileFlagUnused,
	constants.MBJumpNortheast:                 tileFlagUnused,
	constants.MBJumpNorthwest:                 tileFlagUnused,
	constants.MBJumpSoutheast:                 tileFlagUnused,
	constants.MBJumpSouthwest:                 tileFlagUnused,
	constants.MBWalkEast:                      tileFlagUnused,
	constants.MBWalkWest:                      tileFlagUnused,
	constants.MBWalkNorth:                     tileFlagUnused,
	constants.MBWalkSouth:                     tileFlagUnused,
	constants.MBSlideEast:                     tileFlagUnused,
	constants.MBSlideWest:                     tileFlagUnused,
	constants.MBSlideNorth:                    tileFlagUnused,
	constants.MBSlideSouth:                    tileFlagUnused,
	constants.MBTrickHousePuzzle8Floor:        tileFlagUnused,
	constants.MBEastwardCurrent:               tileFlagUnused | tileFlagSurfable,
	constants.MBWestwardCurrent:               tileFlagUnused | tileFlagSurfable,
	constants.MBNorthwardCurrent:              tileFlagUnused | tileFlagSurfable,
	constants.MBSouthwardCurrent:              tileFlagUnused | tileFlagSurfable,
	constants.MBNonAnimatedDoor:               tileFlagUnused,
	constants.MBLadder:                        tileFlagUnused,
	constants.MBEastArrowWarp:                 tileFlagUnused,
	constants.MBWestArrowWarp:                 tileFlagUnused,
	constants.MBNorthArrowWarp:                tileFlagUnused,
	constants.MBSouthArrowWarp:                tileFlagUnused,
	constants.MBCrackedFloorHole:              tileFlagUnused,
	constants.MBAquaHideoutWarp:               tileFlagUnused,
	constants.MBLavaridgeGym1FWarp:            tileFlagUnused,
	constants.MBAnimatedDoor:                  tileFlagUnused,
	constants.MBUpEscalator:                   tileFlagUnused,
	constants.MBDownEscalator:                 tileFlagUnused,
	constants.MBWaterDoor:                     tileFlagUnused | tileFlagSurfable,
	constants.MBWaterSouthArrowWarp:           tileFlagUnused | tileFlagSurfable,
	constants.MBDeepSouthWarp:                 tileFlagUnused,
	constants.MBUnused6F:                      tileFlagUnused | tileFlagSurfable,
	constants.MBBridgeOverPondLow:             tileFlagUnused,
	constants.MBBridgeOverPondMed:             tileFlagUnused,
	constants.MBBridgeOverPondHigh:            tileFlagUnused,
	constants.MBPacifidlogVerticalLogTop:      tileFlagUnused,
	constants.MBPacifidlogVerticalLogBottom:   tileFlagUnused,
	constants.MBPacifidlogHorizontalLogLeft:   tileFlagUnused,
	constants.MBPacifidlogHorizontalLogRight:  tileFlagUnused,
	constants.MBFortreeBridge:                 tileFlagUnused,
	constants.MBBridgeOverPondMedEdge1:        tileFlagUnused,
	constants.MBBridgeOverPondMedEdge2:        tileFlagUnused,
	constants.MBBridgeOverPondHighEdge1:       tileFlagUnused,
	constants.MBBridgeOverPondHighEdge2:       tileFlagUnused,
	constants.MBUnusedBridge:                  tileFlagUnused,
	constants.MBBikeBridgeOverBarrier:         tileFlagUnused,
	constants.MBSecretBaseScenery:             tileFlagUnused,
	constants.MBSecretBaseTrainerSpot:         tileFlagUnused,
	constants.MBHoldsSmallDecoration:          tileFlagUnused,
	constants.MBSecretBaseBalloon:             tileFlagUnused,
	constants.MBSecretBaseImpassable:          tileFlagUnused,
	constants.MBSecretBaseGlitterMat:          tileFlagUnused,
	constants.MBSecretBaseJumpMat:             tileFlagUnused,
	constants.MBSecretBaseSpinMat:             tileFlagUnused,
	constants.MBSecretBaseSoundMat:            tileFlagUnused,
	constants.MBSecretBaseBreakableDoor:       tileFlagUnused,
	constants.MBImpassableSouthAndNorth:       tileFlagUnused,
	constants.MBImpassableWestAndEast:         tileFlagUnused,
	constants.MBSecretBaseHole:                tileFlagUnused,
	constants.MBHoldsLargeDecoration:          tileFlagUnused,
	constants.MBSecretBaseTVShield:            tileFlagUnused,
	constants.MBPlayerRoomPCOn:                tileFlagUnused,
	constants.MBMuddySlope:                    tileFlagUnused,
	constants.MBBumpySlope:                    tileFlagUnused,
	constants.MBCrackedFloor:                  tileFlagUnused,
	constants.MBIsolatedVerticalRail:          tileFlagUnused,
	constants.MBIsolatedHorizontalRail:        tileFlagUnused,
	constants.MBVerticalRail:                  tileFlagUnused,
	constants.MBHorizontalRail:                tileFlagUnused,
	constants.MBSignpost:                      tileFlagUnused,
	constants.MBPokemonCenterSign:             tileFlagUnused,
	constants.MBPokemartSign:                  tileFlagUnused,
	constants.MBSidewaysStairsRightSide:       tileFlagUnused,
	constants.MBSidewaysStairsLeftSide:        tileFlagUnused,
	constants.MBSidewaysStairsRightSideTop:    tileFlagUnused,
	constants.MBSidewaysStairsLeftSideTop:     tileFlagUnused,
	constants.MBSidewaysStairsRightSideBottom: tileFlagUnused,
	constants.MBSidewaysStairsLeftSideBottom:  tileFlagUnused,
	constants.MBRockStairs:                    tileFlagUnused,
	constants.MBRockClimb:                     tileFlagUnused,
	constants.MBCyclingRoadPullDownGrass:      tileFlagUnused | tileFlagHasEncounters,
	constants.MBFastWater:                     tileFlagUnused | tileFlagSurfable,
	constants.MBCyclingRoadWater:              tileFlagUnused | tileFlagSurfable,
}

func tileAttr(mb constants.MetatileBehavior) uint8 {
	if mb >= constants.NumMetatileBehaviors {
		return 0
	}
	return tileBitAttributes[mb]
}

// MetatileBehaviorIsATile devuelve siempre true (PBH: MetatileBehavior_IsATile).
func MetatileBehaviorIsATile(mb constants.MetatileBehavior) bool {
	return true
}

// MetatileBehaviorIsEncounterTile devuelve true si el metatile admite encuentros salvajes.
func MetatileBehaviorIsEncounterTile(mb constants.MetatileBehavior) bool {
	return (tileAttr(mb) & tileFlagHasEncounters) != 0
}

func MetatileBehaviorIsJumpEast(mb constants.MetatileBehavior) bool {
	return mb == constants.MBJumpEast
}
func MetatileBehaviorIsJumpWest(mb constants.MetatileBehavior) bool {
	return mb == constants.MBJumpWest
}
func MetatileBehaviorIsJumpNorth(mb constants.MetatileBehavior) bool {
	return mb == constants.MBJumpNorth
}
func MetatileBehaviorIsJumpSouth(mb constants.MetatileBehavior) bool {
	return mb == constants.MBJumpSouth
}

func MetatileBehaviorIsPokeGrass(mb constants.MetatileBehavior) bool {
	return mb == constants.MBTallGrass || mb == constants.MBLongGrass || mb == constants.MBCyclingRoadPullDownGrass
}

func MetatileBehaviorIsSandOrDeepSand(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSand || mb == constants.MBDeepSand
}

func MetatileBehaviorIsDeepSand(mb constants.MetatileBehavior) bool {
	return mb == constants.MBDeepSand
}

func MetatileBehaviorIsReflective(mb constants.MetatileBehavior) bool {
	switch mb {
	case constants.MBPondWater,
		constants.MBPuddle,
		constants.MBUnusedSootopolisDeepWater2,
		constants.MBIce,
		constants.MBSootopolisDeepWater,
		constants.MBReflectionUnderBridge:
		return true
	default:
		return false
	}
}

func MetatileBehaviorIsIce(mb constants.MetatileBehavior) bool { return mb == constants.MBIce }
func MetatileBehaviorIsWarpDoor(mb constants.MetatileBehavior) bool {
	return mb == constants.MBAnimatedDoor
}

func MetatileBehaviorIsDoor(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPetalburgGymDoor || mb == constants.MBAnimatedDoor
}

func MetatileBehaviorIsEscalator(mb constants.MetatileBehavior) bool {
	return mb == constants.MBUpEscalator || mb == constants.MBDownEscalator
}

func MetatileBehaviorIsLadder(mb constants.MetatileBehavior) bool { return mb == constants.MBLadder }

func MetatileBehaviorIsNonAnimDoor(mb constants.MetatileBehavior) bool {
	return mb == constants.MBNonAnimatedDoor || mb == constants.MBWaterDoor || mb == constants.MBDeepSouthWarp
}

func MetatileBehaviorIsDeepSouthWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBDeepSouthWarp
}

func MetatileBehaviorIsSurfableWaterOrUnderwater(mb constants.MetatileBehavior) bool {
	return (tileAttr(mb) & tileFlagSurfable) != 0
}

func MetatileBehaviorIsEastArrowWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBEastArrowWarp
}

func MetatileBehaviorIsWestArrowWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBWestArrowWarp
}

func MetatileBehaviorIsNorthArrowWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBNorthArrowWarp || mb == constants.MBStairsOutsideAbandonedShip
}

func MetatileBehaviorIsSouthArrowWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSouthArrowWarp || mb == constants.MBWaterSouthArrowWarp || mb == constants.MBShoalCaveEntrance
}

func MetatileBehaviorIsArrowWarp(mb constants.MetatileBehavior) bool {
	return MetatileBehaviorIsEastArrowWarp(mb) ||
		MetatileBehaviorIsWestArrowWarp(mb) ||
		MetatileBehaviorIsNorthArrowWarp(mb) ||
		MetatileBehaviorIsSouthArrowWarp(mb)
}

func MetatileBehaviorIsForcedMovementTile(mb constants.MetatileBehavior) bool {
	return (mb >= constants.MBWalkEast && mb <= constants.MBTrickHousePuzzle8Floor) ||
		(mb >= constants.MBEastwardCurrent && mb <= constants.MBSouthwardCurrent) ||
		mb == constants.MBMuddySlope ||
		mb == constants.MBCrackedFloor ||
		mb == constants.MBWaterfall ||
		mb == constants.MBIce ||
		mb == constants.MBSecretBaseJumpMat ||
		mb == constants.MBSecretBaseSpinMat ||
		mb == constants.MBSpinRight ||
		mb == constants.MBSpinLeft ||
		mb == constants.MBSpinUp ||
		mb == constants.MBSpinDown
}

func MetatileBehaviorIsIce2(mb constants.MetatileBehavior) bool { return mb == constants.MBIce }

func MetatileBehaviorIsTrickHouseSlipperyFloor(mb constants.MetatileBehavior) bool {
	return mb == constants.MBTrickHousePuzzle8Floor
}

func MetatileBehaviorIsUnused05(mb constants.MetatileBehavior) bool {
	return mb == constants.MBUnused05
}

func MetatileBehaviorIsWalkNorth(mb constants.MetatileBehavior) bool {
	return mb == constants.MBWalkNorth
}
func MetatileBehaviorIsWalkSouth(mb constants.MetatileBehavior) bool {
	return mb == constants.MBWalkSouth
}
func MetatileBehaviorIsWalkWest(mb constants.MetatileBehavior) bool {
	return mb == constants.MBWalkWest
}
func MetatileBehaviorIsWalkEast(mb constants.MetatileBehavior) bool {
	return mb == constants.MBWalkEast
}

func MetatileBehaviorIsNorthwardCurrent(mb constants.MetatileBehavior) bool {
	return mb == constants.MBNorthwardCurrent
}

func MetatileBehaviorIsSouthwardCurrent(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSouthwardCurrent
}

func MetatileBehaviorIsWestwardCurrent(mb constants.MetatileBehavior) bool {
	return mb == constants.MBWestwardCurrent
}

func MetatileBehaviorIsEastwardCurrent(mb constants.MetatileBehavior) bool {
	return mb == constants.MBEastwardCurrent
}

func MetatileBehaviorIsSlideNorth(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSlideNorth
}
func MetatileBehaviorIsSlideSouth(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSlideSouth
}
func MetatileBehaviorIsSlideWest(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSlideWest
}
func MetatileBehaviorIsSlideEast(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSlideEast
}

func MetatileBehaviorIsCounter(mb constants.MetatileBehavior) bool { return mb == constants.MBCounter }

func MetatileBehaviorIsPlayerFacingTVScreen(mb constants.MetatileBehavior, playerDir constants.Direction) bool {
	return playerDir == constants.DirNorth && mb == constants.MBTelevision
}

func MetatileBehaviorIsPC(mb constants.MetatileBehavior) bool { return mb == constants.MBPC }

func MetatileBehaviorIsCableBoxResults1(mb constants.MetatileBehavior) bool {
	return mb == constants.MBCableBoxResults1
}

func MetatileBehaviorIsOpenSecretBaseDoor(mb constants.MetatileBehavior) bool {
	switch mb {
	case constants.MBSecretBaseSpotRedCaveOpen,
		constants.MBSecretBaseSpotBrownCaveOpen,
		constants.MBSecretBaseSpotYellowCaveOpen,
		constants.MBSecretBaseSpotTreeLeftOpen,
		constants.MBSecretBaseSpotShrubOpen,
		constants.MBSecretBaseSpotBlueCaveOpen,
		constants.MBSecretBaseSpotTreeRightOpen:
		return true
	default:
		return false
	}
}

func MetatileBehaviorIsSecretBaseCave(mb constants.MetatileBehavior) bool {
	switch mb {
	case constants.MBSecretBaseSpotRedCave,
		constants.MBSecretBaseSpotBrownCave,
		constants.MBSecretBaseSpotYellowCave,
		constants.MBSecretBaseSpotBlueCave:
		return true
	default:
		return false
	}
}

func MetatileBehaviorIsSecretBaseTree(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseSpotTreeLeft || mb == constants.MBSecretBaseSpotTreeRight
}

func MetatileBehaviorIsSecretBaseShrub(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseSpotShrub
}

func MetatileBehaviorIsSecretBasePC(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBasePC
}

func MetatileBehaviorIsRecordMixingSecretBasePC(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseRegisterPC
}

func MetatileBehaviorIsSecretBaseScenery1(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseScenery
}

func MetatileBehaviorIsSecretBaseTrainerSpot(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseTrainerSpot
}

func MetatileBehaviorIsSecretBaseImpassable(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseImpassable
}

func MetatileBehaviorIsSecretBaseDecorationBase(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseDecorationBase
}

func MetatileBehaviorIsSecretBasePoster(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBasePoster
}

func MetatileBehaviorIsNormal(mb constants.MetatileBehavior) bool { return mb == constants.MBNormal }

func MetatileBehaviorIsSecretBaseNorthWall(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseNorthWall
}

func MetatileBehaviorIsSecretBaseScenery2(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseScenery
}

func MetatileBehaviorHoldsSmallDecoration(mb constants.MetatileBehavior) bool {
	return mb == constants.MBHoldsSmallDecoration
}

func MetatileBehaviorHoldsLargeDecoration(mb constants.MetatileBehavior) bool {
	return mb == constants.MBHoldsLargeDecoration
}

func MetatileBehaviorIsSecretBaseHole(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseHole
}

func MetatileBehaviorIsSecretBaseBalloon(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseBalloon
}

func MetatileBehaviorIsSecretBaseBreakableDoor(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseBreakableDoor
}

func MetatileBehaviorIsSecretBaseSoundMat(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseSoundMat
}

func MetatileBehaviorIsSecretBaseGlitterMat(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseGlitterMat
}

func MetatileBehaviorIsSecretBaseSandOrnament(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseSandOrnament
}

func MetatileBehaviorIsSecretBaseShieldOrToyTV(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseTVShield
}

func MetatileBehaviorIsPlayerRoomPCOn(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPlayerRoomPCOn
}

func MetatileBehaviorHasRipples(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPondWater || mb == constants.MBPuddle || mb == constants.MBSootopolisDeepWater
}

func MetatileBehaviorIsPuddle(mb constants.MetatileBehavior) bool { return mb == constants.MBPuddle }

func MetatileBehaviorIsTallGrass(mb constants.MetatileBehavior) bool {
	return mb == constants.MBTallGrass || mb == constants.MBCyclingRoadPullDownGrass
}

func MetatileBehaviorIsLongGrass(mb constants.MetatileBehavior) bool {
	return mb == constants.MBLongGrass
}

func MetatileBehaviorIsBerryTreeSoil(mb constants.MetatileBehavior) bool {
	return mb == constants.MBBerryTreeSoil
}

func MetatileBehaviorIsAshGrass(mb constants.MetatileBehavior) bool {
	return mb == constants.MBAshgrass
}
func MetatileBehaviorIsFootprints(mb constants.MetatileBehavior) bool {
	return mb == constants.MBFootprints
}

func MetatileBehaviorIsBridgeOverWater(mb constants.MetatileBehavior) bool {
	switch mb {
	case constants.MBBridgeOverOcean,
		constants.MBBridgeOverPondLow,
		constants.MBBridgeOverPondMed,
		constants.MBBridgeOverPondHigh,
		constants.MBBridgeOverPondHighEdge1,
		constants.MBBridgeOverPondHighEdge2,
		constants.MBUnusedBridge,
		constants.MBBikeBridgeOverBarrier:
		return true
	default:
		return false
	}
}

// MetatileBehaviorGetBridgeType devuelve el tipo de puente asociado al metatile (PBH: MetatileBehavior_GetBridgeType).
func MetatileBehaviorGetBridgeType(mb constants.MetatileBehavior) BridgeType {
	if mb >= constants.MBBridgeOverOcean && mb <= constants.MBBridgeOverPondHigh {
		return BridgeType(mb - constants.MBBridgeOverOcean)
	}
	if mb >= constants.MBBridgeOverPondMedEdge1 && mb <= constants.MBBridgeOverPondMedEdge2 {
		return BridgeTypePondMed
	}
	if mb >= constants.MBBridgeOverPondHighEdge1 && mb <= constants.MBBridgeOverPondHighEdge2 {
		return BridgeTypePondHigh
	}
	return BridgeTypeOcean
}

func MetatileBehaviorIsBridgeOverWaterNoEdge(mb constants.MetatileBehavior) bool {
	return mb >= constants.MBBridgeOverOcean && mb <= constants.MBBridgeOverPondHigh
}

func MetatileBehaviorIsLandWildEncounter(mb constants.MetatileBehavior) bool {
	return !MetatileBehaviorIsSurfableWaterOrUnderwater(mb) && MetatileBehaviorIsEncounterTile(mb)
}

func MetatileBehaviorIsWaterWildEncounter(mb constants.MetatileBehavior) bool {
	return MetatileBehaviorIsSurfableWaterOrUnderwater(mb) && MetatileBehaviorIsEncounterTile(mb)
}

func MetatileBehaviorIsIndoorEncounter(mb constants.MetatileBehavior) bool {
	return mb == constants.MBIndoorEncounter
}

func MetatileBehaviorIsMountain(mb constants.MetatileBehavior) bool {
	return mb == constants.MBMountainTop
}

func MetatileBehaviorIsDiveable(mb constants.MetatileBehavior) bool {
	return mb == constants.MBInteriorDeepWater || mb == constants.MBDeepWater || mb == constants.MBSootopolisDeepWater
}

// MetatileBehaviorIsUnableToEmerge incluye el fix BUGFIX de PBH para MBWaterDoor.
func MetatileBehaviorIsUnableToEmerge(mb constants.MetatileBehavior) bool {
	return mb == constants.MBNoSurfacing || mb == constants.MBSeaweedNoSurfacing || mb == constants.MBWaterDoor
}

func MetatileBehaviorIsShallowFlowingWater(mb constants.MetatileBehavior) bool {
	return mb == constants.MBShallowWater || mb == constants.MBStairsOutsideAbandonedShip || mb == constants.MBShoalCaveEntrance
}

func MetatileBehaviorIsThinIce(mb constants.MetatileBehavior) bool { return mb == constants.MBThinIce }
func MetatileBehaviorIsCrackedIce(mb constants.MetatileBehavior) bool {
	return mb == constants.MBCrackedIce
}

func MetatileBehaviorIsDeepOrOceanWater(mb constants.MetatileBehavior) bool {
	return mb == constants.MBOceanWater || mb == constants.MBInteriorDeepWater || mb == constants.MBDeepWater
}

func MetatileBehaviorIsUnusedSootopolisWater(mb constants.MetatileBehavior) bool {
	return mb == constants.MBUnusedSootopolisDeepWater || mb == constants.MBUnusedSootopolisDeepWater2
}

func MetatileBehaviorIsSurfableAndNotWaterfall(mb constants.MetatileBehavior) bool {
	return MetatileBehaviorIsSurfableWaterOrUnderwater(mb) && !MetatileBehaviorIsWaterfall(mb)
}

func MetatileBehaviorIsEastBlocked(mb constants.MetatileBehavior) bool {
	switch mb {
	case constants.MBImpassableEast,
		constants.MBImpassableNortheast,
		constants.MBImpassableSoutheast,
		constants.MBImpassableWestAndEast,
		constants.MBSecretBaseBreakableDoor:
		return true
	default:
		return false
	}
}

func MetatileBehaviorIsWestBlocked(mb constants.MetatileBehavior) bool {
	switch mb {
	case constants.MBImpassableWest,
		constants.MBImpassableNorthwest,
		constants.MBImpassableSouthwest,
		constants.MBImpassableWestAndEast,
		constants.MBSecretBaseBreakableDoor:
		return true
	default:
		return false
	}
}

func MetatileBehaviorIsNorthBlocked(mb constants.MetatileBehavior) bool {
	switch mb {
	case constants.MBImpassableNorth,
		constants.MBImpassableNortheast,
		constants.MBImpassableNorthwest,
		constants.MBImpassableSouthAndNorth:
		return true
	default:
		return false
	}
}

func MetatileBehaviorIsSouthBlocked(mb constants.MetatileBehavior) bool {
	switch mb {
	case constants.MBImpassableSouth,
		constants.MBImpassableSoutheast,
		constants.MBImpassableSouthwest,
		constants.MBImpassableSouthAndNorth:
		return true
	default:
		return false
	}
}

func MetatileBehaviorIsShortGrass(mb constants.MetatileBehavior) bool {
	return mb == constants.MBShortGrass
}
func MetatileBehaviorIsHotSprings(mb constants.MetatileBehavior) bool {
	return mb == constants.MBHotSprings
}
func MetatileBehaviorIsWaterfall(mb constants.MetatileBehavior) bool {
	return mb == constants.MBWaterfall
}

func MetatileBehaviorIsFortreeBridge(mb constants.MetatileBehavior) bool {
	return mb == constants.MBFortreeBridge
}

func MetatileBehaviorIsPacifidlogVerticalLogTop(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPacifidlogVerticalLogTop
}

func MetatileBehaviorIsPacifidlogVerticalLogBottom(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPacifidlogVerticalLogBottom
}

func MetatileBehaviorIsPacifidlogHorizontalLogLeft(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPacifidlogHorizontalLogLeft
}

func MetatileBehaviorIsPacifidlogHorizontalLogRight(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPacifidlogHorizontalLogRight
}

func MetatileBehaviorIsPacifidlogLog(mb constants.MetatileBehavior) bool {
	switch mb {
	case constants.MBPacifidlogVerticalLogTop,
		constants.MBPacifidlogVerticalLogBottom,
		constants.MBPacifidlogHorizontalLogLeft,
		constants.MBPacifidlogHorizontalLogRight:
		return true
	default:
		return false
	}
}

func MetatileBehaviorIsTrickHousePuzzleDoor(mb constants.MetatileBehavior) bool {
	return mb == constants.MBTrickHousePuzzleDoor
}

func MetatileBehaviorIsRegionMap(mb constants.MetatileBehavior) bool {
	return mb == constants.MBRegionMap
}

func MetatileBehaviorIsClosedSootopolisDoor(mb constants.MetatileBehavior) bool {
	return mb == constants.MBClosedSootopolisDoor
}

func MetatileBehaviorIsSkyPillarClosedDoor(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSkyPillarClosedDoor
}

func MetatileBehaviorIsRoulette(mb constants.MetatileBehavior) bool {
	return mb == constants.MBRoulette
}

func MetatileBehaviorIsPokeblockFeeder(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPokeblockFeeder
}

func MetatileBehaviorIsSecretBaseJumpMat(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseJumpMat
}

func MetatileBehaviorIsSecretBaseSpinMat(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSecretBaseSpinMat
}

func MetatileBehaviorIsLavaridgeB1FWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBLavaridgeGymB1FWarp
}

func MetatileBehaviorIsLavaridge1FWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBLavaridgeGym1FWarp
}

func MetatileBehaviorIsAquaHideoutWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBAquaHideoutWarp
}

func MetatileBehaviorIsUnionRoomWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBBridgeOverOcean
}

func MetatileBehaviorIsMossdeepGymWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBMossdeepGymWarp
}

func MetatileBehaviorIsSurfableFishableWater(mb constants.MetatileBehavior) bool {
	switch mb {
	case constants.MBPondWater,
		constants.MBOceanWater,
		constants.MBInteriorDeepWater,
		constants.MBDeepWater,
		constants.MBSootopolisDeepWater,
		constants.MBEastwardCurrent,
		constants.MBWestwardCurrent,
		constants.MBNorthwardCurrent,
		constants.MBSouthwardCurrent:
		return true
	default:
		return false
	}
}

func MetatileBehaviorIsFastWater(mb constants.MetatileBehavior) bool {
	return mb == constants.MBFastWater
}
func MetatileBehaviorIsMtPyreHole(mb constants.MetatileBehavior) bool {
	return mb == constants.MBMtPyreHole
}

func MetatileBehaviorIsCrackedFloorHole(mb constants.MetatileBehavior) bool {
	return mb == constants.MBCrackedFloorHole
}

func MetatileBehaviorIsCrackedFloor(mb constants.MetatileBehavior) bool {
	return mb == constants.MBCrackedFloor
}

func MetatileBehaviorIsCyclingRoadPullDownTile(mb constants.MetatileBehavior) bool {
	return mb == constants.MBCyclingRoadPullDown || mb == constants.MBCyclingRoadPullDownGrass
}

func MetatileBehaviorIsCyclingRoadPullDownTileGrass(mb constants.MetatileBehavior) bool {
	return mb == constants.MBCyclingRoadPullDownGrass
}

func MetatileBehaviorIsMuddySlope(mb constants.MetatileBehavior) bool {
	return mb == constants.MBMuddySlope
}
func MetatileBehaviorIsBumpySlope(mb constants.MetatileBehavior) bool {
	return mb == constants.MBBumpySlope
}

func MetatileBehaviorIsIsolatedVerticalRail(mb constants.MetatileBehavior) bool {
	return mb == constants.MBIsolatedVerticalRail
}

func MetatileBehaviorIsIsolatedHorizontalRail(mb constants.MetatileBehavior) bool {
	return mb == constants.MBIsolatedHorizontalRail
}

func MetatileBehaviorIsVerticalRail(mb constants.MetatileBehavior) bool {
	return mb == constants.MBVerticalRail
}

func MetatileBehaviorIsHorizontalRail(mb constants.MetatileBehavior) bool {
	return mb == constants.MBHorizontalRail
}

func MetatileBehaviorIsSeaweed(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSeaweed || mb == constants.MBSeaweedNoSurfacing
}

func MetatileBehaviorIsRunningDisallowed(mb constants.MetatileBehavior) bool {
	return mb == constants.MBNoRunning ||
		mb == constants.MBLongGrass ||
		mb == constants.MBHotSprings ||
		MetatileBehaviorIsPacifidlogLog(mb)
}

func MetatileBehaviorIsCuttableGrass(mb constants.MetatileBehavior) bool {
	return mb == constants.MBTallGrass ||
		mb == constants.MBLongGrass ||
		mb == constants.MBAshgrass ||
		mb == constants.MBLongGrassSouthEdge
}

func MetatileBehaviorIsRunningShoesManual(mb constants.MetatileBehavior) bool {
	return mb == constants.MBRunningShoesInstruction
}

func MetatileBehaviorIsPictureBookShelf(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPictureBookShelf
}

func MetatileBehaviorIsBookShelf(mb constants.MetatileBehavior) bool {
	return mb == constants.MBBookshelf
}

func MetatileBehaviorIsPokeCenterBookShelf(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPokemonCenterBookshelf
}

func MetatileBehaviorIsVase(mb constants.MetatileBehavior) bool { return mb == constants.MBVase }
func MetatileBehaviorIsTrashCan(mb constants.MetatileBehavior) bool {
	return mb == constants.MBTrashCan
}
func MetatileBehaviorIsShopShelf(mb constants.MetatileBehavior) bool {
	return mb == constants.MBShopShelf
}
func MetatileBehaviorIsBlueprint(mb constants.MetatileBehavior) bool {
	return mb == constants.MBBlueprint
}

func MetatileBehaviorIsBattlePyramidWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBBattlePyramidWarp
}

func MetatileBehaviorIsPlayerFacingWirelessBoxResults(mb constants.MetatileBehavior, playerDir constants.Direction) bool {
	return playerDir == constants.DirNorth && mb == constants.MBWirelessBoxResults
}

func MetatileBehaviorIsCableBoxResults2(mb constants.MetatileBehavior, playerDir constants.Direction) bool {
	return playerDir == constants.DirNorth && mb == constants.MBCableBoxResults2
}

func MetatileBehaviorIsQuestionnaire(mb constants.MetatileBehavior) bool {
	return mb == constants.MBQuestionnaire
}

func MetatileBehaviorIsLongGrassDuplicate(mb constants.MetatileBehavior) bool {
	return mb == constants.MBLongGrass
}

func MetatileBehaviorIsLongGrassSouthEdge(mb constants.MetatileBehavior) bool {
	return mb == constants.MBLongGrassSouthEdge
}

func MetatileBehaviorIsTrainerHillTimer(mb constants.MetatileBehavior) bool {
	return mb == constants.MBTrainerHillTimer
}

func MetatileBehaviorIsDirectionalUpRightStairWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBUpRightStairWarp
}

func MetatileBehaviorIsDirectionalUpLeftStairWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBUpLeftStairWarp
}

func MetatileBehaviorIsDirectionalDownRightStairWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBDownRightStairWarp
}

func MetatileBehaviorIsDirectionalDownLeftStairWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBDownLeftStairWarp
}

func MetatileBehaviorIsDirectionalStairWarp(mb constants.MetatileBehavior) bool {
	return mb == constants.MBUpRightStairWarp ||
		mb == constants.MBUpLeftStairWarp ||
		mb == constants.MBDownRightStairWarp ||
		mb == constants.MBDownLeftStairWarp
}

func MetatileBehaviorIsSignpost(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSignpost
}

func MetatileBehaviorIsPokemonCenterSign(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPokemonCenterSign
}

func MetatileBehaviorIsPokeMartSign(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPokemartSign
}

func MetatileBehaviorIsSidewaysStairsRightSide(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSidewaysStairsRightSide || mb == constants.MBSidewaysStairsRightSideBottom
}

func MetatileBehaviorIsSidewaysStairsLeftSide(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSidewaysStairsLeftSide || mb == constants.MBSidewaysStairsLeftSideBottom
}

func MetatileBehaviorIsSidewaysStairsRightSideTop(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSidewaysStairsRightSideTop
}

func MetatileBehaviorIsSidewaysStairsLeftSideTop(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSidewaysStairsLeftSideTop
}

func MetatileBehaviorIsSidewaysStairsRightSideBottom(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSidewaysStairsRightSideBottom
}

func MetatileBehaviorIsSidewaysStairsLeftSideBottom(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSidewaysStairsLeftSideBottom
}

func MetatileBehaviorIsSidewaysStairsRightSideAny(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSidewaysStairsRightSide ||
		mb == constants.MBSidewaysStairsRightSideBottom ||
		mb == constants.MBSidewaysStairsRightSideTop
}

func MetatileBehaviorIsSidewaysStairsLeftSideAny(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSidewaysStairsLeftSide ||
		mb == constants.MBSidewaysStairsLeftSideBottom ||
		mb == constants.MBSidewaysStairsLeftSideTop
}

func MetatileBehaviorIsRockStairs(mb constants.MetatileBehavior) bool {
	return mb == constants.MBRockStairs
}

func MetatileBehaviorIsRockClimbable(mb constants.MetatileBehavior) bool {
	return mb == constants.MBRockClimb
}

func MetatileBehaviorIsHeadbuttTree(mb constants.MetatileBehavior) bool {
	return mb == constants.MBHeadbutt
}

func MetatileBehaviorIsSpinRight(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSpinRight
}
func MetatileBehaviorIsSpinLeft(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSpinLeft
}
func MetatileBehaviorIsSpinUp(mb constants.MetatileBehavior) bool { return mb == constants.MBSpinUp }
func MetatileBehaviorIsSpinDown(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSpinDown
}

func MetatileBehaviorIsStopSpinning(mb constants.MetatileBehavior) bool {
	return mb == constants.MBStopSpinning
}

func MetatileBehaviorIsSpinTile(mb constants.MetatileBehavior) bool {
	return mb == constants.MBSpinRight ||
		mb == constants.MBSpinLeft ||
		mb == constants.MBSpinUp ||
		mb == constants.MBSpinDown
}

func MetatileBehaviorIsCabinet(mb constants.MetatileBehavior) bool { return mb == constants.MBCabinet }
func MetatileBehaviorIsKitchen(mb constants.MetatileBehavior) bool { return mb == constants.MBKitchen }
func MetatileBehaviorIsDresser(mb constants.MetatileBehavior) bool { return mb == constants.MBDresser }
func MetatileBehaviorIsSnacks(mb constants.MetatileBehavior) bool  { return mb == constants.MBSnacks }

func MetatileBehaviorIsPlayerFacingCableClubWirelessMonitor(mb constants.MetatileBehavior, playerDir constants.Direction) bool {
	return playerDir == constants.DirNorth && mb == constants.MBCableClubWirelessMonitor
}

func MetatileBehaviorIsPlayerFacingBattleRecords(mb constants.MetatileBehavior, playerDir constants.Direction) bool {
	return playerDir == constants.DirNorth && mb == constants.MBBattleRecords
}

func MetatileBehaviorIsIndigoPlateauSign1(mb constants.MetatileBehavior) bool {
	return mb == constants.MBIndigoPlateauSign1
}

func MetatileBehaviorIsIndigoPlateauSign2(mb constants.MetatileBehavior) bool {
	return mb == constants.MBIndigoPlateauSign2
}

func MetatileBehaviorIsFood(mb constants.MetatileBehavior) bool { return mb == constants.MBFood }
func MetatileBehaviorIsBlueprints(mb constants.MetatileBehavior) bool {
	return mb == constants.MBBlueprints
}
func MetatileBehaviorIsPainting(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPainting
}

func MetatileBehaviorIsPowerPlantMachine(mb constants.MetatileBehavior) bool {
	return mb == constants.MBPowerPlantMachine
}

func MetatileBehaviorIsTelephone(mb constants.MetatileBehavior) bool {
	return mb == constants.MBTelephone
}
func MetatileBehaviorIsComputer(mb constants.MetatileBehavior) bool {
	return mb == constants.MBComputer
}

func MetatileBehaviorIsAdvertisingPoster(mb constants.MetatileBehavior) bool {
	return mb == constants.MBAdvertisingPoster
}

func MetatileBehaviorIsTastyFood(mb constants.MetatileBehavior) bool {
	return mb == constants.MBFoodSmellsTasty
}

func MetatileBehaviorIsCup(mb constants.MetatileBehavior) bool { return mb == constants.MBCup }

func MetatileBehaviorIsBlinkingLights(mb constants.MetatileBehavior) bool {
	return mb == constants.MBBlinkingLights
}

func MetatileBehaviorIsNeatlyLinedUpTools(mb constants.MetatileBehavior) bool {
	return mb == constants.MBNeatlyLinedUpTools
}

func MetatileBehaviorIsImpressiveMachine(mb constants.MetatileBehavior) bool {
	return mb == constants.MBImpressiveMachine
}

func MetatileBehaviorIsVideoGame(mb constants.MetatileBehavior) bool {
	return mb == constants.MBVideoGame
}
func MetatileBehaviorIsBurglary(mb constants.MetatileBehavior) bool {
	return mb == constants.MBBurglary
}

func MetatileBehaviorIsTrainerTowerMonitor(mb constants.MetatileBehavior) bool {
	return mb == constants.MBTrainerTowerMonitor
}
