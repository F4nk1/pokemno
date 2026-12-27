// PBH Ref: include/constants/contest.h

package constants

const (
	ApplauseMeterSize    = 5
	ContestNumAppeals    = 5
	ContestLastAppeal    = ContestNumAppeals - 1
	MaxContestMoveHearts = 8

	ContestantNone = 0xFF
)

// LinkContestFlag representa los flags para concursos en enlace.
type LinkContestFlag uint8

const (
	LinkContestFlagIsLink       LinkContestFlag = 1 << 0
	LinkContestFlagIsWireless   LinkContestFlag = 1 << 1
	LinkContestFlagHasRSPlayer  LinkContestFlag = 1 << 2
)

// ContestRank identifica el rango de un concurso Pokémon.
type ContestRank uint8

const (
	ContestRankNormal ContestRank = 0
	ContestRankSuper  ContestRank = 1
	ContestRankHyper  ContestRank = 2
	ContestRankMaster ContestRank = 3
	ContestRankLink   ContestRank = 4
)

// ContestType identifica los estados para VAR_CONTEST_TYPE.
type ContestType uint8

const (
	ContestTypeNpcNormal ContestType = ContestType(ContestRankNormal + 1)
	ContestTypeNpcSuper  ContestType = ContestType(ContestRankSuper + 1)
	ContestTypeNpcHyper  ContestType = ContestType(ContestRankHyper + 1)
	ContestTypeNpcMaster ContestType = ContestType(ContestRankMaster + 1)
	ContestTypeLink      ContestType = ContestType(ContestRankLink + 1)
)

// ContestWinnerID identifica las entradas de ganadores de concursos.
// IDs below - 1 are indexes into gSaveBlock1Ptr->contestWinners[].
// ContestWinnerArtist is for the winner of the most recent contest, and is not saved.
type ContestWinnerID uint8

const (
	ContestWinnerArtist       ContestWinnerID = 0
	ContestWinnerHall1        ContestWinnerID = 1
	ContestWinnerHall2        ContestWinnerID = 2
	ContestWinnerHall3        ContestWinnerID = 3
	ContestWinnerHall4        ContestWinnerID = 4
	ContestWinnerHall5        ContestWinnerID = 5
	ContestWinnerHall6        ContestWinnerID = 6
	ContestWinnerHallUnused1  ContestWinnerID = 7  // These two have data for gDefaultContestWinners
	ContestWinnerHallUnused2  ContestWinnerID = 8  // but there are only 6 paintings in the Contest Hall
	ContestWinnerMuseumCool   ContestWinnerID = 9
	ContestWinnerMuseumBeauty ContestWinnerID = 10
	ContestWinnerMuseumCute   ContestWinnerID = 11
	ContestWinnerMuseumSmart  ContestWinnerID = 12
	ContestWinnerMuseumTough  ContestWinnerID = 13
	// NUM_CONTEST_WINNERS in constants/global.h

	NumContestHallWinners     = 6
	MuseumContestWinnersStart = ContestWinnerMuseumCool - 1
)

const (
	ContestSaveForMuseum uint8 = 0xFF // (u8)-1
	ContestSaveForArtist uint8 = 0xFE // (u8)-2

	// The number of possible captions for a Contest painting, per category.
	NumPaintingCaptions = 3
)

// ContestEntryResult indica si un Pokémon puede inscribirse en un concurso.
type ContestEntryResult uint8

const (
	CantEnterContest         ContestEntryResult = 0
	CanEnterContestEqualRank ContestEntryResult = 1
	CanEnterContestHighRank  ContestEntryResult = 2
	CantEnterContestEgg      ContestEntryResult = 3
	CantEnterContestFainted  ContestEntryResult = 4
)

// ContestAIFlag representa las banderas de scripts de IA en concursos.
type ContestAIFlag uint32

const (
	ContestAICheckBadMove    ContestAIFlag = 1 << 0
	ContestAICheckCombo      ContestAIFlag = 1 << 1
	ContestAICheckBoring     ContestAIFlag = 1 << 2
	ContestAICheckExcitement ContestAIFlag = 1 << 3
	ContestAICheckOrder      ContestAIFlag = 1 << 4
	ContestAICheckGoodMove   ContestAIFlag = 1 << 5
	ContestAIErratic         ContestAIFlag = 1 << 6
	ContestAIDummy1          ContestAIFlag = 1 << 7
	ContestAIDummy2          ContestAIFlag = 1 << 8
	ContestAIDummy3          ContestAIFlag = 1 << 9
	ContestAIDummy4          ContestAIFlag = 1 << 10
	ContestAIDummy5          ContestAIFlag = 1 << 11
	ContestAIDummy6          ContestAIFlag = 1 << 12
	ContestAIDummy7          ContestAIFlag = 1 << 13
	ContestAIDummy8          ContestAIFlag = 1 << 14
	ContestAIDummy9          ContestAIFlag = 1 << 15
	ContestAIDummy10         ContestAIFlag = 1 << 16
	ContestAIDummy11         ContestAIFlag = 1 << 17
	ContestAIDummy12         ContestAIFlag = 1 << 18
	ContestAIDummy13         ContestAIFlag = 1 << 19
	ContestAIDummy14         ContestAIFlag = 1 << 20
	ContestAIDummy15         ContestAIFlag = 1 << 21
	ContestAIDummy16         ContestAIFlag = 1 << 22
	ContestAIDummy17         ContestAIFlag = 1 << 23
	ContestAIDummy18         ContestAIFlag = 1 << 24
	ContestAIDummy19         ContestAIFlag = 1 << 25
	ContestAIDummy20         ContestAIFlag = 1 << 26
	ContestAIDummy21         ContestAIFlag = 1 << 27
	ContestAIDummy22         ContestAIFlag = 1 << 28
	ContestAIDummy23         ContestAIFlag = 1 << 29
	ContestAIDummy24         ContestAIFlag = 1 << 30
	ContestAIDummy25         ContestAIFlag = 1 << 31

	// The below scripts are used by every AI contest opponent.
	// It includes every non-dummy script.
	ContestAICommon = ContestAICheckBadMove | ContestAICheckCombo | ContestAICheckBoring |
		ContestAICheckExcitement | ContestAICheckOrder | ContestAICheckGoodMove | ContestAIErratic |
		ContestAIDummy1 | ContestAIDummy2 | ContestAIDummy3 | ContestAIDummy4 | ContestAIDummy5
)

// ContestEffectID identifica los efectos de movimientos en concursos.
type ContestEffectID uint8

const (
	ContestEffectHighlyAppealing                  ContestEffectID = 0
	ContestEffectUserMoreEasilyStartled           ContestEffectID = 1
	ContestEffectGreatAppealButNoMoreMoves        ContestEffectID = 2
	ContestEffectRepetitionNotBoring              ContestEffectID = 3
	ContestEffectAvoidStartleOnce                 ContestEffectID = 4
	ContestEffectAvoidStartle                     ContestEffectID = 5
	ContestEffectAvoidStartleSlightly             ContestEffectID = 6  // Unused
	ContestEffectUserLessEasilyStartled           ContestEffectID = 7  // Unused
	ContestEffectStartleFrontMon                  ContestEffectID = 8  // Unused
	ContestEffectSlightlyStartlePrevMons          ContestEffectID = 9  // Unused
	ContestEffectStartlePrevMon                   ContestEffectID = 10
	ContestEffectStartlePrevMons                  ContestEffectID = 11
	ContestEffectBadlyStartleFrontMon             ContestEffectID = 12
	ContestEffectBadlyStartlePrevMons             ContestEffectID = 13
	ContestEffectStartlePrevMon2                  ContestEffectID = 14 // Unused
	ContestEffectStartlePrevMons2                 ContestEffectID = 15 // Unused
	ContestEffectShiftJudgeAttention              ContestEffectID = 16
	ContestEffectStartleMonWithJudgesAttention    ContestEffectID = 17
	ContestEffectJamsOthersButMissOneTurn         ContestEffectID = 18
	ContestEffectStartleMonsSameTypeAppeal        ContestEffectID = 19
	ContestEffectStartleMonsCoolAppeal            ContestEffectID = 20 // Unused
	ContestEffectStartleMonsBeautyAppeal          ContestEffectID = 21 // Unused
	ContestEffectStartleMonsCuteAppeal            ContestEffectID = 22 // Unused
	ContestEffectStartleMonsSmartAppeal           ContestEffectID = 23 // Unused
	ContestEffectStartleMonsToughAppeal           ContestEffectID = 24 // Unused
	ContestEffectMakeFollowingMonNervous          ContestEffectID = 25 // Unused
	ContestEffectMakeFollowingMonsNervous         ContestEffectID = 26
	ContestEffectWorsenConditionOfPrevMons        ContestEffectID = 27
	ContestEffectBadlyStartlesMonsInGoodCondition ContestEffectID = 28 // Unused
	ContestEffectBetterIfFirst                    ContestEffectID = 29
	ContestEffectBetterIfLast                     ContestEffectID = 30
	ContestEffectAppealAsGoodAsPrevOnes           ContestEffectID = 31
	ContestEffectAppealAsGoodAsPrevOne            ContestEffectID = 32
	ContestEffectBetterWhenLater                  ContestEffectID = 33
	ContestEffectQualityDependsOnTiming           ContestEffectID = 34
	ContestEffectBetterIfSameType                 ContestEffectID = 35
	ContestEffectBetterIfDiffType                 ContestEffectID = 36 // Unused
	ContestEffectAffectedByPrevAppeal             ContestEffectID = 37
	ContestEffectImproveConditionPreventNervous   ContestEffectID = 38
	ContestEffectBetterWithGoodCondition          ContestEffectID = 39
	ContestEffectNextAppealEarlier                ContestEffectID = 40
	ContestEffectNextAppealLater                  ContestEffectID = 41
	ContestEffectMakeScramblingTurnOrderEasier    ContestEffectID = 42 // Unused
	ContestEffectScrambleNextTurnOrder            ContestEffectID = 43
	ContestEffectExciteAudienceInAnyContest       ContestEffectID = 44
	ContestEffectBadlyStartleMonsWithGoodAppeals  ContestEffectID = 45
	ContestEffectBetterWhenAudienceExcited        ContestEffectID = 46
	ContestEffectDontExciteAudience               ContestEffectID = 47
	// ContestEffectQuicklyGrowBored              ContestEffectID = 48 // New in Gen 6
	// ContestEffectExcitesAudienceMoreIfFirst    ContestEffectID = 49 // New in Gen 6
	// ContestEffectExcitesAudienceMoreIfLast     ContestEffectID = 50 // New in Gen 6
)

// ContestEffectType agrupa los efectos anteriores en categorías.
// Only a few of these get checked by the AI, the rest go unused.
// Nota: se preserva el hueco original entre 6 y 8.
type ContestEffectType uint8

const (
	ContestEffectTypeAppeal        ContestEffectType = 0
	ContestEffectTypeAvoidStartle  ContestEffectType = 1
	ContestEffectTypeStartleMon    ContestEffectType = 2
	ContestEffectTypeStartleMons   ContestEffectType = 3
	ContestEffectTypeWorsen        ContestEffectType = 4
	ContestEffectTypeSpecialAppeal ContestEffectType = 5
	ContestEffectTypeTurnOrder     ContestEffectType = 6
	ContestEffectTypeUnknown       ContestEffectType = 8
)

// ContestComboStarter identifica los movimientos iniciadores de combos en concursos.
type ContestComboStarter uint8

const (
	ComboStarterPound ContestComboStarter = iota
	ComboStarterFirePunch
	ComboStarterIcePunch
	ComboStarterThunderPunch
	ComboStarterScratch
	ComboStarterViceGrip
	ComboStarterSwordsDance
	ComboStarterSandAttack
	ComboStarterHornAttack
	ComboStarterLeer
	ComboStarterSing
	ComboStarterSurf
	ComboStarterPeck
	ComboStarterLeechSeed
	ComboStarterGrowth
	ComboStarterStringShot
	ComboStarterDragonRage
	ComboStarterRockThrow
	ComboStarterEarthquake
	ComboStarterToxic
	ComboStarterConfusion
	ComboStarterPsychic
	ComboStarterHypnosis
	ComboStarterRage
	ComboStarterDoubleTeam
	ComboStarterHarden
	ComboStarterDefenseCurl
	ComboStarterFocusEnergy
	ComboStarterSmog
	ComboStarterSludge
	ComboStarterBoneClub
	ComboStarterKinesis
	ComboStarterSoftBoiled
	ComboStarterBonemerang
	ComboStarterRest
	ComboStarterMindReader
	ComboStarterCurse
	ComboStarterPowderSnow
	ComboStarterScaryFace
	ComboStarterBellyDrum
	ComboStarterSludgeBomb
	ComboStarterMudSlap
	ComboStarterBoneRush
	ComboStarterLockOn
	ComboStarterSandstorm
	ComboStarterEndure
	ComboStarterCharm
	ComboStarterMeanLook
	ComboStarterHealBell
	ComboStarterDragonBreath
	ComboStarterSweetScent
	ComboStarterRainDance
	ComboStarterSunnyDay
	ComboStarterFakeOut
	ComboStarterStockpile
	ComboStarterHail
	ComboStarterCharge
	ComboStarterTaunt
	ComboStarterRevenge
	ComboStarterYawn
	ComboStarterDive
	ComboStarterMudSport
	ComboStarterMetalSound
	ComboStarterWaterSport
	ComboStarterCalmMind
	ComboStarterDragonDance
	ComboStarterPayback
	ComboStarterLuckyChant
	ComboStarterWorrySeed
	ComboStarterDragonRush
	ComboStarterBraveBird
	ComboStarterThunderFang
	ComboStarterIceFang
	ComboStarterFireFang
	ComboStarterAttackOrder
	ComboStarterDefendOrder
	ComboStarterHealOrder
	ComboStarterScald
	ComboStarterDragonTail
	ComboStarterHyperspaceHole
	ComboStarterThousandArrows
	ComboStarterThousandWaves
	ComboStarterHyperspaceFury
	ComboStarterShadowBone
	ComboStarterElectricTerrain
	ComboStarterMistyTerrain
	ComboStarterGrassyTerrain
	ComboStarterPsychicTerrain
	ComboStarterForcePalm
	ComboStarterThunderWave
	ComboStarterAgility
	ComboStarterStealthRock
	ComboStarterInferno
	ComboStarterWillOWisp
	ComboStarterLovelyKiss
	ComboStarterSpore
	ComboStarterCelebrate
	ComboStarterCovet
	ComboStarterHappyHour
	ComboStarterWish
	ComboStarterAmnesia
	ComboStarterHoneClaws
	ComboStarterEntrainment
	ComboStarterPlayNice
	ComboStarterBlock
	ComboStarterEncore
	ComboStarterDarkVoid
	ComboStarterGrassWhistle
	ComboStarterSleepPowder
	ComboStarterPoisonGas
	ComboStarterPoisonPowder
	ComboStarterNastyPlot
	ComboStarterParabolicCharge
	ComboStarterShiftGear
	ComboStarterSpikes
	ComboStarterToxicSpikes
	ComboStarterGlare
	ComboStarterRockPolish
	ComboStarterRototiller
	ComboStarterTorment
)