// PBH Ref: include/constants/battle_end_turn.h

package constants

// EndTurnResolutionOrder define el orden exacto de resolución al final del turno.
// General End Turn Effects based on research from smogon from vanilla games:
// https://www.smogon.com/forums/threads/sword-shield-battle-mechanics-research.3655528/page-64#post-9244179
type EndTurnResolutionOrder uint8

const (
	EndTurnOrder EndTurnResolutionOrder = iota
	EndTurnVarious
	EndTurnWeather
	EndTurnWeatherDamage
	EndTurnEmergencyExit1
	EndTurnAffection
	EndTurnFutureSight
	EndTurnWish
	EndTurnFirstEventBlock
	EndTurnEmergencyExit2
	EndTurnAquaRing
	EndTurnIngrain
	EndTurnLeechSeed
	EndTurnPoison
	EndTurnBurn
	EndTurnFrostbite
	EndTurnNightmare
	EndTurnCurse
	EndTurnWrap
	EndTurnSaltCure
	EndTurnOctolock
	EndTurnSyrupBomb
	EndTurnTaunt
	EndTurnTorment
	EndTurnEncore
	EndTurnDisable
	EndTurnMagnetRise
	EndTurnTelekinesis
	EndTurnHealBlock
	EndTurnEmbargo
	EndTurnYawn
	EndTurnPerishSong
	EndTurnRoost
	EndTurnEmergencyExit3
	EndTurnSecondEventBlock
	EndTurnTrickRoom
	EndTurnGravity
	EndTurnWaterSport
	EndTurnMudSport
	EndTurnWonderRoom
	EndTurnMagicRoom
	EndTurnTerrain
	EndTurnThirdEventBlock
	EndTurnEmergencyExit4
	EndTurnFormChange
	EndTurnEjectPack
	EndTurnDynamax
	EndTurnTrainerASlides
	EndTurnTrainerBSlides
	EndTurnTrainerPartnerSlides
	EndTurnCount
)

// FirstEventBlock handles effects for each individual battler on the field (eg residual damage).
type FirstEventBlock uint8

const (
	FirstEventBlockGMaxMoveResidual FirstEventBlock = iota // Needs to be split
	FirstEventBlockSeaOfFireDamage
	FirstEventBlockThrash // Thrash isn't handled here in vanilla but for now it is that best place for it.
	FirstEventBlockGrassyTerrainHeal
	FirstEventBlockAbilities
	FirstEventBlockHealItems
)

// SecondEventBlock tries to remove side statuses.
type SecondEventBlock uint8

const (
	SecondEventBlockReflect SecondEventBlock = iota
	SecondEventBlockLightScreen
	SecondEventBlockSafeguard
	SecondEventBlockMist
	SecondEventBlockTailwind
	SecondEventBlockLuckyChant
	SecondEventBlockRainbow
	SecondEventBlockSeaOfFire
	SecondEventBlockSwamp
	SecondEventBlockAuroraVeil
)

// ThirdEventBlock handles Uproar, items and non-form changing abilities.
type ThirdEventBlock uint8

const (
	ThirdEventBlockUproar ThirdEventBlock = iota
	ThirdEventBlockAbilities
	ThirdEventBlockItems
)