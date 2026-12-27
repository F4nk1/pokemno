// PBH Ref: include/constants/lilycove_lady.h
package constants

type LilycoveLady uint8

const (
	LilycoveLadyQuiz LilycoveLady = iota
	LilycoveLadyFavor
	LilycoveLadyContest
	LilycoveLadyCount
)

type LilycoveLadyState uint8

const (
	LilycoveLadyStateReady LilycoveLadyState = iota
	LilycoveLadyStateCompleted
	LilycoveLadyStatePrize
)

const LilycoveLadyGiftThreshold uint8 = 5

type QuizAuthor uint8

const (
	QuizAuthorPlayer QuizAuthor = iota
	QuizAuthorOtherPlayer
	QuizAuthorLady
)

// Would be redundant with the above set if GF hadn't mixed the order
type QuizAuthorName uint8

const (
	QuizAuthorNameLady QuizAuthorName = iota
	QuizAuthorNamePlayer
	QuizAuthorNameOtherPlayer
)

// Constants for how many good Pokéblocks the Contest Lady was given
// This determines how her performance is described when her TV show comes on
type ContestLadyPerformance uint8

const (
	ContestLadyNormal ContestLadyPerformance = iota
	ContestLadyGood
	ContestLadyBad
)