// PBH Ref: include/constants/item.h
package constants

type Pocket uint8

const (
	PocketItems Pocket = iota
	PocketPokeBalls
	PocketTMHM
	PocketBerries
	PocketKeyItems
	PocketsCount
	PocketDummy = PocketsCount
)

const RepelLureMask uint16 = 1 << 15

func IsLastUsedLure(repelStepVar uint16) bool {
	return (repelStepVar & RepelLureMask) != 0
}

func RepelLureSteps(repelStepVar uint16) uint16 {
	return repelStepVar & (RepelLureMask - 1)
}

// LureStepCount reemplaza la macro LURE_STEP_COUNT recibiendo el valor de VarRepelStepCount sin estado global.
func LureStepCount(repelStepVar uint16) uint16 {
	if IsLastUsedLure(repelStepVar) {
		return RepelLureSteps(repelStepVar)
	}
	return 0
}

// RepelStepCount reemplaza la macro REPEL_STEP_COUNT recibiendo el valor de VarRepelStepCount sin estado global.
func RepelStepCount(repelStepVar uint16) uint16 {
	if !IsLastUsedLure(repelStepVar) {
		return RepelLureSteps(repelStepVar)
	}
	return 0
}

// ItemSellFactor reemplaza ITEM_SELL_FACTOR recibiendo I_SELL_VALUE_FRACTION sin acoplar a [P02] config.
func ItemSellFactor(sellValueFractionGen uint8) uint8 {
	if sellValueFractionGen >= uint8(Gen9) {
		return 4
	}
	return 2
}