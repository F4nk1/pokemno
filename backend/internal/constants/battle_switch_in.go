// PBH Ref: include/constants/battle_switch_in.h

package constants

// SwitchInEvents define el orden de eventos al entrar un Pokémon al combate.
type SwitchInEvents uint8

const (
	SwitchInEventsOrderBySpeed SwitchInEvents = iota
	SwitchInEventsTeraShift
	SwitchInEventsNeutralizingGas
	SwitchInEventsUnnerve
	SwitchInEventsFirstBlock
	SwitchInEventsFormChange
	SwitchInEventsSecondBlock
	SwitchInEventsWhiteHerb
	SwitchInEventsOpportunist
	SwitchInEventsMirrorHerb
	SwitchInEventsClearSetValues
	SwitchInEventsEjectPack
	SwitchInEventsCount
)

// SwitchInFirstEventBlock define las fases del primer bloque de entrada al combate.
type SwitchInFirstEventBlock uint8

const (
	SwitchInFirstEventBlockHealingWish SwitchInFirstEventBlock = iota
	SwitchInFirstEventBlockHazards
	SwitchInFirstEventBlockGeneralAbilities
	SwitchInFirstEventBlockImmunityAbilities
	SwitchInFirstEventBlockItems
	SwitchInFirstEventBlockCount
)

// SwitchInSecondEventBlock define las fases del segundo bloque de entrada al combate.
type SwitchInSecondEventBlock uint8

const (
	SwitchInSecondEventBlockAbilities SwitchInSecondEventBlock = iota
	SwitchInSecondEventBlockBoosterEnergy
	SwitchInSecondEventBlockCount
)