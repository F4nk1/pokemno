// PBH Ref: include/international_string_util.h, src/international_string_util.c
//
// Notas de port:
//   - Se descartan las funciones puramente de medición de píxeles/fuentes/tiles GBA:
//     GetStringCenterAlignXOffset, GetStringRightAlignXOffset,
//     GetStringCenterAlignXOffsetWithLetterSpacing, GetStringWidthDifference,
//     GetMaxWidthInMenuTable, GetMaxWidthInSubsetOfMenuTable, Intl_GetListMenuWidth,
//     GetStringClearToWidth y FillWindowTilesByRow (pertenecen al render UI del cliente).
//   - Se descartan los wrappers exclusivos de códigos binarios EXT_CTRL_CODE_JPN/ENG de GBA:
//     ConvertInternationalPlayerName, ConvertInternationalContestantName y
//     TVShowConvertInternationalString.
//   - StringAppendWithPlaceholder y GetTrainerClassNameGenderSpecific solo tienen prototipo
//     huérfano en include/international_string_util.h sin definición en PBH.
package text

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// CopyMonCategoryText compone "Pokémon <category>"
// (CopyMonCategoryText en src/international_string_util.c:84-89).
func CopyMonCategoryText(speciesCategory string) string {
	return TextPokemon + " " + speciesCategory
}

// PadNameString rellena name con padChar hasta alcanzar constants.PlayerNameLength - 1 runas
// (PadNameString en src/international_string_util.c:117-141).
func PadNameString(name string, padChar rune) string {
	targetLen := constants.PlayerNameLength - 1
	curLen := utf8.RuneCountInString(name)
	if curLen >= targetLen {
		return name
	}
	return name + strings.Repeat(string(padChar), targetLen-curLen)
}

// StripTrailingChar elimina todas las ocurrencias consecutivas de removeChar al final de str
// (parte lógica de ConvertInternationalPlayerNameStripChar en src/international_string_util.c:165-176).
func StripTrailingChar(str string, removeChar rune) string {
	return strings.TrimRightFunc(str, func(r rune) bool {
		return r == removeChar
	})
}

// GetNicknameLanguage detecta si un mote contiene caracteres japoneses (Hiragana/Katakana)
// devolviendo constants.LanguageJapanese, o constants.LanguageEnglish en caso contrario
// (fiel al criterio de GetNicknameLanguage en src/international_string_util.c:204-210).
func GetNicknameLanguage(str string) constants.Language {
	for _, r := range str {
		if unicode.In(r, unicode.Hiragana, unicode.Katakana) {
			return constants.LanguageJapanese
		}
	}
	return constants.LanguageEnglish
}
