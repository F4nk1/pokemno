// PBH Ref: include/constants/trainers.h

package constants

// TrainerID identifica a un entrenador (0-299 son entrenadores de Battle Frontier,
// los entrenadores de historia están en opponents.go y los IDs especiales abajo).
type TrainerID uint16

const (
	TrainerRecordMixingFriend = TrainerID(FrontierTrainersCount)
	TrainerRecordMixingApprentice TrainerID = 400
	TrainerEReader TrainerID = 500
	TrainerFrontierBrain TrainerID = 1022
	TrainerPlayer TrainerID = 1023
	TrainerSecretBase TrainerID = 1024
	TrainerLinkOpponent TrainerID = 2048
	TrainerUnionRoom TrainerID = 3072
)

// TrainerPicID identifica el sprite frontal o trasero de un entrenador.
type TrainerPicID uint8

const (
	TrainerPicFrontHiker TrainerPicID = iota
	TrainerPicFrontAquaGruntM
	TrainerPicFrontPokemonBreederF
	TrainerPicFrontCooltrainerM
	TrainerPicFrontBirdKeeper
	TrainerPicFrontCollector
	TrainerPicFrontAquaGruntF
	TrainerPicFrontSwimmerM
	TrainerPicFrontMagmaGruntM
	TrainerPicFrontExpertM
	TrainerPicFrontAquaAdminM
	TrainerPicFrontBlackBelt
	TrainerPicFrontAquaAdminF
	TrainerPicFrontAquaLeaderArchie
	TrainerPicFrontHexManiac
	TrainerPicFrontAromaLady
	TrainerPicFrontRuinManiac
	TrainerPicFrontInterviewer
	TrainerPicFrontTuberF
	TrainerPicFrontTuberM
	TrainerPicFrontCooltrainerF
	TrainerPicFrontLady
	TrainerPicFrontBeauty
	TrainerPicFrontRichBoy
	TrainerPicFrontExpertF
	TrainerPicFrontPokemaniac
	TrainerPicFrontMagmaGruntF
	TrainerPicFrontGuitarist
	TrainerPicFrontKindler
	TrainerPicFrontCamper
	TrainerPicFrontPicnicker
	TrainerPicFrontBugManiac
	TrainerPicFrontPokemonBreederM
	TrainerPicFrontPsychicM
	TrainerPicFrontPsychicF
	TrainerPicFrontGentleman
	TrainerPicFrontEliteFourSidney
	TrainerPicFrontEliteFourPhoebe
	TrainerPicFrontEliteFourGlacia
	TrainerPicFrontEliteFourDrake
	TrainerPicFrontLeaderRoxanne
	TrainerPicFrontLeaderBrawly
	TrainerPicFrontLeaderWattson
	TrainerPicFrontLeaderFlannery
	TrainerPicFrontLeaderNorman
	TrainerPicFrontLeaderWinona
	TrainerPicFrontLeaderTateAndLiza
	TrainerPicFrontLeaderJuan
	TrainerPicFrontSchoolKidM
	TrainerPicFrontSchoolKidF
	TrainerPicFrontSrAndJr
	TrainerPicFrontPokefanM
	TrainerPicFrontPokefanF
	TrainerPicFrontYoungster
	TrainerPicFrontChampionWallace
	TrainerPicFrontFisherman
	TrainerPicFrontCyclingTriathleteM
	TrainerPicFrontCyclingTriathleteF
	TrainerPicFrontRunningTriathleteM
	TrainerPicFrontRunningTriathleteF
	TrainerPicFrontSwimmingTriathleteM
	TrainerPicFrontSwimmingTriathleteF
	TrainerPicFrontDragonTamer
	TrainerPicFrontNinjaBoy
	TrainerPicFrontBattleGirl
	TrainerPicFrontParasolLady
	TrainerPicFrontSwimmerF
	TrainerPicFrontTwins
	TrainerPicFrontSailor
	TrainerPicFrontMagmaAdmin
	TrainerPicFrontWally
	TrainerPicFrontBrendan
	TrainerPicFrontMay
	TrainerPicFrontBugCatcher
	TrainerPicFrontPokemonRangerM
	TrainerPicFrontPokemonRangerF
	TrainerPicFrontMagmaLeaderMaxie
	TrainerPicFrontLass
	TrainerPicFrontYoungCouple
	TrainerPicFrontOldCouple
	TrainerPicFrontSisAndBro
	TrainerPicFrontSteven
	TrainerPicFrontSalonMaidenAnabel
	TrainerPicFrontDomeAceTucker
	TrainerPicFrontPalaceMavenSpenser
	TrainerPicFrontArenaTycoonGreta
	TrainerPicFrontFactoryHeadNoland
	TrainerPicFrontPikeQueenLucy
	TrainerPicFrontPyramidKingBrandon
	TrainerPicFrontRed
	TrainerPicFrontLeaf
	TrainerPicFrontRSBrendan
	TrainerPicFrontRSMay
	TrainerPicFrontPokemonRangerMFRLG
	TrainerPicFrontAromaLadyFRLG
	TrainerPicFrontYoungsterFRLG
	TrainerPicFrontBugCatcherFRLG
	TrainerPicFrontLassFRLG
	TrainerPicFrontSailorFRLG
	TrainerPicFrontCamperFRLG
	TrainerPicFrontPicnickerFRLG
	TrainerPicFrontPokemaniacFRLG
	TrainerPicFrontHikerFRLG
	TrainerPicFrontFishermanFRLG
	TrainerPicFrontSwimmerMFRLG
	TrainerPicFrontBeautyFRLG
	TrainerPicFrontSwimmerFFRLG
	TrainerPicFrontPsychicMFRLG
	TrainerPicFrontBirdKeeperFRLG
	TrainerPicFrontBlackBeltFRLG
	TrainerPicFrontCooltrainerMFRLG
	TrainerPicFrontCooltrainerFFRLG
	TrainerPicFrontGentlemanFRLG
	TrainerPicFrontTwinsFRLG
	TrainerPicFrontYoungCoupleFRLG
	TrainerPicFrontSisAndBroFRLG
	TrainerPicFrontPsychicFFRLG
	TrainerPicFrontTuberFFRLG
	TrainerPicFrontPokemonRangerFFRLG
	TrainerPicFrontRuinManiacFRLG
	TrainerPicFrontLadyFRLG
	TrainerPicFrontSuperNerdFRLG
	TrainerPicFrontBikerFRLG
	TrainerPicFrontBurglarFRLG
	TrainerPicFrontEngineerFRLG
	TrainerPicFrontCueBallFRLG
	TrainerPicFrontGamerFRLG
	TrainerPicFrontRockerFRLG
	TrainerPicFrontJugglerFRLG
	TrainerPicFrontTamerFRLG
	TrainerPicFrontRivalEarlyFRLG
	TrainerPicFrontScientistFRLG
	TrainerPicFrontLeaderGiovanniFRLG
	TrainerPicFrontRocketGruntMFRLG
	TrainerPicFrontEliteFourLoreleiFRLG
	TrainerPicFrontEliteFourBrunoFRLG
	TrainerPicFrontEliteFourAgathaFRLG
	TrainerPicFrontEliteFourLanceFRLG
	TrainerPicFrontLeaderBrockFRLG
	TrainerPicFrontLeaderMistyFRLG
	TrainerPicFrontLeaderLtSurgeFRLG
	TrainerPicFrontLeaderErikaFRLG
	TrainerPicFrontLeaderKogaFRLG
	TrainerPicFrontLeaderBlaineFRLG
	TrainerPicFrontLeaderSabrinaFRLG
	TrainerPicFrontRivalLateFRLG
	TrainerPicFrontChampionRivalFRLG
	TrainerPicFrontChannelerFRLG
	TrainerPicFrontCoolCoupleFRLG
	TrainerPicFrontCrushKinFRLG
	TrainerPicFrontProfessorOakFRLG
	TrainerPicFrontRocketGruntFFRLG
	TrainerPicFrontCrushGirlFRLG
	TrainerPicFrontPokemonBreederFRLG
	TrainerPicFrontPainterFRLG
	TrainerPicFrontCount
)

// Sprites traseros de entrenadores. Los del jugador alternan según el género (Male/Female).
const (
	TrainerPicBackBrendan TrainerPicID = TrainerPicFrontCount + iota // The player back pics are assumed to alternate according to the gender values (MALE/FEMALE)
	TrainerPicBackMay
	TrainerPicBackRed
	TrainerPicBackLeaf
	TrainerPicBackRubySapphireBrendan
	TrainerPicBackRubySapphireMay
	TrainerPicBackWally
	TrainerPicBackSteven
	TrainerPicBackPokedude
	TrainerPicBackOldMan
	TrainerPicCount
)

const TrainerPicBackCount = TrainerPicCount - TrainerPicFrontCount

// TrainerBackPicPlayerMale devuelve el sprite trasero del jugador masculino según la región.
func TrainerBackPicPlayerMale(isFRLG bool) TrainerPicID {
	if isFRLG {
		return TrainerPicBackRed
	}
	return TrainerPicBackBrendan
}

// TrainerBackPicPlayerFemale devuelve el sprite trasero de la jugadora femenina según la región.
func TrainerBackPicPlayerFemale(isFRLG bool) TrainerPicID {
	if isFRLG {
		return TrainerPicBackLeaf
	}
	return TrainerPicBackMay
}

// FacilityClass identifica la clase de entrenador en instalaciones de combate.
type FacilityClass uint8

const (
	FacilityClassHiker FacilityClass = iota
	FacilityClassAquaGruntM
	FacilityClassPkmnBreederF
	FacilityClassCooltrainerM
	FacilityClassBirdKeeper
	FacilityClassCollector
	FacilityClassAquaGruntF
	FacilityClassSwimmerM
	FacilityClassMagmaGruntM
	FacilityClassExpertM
	FacilityClassBlackBelt
	FacilityClassAquaLeaderArchie
	FacilityClassHexManiac
	FacilityClassAromaLady
	FacilityClassRuinManiac
	FacilityClassInterviewer
	FacilityClassTuberF
	FacilityClassTuberM
	FacilityClassCooltrainerF
	FacilityClassLady
	FacilityClassBeauty
	FacilityClassRichBoy
	FacilityClassExpertF
	FacilityClassPokemaniac
	FacilityClassMagmaGruntF
	FacilityClassGuitarist
	FacilityClassKindler
	FacilityClassCamper
	FacilityClassPicnicker
	FacilityClassBugManiac
	FacilityClassPsychicM
	FacilityClassPsychicF
	FacilityClassGentleman
	FacilityClassEliteFourSidney
	FacilityClassEliteFourPhoebe
	FacilityClassLeaderRoxanne
	FacilityClassLeaderBrawly
	FacilityClassLeaderTateAndLiza
	FacilityClassSchoolKidM
	FacilityClassSchoolKidF
	FacilityClassSrAndJr
	FacilityClassPokefanM
	FacilityClassPokefanF
	FacilityClassYoungster
	FacilityClassChampionWallace
	FacilityClassFisherman
	FacilityClassCyclingTriathleteM
	FacilityClassCyclingTriathleteF
	FacilityClassRunningTriathleteM
	FacilityClassRunningTriathleteF
	FacilityClassSwimmingTriathleteM
	FacilityClassSwimmingTriathleteF
	FacilityClassDragonTamer
	FacilityClassNinjaBoy
	FacilityClassBattleGirl
	FacilityClassParasolLady
	FacilityClassSwimmerF
	FacilityClassTwins
	FacilityClassSailor
	FacilityClassWally
	FacilityClassBrendan
	FacilityClassBrendan2
	FacilityClassBrendan3
	FacilityClassMay
	FacilityClassMay2
	FacilityClassMay3
	FacilityClassPkmnBreederM
	FacilityClassBugCatcher
	FacilityClassPkmnRangerM
	FacilityClassPkmnRangerF
	FacilityClassMagmaLeaderMaxie
	FacilityClassLass
	FacilityClassYoungCouple
	FacilityClassOldCouple
	FacilityClassSisAndBro
	FacilityClassSteven
	FacilityClassSalonMaidenAnabel
	FacilityClassDomeAceTucker
	FacilityClassRed
	FacilityClassLeaf
	FacilityClassRSBrendan
	FacilityClassRSMay
	FacilityClassYoungsterFRLG
	FacilityClassBurglarFRLG
	FacilityClassPsychicFFRLG
	FacilityClassCoolCoupleFRLG
	FacilityClassYoungCoupleFRLG
	FacilityClassCrushKinFRLG
	FacilityClassBikerFRLG
	FacilityClassCueBallFRLG
	FacilityClassHikerFRLG
	FacilityClassCrushGirlFRLG
	FacilityClassBlackBeltFRLG
	FacilityClassCamperFRLG
	FacilityClassPkmnBreederFRLG
	FacilityClassBugCatcherFRLG
	FacilityClassTwinsFRLG
	FacilityClassPkmnRangerFFRLG
	FacilityClassPkmnRangerMFRLG
	FacilityClassCooltrainerMFRLG
	FacilityClassPicnickerFRLG
	FacilityClassAromaLadyFRLG
	FacilityClassCooltrainerFFRLG
	FacilityClassSwimmerMFRLG
	FacilityClassSailorFRLG
	FacilityClassSisAndBroFRLG
	FacilityClassTuberFRLG
	FacilityClassLadyFRLG
	FacilityClassSwimmerFFRLG
	FacilityClassFishermanFRLG
	FacilityClassGentlemanFRLG
	FacilityClassJugglerFRLG
	FacilityClassSuperNerdFRLG
	FacilityClassPsychicMFRLG
	FacilityClassRockerFRLG
	FacilityClassEngineerFRLG
	FacilityClassScientistFRLG
	FacilityClassBeautyFRLG
	FacilityClassLassFRLG
	FacilityClassesCount
)

// Alias de FacilityClass mapeados a FacilityClassHiker en PBH.
const (
	FacilityClassSuperNerd = FacilityClassHiker
	FacilityClassBiker = FacilityClassHiker
	FacilityClassBurglar = FacilityClassHiker
	FacilityClassEngineer = FacilityClassHiker
	FacilityClassCueBall = FacilityClassHiker
	FacilityClassRocker = FacilityClassHiker
	FacilityClassJuggler = FacilityClassHiker
	FacilityClassScientist = FacilityClassHiker
	FacilityClassCrushGirl = FacilityClassHiker
	FacilityClassTuber = FacilityClassHiker
	FacilityClassPkmnBreeder = FacilityClassHiker
	FacilityClassCoolCouple = FacilityClassHiker
	FacilityClassCrushKin = FacilityClassHiker
)

// RSFacilityClass identifica las clases de instalaciones de combate de Rubí/Zafiro.
type RSFacilityClass uint8

const (
	RSFacilityClassAquaLeaderArchie RSFacilityClass = iota
	RSFacilityClassAquaGruntM
	RSFacilityClassAquaGruntF
	RSFacilityClassAromaLady
	RSFacilityClassRuinManiac
	RSFacilityClassInterviewer
	RSFacilityClassTuberF
	RSFacilityClassTuberM
	RSFacilityClassCooltrainerM
	RSFacilityClassCooltrainerF
	RSFacilityClassHexManiac
	RSFacilityClassLady
	RSFacilityClassBeauty
	RSFacilityClassRichBoy
	RSFacilityClassPokemaniac
	RSFacilityClassSwimmerM
	RSFacilityClassBlackBelt
	RSFacilityClassGuitarist
	RSFacilityClassKindler
	RSFacilityClassCamper
	RSFacilityClassBugManiac
	RSFacilityClassPsychicM
	RSFacilityClassPsychicF
	RSFacilityClassGentleman
	RSFacilityClassEliteFourM
	RSFacilityClassEliteFourF
	RSFacilityClassLeaderF
	RSFacilityClassLeaderM
	RSFacilityClassLeaderMF
	RSFacilityClassSchoolKidM
	RSFacilityClassSchoolKidF
	RSFacilityClassSrAndJr
	RSFacilityClassPokefanM
	RSFacilityClassPokefanF
	RSFacilityClassExpertM
	RSFacilityClassExpertF
	RSFacilityClassYoungster
	RSFacilityClassChampion
	RSFacilityClassFisherman
	RSFacilityClassCyclingTriathleteM
	RSFacilityClassCyclingTriathleteF
	RSFacilityClassRunningTriathleteM
	RSFacilityClassRunningTriathleteF
	RSFacilityClassSwimmingTriathleteM
	RSFacilityClassSwimmingTriathleteF
	RSFacilityClassDragonTamer
	RSFacilityClassBirdKeeper
	RSFacilityClassNinjaBoy
	RSFacilityClassBattleGirl
	RSFacilityClassParasolLady
	RSFacilityClassSwimmerF
	RSFacilityClassPicnicker
	RSFacilityClassTwins
	RSFacilityClassSailor
	RSFacilityClassBoarder1
	RSFacilityClassBoarder2
	RSFacilityClassCollector
	RSFacilityClassWally
	RSFacilityClassBrendan1
	RSFacilityClassBrendan2
	RSFacilityClassBrendan3
	RSFacilityClassMay1
	RSFacilityClassMay2
	RSFacilityClassMay3
	RSFacilityClassPkmnBreederM
	RSFacilityClassPkmnBreederF
	RSFacilityClassPkmnRangerM
	RSFacilityClassPkmnRangerF
	RSFacilityClassMagmaLeader
	RSFacilityClassMagmaGruntM
	RSFacilityClassMagmaGruntF
	RSFacilityClassLass
	RSFacilityClassBugCatcher
	RSFacilityClassHiker
	RSFacilityClassYoungCouple
	RSFacilityClassOldCouple
	RSFacilityClassSisAndBro
	RSFacilityClassesCount
)

// TrainerClassID identifica la clase de entrenador (nombre, multiplicador de premio, etc.).
type TrainerClassID uint8

const (
	TrainerClassPkmnTrainer1 TrainerClassID = iota // Unused
	TrainerClassPkmnTrainer2 // Unused
	TrainerClassHiker
	TrainerClassTeamAqua
	TrainerClassPkmnBreeder
	TrainerClassCooltrainer
	TrainerClassBirdKeeper
	TrainerClassCollector
	TrainerClassSwimmerM
	TrainerClassTeamMagma
	TrainerClassExpert
	TrainerClassAquaAdmin
	TrainerClassBlackBelt
	TrainerClassAquaLeader
	TrainerClassHexManiac
	TrainerClassAromaLady
	TrainerClassRuinManiac
	TrainerClassInterviewer
	TrainerClassTuberF
	TrainerClassTuberM
	TrainerClassLady
	TrainerClassBeauty
	TrainerClassRichBoy
	TrainerClassPokemaniac
	TrainerClassGuitarist
	TrainerClassKindler
	TrainerClassCamper
	TrainerClassPicnicker
	TrainerClassBugManiac
	TrainerClassPsychic
	TrainerClassGentleman
	TrainerClassEliteFour
	TrainerClassLeader
	TrainerClassSchoolKid
	TrainerClassSrAndJr
	TrainerClassWinstrate
	TrainerClassPokefan
	TrainerClassYoungster
	TrainerClassChampion
	TrainerClassFisherman
	TrainerClassTriathlete
	TrainerClassDragonTamer
	TrainerClassNinjaBoy
	TrainerClassBattleGirl
	TrainerClassParasolLady
	TrainerClassSwimmerF
	TrainerClassTwins
	TrainerClassSailor
	TrainerClassCooltrainer2 // Used for only one trainer.
	TrainerClassMagmaAdmin
	TrainerClassRival
	TrainerClassBugCatcher
	TrainerClassPkmnRanger
	TrainerClassMagmaLeader
	TrainerClassLass
	TrainerClassYoungCouple
	TrainerClassOldCouple
	TrainerClassSisAndBro
	TrainerClassSalonMaiden
	TrainerClassDomeAce
	TrainerClassPalaceMaven
	TrainerClassArenaTycoon
	TrainerClassFactoryHead
	TrainerClassPikeQueen
	TrainerClassPyramidKing
	TrainerClassRSProtag
	TrainerClassYoungsterFRLG
	TrainerClassBugCatcherFRLG
	TrainerClassLassFRLG
	TrainerClassSailorFRLG
	TrainerClassCamperFRLG
	TrainerClassPicnickerFRLG
	TrainerClassPokemaniacFRLG
	TrainerClassSuperNerdFRLG
	TrainerClassHikerFRLG
	TrainerClassBikerFRLG
	TrainerClassBurglarFRLG
	TrainerClassEngineerFRLG
	TrainerClassFishermanFRLG
	TrainerClassSwimmerMFRLG
	TrainerClassCueBallFRLG
	TrainerClassGamerFRLG
	TrainerClassBeautyFRLG
	TrainerClassSwimmerFFRLG
	TrainerClassPsychicFRLG
	TrainerClassRockerFRLG
	TrainerClassJugglerFRLG
	TrainerClassTamerFRLG
	TrainerClassBirdKeeperFRLG
	TrainerClassBlackBeltFRLG
	TrainerClassRivalEarlyFRLG
	TrainerClassScientistFRLG
	TrainerClassBossFRLG
	TrainerClassLeaderFRLG
	TrainerClassTeamRocketFRLG
	TrainerClassCooltrainerFRLG
	TrainerClassEliteFourFRLG
	TrainerClassGentlemanFRLG
	TrainerClassRivalLateFRLG
	TrainerClassChampionFRLG
	TrainerClassChannelerFRLG
	TrainerClassTwinsFRLG
	TrainerClassCoolCoupleFRLG
	TrainerClassYoungCoupleFRLG
	TrainerClassCrushKinFRLG
	TrainerClassSisAndBroFRLG
	TrainerClassPkmnProfFRLG
	TrainerClassPlayerFRLG
	TrainerClassCrushGirlFRLG
	TrainerClassTuberFRLG
	TrainerClassPkmnBreederFRLG
	TrainerClassPkmnRangerFRLG
	TrainerClassAromaLadyFRLG
	TrainerClassRuinManiacFRLG
	TrainerClassLadyFRLG
	TrainerClassPainterFRLG
	TrainerClassCount
)

// TrainerEncounterMusic identifica el tema musical al ser avistado por un entrenador.
type TrainerEncounterMusic uint8

const (
	TrainerEncounterMusicMale TrainerEncounterMusic = iota // Used for Youngsters, Bug Catchers, male School Kids, Sailors, male running and cycling Triathletes, male Pokémon Breeders, and Campers
	TrainerEncounterMusicFemale // Used for Lasses, Ladies, Beauties, Aroma Ladies, female running and cycling Triathletes, female Pokémon Breeders, and Parasol Ladies
	TrainerEncounterMusicGirl // Used for Tubers, Picnickers, female School Kids, and Young Couples
	TrainerEncounterMusicSuspicious // Used for Ninja Boys, Collectors, Hex Maniacs, Poké Maniacs, and Bug Maniacs
	TrainerEncounterMusicIntense // Used for Guitarists, Psychics, Black Belts, Battle Girls, Dragon Tamers, Experts, and Old Couples
	TrainerEncounterMusicCool // Used for Cool Trainers, Pokémon Rangers, and Bird Keepers
	TrainerEncounterMusicAqua
	TrainerEncounterMusicMagma
	TrainerEncounterMusicSwimmer // Used for Swimmers, swimming Triathletes, and Sis and Bros
	TrainerEncounterMusicTwins // Used for Twins, Poké Fans, and Sr. and Jr.s
	TrainerEncounterMusicEliteFour
	TrainerEncounterMusicHiker // Used for Hikers, Ruin Maniacs, Kindlers, and Fishermen
	TrainerEncounterMusicInterviewer
	TrainerEncounterMusicRich // Used for Rich Boys and Gentlemen
)

// TrainerGender identifica el género de un entrenador.
type TrainerGender uint8

const (
	TrainerGenderMale TrainerGender = iota
	TrainerGenderFemale
)

// TrainerMonGender define el género forzado o aleatorio para Pokémon de entrenadores.
type TrainerMonGender uint8

const (
	TrainerMonMale TrainerMonGender = iota + 1
	TrainerMonFemale
	TrainerMonRandomGender
)