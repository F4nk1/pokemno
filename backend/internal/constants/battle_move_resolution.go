// PBH Ref: include/constants/battle_move_resolution.h

package constants

type Obedience uint8

const (
	Obeys Obedience = iota
	DisobeysLoafs
	DisobeysHitsSelf
	DisobeysFallAsleep
	DisobeysWhileAsleep
	DisobeysRandomMove
)

type CancelerResult uint8

const (
	CancelerResultSuccess CancelerResult = iota
	CancelerResultBreak                  // Runs script. Increments state
	CancelerResultPause                  // Runs script. Does not increment state
	CancelerResultFailure                // Move failed, jump to script that handles the failure
)

type CancelerState uint8

const (
	CancelerStanceChange1 CancelerState = iota
	CancelerClearFlags
	CancelerSkyDrop
	CancelerRecharge
	CancelerChillyReception
	CancelerAsleepOrFrozen
	CancelerPowerPoints
	CancelerObedience
	CancelerTruant
	CancelerFocusGen5
	CancelerFlinch
	CancelerDisabled
	CancelerVolatileBlocked // Gravity / Heal Block / Throat Chop
	CancelerTaunted
	CancelerImprisoned
	CancelerConfused
	CancelerGhost
	CancelerParalyzed
	CancelerInfatuation
	CancelerZMoves
	CancelerChoiceLock
	CancelerCallSubmove
	CancelerThaw
	CancelerStanceChange2
	CancelerAttackString
	CancelerSetTargets
	CancelerPPDeduction
	CancelerMoveSpecificMessage
	CancelerSkyBattle
	CancelerWeatherPrimal
	CancelerFocusPreGen5
	CancelerBide
	CancelerMoveFailure
	CancelerMoveEffectFailureTarget
	CancelerPowderStatus
	CancelerPriorityBlock
	CancelerProtean
	CancelerExplodingDamp
	CancelerExplosion
	CancelerCharging
	CancelerNoTarget
	CancelerTookAttack
	CancelerTargetFailure
	CancelerNotFullyProtected
	CancelerMultihitMoves
	CancelerEnd
)

type MoveEndResult uint8

const (
	MoveEndResultContinue MoveEndResult = iota
	MoveEndResultRunScript
	MoveEndResultBreak
)

// MoveEndState defines cases for Cmd_moveend — Order matters!
type MoveEndState uint8

const (
	MoveEndSetValues MoveEndState = iota
	MoveEndProtectLikeEffect
	MoveEndAbsorb
	MoveEndRage
	MoveEndSynchronizeTarget
	MoveEndAbilities
	MoveEndFormChangeOnHit // Disguise / Gulp Missile
	MoveEndAbilitiesAttacker
	MoveEndQueueDancer
	MoveEndStatusImmunityAbilities // TODO: Do berries come before????
	MoveEndSynchronizeAttacker
	MoveEndAttackerInvisible
	MoveEndAttackerVisible
	MoveEndTargetVisible
	MoveEndItemEffectsTarget
	MoveEndItemEffectsAttacker1
	MoveEndSymbiosis
	MoveEndSubstitute
	MoveEndFaintBlock
	MoveEndSkyDropConfuse
	MoveEndUpdateLastMoves
	MoveEndMirrorMove
	MoveEndNextTarget             // Everything up until here is handled for each strike of a spread move
	MoveEndHPThresholdItemsTarget // Activation only during a multi hit move / ability (Parental Bond)
	MoveEndMultihitMove
	MoveEndDefrost
	MoveEndSheerForce // If move is Sheer Force affected, skip to Hit Escape + One
	MoveEndMoveBlock
	MoveEndItemEffectsAttacker2
	MoveEndAbilityEffectFoesFainted // Moxie-like abilities / Battle Bond / Magician
	MoveEndShellTrap
	MoveEndColorChange // Color Change / Berserk / Anger Shell
	MoveEndKeeMarangaHPThresholdItemTarget
	MoveEndCardButton // Red Card / Eject Button
	MoveEndLifeOrbShellBell
	MoveEndFormChange
	MoveEndEmergencyExit
	MoveEndHitEscape
	MoveEndPickpocket
	MoveEndItemsEffectsAll
	MoveEndWhiteHerb
	MoveEndOpportunist
	MoveEndMirrorHerb
	MoveEndThirdMoveBlock
	MoveEndEjectPack
	MoveEndClearBits
	MoveEndDancer
	MoveEndPursuitNextAction
	MoveEndCount

	// This guarantees a correct jump if new moveends are added directly after MoveEndHitEscape
	MoveEndJumpToHitEscapePlusOne = MoveEndHitEscape + 1
)