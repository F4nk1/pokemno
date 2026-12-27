// PBH Ref: include/constants/vars.h

package constants

// VarID identifica una variable persistente, temporal, especial o de testing de scripts.
// Nota: vars_frlg.h queda pospuesto ([pospuesto] [frlg]).
type VarID uint16

const VarsStart VarID = 0x4000

// Variables temporales: las primeras 0x10 variables se limpian cada vez que se carga un mapa.
const (
	TempVarsStart VarID = 0x4000
	VarTemp0 = TempVarsStart + 0x0
	VarTemp1 = TempVarsStart + 0x1
	VarTemp2 = TempVarsStart + 0x2
	VarTemp3 = TempVarsStart + 0x3 // Note: Used when the player checks a TV
	VarTemp4 = TempVarsStart + 0x4
	VarTemp5 = TempVarsStart + 0x5
	VarTemp6 = TempVarsStart + 0x6
	VarTemp7 = TempVarsStart + 0x7
	VarTemp8 = TempVarsStart + 0x8
	VarTemp9 = TempVarsStart + 0x9
	VarTempA = TempVarsStart + 0xA
	VarTempB = TempVarsStart + 0xB
	VarTempC = TempVarsStart + 0xC
	VarTempD = TempVarsStart + 0xD
	VarTempE = TempVarsStart + 0xE
	VarTempF = TempVarsStart + 0xF
	TempVarsEnd = VarTempF
)

const NumTempVars = int(TempVarsEnd - TempVarsStart + 1)

// Variables de ID gráfico dinámico de objetos en mapa (0x4010..0x401F).
// Ejemplo: el sprite del rival se asigna dinámicamente según el género del jugador.
const (
	VarObjGFXID0 VarID = 0x4010 + iota
	VarObjGFXID1
	VarObjGFXID2
	VarObjGFXID3
	VarObjGFXID4
	VarObjGFXID5
	VarObjGFXID6
	VarObjGFXID7
	VarObjGFXID8
	VarObjGFXID9
	VarObjGFXIDA
	VarObjGFXIDB
	VarObjGFXIDC
	VarObjGFXIDD
	VarObjGFXIDE
	VarObjGFXIDF
)

// Variables persistentes de propósito general (0x4020..0x40FF).
const (
	VarRecycleGoods VarID = 0x4020 + iota
	VarRepelStepCount
	VarIceStepCount
	VarStarterMon // 0=Treecko, 1=Torchic, 2=Mudkip
	VarMirageRndH
	VarMirageRndL
	VarSecretBaseMap
	VarCyclingRoadRecordCollisions
	VarCyclingRoadRecordTimeL
	VarCyclingRoadRecordTimeH
	VarFriendshipStepCounter
	VarPoisonStepCounter
	VarResetRTCEnable
	VarEnigmaBerryAvailable
	VarWonderNewsStepCounter
	VarFrontierManiacFacility
	VarFrontierGamblerChallenge
	VarFrontierGamblerSetChallenge
	VarFrontierGamblerAmountBet
	VarFrontierGamblerState
	VarDeoxysRockStepCount
	VarDeoxysRockLevel
	VarPCBoxToSendMon
	VarAbnormalWeatherLocation
	VarAbnormalWeatherStepCounter
	VarShouldEndAbnormalWeather
	VarFarawayIslandStepCounter
	VarRegiceSteps1
	VarRegiceSteps2
	VarRegiceSteps3
	VarAlteringCaveWildSet
	VarDistributeEonTicket // This var is read and written, but is always zero. The only way to obtain the Eon Ticket in Emerald is via Record Mixing
	VarDays
	VarFanclubFanCounter
	VarFanclubLoseFanTimer
	VarDeptStoreFloor
	VarTrickHouseLevel
	VarPokelotPrizeItem
	VarNationalDex
	VarSeedotSizeRecord
	VarAshGatherCount
	VarBirchState
	VarCruiseStepCount
	VarPokelotRnd1
	VarPokelotRnd2
	VarPokelotPrizePlace
	VarUnused0x404E // Unused Var
	VarLotadSizeRecord
	VarLittlerootTownState
	VarOldaleTownState
	VarDewfordTownState // Unused Var
	VarLavaridgeTownState
	VarCurrentSecretBase // was probably allocated for VAR_FALLARBOR_TOWN_STATE at one point
	VarVerdanturfTownState // Unused Var
	VarPacifidlogTownState // Unused Var
	VarPetalburgCityState
	VarSlateportCityState
	VarMauvilleCityState // Unused Var
	VarRustboroCityState
	VarFortreeCityState // Unused Var
	VarLilycoveCityState // Unused Var
	VarMossdeepCityState
	VarSootopolisCityState
	VarEverGrandeCityState // Unused Var
	VarRoute101State
	VarRoute102State // Unused Var
	VarRoute103State // Unused Var
	VarRoute104State
	VarRoute105State // Unused Var
	VarRoute106State // Unused Var
	VarRoute107State // Unused Var
	VarRoute108State // Unused Var
	VarRoute109State // Unused Var
	VarRoute110State
	VarRoute111State // Unused Var
	VarRoute112State // Unused Var
	VarRoute113State // Unused Var
	VarRoute114State // Unused Var
	VarRoute115State // Unused Var
	VarRoute116State
	VarRoute117State // Unused Var
	VarRoute118State
	VarRoute119State
	VarRoute120State // Unused Var
	VarRoute121State
	VarRoute122State // Unused Var
	VarRoute123State // Unused Var
	VarRoute124State // Unused Var
	VarRoute125State // Unused Var
	VarRoute126State // Unused Var
	VarRoute127State // Unused Var
	VarRoute128State
	VarRoute129State // Unused Var
	VarRoute130State // Unused Var
	VarRoute131State // Unused Var
	VarRoute132State // Unused Var
	VarRoute133State // Unused Var
	VarRoute134State // Unused Var
	VarLittlerootHousesStateMay
	VarUnused0x4083 // Unused Var
	VarBirchLabState
	VarPetalburgGymState // 0-1: Wally tutorial, 2-6: 0-4 badges, 7: Defeated Norman, 8: Rematch Norman
	VarContestHallState
	VarCableClubState
	VarContestType
	VarSecretBaseInitialized
	VarContestPrizePickup
	VarUnused0x408B // Unused Var
	VarLittlerootHousesStateBrendan
	VarLittlerootRivalState
	VarBoardBrineyBoatState
	VarDevonCorp3FState
	VarBrineyHouseState
	VarUnused0x4091 // Unused Var
	VarLittlerootIntroState
	VarMauvilleGymState
	VarLilycoveMuseum2FState
	VarLilycoveFanClubState
	VarBrineyLocation
	VarInitSecretBase
	VarPetalburgWoodsState
	VarLilycoveContestLobbyState
	VarRusturfTunnelState
	VarUnused0x409B // Unused Var
	VarElite4State
	VarUnused0x409D // Unused Var
	VarMossdeepSpaceCenterStairGuardState
	VarMossdeepSpaceCenterState
	VarSlateportHarborState
	VarUnused0x40A1 // Unused var
	VarSeafloorCavernState
	VarCableCarStationState
	VarSafariZoneState // 0: In or out of SZ, 1: Player exiting SZ, 2: Player entering SZ
	VarTrickHouseBeingWatchedState
	VarTrickHouseFoundTrickMaster
	VarTrickHouseEntranceState
	VarUnused0x40A8 // Unused Var
	VarCyclingChallengeState
	VarSlateportMuseum1FState
	VarTrickHousePuzzle1State
	VarTrickHousePuzzle2State
	VarTrickHousePuzzle3State
	VarTrickHousePuzzle4State
	VarTrickHousePuzzle5State
	VarTrickHousePuzzle6State
	VarTrickHousePuzzle7State
	VarTrickHousePuzzle8State
	VarWeatherInstituteState
	VarSSTidalState
	VarTrickHouseEnterFromCorridor
	VarTrickHousePuzzle7State2 // Leftover from RS, never set
	VarSlateportFanClubState
	VarUnused0x40B8 // Unused Var
	VarMtPyreState
	VarNewMauvilleState
	VarUnused0x40BB // Unused Var
	VarBravoTrainerBattleTowerOn
	VarJaggedPassAshWeather
	VarGlassWorkshopState
	VarMeteorFallsState
	VarSootopolisMysteryEventsState
	VarTrickHousePrizePickup
	VarPacifidlogTMReceivedDay
	VarVictoryRoad1FState
	VarFossilResurrectionState
	VarWhichFossilRevived
	VarStevensHouseState
	VarOldaleRivalState
	VarJaggedPassState
	VarScottPetalburgEncounter
	VarSkyPillarState
	VarMirageTowerState
	VarFossilManiacState
	VarCableClubTutorialState
	VarFrontierBattleMode
	VarFrontierFacility
	VarHasEnteredBattleFrontier // Var is used like a flag.
	VarScottState
	VarSlateportOutsideMuseumState
	VarDexUpgradeJohtoStarterState
	VarSSTidalScottState // Always equal to FLAG_MET_SCOTT_ON_SS_TIDAL
	VarRoamerPokemon // 0 = Latias, 1 = Latios
	VarTrainerHillIsActive
	VarSkyPillarRayquazaCryDone
	VarSootopolisWallaceState
	VarHasTalkedToSeafloorCavernEntranceGrunt
	VarRegisterBirchState
	VarUnused0x40DB // Unused Var
	VarUnused0x40DC // Unused Var
	VarGiftPichuSlot
	VarGiftUnused1 // Var is written to, but never read
	VarGiftUnused2 // Var is written to, but never read
	VarGiftUnused3 // Var is written to, but never read
	VarGiftUnused4 // Var is written to, but never read
	VarGiftUnused5 // Var is written to, but never read
	VarGiftUnused6 // Var is written to, but never read
	VarGiftUnused7 // var is written to, but never read
	VarUnused0x40E5 // Unused Var
	VarDailySlots
	VarDailyWilds
	VarDailyBlender
	VarDailyPlantedBerries
	VarDailyPickedBerries
	VarDailyRoulette
	VarSecretBaseStepCounter // Used by Secret Base TV programs
	VarSecretBaseLastItemUsed // Used by Secret Base TV programs
	VarSecretBaseLowTVFlags // Used by Secret Base TV programs
	VarSecretBaseHighTVFlags // Used by Secret Base TV programs
	VarSecretBaseIsNotLocal // Set to TRUE while in another player's secret base.
	VarDailyBP
	VarWallyCallStepCounter
	VarScottFortreeCallStepCounter
	VarRoxanneCallStepCounter
	VarScottBFCallStepCounter
	VarRivalRayquazaCallStepCounter
	VarUnused0x40F7 // Unused Var
	VarUnused0x40F8 // Unused Var
	VarUnused0x40F9 // Unused Var
	VarUnused0x40FA // Unused Var
	VarUnused0x40FB // Unused Var
	VarUnused0x40FC // Unused Var
	VarUnused0x40FD // Unused Var
	VarUnused0x40FE // Unused Var
	VarUnused0x40FF // Unused Var
)

const (
	VarsEnd   VarID = 0x40FF
	VarsCount       = int(VarsEnd - VarsStart + 1)
)

// Variables especiales (0x8000..0x8015): parámetros y valores de retorno de comandos de script.
const SpecialVarsStart VarID = 0x8000

const (
	Var0x8000 VarID = 0x8000 + iota
	Var0x8001
	Var0x8002
	Var0x8003
	Var0x8004
	Var0x8005
	Var0x8006
	Var0x8007
	Var0x8008
	Var0x8009
	Var0x800A
	Var0x800B
	VarFacing
	VarResult
	VarItemID
	VarLastTalked
	VarContestRank
	VarContestCategory
	VarMonBoxID
	VarMonBoxPos
	VarUnused0x8014
	VarTrainerBattleOpponentA // Alias of TRAINER_BATTLE_PARAM.opponentA
)

const SpecialVarsEnd VarID = 0x8015

// Pseudo-variable de trigger: ejecuta el script con RunScriptImmediately en lugar del
// contexto global de scripts (más rápido, sin cutscenes ni comandos wait; usado en climas).
const TriggerRunImmediately VarID = 0

// Alias de variables temporales.
const (
	VarTempChallengeStatus = VarTemp0
	VarTempMixedRecords = VarTemp0
	VarTempRecordMixGiftItem = VarTemp1
	VarTempPlayingPyramidMusic = VarTempE
	VarTempFrontierTutorSelection = VarTempD
	VarTempFrontierTutorID = VarTempE
	VarTempTransferredSpecies = VarTemp1
)

// Variables de testing (protegidas por #if TESTING en PBH; expuestas sin acoplamiento para [P12] test).
const (
	TestingVarsStart VarID = 0x9000
	TestingVarDifficulty = TestingVarsStart + 0x0
	TestingVarTrainerSlides = TestingVarsStart + 0x1
	TestingVarUnused2 = TestingVarsStart + 0x2
	TestingVarUnused3 = TestingVarsStart + 0x3
	TestingVarUnused4 = TestingVarsStart + 0x4
	TestingVarUnused5 = TestingVarsStart + 0x5
	TestingVarUnused6 = TestingVarsStart + 0x6
	TestingVarUnused7 = TestingVarsStart + 0x7
)