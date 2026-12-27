// PBH Ref: include/constants/field_specials.h
package constants

// PC Locations
type PCLocation uint8

const (
	PCLocationOther PCLocation = iota
	PCLocationBrendansHouse
	PCLocationMaysHouse
	PCLocationPlayerHouseFRLG
)

// SS Tidal Locations
type SSTidalLocation uint8

const (
	SSTidalLocationCurrents SSTidalLocation = iota
	SSTidalLocationSlateport
	SSTidalLocationLilycove
	SSTidalLocationRoute124
	SSTidalLocationRoute131
)

type SSTidalState uint8

const (
	SSTidalBoardSlateport SSTidalState = 1 + iota
	SSTidalDepartSlateport
	SSTidalHalfwayLilycove
	SSTidalLandLilycove
	SSTidalBoardLilycove
	SSTidalDepartLilycove
	SSTidalHalfwaySlateport
	SSTidalLandSlateport
	SSTidalExitCurrentsRight
	SSTidalExitCurrentsLeft
)

const SSTidalMaxSteps uint16 = 205

// Scrollable Multichoice Menus
type ScrollMulti uint8

const (
	ScrollMultiNone ScrollMulti = iota
	ScrollMultiGlassWorkshopVendor
	ScrollMultiPokemonFanClubRater
	ScrollMultiBFExchangeCornerDecorVendor1
	ScrollMultiBFExchangeCornerDecorVendor2
	ScrollMultiBFExchangeCornerVitaminVendor
	ScrollMultiBFExchangeCornerHoldItemVendor
	ScrollMultiBerryPowderVendor
	ScrollMultiBFReceptionist
	ScrollMultiBFMoveTutor1
	ScrollMultiBFMoveTutor2
	ScrollMultiSSTidalDestination
	ScrollMultiBattleTentRules
	ScrollMultiBadges
	ScrollMultiSilphCoFloors
)

const (
	MaxScrollMultiOnScreen uint8 = 6
	MaxScrollMultiLength   uint8 = 16
)

// Dept Store Floor Numbers
type DeptStoreFloorNumber uint8

const (
	DeptStoreFloorNumB4F DeptStoreFloorNumber = iota
	DeptStoreFloorNumB3F
	DeptStoreFloorNumB2F
	DeptStoreFloorNumB1F
	DeptStoreFloorNum1F
	DeptStoreFloorNum2F
	DeptStoreFloorNum3F
	DeptStoreFloorNum4F
	DeptStoreFloorNum5F
	DeptStoreFloorNum6F
	DeptStoreFloorNum7F
	DeptStoreFloorNum8F
	DeptStoreFloorNum9F
	DeptStoreFloorNum10F
	DeptStoreFloorNum11F
	DeptStoreFloorNumRooftop
)

// Lilycove Pokémon Trainer Fan Club
// Nota: NumTrainerFanClubMembers vive en trainer_fan_club.go.

type FanClubFlag uint8

const (
	FanClubFlagGotFirstFans FanClubFlag = 7 + iota
	FanClubFlagMember1
	FanClubFlagMember2
	FanClubFlagMember3
	FanClubFlagMember4
	FanClubFlagMember5
	FanClubFlagMember6
	FanClubFlagMember7
	FanClubFlagMember8
)
type FanCounter uint8

const (
	FanCounterDefeatedDrake FanCounter = iota
	FanCounterBattledAtBase
	FanCounterFinishedContest
	FanCounterUsedBattleTower
)

// Return values for DoDeoxysRockInteraction
type DeoxysRockResult uint8

const (
	DeoxysRockFailed DeoxysRockResult = iota
	DeoxysRockProgressed
	DeoxysRockSolved
	DeoxysRockComplete
)

type PartyScreenMode uint8

const (
	OpenPartyScreen PartyScreenMode = iota
	NoPartyScreen
)

type ObjectPositionMode uint8

const (
	CurrentPosition ObjectPositionMode = iota
	TemplatePosition
)