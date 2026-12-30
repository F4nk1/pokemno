// PBH Ref: include/mauville_old_man.h, src/mauville_old_man.c, include/global.h:726-793 (lógica pura sin audio m4a/UI GBA)
package lobby

import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Constantes de los Ancianos de Ciudad Malvalona (PBH: include/global.h, src/mauville_old_man.c).
const (
	NumBardSongWords                   = 6
	NumStorytellerTales                = 4
	GiddyMaxTales                      = 10
	GiddyMaxQuestions                  = 8
	StorytellerSavedGameSentinel uint8 = 50 // PBH: sustituye GAME_STAT_SAVED_GAME (0) para no colisionar con ranura vacía 0
)

// MauvilleManBard modela al Bardo (PBH: struct MauvilleManBard en include/global.h:731-744).
type MauvilleManBard struct {
	SongLyrics      [NumBardSongWords]constants.ECWord
	NewSongLyrics   [NumBardSongWords]constants.ECWord
	PlayerName      string
	PlayerTrainerID uint32
	HasChangedSong  bool
	Language        constants.Language
}

// MauvilleManStoryteller modela al Cuentacuentos (PBH: struct MauvilleManStoryteller en include/global.h:746-754).
type MauvilleManStoryteller struct {
	AlreadyRecorded bool
	GameStatIDs     [NumStorytellerTales]uint8
	TrainerNames    [NumStorytellerTales]string
	StatValues      [NumStorytellerTales][4]uint8 // little-endian u32 como en PBH
	Language        [NumStorytellerTales]constants.Language
}

// MauvilleManGiddy modela al Cuentista (PBH: struct MauvilleManGiddy en include/global.h:756-766).
type MauvilleManGiddy struct {
	TaleCounter  uint8
	QuestionNum  uint8
	RandomWords  [GiddyMaxTales]constants.ECWord
	QuestionList [GiddyMaxQuestions]uint8
	Language     constants.Language
}

// MauvilleManHipster modela al Moderno (PBH: struct MauvilleManHipster en include/global.h:768-773).
type MauvilleManHipster struct {
	TaughtWord bool
	Language   constants.Language
}

// MauvilleManTrader modela al Mercader (PBH: struct MauvilleOldManTrader en include/global.h:775-782).
type MauvilleManTrader struct {
	Decorations   [NumTraderItems]constants.DecorationID
	PlayerNames   [NumTraderItems]string
	AlreadyTraded bool
	Language      [NumTraderItems]constants.Language
}

// OldMan representa la unión etiquetada del Anciano de Malvalona actual en SaveBlock1 (PBH: union OldMan).
type OldMan struct {
	ID            constants.MauvilleMan
	Bard          MauvilleManBard
	Hipster       MauvilleManHipster
	Trader        MauvilleManTrader
	Storyteller   MauvilleManStoryteller
	Giddy         MauvilleManGiddy
	SelectedStory uint8 // estado efímero de selección de historia (PBH: sSelectedStory)
}

// StorytellerStoryEntry define una entrada de la tabla de 36 estadísticas del Cuentacuentos
// (PBH: sStorytellerStories en src/mauville_old_man.c:896-1104).
type StorytellerStoryEntry struct {
	Stat   uint8 // GameStatID o StorytellerSavedGameSentinel (50 -> GameStatSavedGame)
	MinVal uint8 // 1 para todas salvo GameStatConsecutiveRouletteWins (2)
	Key    string
}

var (
	defaultBardSongLyrics = [NumBardSongWords]constants.ECWord{
		constants.ECWordWinner,
		constants.ECWordHiyah,
		constants.ECWordWinner,
		constants.ECWordHiyah,
		constants.ECWordWinner,
		constants.ECWordHiyah,
	}

	giddyAdjectives = [8]string{
		"GiddyAdjective0",
		"GiddyAdjective1",
		"GiddyAdjective2",
		"GiddyAdjective3",
		"GiddyAdjective4",
		"GiddyAdjective5",
		"GiddyAdjective6",
		"GiddyAdjective7",
	}

	giddyQuestions = [GiddyMaxQuestions]string{
		"GiddyQuestion0",
		"GiddyQuestion1",
		"GiddyQuestion2",
		"GiddyQuestion3",
		"GiddyQuestion4",
		"GiddyQuestion5",
		"GiddyQuestion6",
		"GiddyQuestion7",
	}

	storytellerStories = [36]StorytellerStoryEntry{
		{StorytellerSavedGameSentinel, 1, "SavedGame"},
		{uint8(constants.GameStatStartedTrends), 1, "TrendsStarted"},
		{uint8(constants.GameStatPlantedBerries), 1, "BerriesPlanted"},
		{uint8(constants.GameStatTradedBikes), 1, "BikeTrades"},
		{uint8(constants.GameStatGotInterviewed), 1, "Interviews"},
		{uint8(constants.GameStatTrainerBattles), 1, "TrainerBattles"},
		{uint8(constants.GameStatPokemonCaptures), 1, "PokemonCaught"},
		{uint8(constants.GameStatFishingEncounters), 1, "FishingPokemonCaught"},
		{uint8(constants.GameStatHatchedEggs), 1, "EggsHatched"},
		{uint8(constants.GameStatEvolvedPokemon), 1, "PokemonEvolved"},
		{uint8(constants.GameStatUsedPokecenter), 1, "UsedPokemonCenter"},
		{uint8(constants.GameStatRestedAtHome), 1, "RestedAtHome"},
		{uint8(constants.GameStatEnteredSafariZone), 1, "SafariGames"},
		{uint8(constants.GameStatUsedCut), 1, "UsedCut"},
		{uint8(constants.GameStatUsedRockSmash), 1, "UsedRockSmash"},
		{uint8(constants.GameStatMovedSecretBase), 1, "MovedBases"},
		{uint8(constants.GameStatUsedSplash), 1, "UsedSplash"},
		{uint8(constants.GameStatUsedStruggle), 1, "UsedStruggle"},
		{uint8(constants.GameStatSlotJackpots), 1, "SlotJackpots"},
		{uint8(constants.GameStatConsecutiveRouletteWins), 2, "RouletteWins"},
		{uint8(constants.GameStatEnteredBattleTower), 1, "BattleTowerChallenges"},
		{uint8(constants.GameStatPokeblocks), 1, "MadePokeblocks"},
		{uint8(constants.GameStatEnteredContest), 1, "EnteredContests"},
		{uint8(constants.GameStatWonContest), 1, "WonContests"},
		{uint8(constants.GameStatShopped), 1, "TimesShopped"},
		{uint8(constants.GameStatUsedItemfinder), 1, "UsedItemFinder"},
		{uint8(constants.GameStatGotRainedOn), 1, "TimesRained"},
		{uint8(constants.GameStatCheckedPokedex), 1, "CheckedPokedex"},
		{uint8(constants.GameStatReceivedRibbons), 1, "ReceivedRibbons"},
		{uint8(constants.GameStatJumpedDownLedges), 1, "LedgesJumped"},
		{uint8(constants.GameStatWatchedTV), 1, "TVWatched"},
		{uint8(constants.GameStatCheckedClock), 1, "CheckedClock"},
		{uint8(constants.GameStatWonPokemonLottery), 1, "WonLottery"},
		{uint8(constants.GameStatUsedDaycare), 1, "UsedDaycare"},
		{uint8(constants.GameStatRodeCableCar), 1, "RodeCableCar"},
		{uint8(constants.GameStatEnteredHotSprings), 1, "HotSprings"},
	}
)

// SetMauvilleOldMan selecciona e inicializa al Anciano de Malvalona a partir del Trainer ID de 16 bits
// (PBH: SetMauvilleOldMan en src/mauville_old_man.c:107-133).
func SetMauvilleOldMan(om *OldMan, trainerID uint32, gameLanguage constants.Language) {
	if om == nil {
		return
	}
	*om = OldMan{}
	id16 := uint16(trainerID)
	sel := constants.MauvilleMan((id16 % 10) / 2)
	switch sel {
	case constants.MauvilleManBard:
		SetupBard(om, gameLanguage)
	case constants.MauvilleManHipster:
		SetupHipster(om, gameLanguage)
	case constants.MauvilleManTrader:
		TraderSetup(om, gameLanguage)
	case constants.MauvilleManStoryteller:
		StorytellerSetup(om)
	case constants.MauvilleManGiddy:
		SetupGiddy(om, gameLanguage)
	}
}

// GetCurrentMauvilleOldMan devuelve el identificador del Anciano actual (PBH: GetCurrentMauvilleOldMan).
func GetCurrentMauvilleOldMan(om *OldMan) constants.MauvilleMan {
	if om == nil {
		return constants.MauvilleManBard
	}
	return om.ID
}

// ResetMauvilleOldManFlag reinicia el indicador diario/por mezcla del Anciano actual
// (PBH: ResetMauvilleOldManFlag en src/mauville_old_man.c:357-377).
func ResetMauvilleOldManFlag(om *OldMan) {
	if om == nil {
		return
	}
	switch om.ID {
	case constants.MauvilleManBard:
		om.Bard.HasChangedSong = false
	case constants.MauvilleManHipster:
		om.Hipster.TaughtWord = false
	case constants.MauvilleManStoryteller:
		om.Storyteller.AlreadyRecorded = false
	case constants.MauvilleManTrader:
		TraderResetFlag(om)
	case constants.MauvilleManGiddy:
		// Sin acción en PBH.
	}
}

// --- 1. Bardo (PBH: src/mauville_old_man.c:70-80, 145-218) ---

// SetupBard inicializa el Bardo con la letra por defecto ("WINNER HIYAH ...").
func SetupBard(om *OldMan, gameLanguage constants.Language) {
	if om == nil {
		return
	}
	om.ID = constants.MauvilleManBard
	om.Bard = MauvilleManBard{
		SongLyrics:     defaultBardSongLyrics,
		HasChangedSong: false,
		Language:       gameLanguage,
	}
}

// HasBardSongBeenChanged indica si el jugador ya compuso una nueva canción para el Bardo actual.
func HasBardSongBeenChanged(om *OldMan) bool {
	return om != nil && om.Bard.HasChangedSong
}

// SaveBardSongLyrics guarda la nueva letra de 6 palabras compuesta por el jugador (PBH: SaveBardSongLyrics).
func SaveBardSongLyrics(om *OldMan, playerName string, playerTrainerID uint32, newLyrics [NumBardSongWords]constants.ECWord, gameLanguage constants.Language) {
	if om == nil {
		return
	}
	om.Bard.NewSongLyrics = newLyrics
	om.Bard.SongLyrics = newLyrics
	om.Bard.PlayerName = playerName
	om.Bard.PlayerTrainerID = playerTrainerID
	om.Bard.HasChangedSong = true
	om.Bard.Language = gameLanguage
}

// PrepareBardSongText formatea las 6 palabras del Bardo en 2 estrofas (2+1 palabras por estrofa)
// (PBH: PrepareSongText en src/mauville_old_man.c:172-218).
func PrepareBardSongText(snap *catalog.CatalogSnapshot, lyrics [NumBardSongWords]constants.ECWord) [2]string {
	formatStanza := func(w0, w1, w2 constants.ECWord) string {
		s0 := CopyEasyChatWord(snap, w0)
		s1 := CopyEasyChatWord(snap, w1)
		s2 := CopyEasyChatWord(snap, w2)
		return strings.TrimSpace(s0+" "+s1) + "\n" + s2
	}
	return [2]string{
		formatStanza(lyrics[0], lyrics[1], lyrics[2]),
		formatStanza(lyrics[3], lyrics[4], lyrics[5]),
	}
}

// --- 2. Moderno / Hipster (PBH: src/mauville_old_man.c:82-89, 226-251) ---

// SetupHipster inicializa al Moderno de Malvalona.
func SetupHipster(om *OldMan, gameLanguage constants.Language) {
	if om == nil {
		return
	}
	om.ID = constants.MauvilleManHipster
	om.Hipster = MauvilleManHipster{
		TaughtWord: false,
		Language:   gameLanguage,
	}
}

// GetHipsterSpokenFlag devuelve si el Moderno ya enseñó una palabra.
func GetHipsterSpokenFlag(om *OldMan) bool {
	return om != nil && om.Hipster.TaughtWord
}

// SetHipsterSpokenFlag marca que el Moderno ya enseñó su palabra.
func SetHipsterSpokenFlag(om *OldMan) {
	if om != nil {
		om.Hipster.TaughtWord = true
	}
}

// HipsterTryTeachWord intenta desbloquear una frase de moda aleatoria (PBH: HipsterTryTeachWord).
// Devuelve (word, texto, true) si desbloqueó una, o (ECEmptyWord, "", false) si ya están las 33 desbloqueadas.
func HipsterTryTeachWord(ec *EasyChatState, snap *catalog.CatalogSnapshot, r *rng.RNG) (constants.ECWord, string, bool) {
	word := ec.UnlockRandomTrendySaying(r)
	if word == constants.ECEmptyWord {
		return constants.ECEmptyWord, "", false
	}
	return word, CopyEasyChatWord(snap, word), true
}

// --- 3. Cuentista / Giddy (PBH: src/mauville_old_man.c:47-68, 96-100, 253-337) ---

// SetupGiddy inicializa al Cuentista de Malvalona.
func SetupGiddy(om *OldMan, gameLanguage constants.Language) {
	if om == nil {
		return
	}
	om.ID = constants.MauvilleManGiddy
	om.Giddy = MauvilleManGiddy{
		Language: gameLanguage,
	}
}

// GiddyShouldTellAnotherTale indica si Giddy seguirá contando otra historia (PBH: GiddyShouldTellAnotherTale).
func GiddyShouldTellAnotherTale(om *OldMan) bool {
	if om == nil {
		return false
	}
	if om.Giddy.TaleCounter == GiddyMaxTales {
		om.Giddy.TaleCounter = 0
		return false
	}
	return true
}

// InitGiddyTaleList genera hasta 10 historias aleatorias entre palabras Easy Chat y preguntas
// (PBH: InitGiddyTaleList en src/mauville_old_man.c:290-337).
func InitGiddyTaleList(om *OldMan, snap *catalog.CatalogSnapshot, ws *state.WorldState, dex *pokedex.State, r *rng.RNG) {
	if om == nil || r == nil {
		return
	}
	for i := 0; i < GiddyMaxQuestions; i++ {
		om.Giddy.QuestionList[i] = uint8(i)
	}
	rng.Shuffle(r, om.Giddy.QuestionList[:])

	wordGroups := [6]constants.ECGroup{
		constants.ECGroupPokemon,
		constants.ECGroupLifestyle,
		constants.ECGroupHobbies,
		constants.ECGroupMove1,
		constants.ECGroupMove2,
		constants.ECGroupPokemonNational,
	}
	var counts [6]uint16
	totalWords := 0
	for i, grp := range wordGroups {
		c := EasyChatGetNumWordsInGroup(snap, ws, dex, grp)
		counts[i] = c
		totalWords += int(c)
	}

	om.Giddy.QuestionNum = 0
	qCount := 0
	for i := 0; i < GiddyMaxTales; i++ {
		roll := r.Random() % 10
		if (roll < 3 && qCount < GiddyMaxQuestions) || totalWords == 0 {
			om.Giddy.RandomWords[i] = constants.ECEmptyWord
			qCount++
			continue
		}
		randWord := int(r.Random()) % totalWords
		chosenGrp := wordGroups[0]
		// Nota PBH (src/mauville_old_man.c:326): en C había un typo `i < ARRAY_COUNT` en vez de `var < ARRAY_COUNT`.
		// Aquí recorremos los 6 grupos correctamente por índice de grupo para evitar desbordamiento/fijación a grupo 0.
		for gIdx := 0; gIdx < len(wordGroups); gIdx++ {
			if counts[gIdx] == 0 {
				continue
			}
			randWord -= int(counts[gIdx])
			if randWord < 0 {
				chosenGrp = wordGroups[gIdx]
				break
			}
		}
		om.Giddy.RandomWords[i] = GetRandomEasyChatWordFromUnlockedGroup(snap, ws, dex, r, chosenGrp)
	}
}

// GiddyLine representa una línea emitida por el Cuentista (frase con palabra + adjetivo, o pregunta).
type GiddyLine struct {
	IsQuestion  bool
	Word        constants.ECWord
	WordText    string
	AdjectiveID uint8
	QuestionID  uint8
	Text        string
}

// GenerateGiddyLine genera la siguiente línea de Giddy y avanza el contador con 10% de parada anticipada
// (PBH: GenerateGiddyLine en src/mauville_old_man.c:253-288).
func GenerateGiddyLine(om *OldMan, snap *catalog.CatalogSnapshot, ws *state.WorldState, dex *pokedex.State, r *rng.RNG) GiddyLine {
	if om == nil || r == nil {
		return GiddyLine{}
	}
	if om.Giddy.TaleCounter == 0 {
		InitGiddyTaleList(om, snap, ws, dex, r)
	}
	var line GiddyLine
	w := om.Giddy.RandomWords[om.Giddy.TaleCounter]
	if w != constants.ECEmptyWord {
		adj := uint8(r.Random() % uint16(len(giddyAdjectives)))
		wordText := CopyEasyChatWord(snap, w)
		line = GiddyLine{
			IsQuestion:  false,
			Word:        w,
			WordText:    wordText,
			AdjectiveID: adj,
			Text:        fmt.Sprintf("%s (%s)", wordText, giddyAdjectives[adj]),
		}
	} else {
		qIdx := om.Giddy.QuestionNum
		if int(qIdx) >= GiddyMaxQuestions {
			qIdx = 0
		}
		qID := om.Giddy.QuestionList[qIdx]
		om.Giddy.QuestionNum++
		line = GiddyLine{
			IsQuestion: true,
			QuestionID: qID,
			Text:       giddyQuestions[qID%GiddyMaxQuestions],
		}
	}

	if (r.Random() % 10) == 0 {
		om.Giddy.TaleCounter = GiddyMaxTales
	} else {
		om.Giddy.TaleCounter++
	}
	return line
}

// --- 4. Cuentacuentos / Storyteller (PBH: src/mauville_old_man.c:887-1389) ---

// StorytellerSetup inicializa al Cuentacuentos (PBH: StorytellerSetup en src/mauville_old_man.c:1109-1120).
func StorytellerSetup(om *OldMan) {
	if om == nil {
		return
	}
	om.ID = constants.MauvilleManStoryteller
	om.Storyteller = MauvilleManStoryteller{
		AlreadyRecorded: false,
	}
}

// StorytellerStoryCount devuelve el número total de estadísticas rastreables por el Cuentacuentos (36).
func StorytellerStoryCount() int {
	return len(storytellerStories)
}

// GetStorytellerStoryEntry devuelve la entrada [0..35] de la tabla de historias del Cuentacuentos.
func GetStorytellerStoryEntry(idx int) (StorytellerStoryEntry, bool) {
	if idx < 0 || idx >= len(storytellerStories) {
		return StorytellerStoryEntry{}, false
	}
	return storytellerStories[idx], true
}

// StorytellerGetGameStat consulta el GameStat mapeando el centinela 50 -> GameStatSavedGame (0)
// (PBH: StorytellerGetGameStat en src/mauville_old_man.c:1129-1134).
func StorytellerGetGameStat(ws *state.WorldState, stat uint8) uint32 {
	if ws == nil {
		return 0
	}
	if stat == StorytellerSavedGameSentinel {
		stat = uint8(constants.GameStatSavedGame)
	}
	return ws.GetGameStat(constants.GameStat(stat))
}

// StorytellerGetRecordedTrainerStat lee el valor u32 en little-endian almacenado en la ranura idx [0..3]
// (PBH: StorytellerGetRecordedTrainerStat en src/mauville_old_man.c:1169-1174).
func StorytellerGetRecordedTrainerStat(om *OldMan, idx int) uint32 {
	if om == nil || idx < 0 || idx >= NumStorytellerTales {
		return 0
	}
	return binary.LittleEndian.Uint32(om.Storyteller.StatValues[idx][:])
}

// StorytellerSetRecordedTrainerStat escribe un u32 en little-endian en la ranura idx [0..3]
// (PBH: StorytellerSetRecordedTrainerStat en src/mauville_old_man.c:1176-1182).
func StorytellerSetRecordedTrainerStat(om *OldMan, idx int, val uint32) {
	if om == nil || idx < 0 || idx >= NumStorytellerTales {
		return
	}
	binary.LittleEndian.PutUint32(om.Storyteller.StatValues[idx][:], val)
}

// StorytellerGetFreeSlot devuelve la primera ranura vacía [0..3] (gameStatIDs[i] == 0) o 4 si está lleno
// (PBH: StorytellerGetFreeStorySlot en src/mauville_old_man.c:1158-1167).
func StorytellerGetFreeSlot(om *OldMan) int {
	if om == nil {
		return NumStorytellerTales
	}
	for i := 0; i < NumStorytellerTales; i++ {
		if om.Storyteller.GameStatIDs[i] == 0 {
			return i
		}
	}
	return NumStorytellerTales
}

// StorytellerRecordNewStat guarda el récord actual del jugador en la ranura slot [0..3]
// (PBH: StorytellerRecordNewStat en src/mauville_old_man.c:1198-1215).
func StorytellerRecordNewStat(om *OldMan, ws *state.WorldState, slot int, stat uint8, playerName string, gameLanguage constants.Language) {
	if om == nil || slot < 0 || slot >= NumStorytellerTales {
		return
	}
	om.Storyteller.GameStatIDs[slot] = stat
	om.Storyteller.TrainerNames[slot] = playerName
	om.Storyteller.Language[slot] = gameLanguage
	StorytellerSetRecordedTrainerStat(om, slot, StorytellerGetGameStat(ws, stat))
}

// StorytellerUpdateStat actualiza la historia seleccionada si el jugador superó el récord registrado
// (PBH: StorytellerUpdateStat en src/mauville_old_man.c:1358-1370).
func StorytellerUpdateStat(om *OldMan, ws *state.WorldState, slot int, playerName string, gameLanguage constants.Language) bool {
	if om == nil || slot < 0 || slot >= NumStorytellerTales {
		return false
	}
	stat := om.Storyteller.GameStatIDs[slot]
	if stat == 0 {
		return false
	}
	if StorytellerGetGameStat(ws, stat) > StorytellerGetRecordedTrainerStat(om, slot) {
		StorytellerRecordNewStat(om, ws, slot, stat, playerName, gameLanguage)
		return true
	}
	return false
}

// StorytellerInitializeRandomStat busca aleatoriamente una de las 36 estadísticas aún no registrada
// que cumpla minVal y la registra en el Cuentacuentos
// (PBH: StorytellerInitializeRandomStat en src/mauville_old_man.c:1217-1242;
// corrige el bug UB de PBH donde storyIds[] no se inicializaba antes de Shuffle).
func StorytellerInitializeRandomStat(om *OldMan, ws *state.WorldState, r *rng.RNG, playerName string, gameLanguage constants.Language) bool {
	if om == nil || ws == nil || r == nil {
		return false
	}
	var storyIDs [len(storytellerStories)]uint8
	for i := range storyIDs {
		storyIDs[i] = uint8(i)
	}
	rng.Shuffle(r, storyIDs[:])

	for _, id := range storyIDs {
		entry := storytellerStories[id]
		alreadyPresent := false
		for j := 0; j < NumStorytellerTales; j++ {
			if om.Storyteller.GameStatIDs[j] == entry.Stat {
				alreadyPresent = true
				break
			}
		}
		if alreadyPresent {
			continue
		}
		if StorytellerGetGameStat(ws, entry.Stat) >= uint32(entry.MinVal) {
			om.Storyteller.AlreadyRecorded = true
			slot := StorytellerGetFreeSlot(om)
			if slot >= NumStorytellerTales {
				slot = int(om.SelectedStory) % NumStorytellerTales
			}
			StorytellerRecordNewStat(om, ws, slot, entry.Stat, playerName, gameLanguage)
			return true
		}
	}
	return false
}

// --- 5. Sanitizadores de Record Mixing (PBH: src/mauville_old_man.c:742-885) ---

// SanitizeMauvilleOldManForRuby sanitiza nombres japoneses al mezclar récords con Rubí/Zafiro.
func SanitizeMauvilleOldManForRuby(om *OldMan, gameLanguage constants.Language) {
	if om == nil {
		return
	}
	switch om.ID {
	case constants.MauvilleManTrader:
		for i := 0; i < NumTraderItems; i++ {
			if om.Trader.Language[i] == constants.LanguageJapanese {
				// En UTF-8 no existen códigos de control binarios GBA; normalizamos espacios extremos.
				om.Trader.PlayerNames[i] = strings.TrimSpace(om.Trader.PlayerNames[i])
			}
		}
	case constants.MauvilleManStoryteller:
		for i := 0; i < NumStorytellerTales; i++ {
			if om.Storyteller.GameStatIDs[i] != 0 && om.Storyteller.Language[i] == constants.LanguageJapanese {
				om.Storyteller.TrainerNames[i] = "FRIEND"
				om.Storyteller.Language[i] = gameLanguage
			}
		}
	}
}

// SanitizeReceivedRubyOldMan normaliza idiomas al recibir un OldMan desde Rubí/Zafiro.
func SanitizeReceivedRubyOldMan(om *OldMan, partnerVersion constants.GameVersion, partnerLanguage constants.Language) {
	if om == nil {
		return
	}
	if partnerVersion != constants.VersionRuby && partnerVersion != constants.VersionSapphire {
		return
	}
	switch om.ID {
	case constants.MauvilleManBard:
		om.Bard.Language = partnerLanguage
	case constants.MauvilleManHipster:
		om.Hipster.Language = partnerLanguage
	case constants.MauvilleManGiddy:
		om.Giddy.Language = partnerLanguage
	case constants.MauvilleManTrader:
		for i := 0; i < NumTraderItems; i++ {
			if om.Trader.PlayerNames[i] != "" {
				om.Trader.PlayerNames[i] = strings.TrimSpace(om.Trader.PlayerNames[i])
			}
			om.Trader.Language[i] = partnerLanguage
		}
	case constants.MauvilleManStoryteller:
		for i := 0; i < NumStorytellerTales; i++ {
			if om.Storyteller.GameStatIDs[i] != 0 {
				om.Storyteller.Language[i] = partnerLanguage
			}
		}
	}
}

// SanitizeReceivedEmeraldOldMan ajusta el idioma de las historias recibidas desde Esmeralda japonés.
func SanitizeReceivedEmeraldOldMan(om *OldMan, partnerVersion constants.GameVersion, partnerLanguage constants.Language) {
	if om == nil {
		return
	}
	if partnerVersion == constants.VersionEmerald && partnerLanguage == constants.LanguageJapanese {
		if om.ID == constants.MauvilleManStoryteller {
			for i := 0; i < NumStorytellerTales; i++ {
				if om.Storyteller.GameStatIDs[i] != 0 && om.Storyteller.Language[i] == 0 {
					om.Storyteller.Language[i] = constants.LanguageJapanese
				}
			}
		}
	}
}
