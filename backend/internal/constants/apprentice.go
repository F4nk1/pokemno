// PBH Ref: include/constants/apprentice.h

package constants

const (
	NumApprentices         = 16
	ApprenticeSpeciesCount = 10

	NumWhichMonQuestions  = MultiPartySize // Definida en include/constants/global.h (PartySize / 2 = 3)
	NumWhichMoveQuestions = 5
	// + 2 below is 1 each for the lead mon question and the win speech question
	MaxApprenticeQuestions = NumWhichMonQuestions + NumWhichMoveQuestions + 2

	// FrontierLvl50 y FrontierLvlOpen se definen en include/constants/global.h
	ApprenticeLvlMode50   = FrontierLvl50 + 1
	ApprenticeLvlModeOpen = FrontierLvlOpen + 1
)

// ApprenticeFunc identifica las operaciones del sistema de Aprendiz (APPRENTICE_FUNC_*).
type ApprenticeFunc uint8

const (
	ApprenticeFuncGaveLvlMode        ApprenticeFunc = 0
	ApprenticeFuncSetLvlMode         ApprenticeFunc = 1
	ApprenticeFuncSetID              ApprenticeFunc = 2
	ApprenticeFuncShuffleSpecies     ApprenticeFunc = 3
	ApprenticeFuncRandomizeQuestions ApprenticeFunc = 4
	ApprenticeFuncAnsweredQuestion   ApprenticeFunc = 5
	ApprenticeFuncIsFinalQuestion    ApprenticeFunc = 6
	ApprenticeFuncMenu               ApprenticeFunc = 7
	ApprenticeFuncPrintMsg           ApprenticeFunc = 8
	ApprenticeFuncReset              ApprenticeFunc = 9
	ApprenticeFuncCheckGone          ApprenticeFunc = 10
	ApprenticeFuncGetQuestion        ApprenticeFunc = 11
	ApprenticeFuncGetNumPartyMons    ApprenticeFunc = 12
	ApprenticeFuncSetPartyMon        ApprenticeFunc = 13
	ApprenticeFuncInitQuestionData   ApprenticeFunc = 14
	ApprenticeFuncFreeQuestionData   ApprenticeFunc = 15
	ApprenticeFuncBufferString       ApprenticeFunc = 16
	ApprenticeFuncSetMove            ApprenticeFunc = 17
	ApprenticeFuncSetLeadMon         ApprenticeFunc = 18
	ApprenticeFuncOpenBag            ApprenticeFunc = 19
	ApprenticeFuncTrySetHeldItem     ApprenticeFunc = 20
	ApprenticeFuncSave               ApprenticeFunc = 21
	ApprenticeFuncSetGfxSaved        ApprenticeFunc = 22
	ApprenticeFuncSetGfx             ApprenticeFunc = 23
	ApprenticeFuncShouldLeave        ApprenticeFunc = 24
	ApprenticeFuncShiftSaved         ApprenticeFunc = 25
)

// ApprenticeMsg identifica los mensajes del sistema de Aprendiz (APPRENTICE_MSG_*).
type ApprenticeMsg uint8

const (
	ApprenticeMsgPleaseTeach         ApprenticeMsg = 0
	ApprenticeMsgReject              ApprenticeMsg = 1
	ApprenticeMsgWhichLvlMode        ApprenticeMsg = 2
	ApprenticeMsgThanksLvlMode       ApprenticeMsg = 3
	ApprenticeMsgWhichMonFirst       ApprenticeMsg = 4
	ApprenticeMsgThanksMonFirst      ApprenticeMsg = 5
	ApprenticeMsgWhichMon            ApprenticeMsg = 6
	ApprenticeMsgThanksMon           ApprenticeMsg = 7
	ApprenticeMsgWhichMove           ApprenticeMsg = 8
	ApprenticeMsgThanksMove          ApprenticeMsg = 9
	ApprenticeMsgWhatHeldItem        ApprenticeMsg = 10
	ApprenticeMsgPickWinSpeech       ApprenticeMsg = 11
	ApprenticeMsgThanksHeldItem      ApprenticeMsg = 12
	ApprenticeMsgHoldNothing         ApprenticeMsg = 13
	ApprenticeMsgThanksNoHeldItem    ApprenticeMsg = 14
	ApprenticeMsgThanksWinSpeech     ApprenticeMsg = 15
	ApprenticeMsgItemAlreadySuggested ApprenticeMsg = 16
)

// ApprenticeQuestion identifica el tipo de pregunta del Aprendiz (APPRENTICE_QUESTION_*).
type ApprenticeQuestion uint8

const (
	ApprenticeQuestionWhichFirst ApprenticeQuestion = 1
	ApprenticeQuestionWhichMon   ApprenticeQuestion = 2
	ApprenticeQuestionWhichMove  ApprenticeQuestion = 3
	ApprenticeQuestionWhatItem   ApprenticeQuestion = 4
	ApprenticeQuestionWinSpeech  ApprenticeQuestion = 5
)

// ApprenticeQuestionID es un conjunto distinto de IDs para evitar colisión con ApprenticeQuestion.
// Would be redundant with the above set if they used the same values.
type ApprenticeQuestionID uint8

const (
	QuestionIDWinSpeech  ApprenticeQuestionID = 0
	QuestionIDWhatItem   ApprenticeQuestionID = 1
	QuestionIDWhichMove  ApprenticeQuestionID = 2
	QuestionIDWhichFirst ApprenticeQuestionID = 3
)

// ApprenticeAsk identifica el tipo de menú/pregunta al jugador (APPRENTICE_ASK_*).
// Nota: el valor 5 no existe en PBH original (salta de 4 a 6).
type ApprenticeAsk uint8

const (
	ApprenticeAskWhichLevel ApprenticeAsk = 0
	ApprenticeAsk3Species   ApprenticeAsk = 1
	ApprenticeAsk2Species   ApprenticeAsk = 2
	ApprenticeAskMoves      ApprenticeAsk = 3
	ApprenticeAskGive       ApprenticeAsk = 4
	ApprenticeAskYesNo      ApprenticeAsk = 6
)

// ApprenticeBuff identifica los buffers de texto del Aprendiz (APPRENTICE_BUFF_*).
type ApprenticeBuff uint8

const (
	ApprenticeBuffSpecies1       ApprenticeBuff = 0
	ApprenticeBuffSpecies2       ApprenticeBuff = 1
	ApprenticeBuffSpecies3       ApprenticeBuff = 2
	ApprenticeBuffMove1          ApprenticeBuff = 3
	ApprenticeBuffMove2          ApprenticeBuff = 4
	ApprenticeBuffItem           ApprenticeBuff = 5
	ApprenticeBuffName           ApprenticeBuff = 6
	ApprenticeBuffWinSpeech      ApprenticeBuff = 7
	ApprenticeBuffLevel          ApprenticeBuff = 8
	ApprenticeBuffLeadMonSpecies ApprenticeBuff = 9
)