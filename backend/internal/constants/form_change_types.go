// PBH Ref: include/constants/form_change_types.h
package constants

// FormChangeBattleHPPercentArguments son argumentos param2 para
// FormChangeBattleHPPercentTurnEnd / FormChangeBattleHPPercentSendOut.
type FormChangeBattleHPPercentArguments uint8

const (
	HPHigherThan FormChangeBattleHPPercentArguments = 1 + iota
	HPLowerEqThan
)

// FormChangeMoveArguments son argumentos param2 para FormChangeMove.
type FormChangeMoveArguments uint8

const (
	WhenLearned FormChangeMoveArguments = iota
	WhenForgotten
)

// FormChangeItemUseArguments son argumentos param2 para FormChangeItemUse
// (prefijados con FormChange para evitar colisiones en package constants).
type FormChangeItemUseArguments uint8

const (
	FormChangeDay FormChangeItemUseArguments = 1 + iota
	FormChangeNight
)

const FusionTerminator uint8 = 0xFF

type FormChange uint8

const (
	FormChangeTerminator FormChange = iota
	// Form change that activates when the specified item is given to or taken from the selected Pokémon.
	// param1: item to hold.
	// param2: ability to check for, optional.
	FormChangeItemHold
	// Form change that activates when the item is used on the selected Pokémon.
	// param1: item to use
	// param2: time of day to check, optional.
	// - FormChangeDay if Form change that activates in the daytime.
	// - FormChangeNight if Form change that activates at nighttime.
	// - 0 if irrelevant, but param3 is necessary.
	// param3: illegal statuses to have, optional.
	FormChangeItemUse
	// TODO: Form change that activates when the Pokémon learns or forgets the move.
	// param1: move to check for
	// param2:
	// - WhenLearned if Form change that activates when move is forgotten
	// - WhenForgotten if Form change that activates when move is learned
	FormChangeMove
	// Form change that activates when the Pokémon is withdrawn from the PC or Daycare.
	// - No parameters.
	FormChangeWithdraw
	// Form change that activates when the Pokémon faints, either in battle or in the overworld by poison.
	// - No parameters.
	FormChangeFaint
	// Form change that activates when the Pokémon is sent out at the beginning of a battle
	// param1: item to hold, optional
	// param2: a move that will be replaced, optional
	// param3: a new move to replace it with, optional
	FormChangeBeginBattle
	// Form change that activates at the end of a battle. If species is not specified and it's on the player's side, it will try to use the value saved in gBattleStruct->partyState[x][y].changedSpecies from a previous form change.
	// param1: item to hold, optional
	// param2: a move that will be replaced, optional
	// param3: a new move to replace it with, optional
	FormChangeEndBattle
	// Form change that activates at the end of a battle based on the environment if it participated in the battle and hasn't fainted. Takes priority over FormChangeEndBattle.
	// param1: battle environment to check.
	FormChangeEndBattleEnvironment
	// Form change that activates when the Pokémon is switched out in battle.
	// param1: (optional) ability to check
	FormChangeBattleSwitchOut
	// Form change that activates when the Pokémon is switched-in in battle.
	// This form change happens before other abilities like Neutralizing Gas.
	// param1: ability to check
	FormChangeBattleSwitchIn
	// Form change that activates when the Pokémon's HP % passes a certain threshold.
	// param1: Ability to check.
	// param2: HP comparer
	// - HPHigherThan if the form triggers when the current HP is higher than the specified threshold.
	// - HPLowerEqThan if the form triggers when the current HP is lower or equal than the specified threshold.
	// param3: HP percentage threshold.
	// param4: (optional) Minimum level to do form change
	FormChangeBattleHPPercentTurnEnd
	// Form change that activates when the Pokémon's HP % passes a certain threshold when sent out into battle.
	// param1: Ability to check.
	// param2: HP comparer
	// - HPHigherThan if the form triggers when the current HP is higher than the specified threshold.
	// - HPLowerEqThan if the form triggers when the current HP is lower or equal than the specified threshold.
	// param3: HP percentage threshold.
	// param4: (optional) Minimum level to do form change
	FormChangeBattleHPPercentSendOut
	// Form change that activates when the Pokémon's HP % passes a certain threshold when using a move.
	// param1: Ability to check.
	// param2: HP comparer
	// - HPHigherThan if the form triggers when the current HP is higher than the specified threshold.
	// - HPLowerEqThan if the form triggers when the current HP is lower or equal than the specified threshold.
	// param3: HP percentage threshold.
	// param4: Move used.
	FormChangeBattleHPPercentDuringMove
	// Form change that activates when the mon has the defined item.
	// If it's on the player's side, it also requires ItemMegaRing in the user's bag and for the player to trigger it by pressing START before selecting a move.
	// param1: item to hold.
	FormChangeBattleMegaEvolutionItem
	// Form change that activates when the mon has the defined move.
	// If it's on the player's side, it also requires ItemMegaRing in the user's bag and for the player to trigger it by pressing START before selecting a move.
	// param1: move to have.
	FormChangeBattleMegaEvolutionMove
	// Form change that activates automatically when entering battle with the specified item.
	// If the item is a Red Orb, it uses the Omega Symbol for the animation and icon. Otherwise, it defaults to the Alpha symbol.
	// The battle indicator icon is based on the species, with Primal Groudon's as Omega and otherwise being Alpha.
	// param1: item to hold.
	FormChangeBattlePrimalReversion
	// Form change that activates when a specific weather is set during battle.
	// param1: weather to check
	// param2: (optional) revert if specified ability is lost
	FormChangeBattleWeather
	// Form change that activates automatically when the turn ends.
	// param1: ability to check.
	FormChangeBattleTurnEnd
	// Form change that activates when the mon has the defined item.
	// If it's on the player's side, it also requires for the player to trigger it by pressing START before selecting a move.
	// param1: item to hold.
	FormChangeBattleUltraBurst
	// Form change that activates when the mon Dynamaxes.
	// - No parameters
	FormChangeBattleGigantamax
	// Form change that activates at a certain time of day in the overworld automatically.
	// param1: time of day to check.
	// - FormChangeDay if Form change that activates in the daytime.
	// - FormChangeNight if Form change that activates at nighttime.
	FormChangeTimeOfDay
	// Form change that depends on a multichoice (e.g. Rotom Catalog).
	// param1: multichoice list (starting at 0).
	FormChangeItemUseMultichoice
	// Form change that activates when inflicted with a specific status
	// param1: status
	FormChangeStatus
	// Form change that activates after receiving an attack.
	// param1: ability
	// param2: move category to check
	FormChangeBattleHitByMoveCategory
	// Form change that activates after hitting itself in confusion.
	// param1: ability
	FormChangeBattleHitByConfusionSelfDmg
	// Form change that activates when terastallized as a specific type
	// param1: tera type
	FormChangeBattleTerastallization
	// Form change that activates at midnight after a certain amount of days has passed.
	// Adding this form change will automatically make the countdown start as soon the Pokémon changes into a species other than the one specified for this form change.
	// param1: amount of days
	FormChangeDaysPassed
	// Form change that activates before using a move.
	// param1: move to check
	// param2: ability to check, optional
	FormChangeBattleBeforeMove
	// Form change that activates after using a move.
	// param1: move to check
	// param2: ability to check, optional
	FormChangeBattleAfterMove
	// Form change that activates before using a specific move category.
	// param1: move category to check
	// param2: ability to check, optional
	FormChangeBattleBeforeMoveCategory
	// Form change that activates when overworld weather changes.
	// param1: weather to check.
	FormChangeOverworldWeather
	// Form change that activates when the Pokémon is deposited into the PC or Daycare.
	FormChangeDeposit
	// Form change for Minior, which appears unchanged when encountered in the wild
	FormChangeBeginWildEncounter
)