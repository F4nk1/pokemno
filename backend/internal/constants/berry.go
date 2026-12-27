// PBH Ref: include/constants/berry.h

package constants

const BerryNone = 0

// BerryFirmness identifica la firmeza de una baya.
type BerryFirmness uint8

const (
	BerryFirmnessUnknown BerryFirmness = iota
	BerryFirmnessVerySoft
	BerryFirmnessSoft
	BerryFirmnessHard
	BerryFirmnessVeryHard
	BerryFirmnessSuperHard
)

// BerryColor identifica el color de una baya.
type BerryColor uint8

const (
	BerryColorRed BerryColor = iota
	BerryColorBlue
	BerryColorPurple
	BerryColorGreen
	BerryColorYellow
	BerryColorPink
)

// Flavor identifica los sabores de bayas y Pokécubos.
type Flavor uint8

const (
	FlavorSpicy Flavor = iota
	FlavorDry
	FlavorSweet
	FlavorBitter
	FlavorSour
	FlavorCount
)

// BerryStage identifica la etapa de crecimiento de un árbol de bayas.
type BerryStage uint8

const (
	BerryStageNoBerry   BerryStage = 0   // there is no tree planted and the soil is completely flat.
	BerryStagePlanted   BerryStage = 1
	BerryStageSprouted  BerryStage = 2
	BerryStageTaller    BerryStage = 3
	BerryStageFlowering BerryStage = 4
	BerryStageBerries   BerryStage = 5
	BerryStageTrunk     BerryStage = 6   // These follow BERRY_STAGE_BERRIES to preserve save compatibility
	BerryStageBudding   BerryStage = 7
	BerryStageSparkling BerryStage = 255
)

// Berries can be watered in the following stages:
// - BerryStagePlanted
// - BerryStageSprouted
// - BerryStageTaller
// - BerryStageFlowering
const NumWaterStages = 4

// BerryTreeID identifica los árboles de bayas (índices en SaveBlock1.berryTrees).
// Named for whatever berry is initially planted there on a new game.
// Those with no initial berry are named "soil".
type BerryTreeID uint8

const (
	BerryTreeRoute102Pecha    BerryTreeID = 1
	BerryTreeRoute102Oran     BerryTreeID = 2
	BerryTreeRoute104Soil1    BerryTreeID = 3
	BerryTreeRoute104Oran1    BerryTreeID = 4
	BerryTreeRoute103Cheri1   BerryTreeID = 5
	BerryTreeRoute103Leppa    BerryTreeID = 6
	BerryTreeRoute103Cheri2   BerryTreeID = 7
	BerryTreeRoute104Cheri1   BerryTreeID = 8
	BerryTreeRoute104Soil2    BerryTreeID = 9
	BerryTreeRoute104Leppa    BerryTreeID = 10
	BerryTreeRoute104Oran2    BerryTreeID = 11
	BerryTreeRoute104Soil3    BerryTreeID = 12
	BerryTreeRoute104Pecha    BerryTreeID = 13
	BerryTreeRoute123Qualot1  BerryTreeID = 14
	BerryTreeRoute123Pomeg1   BerryTreeID = 15
	BerryTreeRoute110Nanab1   BerryTreeID = 16
	BerryTreeRoute110Nanab2   BerryTreeID = 17
	BerryTreeRoute110Nanab3   BerryTreeID = 18
	BerryTreeRoute111Razz1    BerryTreeID = 19
	BerryTreeRoute111Razz2    BerryTreeID = 20
	BerryTreeRoute112Rawst1   BerryTreeID = 21
	BerryTreeRoute112Pecha1   BerryTreeID = 22
	BerryTreeRoute112Pecha2   BerryTreeID = 23
	BerryTreeRoute112Rawst2   BerryTreeID = 24
	BerryTreeRoute116Pinap1   BerryTreeID = 25
	BerryTreeRoute116Chesto1  BerryTreeID = 26
	BerryTreeRoute117Wepear1  BerryTreeID = 27
	BerryTreeRoute117Wepear2  BerryTreeID = 28
	BerryTreeRoute117Wepear3  BerryTreeID = 29
	BerryTreeRoute123Pomeg2   BerryTreeID = 30
	BerryTreeRoute118Sitrus1  BerryTreeID = 31
	BerryTreeRoute118Soil     BerryTreeID = 32
	BerryTreeRoute118Sitrus2  BerryTreeID = 33
	BerryTreeRoute119Pomeg1   BerryTreeID = 34
	BerryTreeRoute119Pomeg2   BerryTreeID = 35
	BerryTreeRoute119Pomeg3   BerryTreeID = 36
	BerryTreeRoute120Aspear1  BerryTreeID = 37
	BerryTreeRoute120Aspear2  BerryTreeID = 38
	BerryTreeRoute120Aspear3  BerryTreeID = 39
	BerryTreeRoute120Pecha1   BerryTreeID = 40
	BerryTreeRoute120Pecha2   BerryTreeID = 41
	BerryTreeRoute120Pecha3   BerryTreeID = 42
	BerryTreeRoute120Razz     BerryTreeID = 43
	BerryTreeRoute120Nanab    BerryTreeID = 44
	BerryTreeRoute120Pinap    BerryTreeID = 45
	BerryTreeRoute120Wepear   BerryTreeID = 46
	BerryTreeRoute121Persim   BerryTreeID = 47
	BerryTreeRoute121Aspear   BerryTreeID = 48
	BerryTreeRoute121Rawst    BerryTreeID = 49
	BerryTreeRoute121Chesto   BerryTreeID = 50
	BerryTreeRoute121Soil1    BerryTreeID = 51
	BerryTreeRoute121Nanab1   BerryTreeID = 52
	BerryTreeRoute121Nanab2   BerryTreeID = 53
	BerryTreeRoute121Soil2    BerryTreeID = 54
	BerryTreeRoute115Bluk1    BerryTreeID = 55
	BerryTreeRoute115Bluk2    BerryTreeID = 56
	BerryTreeUnused           BerryTreeID = 57
	BerryTreeRoute123Pomeg3   BerryTreeID = 58
	BerryTreeRoute123Pomeg4   BerryTreeID = 59
	BerryTreeRoute123Grepa1   BerryTreeID = 60
	BerryTreeRoute123Grepa2   BerryTreeID = 61
	BerryTreeRoute123Leppa1   BerryTreeID = 62
	BerryTreeRoute123Soil     BerryTreeID = 63
	BerryTreeRoute123Leppa2   BerryTreeID = 64
	BerryTreeRoute123Grepa3   BerryTreeID = 65
	BerryTreeRoute116Chesto2  BerryTreeID = 66
	BerryTreeRoute116Pinap2   BerryTreeID = 67
	BerryTreeRoute114Persim1  BerryTreeID = 68
	BerryTreeRoute115Kelpsy1  BerryTreeID = 69
	BerryTreeRoute115Kelpsy2  BerryTreeID = 70
	BerryTreeRoute115Kelpsy3  BerryTreeID = 71
	BerryTreeRoute123Grepa4   BerryTreeID = 72
	BerryTreeRoute123Qualot2  BerryTreeID = 73
	BerryTreeRoute123Qualot3  BerryTreeID = 74
	BerryTreeRoute104Soil4    BerryTreeID = 75
	BerryTreeRoute104Cheri2   BerryTreeID = 76
	BerryTreeRoute114Persim2  BerryTreeID = 77
	BerryTreeRoute114Persim3  BerryTreeID = 78
	BerryTreeRoute123Qualot4  BerryTreeID = 79
	BerryTreeRoute111Oran1    BerryTreeID = 80
	BerryTreeRoute111Oran2    BerryTreeID = 81
	BerryTreeRoute130Liechi   BerryTreeID = 82
	BerryTreeRoute119Hondew1  BerryTreeID = 83
	BerryTreeRoute119Hondew2  BerryTreeID = 84
	BerryTreeRoute119Sitrus   BerryTreeID = 85
	BerryTreeRoute119Leppa    BerryTreeID = 86
	BerryTreeRoute123Pecha    BerryTreeID = 87
	BerryTreeRoute123Sitrus   BerryTreeID = 88
	BerryTreeRoute123Rawst    BerryTreeID = 89

	// Remainder are unused
)

const BerryTreesCount = 128