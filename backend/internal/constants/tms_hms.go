// PBH Ref: include/constants/tms_hms.h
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