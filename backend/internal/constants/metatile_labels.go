// PBH Ref: include/constants/metatile_labels.h
package constants

// MetatileID identifica un metatile específico dentro de un tileset para mutaciones de mapa (setmetatile, puzzles, bases secretas).
type MetatileID uint16

const (
	// gTileset_BattleArena
	MetatileBattleArenaDoor MetatileID = 0x21B

	// gTileset_BattleDome
	MetatileBattleDomeDoorCorridor MetatileID = 0x25E
	MetatileBattleDomeDoorLobby MetatileID = 0x209
	MetatileBattleDomeDoorPreBattleRoom MetatileID = 0x20A

	// gTileset_BattleFrontier
	MetatileBattleFrontierCorridorOpenDoorBottom MetatileID = 0x20F
	MetatileBattleFrontierCorridorOpenDoorTop MetatileID = 0x207
	MetatileBattleFrontierDoorElevator MetatileID = 0x20E
	MetatileBattleFrontierDoorMultiCorridor MetatileID = 0x2AD
	MetatileBattleFrontierElevatorBottom0 MetatileID = 0x339
	MetatileBattleFrontierElevatorBottom1 MetatileID = 0x33A
	MetatileBattleFrontierElevatorBottom2 MetatileID = 0x33B
	MetatileBattleFrontierElevatorMid0 MetatileID = 0x331
	MetatileBattleFrontierElevatorMid1 MetatileID = 0x332
	MetatileBattleFrontierElevatorMid2 MetatileID = 0x333
	MetatileBattleFrontierElevatorTop0 MetatileID = 0x329
	MetatileBattleFrontierElevatorTop1 MetatileID = 0x32A
	MetatileBattleFrontierElevatorTop2 MetatileID = 0x32B

	// gTileset_BattleFrontierOutsideEast
	MetatileBattleFrontierOutsideEastDoor MetatileID = 0x3FC
	MetatileBattleFrontierOutsideEastDoorBattleArena MetatileID = 0x291
	MetatileBattleFrontierOutsideEastDoorBattleTower MetatileID = 0x329
	MetatileBattleFrontierOutsideEastDoorSliding MetatileID = 0x396

	// gTileset_BattleFrontierOutsideWest
	MetatileBattleFrontierOutsideWestDoor MetatileID = 0x3FC
	MetatileBattleFrontierOutsideWestDoorBattleDome MetatileID = 0x28A
	MetatileBattleFrontierOutsideWestDoorBattleFactory MetatileID = 0x263
	MetatileBattleFrontierOutsideWestDoorSliding MetatileID = 0x396

	// gTileset_BattlePalace
	MetatileBattlePalaceDoor MetatileID = 0x219

	// gTileset_BattlePike
	MetatileBattlePikeCurtainFramesStart MetatileID = 0x201
	MetatileBattlePikeCurtainStage0Tile0 MetatileID = 0x24A
	MetatileBattlePikeCurtainStage0Tile1 MetatileID = 0x251
	MetatileBattlePikeCurtainStage0Tile2 MetatileID = 0x252
	MetatileBattlePikeCurtainStage0Tile3 MetatileID = 0x253
	MetatileBattlePikeCurtainStage0Tile4 MetatileID = 0x259
	MetatileBattlePikeCurtainStage0Tile5 MetatileID = 0x25A
	MetatileBattlePikeCurtainStage0Tile6 MetatileID = 0x25B
	MetatileBattlePikeCurtainStage1Tile0 MetatileID = 0x22A
	MetatileBattlePikeCurtainStage1Tile1 MetatileID = 0x231
	MetatileBattlePikeCurtainStage1Tile2 MetatileID = 0x232
	MetatileBattlePikeCurtainStage1Tile3 MetatileID = 0x233
	MetatileBattlePikeCurtainStage1Tile4 MetatileID = 0x239
	MetatileBattlePikeCurtainStage1Tile5 MetatileID = 0x23A
	MetatileBattlePikeCurtainStage1Tile6 MetatileID = 0x23B
	MetatileBattlePikeCurtainStage2Tile0 MetatileID = 0x20A
	MetatileBattlePikeCurtainStage2Tile1 MetatileID = 0x211
	MetatileBattlePikeCurtainStage2Tile2 MetatileID = 0x212
	MetatileBattlePikeCurtainStage2Tile3 MetatileID = 0x213
	MetatileBattlePikeCurtainStage2Tile4 MetatileID = 0x219
	MetatileBattlePikeCurtainStage2Tile5 MetatileID = 0x21A
	MetatileBattlePikeCurtainStage2Tile6 MetatileID = 0x21B
	MetatileBattlePikeCurtainStage3Tile0 MetatileID = 0x2AB
	MetatileBattlePikeCurtainStage3Tile1 MetatileID = 0x2B2
	MetatileBattlePikeCurtainStage3Tile2 MetatileID = 0x2B3
	MetatileBattlePikeCurtainStage3Tile3 MetatileID = 0x2B4
	MetatileBattlePikeCurtainStage3Tile4 MetatileID = 0x2BA
	MetatileBattlePikeCurtainStage3Tile5 MetatileID = 0x2BB
	MetatileBattlePikeCurtainStage3Tile6 MetatileID = 0x2BC

	// gTileset_BattlePyramid
	MetatileBattlePyramidExit MetatileID = 0x28E
	MetatileBattlePyramidFloor MetatileID = 0x28D

	// gTileset_BattleTent
	MetatileBattleTentDoor MetatileID = 0x26B

	// gTileset_BikeShop
	MetatileBikeShopBarrierBlueBottom MetatileID = 0x2CF
	MetatileBikeShopBarrierBlueBottomMid MetatileID = 0x2C7
	MetatileBikeShopBarrierBlueTop MetatileID = 0x2B7
	MetatileBikeShopBarrierBlueTopMid MetatileID = 0x2BF
	MetatileBikeShopBarrierGreenBottom MetatileID = 0x2CE
	MetatileBikeShopBarrierGreenBottomMid MetatileID = 0x2C6
	MetatileBikeShopBarrierGreenTop MetatileID = 0x2B6
	MetatileBikeShopBarrierGreenTopMid MetatileID = 0x2BE
	MetatileBikeShopBarrierHiddenBottom MetatileID = 0x271
	MetatileBikeShopBarrierHiddenTop MetatileID = 0x269
	MetatileBikeShopButtonBlue MetatileID = 0x236
	MetatileBikeShopButtonGreen MetatileID = 0x22E
	MetatileBikeShopButtonPressed MetatileID = 0x24F
	MetatileBikeShopFloorShadowTop MetatileID = 0x26D
	MetatileBikeShopGeneratorOffTile0 MetatileID = 0x2F0
	MetatileBikeShopGeneratorOffTile1 MetatileID = 0x2F1
	MetatileBikeShopGeneratorOffTile2 MetatileID = 0x2F2
	MetatileBikeShopGeneratorOffTile3 MetatileID = 0x2F3
	MetatileBikeShopGeneratorOffTile4 MetatileID = 0x2F4
	MetatileBikeShopGeneratorOffTile5 MetatileID = 0x2F5
	MetatileBikeShopGeneratorOffTile6 MetatileID = 0x2F6
	MetatileBikeShopGeneratorOffTile7 MetatileID = 0x2F7
	MetatileBikeShopWallEdgeTop MetatileID = 0x281

	// gTileset_BrendansMaysHouse
	MetatileBrendansMaysHouseBookOnTable MetatileID = 0x293
	MetatileBrendansMaysHouseBrendanPCOff MetatileID = 0x25A
	MetatileBrendansMaysHouseBrendanPCOn MetatileID = 0x27F
	MetatileBrendansMaysHouseMayPCOff MetatileID = 0x259
	MetatileBrendansMaysHouseMayPCOn MetatileID = 0x27E
	MetatileBrendansMaysHouseMovingBoxClosed MetatileID = 0x268
	MetatileBrendansMaysHouseMovingBoxOpen MetatileID = 0x270

	// gTileset_Building
	MetatileBuildingPCOff MetatileID = 0x004
	MetatileBuildingPCOn MetatileID = 0x005
	MetatileBuildingTVOff MetatileID = 0x002
	MetatileBuildingTVOn MetatileID = 0x003

	// gTileset_BuildingFrlg
	MetatileBuildingFrlgPCOff MetatileID = 0x062
	MetatileBuildingFrlgPCOn MetatileID = 0x063

	// gTileset_Cave
	MetatileCaveCrackedFloor MetatileID = 0x22F
	MetatileCaveCrackedFloorHole MetatileID = 0x206
	MetatileCaveEntranceCover MetatileID = 0x229
	MetatileCaveFloorLedgeBottom MetatileID = 0x2E1
	MetatileCaveFloorLedgeTop MetatileID = 0x2D1
	MetatileCaveRockBarrierBottom MetatileID = 0x317
	MetatileCaveRockBarrierTop MetatileID = 0x307
	MetatileCaveSealedChamberBrailleMid MetatileID = 0x235
	MetatileCaveSealedChamberEntranceBottomLeft MetatileID = 0x232
	MetatileCaveSealedChamberEntranceBottomMid MetatileID = 0x233
	MetatileCaveSealedChamberEntranceBottomRight MetatileID = 0x234
	MetatileCaveSealedChamberEntranceTopLeft MetatileID = 0x22A
	MetatileCaveSealedChamberEntranceTopMid MetatileID = 0x22B
	MetatileCaveSealedChamberEntranceTopRight MetatileID = 0x22C
	MetatileCaveShoalCaveBlueStoneLarge MetatileID = 0x359
	MetatileCaveShoalCaveBlueStoneSmall MetatileID = 0x35B
	MetatileCaveShoalCaveDirtPileLarge MetatileID = 0x358
	MetatileCaveShoalCaveDirtPileSmall MetatileID = 0x35A

	// gTileset_CeladonCity
	MetatileCeladonCityCyclingRoadGrass MetatileID = 0x352
	MetatileCeladonCityCyclingRoadMowed MetatileID = 0x33E
	MetatileCeladonCityDeptStoreDoor MetatileID = 0x294

	// gTileset_CeruleanCity
	MetatileCeruleanCityDoor MetatileID = 0x298

	// gTileset_CinnabarGym
	MetatileCinnabarGymFloor MetatileID = 0x281
	MetatileCinnabarGymFloorShadeDiagonal MetatileID = 0x282
	MetatileCinnabarGymFloorShadeFull MetatileID = 0x289
	MetatileCinnabarGymFloorWallLeftCorner MetatileID = 0x2C7
	MetatileCinnabarGymFloorWallLeftEdge MetatileID = 0x2CF
	MetatileCinnabarGymFloorWallRightCorner MetatileID = 0x2C6
	MetatileCinnabarGymFloorWallRightEdge MetatileID = 0x2CE
	MetatileCinnabarGymWallRetractedBarrier MetatileID = 0x2D1

	// gTileset_CinnabarIsland
	MetatileCinnabarIslandLabDoor MetatileID = 0x2AD

	// gTileset_Contest
	MetatileContestCounterFlapBottom MetatileID = 0x2D9
	MetatileContestCounterFlapTop MetatileID = 0x2D1
	MetatileContestFloorShadow MetatileID = 0x261
	MetatileContestWallShadow MetatileID = 0x221

	// gTileset_DepartmentStore
	MetatileDepartmentStoreElevatorDoor MetatileID = 0x28D

	// gTileset_Dewford
	MetatileDewfordDoor MetatileID = 0x225
	MetatileDewfordDoorBattleTower MetatileID = 0x25D

	// gTileset_EliteFour
	MetatileEliteFourEntryDoorClosedBottom MetatileID = 0x20E
	MetatileEliteFourEntryDoorClosedTop MetatileID = 0x206
	MetatileEliteFourLeftSpotlightOff MetatileID = 0x2DD
	MetatileEliteFourOpenDoorChampionFrame MetatileID = 0x346
	MetatileEliteFourOpenDoorChampionOpening MetatileID = 0x347
	MetatileEliteFourOpenDoorFrame MetatileID = 0x344
	MetatileEliteFourOpenDoorOpening MetatileID = 0x345
	MetatileEliteFourRightSpotlightOff MetatileID = 0x2DE

	// gTileset_EverGrande
	MetatileEverGrandeDoorPokemonLeague MetatileID = 0x21D

	// gTileset_Facility
	MetatileFacilityDataPad MetatileID = 0x3E4
	MetatileFacilityNewMauvilleDoorClosedTile0 MetatileID = 0x314
	MetatileFacilityNewMauvilleDoorClosedTile1 MetatileID = 0x315
	MetatileFacilityNewMauvilleDoorClosedTile2 MetatileID = 0x316
	MetatileFacilityNewMauvilleDoorClosedTile3 MetatileID = 0x31C
	MetatileFacilityNewMauvilleDoorClosedTile4 MetatileID = 0x31D
	MetatileFacilityNewMauvilleDoorClosedTile5 MetatileID = 0x31E
	MetatileFacilityNewMauvilleDoorOpenTile0 MetatileID = 0x2C3
	MetatileFacilityNewMauvilleDoorOpenTile1 MetatileID = 0x2C4
	MetatileFacilityNewMauvilleDoorOpenTile2 MetatileID = 0x2C5
	MetatileFacilityNewMauvilleDoorOpenTile3 MetatileID = 0x2CB
	MetatileFacilityNewMauvilleDoorOpenTile4 MetatileID = 0x2CC
	MetatileFacilityNewMauvilleDoorOpenTile5 MetatileID = 0x2CD

	// gTileset_Fallarbor
	MetatileFallarborAshField MetatileID = 0x218
	MetatileFallarborAshGrass MetatileID = 0x20A
	MetatileFallarborBrownCaveEntranceBottom MetatileID = 0x261
	MetatileFallarborBrownCaveEntranceTop MetatileID = 0x259
	MetatileFallarborBrownCaveIndent MetatileID = 0x208
	MetatileFallarborBrownCaveOpen MetatileID = 0x210
	MetatileFallarborBrownRockWall MetatileID = 0x265
	MetatileFallarborDoorBattleTent MetatileID = 0x36C
	MetatileFallarborDoorDarkRoof MetatileID = 0x2F7
	MetatileFallarborDoorLightRoof MetatileID = 0x2A5
	MetatileFallarborNormalGrass MetatileID = 0x212
	MetatileFallarborRedCaveEntranceBottom MetatileID = 0x34F
	MetatileFallarborRedCaveEntranceTop MetatileID = 0x347
	MetatileFallarborRedRockWall MetatileID = 0x269

	// gTileset_Fortree
	MetatileFortreeBridgeOverGrassLowered MetatileID = 0x24F
	MetatileFortreeBridgeOverGrassRaised MetatileID = 0x24E
	MetatileFortreeBridgeOverTreesLowered MetatileID = 0x257
	MetatileFortreeBridgeOverTreesRaised MetatileID = 0x256
	MetatileFortreeLongGrassRoot MetatileID = 0x208
	MetatileFortreeSecretBaseLongGrassBottomLeft MetatileID = 0x281
	MetatileFortreeSecretBaseLongGrassBottomMid MetatileID = 0x282
	MetatileFortreeSecretBaseLongGrassBottomRight MetatileID = 0x283
	MetatileFortreeSecretBaseLongGrassTopLeft MetatileID = 0x279
	MetatileFortreeSecretBaseLongGrassTopMid MetatileID = 0x27A
	MetatileFortreeSecretBaseLongGrassTopRight MetatileID = 0x27B
	MetatileFortreeSecretBaseShrub MetatileID = 0x271
	MetatileFortreeSecretBaseShrubOpen MetatileID = 0x278
	MetatileFortreeWoodBridge1Bottom MetatileID = 0x29F
	MetatileFortreeWoodBridge1Top MetatileID = 0x297

	// gTileset_FuchsiaCity
	MetatileFuchsiaCityDoor MetatileID = 0x2BF
	MetatileFuchsiaCitySafariZoneDoor MetatileID = 0x2D2
	MetatileFuchsiaCitySafariZoneTreeTopLeftGrass MetatileID = 0x300
	MetatileFuchsiaCitySafariZoneTreeTopLeftMowed MetatileID = 0x310
	MetatileFuchsiaCitySafariZoneTreeTopMiddleGrass MetatileID = 0x301
	MetatileFuchsiaCitySafariZoneTreeTopMiddleMowed MetatileID = 0x311
	MetatileFuchsiaCitySafariZoneTreeTopRightGrass MetatileID = 0x302
	MetatileFuchsiaCitySafariZoneTreeTopRightMowed MetatileID = 0x312

	// gTileset_GameCorner
	MetatileGameCornerCheckeredFloorShadeLeft MetatileID = 0x2E1
	MetatileGameCornerCounterBarrier MetatileID = 0x2F7
	MetatileGameCornerFloorShadeFull MetatileID = 0x292
	MetatileGameCornerFloorStairsTop MetatileID = 0x29D
	MetatileGameCornerPurpleWallFloor MetatileID = 0x2CF
	MetatileGameCornerPurpleWallStairsTop MetatileID = 0x2A6
	MetatileGameCornerPurpleWallStairsBottom MetatileID = 0x2A7
	MetatileGameCornerStairsBottom MetatileID = 0x29F
	MetatileGameCornerStairsTop MetatileID = 0x29E

	// gTileset_General
	MetatileGeneralBlueCaveIndent MetatileID = 0x1B0
	MetatileGeneralBlueCaveOpen MetatileID = 0x1B1
	MetatileGeneralCalmWater MetatileID = 0x170
	MetatileGeneralCaveEntranceBottom MetatileID = 0x0A7
	MetatileGeneralCaveEntranceTop MetatileID = 0x09F
	MetatileGeneralDoor MetatileID = 0x021
	MetatileGeneralDoorContest MetatileID = 0x1DB
	MetatileGeneralDoorGym MetatileID = 0x1CD
	MetatileGeneralDoorPokeCenter MetatileID = 0x061
	MetatileGeneralDoorPokeMart MetatileID = 0x041
	MetatileGeneralGrass MetatileID = 0x001
	MetatileGeneralGrassTreeLeft MetatileID = 0x1CE
	MetatileGeneralGrassTreeRight MetatileID = 0x1CF
	MetatileGeneralGrassTreeUp MetatileID = 0x00E
	MetatileGeneralLongGrass MetatileID = 0x015
	MetatileGeneralMuddySlopeFrame0 MetatileID = 0x0E8
	MetatileGeneralMuddySlopeFrame1 MetatileID = 0x0E9
	MetatileGeneralMuddySlopeFrame2 MetatileID = 0x0EA
	MetatileGeneralMuddySlopeFrame3 MetatileID = 0x0EB
	MetatileGeneralRedCaveIndent MetatileID = 0x1A0
	MetatileGeneralRedCaveOpen MetatileID = 0x1A1
	MetatileGeneralReflectiveWater MetatileID = 0x0A1
	MetatileGeneralRockWallGrassBase MetatileID = 0x079
	MetatileGeneralRockWallRockBase MetatileID = 0x07C
	MetatileGeneralRockWallSandBase MetatileID = 0x091
	MetatileGeneralRoughDeepWater MetatileID = 0x14F
	MetatileGeneralRoughWater MetatileID = 0x14E
	MetatileGeneralSandPitCenter MetatileID = 0x121
	MetatileGeneralSecretBaseTreeLeft MetatileID = 0x026
	MetatileGeneralSecretBaseTreeRight MetatileID = 0x027
	MetatileGeneralSecretBaseVineLeft MetatileID = 0x036
	MetatileGeneralSecretBaseVineRight MetatileID = 0x037
	MetatileGeneralTallGrass MetatileID = 0x00D
	MetatileGeneralTallGrassTreeLeft MetatileID = 0x1C6
	MetatileGeneralTallGrassTreeRight MetatileID = 0x1C7
	MetatileGeneralTallGrassTreeUp MetatileID = 0x025
	MetatileGeneralYellowCaveIndent MetatileID = 0x1A8
	MetatileGeneralYellowCaveOpen MetatileID = 0x1A9

	// gTileset_GenericBuilding
	MetatileGenericBuildingTableEdge MetatileID = 0x2F1
	MetatileGenericBuildingTrickHouseDoorClosed MetatileID = 0x21B
	MetatileGenericBuildingTrickHouseStairsDown MetatileID = 0x219

	// gTileset_GenericBuilding1
	MetatileGenericBuilding1PlayersPCOff MetatileID = 0x28F
	MetatileGenericBuilding1PlayersPCOn MetatileID = 0x28A

	// gTileset_InsideOfTruck
	MetatileInsideOfTruckDoorClosedFloorBottom MetatileID = 0x21D
	MetatileInsideOfTruckDoorClosedFloorMid MetatileID = 0x215
	MetatileInsideOfTruckDoorClosedFloorTop MetatileID = 0x20D
	MetatileInsideOfTruckExitLightBottom MetatileID = 0x218
	MetatileInsideOfTruckExitLightMid MetatileID = 0x210
	MetatileInsideOfTruckExitLightTop MetatileID = 0x208

	// gTileset_InsideShip
	MetatileInsideShipDoorIndentLocked MetatileID = 0x234
	MetatileInsideShipDoorIndentUnlocked MetatileID = 0x21A
	MetatileInsideShipIntactDoorBottomInterior MetatileID = 0x297
	MetatileInsideShipIntactDoorBottomLocked MetatileID = 0x233
	MetatileInsideShipIntactDoorBottomUnlocked MetatileID = 0x22B

	// gTileset_Lavaridge
	MetatileLavaridgeAshGrass MetatileID = 0x207
	MetatileLavaridgeCaveEntranceBottom MetatileID = 0x25E
	MetatileLavaridgeCaveEntranceTop MetatileID = 0x256
	MetatileLavaridgeLavaField MetatileID = 0x271
	MetatileLavaridgeNormalGrass MetatileID = 0x206
	MetatileLavaridgeRockWall MetatileID = 0x274

	// gTileset_LavenderTown
	MetatileLavenderTownDoor MetatileID = 0x2A2

	// gTileset_Lilycove
	MetatileLilycoveDoor MetatileID = 0x246
	MetatileLilycoveDoorDeptStore MetatileID = 0x30C
	MetatileLilycoveDoorSafariZone MetatileID = 0x32D
	MetatileLilycoveDoorWooden MetatileID = 0x28E
	MetatileLilycoveWailmer0 MetatileID = 0x290
	MetatileLilycoveWailmer0Alt MetatileID = 0x298
	MetatileLilycoveWailmer1 MetatileID = 0x291
	MetatileLilycoveWailmer1Alt MetatileID = 0x299
	MetatileLilycoveWailmer2 MetatileID = 0x2A0
	MetatileLilycoveWailmer3 MetatileID = 0x2A1

	// gTileset_LilycoveMuseum
	MetatileLilycoveMuseumPainting0Left MetatileID = 0x25A
	MetatileLilycoveMuseumPainting0Right MetatileID = 0x25B
	MetatileLilycoveMuseumPainting1Left MetatileID = 0x25C
	MetatileLilycoveMuseumPainting1Right MetatileID = 0x25D
	MetatileLilycoveMuseumPainting2Left MetatileID = 0x25E
	MetatileLilycoveMuseumPainting2Right MetatileID = 0x25F
	MetatileLilycoveMuseumPainting3Left MetatileID = 0x260
	MetatileLilycoveMuseumPainting3Right MetatileID = 0x261
	MetatileLilycoveMuseumPainting4Left MetatileID = 0x262
	MetatileLilycoveMuseumPainting4Right MetatileID = 0x263

	// gTileset_Mart
	MetatileMartCounterMidBottom MetatileID = 0x2C0
	MetatileMartCounterMidTop MetatileID = 0x2BF

	// gTileset_Mauville
	MetatileMauvilleDeepSandBottomMid MetatileID = 0x259
	MetatileMauvilleDeepSandCenter MetatileID = 0x251
	MetatileMauvilleDoor MetatileID = 0x2AC
	MetatileMauvilleDoorBattleTent MetatileID = 0x3D4
	MetatileMauvilleDoorCyclingRoad MetatileID = 0x289
	MetatileMauvilleDoorVerdanturf MetatileID = 0x3A1
	MetatileMauvilleMirageTowerTile0 MetatileID = 0x3D8
	MetatileMauvilleMirageTowerTile1 MetatileID = 0x3D9
	MetatileMauvilleMirageTowerTile10 MetatileID = 0x3E4
	MetatileMauvilleMirageTowerTile11 MetatileID = 0x3E5
	MetatileMauvilleMirageTowerTile2 MetatileID = 0x3DA
	MetatileMauvilleMirageTowerTile3 MetatileID = 0x3E0
	MetatileMauvilleMirageTowerTile4 MetatileID = 0x3E1
	MetatileMauvilleMirageTowerTile5 MetatileID = 0x3E2
	MetatileMauvilleMirageTowerTile6 MetatileID = 0x3E8
	MetatileMauvilleMirageTowerTile7 MetatileID = 0x3E9
	MetatileMauvilleMirageTowerTile8 MetatileID = 0x3EA
	MetatileMauvilleMirageTowerTile9 MetatileID = 0x3F0
	MetatileMauvilleMirageTowerTileA MetatileID = 0x3F1
	MetatileMauvilleMirageTowerTileB MetatileID = 0x3F2
	MetatileMauvilleMirageTowerTileC MetatileID = 0x3DB
	MetatileMauvilleMirageTowerTileD MetatileID = 0x3DC
	MetatileMauvilleMirageTowerTileE MetatileID = 0x3DD
	MetatileMauvilleMirageTowerTileF MetatileID = 0x3E3

	// gTileset_MauvilleGym
	MetatileMauvilleGymFloorTile MetatileID = 0x21A
	MetatileMauvilleGymGreenBeamH1Off MetatileID = 0x230
	MetatileMauvilleGymGreenBeamH1On MetatileID = 0x220
	MetatileMauvilleGymGreenBeamH2Off MetatileID = 0x231
	MetatileMauvilleGymGreenBeamH2On MetatileID = 0x221
	MetatileMauvilleGymGreenBeamH3Off MetatileID = 0x238
	MetatileMauvilleGymGreenBeamH3On MetatileID = 0x228
	MetatileMauvilleGymGreenBeamH4Off MetatileID = 0x239
	MetatileMauvilleGymGreenBeamH4On MetatileID = 0x229
	MetatileMauvilleGymGreenBeamV1On MetatileID = 0x240
	MetatileMauvilleGymGreenBeamV2On MetatileID = 0x248
	MetatileMauvilleGymPoleBottomOff MetatileID = 0x243
	MetatileMauvilleGymPoleBottomOn MetatileID = 0x242
	MetatileMauvilleGymPoleTopOff MetatileID = 0x251
	MetatileMauvilleGymPoleTopOn MetatileID = 0x250
	MetatileMauvilleGymPressedSwitch MetatileID = 0x206
	MetatileMauvilleGymRaisedSwitch MetatileID = 0x205
	MetatileMauvilleGymRedBeamH1Off MetatileID = 0x232
	MetatileMauvilleGymRedBeamH1On MetatileID = 0x222
	MetatileMauvilleGymRedBeamH2Off MetatileID = 0x233
	MetatileMauvilleGymRedBeamH2On MetatileID = 0x223
	MetatileMauvilleGymRedBeamH3Off MetatileID = 0x23A
	MetatileMauvilleGymRedBeamH3On MetatileID = 0x22A
	MetatileMauvilleGymRedBeamH4Off MetatileID = 0x23B
	MetatileMauvilleGymRedBeamH4On MetatileID = 0x22B
	MetatileMauvilleGymRedBeamV1On MetatileID = 0x241
	MetatileMauvilleGymRedBeamV2On MetatileID = 0x249

	// gTileset_MeteorFalls
	MetatileMeteorFallsCaveEntranceBottom MetatileID = 0x24E
	MetatileMeteorFallsCaveEntranceLeft MetatileID = 0x24D
	MetatileMeteorFallsCaveEntranceRight MetatileID = 0x24F
	MetatileMeteorFallsCaveEntranceTop MetatileID = 0x246

	// gTileset_Mossdeep
	MetatileMossdeepDoor MetatileID = 0x2A1
	MetatileMossdeepDoorSpaceCenter MetatileID = 0x2ED

	// gTileset_MossdeepGameCorner
	MetatileMossdeepGameCornerCounterClosedBottom MetatileID = 0x232
	MetatileMossdeepGameCornerCounterClosedTop MetatileID = 0x22A
	MetatileMossdeepGameCornerCounterOpenBottom MetatileID = 0x234
	MetatileMossdeepGameCornerCounterOpenTop MetatileID = 0x22C

	// gTileset_MossdeepGym
	MetatileMossdeepGymYellowArrowRight MetatileID = 0x250

	// gTileset_MtEmber
	MetatileMtEmberCaveEntrance MetatileID = 0x346

	// gTileset_Pacifidlog
	MetatilePacifidlogDoor MetatileID = 0x21A
	MetatilePacifidlogFloatingLogsHorizontalLeft MetatileID = 0x250
	MetatilePacifidlogFloatingLogsHorizontalRight MetatileID = 0x251
	MetatilePacifidlogFloatingLogsVerticalBottom MetatileID = 0x260
	MetatilePacifidlogFloatingLogsVerticalTop MetatileID = 0x258
	MetatilePacifidlogHalfSubmergedLogsHorizontalLeft MetatileID = 0x252
	MetatilePacifidlogHalfSubmergedLogsHorizontalRight MetatileID = 0x253
	MetatilePacifidlogHalfSubmergedLogsVerticalBottom MetatileID = 0x261
	MetatilePacifidlogHalfSubmergedLogsVerticalTop MetatileID = 0x259
	MetatilePacifidlogSkyPillarCrackedFloorHole MetatileID = 0x237
	MetatilePacifidlogSkyPillarDoorOpenBottom MetatileID = 0x2B2
	MetatilePacifidlogSkyPillarDoorOpenTop MetatileID = 0x2AA
	MetatilePacifidlogSubmergedLogsHorizontalLeft MetatileID = 0x254
	MetatilePacifidlogSubmergedLogsHorizontalRight MetatileID = 0x255
	MetatilePacifidlogSubmergedLogsVerticalBottom MetatileID = 0x262
	MetatilePacifidlogSubmergedLogsVerticalTop MetatileID = 0x25A

	// gTileset_PalletTown
	MetatilePalletTownDoor MetatileID = 0x2A3
	MetatilePalletTownOaksLabDoor MetatileID = 0x2AC

	// gTileset_Petalburg
	MetatilePetalburgDoorBirchsLab MetatileID = 0x249
	MetatilePetalburgDoorLittleroot MetatileID = 0x248
	MetatilePetalburgDoorOldale MetatileID = 0x287

	// gTileset_PetalburgGym
	MetatilePetalburgGymDoor MetatileID = 0x224
	MetatilePetalburgGymRoomEntranceLeft MetatileID = 0x210
	MetatilePetalburgGymRoomEntranceRight MetatileID = 0x211
	MetatilePetalburgGymSlidingDoorFrame0 MetatileID = 0x218
	MetatilePetalburgGymSlidingDoorFrame1 MetatileID = 0x219
	MetatilePetalburgGymSlidingDoorFrame2 MetatileID = 0x21A
	MetatilePetalburgGymSlidingDoorFrame3 MetatileID = 0x21B
	MetatilePetalburgGymSlidingDoorFrame4 MetatileID = 0x21C

	// gTileset_PewterCity
	MetatilePewterCityDoor MetatileID = 0x2CE

	// gTileset_PokemonCenter
	MetatilePokemonCenterCounterBarrier MetatileID = 0x25D
	MetatilePokemonCenterDoorCableClub MetatileID = 0x264
	MetatilePokemonCenterEscalator1FTile0Frame0 MetatileID = 0x280
	MetatilePokemonCenterEscalator1FTile0Frame1 MetatileID = 0x282
	MetatilePokemonCenterEscalator1FTile0Frame2 MetatileID = 0x284
	MetatilePokemonCenterEscalator1FTile1Frame0 MetatileID = 0x281
	MetatilePokemonCenterEscalator1FTile1Frame1 MetatileID = 0x283
	MetatilePokemonCenterEscalator1FTile1Frame2 MetatileID = 0x285
	MetatilePokemonCenterEscalator1FTile2Frame0 MetatileID = 0x288
	MetatilePokemonCenterEscalator1FTile2Frame1 MetatileID = 0x28A
	MetatilePokemonCenterEscalator1FTile2Frame2 MetatileID = 0x28C
	MetatilePokemonCenterEscalator1FTile3Frame0 MetatileID = 0x289
	MetatilePokemonCenterEscalator1FTile3Frame1 MetatileID = 0x28B
	MetatilePokemonCenterEscalator1FTile3Frame2 MetatileID = 0x28D
	MetatilePokemonCenterEscalator2FTile0Frame0 MetatileID = 0x2A0
	MetatilePokemonCenterEscalator2FTile0Frame1 MetatileID = 0x2A2
	MetatilePokemonCenterEscalator2FTile0Frame2 MetatileID = 0x2A4
	MetatilePokemonCenterEscalator2FTile1Frame0 MetatileID = 0x2A1
	MetatilePokemonCenterEscalator2FTile1Frame1 MetatileID = 0x2A3
	MetatilePokemonCenterEscalator2FTile1Frame2 MetatileID = 0x2A5
	MetatilePokemonCenterEscalator2FTile2Frame0 MetatileID = 0x2A8
	MetatilePokemonCenterEscalator2FTile2Frame1 MetatileID = 0x2AA
	MetatilePokemonCenterEscalator2FTile2Frame2 MetatileID = 0x2AC
	MetatilePokemonCenterFloorPlainAlt MetatileID = 0x2E4
	MetatilePokemonCenterFloorShadowTop MetatileID = 0x21E
	MetatilePokemonCenterFloorShadowTopAlt MetatileID = 0x2DC

	// gTileset_PokemonCenterFrlg
	MetatilePokemonCenterFrlgCableClubDoor MetatileID = 0x2DE
	MetatilePokemonCenterFrlgCounterBarrier MetatileID = 0x2F9
	MetatilePokemonCenterFrlgEscalatorBottomNextRailNormal MetatileID = 0x2D0
	MetatilePokemonCenterFrlgEscalatorBottomNextRailTransition1 MetatileID = 0x30A
	MetatilePokemonCenterFrlgEscalatorBottomNextRailTransition2 MetatileID = 0x308
	MetatilePokemonCenterFrlgEscalatorBottomNextNormal MetatileID = 0x2D8
	MetatilePokemonCenterFrlgEscalatorBottomNextTransition1 MetatileID = 0x312
	MetatilePokemonCenterFrlgEscalatorBottomNextTransition2 MetatileID = 0x310
	MetatilePokemonCenterFrlgEscalatorBottomRailNormal MetatileID = 0x2D1
	MetatilePokemonCenterFrlgEscalatorBottomRailTransition1 MetatileID = 0x30B
	MetatilePokemonCenterFrlgEscalatorBottomRailTransition2 MetatileID = 0x309
	MetatilePokemonCenterFrlgEscalatorBottomNormal MetatileID = 0x2D9
	MetatilePokemonCenterFrlgEscalatorBottomTransition1 MetatileID = 0x313
	MetatilePokemonCenterFrlgEscalatorBottomTransition2 MetatileID = 0x311
	MetatilePokemonCenterFrlgEscalatorTopNextRailNormal MetatileID = 0x2EB
	MetatilePokemonCenterFrlgEscalatorTopNextRailTransition1 MetatileID = 0x31E
	MetatilePokemonCenterFrlgEscalatorTopNextRailTransition2 MetatileID = 0x31C
	MetatilePokemonCenterFrlgEscalatorTopNextNormal MetatileID = 0x2E3
	MetatilePokemonCenterFrlgEscalatorTopNextTransition1 MetatileID = 0x316
	MetatilePokemonCenterFrlgEscalatorTopNextTransition2 MetatileID = 0x314
	MetatilePokemonCenterFrlgEscalatorTopNormal MetatileID = 0x2E4
	MetatilePokemonCenterFrlgEscalatorTopTransition1 MetatileID = 0x317
	MetatilePokemonCenterFrlgEscalatorTopTransition2 MetatileID = 0x315
	MetatilePokemonCenterFrlgFloorShadeLeft MetatileID = 0x2C5
	MetatilePokemonCenterFrlgNetworkMachineRuby MetatileID = 0x35D
	MetatilePokemonCenterFrlgNetworkMachineSapphire MetatileID = 0x35F
	MetatilePokemonCenterFrlgNetworkMachineScreenLeftOn MetatileID = 0x35A
	MetatilePokemonCenterFrlgNetworkMachineScreenRightOn MetatileID = 0x35B

	// gTileset_PokemonLeague
	MetatilePokemonLeagueDoorMidOpen MetatileID = 0x296
	MetatilePokemonLeagueDoorTopOpen MetatileID = 0x28E
	MetatilePokemonLeagueEntryBottomLeftClosed MetatileID = 0x2A5
	MetatilePokemonLeagueEntryBottomMidClosed MetatileID = 0x2A6
	MetatilePokemonLeagueEntryBottomRightClosed MetatileID = 0x2A7
	MetatilePokemonLeagueEntryTopLeftClosed MetatileID = 0x29D
	MetatilePokemonLeagueEntryTopMidClosed MetatileID = 0x29E
	MetatilePokemonLeagueEntryTopRightClosed MetatileID = 0x29F
	MetatilePokemonLeagueFloorShadeFullLance MetatileID = 0x311

	// gTileset_PokemonMansion
	MetatilePokemonMansionBarrierHorizontalBottomLeft MetatileID = 0x300
	MetatilePokemonMansionBarrierHorizontalBottomLeftBasement MetatileID = 0x354
	MetatilePokemonMansionBarrierHorizontalBottomMid MetatileID = 0x301
	MetatilePokemonMansionBarrierHorizontalBottomMidBasement MetatileID = 0x355
	MetatilePokemonMansionBarrierHorizontalBottomRight MetatileID = 0x302
	MetatilePokemonMansionBarrierHorizontalBottomRightBasement MetatileID = 0x356
	MetatilePokemonMansionBarrierHorizontalTopLeft MetatileID = 0x2F8
	MetatilePokemonMansionBarrierHorizontalTopMid MetatileID = 0x2F9
	MetatilePokemonMansionBarrierHorizontalTopRight MetatileID = 0x2FA
	MetatilePokemonMansionBarrierVerticalBottom MetatileID = 0x370
	MetatilePokemonMansionBarrierVerticalBottomBasement MetatileID = 0x372
	MetatilePokemonMansionBarrierVerticalMid MetatileID = 0x368
	MetatilePokemonMansionBarrierVerticalMidShadow MetatileID = 0x360
	MetatilePokemonMansionBarrierVerticalMidShadowBasement MetatileID = 0x362
	MetatilePokemonMansionBarrierVerticalMidBasement MetatileID = 0x36A
	MetatilePokemonMansionBarrierVerticalTopBase MetatileID = 0x358
	MetatilePokemonMansionBarrierVerticalTopWall MetatileID = 0x350
	MetatilePokemonMansionBasementFloor MetatileID = 0x286
	MetatilePokemonMansionBasementFloorShadeFull MetatileID = 0x287
	MetatilePokemonMansionFloor MetatileID = 0x284
	MetatilePokemonMansionFloorShadeFull MetatileID = 0x285
	MetatilePokemonMansionStatueBlackEyes MetatileID = 0x314
	MetatilePokemonMansionStatueBlackEyesBasement MetatileID = 0x316
	MetatilePokemonMansionStatueBlackEyesShade MetatileID = 0x315
	MetatilePokemonMansionStatueRedEyes MetatileID = 0x34D
	MetatilePokemonMansionStatueRedEyesBasement MetatileID = 0x34F
	MetatilePokemonMansionStatueRedEyesShade MetatileID = 0x34E
	MetatilePokemonMansionWallEndCap MetatileID = 0x2B5
	MetatilePokemonMansionWallEndCapBasement MetatileID = 0x2B0
	MetatilePokemonMansionWallEndPostBottom MetatileID = 0x2AD
	MetatilePokemonMansionWallEndPostMid MetatileID = 0x2A5

	// gTileset_Rustboro
	MetatileRustboroDoorGray MetatileID = 0x21F
	MetatileRustboroDoorTan MetatileID = 0x22F

	// gTileset_SSAnne
	MetatileSSAnneDoor MetatileID = 0x281

	// gTileset_SaffronCity
	MetatileSaffronCityDoor MetatileID = 0x284
	MetatileSaffronCitySilphCoDoor MetatileID = 0x2BC

	// gTileset_SeaCottage
	MetatileSeaCottageTeleporterCableBallBottom MetatileID = 0x2BA
	MetatileSeaCottageTeleporterCableBallTop MetatileID = 0x2B9
	MetatileSeaCottageTeleporterCableBottom MetatileID = 0x2B4
	MetatileSeaCottageTeleporterCableTop MetatileID = 0x285
	MetatileSeaCottageTeleporterDoor MetatileID = 0x296
	MetatileSeaCottageTeleporterDoorFullGlowing MetatileID = 0x2B8
	MetatileSeaCottageTeleporterDoorHalfGlowing MetatileID = 0x2B7
	MetatileSeaCottageTeleporterLightGreen MetatileID = 0x28A
	MetatileSeaCottageTeleporterLightRed MetatileID = 0x2B6
	MetatileSeaCottageTeleporterLightYellow MetatileID = 0x2B5

	// gTileset_SeafoamIslands
	MetatileSeafoamIslandsCrackedIce MetatileID = 0x35A
	MetatileSeafoamIslandsIceHole MetatileID = 0x35B
	MetatileSeafoamIslandsSlidingIce MetatileID = 0x34B
	MetatileSeafoamIslandsUncrackedIce MetatileID = 0x359

	// gTileset_SecretBase
	MetatileSecretBaseAttractMatBottomLeft MetatileID = 0x313
	MetatileSecretBaseAttractMatBottomMid MetatileID = 0x314
	MetatileSecretBaseAttractMatBottomRight MetatileID = 0x315
	MetatileSecretBaseAttractMatCenter MetatileID = 0x30C
	MetatileSecretBaseAttractMatMidLeft MetatileID = 0x30B
	MetatileSecretBaseAttractMatMidRight MetatileID = 0x30D
	MetatileSecretBaseAttractMatTopLeft MetatileID = 0x303
	MetatileSecretBaseAttractMatTopMid MetatileID = 0x304
	MetatileSecretBaseAttractMatTopRight MetatileID = 0x305
	MetatileSecretBaseBallPoster MetatileID = 0x330
	MetatileSecretBaseBigPlantBaseLeft1 MetatileID = 0x2EC
	MetatileSecretBaseBigPlantBaseLeft2 MetatileID = 0x2EE
	MetatileSecretBaseBigPlantBaseRight1 MetatileID = 0x2ED
	MetatileSecretBaseBigPlantBaseRight2 MetatileID = 0x2EF
	MetatileSecretBaseBigPlantTopLeft MetatileID = 0x2E4
	MetatileSecretBaseBigPlantTopRight MetatileID = 0x2E6
	MetatileSecretBaseBlueBalloon MetatileID = 0x33C
	MetatileSecretBaseBlueBrickBottom MetatileID = 0x22F
	MetatileSecretBaseBlueBrickTop MetatileID = 0x227
	MetatileSecretBaseBluePoster MetatileID = 0x333
	MetatileSecretBaseBlueTentBottomLeft MetatileID = 0x258
	MetatileSecretBaseBlueTentBottomRight MetatileID = 0x269
	MetatileSecretBaseBlueTentDoor MetatileID = 0x259
	MetatileSecretBaseBlueTentDoorTop MetatileID = 0x251
	MetatileSecretBaseBlueTentMidLeft MetatileID = 0x250
	MetatileSecretBaseBlueTentMidRight MetatileID = 0x270
	MetatileSecretBaseBlueTentTopLeft MetatileID = 0x248
	MetatileSecretBaseBlueTentTopMid MetatileID = 0x249
	MetatileSecretBaseBlueTentTopRight MetatileID = 0x268
	MetatileSecretBaseBreakableDoorBottomClosed MetatileID = 0x23F
	MetatileSecretBaseBreakableDoorBottomOpen MetatileID = 0x276
	MetatileSecretBaseBreakableDoorTopClosed MetatileID = 0x237
	MetatileSecretBaseBreakableDoorTopOpen MetatileID = 0x26E
	MetatileSecretBaseBrickChair MetatileID = 0x2C8
	MetatileSecretBaseBrickDeskBottomLeft MetatileID = 0x2B0
	MetatileSecretBaseBrickDeskBottomMid MetatileID = 0x2B1
	MetatileSecretBaseBrickDeskBottomRight MetatileID = 0x2B2
	MetatileSecretBaseBrickDeskCenter MetatileID = 0x2A9
	MetatileSecretBaseBrickDeskMidLeft MetatileID = 0x2A8
	MetatileSecretBaseBrickDeskMidRight MetatileID = 0x2AA
	MetatileSecretBaseBrickDeskTopLeft MetatileID = 0x2A0
	MetatileSecretBaseBrickDeskTopMid MetatileID = 0x2A1
	MetatileSecretBaseBrickDeskTopRight MetatileID = 0x2A2
	MetatileSecretBaseCampChair MetatileID = 0x2C9
	MetatileSecretBaseCampDeskBottomLeft MetatileID = 0x2B4
	MetatileSecretBaseCampDeskBottomMid MetatileID = 0x2B5
	MetatileSecretBaseCampDeskBottomRight MetatileID = 0x2B6
	MetatileSecretBaseCampDeskCenter MetatileID = 0x2AD
	MetatileSecretBaseCampDeskMidLeft MetatileID = 0x2AC
	MetatileSecretBaseCampDeskMidRight MetatileID = 0x2AE
	MetatileSecretBaseCampDeskTopLeft MetatileID = 0x2A4
	MetatileSecretBaseCampDeskTopMid MetatileID = 0x2A5
	MetatileSecretBaseCampDeskTopRight MetatileID = 0x2A6
	MetatileSecretBaseColorfulPlantBaseLeft1 MetatileID = 0x2E8
	MetatileSecretBaseColorfulPlantBaseLeft2 MetatileID = 0x2EA
	MetatileSecretBaseColorfulPlantBaseRight1 MetatileID = 0x2E9
	MetatileSecretBaseColorfulPlantBaseRight2 MetatileID = 0x2EB
	MetatileSecretBaseColorfulPlantTopLeft MetatileID = 0x2E0
	MetatileSecretBaseColorfulPlantTopLeftWall MetatileID = 0x2E1
	MetatileSecretBaseColorfulPlantTopRight MetatileID = 0x2E2
	MetatileSecretBaseColorfulPlantTopRightWall MetatileID = 0x2E3
	MetatileSecretBaseComfortChair MetatileID = 0x2C1
	MetatileSecretBaseComfortDeskBottomLeft MetatileID = 0x29E
	MetatileSecretBaseComfortDeskBottomMid MetatileID = 0x29F
	MetatileSecretBaseComfortDeskBottomRight MetatileID = 0x2AB
	MetatileSecretBaseComfortDeskTopLeft MetatileID = 0x296
	MetatileSecretBaseComfortDeskTopMid MetatileID = 0x297
	MetatileSecretBaseComfortDeskTopRight MetatileID = 0x2A3
	MetatileSecretBaseCutePoster MetatileID = 0x334
	MetatileSecretBaseCuteTV MetatileID = 0x2F6
	MetatileSecretBaseFenceHorizontal MetatileID = 0x22C
	MetatileSecretBaseFenceVertical MetatileID = 0x233
	MetatileSecretBaseFireBlastMatBottomLeft MetatileID = 0x265
	MetatileSecretBaseFireBlastMatBottomMid MetatileID = 0x266
	MetatileSecretBaseFireBlastMatBottomRight MetatileID = 0x267
	MetatileSecretBaseFireBlastMatCenter MetatileID = 0x25E
	MetatileSecretBaseFireBlastMatMidLeft MetatileID = 0x25D
	MetatileSecretBaseFireBlastMatMidRight MetatileID = 0x25F
	MetatileSecretBaseFireBlastMatTopLeft MetatileID = 0x25A
	MetatileSecretBaseFireBlastMatTopMid MetatileID = 0x25B
	MetatileSecretBaseFireBlastMatTopRight MetatileID = 0x25C
	MetatileSecretBaseFissureMatBottomLeft MetatileID = 0x316
	MetatileSecretBaseFissureMatBottomMid MetatileID = 0x317
	MetatileSecretBaseFissureMatBottomRight MetatileID = 0x328
	MetatileSecretBaseFissureMatCenter MetatileID = 0x30F
	MetatileSecretBaseFissureMatMidLeft MetatileID = 0x30E
	MetatileSecretBaseFissureMatMidRight MetatileID = 0x320
	MetatileSecretBaseFissureMatTopLeft MetatileID = 0x306
	MetatileSecretBaseFissureMatTopMid MetatileID = 0x307
	MetatileSecretBaseFissureMatTopRight MetatileID = 0x318
	MetatileSecretBaseGlassOrnamentBase1 MetatileID = 0x28A
	MetatileSecretBaseGlassOrnamentBase2 MetatileID = 0x28B
	MetatileSecretBaseGlassOrnamentTop MetatileID = 0x282
	MetatileSecretBaseGlassOrnamentTopWall MetatileID = 0x283
	MetatileSecretBaseGlitterMat MetatileID = 0x260
	MetatileSecretBaseGoldShieldBase1 MetatileID = 0x336
	MetatileSecretBaseGoldShieldBase2 MetatileID = 0x337
	MetatileSecretBaseGoldShieldTop MetatileID = 0x32E
	MetatileSecretBaseGoldShieldTopWall MetatileID = 0x32F
	MetatileSecretBaseGorgeousPlantBaseLeft1 MetatileID = 0x2F8
	MetatileSecretBaseGorgeousPlantBaseLeft2 MetatileID = 0x2FA
	MetatileSecretBaseGorgeousPlantBaseRight1 MetatileID = 0x2F9
	MetatileSecretBaseGorgeousPlantBaseRight2 MetatileID = 0x2FB
	MetatileSecretBaseGorgeousPlantTopLeft MetatileID = 0x2F0
	MetatileSecretBaseGorgeousPlantTopLeftWall MetatileID = 0x2F1
	MetatileSecretBaseGorgeousPlantTopRight MetatileID = 0x2F2
	MetatileSecretBaseGorgeousPlantTopRightWall MetatileID = 0x2F3
	MetatileSecretBaseGreenPoster MetatileID = 0x331
	MetatileSecretBaseGround MetatileID = 0x20A
	MetatileSecretBaseHardChair MetatileID = 0x2CA
	MetatileSecretBaseHardDeskBottomLeft MetatileID = 0x2B7
	MetatileSecretBaseHardDeskBottomMid MetatileID = 0x2CB
	MetatileSecretBaseHardDeskBottomRight MetatileID = 0x2CC
	MetatileSecretBaseHardDeskCenter MetatileID = 0x2C3
	MetatileSecretBaseHardDeskMidLeft MetatileID = 0x2AF
	MetatileSecretBaseHardDeskMidRight MetatileID = 0x2C4
	MetatileSecretBaseHardDeskTopLeft MetatileID = 0x2A7
	MetatileSecretBaseHardDeskTopMid MetatileID = 0x2BB
	MetatileSecretBaseHardDeskTopRight MetatileID = 0x2BC
	MetatileSecretBaseHeavyChair MetatileID = 0x2BA
	MetatileSecretBaseHeavyDeskBottomLeft MetatileID = 0x298
	MetatileSecretBaseHeavyDeskBottomMid MetatileID = 0x299
	MetatileSecretBaseHeavyDeskBottomRight MetatileID = 0x29A
	MetatileSecretBaseHeavyDeskTopLeft MetatileID = 0x290
	MetatileSecretBaseHeavyDeskTopMid MetatileID = 0x291
	MetatileSecretBaseHeavyDeskTopRight MetatileID = 0x292
	MetatileSecretBaseJumpMat MetatileID = 0x261
	MetatileSecretBaseKissPosterLeft MetatileID = 0x32C
	MetatileSecretBaseKissPosterRight MetatileID = 0x32D
	MetatileSecretBaseLongPosterLeft MetatileID = 0x31E
	MetatileSecretBaseLongPosterRight MetatileID = 0x31F
	MetatileSecretBaseMudBall MetatileID = 0x228
	MetatileSecretBaseNoteMatA MetatileID = 0x27D
	MetatileSecretBaseNoteMatB MetatileID = 0x27E
	MetatileSecretBaseNoteMatCHigh MetatileID = 0x2B3
	MetatileSecretBaseNoteMatCLow MetatileID = 0x278
	MetatileSecretBaseNoteMatD MetatileID = 0x279
	MetatileSecretBaseNoteMatE MetatileID = 0x27A
	MetatileSecretBaseNoteMatF MetatileID = 0x27B
	MetatileSecretBaseNoteMatG MetatileID = 0x27C
	MetatileSecretBasePC MetatileID = 0x220
	MetatileSecretBasePCOn MetatileID = 0x224
	MetatileSecretBasePikaPosterLeft MetatileID = 0x31C
	MetatileSecretBasePikaPosterRight MetatileID = 0x31D
	MetatileSecretBasePokemonChair MetatileID = 0x2B9
	MetatileSecretBasePokemonDesk MetatileID = 0x28F
	MetatileSecretBasePowderSnowMatBottomLeft MetatileID = 0x310
	MetatileSecretBasePowderSnowMatBottomMid MetatileID = 0x311
	MetatileSecretBasePowderSnowMatBottomRight MetatileID = 0x312
	MetatileSecretBasePowderSnowMatCenter MetatileID = 0x309
	MetatileSecretBasePowderSnowMatMidLeft MetatileID = 0x308
	MetatileSecretBasePowderSnowMatMidRight MetatileID = 0x30A
	MetatileSecretBasePowderSnowMatTopLeft MetatileID = 0x300
	MetatileSecretBasePowderSnowMatTopMid MetatileID = 0x301
	MetatileSecretBasePowderSnowMatTopRight MetatileID = 0x302
	MetatileSecretBasePrettyChair MetatileID = 0x2C0
	MetatileSecretBasePrettyDeskBottomLeft MetatileID = 0x2CD
	MetatileSecretBasePrettyDeskBottomMid MetatileID = 0x2CE
	MetatileSecretBasePrettyDeskBottomRight MetatileID = 0x2CF
	MetatileSecretBasePrettyDeskCenter MetatileID = 0x2C6
	MetatileSecretBasePrettyDeskMidLeft MetatileID = 0x2C5
	MetatileSecretBasePrettyDeskMidRight MetatileID = 0x2C7
	MetatileSecretBasePrettyDeskTopLeft MetatileID = 0x2BD
	MetatileSecretBasePrettyDeskTopMid MetatileID = 0x2BE
	MetatileSecretBasePrettyDeskTopRight MetatileID = 0x2BF
	MetatileSecretBasePrettyFlowersBase1 MetatileID = 0x2DC
	MetatileSecretBasePrettyFlowersBase2 MetatileID = 0x2DD
	MetatileSecretBasePrettyFlowersTop MetatileID = 0x2D4
	MetatileSecretBasePrettyFlowersTopWall MetatileID = 0x2D5
	MetatileSecretBaseRaggedChair MetatileID = 0x2C2
	MetatileSecretBaseRaggedDeskBottomLeft MetatileID = 0x29B
	MetatileSecretBaseRaggedDeskBottomMid MetatileID = 0x29C
	MetatileSecretBaseRaggedDeskBottomRight MetatileID = 0x29D
	MetatileSecretBaseRaggedDeskTopLeft MetatileID = 0x293
	MetatileSecretBaseRaggedDeskTopMid MetatileID = 0x294
	MetatileSecretBaseRaggedDeskTopRight MetatileID = 0x295
	MetatileSecretBaseRedBalloon MetatileID = 0x338
	MetatileSecretBaseRedBrickBottom MetatileID = 0x22D
	MetatileSecretBaseRedBrickTop MetatileID = 0x225
	MetatileSecretBaseRedPlantBase1 MetatileID = 0x2D8
	MetatileSecretBaseRedPlantBase2 MetatileID = 0x2D9
	MetatileSecretBaseRedPlantTop MetatileID = 0x2D0
	MetatileSecretBaseRedPlantTopWall MetatileID = 0x2D1
	MetatileSecretBaseRedPoster MetatileID = 0x332
	MetatileSecretBaseRedTentBottomLeft MetatileID = 0x240
	MetatileSecretBaseRedTentBottomRight MetatileID = 0x23B
	MetatileSecretBaseRedTentDoor MetatileID = 0x241
	MetatileSecretBaseRedTentDoorTop MetatileID = 0x239
	MetatileSecretBaseRedTentMidLeft MetatileID = 0x238
	MetatileSecretBaseRedTentMidRight MetatileID = 0x23A
	MetatileSecretBaseRedTentTopLeft MetatileID = 0x230
	MetatileSecretBaseRedTentTopMid MetatileID = 0x231
	MetatileSecretBaseRedTentTopRight MetatileID = 0x232
	MetatileSecretBaseRegisterPC MetatileID = 0x221
	MetatileSecretBaseRoundTV MetatileID = 0x2F5
	MetatileSecretBaseSandOrnamentBase1 MetatileID = 0x28D
	MetatileSecretBaseSandOrnamentBase2 MetatileID = 0x28E
	MetatileSecretBaseSandOrnamentBrokenBase MetatileID = 0x28C
	MetatileSecretBaseSandOrnamentBrokenTop MetatileID = 0x284
	MetatileSecretBaseSandOrnamentTop MetatileID = 0x285
	MetatileSecretBaseSandOrnamentTopWall MetatileID = 0x286
	MetatileSecretBaseSeaPosterLeft MetatileID = 0x324
	MetatileSecretBaseSeaPosterRight MetatileID = 0x325
	MetatileSecretBaseSilverShieldBase1 MetatileID = 0x2DE
	MetatileSecretBaseSilverShieldBase2 MetatileID = 0x2DF
	MetatileSecretBaseSilverShieldTop MetatileID = 0x2D6
	MetatileSecretBaseSilverShieldTopWall MetatileID = 0x2D7
	MetatileSecretBaseSkyPosterLeft MetatileID = 0x326
	MetatileSecretBaseSkyPosterRight MetatileID = 0x327
	MetatileSecretBaseSlideMatLeft MetatileID = 0x26F
	MetatileSecretBaseSlideMatRight MetatileID = 0x277
	MetatileSecretBaseSlideSlideBottom MetatileID = 0x264
	MetatileSecretBaseSlideSlideTop MetatileID = 0x23E
	MetatileSecretBaseSlideStairLanding MetatileID = 0x23D
	MetatileSecretBaseSlideStairs MetatileID = 0x263
	MetatileSecretBaseSlideTopLeft MetatileID = 0x235
	MetatileSecretBaseSlideTopRight MetatileID = 0x236
	MetatileSecretBaseSmallChair MetatileID = 0x2B8
	MetatileSecretBaseSmallDesk MetatileID = 0x287
	MetatileSecretBaseSolidBoardBottom MetatileID = 0x23C
	MetatileSecretBaseSolidBoardTop MetatileID = 0x234
	MetatileSecretBaseSpikesMatBottomLeft MetatileID = 0x329
	MetatileSecretBaseSpikesMatBottomMid MetatileID = 0x32A
	MetatileSecretBaseSpikesMatBottomRight MetatileID = 0x32B
	MetatileSecretBaseSpikesMatCenter MetatileID = 0x322
	MetatileSecretBaseSpikesMatMidLeft MetatileID = 0x321
	MetatileSecretBaseSpikesMatMidRight MetatileID = 0x323
	MetatileSecretBaseSpikesMatTopLeft MetatileID = 0x319
	MetatileSecretBaseSpikesMatTopMid MetatileID = 0x31A
	MetatileSecretBaseSpikesMatTopRight MetatileID = 0x31B
	MetatileSecretBaseSpinMat MetatileID = 0x262
	MetatileSecretBaseStandBaseLeft MetatileID = 0x273
	MetatileSecretBaseStandBaseRight MetatileID = 0x274
	MetatileSecretBaseStandCornerLeft MetatileID = 0x26A
	MetatileSecretBaseStandCornerRight MetatileID = 0x26D
	MetatileSecretBaseStandMidLeft MetatileID = 0x26B
	MetatileSecretBaseStandMidRight MetatileID = 0x26C
	MetatileSecretBaseStandStairsLeft MetatileID = 0x272
	MetatileSecretBaseStandStairsRight MetatileID = 0x275
	MetatileSecretBaseSurfMatBottomLeft MetatileID = 0x252
	MetatileSecretBaseSurfMatBottomMid MetatileID = 0x253
	MetatileSecretBaseSurfMatBottomRight MetatileID = 0x254
	MetatileSecretBaseSurfMatCenter MetatileID = 0x24B
	MetatileSecretBaseSurfMatMidLeft MetatileID = 0x24A
	MetatileSecretBaseSurfMatMidRight MetatileID = 0x24C
	MetatileSecretBaseSurfMatTopLeft MetatileID = 0x242
	MetatileSecretBaseSurfMatTopMid MetatileID = 0x243
	MetatileSecretBaseSurfMatTopRight MetatileID = 0x244
	MetatileSecretBaseTV MetatileID = 0x2F4
	MetatileSecretBaseThunderMatBottomLeft MetatileID = 0x255
	MetatileSecretBaseThunderMatBottomMid MetatileID = 0x256
	MetatileSecretBaseThunderMatBottomRight MetatileID = 0x257
	MetatileSecretBaseThunderMatCenter MetatileID = 0x24E
	MetatileSecretBaseThunderMatMidLeft MetatileID = 0x24D
	MetatileSecretBaseThunderMatMidRight MetatileID = 0x24F
	MetatileSecretBaseThunderMatTopLeft MetatileID = 0x245
	MetatileSecretBaseThunderMatTopMid MetatileID = 0x246
	MetatileSecretBaseThunderMatTopRight MetatileID = 0x247
	MetatileSecretBaseTireBottomLeft MetatileID = 0x288
	MetatileSecretBaseTireBottomRight MetatileID = 0x289
	MetatileSecretBaseTireTopLeft MetatileID = 0x280
	MetatileSecretBaseTireTopRight MetatileID = 0x281
	MetatileSecretBaseTropicalPlantBase1 MetatileID = 0x2DA
	MetatileSecretBaseTropicalPlantBase2 MetatileID = 0x2DB
	MetatileSecretBaseTropicalPlantTop MetatileID = 0x2D2
	MetatileSecretBaseTropicalPlantTopWall MetatileID = 0x2D3
	MetatileSecretBaseWallTopMid MetatileID = 0x202
	MetatileSecretBaseYellowBalloon MetatileID = 0x340
	MetatileSecretBaseYellowBrickBottom MetatileID = 0x22E
	MetatileSecretBaseYellowBrickTop MetatileID = 0x226

	// gTileset_SeviiIslands123
	MetatileSeviiIslands123Door MetatileID = 0x297
	MetatileSeviiIslands123GameCornerDoor MetatileID = 0x29B
	MetatileSeviiIslands123PokeCenterDoor MetatileID = 0x2EB

	// gTileset_SeviiIslands45
	MetatileSeviiIslands45DayCareDoor MetatileID = 0x2B9
	MetatileSeviiIslands45Door MetatileID = 0x29A
	MetatileSeviiIslands45RocketWarehouseDoorLocked MetatileID = 0x30B
	MetatileSeviiIslands45RocketWarehouseDoorUnlocked MetatileID = 0x2AF

	// gTileset_SeviiIslands67
	MetatileSeviiIslands67Door MetatileID = 0x30C
	MetatileSeviiIslands67DottedHoleDoorClosed MetatileID = 0x357
	MetatileSeviiIslands67DottedHoleDoorOpen MetatileID = 0x358

	// gTileset_Shop
	MetatileShopDoorElevator MetatileID = 0x285
	MetatileShopLaptop1Flash MetatileID = 0x258
	MetatileShopLaptop1Normal MetatileID = 0x29D
	MetatileShopLaptop2Flash MetatileID = 0x260
	MetatileShopLaptop2Normal MetatileID = 0x2A5

	// gTileset_SilphCo
	MetatileSilphCoArrowDown MetatileID = 0x2A8
	MetatileSilphCoArrowLeft MetatileID = 0x2A1
	MetatileSilphCoArrowRight MetatileID = 0x2A9
	MetatileSilphCoArrowUp MetatileID = 0x2A0
	MetatileSilphCoElevatorDoor MetatileID = 0x2E2
	MetatileSilphCoElevatorWindowBottom0 MetatileID = 0x2F8
	MetatileSilphCoElevatorWindowBottom1 MetatileID = 0x2F9
	MetatileSilphCoElevatorWindowBottom2 MetatileID = 0x2FA
	MetatileSilphCoElevatorWindowMid0 MetatileID = 0x2F0
	MetatileSilphCoElevatorWindowMid1 MetatileID = 0x2F1
	MetatileSilphCoElevatorWindowMid2 MetatileID = 0x2F2
	MetatileSilphCoElevatorWindowTop0 MetatileID = 0x2E8
	MetatileSilphCoElevatorWindowTop1 MetatileID = 0x2E9
	MetatileSilphCoElevatorWindowTop2 MetatileID = 0x2EA
	MetatileSilphCoFloor MetatileID = 0x334
	MetatileSilphCoFloorShadeFull MetatileID = 0x335
	MetatileSilphCoFloorWallLeftCorner MetatileID = 0x339
	MetatileSilphCoFloorWallRightCorner MetatileID = 0x33A
	MetatileSilphCoHideoutBarrierBottomLeft MetatileID = 0x2D6
	MetatileSilphCoHideoutBarrierBottomRight MetatileID = 0x2D7
	MetatileSilphCoHideoutBarrierTopLeftFloor MetatileID = 0x2CE
	MetatileSilphCoHideoutBarrierTopLeftWall MetatileID = 0x2C6
	MetatileSilphCoHideoutBarrierTopRightFloor MetatileID = 0x2CF
	MetatileSilphCoHideoutBarrierTopRightWall MetatileID = 0x2C7
	MetatileSilphCoHideoutElevatorDoor MetatileID = 0x2AB
	MetatileSilphCoHideoutFloor MetatileID = 0x281
	MetatileSilphCoHideoutFloorShadeFull MetatileID = 0x282
	MetatileSilphCoHorizontalBarrierBottomLeft MetatileID = 0x3B8
	MetatileSilphCoHorizontalBarrierBottomRight MetatileID = 0x3B9
	MetatileSilphCoHorizontalBarrierTopLeft MetatileID = 0x3B0
	MetatileSilphCoHorizontalBarrierTopRight MetatileID = 0x3B1
	MetatileSilphCoVerticalBarrierBottomLeft MetatileID = 0x3C4
	MetatileSilphCoVerticalBarrierBottomRight MetatileID = 0x3C5
	MetatileSilphCoVerticalBarrierMidLeft MetatileID = 0x3C2
	MetatileSilphCoVerticalBarrierMidRight MetatileID = 0x3C3
	MetatileSilphCoVerticalBarrierTopLeft MetatileID = 0x3C0
	MetatileSilphCoVerticalBarrierTopRight MetatileID = 0x3C1
	MetatileSilphCoWallLeftEdge MetatileID = 0x347
	MetatileSilphCoWallRightEdge MetatileID = 0x346

	// gTileset_Slateport
	MetatileSlateportDoor MetatileID = 0x2DC
	MetatileSlateportDoorBattleTent MetatileID = 0x393

	// gTileset_Sootopolis
	MetatileSootopolisDoor MetatileID = 0x21E
	MetatileSootopolisDoorClosed MetatileID = 0x248
	MetatileSootopolisDoorPeakedRoof MetatileID = 0x21C
	MetatileSootopolisGymDoorClosed MetatileID = 0x250
	MetatileSootopolisRoughWater MetatileID = 0x290

	// gTileset_SootopolisGym
	MetatileSootopolisGymIceBroken MetatileID = 0x206
	MetatileSootopolisGymIceCracked MetatileID = 0x20E
	MetatileSootopolisGymStairs MetatileID = 0x207

	// gTileset_TrainerHill
	MetatileTrainerHillCounterDoor MetatileID = 0x334
	MetatileTrainerHillDoorElevatorLobby MetatileID = 0x32C
	MetatileTrainerHillDoorElevatorRoof MetatileID = 0x383
	MetatileTrainerHillGreenFloorTile MetatileID = 0x307

	// gTileset_TrainerTower
	MetatileTrainerTowerCounterBarrier MetatileID = 0x2B4
	MetatileTrainerTowerFloorShadeBottomLeft MetatileID = 0x287
	MetatileTrainerTowerLobbyElevatorDoor MetatileID = 0x2C3
	MetatileTrainerTowerRoofElevatorDoor MetatileID = 0x356

	// gTileset_TrickHousePuzzle
	MetatileTrickHousePuzzleArrowRedOnBlackDown MetatileID = 0x263
	MetatileTrickHousePuzzleArrowRedOnBlackLeft MetatileID = 0x261
	MetatileTrickHousePuzzleArrowRedOnBlackLeftAlt MetatileID = 0x27B
	MetatileTrickHousePuzzleArrowRedOnBlackRight MetatileID = 0x260
	MetatileTrickHousePuzzleArrowRedOnBlackRightAlt MetatileID = 0x27C
	MetatileTrickHousePuzzleArrowRedOnBlackUp MetatileID = 0x262
	MetatileTrickHousePuzzleArrowYellowOnWhiteRight MetatileID = 0x298
	MetatileTrickHousePuzzleBlueDoorHClosedTile0 MetatileID = 0x23B
	MetatileTrickHousePuzzleBlueDoorHClosedTile1 MetatileID = 0x23C
	MetatileTrickHousePuzzleBlueDoorHClosedTile2 MetatileID = 0x243
	MetatileTrickHousePuzzleBlueDoorHClosedTile3 MetatileID = 0x244
	MetatileTrickHousePuzzleBlueDoorHOpenTile0 MetatileID = 0x24B
	MetatileTrickHousePuzzleBlueDoorHOpenTile1 MetatileID = 0x24C
	MetatileTrickHousePuzzleBlueDoorHOpenTile2 MetatileID = 0x253
	MetatileTrickHousePuzzleBlueDoorHOpenTile3 MetatileID = 0x254
	MetatileTrickHousePuzzleBlueDoorVOpen0 MetatileID = 0x23D
	MetatileTrickHousePuzzleBlueDoorVOpen1 MetatileID = 0x245
	MetatileTrickHousePuzzleBlueDoorVRetracted MetatileID = 0x24D
	MetatileTrickHousePuzzleButtonPressed MetatileID = 0x259
	MetatileTrickHousePuzzleButtonUp MetatileID = 0x258
	MetatileTrickHousePuzzleDoorShuttered MetatileID = 0x26A
	MetatileTrickHousePuzzleFloorShadowTop MetatileID = 0x255
	MetatileTrickHousePuzzleFloorShadowTopAlt MetatileID = 0x252
	MetatileTrickHousePuzzleLeverOff MetatileID = 0x23E
	MetatileTrickHousePuzzleLeverOn MetatileID = 0x23F
	MetatileTrickHousePuzzleRedDoorHClosedTile0 MetatileID = 0x238
	MetatileTrickHousePuzzleRedDoorHClosedTile1 MetatileID = 0x239
	MetatileTrickHousePuzzleRedDoorHClosedTile2 MetatileID = 0x240
	MetatileTrickHousePuzzleRedDoorHClosedTile3 MetatileID = 0x241
	MetatileTrickHousePuzzleRedDoorHOpenTile0 MetatileID = 0x248
	MetatileTrickHousePuzzleRedDoorHOpenTile1 MetatileID = 0x249
	MetatileTrickHousePuzzleRedDoorHOpenTile2 MetatileID = 0x250
	MetatileTrickHousePuzzleRedDoorHOpenTile3 MetatileID = 0x251
	MetatileTrickHousePuzzleRedDoorVOpen0 MetatileID = 0x23A
	MetatileTrickHousePuzzleRedDoorVOpen1 MetatileID = 0x242
	MetatileTrickHousePuzzleRedDoorVRetracted MetatileID = 0x24A
	MetatileTrickHousePuzzleStairsDown MetatileID = 0x20B

	// gTileset_Underwater
	MetatileUnderwaterFloorShadow MetatileID = 0x228
	MetatileUnderwaterRockWall MetatileID = 0x21E

	// gTileset_VermilionCity
	MetatileVermilionCityDoor MetatileID = 0x29E
	MetatileVermilionCitySSAnneWarp MetatileID = 0x2E1

	// gTileset_VermilionGym
	MetatileVermilionGymBeamMidBottom MetatileID = 0x28D
	MetatileVermilionGymBeamMidBottomHalfOn MetatileID = 0x2C5
	MetatileVermilionGymBeamMidTop MetatileID = 0x285
	MetatileVermilionGymBeamMidTopHalfOn MetatileID = 0x2BD
	MetatileVermilionGymBeamNodeBottomLeftEdgeHalfOn MetatileID = 0x2C4
	MetatileVermilionGymBeamNodeBottomLeftEdgeOff MetatileID = 0x29C
	MetatileVermilionGymBeamNodeBottomLeftEdgeOn MetatileID = 0x2B2
	MetatileVermilionGymBeamNodeBottomLeftHalfOn MetatileID = 0x2C3
	MetatileVermilionGymBeamNodeBottomLeftOff MetatileID = 0x29B
	MetatileVermilionGymBeamNodeBottomLeftOn MetatileID = 0x2B1
	MetatileVermilionGymBeamNodeBottomRightEdgeHalfOn MetatileID = 0x2C6
	MetatileVermilionGymBeamNodeBottomRightEdgeOff MetatileID = 0x29D
	MetatileVermilionGymBeamNodeBottomRightEdgeOn MetatileID = 0x2B3
	MetatileVermilionGymBeamNodeBottomRightHalfOn MetatileID = 0x2C7
	MetatileVermilionGymBeamNodeBottomRightOff MetatileID = 0x29E
	MetatileVermilionGymBeamNodeBottomRightOn MetatileID = 0x2B4
	MetatileVermilionGymBeamNodeTopLeftEdgeHalfOn MetatileID = 0x2BC
	MetatileVermilionGymBeamNodeTopLeftEdgeOff MetatileID = 0x294
	MetatileVermilionGymBeamNodeTopLeftEdgeOn MetatileID = 0x2AA
	MetatileVermilionGymBeamNodeTopLeftHalfOn MetatileID = 0x2BB
	MetatileVermilionGymBeamNodeTopLeftOff MetatileID = 0x293
	MetatileVermilionGymBeamNodeTopLeftOn MetatileID = 0x2A9
	MetatileVermilionGymBeamNodeTopRightEdgeHalfOn MetatileID = 0x2BE
	MetatileVermilionGymBeamNodeTopRightEdgeOff MetatileID = 0x295
	MetatileVermilionGymBeamNodeTopRightEdgeOn MetatileID = 0x2AB
	MetatileVermilionGymBeamNodeTopRightHalfOn MetatileID = 0x2BF
	MetatileVermilionGymBeamNodeTopRightOff MetatileID = 0x296
	MetatileVermilionGymBeamNodeTopRightOn MetatileID = 0x2AC
	MetatileVermilionGymFloor MetatileID = 0x281

	// gTileset_ViridianCity
	MetatileViridianCityDoor MetatileID = 0x299

	// gTileset_ViridianForest
	MetatileViridianForestHugeTreeTopMiddleGrass MetatileID = 0x284
	MetatileViridianForestHugeTreeTopMiddleMowed MetatileID = 0x281

	// Other
	MetatileGeneralFrlgCalmWater MetatileID = 0x12B
	MetatileGeneralFrlgDoor MetatileID = 0x03D
	MetatileGeneralFrlgPlainGrass MetatileID = 0x00D
	MetatileGeneralFrlgPlainMowed MetatileID = 0x001
	MetatileGeneralFrlgSlidingDoubleDoor MetatileID = 0x15B
	MetatileGeneralFrlgSlidingSingleDoor MetatileID = 0x062
	MetatileGeneralFrlgThinTreeTopGrass MetatileID = 0x00A
	MetatileGeneralFrlgThinTreeTopMowed MetatileID = 0x013
	MetatileGeneralFrlgWideTreeTopLeftGrass MetatileID = 0x00B
	MetatileGeneralFrlgWideTreeTopLeftMowed MetatileID = 0x00E
	MetatileGeneralFrlgWideTreeTopRightGrass MetatileID = 0x00C
	MetatileGeneralFrlgWideTreeTopRightMowed MetatileID = 0x00F
	MetatileRSCaveCrackedFloor MetatileID = 0x22F
	MetatileRSCaveCrackedFloorHole MetatileID = 0x206
	MetatileRSMossdeepGymRedArrowDown MetatileID = 0x205
	MetatileRSMossdeepGymRedArrowLeft MetatileID = 0x20C
	MetatileRSMossdeepGymRedArrowRight MetatileID = 0x204
	MetatileRSMossdeepGymRedArrowUp MetatileID = 0x20D
	MetatileRSMossdeepGymSwitchDown MetatileID = 0x239
	MetatileRSMossdeepGymSwitchUp MetatileID = 0x238
)