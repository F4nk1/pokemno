// PBH Ref: include/constants/battle_ai.h

package constants

// AIFlag representa una máscara de bits de 64 bits para flags de la IA de combate.
// Equivale a `#define AI_FLAG(x) ((u64)1 << x)` en C.
// Ver docs/ai_flags.md en PBH para más detalles.
type AIFlag uint64

const (
	AIFlagCheckBadMove             AIFlag = 1 << 0  // AI will avoid using moves that are likely to fail or be ineffective in the current situation.
	AIFlagTryToFaint               AIFlag = 1 << 1  // AI will prioritize KOing the player's mon if able.
	AIFlagCheckViability           AIFlag = 1 << 2  // AI damaging moves and move effects to determine the best available move in the current situation.
	AIFlagForceSetupFirstTurn      AIFlag = 1 << 3  // AI will prioritize using setup moves on the first turn at the expensve of all else. AI_FLAG_CHECK_VIABILITY will instead do this when the AI determines it makes sense.
	AIFlagRisky                    AIFlag = 1 << 4  // AI will generally behave more recklessly, prioritizing damage over accuracy, explosions, etc.
	AIFlagTryTo2HKO                AIFlag = 1 << 5  // AI adds score bonus to any move the AI has that either OHKOs or 2HKOs the player.
	AIFlagPreferBatonPass          AIFlag = 1 << 6  // AI prefers raising its own stats and setting for / using Baton Pass.
	AIFlagDoubleBattle             AIFlag = 1 << 7  // Automatically set for double battles, handles AI behaviour with partner.
	AIFlagHPAware                  AIFlag = 1 << 8  // AI will favour certain move effects based on how much remaining HP it and the player's mon have.
	AIFlagPowerfulStatus           AIFlag = 1 << 9  // AI prefers moves that set up field effects or side statuses, even if the user can faint the target.
	// New, Trainer Handicap Flags
	AIFlagNegateUnaware            AIFlag = 1 << 10 // AI is NOT aware of negating effects like wonder room, mold breaker, etc.
	AIFlagWillSuicide              AIFlag = 1 << 11 // AI will use explosion / self destruct / final gambit / etc.
	// New, Trainer Strategy Flags
	AIFlagPreferStatusMoves        AIFlag = 1 << 12 // AI gets a score bonus for status moves. Should be combined with AI_FLAG_CHECK_BAD_MOVE to prevent using only status moves.
	AIFlagStall                    AIFlag = 1 << 13 // AI stalls battle and prefers secondary damage/trapping/etc. TODO not finished.
	AIFlagSmartSwitching           AIFlag = 1 << 14 // AI includes a lot more switching checks. Automatically includes AI_FLAG_SMART_MON_CHOICES.
	AIFlagAcePokemon               AIFlag = 1 << 15 // AI has an Ace Pokemon. The last Pokemon in the party will not be used until it's the last one remaining.
	AIFlagOmniscient               AIFlag = 1 << 16 // AI has full knowledge of player moves, abilities, hold items.
	AIFlagSmartMonChoices          AIFlag = 1 << 17 // AI will make smarter decisions when choosing which mon to send out mid-battle and after a KO, which are separate decisions. Automatically included by AI_FLAG_SMART_SWITCHING.
	AIFlagConservative             AIFlag = 1 << 18 // AI assumes all moves will low roll damage.
	AIFlagSequenceSwitching        AIFlag = 1 << 19 // AI switches in mons in exactly party order, and never switches mid-battle.
	AIFlagDoubleAcePokemon         AIFlag = 1 << 20 // AI has *two* Ace Pokémon. The last two Pokémons in the party won't be used unless they're the last ones remaining. Goes well in battles where the trainer ID equals to twins, couples, etc.
	AIFlagWeighAbilityPrediction   AIFlag = 1 << 21 // AI will predict player's ability based on aiRating
	AIFlagPreferHighestDamageMove  AIFlag = 1 << 22 // AI adds score to highest damage move regardless of accuracy or secondary effect
	AIFlagPredictSwitch            AIFlag = 1 << 23 // AI will predict the player's switches and switchins based on how it would handle the situation. Recommend using AI_FLAG_OMNISCIENT
	AIFlagPredictIncomingMon       AIFlag = 1 << 24 // AI will score against the predicting incoming mon if it predicts the player to switch. Requires AI_FLAG_PREDICT_SWITCH
	AIFlagPPStallPrevention        AIFlag = 1 << 25 // AI keeps track of the player's switches where the incoming mon is immune to the chosen move
	AIFlagPredictMove              AIFlag = 1 << 26 // AI will predict the player's move based on what move it would use in the same situation. Recommend using AI_FLAG_OMNISCIENT
	AIFlagSmartTera                AIFlag = 1 << 27 // AI will make smarter decisions when choosing whether to terrastalize (default is to always tera whenever available).
	AIFlagAssumeSTAB               AIFlag = 1 << 28 // AI knows player's STAB moves, but nothing else. Restricted version of AI_FLAG_OMNISCIENT.
	AIFlagAssumeStatusMoves        AIFlag = 1 << 29 // AI has a chance to know certain non-damaging moves, and also Fake Out and Super Fang. Restricted version of AI_FLAG_OMNISCIENT.
	AIFlagAttacksPartner           AIFlag = 1 << 30 // AI specific to double battles; AI can deliberately attack its 'partner.'
	AIFlagKnowOpponentParty        AIFlag = 1 << 31 // AI knows all the species in the player's party, but not moves/items/abilities unless they've been seen.
	AIFlagRandomizeSwitchin        AIFlag = 1 << 32 // AI will randomly choose between eligible switchin candidates of a given category instead of picking the last one in the party.
	AIFlagRandomizePartyIndices    AIFlag = 1 << 33 // AI will randomize the order of the mons in its party, including the lead. Not an AI flag really, just a way to trigger TPP functionality

	// The following options are enough to have a basic/smart trainer. Any other addtion could make the trainer worse/better depending on the flag
	AIFlagBasicTrainer = AIFlagCheckBadMove | AIFlagTryToFaint | AIFlagCheckViability
	AIFlagSmartTrainer = AIFlagBasicTrainer | AIFlagOmniscient | AIFlagSmartSwitching | AIFlagSmartMonChoices | AIFlagPPStallPrevention | AIFlagSmartTera | AIFlagRandomizeSwitchin
	AIFlagPrediction   = AIFlagPredictSwitch | AIFlagPredictIncomingMon | AIFlagPredictMove
	AIFlagAssumptions  = AIFlagAssumeSTAB | AIFlagAssumeStatusMoves | AIFlagWeighAbilityPrediction

	// 'other' ai logic flags
	AIFlagDynamicFunc AIFlag = 1 << 60 // Create custom AI functions for specific battles via "setdynamicaifunc" cmd
	AIFlagRoaming     AIFlag = 1 << 61
	AIFlagSafari      AIFlag = 1 << 62
	AIFlagFirstBattle AIFlag = 1 << 63
)

const AIScoreDefault = 100 // Default score for all AI moves.