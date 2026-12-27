// PBH Ref: include/constants/script_menu.h
package constants

// MultiBPressed es el valor devuelto por un menú multichoice cuando el jugador cancela (botón B).
const MultiBPressed uint8 = 127

// MultichoiceID identifica los menús de selección múltiple usados por scripts de overworld.
type MultichoiceID uint8

const (
	MultiBrineyOnDewford MultichoiceID = iota
	MultiPC
	MultiEnterInfo
	MultiContestInfo
	MultiContestType
	MultiBasePCNoRegistry
	MultiBasePCWithRegistry
	MultiRegisterMenu
	MultiSSTidalLilycove
	MultiFrontierPassInfo
	MultiBike
	MultiStatusInfo
	MultiBrineyOffDewford
	MultiViewedPaintings
	MultiYesNoInfo
	MultiBattleMode
	MultiChallengeInfo
	MultiLevelMode
	MultiMechadoll1Q1
	MultiMechadoll1Q2
	MultiMechadoll1Q3
	MultiMechadoll2Q1
	MultiMechadoll2Q2
	MultiMechadoll2Q3
	MultiMechadoll3Q1
	MultiMechadoll3Q2
	MultiMechadoll3Q3
	MultiMechadoll4Q1
	MultiMechadoll4Q2
	MultiMechadoll4Q3
	MultiMechadoll5Q1
	MultiMechadoll5Q2
	MultiMechadoll5Q3
	MultiVendingMachine
	MultiMachBikeInfo
	MultiAcroBikeInfo
	MultiSatisfaction
	MultiSternDeepsea
	MultiGameCornerDolls
	MultiGameCornerCoins
	MultiHowsFishing
	MultiSSTidalSlateportWithBF
	MultiSSTidalBattleFrontier
	MultiRightLeft
	MultiGameCornerTMs
	MultiSSTidalSlateportNoBF
	MultiFloors
	MultiShardsR
	MultiShardsY
	MultiShardsRY
	MultiShardsB
	MultiShardsRB
	MultiShardsYB
	MultiShardsRYB
	MultiShardsG
	MultiShardsRG
	MultiShardsYG
	MultiShardsRYG
	MultiShardsBG
	MultiShardsRBG
	MultiShardsYBG
	MultiShardsRYBG
	MultiTourneyWithRecord
	MultiCableClubNoRecordMix
	MultiWirelessNoRecordBerry
	MultiCableClubWithRecordMix
	MultiWirelessNoBerry
	MultiWirelessNoRecord
	MultiWirelessAllServices
	MultiWirelessMinigame
	MultiLinkLeader
	MultiContestRank
	MultiFrontierItemChoose
	MultiLinkContestInfo
	MultiLinkContestMode
	MultiForcedStartMenu
	MultiFrontierGamblerBet
	MultiTent
	MultiFossil
	MultiYesNo
	MultiFrontierRules
	MultiBattleArenaRules
	MultiBattleTowerRules
	MultiBattleDomeRules
	MultiBattleFactoryRules
	MultiBattlePalaceRules
	MultiBattlePyramidRules
	MultiBattlePikeRules
	MultiGoOnRecordRestRetire
	MultiGoOnRestRetire
	MultiGoOnRecordRetire
	MultiGoOnRetire
	MultiTourneyNoRecord
	MultiTVLati
	MultiBattleTowerFeelings
	MultiWheresRayquaza
	MultiSlateportTentRules
	MultiFallarborTentRules
	MultiTagMatchType
	MultiBerryPlot
	MultiBikeShop
	MultiEeveelutions
	MultiIsland23
	MultiIsland13
	MultiIsland12
	MultiSeviiNavel
	MultiSeviiBirth
	MultiSeviiNavelBirth
	MultiSeagallop123
	MultiSeagallopV23
	MultiSeagallopV13
	MultiSeagallopV12
	MultiSeagallopVermilion
	MultiGameCornerPokemonPrizes
	MultiGameCornerTMPrizes
	MultiGameCornerBattleItemPrizes
	MultiDeptStoreElevator
	MultiGameCornerCoinPurchaseCounter
	MultiLinkedDirectUnion
	MultiCeladonVendingMachine
	MultiThirstyGirlFreshWater
	MultiThirstyGirlSodaPop
	MultiThirstyGirlFreshWaterSodaPop
	MultiThirstyGirlLemonade
	MultiThirstyGirlFreshWaterLemonade
	MultiThirstyGirlSodaPopLemonade
	MultiThirstyGirlFreshWaterSodaPopLemonade
	MultiRocketHideoutElevator
	MultiHelix
	MultiDome
	MultiAmber
	MultiHelixAmber
	MultiDomeAmber
	MultiMushrooms
	MultiRooftopB1F
	MultiTrainerTowerMode
	MultiTrainerCardIconTint
	MultiHOFQuit
	MultiEggsQuit
	MultiVictoriesQuit
	MultiHOFEggsQuit
	MultiHOFVictoriesQuit
	MultiEggsVictoriesQuit
	MultiHOFEggsVictoriesQuit

	MultiNone
)

// SSTidalSelection representa las selecciones del menú multichoice del S.S. Tidal en Lilycove.
type SSTidalSelection uint8

const (
	SSTidalSelectionSlateport SSTidalSelection = iota
	SSTidalSelectionBattleFrontier
	SSTidalSelectionSouthernIsland
	SSTidalSelectionNavelRock
	SSTidalSelectionBirthIsland
	SSTidalSelectionFarawayIsland
	SSTidalSelectionExit
	SSTidalSelectionCount
)

// StdStringID identifica cadenas estándar referenciadas por scripts de menú.
type StdStringID uint8

const (
	StdStringCool StdStringID = iota
	StdStringBeauty
	StdStringCute
	StdStringSmart
	StdStringTough
	StdStringNormal
	StdStringSuper
	StdStringHyper
	StdStringMaster
	StdStringCool2
	StdStringBeauty2
	StdStringCute2
	StdStringSmart2
	StdStringTough2
	StdStringItems
	StdStringKeyItems
	StdStringPokeBalls
	StdStringTMHMs
	StdStringBerries
	StdStringSingle
	StdStringDouble
	StdStringMulti
	StdStringMultiLink
	StdStringBattleTower
	StdStringBattleDome
	StdStringBattleFactory
	StdStringBattlePalace
	StdStringBattleArena
	StdStringBattlePike
	StdStringBattlePyramid
	StdStringBoulderBadge
	StdStringCascadeBadge
	StdStringThunderBadge
	StdStringRainbowBadge
	StdStringSoulBadge
	StdStringMarshBadge
	StdStringVolcanoBadge
	StdStringEarthBadge
	StdStringCoins
)

// DynMultichoiceCallback identifica los callbacks para menús multichoice dinámicos.
type DynMultichoiceCallback uint8

const (
	DynMultichoiceCBDebug    DynMultichoiceCallback = 0
	DynMultichoiceCBShowItem DynMultichoiceCallback = 1
	DynMultichoiceCBNone     DynMultichoiceCallback = 255
)