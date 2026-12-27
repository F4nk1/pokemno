// PBH Ref: include/constants/hold_effects.h
package constants

type HoldEffect uint8

const (
	HoldEffectNone HoldEffect = iota
	HoldEffectRestoreHP
	HoldEffectCurePar
	HoldEffectCureSlp
	HoldEffectCurePsn
	HoldEffectCureBrn
	HoldEffectCureFrz
	HoldEffectRestorePP
	HoldEffectCureConfusion
	HoldEffectCureStatus
	HoldEffectConfuseSpicy
	HoldEffectConfuseDry
	HoldEffectConfuseSweet
	HoldEffectConfuseBitter
	HoldEffectConfuseSour
	HoldEffectAttackUp
	HoldEffectDefenseUp
	HoldEffectSpeedUp
	HoldEffectSpAttackUp
	HoldEffectSpDefenseUp
	HoldEffectCriticalUp
	HoldEffectRandomStatUp
	HoldEffectEvasionUp
	HoldEffectWhiteHerb
	HoldEffectMachoBrace
	HoldEffectExpShare
	HoldEffectQuickClaw
	HoldEffectFriendshipUp
	HoldEffectMentalHerb
	HoldEffectChoiceBand
	HoldEffectFlinch
	HoldEffectDoublePrize
	HoldEffectRepel
	HoldEffectSoulDew
	HoldEffectDeepSeaTooth
	HoldEffectDeepSeaScale
	HoldEffectCanAlwaysRun
	HoldEffectPreventEvolve
	HoldEffectFocusBand
	HoldEffectLuckyEgg
	HoldEffectScopeLens
	HoldEffectLeftovers
	HoldEffectLightBall
	HoldEffectTypePower
	HoldEffectShellBell
	HoldEffectLuckyPunch
	HoldEffectMetalPowder
	HoldEffectThickClub
	HoldEffectLeek
	// Gen4 hold effects.
	HoldEffectChoiceScarf
	HoldEffectChoiceSpecs
	HoldEffectDampRock
	HoldEffectGripClaw
	HoldEffectHeatRock
	HoldEffectIcyRock
	HoldEffectLightClay
	HoldEffectSmoothRock
	HoldEffectPowerHerb
	HoldEffectBigRoot
	HoldEffectExpertBelt
	HoldEffectLifeOrb
	HoldEffectMetronome
	HoldEffectMuscleBand
	HoldEffectWideLens
	HoldEffectWiseGlasses
	HoldEffectZoomLens
	HoldEffectLaggingTail
	HoldEffectFocusSash
	HoldEffectFlameOrb
	HoldEffectToxicOrb
	HoldEffectStickyBarb
	HoldEffectIronBall
	HoldEffectBlackSludge
	HoldEffectDestinyKnot
	HoldEffectShedShell
	HoldEffectQuickPowder
	HoldEffectAdamantOrb
	HoldEffectLustrousOrb
	HoldEffectGriseousOrb
	HoldEffectEnigmaBerry
	HoldEffectResistBerry
	HoldEffectPowerItem
	HoldEffectRestorePctHP
	HoldEffectMicleBerry
	HoldEffectCustapBerry
	HoldEffectJabocaBerry
	HoldEffectRowapBerry
	HoldEffectKeeBerry
	HoldEffectMarangaBerry
	HoldEffectPlate
	// Gen5 hold effects
	HoldEffectFloatStone
	HoldEffectEviolite
	HoldEffectAssaultVest
	HoldEffectDrive
	HoldEffectGems
	HoldEffectRockyHelmet
	HoldEffectAirBalloon
	HoldEffectRedCard
	HoldEffectRingTarget
	HoldEffectBindingBand
	HoldEffectEjectButton
	HoldEffectAbsorbBulb
	HoldEffectCellBattery
	// Gen6 hold effects
	HoldEffectMegaStone
	HoldEffectSafetyGoggles
	HoldEffectLuminousMoss
	HoldEffectSnowball
	HoldEffectWeaknessPolicy
	HoldEffectPrimalOrb
	// Gen7 hold effects
	HoldEffectProtectivePads
	HoldEffectTerrainExtender
	HoldEffectTerrainSeed
	HoldEffectAdrenalineOrb
	HoldEffectMemory
	HoldEffectZCrystal
	// Gen8 hold effects
	HoldEffectUtilityUmbrella
	HoldEffectEjectPack
	HoldEffectRoomService
	HoldEffectBlunderPolicy
	HoldEffectHeavyDutyBoots
	HoldEffectThroatSpray
	// Gen9 hold effects
	HoldEffectAbilityShield
	HoldEffectClearAmulet
	HoldEffectMirrorHerb
	HoldEffectPunchingGlove
	HoldEffectCovertCloak
	HoldEffectLoadedDice
	HoldEffectBoosterEnergy
	HoldEffectOgerponMask
	// Gen2 hold effect
	HoldEffectBerserkGene

	HoldEffectCount
)

// Terrain seed params
type HoldEffectTerrainSeedParam uint8

const (
	HoldEffectParamElectricTerrain HoldEffectTerrainSeedParam = iota
	HoldEffectParamGrassyTerrain
	HoldEffectParamMistyTerrain
	HoldEffectParamPsychicTerrain
)

type ItemActivationState uint8

const (
	ActivationOnUsableAgain ItemActivationState = iota
	ActivationOnPickUp
	ActivationOnHarvest
	ActivationOnHPThreshold
	ActivationOnStatusChange
)