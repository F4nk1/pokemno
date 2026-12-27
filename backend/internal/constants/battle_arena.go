// PBH Ref: include/constants/battle_arena.h

package constants

// BattleArenaFunc identifica las operaciones de la Arena Batalla (BATTLE_ARENA_FUNC_*).
type BattleArenaFunc uint8

const (
	BattleArenaFuncInit           BattleArenaFunc = 0
	BattleArenaFuncGetData        BattleArenaFunc = 1
	BattleArenaFuncSetData        BattleArenaFunc = 2
	BattleArenaFuncSave           BattleArenaFunc = 3
	BattleArenaFuncSetPrize       BattleArenaFunc = 4
	BattleArenaFuncGivePrize      BattleArenaFunc = 5
	BattleArenaFuncGetTrainerName BattleArenaFunc = 6
)

// ArenaData identifica los campos de datos de la Arena Batalla (ARENA_DATA_*).
type ArenaData uint8

const (
	ArenaDataPrize           ArenaData = 0
	ArenaDataWinStreak       ArenaData = 1
	ArenaDataWinStreakActive ArenaData = 2
)

// ArenaCategory identifica las categorías de evaluación de la Arena (ARENA_CATEGORY_*).
type ArenaCategory uint8

const (
	ArenaCategoryMind  ArenaCategory = 0
	ArenaCategorySkill ArenaCategory = 1
	ArenaCategoryBody  ArenaCategory = 2
)

// ArenaResult identifica el resultado de la evaluación en la Arena (ARENA_RESULT_*).
type ArenaResult uint8

const (
	ArenaResultRunning    ArenaResult = 0 // For intermediate steps, when BattleArena_ShowJudgmentWindow should be called again immediately
	ArenaResultStepDone   ArenaResult = 1 // A step has been completed, the script may advance to the next instruction
	ArenaResultPlayerWon  ArenaResult = 2
	ArenaResultPlayerLost ArenaResult = 3
	ArenaResultTie        ArenaResult = 4
)