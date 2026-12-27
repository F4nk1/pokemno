// PBH Ref: include/constants/tv.h
package constants

// PokeNewsType identifica los eventos de Pokénoticias emitidos por TV.
type PokeNewsType uint8

const (
	PokeNewsNone PokeNewsType = iota
	PokeNewsSlateport
	PokeNewsGameCorner
	PokeNewsLilycove
	PokeNewsBlendmaster
)

// NumPokeNewsTypes es el número de tipos de Pokénoticias (excluye PokeNewsNone).
const NumPokeNewsTypes uint8 = 4

// PokeNewsState representa el estado de un evento de Pokénoticias.
type PokeNewsState uint8

const (
	PokeNewsStateInactive PokeNewsState = iota
	PokeNewsStateUpcoming
	PokeNewsStateActive
)

// PokeNewsCountdown es el número de días de cuenta atrás hasta que ocurre el evento.
// Nothing is aired on TV the first day.
const PokeNewsCountdown uint8 = 4

// TVShowID identifica los programas de televisión, agrupados en 3 bloques de 20 espacios:
//   - TVGROUP_NORMAL: programas que pueden aparecer sin Record Mixing
//   - TVGROUP_RECORD_MIX: programas que solo aparecen mediante Record Mixing
//   - TVGROUP_OUTBREAK: contiene únicamente TVShowMassOutbreak
type TVShowID uint8

const (
	TVShowOffAir TVShowID = 0

	// TVGROUP_NORMAL
	TVGroupNormalStart                   TVShowID = 1
	TVShowFanClubLetter                  TVShowID = 1
	TVShowRecentHappenings               TVShowID = 2
	TVShowPkmnFanClubOpinions            TVShowID = 3
	TVShowDummy                          TVShowID = 4
	TVShowNameRaterShow                  TVShowID = 5
	TVShowBravoTrainerPokemonProfile     TVShowID = 6
	TVShowBravoTrainerBattleTowerProfile TVShowID = 7
	TVShowContestLiveUpdates             TVShowID = 8
	TVShow3CheersForPokeblocks           TVShowID = 9
	TVShowBattleUpdate                   TVShowID = 10
	TVShowFanClubSpecial                 TVShowID = 11
	TVShowLilycoveContestLady            TVShowID = 12
	TVGroupNormalEnd                     TVShowID = 20

	// TVGROUP_RECORD_MIX
	TVGroupRecordMixStart       TVShowID = 21
	TVShowPokemonTodayCaught    TVShowID = 21
	TVShowSmartShopper          TVShowID = 22
	TVShowPokemonTodayFailed    TVShowID = 23
	TVShowFishingAdvice         TVShowID = 24
	TVShowWorldOfMasters        TVShowID = 25
	TVShowTodaysRivalTrainer    TVShowID = 26
	TVShowTrendWatcher          TVShowID = 27
	TVShowTreasureInvestigators TVShowID = 28
	TVShowFindThatGamer         TVShowID = 29
	TVShowBreakingNews          TVShowID = 30
	TVShowSecretBaseVisit       TVShowID = 31
	TVShowLottoWinner           TVShowID = 32
	TVShowBattleSeminar         TVShowID = 33
	TVShowTrainerFanClub        TVShowID = 34
	TVShowCuties                TVShowID = 35
	TVShowFrontier              TVShowID = 36
	TVShowNumberOne             TVShowID = 37
	TVShowSecretBaseSecrets     TVShowID = 38
	TVShowSafariFanClub         TVShowID = 39
	TVGroupRecordMixEnd         TVShowID = 40

	// TVGROUP_OUTBREAK
	TVGroupOutbreakStart TVShowID = 41
	TVShowMassOutbreak   TVShowID = 41
	TVGroupOutbreakEnd   TVShowID = 60
)

// The first 5 elements of gSaveBlock1Ptr->tvShows are reserved
// for TV shows from TVGROUP_NORMAL. The remainder are for TV
// shows from TVGROUP_RECORD_MIX.
const (
	NumNormalTVShowSlots uint8 = 5
	TVShowsCount         uint8 = NumNormalTVShowSlots + 20
)

// PlayersHouseTVState representa el estado especial de la TV de la casa del jugador.
type PlayersHouseTVState uint8

const (
	PlayersHouseTVNone PlayersHouseTVState = iota
	PlayersHouseTVLati
	PlayersHouseTVMovie
)

// NumCutiesRibbons es el número de cintas necesarias para emitir Spot the Cuties.
const NumCutiesRibbons uint8 = 4

// SBSecretsState representa los estados del programa Secret Base Secrets.
type SBSecretsState uint8

const (
	SBSecretsStateIntro SBSecretsState = iota
	SBSecretsStateDoNext1
	SBSecretsStateDoNext2
	SBSecretsStateTookXSteps
	SBSecretsStateBaseInterestLow
	SBSecretsStateBaseInterestMed
	SBSecretsStateBaseInterestHigh
	SBSecretsStateOutro
	SBSecretsStateNothingUsed1
	SBSecretsStateNothingUsed2
	SBSecretsStateUsedChair
	SBSecretsStateUsedBalloon
	SBSecretsStateUsedTent
	SBSecretsStateUsedPlant
	SBSecretsStateUsedGoldShield
	SBSecretsStateUsedSilverShield
	SBSecretsStateUsedGlassOrnament
	SBSecretsStateUsedTV
	SBSecretsStateUsedMudBall
	SBSecretsStateUsedBag
	SBSecretsStateUsedCushion
	SBSecretsStateHitCushion
	SBSecretsStateHuggedCushion
	SBSecretsStateBattledWon
	SBSecretsStateBattledLost
	SBSecretsStateDeclinedBattle
	SBSecretsStateUsedPoster
	SBSecretsStateUsedNoteMat
	SBSecretsStateBattledDraw
	SBSecretsStateUsedSpinMat
	SBSecretsStateUsedSandOrnament
	SBSecretsStateUsedDesk
	SBSecretsStateUsedBrick
	SBSecretsStateUsedSolidBoard
	SBSecretsStateUsedFence
	SBSecretsStateUsedGlitterMat
	SBSecretsStateUsedTire
	SBSecretsStateUsedStand
	SBSecretsStateUsedBreakableDoor
	SBSecretsStateUsedDoll
	SBSecretsStateUsedSlide
	SBSecretsStateDeclinedSlide
	SBSecretsStateUsedJumpMat
	SBSecretsNumStates
)

// SecretBaseTVFlag son bitflags (en 2 variables de 16 bits) de interacciones en Bases Secretas ajenas.
type SecretBaseTVFlag uint16

const (
	// VAR_SECRET_BASE_LOW_TV_FLAGS
	SecretBaseUsedChair SecretBaseTVFlag = 1 << iota
	SecretBaseUsedBalloon
	SecretBaseUsedTent
	SecretBaseUsedPlant
	SecretBaseUsedGoldShield
	SecretBaseUsedSilverShield
	SecretBaseUsedGlassOrnament
	SecretBaseUsedTV
	SecretBaseUsedMudBall
	SecretBaseUsedBag
	SecretBaseUsedCushion
	SecretBaseBattledWon
	SecretBaseBattledLost
	SecretBaseDeclinedBattle
	SecretBaseUsedPoster
	SecretBaseUsedNoteMat
)

const (
	// VAR_SECRET_BASE_HIGH_TV_FLAGS
	SecretBaseBattledDraw SecretBaseTVFlag = 1 << iota
	SecretBaseUsedSpinMat
	SecretBaseUsedSandOrnament
	SecretBaseUsedDesk
	SecretBaseUsedBrick
	SecretBaseUsedSolidBoard
	SecretBaseUsedFence
	SecretBaseUsedGlitterMat
	SecretBaseUsedTire
	SecretBaseUsedStand
	SecretBaseUsedBreakableDoor
	SecretBaseUsedDoll
	SecretBaseUsedSlide
	SecretBaseDeclinedSlide
	SecretBaseUsedJumpMat
	SecretBaseUnusedFlag
)

// NumSecretBaseFlags es el número total de flags de Base Secreta (bitfield de 2 u16).
const NumSecretBaseFlags uint8 = 32

// ContestLiveState representa los estados de Pokémon Contest Live Updates.
type ContestLiveState uint8

const (
	ContestLiveStateIntro ContestLiveState = iota
	ContestLiveStateWonBothRounds
	ContestLiveStateBetterRound2
	ContestLiveStateEqualRounds
	ContestLiveStateBetterRound1
	ContestLiveStateGotNervous
	ContestLiveStateStartledOther
	ContestLiveStateUsedCombo
	ContestLiveStateExcitingAppeal
	ContestLiveStateCool
	ContestLiveStateBeautiful
	ContestLiveStateCute
	ContestLiveStateSmart
	ContestLiveStateTough
	ContestLiveStateVeryExcitingAppeal
	ContestLiveStateVeryCool
	ContestLiveStateVeryBeautiful
	ContestLiveStateVeryCute
	ContestLiveStateVerySmart
	ContestLiveStateVeryTough
	ContestLiveStateTookBreak
	ContestLiveStateGotStartled
	ContestLiveStateUsedMove
	ContestLiveStateTalkAboutLoser
	ContestLiveStateNoAppeals
	ContestLiveStateLastBoth
	ContestLiveStateNotExcitingEnough
	ContestLiveStateLostAfterRound1Win
	ContestLiveStateNoExcitingAppeals
	ContestLiveStateLostSmallMargin
	ContestLiveStateRepeatedAppeals
	ContestLiveStateLost
	ContestLiveStateOutro
)

// ContestLiveWinnerFlag son bitflags para comentar sobre el ganador del concurso.
type ContestLiveWinnerFlag uint8

const (
	ContestLiveFlagExcitingAppeal ContestLiveWinnerFlag = 1 << iota
	ContestLiveFlagGotNervous
	ContestLiveFlagMaxedExcitement
	ContestLiveFlagUsedCombo
	ContestLiveFlagStartledOther
	ContestLiveFlagSkippedTurn
	ContestLiveFlagGotStartled
	ContestLiveFlagMadeAppeal
)

// ContestLiveLoserFlag son bitflags para comentar sobre el perdedor del concurso.
type ContestLiveLoserFlag uint8

const (
	ContestLiveFlagLost ContestLiveLoserFlag = 1 << iota
	ContestLiveFlagRepeatedMove
	ContestLiveFlagLostSmallMargin
	ContestLiveFlagNoExcitement
	ContestLiveFlagBlewLead
	ContestLiveFlagMissedExcitement
	ContestLiveFlagLastBothRounds
	ContestLiveFlagNoAppeals
)

// SpotCutiesState representa los estados de Spot the Cuties.
type SpotCutiesState uint8

const (
	SpotCutiesStateIntro SpotCutiesState = iota
	SpotCutiesStateRibbonsLow
	SpotCutiesStateRibbonsMid
	SpotCutiesStateRibbonsHigh
	SpotCutiesStateRibbonIntro
	SpotCutiesStateRibbonChampion
	SpotCutiesStateRibbonCool
	SpotCutiesStateRibbonBeauty
	SpotCutiesStateRibbonCute
	SpotCutiesStateRibbonSmart
	SpotCutiesStateRibbonTough
	SpotCutiesStateRibbonWinning
	SpotCutiesStateRibbonVictory
	SpotCutiesStateRibbonArtist
	SpotCutiesStateRibbonEffort
	SpotCutiesStateOutro
)

// TrendWatcherState representa los estados de Trend Watcher.
type TrendWatcherState uint8

const (
	TrendWatcherStateIntro TrendWatcherState = iota
	TrendWatcherStateTaughtMale
	TrendWatcherStateTaughtFemale
	TrendWatcherStatePhraseHopeless
	TrendWatcherStateBiggerMale
	TrendWatcherStateBiggerFemale
	TrendWatcherStateOutro
)

// ContestLadyLiveState representa los estados del programa de la Contest Lady.
type ContestLadyLiveState uint8

const (
	ContestLadyLiveStateIntro ContestLadyLiveState = iota
	ContestLadyLiveStateWon
	ContestLadyLiveStateLost
	ContestLadyLiveStateLostBadly
)

// SmartShopperState representa los estados de Smart Shopper.
type SmartShopperState uint8

const (
	SmartShopperStateIntro SmartShopperState = iota
	SmartShopperStateClerkNormal
	SmartShopperStateRandComment1
	SmartShopperStateRandComment2
	SmartShopperStateRandComment3
	SmartShopperStateRandComment4
	SmartShopperStateSecondItem
	SmartShopperStateThirdItem
	SmartShopperStateDuringSale
	SmartShopperStateOutroNormal
	SmartShopperStateIsVIP
	SmartShopperStateClerkMax
	SmartShopperStateOutroMax
)

const SmartShopperNumItems uint8 = 3

// BravoTowerState representa los estados de la entrevista de Bravo Trainer en Battle Tower.
type BravoTowerState uint8

const (
	BravoTowerStateIntro BravoTowerState = iota
	BravoTowerStateNewRecord
	BravoTowerStateLost
	BravoTowerStateWon
	BravoTowerStateLostFinal
	BravoTowerStateSatisfied
	BravoTowerStateUnsatisfied
	BravoTowerStateUnused1
	BravoTowerStateUnused2
	BravoTowerStateUnused3
	BravoTowerStateUnused4
	BravoTowerStateResponse
	BravoTowerStateResponseSatisfied
	BravoTowerStateResponseUnsatisfied
	BravoTowerStateOutro
)