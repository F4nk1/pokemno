// PBH Ref: include/constants/easy_chat.h

package constants

// EasyChatType identifica los tipos de pantalla/contexto de Chat Fácil.
type EasyChatType uint8

const (
	EasyChatTypeProfile EasyChatType = 0
	EasyChatTypeBattleStart EasyChatType = 1
	EasyChatTypeBattleWon EasyChatType = 2
	EasyChatTypeBattleLost EasyChatType = 3
	EasyChatTypeMail EasyChatType = 4
	EasyChatTypeInterview EasyChatType = 5
	EasyChatTypeBardSong EasyChatType = 6
	EasyChatTypeFanClub EasyChatType = 7
	EasyChatTypeDummyShow EasyChatType = 8
	EasyChatTypeTrendyPhrase EasyChatType = 9
	EasyChatTypeGabbyAndTy EasyChatType = 10
	EasyChatTypeContestInterview EasyChatType = 11
	EasyChatTypeBattleTowerInterview EasyChatType = 12
	EasyChatTypeGoodSaying EasyChatType = 13
	EasyChatTypeFanQuestion EasyChatType = 14
	EasyChatTypeQuizAnswer EasyChatType = 15
	EasyChatTypeQuizQuestion EasyChatType = 16
	EasyChatTypeQuizSetQuestion EasyChatType = 17
	EasyChatTypeQuizSetAnswer EasyChatType = 18
	EasyChatTypeApprentice EasyChatType = 19
	EasyChatTypeQuestionnaire EasyChatType = 20
)

// EasyChatPerson identifica al personaje mostrado en Chat Fácil.
type EasyChatPerson uint8

const (
	EasyChatPersonReporterMale EasyChatPerson = 0
	EasyChatPersonReporterFemale EasyChatPerson = 1
	EasyChatPersonBoy EasyChatPerson = 2
	EasyChatPersonDisplayNone EasyChatPerson = 3
)

// ECGroup identifica los grupos de palabras de Chat Fácil.
type ECGroup uint16

const (
	ECGroupPokemon ECGroup = 0
	ECGroupTrainer ECGroup = 1
	ECGroupStatus ECGroup = 2
	ECGroupBattle ECGroup = 3
	ECGroupGreetings ECGroup = 4
	ECGroupPeople ECGroup = 5
	ECGroupVoices ECGroup = 6
	ECGroupSpeech ECGroup = 7
	ECGroupEndings ECGroup = 8
	ECGroupFeelings ECGroup = 9
	ECGroupConditions ECGroup = 10
	ECGroupActions ECGroup = 11
	ECGroupLifestyle ECGroup = 12
	ECGroupHobbies ECGroup = 13
	ECGroupTime ECGroup = 14
	ECGroupMisc ECGroup = 15
	ECGroupAdjectives ECGroup = 16
	ECGroupEvents ECGroup = 17
	ECGroupMove1 ECGroup = 18
	ECGroupMove2 ECGroup = 19
	ECGroupTrendySaying ECGroup = 20
	ECGroupPokemonNational ECGroup = 21
	ECNumGroups = 22
)

// If the Pokémon or Move group tables have an ID higher than 511, the word will be seen as
// invalid due to the index looping back to the beginning and not matching the proper value.
// To allow for higher values on those tables, increase the value of ECMaskBits and the max value
// will increase to (2 ^ ECMaskBits). Keep in mind that existing saved words will be shifted.
// ECWord representa una palabra codificada de Chat Fácil (grupo << ECMaskBits | índice).
type ECWord uint16

const (
	ECMaskBits  = 9
	ECMaskGroup = (1 << (16 - ECMaskBits)) - 1
	ECMaskIndex = (1 << ECMaskBits) - 1

	ECNumAlphabetGroups = 27  // 26 (1 for each letter) + 1 (Others)
	ECMaxWordsInGroup   = 270 // The closest is words by letter S, at 262
	NumTrendySayings    = 33

	ECEmptyWord ECWord = 0xFFFF
)

// TRAINER
const (
	ECWordIChooseYou ECWord = (ECWord(ECGroupTrainer) << ECMaskBits)
	ECWordGotcha ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 1
	ECWordTrade ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 2
	ECWordSapphire ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 3
	ECWordEvolve ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 4
	ECWordEncyclopedia ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 5
	ECWordNature ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 6
	ECWordCenter ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 7
	ECWordEgg ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 8
	ECWordLink ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 9
	ECWordSpAbility ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 10
	ECWordTrainer ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 11
	ECWordVersion ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 12
	ECWordPokenav ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 13
	ECWordPokemon ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 14
	ECWordGet ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 15
	ECWordPokedex ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 16
	ECWordRuby ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 17
	ECWordLevel ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 18
	ECWordRed ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 19
	ECWordGreen ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 20
	ECWordBag ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 21
	ECWordFlame ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 22
	ECWordGold ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 23
	ECWordLeaf ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 24
	ECWordSilver ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 25
	ECWordEmerald ECWord = (ECWord(ECGroupTrainer) << ECMaskBits) | 26
)

// STATUS
const (
	ECWordDark ECWord = (ECWord(ECGroupStatus) << ECMaskBits)
	ECWordStench ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 1
	ECWordThickFat ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 2
	ECWordRainDish ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 3
	ECWordDrizzle ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 4
	ECWordArenaTrap ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 5
	ECWordIntimidate ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 6
	ECWordRockHead ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 7
	ECWordColor ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 8
	ECWordAltColor ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 9
	ECWordRock ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 10
	ECWordBeautiful ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 11
	ECWordBeauty ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 12
	ECWordAirLock ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 13
	ECWordPsychic ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 14
	ECWordHyperCutter ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 15
	ECWordFighting ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 16
	ECWordShadowTag ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 17
	ECWordSmart ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 18
	ECWordSmartness ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 19
	ECWordSpeedBoost ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 20
	ECWordCool ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 21
	ECWordCoolness ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 22
	ECWordBattleArmor ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 23
	ECWordCute ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 24
	ECWordCuteness ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 25
	ECWordSturdy ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 26
	ECWordSuctionCups ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 27
	ECWordGrass ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 28
	ECWordClearBody ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 29
	ECWordTorrent ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 30
	ECWordGhost ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 31
	ECWordIce ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 32
	ECWordGuts ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 33
	ECWordRoughSkin ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 34
	ECWordShellArmor ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 35
	ECWordNaturalCure ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 36
	ECWordDamp ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 37
	ECWordGround ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 38
	ECWordLimber ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 39
	ECWordMagnetPull ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 40
	ECWordWhiteSmoke ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 41
	ECWordSynchronize ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 42
	ECWordOvergrow ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 43
	ECWordSwiftSwim ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 44
	ECWordSandStream ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 45
	ECWordSandVeil ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 46
	ECWordKeenEye ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 47
	ECWordInnerFocus ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 48
	ECWordStatic ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 49
	ECWordType ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 50
	ECWordTough ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 51
	ECWordToughness ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 52
	ECWordShedSkin ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 53
	ECWordHugePower ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 54
	ECWordVoltAbsorb ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 55
	ECWordWaterAbsorb ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 56
	ECWordElectric ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 57
	ECWordForecast ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 58
	ECWordSereneGrace ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 59
	ECWordPoison ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 60
	ECWordPoisonPoint ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 61
	ECWordDragon ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 62
	ECWordTrace ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 63
	ECWordOblivious ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 64
	ECWordTruant ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 65
	ECWordRunAway ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 66
	ECWordStickyHold ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 67
	ECWordCloudNine ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 68
	ECWordNormal ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 69
	ECWordSteel ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 70
	ECWordIlluminate ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 71
	ECWordEarlyBird ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 72
	ECWordHustle ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 73
	ECWordShine ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 74
	ECWordFlying ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 75
	ECWordDrought ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 76
	ECWordLightningrod ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 77
	ECWordCompoundeyes ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 78
	ECWordMarvelScale ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 79
	ECWordWonderGuard ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 80
	ECWordInsomnia ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 81
	ECWordLevitate ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 82
	ECWordPlus ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 83
	ECWordPressure ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 84
	ECWordLiquidOoze ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 85
	ECWordColorChange ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 86
	ECWordSoundproof ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 87
	ECWordEffectSpore ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 88
	ECWordPKRS ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 89
	ECWordFire ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 90
	ECWordFlameBody ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 91
	ECWordMinus ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 92
	ECWordOwnTempo ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 93
	ECWordMagmaArmor ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 94
	ECWordWater ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 95
	ECWordWaterVeil ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 96
	ECWordBug ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 97
	ECWordSwarm ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 98
	ECWordCuteCharm ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 99
	ECWordImmunity ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 100
	ECWordBlaze ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 101
	ECWordPickup ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 102
	ECWordPattern ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 103
	ECWordFlashFire ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 104
	ECWordVitalSpirit ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 105
	ECWordChlorophyll ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 106
	ECWordPurePower ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 107
	ECWordShieldDust ECWord = (ECWord(ECGroupStatus) << ECMaskBits) | 108
)

// BATTLE
const (
	ECWordMatchUp ECWord = (ECWord(ECGroupBattle) << ECMaskBits)
	ECWordGo ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 1
	ECWordNo1 ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 2
	ECWordDecide ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 3
	ECWordLetMeWin ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 4
	ECWordWins ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 5
	ECWordWin ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 6
	ECWordWon ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 7
	ECWordIfIWin ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 8
	ECWordWhenIWin ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 9
	ECWordCanTWin ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 10
	ECWordCanWin ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 11
	ECWordNoMatch ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 12
	ECWordSpirit ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 13
	ECWordDecided ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 14
	ECWordTrumpCard ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 15
	ECWordTakeThat ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 16
	ECWordComeOn ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 17
	ECWordAttack ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 18
	ECWordSurrender ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 19
	ECWordGutsy ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 20
	ECWordTalent ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 21
	ECWordStrategy ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 22
	ECWordSmite ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 23
	ECWordMatch ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 24
	ECWordVictory ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 25
	ECWordOffensive ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 26
	ECWordSense ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 27
	ECWordVersus ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 28
	ECWordFights ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 29
	ECWordPower ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 30
	ECWordChallenge ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 31
	ECWordStrong ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 32
	ECWordTooStrong ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 33
	ECWordGoEasy ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 34
	ECWordFoe ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 35
	ECWordGenius ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 36
	ECWordLegend ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 37
	ECWordEscape ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 38
	ECWordAim ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 39
	ECWordBattle ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 40
	ECWordFight ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 41
	ECWordResuscitate ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 42
	ECWordPoints ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 43
	ECWordSerious ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 44
	ECWordGiveUp ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 45
	ECWordLoss ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 46
	ECWordIfILose ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 47
	ECWordLost ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 48
	ECWordLose ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 49
	ECWordGuard ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 50
	ECWordPartner ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 51
	ECWordReject ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 52
	ECWordAccept ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 53
	ECWordInvincible ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 54
	ECWordReceived ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 55
	ECWordEasy ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 56
	ECWordWeak ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 57
	ECWordTooWeak ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 58
	ECWordPushover ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 59
	ECWordLeader ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 60
	ECWordRule ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 61
	ECWordMove ECWord = (ECWord(ECGroupBattle) << ECMaskBits) | 62
)

// GREETINGS
const (
	ECWordThanks ECWord = (ECWord(ECGroupGreetings) << ECMaskBits)
	ECWordYes ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 1
	ECWordHereGoes ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 2
	ECWordHereICome ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 3
	ECWordHereItIs ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 4
	ECWordYeah ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 5
	ECWordWelcome ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 6
	ECWordOi ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 7
	ECWordHowDo ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 8
	ECWordCongrats ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 9
	ECWordGiveMe ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 10
	ECWordSorry ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 11
	ECWordApologize ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 12
	ECWordForgive ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 13
	ECWordHeyThere ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 14
	ECWordHello ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 15
	ECWordGoodBye ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 16
	ECWordThankYou ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 17
	ECWordIVeArrived ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 18
	ECWordPardon ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 19
	ECWordExcuse ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 20
	ECWordSeeYa ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 21
	ECWordExcuseMe ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 22
	ECWordWellThen ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 23
	ECWordGoAhead ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 24
	ECWordAppreciate ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 25
	ECWordHeyQues ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 26
	ECWordWhatSUpQues ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 27
	ECWordHuhQues ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 28
	ECWordNo ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 29
	ECWordHi ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 30
	ECWordYeahYeah ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 31
	ECWordByeBye ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 32
	ECWordMeetYou ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 33
	ECWordHey ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 34
	ECWordSmell ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 35
	ECWordListening ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 36
	ECWordHooHah ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 37
	ECWordYahoo ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 38
	ECWordYo ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 39
	ECWordComeOver ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 40
	ECWordCountOn ECWord = (ECWord(ECGroupGreetings) << ECMaskBits) | 41
)

// PEOPLE
const (
	ECWordOpponent ECWord = (ECWord(ECGroupPeople) << ECMaskBits)
	ECWordI ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 1
	ECWordYou ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 2
	ECWordYours ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 3
	ECWordSon ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 4
	ECWordYour ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 5
	ECWordYouRe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 6
	ECWordYouVe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 7
	ECWordMother ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 8
	ECWordGrandfather ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 9
	ECWordUncle ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 10
	ECWordFather ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 11
	ECWordBoy ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 12
	ECWordAdult ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 13
	ECWordBrother ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 14
	ECWordSister ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 15
	ECWordGrandmother ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 16
	ECWordAunt ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 17
	ECWordParent ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 18
	ECWordMan ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 19
	ECWordMe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 20
	ECWordGirl ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 21
	ECWordBabe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 22
	ECWordFamily ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 23
	ECWordHer ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 24
	ECWordHim ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 25
	ECWordHe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 26
	ECWordPlace ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 27
	ECWordDaughter ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 28
	ECWordHis ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 29
	ECWordHeS ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 30
	ECWordArenT ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 31
	ECWordSiblings ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 32
	ECWordKid ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 33
	ECWordChildren ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 34
	ECWordMr ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 35
	ECWordMrs ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 36
	ECWordMyself ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 37
	ECWordIWas ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 38
	ECWordToMe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 39
	ECWordMy ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 40
	ECWordIAm ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 41
	ECWordIVe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 42
	ECWordWho ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 43
	ECWordSomeone ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 44
	ECWordWhoWas ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 45
	ECWordToWhom ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 46
	ECWordWhose ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 47
	ECWordWhoIs ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 48
	ECWordItS ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 49
	ECWordLady ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 50
	ECWordFriend ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 51
	ECWordAlly ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 52
	ECWordPerson ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 53
	ECWordDude ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 54
	ECWordThey ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 55
	ECWordTheyWere ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 56
	ECWordToThem ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 57
	ECWordTheir ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 58
	ECWordTheyRe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 59
	ECWordTheyVe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 60
	ECWordWe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 61
	ECWordBeen ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 62
	ECWordToUs ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 63
	ECWordOur ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 64
	ECWordWeRe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 65
	ECWordRival ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 66
	ECWordWeVe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 67
	ECWordWoman ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 68
	ECWordShe ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 69
	ECWordSheWas ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 70
	ECWordToHer ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 71
	ECWordHers ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 72
	ECWordSheIs ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 73
	ECWordSome ECWord = (ECWord(ECGroupPeople) << ECMaskBits) | 74
)

// VOICES
const (
	ECWordExcl ECWord = (ECWord(ECGroupVoices) << ECMaskBits)
	ECWordExclExcl ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 1
	ECWordQuesExcl ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 2
	ECWordQues ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 3
	ECWordEllipsis ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 4
	ECWordEllipsisExcl ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 5
	ECWordEllipsisEllipsisEllipsis ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 6
	ECWordDash ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 7
	ECWordDashDashDash ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 8
	ECWordUhOh ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 9
	ECWordWaaah ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 10
	ECWordAhaha ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 11
	ECWordOhQues ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 12
	ECWordNope ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 13
	ECWordUrgh ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 14
	ECWordHmm ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 15
	ECWordWhoah ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 16
	ECWordWroooaarExcl ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 17
	ECWordWow ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 18
	ECWordGiggle ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 19
	ECWordSigh ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 20
	ECWordUnbelievable ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 21
	ECWordCries ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 22
	ECWordAgree ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 23
	ECWordEhQues ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 24
	ECWordCry ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 25
	ECWordEhehe ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 26
	ECWordOiOiOi ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 27
	ECWordOhYeah ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 28
	ECWordOh ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 29
	ECWordOops ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 30
	ECWordShocked ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 31
	ECWordEek ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 32
	ECWordGraaah ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 33
	ECWordGwahahaha ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 34
	ECWordWay ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 35
	ECWordTch ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 36
	ECWordHehe ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 37
	ECWordHah ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 38
	ECWordYup ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 39
	ECWordHahaha ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 40
	ECWordAiyeeh ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 41
	ECWordHiyah ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 42
	ECWordFufufu ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 43
	ECWordLol ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 44
	ECWordSnort ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 45
	ECWordHumph ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 46
	ECWordHehehe ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 47
	ECWordHeh ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 48
	ECWordHohoho ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 49
	ECWordUhHuh ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 50
	ECWordOhDear ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 51
	ECWordArrgh ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 52
	ECWordMufufu ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 53
	ECWordMmm ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 54
	ECWordOhKay ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 55
	ECWordOkay ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 56
	ECWordLalala ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 57
	ECWordYay ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 58
	ECWordAww ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 59
	ECWordWowee ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 60
	ECWordGwah ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 61
	ECWordWahahaha ECWord = (ECWord(ECGroupVoices) << ECMaskBits) | 62
)

// SPEECH
const (
	ECWordListen ECWord = (ECWord(ECGroupSpeech) << ECMaskBits)
	ECWordNotVery ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 1
	ECWordMean ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 2
	ECWordLie ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 3
	ECWordLay ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 4
	ECWordRecommend ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 5
	ECWordNitwit ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 6
	ECWordQuite ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 7
	ECWordFrom ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 8
	ECWordFeeling ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 9
	ECWordBut ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 10
	ECWordHowever ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 11
	ECWordCase ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 12
	ECWordThe ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 13
	ECWordMiss ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 14
	ECWordHow ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 15
	ECWordHit ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 16
	ECWordEnough ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 17
	ECWordALot ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 18
	ECWordALittle ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 19
	ECWordAbsolutely ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 20
	ECWordAnd ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 21
	ECWordOnly ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 22
	ECWordAround ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 23
	ECWordProbably ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 24
	ECWordIf ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 25
	ECWordVery ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 26
	ECWordATinyBit ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 27
	ECWordWild ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 28
	ECWordThatS ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 29
	ECWordJust ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 30
	ECWordEvenSo ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 31
	ECWordMustBe ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 32
	ECWordNaturally ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 33
	ECWordForNow ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 34
	ECWordUnderstood ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 35
	ECWordJoking ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 36
	ECWordReady ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 37
	ECWordSomething ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 38
	ECWordSomehow ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 39
	ECWordAlthough ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 40
	ECWordAlso ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 41
	ECWordPerfect ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 42
	ECWordAsMuchAs ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 43
	ECWordReally ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 44
	ECWordTruly ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 45
	ECWordSeriously ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 46
	ECWordTotally ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 47
	ECWordUntil ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 48
	ECWordAsIf ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 49
	ECWordMood ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 50
	ECWordRather ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 51
	ECWordAwfully ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 52
	ECWordMode ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 53
	ECWordMore ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 54
	ECWordTooLate ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 55
	ECWordFinally ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 56
	ECWordAny ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 57
	ECWordInstead ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 58
	ECWordFantastic ECWord = (ECWord(ECGroupSpeech) << ECMaskBits) | 59
)

// ENDINGS
const (
	ECWordWill ECWord = (ECWord(ECGroupEndings) << ECMaskBits)
	ECWordWillBeHere ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 1
	ECWordOr ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 2
	ECWordTimes ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 3
	ECWordWonder ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 4
	ECWordIsItQues ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 5
	ECWordBe ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 6
	ECWordGimme ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 7
	ECWordCould ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 8
	ECWordLikelyTo ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 9
	ECWordWould ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 10
	ECWordIs ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 11
	ECWordIsnTItQues ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 12
	ECWordLetS ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 13
	ECWordOther ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 14
	ECWordAre ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 15
	ECWordWas ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 16
	ECWordWere ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 17
	ECWordThose ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 18
	ECWordIsnT ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 19
	ECWordWonT ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 20
	ECWordCanT ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 21
	ECWordCan ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 22
	ECWordDonT ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 23
	ECWordDo ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 24
	ECWordDoes ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 25
	ECWordWhom ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 26
	ECWordWhich ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 27
	ECWordWasnT ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 28
	ECWordWerenT ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 29
	ECWordHave ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 30
	ECWordHavenT ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 31
	ECWordA ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 32
	ECWordAn ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 33
	ECWordNot ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 34
	ECWordThere ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 35
	ECWordOkQues ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 36
	ECWordSo ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 37
	ECWordMaybe ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 38
	ECWordAbout ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 39
	ECWordOver ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 40
	ECWordIt ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 41
	ECWordAll ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 42
	ECWordFor ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 43
	ECWordOn ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 44
	ECWordOff ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 45
	ECWordAs ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 46
	ECWordTo ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 47
	ECWordWith ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 48
	ECWordBetter ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 49
	ECWordEver ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 50
	ECWordSince ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 51
	ECWordOf ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 52
	ECWordBelongsTo ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 53
	ECWordAt ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 54
	ECWordIn ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 55
	ECWordOut ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 56
	ECWordToo ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 57
	ECWordLike ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 58
	ECWordDid ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 59
	ECWordDidnT ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 60
	ECWordDoesnT ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 61
	ECWordWithout ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 62
	ECWordAfter ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 63
	ECWordBefore ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 64
	ECWordWhile ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 65
	ECWordThan ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 66
	ECWordOnce ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 67
	ECWordAnywhere ECWord = (ECWord(ECGroupEndings) << ECMaskBits) | 68
)

// FEELINGS
const (
	ECWordMeet ECWord = (ECWord(ECGroupFeelings) << ECMaskBits)
	ECWordPlay ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 1
	ECWordHurried ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 2
	ECWordGoes ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 3
	ECWordGiddy ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 4
	ECWordHappy ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 5
	ECWordHappiness ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 6
	ECWordExcite ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 7
	ECWordImportant ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 8
	ECWordFunny ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 9
	ECWordGot ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 10
	ECWordGoHome ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 11
	ECWordDisappointed ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 12
	ECWordDisappoints ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 13
	ECWordSad ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 14
	ECWordTry ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 15
	ECWordTries ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 16
	ECWordHears ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 17
	ECWordThink ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 18
	ECWordHear ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 19
	ECWordWants ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 20
	ECWordMisheard ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 21
	ECWordDislike ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 22
	ECWordAngry ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 23
	ECWordAnger ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 24
	ECWordScary ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 25
	ECWordLonesome ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 26
	ECWordDisappoint ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 27
	ECWordJoy ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 28
	ECWordGets ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 29
	ECWordNever ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 30
	ECWordDarn ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 31
	ECWordDowncast ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 32
	ECWordIncredible ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 33
	ECWordLikes ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 34
	ECWordDislikes ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 35
	ECWordBoring ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 36
	ECWordCare ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 37
	ECWordCares ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 38
	ECWordAllRight ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 39
	ECWordAdore ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 40
	ECWordDisaster ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 41
	ECWordEnjoy ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 42
	ECWordEnjoys ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 43
	ECWordEat ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 44
	ECWordLacking ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 45
	ECWordBad ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 46
	ECWordHard ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 47
	ECWordTerrible ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 48
	ECWordShould ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 49
	ECWordNice ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 50
	ECWordDrink ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 51
	ECWordSurprise ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 52
	ECWordFear ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 53
	ECWordWant ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 54
	ECWordWait ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 55
	ECWordSatisfied ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 56
	ECWordSee ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 57
	ECWordRare ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 58
	ECWordNegative ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 59
	ECWordDone ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 60
	ECWordDanger ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 61
	ECWordDefeated ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 62
	ECWordBeat ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 63
	ECWordGreat ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 64
	ECWordRomantic ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 65
	ECWordQuestion ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 66
	ECWordUnderstand ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 67
	ECWordUnderstands ECWord = (ECWord(ECGroupFeelings) << ECMaskBits) | 68
)

// CONDITIONS
const (
	ECWordHot ECWord = (ECWord(ECGroupConditions) << ECMaskBits)
	ECWordExists ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 1
	ECWordExcess ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 2
	ECWordApproved ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 3
	ECWordHas ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 4
	ECWordGood ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 5
	ECWordLess ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 6
	ECWordMomentum ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 7
	ECWordGoing ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 8
	ECWordWeird ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 9
	ECWordBusy ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 10
	ECWordTogether ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 11
	ECWordFull ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 12
	ECWordAbsent ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 13
	ECWordBeing ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 14
	ECWordNeed ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 15
	ECWordTasty ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 16
	ECWordSkilled ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 17
	ECWordNoisy ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 18
	ECWordBig ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 19
	ECWordLate ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 20
	ECWordClose ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 21
	ECWordDocile ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 22
	ECWordAmusing ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 23
	ECWordEntertaining ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 24
	ECWordPerfection ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 25
	ECWordPretty ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 26
	ECWordHealthy ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 27
	ECWordExcellent ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 28
	ECWordUpsideDown ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 29
	ECWordCold ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 30
	ECWordRefreshing ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 31
	ECWordUnavoidable ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 32
	ECWordMuch ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 33
	ECWordOverwhelming ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 34
	ECWordFabulous ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 35
	ECWordElse ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 36
	ECWordExpensive ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 37
	ECWordCorrect ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 38
	ECWordImpossible ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 39
	ECWordSmall ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 40
	ECWordDifferent ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 41
	ECWordTired ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 42
	ECWordSkill ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 43
	ECWordTop ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 44
	ECWordNonStop ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 45
	ECWordPreposterous ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 46
	ECWordNone ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 47
	ECWordNothing ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 48
	ECWordNatural ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 49
	ECWordBecomes ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 50
	ECWordLukewarm ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 51
	ECWordFast ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 52
	ECWordLow ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 53
	ECWordAwful ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 54
	ECWordAlone ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 55
	ECWordBored ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 56
	ECWordSecret ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 57
	ECWordMystery ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 58
	ECWordLacks ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 59
	ECWordBest ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 60
	ECWordLousy ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 61
	ECWordMistake ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 62
	ECWordKind ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 63
	ECWordWell ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 64
	ECWordWeakened ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 65
	ECWordSimple ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 66
	ECWordSeems ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 67
	ECWordBadly ECWord = (ECWord(ECGroupConditions) << ECMaskBits) | 68
)

// ACTIONS
const (
	ECWordMeets ECWord = (ECWord(ECGroupActions) << ECMaskBits)
	ECWordConcede ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 1
	ECWordGive ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 2
	ECWordGives ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 3
	ECWordPlayed ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 4
	ECWordPlays ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 5
	ECWordCollect ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 6
	ECWordWalking ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 7
	ECWordWalks ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 8
	ECWordSays ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 9
	ECWordWent ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 10
	ECWordSaid ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 11
	ECWordWakeUp ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 12
	ECWordWakesUp ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 13
	ECWordAngers ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 14
	ECWordTeach ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 15
	ECWordTeaches ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 16
	ECWordPlease ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 17
	ECWordLearn ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 18
	ECWordChange ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 19
	ECWordStory ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 20
	ECWordTrust ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 21
	ECWordLavish ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 22
	ECWordListens ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 23
	ECWordHearing ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 24
	ECWordTrains ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 25
	ECWordChoose ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 26
	ECWordCome ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 27
	ECWordCame ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 28
	ECWordSearch ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 29
	ECWordMake ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 30
	ECWordCause ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 31
	ECWordKnow ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 32
	ECWordKnows ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 33
	ECWordRefuse ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 34
	ECWordStores ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 35
	ECWordBrag ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 36
	ECWordIgnorant ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 37
	ECWordThinks ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 38
	ECWordBelieve ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 39
	ECWordSlide ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 40
	ECWordEats ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 41
	ECWordUse ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 42
	ECWordUses ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 43
	ECWordUsing ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 44
	ECWordCouldnT ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 45
	ECWordCapable ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 46
	ECWordDisappear ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 47
	ECWordAppear ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 48
	ECWordThrow ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 49
	ECWordWorry ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 50
	ECWordSlept ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 51
	ECWordSleep ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 52
	ECWordRelease ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 53
	ECWordDrinks ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 54
	ECWordRuns ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 55
	ECWordRun ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 56
	ECWordWorks ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 57
	ECWordWorking ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 58
	ECWordTalking ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 59
	ECWordTalk ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 60
	ECWordSink ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 61
	ECWordSmack ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 62
	ECWordPretend ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 63
	ECWordPraise ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 64
	ECWordOverdo ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 65
	ECWordShow ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 66
	ECWordLooks ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 67
	ECWordSees ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 68
	ECWordSeek ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 69
	ECWordOwn ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 70
	ECWordTake ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 71
	ECWordAllow ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 72
	ECWordForget ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 73
	ECWordForgets ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 74
	ECWordAppears ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 75
	ECWordFaint ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 76
	ECWordFainted ECWord = (ECWord(ECGroupActions) << ECMaskBits) | 77
)

// LIFESTYLE
const (
	ECWordChores ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits)
	ECWordHome ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 1
	ECWordMoney ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 2
	ECWordAllowance ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 3
	ECWordBath ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 4
	ECWordConversation ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 5
	ECWordSchool ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 6
	ECWordCommemorate ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 7
	ECWordHabit ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 8
	ECWordGroup ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 9
	ECWordWord ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 10
	ECWordStore ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 11
	ECWordService ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 12
	ECWordWork ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 13
	ECWordSystem ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 14
	ECWordTrain ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 15
	ECWordClass ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 16
	ECWordLessons ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 17
	ECWordInformation ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 18
	ECWordLiving ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 19
	ECWordTeacher ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 20
	ECWordTournament ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 21
	ECWordLetter ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 22
	ECWordEvent ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 23
	ECWordDigital ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 24
	ECWordTest ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 25
	ECWordDeptStore ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 26
	ECWordTelevision ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 27
	ECWordPhone ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 28
	ECWordItem ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 29
	ECWordName ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 30
	ECWordNews ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 31
	ECWordPopular ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 32
	ECWordParty ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 33
	ECWordStudy ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 34
	ECWordMachine ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 35
	ECWordMail ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 36
	ECWordMessage ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 37
	ECWordPromise ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 38
	ECWordDream ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 39
	ECWordKindergarten ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 40
	ECWordLife ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 41
	ECWordRadio ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 42
	ECWordRental ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 43
	ECWordWorld ECWord = (ECWord(ECGroupLifestyle) << ECMaskBits) | 44
)

// HOBBIES
const (
	ECWordIdol ECWord = (ECWord(ECGroupHobbies) << ECMaskBits)
	ECWordAnime ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 1
	ECWordSong ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 2
	ECWordMovie ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 3
	ECWordSweets ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 4
	ECWordChat ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 5
	ECWordChildSPlay ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 6
	ECWordToys ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 7
	ECWordMusic ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 8
	ECWordCards ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 9
	ECWordShopping ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 10
	ECWordCamera ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 11
	ECWordViewing ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 12
	ECWordSpectator ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 13
	ECWordGourmet ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 14
	ECWordGame ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 15
	ECWordRPG ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 16
	ECWordCollection ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 17
	ECWordComplete ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 18
	ECWordMagazine ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 19
	ECWordWalk ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 20
	ECWordBike ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 21
	ECWordHobby ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 22
	ECWordSports ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 23
	ECWordSoftware ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 24
	ECWordSongs ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 25
	ECWordDiet ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 26
	ECWordTreasure ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 27
	ECWordTravel ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 28
	ECWordDance ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 29
	ECWordChannel ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 30
	ECWordMaking ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 31
	ECWordFishing ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 32
	ECWordDate ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 33
	ECWordDesign ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 34
	ECWordLocomotive ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 35
	ECWordPlushDoll ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 36
	ECWordPC ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 37
	ECWordFlowers ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 38
	ECWordHero ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 39
	ECWordNap ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 40
	ECWordHeroine ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 41
	ECWordFashion ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 42
	ECWordAdventure ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 43
	ECWordBoard ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 44
	ECWordBall ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 45
	ECWordBook ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 46
	ECWordFestival ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 47
	ECWordComics ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 48
	ECWordHoliday ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 49
	ECWordPlans ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 50
	ECWordTrendy ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 51
	ECWordVacation ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 52
	ECWordLook ECWord = (ECWord(ECGroupHobbies) << ECMaskBits) | 53
)

// TIME
const (
	ECWordFall ECWord = (ECWord(ECGroupTime) << ECMaskBits)
	ECWordMorning ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 1
	ECWordTomorrow ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 2
	ECWordLast ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 3
	ECWordDay ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 4
	ECWordSometime ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 5
	ECWordAlways ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 6
	ECWordCurrent ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 7
	ECWordForever ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 8
	ECWordDays ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 9
	ECWordEnd ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 10
	ECWordTuesday ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 11
	ECWordYesterday ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 12
	ECWordToday ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 13
	ECWordFriday ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 14
	ECWordMonday ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 15
	ECWordLater ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 16
	ECWordEarlier ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 17
	ECWordAnother ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 18
	ECWordTime ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 19
	ECWordFinish ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 20
	ECWordWednesday ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 21
	ECWordSoon ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 22
	ECWordStart ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 23
	ECWordMonth ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 24
	ECWordStop ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 25
	ECWordNow ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 26
	ECWordFinal ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 27
	ECWordNext ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 28
	ECWordAge ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 29
	ECWordSaturday ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 30
	ECWordSummer ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 31
	ECWordSunday ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 32
	ECWordBeginning ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 33
	ECWordSpring ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 34
	ECWordDaytime ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 35
	ECWordWinter ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 36
	ECWordDaily ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 37
	ECWordOlden ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 38
	ECWordAlmost ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 39
	ECWordNearly ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 40
	ECWordThursday ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 41
	ECWordNighttime ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 42
	ECWordNight ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 43
	ECWordWeek ECWord = (ECWord(ECGroupTime) << ECMaskBits) | 44
)

// MISC
const (
	ECWordHighs ECWord = (ECWord(ECGroupMisc) << ECMaskBits)
	ECWordLows ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 1
	ECWordUm ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 2
	ECWordRear ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 3
	ECWordThings ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 4
	ECWordThing ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 5
	ECWordBelow ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 6
	ECWordAbove ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 7
	ECWordBack ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 8
	ECWordHigh ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 9
	ECWordHere ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 10
	ECWordInside ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 11
	ECWordOutside ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 12
	ECWordBeside ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 13
	ECWordThisIsItExcl ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 14
	ECWordThis ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 15
	ECWordEvery ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 16
	ECWordThese ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 17
	ECWordTheseWere ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 18
	ECWordDown ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 19
	ECWordThat ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 20
	ECWordThoseAre ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 21
	ECWordThoseWere ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 22
	ECWordThatSItExcl ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 23
	ECWordAm ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 24
	ECWordThatWas ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 25
	ECWordFront ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 26
	ECWordUp ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 27
	ECWordChoice ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 28
	ECWordFar ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 29
	ECWordAway ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 30
	ECWordNear ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 31
	ECWordWhere ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 32
	ECWordWhen ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 33
	ECWordWhat ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 34
	ECWordDeep ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 35
	ECWordShallow ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 36
	ECWordWhy ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 37
	ECWordConfused ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 38
	ECWordOpposite ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 39
	ECWordLeft ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 40
	ECWordRight ECWord = (ECWord(ECGroupMisc) << ECMaskBits) | 41
)

// ADJECTIVES
const (
	ECWordWandering ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits)
	ECWordRickety ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 1
	ECWordRockSolid ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 2
	ECWordHungry ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 3
	ECWordTight ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 4
	ECWordTicklish ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 5
	ECWordTwirling ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 6
	ECWordSpiraling ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 7
	ECWordThirsty ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 8
	ECWordLolling ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 9
	ECWordSilky ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 10
	ECWordSadly ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 11
	ECWordHopeless ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 12
	ECWordUseless ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 13
	ECWordDrooling ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 14
	ECWordExciting ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 15
	ECWordThick ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 16
	ECWordSmooth ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 17
	ECWordSlimy ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 18
	ECWordThin ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 19
	ECWordBreak ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 20
	ECWordVoracious ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 21
	ECWordScatter ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 22
	ECWordAwesome ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 23
	ECWordWimpy ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 24
	ECWordWobbly ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 25
	ECWordShaky ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 26
	ECWordRipped ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 27
	ECWordShredded ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 28
	ECWordIncreasing ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 29
	ECWordYet ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 30
	ECWordDestroyed ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 31
	ECWordFiery ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 32
	ECWordLoveyDovey ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 33
	ECWordHappily ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 34
	ECWordAnticipation ECWord = (ECWord(ECGroupAdjectives) << ECMaskBits) | 35
)

// EVENTS
const (
	ECWordAppeal ECWord = (ECWord(ECGroupEvents) << ECMaskBits)
	ECWordEvents ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 1
	ECWordStayAtHome ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 2
	ECWordBerry ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 3
	ECWordContest ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 4
	ECWordMC ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 5
	ECWordJudge ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 6
	ECWordSuper ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 7
	ECWordStage ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 8
	ECWordHallOfFame ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 9
	ECWordEvolution ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 10
	ECWordHyper ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 11
	ECWordBattleTower ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 12
	ECWordLeaders ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 13
	ECWordBattleRoom ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 14
	ECWordHidden ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 15
	ECWordSecretBase ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 16
	ECWordBlend ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 17
	ECWordPokeblock ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 18
	ECWordMaster ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 19
	ECWordRank ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 20
	ECWordRibbon ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 21
	ECWordCrush ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 22
	ECWordDirect ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 23
	ECWordTower ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 24
	ECWordUnion ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 25
	ECWordRoom ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 26
	ECWordWireless ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 27
	ECWordFrontier ECWord = (ECWord(ECGroupEvents) << ECMaskBits) | 28
)

// TRENDY_SAYING
const (
	ECWordKthxBye ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits)
	ECWordYesSirExcl ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 1
	ECWordAvantGarde ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 2
	ECWordCouple ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 3
	ECWordMuchObliged ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 4
	ECWordYeehawExcl ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 5
	ECWordMega ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 6
	ECWord1HitKOExcl ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 7
	ECWordDestiny ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 8
	ECWordCancel ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 9
	ECWordNew ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 10
	ECWordFlatten ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 11
	ECWordKidding ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 12
	ECWordLoser ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 13
	ECWordLosing ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 14
	ECWordHappening ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 15
	ECWordHipAnd ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 16
	ECWordShake ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 17
	ECWordShady ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 18
	ECWordUpbeat ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 19
	ECWordModern ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 20
	ECWordSmellYa ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 21
	ECWordBang ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 22
	ECWordKnockout ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 23
	ECWordHassle ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 24
	ECWordWinner ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 25
	ECWordFever ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 26
	ECWordWannabe ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 27
	ECWordBaby ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 28
	ECWordHeart ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 29
	ECWordOld ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 30
	ECWordYoung ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 31
	ECWordUgly ECWord = (ECWord(ECGroupTrendySaying) << ECMaskBits) | 32
)

// SpecialPhrase identifica frases especiales de la esposa del Maestro de Bayas.
type SpecialPhrase uint8

const (
	NotSpecialPhrase SpecialPhrase = 0
	PhraseGreatBattle SpecialPhrase = 1
	PhraseChallengeContest SpecialPhrase = 2
	PhraseOverwhelmingLatias SpecialPhrase = 3
	PhraseCoolLatios SpecialPhrase = 4
	PhraseSuperHustle SpecialPhrase = 5
)

// Funciones helper equivalentes a las macros EC_* de C.
func ECPokemon(species uint16) ECWord {
	return (ECWord(ECGroupPokemon) << ECMaskBits) | ECWord(species)
}

func ECPokemonNational(species uint16) ECWord {
	return (ECWord(ECGroupPokemonNational) << ECMaskBits) | ECWord(species)
}

func ECMove(move uint16) ECWord {
	return (ECWord(ECGroupMove1) << ECMaskBits) | ECWord(move)
}

func ECMove2(move uint16) ECWord {
	return (ECWord(ECGroupMove2) << ECMaskBits) | ECWord(move)
}

func ECGroupOf(word ECWord) ECGroup {
	return ECGroup(word >> ECMaskBits)
}

func ECIndexOf(word ECWord) uint16 {
	return uint16(word & ECMaskIndex)
}

func MakeECWord(group ECGroup, index uint16) ECWord {
	return (ECWord(group&ECMaskGroup) << ECMaskBits) | ECWord(index&ECMaskIndex)
}