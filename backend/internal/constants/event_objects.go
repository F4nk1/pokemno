// PBH Ref: include/constants/event_objects.h
// [mixto-grafico] Descartados OBJ_EVENT_PAL_TAG_* y COMP_OW_TILE_TAG_BASE (tags de paleta/VRAM GBA).
package constants

// ObjEventGfx identifica el gráfico/apariencia de un objeto de evento en el overworld.
// NOTE: The maximum amount of object events has been expanded from 255 to 65535.
// Since dynamic graphics ids still require at least 16 free values, the actual limit
// is 65519, but even considering follower Pokémon, this should be more than enough :)
type ObjEventGfx uint16

const (
	ObjEventGfxBrendanNormal ObjEventGfx = iota
	ObjEventGfxBrendanMachBike
	ObjEventGfxBrendanSurfing
	ObjEventGfxBrendanFieldMove
	ObjEventGfxQuintyPlump
	ObjEventGfxNinjaBoy
	ObjEventGfxTwin
	ObjEventGfxBoy1
	ObjEventGfxGirl1
	ObjEventGfxBoy2
	ObjEventGfxGirl2
	ObjEventGfxLittleBoy
	ObjEventGfxLittleGirl
	ObjEventGfxBoy3
	ObjEventGfxGirl3
	ObjEventGfxRichBoy
	ObjEventGfxWoman1
	ObjEventGfxFatMan
	ObjEventGfxPokefanF
	ObjEventGfxMan1
	ObjEventGfxWoman2
	ObjEventGfxExpertM
	ObjEventGfxExpertF
	ObjEventGfxMan2
	ObjEventGfxWoman3
	ObjEventGfxPokefanM
	ObjEventGfxWoman4
	ObjEventGfxCook
	ObjEventGfxLinkReceptionist
	ObjEventGfxOldMan
	ObjEventGfxOldWoman
	ObjEventGfxCamper
	ObjEventGfxPicnicker
	ObjEventGfxMan3
	ObjEventGfxWoman5
	ObjEventGfxYoungster
	ObjEventGfxBugCatcher
	ObjEventGfxPsychicM
	ObjEventGfxSchoolKidM
	ObjEventGfxManiac
	ObjEventGfxHexManiac
	ObjEventGfxRayquazaStill
	ObjEventGfxSwimmerM
	ObjEventGfxSwimmerF
	ObjEventGfxBlackBelt
	ObjEventGfxBeauty
	ObjEventGfxScientist1
	ObjEventGfxLass
	ObjEventGfxGentleman
	ObjEventGfxSailor
	ObjEventGfxFisherman
	ObjEventGfxRunningTriathleteM
	ObjEventGfxRunningTriathleteF
	ObjEventGfxTuberF
	ObjEventGfxTuberM
	ObjEventGfxHiker
	ObjEventGfxCyclingTriathleteM
	ObjEventGfxCyclingTriathleteF
	ObjEventGfxNurse
	ObjEventGfxItemBall
	ObjEventGfxBerryTree
	ObjEventGfxBerryTreeEarlyStages
	ObjEventGfxBerryTreeLateStages
	ObjEventGfxBrendanAcroBike
	ObjEventGfxProfBirch
	ObjEventGfxMan4
	ObjEventGfxMan5
	ObjEventGfxReporterM
	ObjEventGfxReporterF
	ObjEventGfxBard
	ObjEventGfxAnabel
	ObjEventGfxTucker
	ObjEventGfxGreta
	ObjEventGfxSpenser
	ObjEventGfxNoland
	ObjEventGfxLucy
	ObjEventGfxUnusedNatuDoll
	ObjEventGfxUnusedMagnemiteDoll
	ObjEventGfxUnusedSquirtleDoll
	ObjEventGfxUnusedWooperDoll
	ObjEventGfxUnusedPikachuDoll
	ObjEventGfxUnusedPorygon2Doll
	ObjEventGfxCuttableTree
	ObjEventGfxMartEmployee
	ObjEventGfxRooftopSaleWoman
	ObjEventGfxTeala
	ObjEventGfxBreakableRock
	ObjEventGfxPushableBoulder
	ObjEventGfxMrBrineysBoat
	ObjEventGfxMayNormal
	ObjEventGfxMayMachBike
	ObjEventGfxMayAcroBike
	ObjEventGfxMaySurfing
	ObjEventGfxMayFieldMove
	ObjEventGfxTruck
	ObjEventGfxVigorothCarryingBox
	ObjEventGfxVigorothFacingAway
	ObjEventGfxBirchsBag
	ObjEventGfxZigzagoon1
	ObjEventGfxArtist
	ObjEventGfxRivalBrendanNormal
	ObjEventGfxRivalBrendanMachBike
	ObjEventGfxRivalBrendanAcroBike
	ObjEventGfxRivalBrendanSurfing
	ObjEventGfxRivalBrendanFieldMove
	ObjEventGfxRivalMayNormal
	ObjEventGfxRivalMayMachBike
	ObjEventGfxRivalMayAcroBike
	ObjEventGfxRivalMaySurfing
	ObjEventGfxRivalMayFieldMove
	ObjEventGfxCameraman
	ObjEventGfxBrendanUnderwater
	ObjEventGfxMayUnderwater
	ObjEventGfxMovingBox
	ObjEventGfxCableCar
	ObjEventGfxScientist2
	ObjEventGfxDevonEmployee
	ObjEventGfxAquaMemberM
	ObjEventGfxAquaMemberF
	ObjEventGfxMagmaMemberM
	ObjEventGfxMagmaMemberF
	ObjEventGfxSidney
	ObjEventGfxPhoebe
	ObjEventGfxGlacia
	ObjEventGfxDrake
	ObjEventGfxRoxanne
	ObjEventGfxBrawly
	ObjEventGfxWattson
	ObjEventGfxFlannery
	ObjEventGfxNorman
	ObjEventGfxWinona
	ObjEventGfxLiza
	ObjEventGfxTate
	ObjEventGfxWallace
	ObjEventGfxSteven
	ObjEventGfxWally
	ObjEventGfxLittleBoy3
	ObjEventGfxBrendanFishing
	ObjEventGfxMayFishing
	ObjEventGfxHotSpringsOldWoman
	ObjEventGfxSSTidal
	ObjEventGfxSubmarineShadow
	ObjEventGfxPichuDoll
	ObjEventGfxPikachuDoll
	ObjEventGfxMarillDoll
	ObjEventGfxTogepiDoll
	ObjEventGfxCyndaquilDoll
	ObjEventGfxChikoritaDoll
	ObjEventGfxTotodileDoll
	ObjEventGfxJigglypuffDoll
	ObjEventGfxMeowthDoll
	ObjEventGfxClefairyDoll
	ObjEventGfxDittoDoll
	ObjEventGfxSmoochumDoll
	ObjEventGfxTreeckoDoll
	ObjEventGfxTorchicDoll
	ObjEventGfxMudkipDoll
	ObjEventGfxDuskullDoll
	ObjEventGfxWynautDoll
	ObjEventGfxBaltoyDoll
	ObjEventGfxKecleonDoll
	ObjEventGfxAzurillDoll
	ObjEventGfxSkittyDoll
	ObjEventGfxSwabluDoll
	ObjEventGfxGulpinDoll
	ObjEventGfxLotadDoll
	ObjEventGfxSeedotDoll
	ObjEventGfxPikaCushion
	ObjEventGfxRoundCushion
	ObjEventGfxKissCushion
	ObjEventGfxZigzagCushion
	ObjEventGfxSpinCushion
	ObjEventGfxDiamondCushion
	ObjEventGfxBallCushion
	ObjEventGfxGrassCushion
	ObjEventGfxFireCushion
	ObjEventGfxWaterCushion
	ObjEventGfxBigSnorlaxDoll
	ObjEventGfxBigRhydonDoll
	ObjEventGfxBigLaprasDoll
	ObjEventGfxBigVenusaurDoll
	ObjEventGfxBigCharizardDoll
	ObjEventGfxBigBlastoiseDoll
	ObjEventGfxBigWailmerDoll
	ObjEventGfxBigRegirockDoll
	ObjEventGfxBigRegiceDoll
	ObjEventGfxBigRegisteelDoll
	ObjEventGfxLatias
	ObjEventGfxLatios
	ObjEventGfxGameboyKid
	ObjEventGfxContestJudge
	ObjEventGfxBrendanWatering
	ObjEventGfxMayWatering
	ObjEventGfxBrendanDecorating
	ObjEventGfxMayDecorating
	ObjEventGfxArchie
	ObjEventGfxMaxie
	ObjEventGfxKyogreFront
	ObjEventGfxGroudonFront
	ObjEventGfxFossil
	ObjEventGfxRegirock
	ObjEventGfxRegice
	ObjEventGfxRegisteel
	ObjEventGfxSkitty
	ObjEventGfxKecleon
	ObjEventGfxKyogreAsleep
	ObjEventGfxGroudonAsleep
	ObjEventGfxRayquaza
	ObjEventGfxZigzagoon2
	ObjEventGfxPikachu
	ObjEventGfxAzumarill
	ObjEventGfxWingull
	ObjEventGfxKecleonBridgeShadow
	ObjEventGfxTuberMSwimming
	ObjEventGfxAzurill
	ObjEventGfxMom
	ObjEventGfxLinkBrendan
	ObjEventGfxLinkMay
	ObjEventGfxJuan
	ObjEventGfxScott
	ObjEventGfxPoochyena
	ObjEventGfxKyogreSide
	ObjEventGfxGroudonSide
	ObjEventGfxMysteryGiftMan
	ObjEventGfxTrickHouseStatue
	ObjEventGfxKirlia
	ObjEventGfxDusclops
	ObjEventGfxUnionRoomNurse
	ObjEventGfxSudowoodo
	ObjEventGfxMew
	ObjEventGfxRed
	ObjEventGfxLeaf
	ObjEventGfxDeoxys
	ObjEventGfxDeoxysTriangle
	ObjEventGfxBrandon
	ObjEventGfxLinkRSBrendan
	ObjEventGfxLinkRSMay
	ObjEventGfxLugia
	ObjEventGfxHooh
	ObjEventGfxPokeBall
	ObjEventGfxOWMon
	ObjEventGfxLightSprite
	ObjEventGfxApricornTree

	// FRLG objects
	ObjEventGfxRedNormal
	ObjEventGfxRedBike
	ObjEventGfxRedSurf
	ObjEventGfxRedFieldMove
	ObjEventGfxRedFish
	ObjEventGfxRedVsSeeker
	ObjEventGfxRedVsSeekerBike
)

// Hueco numérico preservado de PBH: 250 sin asignar (249 -> 251).
const (
	ObjEventGfxGreenNormal ObjEventGfx = 251 + iota
	ObjEventGfxGreenBike
	ObjEventGfxGreenSurf
	ObjEventGfxGreenFieldMove
	ObjEventGfxGreenFish
	ObjEventGfxGreenVsSeeker
	ObjEventGfxGreenVsSeekerBike
	ObjEventGfxBoy
	ObjEventGfxBattleGirl
	ObjEventGfxMan
	ObjEventGfxRocker
	ObjEventGfxBaldingMan
	ObjEventGfxOldMan1
	ObjEventGfxOldMan2
	ObjEventGfxOldManLyingDown
	ObjEventGfxTuberMWater
	ObjEventGfxTuberMLand
	ObjEventGfxCooltrainerM
	ObjEventGfxCooltrainerF
	ObjEventGfxSwimmerMWater
	ObjEventGfxSwimmerFWater
	ObjEventGfxSwimmerMLand
	ObjEventGfxSwimmerFLand
	ObjEventGfxWorkerM
	ObjEventGfxWorkerF
	ObjEventGfxRocketM
	ObjEventGfxRocketF
	ObjEventGfxGBAKid
	ObjEventGfxSuperNerd
	ObjEventGfxBiker
	ObjEventGfxBlackbelt
	ObjEventGfxScientist
	ObjEventGfxFisher
	ObjEventGfxChanneler
	ObjEventGfxChef
	ObjEventGfxPoliceman
	ObjEventGfxCaptain
	ObjEventGfxCableClubReceptionist
	ObjEventGfxUnionRoomReceptionist
	ObjEventGfxClerk
	ObjEventGfxMGDeliveryman
	ObjEventGfxTrainerTowerDude
	ObjEventGfxProfOak
	ObjEventGfxBlue
	ObjEventGfxBill
	ObjEventGfxLance
	ObjEventGfxAgatha
	ObjEventGfxDaisy
	ObjEventGfxLorelei
	ObjEventGfxMrFuji
	ObjEventGfxBruno
	ObjEventGfxBrock
	ObjEventGfxMisty
	ObjEventGfxLtSurge
	ObjEventGfxErika
	ObjEventGfxKoga
	ObjEventGfxSabrina
	ObjEventGfxBlaine
	ObjEventGfxGiovanni
	ObjEventGfxCelio
	ObjEventGfxTeachyTVHost
	ObjEventGfxGymGuy
	ObjEventGfxTownMap
	ObjEventGfxPokedex
	ObjEventGfxLittleBoyFRLG
	ObjEventGfxLittleGirlFRLG
	ObjEventGfxYoungsterFRLG
	ObjEventGfxBugCatcherFRLG
	ObjEventGfxLassFRLG
	ObjEventGfxWoman1FRLG
	ObjEventGfxFatManFRLG
	ObjEventGfxWoman2FRLG
	ObjEventGfxBeautyFRLG
	ObjEventGfxWoman3FRLG
	ObjEventGfxOldWomanFRLG
	ObjEventGfxCamperFRLG
	ObjEventGfxPicnickerFRLG
	ObjEventGfxMomFRLG
	ObjEventGfxTuberFFRLG
	ObjEventGfxHikerFRLG
	ObjEventGfxGentlemanFRLG
	ObjEventGfxSailorFRLG
	ObjEventGfxNurseFRLG
	ObjEventGfxFossilFRLG
	ObjEventGfxRuby
	ObjEventGfxSapphire
	ObjEventGfxOldAmber
	ObjEventGfxGymSign
	ObjEventGfxSign
	ObjEventGfxTrainerTips
	ObjEventGfxClipboard
	ObjEventGfxMeteorite
	ObjEventGfxLaprasDoll
	ObjEventGfxSeagallop
	ObjEventGfxSnorlax
	ObjEventGfxSpearow
	ObjEventGfxCubone
	ObjEventGfxPoliwrath
	ObjEventGfxClefairy
	ObjEventGfxPidgeot
	ObjEventGfxJigglypuff
	ObjEventGfxPidgey
	ObjEventGfxChansey
	ObjEventGfxOmanyte
	ObjEventGfxKangaskhan
	ObjEventGfxPikachuFRLG
	ObjEventGfxPsyduck
	ObjEventGfxNidoranF
	ObjEventGfxNidoranM
	ObjEventGfxNidorino
	ObjEventGfxMeowth
	ObjEventGfxSeel
	ObjEventGfxVoltorb
	ObjEventGfxSlowpoke
	ObjEventGfxSlowbro
	ObjEventGfxMachop
	ObjEventGfxWigglytuff
	ObjEventGfxDoduo
	ObjEventGfxFearow
	ObjEventGfxMachoke
	ObjEventGfxLapras
	ObjEventGfxZapdos
	ObjEventGfxMoltres
	ObjEventGfxArticuno
	ObjEventGfxMewtwo
	ObjEventGfxEntei
	ObjEventGfxSuicune
	ObjEventGfxRaikou
	ObjEventGfxCelebi
	ObjEventGfxKabuto
	ObjEventGfxDeoxysD
	ObjEventGfxDeoxysA
	ObjEventGfxDeoxysN
	ObjEventGfxSSAnne
	ObjEventGfxPushableBoulderFRLG
	ObjEventGfxCuttableTreeFRLG
	ObjEventGfxBreakableRockFRLG
)

const (
	NumObjEventGfx ObjEventGfx = 388

	// These are dynamic object gfx ids.
	// They correspond with the values of the VAR_OBJ_GFX_ID_X vars.
	// More info about them in include/constants/vars.h
	ObjEventGfxVars ObjEventGfx = NumObjEventGfx + 1
	ObjEventGfxVar0 ObjEventGfx = ObjEventGfxVars + 0x0
	ObjEventGfxVar1 ObjEventGfx = ObjEventGfxVars + 0x1
	ObjEventGfxVar2 ObjEventGfx = ObjEventGfxVars + 0x2
	ObjEventGfxVar3 ObjEventGfx = ObjEventGfxVars + 0x3
	ObjEventGfxVar4 ObjEventGfx = ObjEventGfxVars + 0x4
	ObjEventGfxVar5 ObjEventGfx = ObjEventGfxVars + 0x5
	ObjEventGfxVar6 ObjEventGfx = ObjEventGfxVars + 0x6
	ObjEventGfxVar7 ObjEventGfx = ObjEventGfxVars + 0x7
	ObjEventGfxVar8 ObjEventGfx = ObjEventGfxVars + 0x8
	ObjEventGfxVar9 ObjEventGfx = ObjEventGfxVars + 0x9
	ObjEventGfxVarA ObjEventGfx = ObjEventGfxVars + 0xA
	ObjEventGfxVarB ObjEventGfx = ObjEventGfxVars + 0xB
	ObjEventGfxVarC ObjEventGfx = ObjEventGfxVars + 0xC
	ObjEventGfxVarD ObjEventGfx = ObjEventGfxVars + 0xD
	ObjEventGfxVarE ObjEventGfx = ObjEventGfxVars + 0xE
	ObjEventGfxVarF ObjEventGfx = ObjEventGfxVars + 0xF

	// Don't use (1u << 15) to avoid conflict with BLEND_IMMUNE_FLAG.
	ObjEventMon            ObjEventGfx = 1 << 14
	ObjEventMonShiny       ObjEventGfx = 1 << 13
	ObjEventMonFemale      ObjEventGfx = 1 << 12
	ObjEventMonSpeciesMask ObjEventGfx = ^ObjEventGfx(7 << 12)

	FirstDecorationSpriteGfx ObjEventGfx = ObjEventGfxPichuDoll
)

// Funciones puras para gráficos de avatar del jugador (reemplazan macros dependientes de IS_FRLG).
func PlayerAvatarGfxMaleNormal(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxRedNormal
	}
	return ObjEventGfxBrendanNormal
}

func PlayerAvatarGfxMaleMachBike(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxRedBike
	}
	return ObjEventGfxBrendanMachBike
}

func PlayerAvatarGfxMaleAcroBike(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxRedBike
	}
	return ObjEventGfxBrendanAcroBike
}

func PlayerAvatarGfxMaleSurfing(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxRedSurf
	}
	return ObjEventGfxBrendanSurfing
}

func PlayerAvatarGfxMaleUnderwater(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxRedSurf
	}
	return ObjEventGfxBrendanUnderwater
}

func PlayerAvatarGfxMaleFieldMove(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxRedFieldMove
	}
	return ObjEventGfxBrendanFieldMove
}

func PlayerAvatarGfxMaleFishing(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxRedFish
	}
	return ObjEventGfxBrendanFishing
}

func PlayerAvatarGfxMaleWatering(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxRedFieldMove
	}
	return ObjEventGfxBrendanWatering
}

func PlayerAvatarGfxMaleVsSeeker(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxRedVsSeeker
	}
	return ObjEventGfxBrendanFieldMove
}

func PlayerAvatarGfxFemaleNormal(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxGreenNormal
	}
	return ObjEventGfxMayNormal
}

func PlayerAvatarGfxFemaleMachBike(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxGreenBike
	}
	return ObjEventGfxMayMachBike
}

func PlayerAvatarGfxFemaleAcroBike(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxGreenBike
	}
	return ObjEventGfxMayAcroBike
}

func PlayerAvatarGfxFemaleSurfing(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxGreenSurf
	}
	return ObjEventGfxMaySurfing
}

func PlayerAvatarGfxFemaleUnderwater(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxGreenSurf
	}
	return ObjEventGfxMayUnderwater
}

func PlayerAvatarGfxFemaleFieldMove(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxGreenFieldMove
	}
	return ObjEventGfxMayFieldMove
}

func PlayerAvatarGfxFemaleFishing(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxGreenFish
	}
	return ObjEventGfxMayFishing
}

func PlayerAvatarGfxFemaleWatering(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxGreenFieldMove
	}
	return ObjEventGfxMayWatering
}

func PlayerAvatarGfxFemaleVsSeeker(isFRLG bool) ObjEventGfx {
	if isFRLG {
		return ObjEventGfxGreenVsSeeker
	}
	return ObjEventGfxMayFieldMove
}

// Used to call a specific species' follower graphics. Useful for static encounters.
func ObjEventGfxSpecies(species uint16) ObjEventGfx {
	return ObjEventGfx(species) + ObjEventMon
}

func ObjEventGfxSpeciesShiny(species uint16) ObjEventGfx {
	return ObjEventGfx(species) + ObjEventMon + ObjEventMonShiny
}

func ObjEventGfxSpeciesFemale(species uint16) ObjEventGfx {
	return ObjEventGfx(species) + ObjEventMon + ObjEventMonFemale
}

func ObjEventGfxSpeciesShinyFemale(species uint16) ObjEventGfx {
	return ObjEventGfx(species) + ObjEventMon + ObjEventMonShiny + ObjEventMonFemale
}

func OwSpecies(graphicsID ObjEventGfx) uint16 {
	return uint16(graphicsID & ObjEventMonSpeciesMask)
}

func OwShiny(graphicsID ObjEventGfx) bool {
	return (graphicsID & ObjEventMonShiny) != 0
}

func OwFemale(graphicsID ObjEventGfx) bool {
	return (graphicsID & ObjEventMonFemale) != 0
}

// Whether Object Event is an OW pokemon.
func IsOwMonObj(graphicsID ObjEventGfx) bool {
	return (graphicsID & ObjEventMon) != 0
}

type ShadowSize uint8

const (
	ShadowSizeS    ShadowSize = iota
	ShadowSizeM
	ShadowSizeL
	ShadowSizeNone // Originally SHADOW_SIZE_XL, which went unused due to shadowSize in ObjectEventGraphicsInfo being only 2 bits.

	ShadowSizeXlBattleOnly = ShadowSizeNone // Battle-only definition for XL shadow size.
)

type ObjEventGfxFlag uint8

const (
	FInanimate                    ObjEventGfxFlag = 1 << 6
	FDisableReflectionPaletteLoad ObjEventGfxFlag = 1 << 7
)

type Tracks uint8

const (
	TracksNone Tracks = iota
	TracksFoot
	TracksBikeTire
	TracksSlither
	TracksSpot
	TracksBug
)

type LightType uint8

const (
	LightTypeBall LightType = iota
	LightTypePkmnCenterSign
	LightTypePokeMartSign
)

type ObjKind uint8

const (
	ObjKindNormal ObjKind = 0
	ObjKindClone  ObjKind = 255 // Exclusive to FRLG
)

// LocalID identifica de forma local a un objeto de evento en scripts y plantillas de mapa.
// Each object event template gets an ID that can be used to refer to it in scripts and elsewhere.
// This is referred to as the "local id" (and it's really just 1 + its index in the templates array).
// There are a few special IDs reserved for objects that don't have templates in the map data -- one for the player
// in regular offline play, five for linked players while playing Berry Blender, and one for an invisible object that
// can be spawned for the camera to track instead of the player. Additionally, the value 0 is reserved as an "empty" indicator.
type LocalID uint8

const (
	LocalIDNone                   LocalID = 0
	LocalIDCamera                 LocalID = 127
	LocalIDBerryBlenderPlayerEnd  LocalID = 240 // This will use 5 (MAX_RFU_PLAYERS) IDs ending at 240, i.e. 236-240
	LocalIDFollowingPokemon       LocalID = 254
	LocalIDPlayer                 LocalID = 255
	ObjEventIDFollower            LocalID = 0xFE
	ObjEventIDNpcFollower         LocalID = 0xFD

	// Aliases for old names. "object event id" normally refers to an index into gObjectEvents, which these are not.
	// Used for link player OWs in CreateLinkPlayerSprite
	ObjEventIDDynamicBase LocalID = 0xF0
	ObjEventIDCamera              = LocalIDCamera
	ObjEventIDPlayer              = LocalIDPlayer
)