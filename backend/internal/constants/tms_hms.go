// PBH Ref: include/constants/tms_hms.h, include/item.h (GetItemTMHMIndex/GetItemTMHMMoveId/GetTMHMItemIdFromMoveId/GetTMHMItemId/GetTMHMMoveId), src/item.c (gTMHMItemMoveIds)
package constants

// TMHMID identifica las 50 MTs (TM01..TM50) y 8 MOs (HM01..HM08) en orden canónico de PBH.
type TMHMID uint8

const (
	// TMs (FOREACH_TM)
	TMFocusPunch TMHMID = iota
	TMDragonClaw
	TMWaterPulse
	TMCalmMind
	TMRoar
	TMToxic
	TMHail
	TMBulkUp
	TMBulletSeed
	TMHiddenPower
	TMSunnyDay
	TMTaunt
	TMIceBeam
	TMBlizzard
	TMHyperBeam
	TMLightScreen
	TMProtect
	TMRainDance
	TMGigaDrain
	TMSafeguard
	TMFrustration
	TMSolarBeam
	TMIronTail
	TMThunderbolt
	TMThunder
	TMEarthquake
	TMReturn
	TMDig
	TMPsychic
	TMShadowBall
	TMBrickBreak
	TMDoubleTeam
	TMReflect
	TMShockWave
	TMFlamethrower
	TMSludgeBomb
	TMSandstorm
	TMFireBlast
	TMRockTomb
	TMAerialAce
	TMTorment
	TMFacade
	TMSecretPower
	TMRest
	TMAttract
	TMThief
	TMSteelWing
	TMSkillSwap
	TMSnatch
	TMOverheat

	// HMs (FOREACH_HM)
	HMCut
	HMFly
	HMSurf
	HMStrength
	HMFlash
	HMRockSmash
	HMWaterfall
	HMDive

	NumTMHMs
)

const (
	NumTMs uint8 = 50
	NumHMs uint8 = 8
)

// TMMoves devuelve los 50 movimientos de MT (FOREACH_TM) en orden canónico.
func TMMoves() [50]Move {
	return [50]Move{
		MoveFocusPunch,
		MoveDragonClaw,
		MoveWaterPulse,
		MoveCalmMind,
		MoveRoar,
		MoveToxic,
		MoveHail,
		MoveBulkUp,
		MoveBulletSeed,
		MoveHiddenPower,
		MoveSunnyDay,
		MoveTaunt,
		MoveIceBeam,
		MoveBlizzard,
		MoveHyperBeam,
		MoveLightScreen,
		MoveProtect,
		MoveRainDance,
		MoveGigaDrain,
		MoveSafeguard,
		MoveFrustration,
		MoveSolarBeam,
		MoveIronTail,
		MoveThunderbolt,
		MoveThunder,
		MoveEarthquake,
		MoveReturn,
		MoveDig,
		MovePsychic,
		MoveShadowBall,
		MoveBrickBreak,
		MoveDoubleTeam,
		MoveReflect,
		MoveShockWave,
		MoveFlamethrower,
		MoveSludgeBomb,
		MoveSandstorm,
		MoveFireBlast,
		MoveRockTomb,
		MoveAerialAce,
		MoveTorment,
		MoveFacade,
		MoveSecretPower,
		MoveRest,
		MoveAttract,
		MoveThief,
		MoveSteelWing,
		MoveSkillSwap,
		MoveSnatch,
		MoveOverheat,
	}
}

// HMMoves devuelve los 8 movimientos de MO (FOREACH_HM) en orden canónico.
func HMMoves() [8]Move {
	return [8]Move{
		MoveCut,
		MoveFly,
		MoveSurf,
		MoveStrength,
		MoveFlash,
		MoveRockSmash,
		MoveWaterfall,
		MoveDive,
	}
}

// TMHMMoves devuelve los 58 movimientos de MT y MO combinados (FOREACH_TMHM).
func TMHMMoves() [58]Move {
	var all [58]Move
	tms := TMMoves()
	hms := HMMoves()
	copy(all[:50], tms[:])
	copy(all[50:], hms[:])
	return all
}

// TMHMMove devuelve el movimiento asociado a un TMHMID, o MoveNone si está fuera de rango.
func TMHMMove(id TMHMID) Move {
	if id >= NumTMHMs {
		return MoveNone
	}
	all := TMHMMoves()
	return all[id]
}

// tmHMItems devuelve los 58 objetos de MT (TM01..TM50) y MO (HM01..HM08) en orden canónico de PBH.
func tmHMItems() [58]Item {
	var all [58]Item
	for i := 0; i < int(NumTMs); i++ {
		all[i] = ItemTM01 + Item(i)
	}
	for i := 0; i < int(NumHMs); i++ {
		all[int(NumTMs)+i] = ItemHM01 + Item(i)
	}
	return all
}

// GetItemTMHMIndex devuelve el índice 1-based de una MT (1..50) o MO (51..58) en gTMHMItemMoveIds,
// o 0 si item no corresponde a ninguna MT/MO activa (PBH: include/item.h:GetItemTMHMIndex).
func GetItemTMHMIndex(item Item) uint8 {
	if item >= ItemTM01 && item < ItemTM01+Item(NumTMs) {
		return uint8(item-ItemTM01) + 1
	}
	if item >= ItemHM01 && item < ItemHM01+Item(NumHMs) {
		return NumTMs + uint8(item-ItemHM01) + 1
	}
	return 0
}

// GetItemTMHMMoveId devuelve el movimiento enseñado por una MT o MO, o MoveNone si no es MT/MO
// (PBH: include/item.h:GetItemTMHMMoveId).
func GetItemTMHMMoveId(item Item) Move {
	idx := GetItemTMHMIndex(item)
	if idx == 0 {
		return MoveNone
	}
	return TMHMMove(TMHMID(idx - 1))
}

// GetTMHMItemIdFromMoveId devuelve el objeto MT/MO que enseña move, o ItemNone si no existe
// (PBH: include/item.h:GetTMHMItemIdFromMoveId).
func GetTMHMItemIdFromMoveId(move Move) Item {
	if move == MoveNone {
		return ItemNone
	}
	moves := TMHMMoves()
	items := tmHMItems()
	for i, m := range moves {
		if m == move {
			return items[i]
		}
	}
	return ItemNone
}

// GetTMHMItemId devuelve el objeto MT/MO para un índice 1-based (1..NumTMHMs),
// o ItemNone para 0 o fuera de rango (PBH: include/item.h:GetTMHMItemId).
func GetTMHMItemId(index uint8) Item {
	if index == 0 || index > uint8(NumTMHMs) {
		return ItemNone
	}
	items := tmHMItems()
	return items[index-1]
}

// GetTMHMMoveId devuelve el movimiento MT/MO para un índice 1-based (1..NumTMHMs),
// o MoveNone para 0 o fuera de rango (PBH: include/item.h:GetTMHMMoveId).
func GetTMHMMoveId(index uint8) Move {
	if index == 0 || index > uint8(NumTMHMs) {
		return MoveNone
	}
	return TMHMMove(TMHMID(index - 1))
}
