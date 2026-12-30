// PBH Ref: include/easy_chat.h, src/easy_chat.c (lógica pura de servidor, sin ventanas/sprites GBA)
package lobby

import (
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// NumTrendySayingBytes es el número de bytes necesarios para los 33 bits de frases de moda
// (PBH: NUM_TRENDY_SAYING_BYTES = ROUND_BITS_TO_BYTES(33) = 5 en include/global.h:145).
const NumTrendySayingBytes = (constants.NumTrendySayings + 7) / 8

// EasyChatState almacena el estado persistente del sistema Chat Fácil del jugador
// (PBH: SaveBlock1.easyChatProfile/BattleStart/BattleWon/BattleLost + unlockedTrendySayings).
type EasyChatState struct {
	Profile               [constants.EasyChatBattleWordsCount]constants.ECWord
	BattleStart           [constants.EasyChatBattleWordsCount]constants.ECWord
	BattleWon             [constants.EasyChatBattleWordsCount]constants.ECWord
	BattleLost            [constants.EasyChatBattleWordsCount]constants.ECWord
	UnlockedTrendySayings [NumTrendySayingBytes]uint8
}

// Frases especiales y frases por defecto (PBH: src/easy_chat.c:697-710, 1143-1181).
var (
	mysteryGiftPhrase = [constants.NumQuestionnaireWords]constants.ECWord{
		constants.ECWordLink,
		constants.ECWordTogether,
		constants.ECWordWith,
		constants.ECWordAll,
	}

	berryMasterWifePhrases = [5][2]constants.ECWord{
		{constants.ECWordGreat, constants.ECWordBattle},
		{constants.ECWordChallenge, constants.ECWordContest},
		{constants.ECWordOverwhelming, constants.ECPokemon(uint16(constants.SpeciesLatias))},
		{constants.ECWordCool, constants.ECPokemon(uint16(constants.SpeciesLatios))},
		{constants.ECWordSuper, constants.ECWordHustle},
	}

	defaultProfileWords = [4]constants.ECWord{
		constants.ECWordIAm,
		constants.ECWordA,
		constants.ECWordPokemon,
		constants.ECWordFriend,
	}

	defaultBattleStartWords = [constants.EasyChatBattleWordsCount]constants.ECWord{
		constants.ECWordAre,
		constants.ECWordYou,
		constants.ECWordReady,
		constants.ECWordQues,
		constants.ECWordHereICome,
		constants.ECWordExcl,
	}

	defaultBattleWonWords = [constants.EasyChatBattleWordsCount]constants.ECWord{
		constants.ECWordYay,
		constants.ECWordYay,
		constants.ECWordExclExcl,
		constants.ECWordIVe,
		constants.ECWordWon,
		constants.ECWordExclExcl,
	}

	defaultBattleLostWords = [constants.EasyChatBattleWordsCount]constants.ECWord{
		constants.ECWordToo,
		constants.ECWordBad,
		constants.ECWordEllipsis,
		constants.ECWordWe,
		constants.ECWordLost,
		constants.ECWordEllipsis,
	}

	restrictedWordSpecies = [...]constants.SpeciesID{
		constants.SpeciesDeoxys,
	}

	// Palabras deshabilitadas en EC_GROUP_TRAINER (PBH: src/data/easy_chat/easy_chat_group_trainer.h:
	// RED=19, GREEN=20, FLAME=22, GOLD=23, LEAF=24, SILVER=25 tienen enabled=FALSE).
	trainerDisabledIndices = map[uint16]bool{
		19: true,
		20: true,
		22: true,
		23: true,
		24: true,
		25: true,
	}
)

// InitializeEasyChatWordArray rellena slice con ECEmptyWord (0xFFFF) (PBH: InitializeEasyChatWordArray).
func InitializeEasyChatWordArray(words []constants.ECWord) {
	for i := range words {
		words[i] = constants.ECEmptyWord
	}
}

// InitEasyChatPhrases inicializa perfil, frases de combate, cartas y frases de moda
// (PBH: InitEasyChatPhrases en src/easy_chat.c:5502-5534).
func InitEasyChatPhrases(ec *EasyChatState, mailStorage *entity.MailStorage) {
	if ec == nil {
		return
	}
	InitializeEasyChatWordArray(ec.Profile[:])
	copy(ec.Profile[:], defaultProfileWords[:])
	ec.BattleStart = defaultBattleStartWords
	ec.BattleWon = defaultBattleWonWords
	ec.BattleLost = defaultBattleLostWords
	ec.UnlockedTrendySayings = [NumTrendySayingBytes]uint8{}

	if mailStorage != nil {
		for i := range mailStorage {
			for j := range mailStorage[i].Words {
				mailStorage[i].Words[j] = constants.ECEmptyWord
			}
		}
	}
}

// IsRestrictedWordSpecies comprueba si una especie está en sRestrictedWordSpecies (Deoxys).
func IsRestrictedWordSpecies(species constants.SpeciesID) bool {
	for _, s := range restrictedWordSpecies {
		if s == species {
			return true
		}
	}
	return false
}

func isValueListGroup(groupID constants.ECGroup) bool {
	return groupID == constants.ECGroupPokemon ||
		groupID == constants.ECGroupPokemonNational ||
		groupID == constants.ECGroupMove1 ||
		groupID == constants.ECGroupMove2
}

// lookupEasyChatGroup obtiene los metadatos extraídos de un grupo en CatalogSnapshot.
func lookupEasyChatGroup(snap *catalog.CatalogSnapshot, groupID constants.ECGroup) (words []string, numWords, numEnabled int, ok bool) {
	if snap == nil || int(groupID) >= len(snap.EasyChatGroups) {
		return nil, 0, 0, false
	}
	g := snap.EasyChatGroups[groupID]
	return g.Words, g.NumWords, g.NumEnabledWords, true
}

// IsEasyChatGroupUnlocked devuelve true si el grupo está desbloqueado para el jugador
// (PBH: IsEasyChatGroupUnlocked en src/easy_chat.c:5071-5085).
func IsEasyChatGroupUnlocked(ws *state.WorldState, groupID constants.ECGroup) bool {
	switch groupID {
	case constants.ECGroupTrendySaying:
		return ws != nil && ws.FlagGet(constants.FlagUnlockedTrendySayings)
	case constants.ECGroupEvents, constants.ECGroupMove1, constants.ECGroupMove2:
		return ws != nil && ws.FlagGet(constants.FlagSysGameClear)
	case constants.ECGroupPokemonNational:
		return ws != nil && ws.IsNationalPokedexEnabled()
	default:
		return groupID < constants.ECNumGroups
	}
}

// EasyChatGetNumWordsInGroup devuelve la cantidad de palabras disponibles en groupID
// (PBH: EasyChat_GetNumWordsInGroup en src/easy_chat.c:5087-5096).
func EasyChatGetNumWordsInGroup(snap *catalog.CatalogSnapshot, ws *state.WorldState, dex *pokedex.State, groupID constants.ECGroup) uint16 {
	if groupID == constants.ECGroupPokemon {
		if dex == nil {
			return 0
		}
		return dex.GetNationalCount(constants.FlagGetSeen)
	}
	if !IsEasyChatGroupUnlocked(ws, groupID) {
		return 0
	}
	_, numWords, numEnabled, ok := lookupEasyChatGroup(snap, groupID)
	if !ok {
		return 0
	}
	if numEnabled > 0 {
		return uint16(numEnabled)
	}
	return uint16(numWords)
}

// IsEasyChatWordInvalid devuelve true si word no es ECEmptyWord y no corresponde a ninguna palabra válida
// (PBH: IsEasyChatWordInvalid en src/easy_chat.c:5098-5128).
func IsEasyChatWordInvalid(snap *catalog.CatalogSnapshot, word constants.ECWord) bool {
	if word == constants.ECEmptyWord {
		return false
	}
	groupID := constants.ECGroupOf(word)
	index := constants.ECIndexOf(word)
	if groupID >= constants.ECNumGroups {
		return true
	}
	if isValueListGroup(groupID) {
		switch groupID {
		case constants.ECGroupPokemon, constants.ECGroupPokemonNational:
			if snap == nil {
				return index == 0 || index >= uint16(constants.NumSpecies)
			}
			_, ok := snap.Species[constants.SpeciesID(index)]
			return !ok || index == 0
		case constants.ECGroupMove1, constants.ECGroupMove2:
			if snap == nil {
				return index == 0 || index >= uint16(constants.MovesCount)
			}
			_, ok := snap.Moves[constants.Move(index)]
			return !ok || index == 0
		}
	}
	_, numWords, _, ok := lookupEasyChatGroup(snap, groupID)
	if !ok {
		// Sin catálogo cargado: validar cota segura para palabras de grupos estándar.
		return int(index) >= constants.ECMaxWordsInGroup
	}
	return int(index) >= numWords
}

// IsBardWordInvalid valida palabras permitidas para las canciones del Bardo
// (PBH: IsBardWordInvalid en src/easy_chat.c:5130-5153).
func IsBardWordInvalid(snap *catalog.CatalogSnapshot, word constants.ECWord) bool {
	groupID := constants.ECGroupOf(word)
	index := constants.ECIndexOf(word)
	if groupID >= constants.ECNumGroups {
		return true
	}
	switch groupID {
	case constants.ECGroupPokemon, constants.ECGroupPokemonNational:
		return index >= uint16(constants.NumSpecies)
	case constants.ECGroupMove1, constants.ECGroupMove2:
		return index >= uint16(constants.MovesCount)
	default:
		_, numWords, _, ok := lookupEasyChatGroup(snap, groupID)
		if !ok {
			return int(index) >= constants.ECMaxWordsInGroup
		}
		return int(index) >= numWords
	}
}

// GetEasyChatWord obtiene el texto de la palabra (groupID, index) en mayúsculas o "???" si es inválida
// (PBH: GetEasyChatWord en src/easy_chat.c:5155-5167).
func GetEasyChatWord(snap *catalog.CatalogSnapshot, groupID constants.ECGroup, index uint16) string {
	switch groupID {
	case constants.ECGroupPokemon, constants.ECGroupPokemonNational:
		if snap != nil {
			if sp, ok := snap.Species[constants.SpeciesID(index)]; ok && sp.SpeciesName != "" {
				return strings.ToUpper(sp.SpeciesName)
			}
		}
		return "???"
	case constants.ECGroupMove1, constants.ECGroupMove2:
		if snap != nil {
			if mv, ok := snap.Moves[constants.Move(index)]; ok && mv.Name != "" {
				return strings.ToUpper(mv.Name)
			}
		}
		return "???"
	default:
		words, numWords, _, ok := lookupEasyChatGroup(snap, groupID)
		if !ok || int(index) >= numWords || int(index) >= len(words) {
			return "???"
		}
		return words[index]
	}
}

// CopyEasyChatWord renderiza una palabra Easy Chat (ECEmptyWord -> "", inválida -> "???")
// (PBH: CopyEasyChatWord en src/easy_chat.c:5169-5187).
func CopyEasyChatWord(snap *catalog.CatalogSnapshot, word constants.ECWord) string {
	if word == constants.ECEmptyWord {
		return ""
	}
	if IsEasyChatWordInvalid(snap, word) {
		return "???"
	}
	return GetEasyChatWord(snap, constants.ECGroupOf(word), constants.ECIndexOf(word))
}

// ConvertEasyChatWordsToString formatea words en filas y columnas separadas por espacios y '\n'
// omitiendo espacios después de palabras vacías (PBH: ConvertEasyChatWordsToString en src/easy_chat.c:5189-5213).
func ConvertEasyChatWordsToString(snap *catalog.CatalogSnapshot, words []constants.ECWord, columns, rows int) string {
	var b strings.Builder
	idx := 0
	for r := 0; r < rows; r++ {
		if r > 0 {
			b.WriteByte('\n')
		}
		for c := 0; c < columns; c++ {
			if idx >= len(words) {
				break
			}
			w := words[idx]
			idx++
			if w != constants.ECEmptyWord {
				b.WriteString(CopyEasyChatWord(snap, w))
				if c+1 < columns {
					b.WriteByte(' ')
				}
			}
		}
	}
	return b.String()
}

// CanPhraseFitInXRowsYCols comprueba si una frase cabe en las dimensiones dadas sin superar maxLength
// por línea (PBH: CanPhraseFitInXRowsYCols en src/easy_chat.c:5231-5245).
func CanPhraseFitInXRowsYCols(snap *catalog.CatalogSnapshot, words []constants.ECWord, numCols, numRows, maxLength int) bool {
	idx := 0
	for r := 0; r < numRows; r++ {
		lineLen := 0
		for c := 0; c < numCols; c++ {
			if idx >= len(words) {
				break
			}
			w := words[idx]
			idx++
			if w != constants.ECEmptyWord {
				wordStr := CopyEasyChatWord(snap, w)
				if lineLen > 0 {
					lineLen++ // espacio separador
				}
				lineLen += len([]rune(wordStr))
			}
		}
		if lineLen > maxLength {
			return false
		}
	}
	return true
}

// GetRandomEasyChatWordFromGroup elige aleatoriamente una palabra del grupo
// (PBH: GetRandomEasyChatWordFromGroup en src/easy_chat.c:5247-5259).
func GetRandomEasyChatWordFromGroup(snap *catalog.CatalogSnapshot, r *rng.RNG, groupID constants.ECGroup) constants.ECWord {
	if r == nil || groupID >= constants.ECNumGroups {
		return constants.ECEmptyWord
	}
	_, numWords, _, ok := lookupEasyChatGroup(snap, groupID)
	if !ok || numWords <= 0 {
		// Respaldo determinista si el catálogo no incluyó EasyChatGroups en tests sintéticos.
		if isValueListGroup(groupID) {
			return constants.MakeECWord(groupID, 1)
		}
		return constants.MakeECWord(groupID, uint16(r.Random()%16))
	}
	idx := uint16(int(r.Random()) % numWords)
	if isValueListGroup(groupID) && snap != nil && int(groupID) < len(snap.EasyChatGroups) {
		g := snap.EasyChatGroups[groupID]
		if int(idx) < len(g.Symbols) {
			// Para grupos valueList en PBH, idx mapea a Species/Move; si no hay tabla numérica separada,
			// el índice directo en [1..numWords] sirve de identificador consistente.
			if idx == 0 {
				idx = 1
			}
		}
	}
	return constants.MakeECWord(groupID, idx)
}

// GetRandomUnlockedEasyChatPokemon selecciona una especie vista al azar para EC_GROUP_POKEMON
// (PBH: GetRandomUnlockedEasyChatPokemon en src/easy_chat.c:5474-5500).
func GetRandomUnlockedEasyChatPokemon(snap *catalog.CatalogSnapshot, r *rng.RNG, dex *pokedex.State) constants.ECWord {
	if r == nil || dex == nil {
		return constants.ECEmptyWord
	}
	count := dex.GetNationalCount(constants.FlagGetSeen)
	if count == 0 {
		return constants.ECEmptyWord
	}
	target := r.Random() % count
	seen := uint16(0)
	for sp := constants.SpeciesID(1); sp < constants.NumSpecies; sp++ {
		if snap != nil {
			info, ok := snap.Species[sp]
			if !ok || info.NatDexNum == 0 {
				continue
			}
			if dex.GetSetFlag(constants.NationalDexOrder(info.NatDexNum), constants.FlagGetSeen) {
				if seen == target {
					return constants.ECPokemon(uint16(sp))
				}
				seen++
			}
		} else {
			if dex.GetSetFlag(constants.NationalDexOrder(sp), constants.FlagGetSeen) {
				if seen == target {
					return constants.ECPokemon(uint16(sp))
				}
				seen++
			}
		}
	}
	return constants.ECEmptyWord
}

// GetRandomEasyChatWordFromUnlockedGroup devuelve una palabra aleatoria de un grupo desbloqueado
// (PBH: GetRandomEasyChatWordFromUnlockedGroup en src/easy_chat.c:5261-5269).
func GetRandomEasyChatWordFromUnlockedGroup(snap *catalog.CatalogSnapshot, ws *state.WorldState, dex *pokedex.State, r *rng.RNG, groupID constants.ECGroup) constants.ECWord {
	if !IsEasyChatGroupUnlocked(ws, groupID) {
		return constants.ECEmptyWord
	}
	if groupID == constants.ECGroupPokemon {
		return GetRandomUnlockedEasyChatPokemon(snap, r, dex)
	}
	return GetRandomEasyChatWordFromGroup(snap, r, groupID)
}

// BufferDeepLinkPhrase elige una palabra aleatoria de HOBBIES o LIFESTYLE y la devuelve como texto
// (PBH: BufferDeepLinkPhrase en src/easy_chat.c:5312-5317).
func BufferDeepLinkPhrase(snap *catalog.CatalogSnapshot, ws *state.WorldState, dex *pokedex.State, r *rng.RNG) string {
	groupID := constants.ECGroupLifestyle
	if r != nil && (r.Random()&1) != 0 {
		groupID = constants.ECGroupHobbies
	}
	word := GetRandomEasyChatWordFromUnlockedGroup(snap, ws, dex, r, groupID)
	return CopyEasyChatWord(snap, word)
}

// --- Frases de moda desbloqueables (PBH: src/easy_chat.c:5337-5467) ---

// IsTrendySayingUnlocked comprueba si el índice [0..32] de EC_GROUP_TRENDY_SAYING está desbloqueado.
func (ec *EasyChatState) IsTrendySayingUnlocked(wordIndex uint16) bool {
	if ec == nil || wordIndex >= constants.NumTrendySayings {
		return false
	}
	return ((ec.UnlockedTrendySayings[wordIndex/8] >> (wordIndex % 8)) & 1) != 0
}

// UnlockTrendySaying desbloquea el índice [0..32] de EC_GROUP_TRENDY_SAYING.
func (ec *EasyChatState) UnlockTrendySaying(wordIndex uint16) {
	if ec == nil || wordIndex >= constants.NumTrendySayings {
		return
	}
	ec.UnlockedTrendySayings[wordIndex/8] |= 1 << (wordIndex % 8)
}

// GetNumTrendySayingsUnlocked cuenta cuántas de las 33 frases de moda están desbloqueadas.
func (ec *EasyChatState) GetNumTrendySayingsUnlocked() uint16 {
	if ec == nil {
		return 0
	}
	var count uint16
	for i := uint16(0); i < constants.NumTrendySayings; i++ {
		if ec.IsTrendySayingUnlocked(i) {
			count++
		}
	}
	return count
}

// UnlockRandomTrendySaying desbloquea al azar una frase de moda aún bloqueada y devuelve su ECWord
// o ECEmptyWord si ya están las 33 desbloqueadas (PBH: UnlockRandomTrendySaying).
func (ec *EasyChatState) UnlockRandomTrendySaying(r *rng.RNG) constants.ECWord {
	if ec == nil || r == nil {
		return constants.ECEmptyWord
	}
	numUnlocked := ec.GetNumTrendySayingsUnlocked()
	if numUnlocked >= constants.NumTrendySayings {
		return constants.ECEmptyWord
	}
	numToSkip := r.Random() % (constants.NumTrendySayings - numUnlocked)
	for i := uint16(0); i < constants.NumTrendySayings; i++ {
		if !ec.IsTrendySayingUnlocked(i) {
			if numToSkip == 0 {
				ec.UnlockTrendySaying(i)
				return constants.MakeECWord(constants.ECGroupTrendySaying, i)
			}
			numToSkip--
		}
	}
	return constants.ECEmptyWord
}

// IsEasyChatIndexAndGroupUnlocked comprueba si una palabra concreta dentro de un grupo está habilitada
// (PBH: IsEasyChatIndexAndGroupUnlocked en src/easy_chat.c:5676-5696).
func IsEasyChatIndexAndGroupUnlocked(ec *EasyChatState, snap *catalog.CatalogSnapshot, dex *pokedex.State, wordIndex uint16, groupID constants.ECGroup) bool {
	switch groupID {
	case constants.ECGroupPokemon:
		if dex == nil {
			return false
		}
		natDex := constants.NationalDexOrder(wordIndex)
		if snap != nil {
			if info, ok := snap.Species[constants.SpeciesID(wordIndex)]; ok && info.NatDexNum != 0 {
				natDex = constants.NationalDexOrder(info.NatDexNum)
			}
		}
		return dex.GetSetFlag(natDex, constants.FlagGetSeen)
	case constants.ECGroupPokemonNational:
		// Nota PBH (src/easy_chat.c:5683-5685): la comprobación de IsRestrictedWordSpecies (Deoxys)
		// carece de `return` en Emerald/PBH y siempre devuelve TRUE; preservamos el comportamiento exacto.
		_ = IsRestrictedWordSpecies(constants.SpeciesID(wordIndex))
		return true
	case constants.ECGroupMove1, constants.ECGroupMove2:
		return true
	case constants.ECGroupTrendySaying:
		return ec != nil && ec.IsTrendySayingUnlocked(wordIndex)
	case constants.ECGroupTrainer:
		return !trainerDisabledIndices[wordIndex]
	default:
		return true
	}
}

// IsEasyChatAnswerUnlocked devuelve true si tanto el grupo como la palabra están desbloqueados
// (PBH: IsEasyChatAnswerUnlocked en src/easy_chat.c:5737-5746).
func IsEasyChatAnswerUnlocked(ec *EasyChatState, snap *catalog.CatalogSnapshot, ws *state.WorldState, dex *pokedex.State, word constants.ECWord) bool {
	groupID := constants.ECGroupOf(word) & constants.ECMaskGroup
	index := constants.ECIndexOf(word)
	return IsEasyChatGroupUnlocked(ws, groupID) && IsEasyChatIndexAndGroupUnlocked(ec, snap, dex, index, groupID)
}

// --- Frases especiales de Easy Chat (PBH: src/easy_chat.c:697-710, 2917-2941) ---

// IsMysteryGiftQuestionnairePhrase devuelve true si las 4 palabras coinciden con "LINK TOGETHER WITH ALL".
func IsMysteryGiftQuestionnairePhrase(words []constants.ECWord) bool {
	if len(words) < constants.NumQuestionnaireWords {
		return false
	}
	for i := 0; i < constants.NumQuestionnaireWords; i++ {
		if words[i] != mysteryGiftPhrase[i] {
			return false
		}
	}
	return true
}

// CheckBerryMasterWifePhrase evalúa si las 2 palabras coinciden con una de las 5 frases especiales
// de la esposa del Bayólogo (devuelve PhraseGreatBattle..PhraseSuperHustle o NotSpecialPhrase).
func CheckBerryMasterWifePhrase(words []constants.ECWord) constants.SpecialPhrase {
	if len(words) < 2 {
		return constants.NotSpecialPhrase
	}
	for i, pair := range berryMasterWifePhrases {
		if words[0] == pair[0] && words[1] == pair[1] {
			return constants.SpecialPhrase(i + 1)
		}
	}
	return constants.NotSpecialPhrase
}

// SetSpecialEasyChatResult replica SetSpecialEasyChatResult (src/easy_chat.c:2917-2941) para los contextos
// PROFILE, QUESTIONNAIRE, TRENDY_PHRASE (vía callback para evitar ciclo con social/events) y GOOD_SAYING.
func SetSpecialEasyChatResult(
	ws *state.WorldState,
	chatType constants.EasyChatType,
	words []constants.ECWord,
	onTrendyPhrase func(pair [2]constants.ECWord) bool,
) uint16 {
	switch chatType {
	case constants.EasyChatTypeProfile:
		if ws != nil {
			ws.FlagSet(constants.FlagSysChatUsed)
		}
		return 0
	case constants.EasyChatTypeQuestionnaire:
		res := uint16(0)
		if IsMysteryGiftQuestionnairePhrase(words) {
			res = 2
		}
		if ws != nil {
			ws.SpecialVar0x8004 = res
		}
		return res
	case constants.EasyChatTypeTrendyPhrase:
		if len(words) >= 2 && onTrendyPhrase != nil {
			if onTrendyPhrase([2]constants.ECWord{words[0], words[1]}) {
				if ws != nil {
					ws.SpecialVar0x8004 = 1
				}
				return 1
			}
		}
		if ws != nil {
			ws.SpecialVar0x8004 = 0
		}
		return 0
	case constants.EasyChatTypeGoodSaying:
		res := uint16(CheckBerryMasterWifePhrase(words))
		if ws != nil {
			ws.SpecialVar0x8004 = res
		}
		return res
	default:
		return 0
	}
}
