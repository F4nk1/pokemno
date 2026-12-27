// PBH Ref: include/constants/battle_frontier.h

package constants

// FrontierChallenge codifica un reto del Frente Batalla combinando instalación y modo.
// Equivale a `#define FRONTIER_CHALLENGE(facility, mode) ((facility << 8) + mode)`.
func FrontierChallenge(facility FrontierFacility, mode FrontierMode) uint16 {
	return (uint16(facility) << 8) + uint16(mode)
}

// FrontierFacility identifica las instalaciones del Frente Batalla (FRONTIER_FACILITY_*).
type FrontierFacility uint8

const (
	FrontierFacilityTower   FrontierFacility = 0
	FrontierFacilityDome    FrontierFacility = 1
	FrontierFacilityPalace  FrontierFacility = 2 // also Verdanturf Tent
	FrontierFacilityArena   FrontierFacility = 3 // also Fallarbor Tent
	FrontierFacilityFactory FrontierFacility = 4 // also Slateport Tent
	FrontierFacilityPike    FrontierFacility = 5
	FrontierFacilityPyramid FrontierFacility = 6
	NumFrontierFacilities   FrontierFacility = 7

	// VAR_FRONTIER_FACILITY is re-used for the below facilities as well
	FacilityLinkContest     FrontierFacility = 7
	FacilityUnionRoom       FrontierFacility = 8
	FacilityMultiOrEReader  FrontierFacility = 9 // Direct Corner multi battles, multi battle with Steven, and e-Reader battles
)

// FrontierMode identifica los modos de combate del Frente Batalla (FRONTIER_MODE_*).
type FrontierMode uint8

const (
	FrontierModeSingles    FrontierMode = 0
	FrontierModeDoubles    FrontierMode = 1
	FrontierModeMultis     FrontierMode = 2
	FrontierModeLinkMultis FrontierMode = 3
	FrontierModeCount      FrontierMode = 4
)

// ChallengeStatus identifica los estados de un reto (CHALLENGE_STATUS_*).
type ChallengeStatus uint8

const (
	ChallengeStatusSaving ChallengeStatus = 1
	ChallengeStatusPaused ChallengeStatus = 2
	ChallengeStatusWon    ChallengeStatus = 3
	ChallengeStatusLost   ChallengeStatus = 4
)

// SpecialBattle identifica combates especiales de entrenador (SPECIAL_BATTLE_*).
type SpecialBattle uint8

const (
	SpecialBattleSecretBase SpecialBattle = 1
	SpecialBattleEReader    SpecialBattle = 2
	SpecialBattleMulti      SpecialBattle = 3
)

// FacilityBattle identifica los combates por instalación (FACILITY_BATTLE_*).
type FacilityBattle uint8

const (
	FacilityBattleTower       FacilityBattle = 0
	FacilityBattleDome        FacilityBattle = 1
	FacilityBattlePalace      FacilityBattle = 2
	FacilityBattleArena       FacilityBattle = 3
	FacilityBattleFactory     FacilityBattle = 4
	FacilityBattlePikeSingle  FacilityBattle = 5
	FacilityBattlePikeDouble  FacilityBattle = 6
	FacilityBattlePyramid     FacilityBattle = 7
	FacilityBattleTrainerHill FacilityBattle = 8
)

const (
	MaxBattleFrontierPoints = 9999
	MaxStreak               = 9999

	FrontierMaxLevel50   = 50
	FrontierMinLevelOpen = 60
	FrontierMaxLevelOpen = MaxLevel // Definida en include/constants/pokemon.h

	// This is the default number of battles (or floors, in Battle Pyramid) per challenge.
	// There are 2 facilities that differ: Battle Dome (DomeRoundsCount) and Battle Pike (NumPikeRooms).
	FrontierStagesPerChallenge = 7
)

// RankingHallFacility identifica el orden continuo de récords del Ranking Hall.
// The order is important for this set so that all the non-link records can be continuous.
type RankingHallFacility uint8

const (
	RankingHallTowerSingles RankingHallFacility = 0
	RankingHallTowerDoubles RankingHallFacility = 1
	RankingHallTowerMultis  RankingHallFacility = 2
	RankingHallDome         RankingHallFacility = 3
	RankingHallPalace       RankingHallFacility = 4
	RankingHallArena        RankingHallFacility = 5
	RankingHallFactory      RankingHallFacility = 6
	RankingHallPike         RankingHallFacility = 7
	RankingHallPyramid      RankingHallFacility = 8
	RankingHallTowerLink    RankingHallFacility = 9
)

// FrontierManiacFacility identifica las instalaciones del Maníaco del Frente.
type FrontierManiacFacility uint8

const (
	FrontierManiacTowerSingles  FrontierManiacFacility = 0
	FrontierManiacTowerDoubles  FrontierManiacFacility = 1
	FrontierManiacTowerMultis   FrontierManiacFacility = 2
	FrontierManiacTowerLink     FrontierManiacFacility = 3
	FrontierManiacDome          FrontierManiacFacility = 4
	FrontierManiacFactory       FrontierManiacFacility = 5
	FrontierManiacPalace        FrontierManiacFacility = 6
	FrontierManiacArena         FrontierManiacFacility = 7
	FrontierManiacPike          FrontierManiacFacility = 8
	FrontierManiacPyramid       FrontierManiacFacility = 9
	FrontierManiacFacilityCount FrontierManiacFacility = 10
)

const FrontierManiacMessageCount = 3

// FrontierShow identifica los programas de TV del Frente Batalla (FRONTIER_SHOW_*).
type FrontierShow uint8

const (
	FrontierShowTowerSingles     FrontierShow = 1
	FrontierShowTowerDoubles     FrontierShow = 2
	FrontierShowTowerMultis      FrontierShow = 3
	FrontierShowTowerLinkMultis  FrontierShow = 4
	FrontierShowDomeSingles      FrontierShow = 5
	FrontierShowDomeDoubles      FrontierShow = 6
	FrontierShowFactorySingles   FrontierShow = 7
	FrontierShowFactoryDoubles   FrontierShow = 8
	FrontierShowPike             FrontierShow = 9
	FrontierShowArena            FrontierShow = 10
	FrontierShowPalaceSingles    FrontierShow = 11
	FrontierShowPalaceDoubles    FrontierShow = 12
	FrontierShowPyramid          FrontierShow = 13
)

// FrontierGamblerState identifica el estado de apuesta del Apostador del Frente.
type FrontierGamblerState uint8

const (
	FrontierGamblerWaiting   FrontierGamblerState = 0
	FrontierGamblerPlacedBet FrontierGamblerState = 1
	FrontierGamblerWon       FrontierGamblerState = 2
	FrontierGamblerLost      FrontierGamblerState = 3
)

// FrontierGamblerBet identifica las opciones de apuesta.
type FrontierGamblerBet uint8

const (
	FrontierGamblerBet5      FrontierGamblerBet = 0
	FrontierGamblerBet10     FrontierGamblerBet = 1
	FrontierGamblerBet15     FrontierGamblerBet = 2
	FrontierGamblerBetCancel FrontierGamblerBet = 3
)

const FrontierGamblerChallengeCount = 12

// ExchangeCornerClerk identifica los dependientes del Rincón de Canje.
type ExchangeCornerClerk uint8

const (
	ExchangeCornerDecor1Clerk   ExchangeCornerClerk = 0
	ExchangeCornerDecor2Clerk   ExchangeCornerClerk = 1
	ExchangeCornerVitaminClerk  ExchangeCornerClerk = 2
	ExchangeCornerHoldItemClerk ExchangeCornerClerk = 3
)

// FrontierEVSpread representa flags de reparto de EVs (unused en PBH original).
type FrontierEVSpread uint8

const (
	FEVSpreadHP        FrontierEVSpread = 1 << 0
	FEVSpreadAttack    FrontierEVSpread = 1 << 1
	FEVSpreadDefense   FrontierEVSpread = 1 << 2
	FEVSpreadSpeed     FrontierEVSpread = 1 << 3
	FEVSpreadSpAttack  FrontierEVSpread = 1 << 4
	FEVSpreadSpDefense FrontierEVSpread = 1 << 5
)

// CreateFacilityMonFlag representa flags para CreateFacilityMon.
type CreateFacilityMonFlag uint8

const (
	FlagFrontierMonFactory CreateFacilityMonFlag = 1 << 0
)