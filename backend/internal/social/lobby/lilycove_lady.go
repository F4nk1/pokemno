// PBH Ref: include/lilycove_lady.h, src/lilycove_lady.c, src/data/lilycove_lady.h, include/global.h:872-922
package lobby

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Constantes de las Damas de Ciudad Calagua (PBH: include/constants/lilycove_lady.h, src/data/lilycove_lady.h).
const (
	NumFavorCategories     = 6
	NumPresetQuizQuestions = 16
	NumContestLadyTypes    = 5
)

// LilycoveLadyQuiz modela a la Dama de las Preguntas (PBH: struct LilycoveLadyQuiz en include/global.h:878-892).
type LilycoveLadyQuiz struct {
	State                constants.LilycoveLadyState
	Question             [constants.QuizQuestionLen]constants.ECWord
	CorrectAnswer        constants.ECWord
	PlayerAnswer         constants.ECWord
	PlayerName           string
	PlayerTrainerID      [constants.TrainerIDLength]uint16 // PBH usa u16[4] en LilycoveLadyQuiz
	Prize                constants.Item
	WaitingForChallenger bool
	QuestionID           uint8
	PrevQuestionID       uint8
	Language             constants.Language
}

// LilycoveLadyFavor modela a la Dama de los Favores (PBH: struct LilycoveLadyFavor en include/global.h:894-906).
type LilycoveLadyFavor struct {
	State         constants.LilycoveLadyState
	LikedItem     bool
	NumItemsGiven uint8
	PlayerName    string
	FavorID       uint8
	ItemID        constants.Item
	BestItem      constants.Item
	Language      constants.Language
}

// LilycoveLadyContest modela a la Dama de los Concursos (PBH: struct LilycoveLadyContest en include/global.h:908-918).
type LilycoveLadyContest struct {
	GivenPokeblock          bool
	NumGoodPokeblocksGiven  uint8
	NumOtherPokeblocksGiven uint8
	PlayerName              string
	MaxSheen                uint8
	Category                constants.ContestCategory
	Language                constants.Language
}

// LilycoveLady representa la unión etiquetada de la Dama de Calagua activa en SaveBlock1 (PBH: union LilycoveLady).
type LilycoveLady struct {
	ID      constants.LilycoveLady
	Quiz    LilycoveLadyQuiz
	Favor   LilycoveLadyFavor
	Contest LilycoveLadyContest
}

// ContestLadyStaticInfo describe los valores estáticos de la Dama de los Concursos por categoría.
type ContestLadyStaticInfo struct {
	MonGfxID     constants.ObjEventGfx
	MonSpecies   constants.SpeciesID
	MonName      string
	CategoryName string
}

// QuizLadyPresetQuestion describe una pregunta predefinida de la Dama de las Preguntas.
type QuizLadyPresetQuestion struct {
	Question [constants.QuizQuestionLen]constants.ECWord
	Answer   constants.ECWord
	Prize    constants.Item
}

// FavorLadyCategoryInfo describe una petición predefinida de la Dama de los Favores.
type FavorLadyCategoryInfo struct {
	Request       string
	AcceptedItems []constants.Item
	Prize         constants.Item
}

var (
	contestLadyValues = [NumContestLadyTypes]ContestLadyStaticInfo{
		constants.ContestCategoryCool: {
			MonGfxID:     constants.ObjEventGfxZigzagoon1,
			MonSpecies:   constants.SpeciesZigzagoon,
			MonName:      "HANDSOME",
			CategoryName: "carisma",
		},
		constants.ContestCategoryBeauty: {
			MonGfxID:     constants.ObjEventGfxSkitty,
			MonSpecies:   constants.SpeciesSkitty,
			MonName:      "VINNY",
			CategoryName: "belleza",
		},
		constants.ContestCategoryCute: {
			MonGfxID:     constants.ObjEventGfxPoochyena,
			MonSpecies:   constants.SpeciesPoochyena,
			MonName:      "MOREME",
			CategoryName: "dulzura",
		},
		constants.ContestCategorySmart: {
			MonGfxID:     constants.ObjEventGfxKecleon,
			MonSpecies:   constants.SpeciesKecleon,
			MonName:      "IRONHARD",
			CategoryName: "ingenio",
		},
		constants.ContestCategoryTough: {
			MonGfxID:     constants.ObjEventGfxPikachu,
			MonSpecies:   constants.SpeciesPikachu,
			MonName:      "MUSCLE",
			CategoryName: "dureza",
		},
	}

	quizLadyPresets = [NumPresetQuizQuestions]QuizLadyPresetQuestion{
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordCanT, constants.ECWordLikelyTo,
				constants.ECWordPokemon, constants.ECWordThe, constants.ECWordQues,
				constants.ECWordSwarm, constants.ECWordPokedex, constants.ECWordDrought,
			},
			Answer: constants.ECWordPokedex,
			Prize:  constants.ItemGlitterMail,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordDown, constants.ECWordWhere,
				constants.ECWordIs, constants.ECWordChildSPlay, constants.ECWordQues,
				constants.ECWordRuby, constants.ECWordSapphire, constants.ECWordWhat,
			},
			Answer: constants.ECWordDark,
			Prize:  constants.ItemBeadMail,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordEvenSo, constants.ECWordSeriously,
				constants.ECWordWithout, constants.ECWordEvolution, constants.ECWordQues,
				constants.ECWordLevel, constants.ECWordInsomnia, constants.ECWordCuteCharm,
			},
			Answer: constants.ECWordLevel,
			Prize:  constants.ItemTropicMail,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordDown, constants.ECWordIs,
				constants.ECWordVery, constants.ECWordSilky, constants.ECWordQues,
				constants.ECWordWeek, constants.ECWordFlowers, constants.ECWordAge,
			},
			Answer: constants.ECWordFlowers,
			Prize:  constants.ItemMaxEther,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordDown, constants.ECWordWhere,
				constants.ECWordIs, constants.ECWordApproved, constants.ECWordQues,
				constants.ECWordEgg, constants.ECWordLetter, constants.ECWordDigital,
			},
			Answer: constants.ECWordEgg,
			Prize:  constants.ItemMaxEther,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordDown, constants.ECWordRecommend,
				constants.ECWordThatS, constants.ECMove2(uint16(constants.MoveConfusion)), constants.ECWordQues,
				constants.ECWordIlluminate, constants.ECWordOwnTempo, constants.ECWordSwiftSwim,
			},
			Answer: constants.ECWordOwnTempo,
			Prize:  constants.ItemMaxEther,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordDown, constants.ECWordLay,
				constants.ECWordLike, constants.ECWordLikelyTo, constants.ECWordQues,
				constants.ECWordRadio, constants.ECWordTournament, constants.ECWordTelevision,
			},
			Answer: constants.ECWordRock,
			Prize:  constants.ItemWatmelBerry,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordDown, constants.ECWordLay,
				constants.ECWordLike, constants.ECWordWasnT, constants.ECWordQues,
				constants.ECWordRock, constants.ECWordCuteness, constants.ECWordNature,
			},
			Answer: constants.ECWordShadowTag,
			Prize:  constants.ItemBelueBerry,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordDown, constants.ECWordRecommend,
				constants.ECWordATinyBit, constants.ECWordPoison, constants.ECWordQues,
				constants.ECWordGuts, constants.ECWordImmunity, constants.ECWordShedSkin,
			},
			Answer: constants.ECWordImmunity,
			Prize:  constants.ItemDurinBerry,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordDown, constants.ECWordIs,
				constants.ECEmptyWord, constants.ECWordFamily, constants.ECWordQues,
				constants.ECWordSilky, constants.ECWordGrandfather, constants.ECWordYouVe,
			},
			Answer: constants.ECWordPokemon,
			Prize:  constants.ItemLuxuryBall,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordCanT, constants.ECWordStores,
				constants.ECWordPokemon, constants.ECWordThe, constants.ECWordQues,
				constants.ECWordPC, constants.ECWordDeptStore, constants.ECWordTeacher,
			},
			Answer: constants.ECWordPC,
			Prize:  constants.ItemTMHyperBeam,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordDown, constants.ECWordLay,
				constants.ECWordWithout, constants.ECWordMessage, constants.ECWordQues,
				constants.ECWordBike, constants.ECWordLocomotive, constants.ECWordRadio,
			},
			Answer: constants.ECWordTelevision,
			Prize:  constants.ItemBigPearl,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordQuesExcl, constants.ECWordDown, constants.ECWordWent,
				constants.ECWordForNow, constants.ECWordPokemon, constants.ECWordQues,
				constants.ECWordPhone, constants.ECWordPlushDoll, constants.ECWordLetter,
			},
			Answer: constants.ECWordPlushDoll,
			Prize:  constants.ItemStarPiece,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordIs, constants.ECWordFunny, constants.ECWordNotVery,
				constants.ECWordATinyBit, constants.ECWordSteel, constants.ECEmptyWord,
				constants.ECWordIce, constants.ECWordGround, constants.ECEmptyWord,
			},
			Answer: constants.ECWordIce,
			Prize:  constants.ItemRareCandy,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordDark, constants.ECWordIs, constants.ECWordFunny,
				constants.ECWordNotVery, constants.ECEmptyWord, constants.ECEmptyWord,
				constants.ECWordPsychic, constants.ECWordGuard, constants.ECEmptyWord,
			},
			Answer: constants.ECWordFighting,
			Prize:  constants.ItemRareCandy,
		},
		{
			Question: [constants.QuizQuestionLen]constants.ECWord{
				constants.ECWordGhost, constants.ECWordIs, constants.ECWordFunny,
				constants.ECWordNotVery, constants.ECEmptyWord, constants.ECEmptyWord,
				constants.ECWordNormal, constants.ECWordDark, constants.ECEmptyWord,
			},
			Answer: constants.ECWordDark,
			Prize:  constants.ItemPremierBall,
		},
	}

	favorLadyCategories = [NumFavorCategories]FavorLadyCategoryInfo{
		{
			Request: "slippery",
			AcceptedItems: []constants.Item{
				constants.ItemRepel, constants.ItemSuperRepel, constants.ItemMaxRepel,
				constants.ItemAntidote, constants.ItemParalyzeHeal, constants.ItemBurnHeal,
				constants.ItemBelueBerry, constants.ItemAwakening, constants.ItemIceHeal,
				constants.ItemRevive, constants.ItemMaxRevive, constants.ItemEnergyPowder,
			},
			Prize: constants.ItemLuxuryBall,
		},
		{
			Request: "roundish",
			AcceptedItems: []constants.Item{
				constants.ItemFluffyTail, constants.ItemPearl, constants.ItemBigPearl,
				constants.ItemHardStone, constants.ItemSmokeBall, constants.ItemShoalShell,
				constants.ItemTinyMushroom, constants.ItemBigMushroom, constants.ItemPechaBerry,
				constants.ItemAspearBerry, constants.ItemOranBerry, constants.ItemGrepaBerry,
				constants.ItemMagostBerry, constants.ItemWatmelBerry, constants.ItemPokeBall,
				constants.ItemUltraBall,
			},
			Prize: constants.ItemNugget,
		},
		{
			Request: "wham-ish",
			AcceptedItems: []constants.Item{
				constants.ItemRevivalHerb, constants.ItemPotion, constants.ItemFreshWater,
				constants.ItemSodaPop, constants.ItemLemonade, constants.ItemHardStone,
				constants.ItemLightBall, constants.ItemLavaCookie, constants.ItemChestoBerry,
				constants.ItemNanabBerry, constants.ItemWepearBerry, constants.ItemKelpsyBerry,
				constants.ItemNomelBerry, constants.ItemDurinBerry,
			},
			Prize: constants.ItemProtein,
		},
		{
			Request: "shiny",
			AcceptedItems: []constants.Item{
				constants.ItemHealPowder, constants.ItemXSpeed, constants.ItemXAttack,
				constants.ItemXDefense, constants.ItemBlueFlute, constants.ItemYellowFlute,
				constants.ItemRedFlute, constants.ItemBlackFlute, constants.ItemWhiteFlute,
				constants.ItemNugget, constants.ItemSunStone, constants.ItemStardust,
				constants.ItemStarPiece, constants.ItemPearl, constants.ItemBigPearl,
				constants.ItemTwistedSpoon, constants.ItemSilverPowder, constants.ItemBrightPowder,
				constants.ItemLuxuryBall, constants.ItemPremierBall,
			},
			Prize: constants.ItemHeartScale,
		},
		{
			Request: "sticky",
			AcceptedItems: []constants.Item{
				constants.ItemEnergyRoot, constants.ItemFullRestore, constants.ItemMaxPotion,
				constants.ItemDireHit, constants.ItemXAccuracy, constants.ItemGuardSpec,
				constants.ItemWatmelBerry, constants.ItemLeftovers, constants.ItemTinyMushroom,
				constants.ItemHeartScale,
			},
			Prize: constants.ItemRareCandy,
		},
		{
			Request: "pointy",
			AcceptedItems: []constants.Item{
				constants.ItemQuickClaw, constants.ItemPoisonBarb, constants.ItemSharpBeak,
				constants.ItemDragonFang, constants.ItemTamatoBerry, constants.ItemDurinBerry,
				constants.ItemPetayaBerry, constants.ItemSalacBerry, constants.ItemStardust,
				constants.ItemStarPiece,
			},
			Prize: constants.ItemPPMax,
		},
	}
)

// InitLilycoveLady inicializa la Dama de Calagua a partir del Trainer ID de 16 bits
// (PBH: InitLilycoveLady en src/lilycove_lady.c:56-74).
func InitLilycoveLady(lady *LilycoveLady, trainerID uint32, r *rng.RNG, gameLanguage constants.Language) {
	if lady == nil {
		return
	}
	id := constants.LilycoveLady((uint16(trainerID) % 6) >> 1)
	initLilycoveLadyByID(lady, id, r, gameLanguage)
}

// InitLilycoveLadyRandomly inicializa una Dama aleatoria (PBH: InitLilycoveLadyRandomly).
func InitLilycoveLadyRandomly(lady *LilycoveLady, r *rng.RNG, gameLanguage constants.Language) {
	if lady == nil || r == nil {
		return
	}
	id := constants.LilycoveLady(r.Random() % uint16(constants.LilycoveLadyCount))
	initLilycoveLadyByID(lady, id, r, gameLanguage)
}

func initLilycoveLadyByID(lady *LilycoveLady, id constants.LilycoveLady, r *rng.RNG, gameLanguage constants.Language) {
	*lady = LilycoveLady{ID: id}
	switch id {
	case constants.LilycoveLadyQuiz:
		InitLilycoveQuizLady(lady, r, gameLanguage)
	case constants.LilycoveLadyFavor:
		InitLilycoveFavorLady(lady, r, gameLanguage)
	case constants.LilycoveLadyContest:
		InitLilycoveContestLady(lady, r, gameLanguage)
	}
}

// GetLilycoveLadyID devuelve el ID de la Dama activa (PBH: GetLilycoveLadyId).
func GetLilycoveLadyID(lady *LilycoveLady) constants.LilycoveLady {
	if lady == nil {
		return constants.LilycoveLadyQuiz
	}
	return lady.ID
}

// ResetLilycoveLadyForRecordMix restablece el estado de la Dama recibida tras Record Mixing
// (PBH: ResetLilycoveLadyForRecordMix en src/lilycove_lady.c:76-94).
func ResetLilycoveLadyForRecordMix(lady *LilycoveLady, r *rng.RNG) {
	if lady == nil {
		return
	}
	switch lady.ID {
	case constants.LilycoveLadyQuiz:
		ResetQuizLadyForRecordMix(lady)
	case constants.LilycoveLadyFavor:
		ResetFavorLadyForRecordMix(lady)
	case constants.LilycoveLadyContest:
		ResetContestLadyForRecordMix(lady, r)
	}
}

// --- 1. Favor Lady (PBH: src/lilycove_lady.c:113-271) ---

// InitLilycoveFavorLady inicializa a la Dama de los Favores eligiendo categoría y objeto favorito.
func InitLilycoveFavorLady(lady *LilycoveLady, r *rng.RNG, gameLanguage constants.Language) {
	if lady == nil {
		return
	}
	lady.ID = constants.LilycoveLadyFavor
	lady.Favor = LilycoveLadyFavor{
		State:         constants.LilycoveLadyStateReady,
		LikedItem:     false,
		NumItemsGiven: 0,
		PlayerName:    "",
		ItemID:        constants.ItemNone,
		Language:      gameLanguage,
	}
	FavorLadyPickFavorAndBestItem(lady, r)
}

// FavorLadyPickFavorAndBestItem selecciona aleatoriamente la petición [0..5] y su objeto estrella.
func FavorLadyPickFavorAndBestItem(lady *LilycoveLady, r *rng.RNG) {
	if lady == nil || r == nil {
		return
	}
	favorID := uint8(r.Random() % NumFavorCategories)
	cat := favorLadyCategories[favorID]
	bestIdx := int(r.Random()) % len(cat.AcceptedItems)
	lady.Favor.FavorID = favorID
	lady.Favor.BestItem = cat.AcceptedItems[bestIdx]
}

// GetFavorLadyCategory devuelve los metadatos de la categoría actual de la Dama de los Favores.
func GetFavorLadyCategory(favorID uint8) (FavorLadyCategoryInfo, bool) {
	if int(favorID) >= len(favorLadyCategories) {
		return FavorLadyCategoryInfo{}, false
	}
	return favorLadyCategories[favorID], true
}

// DoesFavorLadyLikeItem evalúa el objeto entregado, actualiza estado/contador (instantáneo a 5 si es BestItem)
// (PBH: DoesFavorLadyLikeItem en src/lilycove_lady.c:213-243).
func DoesFavorLadyLikeItem(lady *LilycoveLady, itemID constants.Item, playerName string, gameLanguage constants.Language) bool {
	if lady == nil || int(lady.Favor.FavorID) >= len(favorLadyCategories) {
		return false
	}
	lady.Favor.State = constants.LilycoveLadyStateCompleted
	lady.Favor.ItemID = itemID
	lady.Favor.PlayerName = playerName
	lady.Favor.Language = gameLanguage
	lady.Favor.LikedItem = false

	cat := favorLadyCategories[lady.Favor.FavorID]
	for _, accepted := range cat.AcceptedItems {
		if accepted == itemID {
			lady.Favor.LikedItem = true
			lady.Favor.NumItemsGiven++
			if itemID == lady.Favor.BestItem {
				lady.Favor.NumItemsGiven = constants.LilycoveLadyGiftThreshold
			}
			return true
		}
	}
	return false
}

// IsFavorLadyThresholdMet devuelve true si se alcanzaron los 5 objetos requeridos.
func IsFavorLadyThresholdMet(lady *LilycoveLady) bool {
	return lady != nil && lady.Favor.NumItemsGiven >= constants.LilycoveLadyGiftThreshold
}

// FavorLadyGetPrize cambia estado a PRIZE y devuelve el objeto premio de la categoría actual.
func FavorLadyGetPrize(lady *LilycoveLady) constants.Item {
	if lady == nil || int(lady.Favor.FavorID) >= len(favorLadyCategories) {
		return constants.ItemNone
	}
	lady.Favor.State = constants.LilycoveLadyStatePrize
	return favorLadyCategories[lady.Favor.FavorID].Prize
}

// SetFavorLadyStateComplete reinicia a la Dama de los Favores con nueva petición y la deja en COMPLETED.
func SetFavorLadyStateComplete(lady *LilycoveLady, r *rng.RNG, gameLanguage constants.Language) {
	if lady == nil {
		return
	}
	InitLilycoveFavorLady(lady, r, gameLanguage)
	lady.Favor.State = constants.LilycoveLadyStateCompleted
}

// ResetFavorLadyForRecordMix pone a la Dama de los Favores en READY preservando su progreso.
func ResetFavorLadyForRecordMix(lady *LilycoveLady) {
	if lady == nil {
		return
	}
	lady.ID = constants.LilycoveLadyFavor
	lady.Favor.State = constants.LilycoveLadyStateReady
}

// --- 2. Quiz Lady (PBH: src/lilycove_lady.c:273-580) ---

// InitLilycoveQuizLady inicializa a la Dama de las Preguntas con una pregunta predefinida aleatoria.
func InitLilycoveQuizLady(lady *LilycoveLady, r *rng.RNG, gameLanguage constants.Language) {
	if lady == nil {
		return
	}
	lady.ID = constants.LilycoveLadyQuiz
	lady.Quiz = LilycoveLadyQuiz{
		State:                constants.LilycoveLadyStateReady,
		CorrectAnswer:        constants.ECEmptyWord,
		PlayerAnswer:         constants.ECEmptyWord,
		Prize:                constants.ItemNone,
		WaitingForChallenger: false,
		PrevQuestionID:       NumPresetQuizQuestions,
		Language:             gameLanguage,
	}
	InitializeEasyChatWordArray(lady.Quiz.Question[:])
	QuizLadyPickQuestion(lady, r)
}

// QuizLadyPickQuestion selecciona una pregunta predefinida aleatoria de sQuizLadyQuestions[16].
func QuizLadyPickQuestion(lady *LilycoveLady, r *rng.RNG) {
	if lady == nil || r == nil {
		return
	}
	qID := uint8(r.Random() % NumPresetQuizQuestions)
	applyPresetQuizQuestion(lady, qID)
}

func applyPresetQuizQuestion(lady *LilycoveLady, qID uint8) {
	preset := quizLadyPresets[qID%NumPresetQuizQuestions]
	lady.Quiz.QuestionID = qID % NumPresetQuizQuestions
	lady.Quiz.Question = preset.Question
	lady.Quiz.CorrectAnswer = preset.Answer
	lady.Quiz.Prize = preset.Prize
	lady.Quiz.PlayerName = ""
}

// QuizLadyPickNewQuestion guarda PrevQuestionID (si la autora era la Dama) y elige nueva pregunta predefinida.
func QuizLadyPickNewQuestion(lady *LilycoveLady, ec *EasyChatState, snap *catalog.CatalogSnapshot, ws *state.WorldState, dex *pokedex.State, r *rng.RNG, playerName string, playerTrainerID uint32) {
	if lady == nil {
		return
	}
	if GetQuizAuthor(lady, ec, snap, ws, dex, playerName, playerTrainerID) == constants.QuizAuthorLady {
		lady.Quiz.PrevQuestionID = lady.Quiz.QuestionID
	} else {
		lady.Quiz.PrevQuestionID = NumPresetQuizQuestions
	}
	QuizLadyPickQuestion(lady, r)
}

// GetQuizAuthor asegura que la respuesta actual esté desbloqueada (avanzando cíclicamente por los 16 presets si no)
// y determina si el autor es la Dama, el propio jugador u otro jugador
// (PBH: GetQuizAuthor en src/lilycove_lady.c:334-364).
func GetQuizAuthor(
	lady *LilycoveLady,
	ec *EasyChatState,
	snap *catalog.CatalogSnapshot,
	ws *state.WorldState,
	dex *pokedex.State,
	playerName string,
	playerTrainerID uint32,
) constants.QuizAuthor {
	if lady == nil {
		return constants.QuizAuthorLady
	}
	if !IsEasyChatAnswerUnlocked(ec, snap, ws, dex, lady.Quiz.CorrectAnswer) {
		for offset := uint8(1); offset <= NumPresetQuizQuestions; offset++ {
			cand := (lady.Quiz.QuestionID + offset) % NumPresetQuizQuestions
			if IsEasyChatAnswerUnlocked(ec, snap, ws, dex, quizLadyPresets[cand].Answer) {
				applyPresetQuizQuestion(lady, cand)
				break
			}
		}
	}
	if lady.Quiz.PlayerName == "" {
		return constants.QuizAuthorLady
	}
	if lady.Quiz.PlayerName != playerName || isQuizTrainerIDNotPlayer(lady.Quiz.PlayerTrainerID, playerTrainerID) {
		return constants.QuizAuthorOtherPlayer
	}
	return constants.QuizAuthorPlayer
}

func isQuizTrainerIDNotPlayer(quizTID [constants.TrainerIDLength]uint16, playerTrainerID uint32) bool {
	b0 := uint16(playerTrainerID & 0xFF)
	b1 := uint16((playerTrainerID >> 8) & 0xFF)
	b2 := uint16((playerTrainerID >> 16) & 0xFF)
	b3 := uint16((playerTrainerID >> 24) & 0xFF)
	return quizTID[0] != b0 || quizTID[1] != b1 || quizTID[2] != b2 || quizTID[3] != b3
}

// IsQuizAnswerCorrect compara las representaciones textuales de CorrectAnswer y PlayerAnswer
// (PBH: IsQuizAnswerCorrect en src/lilycove_lady.c:454-460).
func IsQuizAnswerCorrect(lady *LilycoveLady, snap *catalog.CatalogSnapshot) bool {
	if lady == nil {
		return false
	}
	if lady.Quiz.CorrectAnswer == lady.Quiz.PlayerAnswer {
		return true
	}
	return CopyEasyChatWord(snap, lady.Quiz.CorrectAnswer) == CopyEasyChatWord(snap, lady.Quiz.PlayerAnswer)
}

// ClearQuizLadyQuestionAndAnswer borra la pregunta y respuesta personalizada a ECEmptyWord.
func ClearQuizLadyQuestionAndAnswer(lady *LilycoveLady) {
	if lady == nil {
		return
	}
	InitializeEasyChatWordArray(lady.Quiz.Question[:])
	lady.Quiz.CorrectAnswer = constants.ECEmptyWord
}

// QuizLadyTakePrizeForCustomQuiz retira 1 unidad del premio elegido de la mochila del jugador.
func QuizLadyTakePrizeForCustomQuiz(lady *LilycoveLady, playerBag *bag.Bag, bagCtx bag.BagContext) bool {
	if lady == nil || playerBag == nil || lady.Quiz.Prize == constants.ItemNone {
		return false
	}
	return playerBag.RemoveItem(lady.Quiz.Prize, 1, bagCtx)
}

// QuizLadyRecordCustomQuizData registra autor, Trainer ID (u16[4]), premio e idioma de un cuestionario personalizado.
func QuizLadyRecordCustomQuizData(lady *LilycoveLady, prize constants.Item, playerName string, playerTrainerID uint32, gameLanguage constants.Language) {
	if lady == nil {
		return
	}
	lady.Quiz.Prize = prize
	lady.Quiz.PlayerName = playerName
	lady.Quiz.PlayerTrainerID = [constants.TrainerIDLength]uint16{
		uint16(playerTrainerID & 0xFF),
		uint16((playerTrainerID >> 8) & 0xFF),
		uint16((playerTrainerID >> 16) & 0xFF),
		uint16((playerTrainerID >> 24) & 0xFF),
	}
	lady.Quiz.Language = gameLanguage
}

// QuizLadySetWaitingForChallenger marca que el cuestionario personalizado espera un retador por Record Mixing.
func QuizLadySetWaitingForChallenger(lady *LilycoveLady) {
	if lady != nil {
		lady.Quiz.WaitingForChallenger = true
	}
}

// ResetQuizLadyForRecordMix prepara la Dama de las Preguntas recibida tras Record Mixing.
func ResetQuizLadyForRecordMix(lady *LilycoveLady) {
	if lady == nil {
		return
	}
	lady.ID = constants.LilycoveLadyQuiz
	lady.Quiz.State = constants.LilycoveLadyStateReady
	lady.Quiz.WaitingForChallenger = false
	lady.Quiz.PlayerAnswer = constants.ECEmptyWord
}

// QuizLadyClearQuestionForRecordMix evita repetir la pregunta anterior del jugador local tras mezclar récords
// (PBH: QuizLadyClearQuestionForRecordMix en src/lilycove_lady.c:560-580).
func QuizLadyClearQuestionForRecordMix(current *LilycoveLady, oldLady *LilycoveLady, r *rng.RNG) {
	if current == nil || oldLady == nil || r == nil {
		return
	}
	if oldLady.Quiz.PrevQuestionID < NumPresetQuizQuestions && current.ID == constants.LilycoveLadyQuiz {
		for tries := 0; tries < 4; tries++ {
			if oldLady.Quiz.PrevQuestionID != current.Quiz.QuestionID {
				break
			}
			current.Quiz.QuestionID = uint8(r.Random() % NumPresetQuizQuestions)
		}
		if oldLady.Quiz.PrevQuestionID == current.Quiz.QuestionID {
			current.Quiz.QuestionID = (current.Quiz.QuestionID + 1) % NumPresetQuizQuestions
		}
		current.Quiz.PrevQuestionID = oldLady.Quiz.PrevQuestionID
	}
}

// --- 3. Contest Lady (PBH: src/lilycove_lady.c:582-783) ---

// InitLilycoveContestLady inicializa a la Dama de los Concursos eligiendo una de las 5 categorías.
func InitLilycoveContestLady(lady *LilycoveLady, r *rng.RNG, gameLanguage constants.Language) {
	if lady == nil {
		return
	}
	lady.ID = constants.LilycoveLadyContest
	lady.Contest = LilycoveLadyContest{
		GivenPokeblock: false,
		Language:       gameLanguage,
	}
	ResetContestLadyContestData(lady, r)
}

// ResetContestLadyContestData reinicia los contadores de Pokécubos y elige una nueva categoría aleatoria.
func ResetContestLadyContestData(lady *LilycoveLady, r *rng.RNG) {
	if lady == nil {
		return
	}
	lady.Contest.PlayerName = ""
	lady.Contest.NumGoodPokeblocksGiven = 0
	lady.Contest.NumOtherPokeblocksGiven = 0
	lady.Contest.MaxSheen = 0
	if r != nil {
		lady.Contest.Category = constants.ContestCategory(r.Random() % NumContestLadyTypes)
	} else {
		lady.Contest.Category = constants.ContestCategoryCool
	}
}

// GetContestLadyInfo devuelve los valores estáticos (especie, nombre, categoría) para una categoría de concurso.
func GetContestLadyInfo(category constants.ContestCategory) (ContestLadyStaticInfo, bool) {
	if int(category) >= len(contestLadyValues) {
		return ContestLadyStaticInfo{}, false
	}
	return contestLadyValues[category], true
}

// GivePokeblockToContestLady entrega un Pokécubo a la Dama de los Concursos evaluando el sabor correspondiente
// a su categoría y actualizando maxSheen (usando la intensidad del sabor con <= como en PBH)
// (PBH: GivePokeblockToContestLady en src/lilycove_lady.c:622-673).
func GivePokeblockToContestLady(lady *LilycoveLady, pokeblock state.PokeblockData, playerName string, gameLanguage constants.Language) bool {
	if lady == nil {
		return false
	}
	var flavor uint8
	switch lady.Contest.Category {
	case constants.ContestCategoryCool:
		flavor = pokeblock.Spicy
	case constants.ContestCategoryBeauty:
		flavor = pokeblock.Dry
	case constants.ContestCategoryCute:
		flavor = pokeblock.Sweet
	case constants.ContestCategorySmart:
		flavor = pokeblock.Bitter
	case constants.ContestCategoryTough:
		flavor = pokeblock.Sour
	}
	lady.Contest.GivenPokeblock = true
	if flavor != 0 {
		if lady.Contest.MaxSheen <= flavor {
			lady.Contest.MaxSheen = flavor
			lady.Contest.PlayerName = playerName
			lady.Contest.Language = gameLanguage
		}
		lady.Contest.NumGoodPokeblocksGiven++
		return true
	}
	lady.Contest.NumOtherPokeblocksGiven++
	return false
}

// GetContestLadyPokeblockState devuelve ContestLadyGood (>=5 buenos), ContestLadyBad (0 buenos) o ContestLadyNormal (1..4)
// (PBH: GetContestLadyPokeblockState en src/lilycove_lady.c:714-723).
func GetContestLadyPokeblockState(lady *LilycoveLady) constants.ContestLadyPerformance {
	if lady == nil {
		return constants.ContestLadyBad
	}
	if lady.Contest.NumGoodPokeblocksGiven >= constants.LilycoveLadyGiftThreshold {
		return constants.ContestLadyGood
	}
	if lady.Contest.NumGoodPokeblocksGiven == 0 {
		return constants.ContestLadyBad
	}
	return constants.ContestLadyNormal
}

// ShouldContestLadyShowGoOnAir indica si ya se entregaron 5 Pokécubos buenos o 5 de otro tipo
// (PBH: ShouldContestLadyShowGoOnAir en src/lilycove_lady.c:735-745).
func ShouldContestLadyShowGoOnAir(lady *LilycoveLady) bool {
	if lady == nil {
		return false
	}
	return lady.Contest.NumGoodPokeblocksGiven >= constants.LilycoveLadyGiftThreshold ||
		lady.Contest.NumOtherPokeblocksGiven >= constants.LilycoveLadyGiftThreshold
}

// ResetContestLadyForRecordMix restablece givenPokeblock y reinicia datos si ya completó los 5 Pokécubos.
func ResetContestLadyForRecordMix(lady *LilycoveLady, r *rng.RNG) {
	if lady == nil {
		return
	}
	lady.ID = constants.LilycoveLadyContest
	lady.Contest.GivenPokeblock = false
	if lady.Contest.NumGoodPokeblocksGiven == constants.LilycoveLadyGiftThreshold ||
		lady.Contest.NumOtherPokeblocksGiven == constants.LilycoveLadyGiftThreshold {
		ResetContestLadyContestData(lady, r)
	}
}
